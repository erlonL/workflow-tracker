package timeline

import (
	"fmt"
	"html"
	"io"
	"sort"
	"strings"
	"time"
	"unicode/utf8"
)

// Layout constants, in pixels.
const (
	pxPerHour = 110.0
	breakW    = 34.0 // width of a collapsed idle span
	idleBreak = 4 * time.Hour
	pad       = 15 * time.Minute // shown around activity
	axisH     = 46.0
	// breakLabelY puts a fold's duration above the hour labels (y = axisH-8),
	// so the two never overlap at the edge of a window.
	breakLabelY = 26.0
	trackH      = 13.0
	laneHead    = 30.0 // block label row above the lane line
	focusH      = 34.0
	labelW      = 150.0
)

var palette = []string{"#2f6fdf", "#d9622b", "#2a9d6f", "#9b4fd0", "#c23a63", "#a3891c", "#1f8fa8", "#6b6b6b"}

// seg is a span of the time axis: drawn to scale, or collapsed to breakW.
type seg struct {
	t0, t1 time.Time
	x0, w  float64
	broken bool
}

type axis struct {
	segs  []seg
	width float64
}

// newAxis draws activity to scale and collapses idle spans longer than
// idleBreak to a fixed-width break.
func newAxis(spans [][2]time.Time, since, until time.Time) axis {
	sort.Slice(spans, func(i, j int) bool { return spans[i][0].Before(spans[j][0]) })
	var merged [][2]time.Time
	for _, s := range spans {
		s[0], s[1] = s[0].Add(-pad), s[1].Add(pad)
		if s[0].Before(since) {
			s[0] = since
		}
		if s[1].After(until) {
			s[1] = until
		}
		if n := len(merged); n > 0 && s[0].Sub(merged[n-1][1]) <= idleBreak {
			if s[1].After(merged[n-1][1]) {
				merged[n-1][1] = s[1]
			}
			continue
		}
		merged = append(merged, s)
	}
	var a axis
	x := 0.0
	add := func(t0, t1 time.Time, broken bool) {
		w := t1.Sub(t0).Hours() * pxPerHour
		if broken {
			w = breakW
		}
		a.segs = append(a.segs, seg{t0, t1, x, w, broken})
		x += w
	}
	prev := since
	for _, m := range merged {
		if m[0].After(prev) {
			add(prev, m[0], true)
		}
		add(m[0], m[1], false)
		prev = m[1]
	}
	if until.After(prev) {
		add(prev, until, true)
	}
	a.width = x
	return a
}

func (a axis) x(t time.Time) float64 {
	for _, s := range a.segs {
		if t.Before(s.t1) || s == a.segs[len(a.segs)-1] {
			if t.Before(s.t0) {
				return s.x0
			}
			f := float64(t.Sub(s.t0)) / float64(s.t1.Sub(s.t0))
			if f > 1 {
				f = 1
			}
			return s.x0 + f*s.w
		}
	}
	return 0
}

// Render writes the timeline as one self-contained HTML file.
func Render(w io.Writer, d Data, gap time.Duration) error {
	blocks := Cluster(d.Events, gap)
	var spans [][2]time.Time
	for _, e := range d.Events {
		spans = append(spans, e.Spans(gap)...)
	}
	for _, f := range d.Focus {
		spans = append(spans, [2]time.Time{f.Start, f.End})
	}
	ax := newAxis(spans, d.Since, d.Until)
	color := map[string]string{}
	for i, l := range d.Lanes {
		color[l] = palette[i%len(palette)]
		if l == Unassigned {
			color[l] = "#888"
		}
	}

	// Session tracks: overlapping sessions of a lane stack below the line.
	track := map[string]int{}
	tracks := map[string]int{}
	for _, l := range d.Lanes {
		var ends []time.Time
		for _, e := range d.Events {
			if e.Lane != l || e.Kind != Session {
				continue
			}
			k := 0
			for k < len(ends) && e.Start.Before(ends[k]) {
				k++
			}
			if k == len(ends) {
				ends = append(ends, e.End)
			} else {
				ends[k] = e.End
			}
			track[e.ID] = k
		}
		tracks[l] = len(ends)
	}

	var svg, labels strings.Builder
	y := axisH
	laneY := map[string]float64{}
	laneTop := map[string]float64{}
	laneH := map[string]float64{}
	for _, l := range d.Lanes {
		h := laneHead + float64(tracks[l]+1)*trackH + 14
		laneTop[l], laneY[l], laneH[l] = y, y+laneHead, h
		y += h
	}
	focusTop := y
	if len(d.Focus) > 0 {
		y += focusH
	}
	height := y + 10
	width := ax.width + 20

	esc := html.EscapeString
	title := func(lines ...string) string { return "<title>" + esc(strings.Join(lines, "\n")) + "</title>" }
	local := func(t time.Time) string { return t.Local().Format("Mon 01-02 15:04") }

	// Axis: breaks, hour ticks, day rules.
	for _, s := range ax.segs {
		if s.broken {
			fmt.Fprintf(&svg, `<rect class="brk" x="%.1f" y="0" width="%.1f" height="%.1f"/>`, s.x0, s.w, height)
			fmt.Fprintf(&svg, `<text class="brkl" x="%.1f" y="%.1f">%s</text>`, s.x0+s.w/2, breakLabelY, esc(fmtDur(s.t1.Sub(s.t0))))
			continue
		}
		for h := s.t0.Truncate(time.Hour).Add(time.Hour); h.Before(s.t1); h = h.Add(time.Hour) {
			x := ax.x(h)
			fmt.Fprintf(&svg, `<line class="tick" x1="%.1f" x2="%.1f" y1="%.1f" y2="%.1f"/>`, x, x, axisH-4, height)
			fmt.Fprintf(&svg, `<text class="tickl" x="%.1f" y="%.1f">%s</text>`, x, axisH-8, h.Local().Format("15h"))
		}
	}
	for day := midnight(d.Since).AddDate(0, 0, 1); day.Before(d.Until); day = day.AddDate(0, 0, 1) {
		x := ax.x(day)
		fmt.Fprintf(&svg, `<line class="day" x1="%.1f" x2="%.1f" y1="0" y2="%.1f"/>`, x, x, height)
		fmt.Fprintf(&svg, `<text class="dayl" x="%.1f" y="14">%s</text>`, x+4, day.Format("Mon 02 Jan"))
	}

	// Blocks behind the lanes, and the compact bars of the cluster view.
	for i, b := range blocks {
		x1, x2 := ax.x(b.Start)-5, ax.x(b.End)+5
		c := color[b.Lane]
		tip := title(blockLabel(b), local(b.Start)+" – "+b.End.Local().Format("15:04"))
		fmt.Fprintf(&svg, `<g class="block" data-block="%d"><rect class="band" x="%.1f" y="%.1f" width="%.1f" height="%.1f" rx="5" fill="%s"/>%s</g>`,
			i, x1, laneTop[b.Lane]+3, x2-x1, laneH[b.Lane]-6, c, tip)
		fmt.Fprintf(&svg, `<g class="bar" data-block="%d"><rect x="%.1f" y="%.1f" width="%.1f" height="16" rx="8" fill="%s"/>%s</g>`,
			i, x1, laneY[b.Lane]-8, x2-x1, c, tip)
		// A label that does not fit its block is left to the tooltip.
		if label := fitLabel(b, x2-x1); label != "" {
			fmt.Fprintf(&svg, `<text class="bl" x="%.1f" y="%.1f">%s</text>`, x1+4, laneTop[b.Lane]+15, esc(label))
		}
	}

	// Lanes.
	for _, l := range d.Lanes {
		fmt.Fprintf(&svg, `<line class="lane" x1="0" x2="%.1f" y1="%.1f" y2="%.1f" stroke="%s"/>`, width, laneY[l], laneY[l], color[l])
		fmt.Fprintf(&labels, `<div class="ll" style="top:%.0fpx;height:%.0fpx"><span style="background:%s"></span>%s</div>`,
			laneTop[l], laneH[l], color[l], esc(l))
	}

	// Detail: sessions as branches, commits as nodes, git commands as marks.
	svg.WriteString(`<g class="detail">`)
	for _, e := range d.Events {
		c, ly := color[e.Lane], laneY[e.Lane]
		x1, x2 := ax.x(e.Start), ax.x(e.End)
		tip := title(e.ID, local(e.Start)+" – "+e.End.Local().Format("15:04")+" ("+fmtDur(e.End.Sub(e.Start))+")", e.Label)
		switch e.Kind {
		case Session:
			ty := ly + float64(track[e.ID]+1)*trackH
			if x2-x1 < 12 {
				x2 = x1 + 12
			}
			fmt.Fprintf(&svg, `<path class="sess" data-id="%s" stroke="%s" d="M%.1f %.1f C%.1f %.1f %.1f %.1f %.1f %.1f L%.1f %.1f C%.1f %.1f %.1f %.1f %.1f %.1f">%s</path>`,
				esc(e.ID), c, x1, ly, x1+5, ly, x1+1, ty, x1+6, ty, x2-6, ty, x2-1, ty, x2-5, ly, x2, ly, tip)
			// Activity runs are solid; the rest of the branch is idle.
			for _, r := range e.Spans(gap) {
				a, b := ax.x(r[0]), ax.x(r[1])
				fmt.Fprintf(&svg, `<line class="run" data-session="%s" stroke="%s" x1="%.1f" x2="%.1f" y1="%.1f" y2="%.1f">%s</line>`, esc(e.ID), c, a, max(b, a+2), ty, ty, tip)
			}
		case Commit:
			fmt.Fprintf(&svg, `<circle class="commit" data-id="%s" cx="%.1f" cy="%.1f" r="4.5" stroke="%s">%s</circle>`, esc(e.ID), x1, ly, c, tip)
		case Git:
			if e.Failed {
				fmt.Fprintf(&svg, `<path class="fail" data-id="%s" d="M%.1f %.1f l6 6 m0 -6 l-6 6">%s</path>`, esc(e.ID), x1-3, ly-16, tip)
			} else {
				fmt.Fprintf(&svg, `<line class="git" data-id="%s" x1="%.1f" x2="%.1f" y1="%.1f" y2="%.1f">%s</line>`, esc(e.ID), x1, x1, ly-11, ly-5, tip)
			}
		}
	}
	svg.WriteString(`</g>`)

	// Focus strip.
	if len(d.Focus) > 0 {
		apps := map[string]string{}
		fmt.Fprintf(&labels, `<div class="ll" style="top:%.0fpx;height:%.0fpx"><span style="background:#bbb"></span>focus (no project)</div>`, focusTop, focusH)
		for _, f := range d.Focus {
			c, ok := apps[f.App]
			if !ok {
				c = palette[(len(apps)+3)%len(palette)]
				apps[f.App] = c
			}
			x1, x2 := ax.x(f.Start), ax.x(f.End)
			first, last := "", ""
			if n := len(f.IDs); n > 0 {
				first, last = f.IDs[0], f.IDs[n-1]
			}
			// data-ids lists every record inside the interval, so a record
			// cited in the middle of one can still be found.
			fmt.Fprintf(&svg, `<rect class="focus" data-id="%s" data-ids="%s" x="%.1f" y="%.1f" width="%.1f" height="12" fill="%s">%s</rect>`,
				esc(first), esc(strings.Join(f.IDs, " ")), x1, focusTop+11, max(x2-x1, 1), c,
				title(f.App, local(f.Start)+" – "+f.End.Local().Format("15:04")+" ("+fmtDur(f.End.Sub(f.Start))+")", first+" … "+last))
		}
	}

	var sessions, commits, failed int
	for _, e := range d.Events {
		switch {
		case e.Kind == Session:
			sessions++
		case e.Kind == Commit:
			commits++
		case e.Failed:
			failed++
		}
	}

	var table strings.Builder
	for _, b := range blocks {
		var ids []string
		for _, e := range b.Events {
			ids = append(ids, esc(e.ID))
		}
		cont := ""
		if b.Continued > 0 {
			cont = fmt.Sprintf(` <span class="cont">+%d continued</span>`, b.Continued)
		}
		fmt.Fprintf(&table, `<tr data-block="%d"><td><span class="sw" style="background:%s"></span>%s</td><td>%s – %s</td><td>%s</td><td>%d%s</td><td>%d</td><td>%d</td><td><details><summary>%d records</summary>%s</details></td></tr>`,
			indexOf(blocks, b), color[b.Lane], esc(b.Lane), local(b.Start), b.End.Local().Format("15:04"),
			fmtDur(b.End.Sub(b.Start)), b.Sessions, cont, b.Commits, b.Failed, len(b.Events), strings.Join(ids, " "))
	}

	var sens strings.Builder
	for _, g := range []time.Duration{10 * time.Minute, 20 * time.Minute, 30 * time.Minute, 45 * time.Minute, 60 * time.Minute, 120 * time.Minute} {
		mark := ""
		if g == gap {
			mark = ` class="cur"`
		}
		fmt.Fprintf(&sens, `<td%s>%s: %d</td>`, mark, fmtDur(g), len(Cluster(d.Events, g)))
	}

	var gaps strings.Builder
	for _, g := range d.Gaps {
		gaps.WriteString("<li>" + esc(g) + "</li>")
	}
	if len(d.Gaps) == 0 {
		gaps.WriteString("<li>none</li>")
	}

	_, err := fmt.Fprintf(w, page,
		esc(d.Since.Local().Format("2006-01-02")), esc(d.Until.Local().Format("2006-01-02")),
		esc(d.Since.Local().Format("2006-01-02 15:04")), esc(d.Until.Local().Format("2006-01-02 15:04")),
		len(d.Lanes), len(blocks), fmtDur(gap), sessions, commits, failed, sens.String(),
		height, labels.String(), width, height, width, height, svg.String(),
		table.String(), gaps.String())
	return err
}

func indexOf(bs []Block, b Block) int {
	for i := range bs {
		if bs[i].Lane == b.Lane && bs[i].Start.Equal(b.Start) {
			return i
		}
	}
	return -1
}

func blockLabel(b Block) string {
	sess := fmt.Sprintf("%d sess", b.Sessions)
	if b.Continued > 0 {
		sess += fmt.Sprintf(" +%d cont.", b.Continued)
	}
	return fmt.Sprintf("%s · %s · %s · %d commits", b.Lane, fmtDur(b.End.Sub(b.Start)), sess, b.Commits)
}

// textWidth estimates the width of a 10.5px semibold label. Headless Chrome
// measures 5.0 to 5.6 px per character on system-ui, 7 for a short duration;
// 5.5 px per character plus 10 px stays above that for the labels drawn here.
func textWidth(s string) float64 { return float64(utf8.RuneCountInString(s))*5.5 + 10 }

// fitLabel returns the longest of the full label, "project · length" and the
// length alone that fits in w pixels, or "" when none does.
func fitLabel(b Block, w float64) string {
	d := fmtDur(b.End.Sub(b.Start))
	for _, l := range []string{blockLabel(b), b.Lane + " · " + d, d} {
		if textWidth(l) <= w {
			return l
		}
	}
	return ""
}

func midnight(t time.Time) time.Time {
	t = t.Local()
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.Local)
}

func fmtDur(d time.Duration) string {
	d = d.Round(time.Minute)
	if d < time.Hour {
		return fmt.Sprintf("%dm", int(d.Minutes()))
	}
	if m := int(d.Minutes()) % 60; m != 0 {
		return fmt.Sprintf("%dh%02dm", int(d.Hours()), m)
	}
	return fmt.Sprintf("%dh", int(d.Hours()))
}

const page = `<!doctype html>
<html lang="en"><head><meta charset="utf-8">
<title>Workflow timeline %s – %s</title>
<style>
body{font:13px/1.4 system-ui,sans-serif;margin:0;color:#222;background:#fafaf8}
header{padding:14px 18px 6px}
h1{font-size:17px;margin:0 0 4px}
.meta{color:#555}
.ctl{margin:8px 0;display:flex;gap:14px;align-items:center;flex-wrap:wrap}
.ctl button{font:inherit;padding:3px 10px;border:1px solid #bbb;background:#fff;border-radius:4px;cursor:pointer}
.ctl button.on{background:#222;color:#fff;border-color:#222}
table.sens td{padding:1px 8px;color:#666}
table.sens td.cur{color:#000;font-weight:600}
.wrap{display:flex;border-top:1px solid #ddd;border-bottom:1px solid #ddd;background:#fff}
.labels{position:relative;width:150px;flex:none;border-right:1px solid #ddd;background:#fff}
.ll{position:absolute;left:0;right:0;display:flex;align-items:center;gap:6px;padding-left:10px;font-weight:600;border-top:1px solid #f0f0f0;box-sizing:border-box}
.ll span,.sw{display:inline-block;width:9px;height:9px;border-radius:50%%}
.scroll{overflow-x:auto;flex:1}
svg text{font-size:10.5px;fill:#555}
.brk{fill:url(#hatch)}
.brkl{text-anchor:middle;fill:#999!important}
.tick{stroke:#eee}
.tickl{text-anchor:middle;fill:#aaa!important}
.day{stroke:#999;stroke-dasharray:3 3}
.dayl{font-weight:600;fill:#333!important}
.lane{stroke-width:2.5;opacity:.85}
.band{opacity:.09}
.block:hover .band,.block.hl .band{opacity:.22}
.bl{font-weight:600;fill:#333!important;pointer-events:none}
.bar{display:none}
.sess{fill:none;stroke-width:1.5;opacity:.6;stroke-dasharray:2 3}
.sess:hover{stroke-width:3;opacity:1}
.run{stroke-width:4;stroke-linecap:round}
.commit{fill:#fff;stroke-width:2.5}
.commit:hover{r:7}
.git{stroke:#999;stroke-width:1.5}
.fail{stroke:#d22;stroke-width:2;fill:none}
.focus{opacity:.75}
body.clusters .detail,body.clusters .band{display:none}
body.clusters .bar{display:inline}
main{padding:10px 18px 30px}
table.blocks{border-collapse:collapse;width:100%%}
table.blocks th,table.blocks td{text-align:left;padding:4px 8px;border-bottom:1px solid #eee;vertical-align:top}
table.blocks tr:hover,table.blocks tr.hl{background:#f3f1ea;cursor:pointer}
.cont{color:#888;font-size:11px}
details summary{cursor:pointer;color:#555}
details{font:11px ui-monospace,monospace;word-break:break-all}
h2{font-size:14px;margin:18px 0 6px}
</style></head><body>
<header>
<h1>Workflow timeline</h1>
<div class="meta">%s → %s · %d lanes · %d blocks (gap %s) · %d sessions · %d commits · %d failed git commands</div>
<div class="ctl">
<span><button id="v-graph" class="on">Graph</button> <button id="v-clusters">Clusters</button></span>
<span>Blocks by gap:</span><table class="sens"><tr>%s</tr></table>
</div>
</header>
<div class="wrap">
<div class="labels" style="height:%.0fpx">%s</div>
<div class="scroll"><svg width="%.0f" height="%.0f" viewBox="0 0 %.0f %.0f">
<defs><pattern id="hatch" width="6" height="6" patternUnits="userSpaceOnUse" patternTransform="rotate(45)"><rect width="6" height="6" fill="#f4f3ef"/><line x1="0" y1="0" x2="0" y2="6" stroke="#e2e0d8" stroke-width="2"/></pattern></defs>
%s
</svg></div>
</div>
<main>
<h2>Blocks</h2>
<table class="blocks"><thead><tr><th>Project</th><th>Span</th><th>Length</th><th>Sessions</th><th>Commits</th><th>Failed git</th><th>Records</th></tr></thead><tbody>%s</tbody></table>
<h2>Gaps</h2><ul>%s</ul>
</main>
<script>
const b=document.body,g=document.getElementById('v-graph'),c=document.getElementById('v-clusters');
g.onclick=()=>{b.classList.remove('clusters');g.classList.add('on');c.classList.remove('on')};
c.onclick=()=>{b.classList.add('clusters');c.classList.add('on');g.classList.remove('on')};
document.querySelectorAll('tr[data-block]').forEach(tr=>{
  const id=tr.dataset.block, el=()=>document.querySelector('.block[data-block="'+id+'"]');
  tr.onmouseenter=()=>el().classList.add('hl'); tr.onmouseleave=()=>el().classList.remove('hl');
  tr.onclick=()=>el().scrollIntoView({behavior:'smooth',inline:'center',block:'nearest'});
});
document.querySelectorAll('.block,.bar').forEach(g=>g.onclick=()=>{
  const tr=document.querySelector('tr[data-block="'+g.dataset.block+'"]');
  document.querySelectorAll('tr.hl').forEach(t=>t.classList.remove('hl'));
  tr.classList.add('hl'); tr.scrollIntoView({behavior:'smooth',block:'center'});
});
</script>
</body></html>
`
