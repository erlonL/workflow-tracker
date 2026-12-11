package transcripts

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"
)

// TestSmokeArchive digests every archived main transcript when
// WT_SMOKE_DIR is set. It is a manual check, not part of normal runs.
func TestSmokeArchive(t *testing.T) {
	dir := os.Getenv("WT_SMOKE_DIR")
	if dir == "" {
		t.Skip("WT_SMOKE_DIR not set")
	}
	var files []string
	filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(p, ".jsonl") && !strings.Contains(p, "/subagents/") {
			files = append(files, p)
		}
		return nil
	})
	sort.Strings(files)
	if dump := os.Getenv("WT_SMOKE_DUMP"); dump != "" {
		events, _, _ := BuildEvents(dump)
		for _, e := range events {
			end := "?"
			if e.End != nil {
				end = e.End.Sub(e.Start).Round(time.Second).String()
			}
			t.Logf("%s %s %-9s %-8s %-12s %s %v", e.Start.Format("15:04:05"), end, e.Actor, e.Activity, e.ID, e.Object, e.Attrs)
		}
		return
	}
	var rawTotal, outTotal int64
	counts := map[string]int{}
	start := time.Now()
	logs := map[string][]Event{}
	for _, p := range files {
		fi, _ := os.Stat(p)
		events, bad, err := BuildEvents(p)
		if err != nil {
			t.Errorf("%s: %v", p, err)
			continue
		}
		var sb strings.Builder
		WriteEventsJSONL(&sb, events)
		logs[p] = events
		rawTotal += fi.Size()
		outTotal += int64(sb.Len())
		for _, e := range events {
			counts[e.Activity]++
		}
		if len(bad) > 0 {
			t.Logf("%s: %d bad lines", filepath.Base(p), len(bad))
		}
	}
	t.Logf("%d files, raw %.1f MB -> event log %.2f MB (%.1f%%), %v", len(files), float64(rawTotal)/1e6, float64(outTotal)/1e6, 100*float64(outTotal)/float64(rawTotal), time.Since(start))
	t.Logf("activities: %v", counts)

	var all [][]Event
	for _, p := range files {
		all = append(all, logs[p])
	}
	base := SlowBaseline(all...)
	t.Logf("p90 baseline: %v", base)
	sigCount := map[string]int{}
	var renderTotal, renderMax int
	over := 0
	sample := map[string][]string{}
	for _, p := range files {
		evs := logs[p]
		if len(evs) == 0 {
			continue
		}
		sigs := Signals(evs, base)
		out := Render(evs, nil, sigs, Header{Session: filepath.Base(p), Project: "x"})
		renderTotal += len(out)
		if len(out) > renderMax {
			renderMax = len(out)
		}
		if len(out) > RenderBudget+4096 {
			over++
		}
		byID := map[string]Event{}
		for _, e := range evs {
			byID[e.ID] = e
		}
		for _, sg := range sigs {
			kind := strings.SplitN(sg.Key, ":", 2)[0]
			sigCount[kind]++
			var parts []string
			for _, id := range sg.IDs {
				e := byID[id]
				parts = append(parts, e.Start.Format("15:04:05")+" "+e.Actor+" "+e.Activity+" "+e.Object)
				if len(parts) == 3 {
					break
				}
			}
			sample[kind] = append(sample[kind], sg.Key+" :: "+strings.Join(parts, " || "))
		}
	}
	t.Logf("rendered digests: total %.2f MB, max %d bytes, over budget %d; signals %v", float64(renderTotal)/1e6, renderMax, over, sigCount)
	if os.Getenv("WT_SMOKE_SIGNALS") != "" {
		for kind, list := range sample {
			step := len(list)/4 + 1
			for i := 0; i < len(list); i += step {
				t.Logf("SAMPLE %s | %s", kind, list[i])
			}
		}
	}
}
