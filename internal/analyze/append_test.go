package analyze

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

const (
	appendShort   = "session-with-subagents.jsonl" // 2 user messages
	appendShortID = "a5ca77a2-4ae9-4909-9dad-c45a1550aa48"
)

func sessionsMD(t *testing.T, e env, now time.Time) string {
	t.Helper()
	return read(t, filepath.Join(runDir(e.cfg, now), "bundle", "example-project", "sessions.md"))
}

// TestSessionsOption checks that named sessions are analyzed whatever the
// window rule says, and that other sessions are left out.
func TestSessionsOption(t *testing.T) {
	e := setup(t)
	e.archive(t, stepsLong, oldMtime)
	e.archive(t, appendShort, oldMtime)
	// A window in the future would match no session, so the sessions decide.
	if err := Run(e.cfg, Options{NoWorkflow: true, Sessions: []string{stepsLongID}}); err != nil {
		t.Fatal(err)
	}
	s := sessionsMD(t, e, now0)
	if !strings.Contains(s, stepsLongID) || strings.Contains(s, appendShortID) {
		t.Errorf("sessions.md = %s", s)
	}
	rec := readRun(t, e.cfg, now0)
	if want := "2026-12-08T"; !strings.HasPrefix(rec.Since, want) {
		t.Errorf("since = %s, want a start on the session's day", rec.Since)
	}
	if len(rec.Covered) != 1 || rec.Covered[0].ID != stepsLongID {
		t.Errorf("covered = %+v", rec.Covered)
	}
}

// TestSessionsOptionKeepsCoveredRule checks that a named session that an
// earlier run covered is analyzed again only with All.
func TestSessionsOptionKeepsCoveredRule(t *testing.T) {
	e := setup(t)
	e.archive(t, stepsLong, oldMtime)
	if err := Run(e.cfg, Options{NoWorkflow: true, Sessions: []string{stepsLongID}}); err != nil {
		t.Fatal(err)
	}
	now1 := now0.Add(time.Hour)
	setNow(t, now1)
	if err := Run(e.cfg, Options{NoWorkflow: true, Sessions: []string{stepsLongID}}); err != nil {
		t.Fatal(err)
	}
	if rec := readRun(t, e.cfg, now1); len(rec.Covered) != 0 {
		t.Errorf("second run covered %+v, want nothing", rec.Covered)
	}
	now2 := now0.Add(2 * time.Hour)
	setNow(t, now2)
	if err := Run(e.cfg, Options{NoWorkflow: true, All: true, Sessions: []string{stepsLongID}}); err != nil {
		t.Fatal(err)
	}
	if rec := readRun(t, e.cfg, now2); len(rec.Covered) != 1 {
		t.Errorf("run with All covered %+v, want the session", rec.Covered)
	}
}

func TestSessionsOptionUnknownID(t *testing.T) {
	e := setup(t)
	e.archive(t, stepsLong, oldMtime)
	err := Run(e.cfg, Options{NoWorkflow: true, Sessions: []string{"nope"}})
	if err == nil || !strings.Contains(err.Error(), `no session "nope"`) {
		t.Errorf("err = %v", err)
	}
}

// TestMinMessages checks that the minimum decides which sessions get a retro.
func TestMinMessages(t *testing.T) {
	e := setup(t)
	e.archive(t, stepsLong, oldMtime)   // 4 user messages
	e.archive(t, appendShort, oldMtime) // 2 user messages
	if err := Run(e.cfg, Options{NoWorkflow: true, Since: since0, MinMessages: 2}); err != nil {
		t.Fatal(err)
	}
	if n := len(retroCalls(e.calls(t))); n != 2 {
		t.Errorf("%d retro calls with a minimum of 2, want 2", n)
	}

	e = setup(t)
	e.archive(t, stepsLong, oldMtime)
	if err := Run(e.cfg, Options{NoWorkflow: true, Since: since0, MinMessages: 5}); err != nil {
		t.Fatal(err)
	}
	if n := len(retroCalls(e.calls(t))); n != 0 {
		t.Errorf("%d retro calls with a minimum of 5, want 0", n)
	}
	if s := sessionsMD(t, e, now0); !strings.Contains(s, "no retro (4 or fewer user messages)") {
		t.Errorf("sessions.md = %s", s)
	}
}

func (e env) writeReport(t *testing.T, id, text string) {
	t.Helper()
	d := filepath.Join(e.cfg.ReportsDir(), id)
	if err := os.MkdirAll(d, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(d, "report.md"), []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}

// TestAppend checks that the merge of an append run reads the newest earlier
// report, that the citations of that report are not reported as unmatched,
// and that run.json names the report it extended.
func TestAppend(t *testing.T) {
	e := setup(t)
	e.archive(t, stepsLong, oldMtime)
	prev := "Summary.\n\n## Suggestions\n\n### 1. Old\nEvidence: s-claude-earlier#abc.1\n\n## Failed steps\n\n- subrun x: boom\n"
	e.writeReport(t, "20261201T000000Z", "ancient\n")
	e.writeReport(t, "20261208T000000Z", prev)
	t.Setenv("FAKE_STDOUT", "Merged. s-claude-earlier#abc.1 and g-999")
	if err := Run(e.cfg, Options{NoWorkflow: true, Since: since0, Append: true}); err != nil {
		t.Fatal(err)
	}
	dir := runDir(e.cfg, now0)
	got := read(t, filepath.Join(dir, "bundle", "previous-report.md"))
	if !strings.Contains(got, "### 1. Old") || strings.Contains(got, "Failed steps") {
		t.Errorf("previous-report.md = %q", got)
	}
	var merge call
	for _, c := range e.calls(t) {
		if strings.Contains(c.prompt(), "Append mode:") {
			merge = c
		}
	}
	if merge.args == nil || !strings.Contains(merge.prompt(), filepath.Join(dir, "bundle")+"/previous-report.md") {
		t.Errorf("no merge call that names the previous report: %+v", merge)
	}
	report := read(t, filepath.Join(dir, "report.md"))
	if !strings.HasSuffix(report, "## Unmatched citations\n\n- g-999\n") {
		t.Errorf("report:\n%s", report)
	}
	if rec := readRun(t, e.cfg, now0); rec.AppendedTo != "20261208T000000Z" {
		t.Errorf("appended_to = %q", rec.AppendedTo)
	}
}

// TestAppendWithoutEarlierReport checks that append on a first run is a
// plain run.
func TestAppendWithoutEarlierReport(t *testing.T) {
	e := setup(t)
	e.archive(t, stepsLong, oldMtime)
	if err := Run(e.cfg, Options{NoWorkflow: true, Since: since0, Append: true}); err != nil {
		t.Fatal(err)
	}
	for _, c := range e.calls(t) {
		if strings.Contains(c.prompt(), "Append mode:") {
			t.Errorf("merge prompt has the append section")
		}
	}
	if rec := readRun(t, e.cfg, now0); rec.AppendedTo != "" {
		t.Errorf("appended_to = %q", rec.AppendedTo)
	}
}

// TestAppendKeepsReportWhenNothingNew checks that an append run over an
// empty window leaves the report text as it was.
func TestAppendKeepsReportWhenNothingNew(t *testing.T) {
	e := setup(t)
	e.writeReport(t, "20261208T000000Z", "Summary.\n\n## Suggestions\n\n### 1. Old\n")
	if err := Run(e.cfg, Options{NoWorkflow: true, Since: since0, Append: true}); err != nil {
		t.Fatal(err)
	}
	if got := read(t, filepath.Join(runDir(e.cfg, now0), "report.md")); got != "Summary.\n\n## Suggestions\n\n### 1. Old\n" {
		t.Errorf("report = %q", got)
	}
}

// TestListSessions checks the listing of a window: validity against the
// minimum and the run that covered a session.
func TestListSessions(t *testing.T) {
	e := setup(t)
	e.archive(t, stepsLong, oldMtime)
	e.archive(t, appendShort, oldMtime)
	list, err := ListSessions(e.cfg, since0, now0, 0)
	if err != nil {
		t.Fatal(err)
	}
	by := map[string]SessionInfo{}
	for _, s := range list {
		by[s.ID] = s
	}
	if len(list) != 2 || !by[stepsLongID].Valid || by[appendShortID].Valid || by[stepsLongID].CoveredBy != "" {
		t.Fatalf("list = %+v", list)
	}
	if err := Run(e.cfg, Options{NoWorkflow: true, Since: since0}); err != nil {
		t.Fatal(err)
	}
	list, err = ListSessions(e.cfg, since0, now0, 2)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range list {
		if !s.Valid {
			t.Errorf("%s is not valid with a minimum of 2", s.ID)
		}
		if want := now0.Format(runIDLayout); s.ID == stepsLongID && s.CoveredBy != want {
			t.Errorf("covered_by = %q, want %q", s.CoveredBy, want)
		}
	}
}

// TestAnalyzingMarker checks that the marker holds the process ID during a
// run and is gone after it.
func TestAnalyzingMarker(t *testing.T) {
	e := setup(t)
	e.archive(t, stepsLong, oldMtime)
	marker := filepath.Join(e.cfg.DataDir, "analyzing")
	t.Setenv("FAKE_MARKER", marker)
	if err := Run(e.cfg, Options{NoWorkflow: true, Since: since0}); err != nil {
		t.Fatal(err)
	}
	seen, err := filepath.Glob(filepath.Join(e.log, "*.marker"))
	if err != nil || len(seen) == 0 {
		t.Fatalf("the marker did not exist during the run: %v", err)
	}
	if got := read(t, seen[0]); got != strconv.Itoa(os.Getpid()) {
		t.Errorf("marker = %q, want the process ID", got)
	}
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Errorf("marker after the run: %v", err)
	}
}
