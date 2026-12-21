package analyze

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// workflowCall returns the arguments of the CLI call that ran the workflow
// step, or fails the test.
func workflowCall(t *testing.T, e env) call {
	t.Helper()
	for _, c := range e.calls(t) {
		if strings.Contains(c.args[len(c.args)-1], "workflow analysis for one analysis window") {
			return c
		}
	}
	t.Fatal("no CLI call ran the workflow step")
	return call{}
}

func TestWorkflowStep(t *testing.T) {
	e := setup(t)
	e.seedGolden(t)
	t.Setenv("FAKE_STDOUT", "Days. Evidence: g-1, s-claude-9d95da1d-11b0-4c87-b033-467c9c50e349, g-999.")
	if err := Run(e.cfg, Options{Since: since0, Parallel: 1}); err != nil {
		t.Fatal(err)
	}
	dir := runDir(e.cfg, now0)
	out := read(t, filepath.Join(dir, "workflow.md"))
	if !strings.HasPrefix(out, "Days.") {
		t.Errorf("workflow.md = %q", out)
	}
	if !strings.Contains(out, "## Unmatched citations\n\n- g-999\n") || strings.Contains(out, "- g-1\n") {
		t.Errorf("citation check: %q", out)
	}
	if fi, err := os.Stat(filepath.Join(dir, "workflow.md")); err != nil || fi.Mode().Perm() != 0o600 {
		t.Errorf("workflow.md mode = %v, err %v", fi, err)
	}
	c := workflowCall(t, e)
	prompt := c.args[len(c.args)-1]
	for _, want := range []string{e.cfg.DataDir + "/profile.md", "bundle/inventory.md", "bundle/timeline.md", "Earlier runs: none."} {
		if !strings.Contains(prompt, want) {
			t.Errorf("prompt lacks %q", want)
		}
	}
	// The profile is missing: the prompt and gaps.md say so.
	if !strings.Contains(prompt, "The file does not exist.") {
		t.Error("prompt does not say the profile is missing")
	}
	if gaps := read(t, filepath.Join(dir, "bundle", "gaps.md")); !strings.Contains(gaps, "## Profile\n\n- not found:") {
		t.Errorf("gaps.md does not note the missing profile:\n%s", gaps)
	}
	calls := e.calls(t)
	if last := calls[len(calls)-1].args; !strings.Contains(last[len(last)-1], "workflow report") {
		t.Error("the merge is not the last call")
	}
}

func TestWorkflowSeesProfileAndEarlierRuns(t *testing.T) {
	e := setup(t)
	e.seedGolden(t)
	if err := os.WriteFile(filepath.Join(e.cfg.DataDir, "profile.md"), []byte("## Goals\n\n- ship\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	// Six earlier runs: five ok, one failed. Only the last four ok runs count.
	var made []string
	for i, st := range []string{StatusOK, StatusOK, StatusFailed, StatusOK, StatusPartial, StatusOK} {
		id := time.Date(2026, 12, 1+i, 12, 0, 0, 0, time.UTC).Format(runIDLayout)
		d := filepath.Join(e.cfg.ReportsDir(), id)
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
		os.WriteFile(filepath.Join(d, "run.json"), []byte(`{"status":"`+st+`","covered":[]}`), 0o600)
		os.WriteFile(filepath.Join(d, "report.md"), []byte("report"), 0o600)
		if st != StatusFailed {
			made = append(made, id)
		}
	}
	if err := Run(e.cfg, Options{Since: since0, Parallel: 1}); err != nil {
		t.Fatal(err)
	}
	prompt := workflowCall(t, e)
	p := prompt.args[len(prompt.args)-1]
	if strings.Contains(p, "The file does not exist.") {
		t.Error("prompt says the profile is missing")
	}
	for i, id := range made {
		got := strings.Contains(p, filepath.Join(e.cfg.ReportsDir(), id, "report.md"))
		if want := i >= len(made)-earlierRuns; got != want {
			t.Errorf("run %s listed = %v, want %v", id, got, want)
		}
	}
	if strings.Contains(p, "20261203T") {
		t.Error("the failed run is listed")
	}
}

func TestWorkflowFailureLeavesTheReport(t *testing.T) {
	e := setup(t)
	e.seedGolden(t)
	t.Setenv("FAKE_FAIL", "workflow analysis for one analysis window")
	if err := Run(e.cfg, Options{Since: since0, Parallel: 1}); err != nil {
		t.Errorf("Run returned %v for a partial run, want nil", err)
	}
	dir := runDir(e.cfg, now0)
	if rec := readRun(t, e.cfg, now0); rec.Status != StatusPartial || len(rec.Errors) != 1 || rec.Errors[0].Step != "workflow" {
		t.Errorf("run.json = %+v", rec)
	}
	if !strings.Contains(read(t, filepath.Join(dir, "report.md")), "## Failed steps\n\n- workflow: ") {
		t.Error("report does not list the failed workflow step")
	}
	if _, err := os.Stat(filepath.Join(dir, "workflow.md")); err == nil {
		t.Error("workflow.md written for a failed step")
	}
}

func TestMergeFailureLeavesTheWorkflow(t *testing.T) {
	e := setup(t)
	e.seedGolden(t)
	t.Setenv("FAKE_FAIL", "workflow report for the analysis window")
	err := Run(e.cfg, Options{Since: since0, Parallel: 1})
	if err == nil {
		t.Error("a failed merge must fail the run")
	}
	if _, err := os.Stat(filepath.Join(runDir(e.cfg, now0), "workflow.md")); err != nil {
		t.Errorf("workflow.md missing after a merge failure: %v", err)
	}
}
