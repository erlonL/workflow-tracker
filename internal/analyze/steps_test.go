package analyze

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

const stepsLong = "session-plan-continuation.jsonl" // 4 user messages
const stepsLongID = "9d95da1d-11b0-4c87-b033-467c9c50e349"

// TestRunRecordsStepsAndCovered checks that run.json lists every CLI step with
// its model, sizes and duration, and the sessions the run covered.
func TestRunRecordsStepsAndCovered(t *testing.T) {
	e := setup(t)
	p := e.archive(t, stepsLong, oldMtime)
	if err := Run(e.cfg, Options{NoWorkflow: true, Since: since0, Session: Model{Name: "haiku"}}); err != nil {
		t.Fatal(err)
	}
	rec := readRun(t, e.cfg, now0)
	var names []string
	for _, s := range rec.Steps {
		names = append(names, s.Step)
		if !s.OK || s.PromptBytes == 0 || s.OutputBytes == 0 || s.Started == "" || s.Seconds < 0 {
			t.Errorf("step %+v is incomplete", s)
		}
	}
	if got, want := strings.Join(names, ","), "retro "+stepsLongID+",subrun example-project,merge"; got != want {
		t.Errorf("steps = %s, want %s", got, want)
	}
	if rec.Steps[0].Model != "haiku" || rec.Steps[1].Model != "default" {
		t.Errorf("models = %s, %s", rec.Steps[0].Model, rec.Steps[1].Model)
	}
	if rec.Parallel != 1 {
		t.Errorf("parallel = %d, want 1", rec.Parallel)
	}
	key := strings.TrimSuffix(strings.TrimPrefix(filepath.Base(e.retroPath(t, p)), stepsLongID+"-"), ".md")
	if len(rec.Covered) != 1 || rec.Covered[0].ID != stepsLongID || rec.Covered[0].Key != key {
		t.Errorf("covered = %+v, want %s at %s", rec.Covered, stepsLongID, key)
	}
}

// TestFailedRunCoversNothing checks that a run whose merge fails records no
// covered sessions, so the next run analyzes them.
func TestFailedRunCoversNothing(t *testing.T) {
	e := setup(t)
	e.archive(t, stepsLong, oldMtime)
	t.Setenv("FAKE_FAIL", "/findings")
	if err := Run(e.cfg, Options{NoWorkflow: true, Since: since0}); err == nil {
		t.Fatal("Run succeeded with a failed merge")
	}
	if rec := readRun(t, e.cfg, now0); rec.Status != StatusFailed || len(rec.Covered) != 0 {
		t.Errorf("failed run.json = %+v", rec)
	}

	t.Setenv("FAKE_FAIL", "")
	now1 := now0.Add(time.Hour)
	setNow(t, now1)
	if err := Run(e.cfg, Options{NoWorkflow: true, Since: since0}); err != nil {
		t.Fatal(err)
	}
	if rec := readRun(t, e.cfg, now1); len(rec.Covered) != 1 {
		t.Errorf("second run covered %+v, want the session", rec.Covered)
	}
	s := read(t, filepath.Join(runDir(e.cfg, now1), "bundle", "example-project", "sessions.md"))
	if !strings.Contains(s, stepsLongID) {
		t.Errorf("second run left the session out: %s", s)
	}
}

// TestGrownSessionIsAnalyzedAgain checks that a covered session whose
// transcript changed is picked up by the next run.
func TestGrownSessionIsAnalyzedAgain(t *testing.T) {
	e := setup(t)
	p := e.archive(t, stepsLong, oldMtime)
	if err := Run(e.cfg, Options{NoWorkflow: true, Since: since0}); err != nil {
		t.Fatal(err)
	}
	now1 := now0.Add(24 * time.Hour)
	setNow(t, now1)
	if err := os.Chtimes(p, oldMtime.Add(time.Hour), oldMtime.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	before := len(e.calls(t))
	if err := Run(e.cfg, Options{NoWorkflow: true, Since: since0}); err != nil {
		t.Fatal(err)
	}
	var retros int
	for _, c := range e.calls(t)[before:] {
		if strings.HasPrefix(c.prompt(), observePrefix) {
			retros++
		}
	}
	if retros != 1 {
		t.Errorf("%d retros after the session changed, want 1", retros)
	}
	if s := read(t, filepath.Join(runDir(e.cfg, now1), "bundle", "example-project", "sessions.md")); !strings.Contains(s, stepsLongID) {
		t.Errorf("changed session missing from the bundle: %s", s)
	}
}

// slowClaude is a fake CLI that records how many copies run at once in
// $FAKE_CLAUDE_LOG/max.txt, one line per start.
const slowClaude = `#!/bin/sh
dir="$FAKE_CLAUDE_LOG"
cat > /dev/null
mkdir "$dir/live.$$"
ls "$dir" | grep -c '^live\.' >> "$dir/max.txt"
sleep 0.4
rmdir "$dir/live.$$"
echo output
`

// maxConcurrent runs the golden data folder with the given parallelism and
// returns the most CLI runs seen at once.
func maxConcurrent(t *testing.T, parallel int) int {
	t.Helper()
	e := setup(t)
	e.seedGolden(t)
	bin := strings.SplitN(os.Getenv("PATH"), string(os.PathListSeparator), 2)[0]
	if err := os.WriteFile(filepath.Join(bin, "claude"), []byte(slowClaude), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := Run(e.cfg, Options{NoWorkflow: true, Since: since0, Parallel: parallel}); err != nil {
		t.Fatal(err)
	}
	rec := readRun(t, e.cfg, now0)
	if rec.Status != StatusOK {
		t.Fatalf("status = %s, errors %+v", rec.Status, rec.Errors)
	}
	max := 0
	for _, l := range strings.Fields(read(t, filepath.Join(e.log, "max.txt"))) {
		n, err := strconv.Atoi(l)
		if err != nil {
			t.Fatal(err)
		}
		if n > max {
			max = n
		}
	}
	return max
}

func TestParallelLimit(t *testing.T) {
	if got := maxConcurrent(t, 0); got != 1 {
		t.Errorf("Parallel 0: %d at once, want 1", got)
	}
	if got := maxConcurrent(t, 2); got != 2 {
		t.Errorf("Parallel 2: %d at once, want 2", got)
	}
}
