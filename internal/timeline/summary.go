package timeline

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

// IdleGap is the shortest stretch between blocks that Summary reports as idle.
const IdleGap = 2 * time.Hour

// Summary returns the timeline of d as Markdown for a model to read (spec
// 005). It uses the same blocks as the page, so every record ID it names is
// on the page. Each day lists the active time, the blocks of each lane,
// the peak number of sessions open at once, the switches between lanes and
// the idle stretches over IdleGap. Focus without a project is listed apart.
// Days and times are in the local zone.
func Summary(d Data, gap time.Duration) string {
	blocks := Cluster(d.Events, gap)
	var sb strings.Builder
	fmt.Fprintf(&sb, "# Timeline summary %s to %s\n\nBlock gap %s. Times are local. A block is the work of one project with no pause over the gap.\n",
		d.Since.Local().Format("2006-01-02"), d.Until.Local().Format("2006-01-02"), fmtDur(gap))

	days := map[time.Time][]Block{}
	for _, b := range blocks {
		k := midnight(b.Start)
		days[k] = append(days[k], b)
	}
	focusDays := map[time.Time][]Focus{}
	for _, f := range d.Focus {
		k := midnight(f.Start)
		focusDays[k] = append(focusDays[k], f)
	}
	var keys []time.Time
	seen := map[time.Time]bool{}
	for k := range days {
		keys, seen[k] = append(keys, k), true
	}
	for k := range focusDays {
		if !seen[k] {
			keys = append(keys, k)
		}
	}
	if len(keys) == 0 {
		sb.WriteString("\nNo activity in the window.\n")
		return sb.String()
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i].Before(keys[j]) })

	for _, k := range keys {
		fmt.Fprintf(&sb, "\n## %s\n\n", k.Format("2006-01-02 Mon"))
		bs := days[k]
		if len(bs) == 0 {
			sb.WriteString("- No blocks.\n")
		} else {
			daySummary(&sb, bs, gap)
		}
		if fs := focusDays[k]; len(fs) > 0 {
			focusLines(&sb, fs)
		}
	}
	return sb.String()
}

// daySummary writes the lines of one day with blocks.
func daySummary(sb *strings.Builder, bs []Block, gap time.Duration) {
	merged := union(bs)
	var active time.Duration
	for _, m := range merged {
		active += m[1].Sub(m[0])
	}
	fmt.Fprintf(sb, "- Active %s between %s and %s, in %d blocks.\n", fmtDur(active),
		hm(merged[0][0]), hm(merged[len(merged)-1][1]), len(bs))
	if len(merged) > 1 {
		var idle []string
		for i := 1; i < len(merged); i++ {
			if g := merged[i][0].Sub(merged[i-1][1]); g > IdleGap {
				idle = append(idle, fmt.Sprintf("%s to %s (%s)", hm(merged[i-1][1]), hm(merged[i][0]), fmtDur(g)))
			}
		}
		if len(idle) > 0 {
			fmt.Fprintf(sb, "- Idle over %s: %s.\n", fmtDur(IdleGap), strings.Join(idle, "; "))
		}
	}

	// A session that continues into a later block is in several blocks.
	var events []Event
	counted := map[string]bool{}
	for _, b := range bs {
		for _, e := range b.Events {
			if !counted[e.ID] {
				counted[e.ID] = true
				events = append(events, e)
			}
		}
	}
	if n, from, to, ids := peakSessions(events, gap); n > 1 {
		fmt.Fprintf(sb, "- Peak: %d sessions open at once, %s to %s (%s).\n", n, hm(from), hm(to), strings.Join(ids, ", "))
	} else {
		sb.WriteString("- Peak: one session at a time.\n")
	}
	if sw, order := switches(bs); sw > 0 {
		fmt.Fprintf(sb, "- Switches between projects: %d (%s).\n", sw, order)
	} else {
		sb.WriteString("- Switches between projects: 0.\n")
	}

	sb.WriteString("\nBlocks:\n\n")
	for _, b := range bs {
		var ss, cont, cs, failed []string
		for _, e := range b.Events {
			switch {
			case e.Kind == Session && firstRunIn(e, b, gap):
				ss = append(ss, e.ID)
			case e.Kind == Session:
				cont = append(cont, e.ID)
			case e.Kind == Commit:
				cs = append(cs, e.ID)
			case e.Failed:
				failed = append(failed, e.ID)
			}
		}
		line := fmt.Sprintf("- %s %s-%s (%s)", b.Lane, hm(b.Start), hm(b.End), fmtDur(b.End.Sub(b.Start)))
		for _, part := range []struct {
			label string
			ids   []string
		}{{"sessions", ss}, {"continued", cont}, {"commits", cs}, {"failed git", failed}} {
			if len(part.ids) > 0 {
				line += fmt.Sprintf("; %s %s", part.label, strings.Join(part.ids, ", "))
			}
		}
		sb.WriteString(line + "\n")
	}
}

// firstRunIn reports whether the block holds the first activity run of the
// session, that is where it counts as started rather than continued.
func firstRunIn(e Event, b Block, gap time.Duration) bool {
	sp := e.Spans(gap)
	return !sp[0][0].Before(b.Start) && !sp[0][0].After(b.End)
}

// union merges the time spans of the blocks into disjoint intervals.
func union(bs []Block) [][2]time.Time {
	spans := make([][2]time.Time, 0, len(bs))
	for _, b := range bs {
		spans = append(spans, [2]time.Time{b.Start, b.End})
	}
	sort.Slice(spans, func(i, j int) bool { return spans[i][0].Before(spans[j][0]) })
	var out [][2]time.Time
	for _, s := range spans {
		if n := len(out); n > 0 && !s[0].After(out[n-1][1]) {
			if s[1].After(out[n-1][1]) {
				out[n-1][1] = s[1]
			}
			continue
		}
		out = append(out, s)
	}
	return out
}

// peakSessions returns the largest number of sessions in an activity run at
// once, the first stretch it lasted and the IDs of the sessions in it.
func peakSessions(events []Event, gap time.Duration) (n int, from, to time.Time, ids []string) {
	type edge struct {
		t     time.Time
		delta int
		id    string
	}
	var edges []edge
	for _, e := range events {
		if e.Kind != Session {
			continue
		}
		for _, sp := range e.Spans(gap) {
			edges = append(edges, edge{sp[0], 1, e.ID}, edge{sp[1], -1, e.ID})
		}
	}
	// At one instant an end sorts before a start, so touching runs do not overlap.
	sort.SliceStable(edges, func(i, j int) bool {
		if !edges[i].t.Equal(edges[j].t) {
			return edges[i].t.Before(edges[j].t)
		}
		return edges[i].delta < edges[j].delta
	})
	open := map[string]int{}
	cur := 0
	for i, ed := range edges {
		cur += ed.delta
		open[ed.id] += ed.delta
		if cur > n {
			n, from = cur, ed.t
			to = ed.t
			if i+1 < len(edges) {
				to = edges[i+1].t
			}
			ids = ids[:0]
			for id, c := range open {
				if c > 0 {
					ids = append(ids, id)
				}
			}
			sort.Strings(ids)
		}
	}
	return n, from, to, ids
}

// switches counts the changes of lane between consecutive blocks by start
// time, and returns the lanes in that order with repeats collapsed.
func switches(bs []Block) (int, string) {
	var order []string
	for _, b := range bs {
		if len(order) == 0 || order[len(order)-1] != b.Lane {
			order = append(order, b.Lane)
		}
	}
	return len(order) - 1, strings.Join(order, " > ")
}

// focusLines writes the focus stretches of a day, which have no project, as
// the total time per app.
func focusLines(sb *strings.Builder, fs []Focus) {
	total := map[string]time.Duration{}
	count := map[string]int{}
	for _, f := range fs {
		total[f.App] += f.End.Sub(f.Start)
		count[f.App] += len(f.IDs)
	}
	apps := make([]string, 0, len(total))
	for a := range total {
		apps = append(apps, a)
	}
	sort.Slice(apps, func(i, j int) bool {
		if total[apps[i]] != total[apps[j]] {
			return total[apps[i]] > total[apps[j]]
		}
		return apps[i] < apps[j]
	})
	sb.WriteString("\nFocus time, with no project (any link to a project is an inference):\n\n")
	for _, a := range apps {
		fmt.Fprintf(sb, "- %s %s (%d records)\n", a, fmtDur(total[a]), count[a])
	}
}

func hm(t time.Time) string { return t.Local().Format("15:04") }
