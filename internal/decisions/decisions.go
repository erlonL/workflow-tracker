// Package decisions measures whether the accepted decisions in decisions.json
// are followed. It writes metrics.json, which is published, so it holds only
// dates and totals.
package decisions

import (
	"encoding/json"
	"errors"
	"fmt"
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

// minSample is the number of samples needed on each side to compare them.
const minSample = 10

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
	// Kind is commits, subagents, git-noise, orca-hooks, skill, commands,
	// random-split,
	// or none for a decision that cannot be measured.
	Kind  string `json:"kind"`
	Skill string `json:"skill,omitempty"` // skill: its name as Claude Code records it
	// commands: regexps of the Bash commands the decision is about, and of
	// the ones that break it.
	Match string `json:"match,omitempty"`
	Avoid string `json:"avoid,omitempty"`
	Turns string `json:"turns,omitempty"` // regexp on Bash commands: the turns the decision is about
	// Gain is what else the decision was meant to change: retries (commits),
	// capture (skill), shipping (skill) or models (subagents).
	Gain string `json:"gain,omitempty"`
	// Files is a regexp on edited paths (skill): the decision is then about the
	// turns that edit one, and followed when Match runs after the last edit.
	Files string `json:"files,omitempty"`
	Arms  string `json:"arms,omitempty"` // random-split: name of the random assignment log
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
	Gain   *Gain     `json:"gain,omitempty"`
	Skill  *SkillUse `json:"skill,omitempty"`
}

// observation is one chance to follow a decision.
type observation struct {
	at       time.Time
	followed bool
}

// Run measures the decisions in dir/decisions.json that the timer owns and
// merges the results into dir/metrics.json. A decision that is closed or owned
// by a Workflow keeps its last result. One that cannot be measured is logged
// and does not stop the others; Run reports it at the end. A decision whose
// window of cfg.MeasureDays has ended is measured a last time and closed.
// email selects the user's own commits.
func Run(cfg config.Config, dir, email string, now time.Time) error {
	_, list, err := readEntries(dir)
	if err != nil {
		return err
	}
	events, err := readState(cfg)
	if err != nil {
		return err
	}
	sts := statuses(events)
	st, err := store.OpenReadOnly(cfg.DBPath())
	if err != nil {
		return err
	}
	defer st.Close()

	results := map[string]Result{}
	var evs []Event
	var errs []error
	for _, d := range list {
		s, tracked := find(sts, d.ID)
		if !tracked && d.Source != "" {
			s, tracked = find(sts, d.Source)
		}
		if tracked && (s.State == Closed || s.Owner != "" && s.Owner != OwnerTimer) {
			continue
		}
		ev := Event{At: now, Source: d.Source, ID: d.ID}
		r, err := measure(cfg, st, d, email, now)
		if err != nil {
			ev.Event, ev.Reason = "measure-failed", err.Error()
			evs = append(evs, ev)
			errs = append(errs, fmt.Errorf("decision %s: %w", d.ID, err))
			continue
		}
		results[d.ID] = r
		ev.Event = "measured"
		evs = append(evs, ev)
		if tracked && s.State == Measuring && !now.Before(d.start().AddDate(0, 0, measureDays(cfg))) {
			evs = append(evs, Event{At: now, Source: d.Source, ID: d.ID, State: Closed, Reason: ReasonWindowEnded, Owner: s.Owner})
		}
	}
	if err := mergeMetrics(dir, now, results); err != nil {
		return err
	}
	if err := appendEvents(cfg, evs...); err != nil {
		return err
	}
	return errors.Join(errs...)
}

// measureDays is the length of the measuring window, 30 days if unset.
func measureDays(cfg config.Config) int {
	if cfg.MeasureDays > 0 {
		return cfg.MeasureDays
	}
	return 30
}

// Measure measures one decision and returns the result without writing it.
func Measure(cfg config.Config, d Decision, email string, now time.Time) (Result, error) {
	st, err := store.OpenReadOnly(cfg.DBPath())
	if err != nil {
		return Result{}, err
	}
	defer st.Close()
	return measure(cfg, st, d, email, now)
}

// mergeMetrics puts results into dir/metrics.json and drops the results of
// decisions that are no longer in decisions.json. It is the one writer of the
// file; a decision that was not measured keeps its previous result.
func mergeMetrics(dir string, now time.Time, results map[string]Result) error {
	_, list, err := readEntries(dir)
	if err != nil {
		return err
	}
	return lockedUpdate(filepath.Join(dir, "metrics.json"), 0o644, func(old []byte) ([]byte, error) {
		var prev struct {
			Decisions map[string]json.RawMessage `json:"decisions"`
		}
		if len(old) > 0 {
			if err := json.Unmarshal(old, &prev); err != nil {
				return nil, fmt.Errorf("metrics.json: %w", err)
			}
		}
		merged := map[string]any{}
		for _, d := range list {
			if r, ok := results[d.ID]; ok {
				merged[d.ID] = r
			} else if raw, ok := prev.Decisions[d.ID]; ok {
				merged[d.ID] = raw
			}
		}
		out, err := json.MarshalIndent(map[string]any{
			"measured":  now.Local().Format(time.DateOnly),
			"decisions": merged,
		}, "", "  ")
		return append(out, '\n'), err
	})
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
		"random-split": {m.Unit, m.Match, m.Arms},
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
	if kind, ok := gainKind[m.Gain]; m.Gain != "" && (!ok || kind != m.Kind) {
		return fmt.Errorf("decision %s: metric %s has no gain %q", d.ID, m.Kind, m.Gain)
	}
	switch {
	case m.Gain == "capture" && (m.Files == "" || m.Match == ""),
		m.Files != "" && m.Gain != "capture",
		m.Gain == "shipping" && m.Turns == "":
		return fmt.Errorf("decision %s: metric %s lacks a required field", d.ID, m.Kind)
	case m.Arms != "" && !armsName.MatchString(m.Arms):
		return fmt.Errorf("decision %s: arms is a log name, not a path", d.ID)
	}
	for _, re := range []string{m.Match, m.Avoid, m.Turns, m.Files} {
		if _, err := regexp.Compile(re); err != nil {
			return fmt.Errorf("decision %s: %w", d.ID, err)
		}
	}
	texts := []string{d.ID, d.Title, d.Problem, d.Where, d.Decision, m.Skill, m.Match, m.Avoid, m.Turns,
		m.Files, m.Unit, m.Note, m.NoTokens, m.TokensHead}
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
	var skill *SkillUse
	var gain *Gain
	var err error
	m := d.Metric
	switch m.Kind {
	case "commits":
		obs, err = commits(cfg.CodeRoot, email, since)
		if m.Gain == "retries" {
			gain = retries(cfg, start)
		}
	case "subagents":
		obs = subagents(cfg)
		if m.Gain == "models" {
			gain = models(cfg, start)
		}
	case "git-noise":
		obs, err = gitNoise(st, since, now)
	case "orca-hooks":
		obs, err = orcaHooks(cfg)
	case "skill":
		obs, skill = skillUse(cfg, m.Skill, pattern, m.Gain == "shipping", start)
		switch m.Gain {
		case "capture":
			capture := regexp.MustCompile(m.Match)
			all := turns(cfg)
			obs = captured(all, cfg.CodeRoot, regexp.MustCompile(m.Files), capture)
			gain = captureEffort(all, capture, start, since)
		case "shipping":
			gain = shipping(cfg, pattern, start, since)
		}
	case "commands":
		obs = commands(cfg, regexp.MustCompile(m.Match), regexp.MustCompile(m.Avoid))
	case "random-split":
		return arms(cfg, m.Arms, regexp.MustCompile(m.Match))
	case "none":
	default:
		return Result{}, fmt.Errorf("unknown metric %q", m.Kind)
	}
	if err != nil {
		return Result{}, err
	}
	r := summarize(obs, start, since)
	r.Skill, r.Gain = skill, gain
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

func median(v []int) int {
	sort.Ints(v)
	if n := len(v); n%2 == 0 {
		return (v[n/2-1] + v[n/2]) / 2
	}
	return v[len(v)/2]
}
