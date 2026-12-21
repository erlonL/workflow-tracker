package analyze

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/erlonL/workflow-tracker/internal/store"
)

// TestRetroRetriedNextRun checks that a session whose retro was pending or
// failed in one run, and that ends before the next run's window, gets its
// retro in the next run and reaches the sub-runs.
func TestRetroRetriedNextRun(t *testing.T) {
	const long = "session-plan-continuation.jsonl" // 4 user messages, ends 2026-12-08T18:06Z
	const longID = "9d95da1d-11b0-4c87-b033-467c9c50e349"
	now1 := now0.Add(24 * time.Hour)

	for _, c := range []struct {
		name  string
		mtime time.Time
		fail  bool
	}{
		{"pending", now0.Add(-time.Hour), false},
		{"failed", oldMtime, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			e := setup(t)
			e.archive(t, long, c.mtime)
			if c.fail {
				t.Setenv("FAKE_FAIL", observePrefix)
			}
			// Run 1: the retro is pending or fails.
			_ = Run(e.cfg, Options{NoWorkflow: true, Since: since0})
			dir1 := runDir(e.cfg, now0)
			if g := read(t, filepath.Join(dir1, "bundle", "gaps.md")); !strings.Contains(g, "session "+longID) {
				t.Fatalf("run 1 gaps.md does not list the session: %s", g)
			}
			if rec := readRun(t, e.cfg, now0); rec.Until != now0.Format(time.RFC3339) {
				t.Fatalf("run 1 = %+v", rec)
			}

			// Run 2, one day later, starting where run 1 ended. (Run 1 has no
			// sub-run records, so its status is failed and the default window
			// would not start at its until.)
			t.Setenv("FAKE_FAIL", "")
			setNow(t, now1)
			if err := Run(e.cfg, Options{NoWorkflow: true, Since: now0}); err != nil {
				t.Fatal(err)
			}
			dir2 := runDir(e.cfg, now1)
			rec := readRun(t, e.cfg, now1)
			if rec.Since != now0.Format(time.RFC3339) || rec.Status != StatusOK {
				t.Errorf("run 2 = %+v", rec)
			}
			retros, _ := filepath.Glob(filepath.Join(e.cfg.RetrosDir(), longID+"-*.md"))
			if len(retros) != 1 {
				t.Fatalf("retros = %v, want 1", retros)
			}
			s := read(t, filepath.Join(dir2, "bundle", "example-project", "sessions.md"))
			if !strings.Contains(s, "s-claude-"+longID) || !strings.Contains(s, "retro "+retros[0]) {
				t.Errorf("run 2 sessions.md = %s", s)
			}
			if g := read(t, filepath.Join(dir2, "bundle", "gaps.md")); strings.Contains(g, longID) {
				t.Errorf("run 2 gaps.md still lists the session: %s", g)
			}

			// Run 3: the session has its retro and ended before the window; it is not picked up again.
			now2 := now1.Add(24 * time.Hour)
			setNow(t, now2)
			n := len(e.calls(t))
			if err := Run(e.cfg, Options{NoWorkflow: true, Since: now1}); err != nil {
				t.Fatal(err)
			}
			if got := len(e.calls(t)); got != n {
				t.Errorf("run 3 made %d CLI calls, want 0", got-n)
			}
		})
	}
}

// TestRetroRetryLimit checks that sessions that ended more than 7 days
// before the window are not retried.
func TestRetroRetryLimit(t *testing.T) {
	e := setup(t)
	e.archive(t, "session-plan-continuation.jsonl", oldMtime) // ends 2026-12-08T18:06Z
	if err := Run(e.cfg, Options{NoWorkflow: true, Since: time.Date(2026, 12, 15, 19, 0, 0, 0, time.UTC),
		Until: time.Date(2026, 12, 16, 0, 0, 0, 0, time.UTC)}); err != nil {
		t.Fatal(err)
	}
	if n := len(e.calls(t)); n != 0 {
		t.Errorf("%d CLI calls, want 0", n)
	}
}

// TestFailedSubrunInGaps checks that a failed sub-run is listed in gaps.md.
func TestFailedSubrunInGaps(t *testing.T) {
	e := setup(t)
	e.seedGolden(t)
	t.Setenv("FAKE_FAIL", "/bundle/other")
	if err := Run(e.cfg, Options{NoWorkflow: true, Since: since0}); err != nil {
		t.Fatal(err)
	}
	g := read(t, filepath.Join(runDir(e.cfg, now0), "bundle", "gaps.md"))
	want := "\n## Failed sub-runs (folders without findings)\n\n- sub-run other: claude: exit status 3: boom\n"
	if !strings.HasSuffix(g, want) {
		t.Errorf("gaps.md = %q, want suffix %q", g, want)
	}
	if strings.Contains(g, "sub-run example-project") {
		t.Errorf("gaps.md lists a sub-run that succeeded: %s", g)
	}
}

// TestDefaultSinceLatestUntil checks that a backfill run (newer run ID, older
// until) does not rewind the default window.
func TestDefaultSinceLatestUntil(t *testing.T) {
	dir := t.TempDir()
	for _, r := range []struct{ id, status, until string }{
		{"20261205T000000Z", StatusOK, "2026-12-05T00:00:00Z"},
		{"20261206T000000Z", StatusPartial, "2026-11-20T00:00:00Z"}, // backfill
		{"20261207T000000Z", StatusFailed, "2026-12-07T00:00:00Z"},
	} {
		d := filepath.Join(dir, r.id)
		if err := os.Mkdir(d, 0o700); err != nil {
			t.Fatal(err)
		}
		b, _ := json.Marshal(runRecord{Since: "2026-11-01T00:00:00Z", Until: r.until, Status: r.status})
		if err := os.WriteFile(filepath.Join(d, "run.json"), b, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	got := defaultSince(dir, now0)
	if want := time.Date(2026, 12, 5, 0, 0, 0, 0, time.UTC); !got.Equal(want) {
		t.Errorf("defaultSince = %s, want %s", got, want)
	}
}

// TestNoRecordsNotFailed checks that a window whose only activity is omitted
// read-only git plumbing has no sub-runs and ends ok, not failed.
func TestNoRecordsNotFailed(t *testing.T) {
	e := setup(t)
	repo := filepath.Join(e.root, "example-project")
	if err := os.Mkdir(repo, 0o700); err != nil {
		t.Fatal(err)
	}
	e.git(t, repo, oldMtime, "init", "-q")
	at := time.Date(2026, 12, 8, 21, 10, 0, 0, time.UTC)
	seed(t, e.cfg, func(st *store.Store) {
		cmds := []store.GitCommand{
			{SID: "1", RepoPath: repo, ArgvRedacted: []string{"git", "status"}, CmdName: "status",
				StartedAt: at, EndedAt: ptr(at), ExitCode: ptr(0)},
		}
		if err := st.InsertGitCommands(cmds); err != nil {
			t.Fatal(err)
		}
	})
	if err := Run(e.cfg, Options{NoWorkflow: true, Since: since0}); err != nil {
		t.Fatal(err)
	}
	if n := len(e.calls(t)); n != 0 {
		t.Errorf("%d CLI calls, want 0", n)
	}
	if rec := readRun(t, e.cfg, now0); rec.Status != StatusOK {
		t.Errorf("run.json = %+v, want status ok", rec)
	}
}
