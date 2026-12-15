// Package timeline draws the recorded workflow as one lane per project, with
// sessions as branches, commits as nodes, and nearby events grouped into
// blocks (spec 004). It is read-only and makes no model or network call.
package timeline

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/erlonL/workflow-tracker/internal/config"
	"github.com/erlonL/workflow-tracker/internal/gitfilter"
	"github.com/erlonL/workflow-tracker/internal/gitrepo"
	"github.com/erlonL/workflow-tracker/internal/redact"
	"github.com/erlonL/workflow-tracker/internal/store"
	"github.com/erlonL/workflow-tracker/internal/transcripts"
)

// DefaultGap is the longest gap inside one block.
const DefaultGap = 30 * time.Minute

// Unassigned is the lane of records with no project.
const Unassigned = "unassigned"

// Event kinds.
const (
	Session = "session"
	Commit  = "commit"
	Git     = "git"
)

// Event is one drawn record. End equals Start for point events.
type Event struct {
	Lane, Kind, ID string
	Start, End     time.Time
	Label          string
	Failed         bool // git command with a non-zero exit
	// Marks are the session's record times inside the window. When set,
	// clustering uses them instead of the whole span, so a session left open
	// overnight does not hold one block open across the idle hours.
	Marks []time.Time
}

// Focus is a stretch with one app in focus, and the IDs of the focus records
// inside it, in time order.
type Focus struct {
	Start, End time.Time
	App        string
	IDs        []string
}

// Data is everything the timeline draws for a window.
type Data struct {
	Since, Until time.Time
	Events       []Event
	Lanes        []string // every lane, including repositories that could not be read
	Focus        []Focus
	Gaps         []string
}

// Load reads sessions, commits, git commands and focus for [since, until).
// A repository that cannot be read becomes a gap and an empty lane.
func Load(cfg config.Config, st *store.Store, since, until time.Time) (Data, error) {
	d := Data{Since: since, Until: until}
	lanes := map[string]bool{}
	lane := func(p string) string {
		if p == "" {
			p = Unassigned
		}
		lanes[p] = true
		return p
	}

	indexed, unparsed := transcripts.Index(cfg.TranscriptsDir(), cfg.CodeRoot)
	for _, s := range indexed {
		if s.End.Before(since) || !s.Start.Before(until) {
			continue
		}
		e := Event{
			Lane: lane(s.Project), Kind: Session, ID: "s-" + s.Tool + "-" + s.ID,
			Start: s.Start, End: s.End, Label: fmt.Sprintf("%d user messages", s.UserMessages),
		}
		if recs, _, err := transcripts.ReadRecords(s.Path); err == nil {
			for _, r := range recs {
				if r.Src == "" && !r.TS.IsZero() && !r.TS.Before(since) && r.TS.Before(until) {
					e.Marks = append(e.Marks, r.TS)
				}
			}
			sort.Slice(e.Marks, func(i, j int) bool { return e.Marks[i].Before(e.Marks[j]) })
		} else {
			d.Gaps = append(d.Gaps, fmt.Sprintf("session %s: records unreadable, clustered by its whole span: %s", e.ID, oneLine(err.Error())))
		}
		d.Events = append(d.Events, e)
	}
	for _, u := range unparsed {
		d.Gaps = append(d.Gaps, fmt.Sprintf("unparsed transcript %s: %s", u.Path, oneLine(u.Err.Error())))
	}

	cmds, err := st.GitCommands(since, until)
	if err != nil {
		return d, fmt.Errorf("git commands: %w", err)
	}
	for _, c := range cmds {
		failed := c.ExitCode != nil && *c.ExitCode != 0
		// Read-only commands are tool polling, and their non-zero exits are
		// expected (a config key that is not set). The bundle leaves them out too.
		if gitfilter.ReadOnly(c.CmdName, c.ArgvRedacted) {
			continue
		}
		project, _ := transcripts.Project(c.RepoPath, cfg.CodeRoot)
		end := c.StartedAt
		if c.EndedAt != nil {
			end = *c.EndedAt
		}
		exit := "?"
		if c.ExitCode != nil {
			exit = fmt.Sprint(*c.ExitCode)
		}
		d.Events = append(d.Events, Event{
			Lane: lane(project), Kind: Git, ID: fmt.Sprintf("g-%d", c.ID), Start: c.StartedAt, End: end,
			Label: redact.Text("git "+strings.Join(c.ArgvRedacted, " ")) + " (exit " + exit + ")", Failed: failed,
		})
	}

	err = gitrepo.Walk(cfg.CodeRoot, func(p string) {
		project, _ := transcripts.Project(p, cfg.CodeRoot)
		lines, err := gitLog(p, since, until)
		if err != nil {
			lane(project)
			d.Gaps = append(d.Gaps, fmt.Sprintf("repository %s: %s", project, oneLine(err.Error())))
			return
		}
		for _, l := range lines {
			f := strings.SplitN(l, "\t", 3)
			if len(f) != 3 {
				continue
			}
			t, err := time.Parse(time.RFC3339, f[1])
			if err != nil {
				continue
			}
			d.Events = append(d.Events, Event{Lane: lane(project), Kind: Commit, ID: "c-" + f[0],
				Start: t, End: t, Label: redact.Text(f[2])})
		}
	})
	if err != nil {
		d.Gaps = append(d.Gaps, "code root: "+oneLine(err.Error()))
	}

	fe, err := st.FocusEventsWithLead(since, until)
	if err != nil {
		return d, fmt.Errorf("focus events: %w", err)
	}
	d.Focus = focusStrip(fe, since, until)
	if len(d.Focus) > 0 {
		d.Gaps = append(d.Gaps, "focus records carry no project yet (issue #2); they are drawn on the focus strip only")
	}

	sort.SliceStable(d.Events, func(i, j int) bool { return d.Events[i].Start.Before(d.Events[j].Start) })
	d.Lanes = orderLanes(d.Events, lanes)
	return d, nil
}

// focusStrip turns focus records into app intervals and attaches the IDs of
// every record inside each one.
func focusStrip(fe []store.FocusEvent, since, until time.Time) []Focus {
	pts := make([]transcripts.FocusPoint, len(fe))
	for i, e := range fe {
		pts[i] = transcripts.FocusPoint{At: e.ObservedAt, Kind: e.Kind}
		if e.AppID != nil {
			pts[i].App = *e.AppID
		}
	}
	var out []Focus
	for _, iv := range transcripts.FocusIntervals(pts, since, until) {
		f := Focus{Start: iv.Start, End: iv.End, App: strings.TrimSuffix(iv.App, ".desktop")}
		for _, e := range fe {
			if e.ObservedAt.Before(iv.Start) || e.ObservedAt.After(iv.End) {
				continue
			}
			f.IDs = append(f.IDs, fmt.Sprintf("f-%d", e.ID))
		}
		out = append(out, f)
	}
	return out
}

// orderLanes orders lanes by first activity; lanes without events go last,
// by name, and unassigned is always last.
func orderLanes(events []Event, all map[string]bool) []string {
	var out []string
	seen := map[string]bool{}
	for _, e := range events {
		if !seen[e.Lane] && e.Lane != Unassigned {
			seen[e.Lane] = true
			out = append(out, e.Lane)
		}
	}
	var rest []string
	for l := range all {
		if !seen[l] && l != Unassigned {
			rest = append(rest, l)
		}
	}
	sort.Strings(rest)
	out = append(out, rest...)
	if all[Unassigned] {
		out = append(out, Unassigned)
	}
	return out
}

// Block is a run of one lane's events with no gap longer than the cluster gap.
// A session counts in Sessions only in the block where it starts. When it
// continues into a later block, it counts there in Continued, so Sessions adds
// up to the number of sessions over all blocks.
type Block struct {
	Lane                                 string
	Start, End                           time.Time
	Events                               []Event
	Sessions, Continued, Commits, Failed int
}

// Runs splits sorted times into spans with no gap longer than gap.
func Runs(marks []time.Time, gap time.Duration) [][2]time.Time {
	var out [][2]time.Time
	for _, t := range marks {
		if n := len(out); n > 0 && t.Sub(out[n-1][1]) <= gap {
			out[n-1][1] = t
			continue
		}
		out = append(out, [2]time.Time{t, t})
	}
	return out
}

// Spans returns the stretches an event counts as active: its activity runs
// for a session with marks, its whole span otherwise.
func (e Event) Spans(gap time.Duration) [][2]time.Time {
	if len(e.Marks) > 0 {
		return Runs(e.Marks, gap)
	}
	return [][2]time.Time{{e.Start, e.End}}
}

// Cluster groups each lane's events into blocks. A new block starts when an
// activity span begins more than gap after the latest end so far. A session
// with marks counts by its activity runs, so it can belong to several blocks;
// see Block for how it is counted. Blocks are returned by start time.
func Cluster(events []Event, gap time.Duration) []Block {
	type item struct {
		start, end time.Time
		e          Event
		first      bool // the event's first span
	}
	byLane := map[string][]item{}
	for _, e := range events {
		for i, sp := range e.Spans(gap) {
			byLane[e.Lane] = append(byLane[e.Lane], item{sp[0], sp[1], e, i == 0})
		}
	}
	var out []Block
	for lane, items := range byLane {
		sort.SliceStable(items, func(i, j int) bool { return items[i].start.Before(items[j].start) })
		var b *Block
		var seen map[string]bool
		for _, it := range items {
			if b == nil || it.start.Sub(b.End) > gap {
				out = append(out, Block{Lane: lane, Start: it.start, End: it.end})
				b, seen = &out[len(out)-1], map[string]bool{}
			}
			if it.end.After(b.End) {
				b.End = it.end
			}
			if seen[it.e.ID] {
				continue
			}
			seen[it.e.ID] = true
			b.Events = append(b.Events, it.e)
			switch {
			case it.e.Kind == Session && it.first:
				b.Sessions++
			case it.e.Kind == Session:
				b.Continued++
			case it.e.Kind == Commit:
				b.Commits++
			case it.e.Failed:
				b.Failed++
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if !out[i].Start.Equal(out[j].Start) {
			return out[i].Start.Before(out[j].Start)
		}
		return out[i].Lane < out[j].Lane
	})
	return out
}

// gitLog returns hash, committer date and subject (tab-separated) for local
// branch commits in [since, until]. Trace2 is off so the call is not recorded.
func gitLog(repo string, since, until time.Time) ([]string, error) {
	cmd := exec.Command("git", "-C", repo, "log", "--branches",
		"--since="+since.UTC().Format(time.RFC3339), "--until="+until.UTC().Format(time.RFC3339),
		"--format=%h%x09%cI%x09%s")
	cmd.Env = append(os.Environ(), "GIT_TRACE2_EVENT=0")
	out, err := cmd.Output()
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			return nil, fmt.Errorf("git log: %w: %s", err, oneLine(string(ee.Stderr)))
		}
		return nil, err
	}
	var lines []string
	for _, l := range strings.Split(string(out), "\n") {
		if l != "" {
			lines = append(lines, l)
		}
	}
	return lines, nil
}

func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }

// DefaultOut is the default output path for a window.
func DefaultOut(cfg config.Config, since, until time.Time) string {
	return filepath.Join(cfg.DataDir, "timelines", since.Format("2006-01-02")+"_"+until.Format("2006-01-02")+".html")
}
