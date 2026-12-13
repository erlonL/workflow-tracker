// Package decisions measures whether the accepted decisions in decisions.json
// are followed. It writes metrics.json, which is published, so it holds only
// dates and totals.
package decisions

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"time"

	"github.com/erlonL/workflow-tracker/internal/config"
	"github.com/erlonL/workflow-tracker/internal/redact"
	"github.com/erlonL/workflow-tracker/internal/store"
)

// baseline is how far before it took effect the "before" numbers reach.
const baseline = 30 * 24 * time.Hour

// minSample is the number of samples needed on each side to report medians.
const minSample = 5

// Decision is an entry of decisions.json.
type Decision struct {
	ID       string    `json:"id"`
	Title    string    `json:"title"`
	Problem  string    `json:"problem"`
	Where    string    `json:"where"`
	Decision string    `json:"decision"`
	Accepted time.Time `json:"accepted"`
	// Effective is when the decision started to hold, if later than Accepted
	// (a hook installed a day after the decision). Measuring starts there.
	Effective *time.Time `json:"effective,omitempty"`
	Metric    Metric     `json:"metric"`
	Updates   []Update   `json:"updates"`
	// Source is the suggestion it came from, as <report>#<number>.
	Source string `json:"source,omitempty"`
}

// start is when measuring begins: Effective if set, else Accepted.
func (d Decision) start() time.Time {
	if d.Effective != nil {
		return *d.Effective
	}
	return d.Accepted
}

// Metric says how a decision is measured.
type Metric struct {
	// Kind is commits, subagents, git-noise, orca-hooks, skill, commands, or
	// none for a decision that cannot be measured.
	Kind  string `json:"kind"`
	Skill string `json:"skill,omitempty"` // skill: its name as Claude Code records it
	// commands: regexps of the Bash commands the decision is about, and of
	// the ones that break it.
	Match string `json:"match,omitempty"`
	Avoid string `json:"avoid,omitempty"`
	Turns string `json:"turns,omitempty"` // regexp on Bash commands: the turns to count tokens of
	// Unit and Note are shown on the page.
	Unit string `json:"unit,omitempty"`
	Note string `json:"note,omitempty"`
	// NoTokens is why there is no token number, TokensHead the headline
	// above it ("No effect" if empty).
	NoTokens   string `json:"noTokens,omitempty"`
	TokensHead string `json:"tokensHead,omitempty"`
}

// Update is a dated change to a decision.
type Update struct {
	Date string `json:"date"`
	Text string `json:"text"`
}

// Count is how often a decision was followed, out of the chances to.
type Count struct {
	Followed int `json:"followed"`
	Total    int `json:"total"`
}

// Day is the count of one local day.
type Day struct {
	Date string `json:"date"`
	Count
}

// Tokens compares the median tokens of a sample before and after. The medians
// are nil when either side has fewer than minSample samples.
type Tokens struct {
	Before  *int `json:"before"`
	After   *int `json:"after"`
	NBefore int  `json:"nBefore"`
	NAfter  int  `json:"nAfter"`
}

// SkillUse is the use of a skill since the decision took effect.
type SkillUse struct {
	Uses   int `json:"uses"`
	Tokens int `json:"tokens"`
}

// Result is the measurement of one decision.
type Result struct {
	Before Count     `json:"before"`
	After  Count     `json:"after"`
	Days   []Day     `json:"days"` // since it took effect, oldest first
	Tokens *Tokens   `json:"tokens,omitempty"`
	Skill  *SkillUse `json:"skill,omitempty"`
}

// observation is one chance to follow a decision.
type observation struct {
	at       time.Time
	followed bool
}

// sample is the token count of one turn or subagent.
type sample struct {
	at     time.Time
	tokens int
}

// Run measures every decision in dir/decisions.json and writes
// dir/metrics.json. email selects the user's own commits.
func Run(cfg config.Config, dir, email string, now time.Time) error {
	b, err := os.ReadFile(filepath.Join(dir, "decisions.json"))
	if err != nil {
		return err
	}
	list, err := parse(b)
	if err != nil {
		return err
	}
	st, err := store.OpenReadOnly(cfg.DBPath())
	if err != nil {
		return err
	}
	defer st.Close()

	results := map[string]Result{}
	for _, d := range list {
		r, err := measure(cfg, st, d, email, now)
		if err != nil {
			return fmt.Errorf("decision %s: %w", d.ID, err)
		}
		results[d.ID] = r
	}
	out, err := json.MarshalIndent(map[string]any{
		"measured":  now.Local().Format(time.DateOnly),
		"decisions": results,
	}, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "metrics.json"), append(out, '\n'), 0o644)
}

// parse reads and checks decisions.json.
func parse(b []byte) ([]Decision, error) {
	var list []Decision
	if err := json.Unmarshal(b, &list); err != nil {
		return nil, fmt.Errorf("decisions.json: %w", err)
	}
	seen := map[string]bool{}
	for _, d := range list {
		if seen[d.ID] {
			return nil, fmt.Errorf("decision %q: duplicate id", d.ID)
		}
		seen[d.ID] = true
		if err := check(d); err != nil {
			return nil, err
		}
	}
	return list, nil
}

// check rejects an entry that cannot be measured or published.
func check(d Decision) error {
	if d.ID == "" || d.Title == "" || d.Accepted.IsZero() {
		return fmt.Errorf("decision %q: needs an id, a title and an accepted time", d.ID)
	}
	if d.Effective != nil && d.Effective.IsZero() {
		return fmt.Errorf("decision %s: effective is set but empty", d.ID)
	}
	m := d.Metric
	need := map[string][]string{
		"commits": {m.Unit}, "subagents": {m.Unit}, "git-noise": {m.Unit}, "orca-hooks": {m.Unit},
		"skill": {m.Unit, m.Skill}, "commands": {m.Unit, m.Match, m.Avoid}, "none": {m.Note},
	}
	fields, ok := need[m.Kind]
	if !ok {
		return fmt.Errorf("decision %s: unknown metric %q", d.ID, m.Kind)
	}
	for _, f := range fields {
		if f == "" {
			return fmt.Errorf("decision %s: metric %s lacks a required field", d.ID, m.Kind)
		}
	}
	for _, re := range []string{m.Match, m.Avoid, m.Turns} {
		if _, err := regexp.Compile(re); err != nil {
			return fmt.Errorf("decision %s: %w", d.ID, err)
		}
	}
	texts := []string{d.ID, d.Title, d.Problem, d.Where, d.Decision, m.Skill, m.Match, m.Avoid, m.Turns,
		m.Unit, m.Note, m.NoTokens, m.TokensHead}
	for _, u := range d.Updates {
		texts = append(texts, u.Text)
	}
	for _, t := range texts {
		if redact.Text(t) != t {
			return fmt.Errorf("decision %s: text has personal data or a secret: %q", d.ID, t)
		}
	}
	return nil
}

func measure(cfg config.Config, st *store.Store, d Decision, email string, now time.Time) (Result, error) {
	start := d.start()
	since := start.Add(-baseline)
	var pattern *regexp.Regexp // check has compiled it once already
	if d.Metric.Turns != "" {
		pattern = regexp.MustCompile(d.Metric.Turns)
	}
	var obs []observation
	var samples []sample
	var skill *SkillUse
	var err error
	switch d.Metric.Kind {
	case "commits":
		obs, err = commits(cfg.CodeRoot, email, since)
	case "subagents":
		obs, samples = subagents(cfg)
	case "git-noise":
		obs, err = gitNoise(st, since, now)
	case "orca-hooks":
		obs, err = orcaHooks(cfg)
	case "skill":
		obs, samples, skill = skillUse(cfg, d.Metric.Skill, pattern, start)
	case "commands":
		obs = commands(cfg, regexp.MustCompile(d.Metric.Match), regexp.MustCompile(d.Metric.Avoid))
	case "none":
	default:
		return Result{}, fmt.Errorf("unknown metric %q", d.Metric.Kind)
	}
	if err != nil {
		return Result{}, err
	}
	if samples == nil && d.Metric.Kind != "skill" && pattern != nil {
		for _, t := range turns(cfg) {
			if t.matches(pattern) {
				samples = append(samples, sample{t.start, t.tokens})
			}
		}
	}
	r := summarize(obs, start, since)
	r.Skill = skill
	if len(samples) > 0 {
		r.Tokens = compare(samples, start, since)
	}
	return r, nil
}

// summarize splits obs at start, when the decision took effect, and counts the days after it. Days with no
// observation are left out.
func summarize(obs []observation, start, since time.Time) Result {
	r := Result{Days: []Day{}}
	days := map[string]*Count{}
	for _, o := range obs {
		if o.at.Before(since) {
			continue
		}
		counts := []*Count{&r.Before}
		if !o.at.Before(start) {
			key := o.at.Local().Format(time.DateOnly)
			if days[key] == nil {
				days[key] = &Count{}
			}
			counts = []*Count{&r.After, days[key]}
		}
		for _, c := range counts {
			c.Total++
			if o.followed {
				c.Followed++
			}
		}
	}
	for date, c := range days {
		r.Days = append(r.Days, Day{date, *c})
	}
	sort.Slice(r.Days, func(i, j int) bool { return r.Days[i].Date < r.Days[j].Date })
	return r
}

func compare(samples []sample, start, since time.Time) *Tokens {
	var before, after []int
	for _, s := range samples {
		switch {
		case s.at.Before(since):
		case s.at.Before(start):
			before = append(before, s.tokens)
		default:
			after = append(after, s.tokens)
		}
	}
	t := &Tokens{NBefore: len(before), NAfter: len(after)}
	if len(before) >= minSample && len(after) >= minSample {
		b, a := median(before), median(after)
		t.Before, t.After = &b, &a
	}
	return t
}

func median(v []int) int {
	sort.Ints(v)
	if n := len(v); n%2 == 0 {
		return (v[n/2-1] + v[n/2]) / 2
	}
	return v[len(v)/2]
}
