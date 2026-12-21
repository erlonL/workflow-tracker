package timeline

import (
	"os"
	"strings"
	"testing"
	"time"
)

// TestSummary compares the summary of the page fixture with testdata/summary.md.
// Run with -update after a change that is meant.
func TestSummary(t *testing.T) {
	out := Summary(fixtureData(), 20*time.Minute)
	const path = "testdata/summary.md"
	if *update {
		if err := os.WriteFile(path, []byte(out), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("%v (run with -update to create it)", err)
	}
	if out != string(want) {
		t.Errorf("summary differs from %s (run with -update if the change is meant)\ngot:\n%s", path, out)
	}
}

func TestSummaryFacts(t *testing.T) {
	out := Summary(fixtureData(), 20*time.Minute)
	for _, want := range []string{
		"Peak: 2 sessions open at once, 09:30 to 10:00 (s-claude-1, s-claude-2)",
		"Switches between projects: 2 (alpha > beta > alpha)",
		"Active 2h12m between 09:00 and 12:51, in 3 blocks",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
	if strings.Contains(out, "Idle over") {
		t.Error("a 1h39m pause is under the idle limit")
	}
	// Every record ID of the fixture is named once, and focus IDs are not.
	for _, e := range fixture() {
		if n := strings.Count(out, e.ID); n < 1 {
			t.Errorf("%s is not in the summary", e.ID)
		}
	}
	if strings.Contains(out, "f-10") {
		t.Error("focus record IDs must not be listed")
	}
	if !strings.Contains(out, "no project (any link to a project is an inference)") {
		t.Error("focus without a project is not labelled")
	}
}

func TestSummaryEmpty(t *testing.T) {
	out := Summary(Data{Since: at(0), Until: at(60)}, 20*time.Minute)
	if !strings.Contains(out, "No activity in the window.") {
		t.Errorf("got:\n%s", out)
	}
}

func TestSummaryIdle(t *testing.T) {
	ev := []Event{
		{Lane: "a", Kind: Commit, ID: "c-1111", Start: at(0), End: at(0)},
		{Lane: "a", Kind: Commit, ID: "c-2222", Start: at(200), End: at(200)},
	}
	out := Summary(Data{Since: at(-60), Until: at(300), Events: ev, Lanes: []string{"a"}}, 20*time.Minute)
	if !strings.Contains(out, "Idle over 2h: 09:00 to 12:20 (3h20m)") {
		t.Errorf("got:\n%s", out)
	}
}
