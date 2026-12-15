package decisions

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/erlonL/workflow-tracker/internal/config"
)

//go:embed accept.md
var acceptPrompt string

// Agent runs a read-only agent that may read dirs and returns its reply.
type Agent func(dirs []string, prompt string) (string, error)

// publicProjects may be named on the page.
var publicProjects = map[string]bool{"workflow-tracker": true, "unassigned": true}

// Draft has the agent write an entry for suggestion n of a report (the newest
// if report is empty) and stages it under the data directory. It does not
// publish: only Approve writes to dir. It returns the entry and its hash. A
// rejected suggestion is drafted again only with force. A non-empty note is
// the author's change to the suggestion; it wins where the two differ.
func Draft(cfg config.Config, dir, report string, n int, note string, agent Agent, force bool, now time.Time) (Decision, string, error) {
	_, list, err := readEntries(dir)
	if err != nil {
		return Decision{}, "", err
	}
	if report == "" {
		if report, err = newestReport(cfg.ReportsDir()); err != nil {
			return Decision{}, "", err
		}
	}
	source := report + "#" + strconv.Itoa(n)
	for _, d := range list {
		if d.Source == source {
			return Decision{}, "", fmt.Errorf("suggestion %d is already accepted as %q", n, d.ID)
		}
	}
	sts, err := List(cfg)
	if err != nil {
		return Decision{}, "", err
	}
	if s, ok := find(sts, source); ok {
		switch {
		case s.State == AwaitingApproval:
			return Decision{}, "", fmt.Errorf("suggestion %d is staged as %q: approve or reject it", n, s.Name())
		case s.State == Closed && s.Reason == ReasonRejected && !force:
			return Decision{}, "", fmt.Errorf("suggestion %d was rejected; use --force to draft it again", n)
		case s.State == Measuring || (s.State == Closed && s.Reason != ReasonRejected && s.Reason != ReasonDraftFailed):
			return Decision{}, "", fmt.Errorf("suggestion %d is already accepted as %q", n, s.Name())
		}
	}
	reportDir := filepath.Join(cfg.ReportsDir(), report)
	text, err := os.ReadFile(filepath.Join(reportDir, "report.md"))
	if err != nil {
		return Decision{}, "", err
	}
	sug, err := suggestion(string(text), n)
	if err != nil {
		return Decision{}, "", err
	}
	private := privateNames(reportDir)
	prompt := strings.NewReplacer("{{suggestion}}", sug, "{{note}}", noteBlock(note), "{{report}}", reportDir,
		"{{private}}", strings.Join(private, ", ")).Replace(acceptPrompt)

	if err := appendEvents(cfg, Event{At: now, Source: source, State: Drafting}); err != nil {
		return Decision{}, "", err
	}
	d, err := ask(agent, reportDir, prompt, list, private)
	if err != nil {
		appendEvents(cfg, Event{At: now, Source: source, State: Closed, Reason: ReasonDraftFailed})
		return Decision{}, "", err
	}
	d.Accepted, d.Source, d.Updates = now.Truncate(time.Second), source, []Update{}

	path, err := draftPath(cfg, source)
	if err != nil {
		return Decision{}, "", err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return Decision{}, "", err
	}
	if err := lockedUpdate(path, 0o600, func([]byte) ([]byte, error) { return encode(d), nil }); err != nil {
		return Decision{}, "", err
	}
	hash := Hash(d)
	return d, hash, appendEvents(cfg, Event{At: now, Source: source, ID: d.ID, State: AwaitingApproval})
}

// noteBlock is the prompt section for the author's change, or "" without one.
func noteBlock(note string) string {
	note = strings.TrimSpace(note)
	if note == "" {
		return ""
	}
	return "\nThe author changed the suggestion before accepting it. Where the change and the suggestion differ, write the entry for the change:\n\n<author-change>\n" + note + "\n</author-change>\n"
}

// ask runs the agent until its reply is a valid entry, with one retry.
func ask(agent Agent, reportDir, prompt string, list []Decision, private []string) (Decision, error) {
	next := prompt
	for try := 0; ; try++ {
		out, err := agent([]string{reportDir}, next)
		if err != nil {
			return Decision{}, err
		}
		d, err := readEntry(out, list, private)
		if err == nil {
			return d, nil
		}
		if try == 1 {
			return Decision{}, fmt.Errorf("the agent's entry is not valid: %w", err)
		}
		next = prompt + "\nYour last reply was rejected: " + err.Error() + "\nIt was:\n" + out
	}
}

// newestReport returns the ID of the newest run that has a report.
func newestReport(dir string) (string, error) {
	paths, _ := filepath.Glob(filepath.Join(dir, "*", "report.md")) // sorted; IDs are timestamps
	if len(paths) == 0 {
		return "", errors.New("no report found")
	}
	return filepath.Base(filepath.Dir(paths[len(paths)-1])), nil
}

var heading = regexp.MustCompile(`(?m)^#{2,3} .*$`)

// suggestion returns the "### n. " section of a report.
func suggestion(report string, n int) (string, error) {
	prefix := fmt.Sprintf("### %d. ", n)
	locs := heading.FindAllStringIndex(report, -1)
	for i, l := range locs {
		if !strings.HasPrefix(report[l[0]:], prefix) {
			continue
		}
		end := len(report)
		if i+1 < len(locs) {
			end = locs[i+1][0]
		}
		return strings.TrimSpace(report[l[0]:end]), nil
	}
	return "", fmt.Errorf("the report has no suggestion %d", n)
}

// privateNames returns the projects of a report that the page must not name.
func privateNames(reportDir string) []string {
	var out []string
	entries, _ := os.ReadDir(filepath.Join(reportDir, "bundle"))
	for _, e := range entries {
		if e.Type()&fs.ModeDir != 0 && !publicProjects[e.Name()] {
			out = append(out, e.Name())
		}
	}
	return out
}

var idRe = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// readEntry reads and checks the agent's reply.
func readEntry(out string, list []Decision, private []string) (Decision, error) {
	i, j := strings.Index(out, "{"), strings.LastIndex(out, "}")
	if i < 0 || j < i {
		return Decision{}, errors.New("no JSON object")
	}
	var d Decision
	dec := json.NewDecoder(strings.NewReader(out[i : j+1]))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&d); err != nil {
		return Decision{}, err
	}
	if !idRe.MatchString(d.ID) {
		return Decision{}, fmt.Errorf("id %q is not kebab-case", d.ID)
	}
	if d.Problem == "" || d.Where == "" || d.Decision == "" {
		return Decision{}, errors.New("problem, where and decision are required")
	}
	if d.Metric.Kind == "commits" {
		return Decision{}, errors.New(`metric "commits" is reserved`)
	}
	d.Accepted = time.Now()
	for _, o := range list {
		if o.ID == d.ID {
			return Decision{}, fmt.Errorf("id %q is taken", d.ID)
		}
	}
	if err := check(d); err != nil {
		return Decision{}, err
	}
	// The metric is published too, so check the whole entry.
	all, _ := json.Marshal(d)
	for _, p := range private {
		if strings.Contains(strings.ToLower(string(all)), strings.ToLower(p)) {
			return Decision{}, fmt.Errorf("the entry names a private project: %s", p)
		}
	}
	return d, nil
}
