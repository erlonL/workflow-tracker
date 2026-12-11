package transcripts

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"
)

// Signal is a friction candidate found by a deterministic rule. IDs are the
// event handles it rests on. Signals are heuristics; the retro judges them.
type Signal struct {
	Key  string
	IDs  []string
	Note string
}

const (
	correctionWindow = 120 * time.Second
	retryWindow      = 10 * time.Minute
	rephraseWindow   = 120 * time.Second
	slowFloor        = 60 * time.Second
	loopMin          = 5
	rereadMin        = 3
)

var (
	correctionRe = regexp.MustCompile(`(?i)^\s*(no(,|\.|!|\s*$)|no\s+(that|this|not|don't|use|wait|stop)|not\s+(that|this|what|like)|don't|dont|stop|wrong|revert|undo|instead)`)
	quotedRe     = regexp.MustCompile(`"[^"]*"|'[^']*'`)
	numRe        = regexp.MustCompile(`\d+`)
	pathTokRe    = regexp.MustCompile(`\S*/\S*`)
	wordRe       = regexp.MustCompile(`^\p{L}+$`)
)

// slowActivity lists the activities whose duration is machine time. Asking
// the user, planning and delegating wait on a human or run in the background.
var slowActivity = map[string]bool{ActRead: true, ActEdit: true, ActRun: true, ActTest: true, ActGit: true, ActOther: true}

// imageExt marks files that are re-read legitimately after each change.
var imageExt = regexp.MustCompile(`(?i)\.(png|jpe?g|gif|webp|svg)$`)

// normCmd reduces a command line so that repeats of the same command with
// different paths, numbers or quoted arguments compare equal.
func normCmd(cmd string) string {
	s := strings.ToLower(cmd)
	s = quotedRe.ReplaceAllString(s, `"_"`)
	s = pathTokRe.ReplaceAllString(s, "<p>")
	s = numRe.ReplaceAllString(s, "N")
	return strings.Join(strings.Fields(s), " ")
}

// cmdKey is the display form of a normalised command.
func cmdKey(norm string) string {
	if len(norm) > 60 {
		return norm[:60]
	}
	return norm
}

func isCmd(e Event) bool {
	return e.Activity == ActRun || e.Activity == ActTest || e.Activity == ActGit
}

// SlowBaseline returns the p90 duration per activity over the events of
// several sessions, for Signals.
func SlowBaseline(logs ...[]Event) map[string]time.Duration {
	by := map[string][]time.Duration{}
	for _, evs := range logs {
		for _, e := range evs {
			if e.End != nil && slowActivity[e.Activity] {
				by[e.Activity] = append(by[e.Activity], e.End.Sub(e.Start))
			}
		}
	}
	out := map[string]time.Duration{}
	for a, ds := range by {
		sort.Slice(ds, func(i, j int) bool { return ds[i] < ds[j] })
		out[a] = ds[(len(ds)*9)/10]
	}
	return out
}

// Signals applies the friction rules to one session's event log (before
// compaction). slow gives the per-activity p90 used by slow:<activity>; with
// a nil map only the 60 s floor applies. Signals come out in key order.
func Signals(events []Event, slow map[string]time.Duration) []Signal {
	by := map[string]*Signal{}
	add := func(key, note string, ids ...string) {
		s := by[key]
		if s == nil {
			s = &Signal{Key: key}
			by[key] = s
		}
		s.IDs = append(s.IDs, ids...)
		if note != "" {
			if s.Note != "" {
				s.Note += "; "
			}
			s.Note += note
		}
	}

	var lastAgent *Event
	var prevPrompt *Event
	interrupted := false // an interrupt since the previous user prompt
	for i := range events {
		e := &events[i]
		switch e.Activity {
		case ActInterrupt:
			interrupted = true
			add("interrupt", "", e.ID)
		case ActRejected:
			add("rejected:"+e.Object, "", e.ID)
		case ActIdle:
			note := ""
			if e.Lane != "" {
				note = e.ID + " in " + e.Lane
			}
			add("idle-long", note, e.ID)
		case ActPrompt:
			if e.Actor == "user" {
				if lastAgent != nil && correctionRe.MatchString(e.Object) {
					at := lastAgent.Start
					if lastAgent.End != nil {
						at = *lastAgent.End
					}
					if e.Start.Sub(at) <= correctionWindow {
						add("correction", "", e.ID)
					}
				}
				if prevPrompt != nil && e.Start.Sub(prevPrompt.Start) <= rephraseWindow &&
					(interrupted || overlap(prevPrompt.Object, e.Object) >= 0.8) {
					add("rephrase", "", prevPrompt.ID, e.ID)
				}
				prevPrompt, interrupted = e, false
			}
		}
		if e.Actor != "user" {
			lastAgent = e
		}
		if e.End != nil && slowActivity[e.Activity] {
			d := e.End.Sub(e.Start)
			limit := slowFloor
			if p := slow[e.Activity]; p > limit {
				limit = p
			}
			if d > limit {
				add("slow:"+e.Activity, "", e.ID)
			}
		}
	}

	// retry and loop: same normalised command.
	type run struct {
		id   string
		at   time.Time
		err  bool
		norm string
	}
	var cmds []run
	for _, e := range events {
		if isCmd(e) {
			cmds = append(cmds, run{e.ID, e.Start, e.Attrs["result"] == "err", normCmd(e.Object)})
		}
	}
	for i, c := range cmds {
		if !c.err {
			continue
		}
		for _, d := range cmds[i+1:] {
			if d.at.Sub(c.at) > retryWindow {
				break
			}
			if d.norm == c.norm {
				add("retry:"+cmdKey(c.norm), "", c.id, d.id)
				break
			}
		}
	}
	// loop: streaks of one command, broken by an edit or another command.
	streak := map[string][]string{}
	flush := func() {
		for n, ids := range streak {
			if len(ids) >= loopMin {
				add("loop:"+cmdKey(n), "", ids...)
			}
		}
		streak = map[string][]string{}
	}
	for _, e := range events {
		switch {
		case e.Activity == ActEdit:
			flush()
		case isCmd(e):
			n := normCmd(e.Object)
			for k := range streak {
				if k != n {
					delete(streak, k)
				}
			}
			streak[n] = append(streak[n], e.ID)
		}
	}
	flush()

	// reread: Read of one path ≥3 times with no edit of it between.
	reads := map[string][]string{}
	for _, e := range events {
		switch {
		case e.Activity == ActEdit:
			for k, ids := range reads {
				if strings.HasSuffix(k, "\x00"+e.Object) {
					if len(ids) >= rereadMin {
						add("reread:"+e.Object, "", ids...)
					}
					delete(reads, k)
				}
			}
		case e.Activity == ActRead && e.Attrs["tool"] == "Read" && !imageExt.MatchString(e.Object):
			k := e.Actor + "\x00" + e.Object
			reads[k] = append(reads[k], e.ID)
		}
	}
	for k, ids := range reads {
		if len(ids) >= rereadMin {
			add("reread:"+k[strings.Index(k, "\x00")+1:], "", ids...)
		}
	}

	keys := make([]string, 0, len(by))
	for k := range by {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out := make([]Signal, 0, len(keys))
	for _, k := range keys {
		sg := *by[k]
		seen := map[string]bool{}
		ids := sg.IDs[:0:0]
		for _, id := range sg.IDs {
			if !seen[id] {
				seen[id] = true
				ids = append(ids, id)
			}
		}
		sg.IDs = ids
		out = append(out, sg)
	}
	return out
}

// overlap is the Jaccard overlap of the plain words (letters only, so no
// paths, numbers or selectors) of a and b. Texts under 4 words give 0.
func overlap(a, b string) float64 {
	set := func(s string) map[string]bool {
		m := map[string]bool{}
		for _, w := range strings.Fields(strings.ToLower(s)) {
			if wordRe.MatchString(w) {
				m[w] = true
			}
		}
		return m
	}
	x, y := set(a), set(b)
	if len(x) < 4 || len(y) < 4 {
		return 0
	}
	inter := 0
	for w := range x {
		if y[w] {
			inter++
		}
	}
	return float64(inter) / float64(len(x)+len(y)-inter)
}

func (s Signal) String() string {
	out := fmt.Sprintf("%s ×%d: %s", s.Key, len(s.IDs), strings.Join(s.IDs, " "))
	if s.Note != "" {
		out += " (" + s.Note + ")"
	}
	return out
}
