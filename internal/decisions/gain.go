package decisions

import (
	"bufio"
	"encoding/json"
	"math/rand/v2"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/erlonL/workflow-tracker/internal/config"
	"github.com/erlonL/workflow-tracker/internal/transcripts"
)

// Gain is what a decision was meant to change, as named totals and medians.
// Each kind has its own names; the page words them.
type Gain struct {
	Kind string         `json:"kind"`
	N    map[string]int `json:"n"`
	// Verdict is "few" with under minSample on a side, "chance" when the 95%
	// interval of the difference includes zero, and empty otherwise.
	Verdict string `json:"verdict,omitempty"`
	// FollowedChance says the difference in how often it was followed could be
	// chance (random-split).
	FollowedChance bool `json:"followedChance,omitempty"`
}

// gainKind is the metric kind each gain belongs to.
var gainKind = map[string]string{"retries": "commits", "capture": "skill", "shipping": "skill", "models": "subagents"}

var (
	armsName = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)
	// gitCommit matches a git commit run as a command.
	gitCommit = regexp.MustCompile(`(?m)(^|&&|\|\||;)\s*git(\s+-[Cc]\s+\S+)*\s+commit\b`)
	gitOrGh   = regexp.MustCompile(`(?m)(^|&&|\|\||;|\|)\s*(git|gh)\s`)
	imageFile = regexp.MustCompile(`(?i)\.(png|jpe?g)$`)
)

// retries counts the commit commands since start and the ones commitlint
// rejected, in sessions and subagents.
func retries(cfg config.Config, start time.Time) *Gain {
	n := map[string]int{"commits": 0, "rejected": 0}
	for _, s := range sessions(cfg) {
		for _, p := range append([]string{s}, subagentFiles(s)...) {
			recs, _, err := transcripts.ReadRecords(p)
			if err != nil {
				continue
			}
			var calls []call
			pending := map[string]int{}
			for _, r := range recs {
				calls = addCalls(calls, pending, r)
			}
			for _, c := range calls {
				if c.at.Before(start) || !gitCommit.MatchString(c.command) {
					continue
				}
				n["commits"]++
				// commitlint prints both when it rejects a message.
				if c.failed && strings.Contains(c.result, "✖") && strings.Contains(c.result, "--- input") {
					n["rejected"]++
				}
			}
		}
	}
	return &Gain{Kind: "retries", N: n}
}

// captured checks each turn that edits a file under root matching files: it is
// followed when a command matching capture runs after the last such edit.
func captured(all []turn, root string, files, capture *regexp.Regexp) []observation {
	var obs []observation
	for _, t := range all {
		edited, done := false, false
		for _, c := range t.calls {
			switch {
			case (c.name == "Edit" || c.name == "Write") && files.MatchString(c.file) &&
				strings.HasPrefix(c.file, root+string(filepath.Separator)):
				edited, done = true, false
			case c.name == "Bash" && !c.failed && capture.MatchString(c.command):
				done = true
			}
		}
		if edited {
			obs = append(obs, observation{t.start, done})
		}
	}
	return obs
}

// side is one of the two groups a gain compares: the value of each sample, by
// session, and how many of the samples had a failed step.
type side struct {
	bySession map[string][]int
	n, failed int
}

func (s *side) add(session string, value int, failed bool) {
	if s.bySession == nil {
		s.bySession = map[string][]int{}
	}
	s.bySession[session] = append(s.bySession[session], value)
	s.n++
	if failed {
		s.failed++
	}
}

func (s side) clusters() [][]int {
	var ids []string
	for id := range s.bySession {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	out := make([][]int, len(ids))
	for i, id := range ids {
		out[i] = s.bySession[id]
	}
	return out
}

func (s side) median() int {
	v := slices.Concat(s.clusters()...)
	if len(v) == 0 {
		return 0
	}
	return median(v)
}

// captureEffort compares the time from the first capture command of a turn to
// the first screenshot read after it, before and since start.
func captureEffort(all []turn, capture *regexp.Regexp, start, since time.Time) *Gain {
	var before, after side
	for _, t := range all {
		if t.start.Before(since) {
			continue
		}
		var from time.Time
		failed := false
		for _, c := range t.calls {
			if from.IsZero() {
				if c.name != "Bash" || !capture.MatchString(c.command) {
					continue
				}
				from = c.at
			}
			failed = failed || c.failed
			if c.name == "Read" && !c.failed && !c.done.IsZero() && imageFile.MatchString(c.file) {
				s := &after
				if t.start.Before(start) {
					s = &before
				}
				s.add(t.session, int(c.done.Sub(from).Seconds()), failed)
				break
			}
		}
	}
	return twoSided("capture", "sec", before, after)
}

// shipping compares the git and gh commands of the turns that match pattern,
// which open a pull request, before and since start.
func shipping(cfg config.Config, pattern *regexp.Regexp, start, since time.Time) *Gain {
	var before, after side
	for _, t := range turns(cfg) {
		if t.start.Before(since) || !t.matches(pattern) {
			continue
		}
		n, failed := 0, false
		for _, c := range t.calls {
			if c.name == "Bash" && gitOrGh.MatchString(c.command) {
				n++
				failed = failed || c.failed
			}
		}
		s := &after
		if t.start.Before(start) {
			s = &before
		}
		s.add(t.session, n, failed)
	}
	return twoSided("shipping", "calls", before, after)
}

// twoSided reports the medians of before and after under name, with the
// sample and failure counts.
func twoSided(kind, name string, before, after side) *Gain {
	return &Gain{Kind: kind, Verdict: verdict(before, after), N: map[string]int{
		name + "Before": before.median(), name + "After": after.median(),
		"nBefore": before.n, "nAfter": after.n,
		"failBefore": before.failed, "failAfter": after.failed,
	}}
}

// verdict says what the difference between the medians of a and b supports.
func verdict(a, b side) string {
	switch {
	case a.n < minSample || b.n < minSample:
		return "few"
	case includesZero(a.clusters(), b.clusters(), func(v []int) float64 { return float64(median(v)) }):
		return "chance"
	}
	return ""
}

// includesZero reports whether the 95% bootstrap interval of stat(a)-stat(b)
// includes zero. Whole sessions are resampled, because the turns of one are
// alike. The seed is fixed, so the same data gives the same answer.
func includesZero(a, b [][]int, stat func([]int) float64) bool {
	const rounds = 4000
	rng := rand.New(rand.NewPCG(1, 2))
	resample := func(c [][]int) []int {
		var out []int
		for range c {
			out = append(out, c[rng.IntN(len(c))]...)
		}
		return out
	}
	diff := make([]float64, rounds)
	for i := range diff {
		diff[i] = stat(resample(a)) - stat(resample(b))
	}
	slices.Sort(diff)
	return diff[rounds/40] <= 0 && diff[rounds-rounds/40-1] >= 0
}

// tier ranks a model by price class, or returns 0 for one it does not know.
func tier(model string) int {
	for i, name := range []string{"haiku", "sonnet", "opus", "fable"} {
		if strings.Contains(model, name) {
			return i + 1
		}
	}
	return 0
}

// models compares the tokens of each subagent since start with the model of
// its session, the one that wrote most of its replies. It also counts the
// sessions recorded before start, which are the only baseline there is.
func models(cfg config.Config, start time.Time) *Gain {
	n := map[string]int{"cheaper": 0, "costlier": 0, "total": 0, "sessionsBefore": 0, "helpersBefore": 0}
	for _, s := range sessions(cfg) {
		recs, _, err := transcripts.ReadRecords(s)
		if err != nil || len(recs) == 0 {
			continue
		}
		replies, main := map[string]int{}, ""
		for _, r := range recs {
			if tier(r.Model) == 0 {
				continue
			}
			replies[r.Model]++
			if replies[r.Model] > replies[main] {
				main = r.Model
			}
		}
		files := subagentFiles(s)
		if recs[0].TS.Before(start) {
			n["sessionsBefore"]++
			if len(files) > 0 {
				n["helpersBefore"]++
			}
		}
		for _, p := range files {
			sub, _, err := transcripts.ReadRecords(p)
			if err != nil || len(sub) == 0 || sub[0].TS.Before(start) || main == "" {
				continue
			}
			seen := map[string]bool{}
			for _, r := range sub {
				if tier(r.Model) == 0 {
					continue
				}
				t := replyTokens(r, seen)
				n["total"] += t
				switch {
				case tier(r.Model) < tier(main):
					n["cheaper"] += t
				case tier(r.Model) > tier(main):
					n["costlier"] += t
				}
			}
		}
	}
	return &Gain{Kind: "models", N: n}
}

type assignment struct {
	at time.Time
	on bool
}

// assignments reads the log of a random on/off assignment of sessions. The
// first line of a session wins.
func assignments(path string) (map[string]assignment, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	out := map[string]assignment{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		var l struct {
			Time    time.Time `json:"time"`
			Session string    `json:"session_id"`
			Arm     string    `json:"arm"`
		}
		if json.Unmarshal(sc.Bytes(), &l) != nil || (l.Arm != "on" && l.Arm != "off") {
			continue
		}
		if _, ok := out[l.Session]; !ok {
			out[l.Session] = assignment{l.Time, l.Arm == "on"}
		}
	}
	return out, sc.Err()
}

// arms compares the sessions that got a rule with the ones that did not. A
// chance to follow is a turn that edits a file, and it is followed when the
// turn runs a command matching check. After holds the sessions with the rule
// and Before the ones without; the gain holds the median tokens of all turns.
func arms(cfg config.Config, name string, check *regexp.Regexp) (Result, error) {
	log, err := assignments(filepath.Join(cfg.DataDir, "ab", name+".jsonl"))
	if err != nil {
		return Result{}, err
	}
	var on, off side         // tokens of every turn
	var onEdit, offEdit side // 1 or 0 for each turn with an edit
	r := Result{Days: []Day{}}
	days := map[string]*Count{}
	for _, t := range turns(cfg) {
		a, ok := log[strings.TrimSuffix(filepath.Base(t.session), ".jsonl")]
		// The log is written to the second, when the session starts.
		if !ok || t.start.Before(a.at.Truncate(time.Second)) {
			continue
		}
		tokens, edits, c := &off, &offEdit, &r.Before
		if a.on {
			tokens, edits, c = &on, &onEdit, &r.After
		}
		tokens.add(t.session, t.tokens, false)
		if !slices.ContainsFunc(t.calls, isEdit) {
			continue
		}
		followed := 0
		if t.matches(check) {
			followed = 1
		}
		edits.add(t.session, followed, false)
		c.Total++
		c.Followed += followed
		if a.on {
			key := t.start.Local().Format(time.DateOnly)
			if days[key] == nil {
				days[key] = &Count{}
			}
			days[key].Total++
			days[key].Followed += followed
		}
	}
	for date, c := range days {
		r.Days = append(r.Days, Day{date, *c})
	}
	slices.SortFunc(r.Days, func(a, b Day) int { return strings.Compare(a.Date, b.Date) })
	r.Gain = &Gain{Kind: "tokens", Verdict: verdict(on, off), N: map[string]int{
		"with": on.median(), "without": off.median(), "nWith": on.n, "nWithout": off.n,
	}}
	share := func(v []int) float64 {
		sum := 0
		for _, x := range v {
			sum += x
		}
		return float64(sum) / float64(len(v))
	}
	r.Gain.FollowedChance = onEdit.n < minSample || offEdit.n < minSample ||
		includesZero(onEdit.clusters(), offEdit.clusters(), share)
	return r, nil
}

// isEdit reports whether c changes a file, leaving out the agent's own plans
// and memory.
func isEdit(c call) bool {
	return (c.name == "Edit" || c.name == "Write") &&
		!strings.Contains(c.file, "/.claude/plans/") && !strings.Contains(c.file, "/.claude/projects/")
}
