package timeline

import (
	"bytes"
	"flag"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"
)

var update = flag.Bool("update", false, "rewrite the golden file")

// TestMain pins the local zone, so the page's times do not depend on the machine.
func TestMain(m *testing.M) {
	time.Local = time.UTC
	os.Exit(m.Run())
}

var t0 = time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC)

func at(min int) time.Time { return t0.Add(time.Duration(min) * time.Minute) }

func fixture() []Event {
	return []Event{
		// alpha: two overlapping sessions with commits, then a later one.
		{Lane: "alpha", Kind: Session, ID: "s-claude-1", Start: at(0), End: at(90)},
		{Lane: "alpha", Kind: Session, ID: "s-claude-2", Start: at(30), End: at(60)},
		{Lane: "alpha", Kind: Commit, ID: "c-aaa1", Start: at(45), End: at(45)},
		{Lane: "alpha", Kind: Commit, ID: "c-aaa2", Start: at(100), End: at(100)}, // 10m after the session: same block
		{Lane: "alpha", Kind: Git, ID: "g-1", Start: at(101), End: at(101), Failed: true},
		{Lane: "alpha", Kind: Session, ID: "s-claude-3", Start: at(200), End: at(230)}, // 99m gap: new block
		{Lane: "alpha", Kind: Commit, ID: "c-aaa3", Start: at(231), End: at(231)},
		// beta overlaps alpha in time but stays on its own lane.
		{Lane: "beta", Kind: Commit, ID: "c-bbb1", Start: at(20), End: at(20)},
		{Lane: "beta", Kind: Commit, ID: "c-bbb2", Start: at(35), End: at(35)},
	}
}

func TestCluster(t *testing.T) {
	bs := Cluster(fixture(), 20*time.Minute)
	if len(bs) != 3 {
		t.Fatalf("got %d blocks, want 3: %+v", len(bs), bs)
	}
	a := bs[0]
	if a.Lane != "alpha" || a.Sessions != 2 || a.Commits != 2 || a.Failed != 1 || !a.End.Equal(at(101)) {
		t.Errorf("first alpha block = %s sess=%d commits=%d failed=%d end=%s", a.Lane, a.Sessions, a.Commits, a.Failed, a.End)
	}
	if bs[1].Lane != "beta" || bs[1].Commits != 2 {
		t.Errorf("beta block = %+v", bs[1])
	}
	if bs[2].Lane != "alpha" || bs[2].Sessions != 1 || bs[2].Commits != 1 {
		t.Errorf("second alpha block = %+v", bs[2])
	}
	// A wide gap merges alpha into one block.
	if n := len(Cluster(fixture(), 2*time.Hour)); n != 2 {
		t.Errorf("gap 2h: got %d blocks, want 2", n)
	}
	// A session open 10h with activity at both ends is two blocks. It counts
	// as a session where it starts and as a continuation in the later block,
	// so the sessions column adds up to the number of sessions.
	long := Event{Lane: "gamma", Kind: Session, ID: "s-claude-9", Start: at(0), End: at(600),
		Marks: []time.Time{at(0), at(10), at(25), at(590), at(600)}}
	bs = Cluster([]Event{long}, 20*time.Minute)
	if len(bs) != 2 || bs[0].Sessions != 1 || bs[0].Continued != 0 || bs[1].Sessions != 0 || bs[1].Continued != 1 || !bs[0].End.Equal(at(25)) {
		t.Errorf("long session with marks: %+v", bs)
	}
	long.Marks = nil
	if n := len(Cluster([]Event{long}, 20*time.Minute)); n != 1 {
		t.Errorf("long session without marks: got %d blocks, want 1", n)
	}
	if n := len(Cluster(nil, time.Hour)); n != 0 {
		t.Errorf("no events: got %d blocks", n)
	}
}

func TestSessionsAddUp(t *testing.T) {
	long := Event{Lane: "alpha", Kind: Session, ID: "s-claude-9", Start: at(0), End: at(900),
		Marks: []time.Time{at(0), at(10), at(500), at(510), at(890)}} // three runs, bridged by nothing
	events := append(fixture(), long)
	want := 0
	for _, e := range events {
		if e.Kind == Session {
			want++
		}
	}
	for _, gap := range []time.Duration{10 * time.Minute, 20 * time.Minute, time.Hour, 3 * time.Hour} {
		got := 0
		for _, b := range Cluster(events, gap) {
			got += b.Sessions
		}
		if got != want {
			t.Errorf("gap %s: sessions column adds up to %d, want %d", gap, got, want)
		}
	}
}

func fixtureData() Data {
	return Data{Since: at(-60 * 24), Until: at(60 * 24), Events: fixture(), Lanes: []string{"alpha", "beta", "gamma"},
		Gaps:  []string{"repository gamma: git log: exit status 128"},
		Focus: []Focus{{Start: at(5), End: at(40), App: "zed", IDs: []string{"f-10", "f-11", "f-12"}}}}
}

func render(t *testing.T, d Data) string {
	t.Helper()
	var buf bytes.Buffer
	if err := Render(&buf, d, 20*time.Minute); err != nil {
		t.Fatal(err)
	}
	return buf.String()
}

func TestRender(t *testing.T) {
	out := render(t, fixtureData())
	for _, e := range fixture() {
		if n := strings.Count(out, `data-id="`+e.ID+`"`); n != 1 {
			t.Errorf("%s drawn %d times, want once", e.ID, n)
		}
	}
	// Each solid run of a session carries the session ID in data-session, so
	// a viewer that embeds the page can make the visible part clickable. It is
	// not data-id, which stays unique per record.
	for _, e := range fixture() {
		if e.Kind != Session {
			continue
		}
		if n := strings.Count(out, `class="run" data-session="`+e.ID+`"`); n < 1 {
			t.Errorf("%s has no run line with data-session", e.ID)
		}
	}
	if strings.Contains(out, "http") {
		t.Error("output references http")
	}
	if !strings.Contains(out, "repository gamma") || !strings.Contains(out, ">gamma</div>") {
		t.Error("unreadable repository is not listed as a gap and an empty lane")
	}
	// Two idle spans over 4h (before and after the activity) are collapsed.
	if n := strings.Count(out, `class="brk"`); n != 2 {
		t.Errorf("got %d collapsed spans, want 2", n)
	}
	if n := strings.Count(out, `class="band"`); n != 3 {
		t.Errorf("got %d blocks, want 3", n)
	}
}

// TestGolden compares the page for the fixture with testdata/fixture.html.
// Run with -update after a change to the page that is meant.
func TestGolden(t *testing.T) {
	out := render(t, fixtureData())
	const path = "testdata/fixture.html"
	if *update {
		if err := os.MkdirAll("testdata", 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(out), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("%v (run with -update to create it)", err)
	}
	if out != string(want) {
		t.Errorf("page differs from %s (run with -update if the change is meant)", path)
	}
}

var citeRe = regexp.MustCompile(`\b[scgf]-[A-Za-z0-9][A-Za-z0-9_-]*`)

// missing returns the record IDs the report cites that the page does not carry.
func missing(report, page string) []string {
	var out []string
	seen := map[string]bool{}
	for _, id := range citeRe.FindAllString(report, -1) {
		if seen[id] {
			continue
		}
		seen[id] = true
		// An ID counts only as a whole token: c-aaa1 is not found in c-aaa10.
		if !regexp.MustCompile(`(^|[^A-Za-z0-9_-])` + regexp.QuoteMeta(id) + `($|[^A-Za-z0-9_-])`).MatchString(page) {
			out = append(out, id)
		}
	}
	return out
}

func TestCitedIDsAreOnThePage(t *testing.T) {
	page := render(t, fixtureData())
	report := "Friction in s-claude-1 and s-claude-3, after c-aaa2 (see g-1).\nFocus f-11 sat in the middle of an interval. `c-bbb2`."
	if m := missing(report, page); len(m) != 0 {
		t.Errorf("cited IDs missing from the page: %v", m)
	}
	if m := missing("see c-aaa and f-99", page); len(m) != 2 {
		t.Errorf("an ID that is only a prefix, or absent, must be reported: %v", m)
	}
}

func TestBreakLabelDoesNotMeetHourLabels(t *testing.T) {
	out := render(t, fixtureData())
	y := func(class string) []string {
		var ys []string
		for _, m := range regexp.MustCompile(`class="`+class+`" x="[\d.]+" y="([\d.]+)"`).FindAllStringSubmatch(out, -1) {
			ys = append(ys, m[1])
		}
		return ys
	}
	brk, tick := y("brkl"), y("tickl")
	if len(brk) == 0 || len(tick) == 0 {
		t.Fatalf("fixture draws %d fold labels and %d hour labels", len(brk), len(tick))
	}
	if brk[0] == tick[0] {
		t.Errorf("fold label and hour labels share the row y=%s", brk[0])
	}
}

func TestFitLabel(t *testing.T) {
	b := Block{Lane: "alpha", Start: at(0), End: at(30), Sessions: 2, Commits: 3}
	for _, c := range []struct {
		w    float64
		want string
	}{
		{300, "alpha · 30m · 2 sess · 3 commits"},
		{100, "alpha · 30m"},
		{50, "30m"},
		{20, ""},
	} {
		if got := fitLabel(b, c.w); got != c.want {
			t.Errorf("width %.0f: got %q, want %q", c.w, got, c.want)
		}
	}
	// The width counts characters, not bytes: each "·" is one.
	if got, want := textWidth("a · b"), 5*5.5+10; got != want {
		t.Errorf("textWidth = %.1f, want %.1f", got, want)
	}
	b.Continued = 1
	if !strings.Contains(blockLabel(b), "+1 cont.") {
		t.Errorf("label hides the continued session: %s", blockLabel(b))
	}
}
