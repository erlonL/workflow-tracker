package sync

import (
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/erlonL/workflow-tracker/internal/config"
	"github.com/erlonL/workflow-tracker/internal/store"
)

var (
	t1        = time.Date(2026, 12, 8, 21, 0, 0, 0, time.UTC)
	t2        = t1.Add(15 * time.Minute)
	t3        = t2.Add(15 * time.Minute)
	t4        = t3.Add(15 * time.Minute)
	epoch     = time.Unix(0, 0)
	farFuture = time.Date(2100, 1, 1, 0, 0, 0, 0, time.UTC)
)

type env struct {
	cfg  config.Config
	st   *store.Store
	home string
}

func setup(t *testing.T, codeRoot string) env {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_DATA_HOME", filepath.Join(home, ".local", "share"))
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	cfg.CodeRoot = codeRoot
	if err := cfg.EnsureDataDirs(); err != nil {
		t.Fatal(err)
	}
	st, err := store.OpenReadWrite(cfg.DBPath())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	return env{cfg: cfg, st: st, home: home}
}

func (e env) run(t *testing.T, now time.Time) {
	t.Helper()
	if err := Run(e.cfg, e.st, now); err != nil {
		t.Fatalf("Run: %v", err)
	}
}

func write(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

func glob(t *testing.T, pattern string) []string {
	t.Helper()
	m, err := filepath.Glob(pattern)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func focusEvents(t *testing.T, st *store.Store) []store.FocusEvent {
	t.Helper()
	evs, err := st.FocusEvents(epoch, farFuture)
	if err != nil {
		t.Fatal(err)
	}
	return evs
}

func gitCommands(t *testing.T, st *store.Store) []store.GitCommand {
	t.Helper()
	cmds, err := st.GitCommands(epoch, farFuture)
	if err != nil {
		t.Fatal(err)
	}
	return cmds
}

func focusLine(at time.Time, kind, app string) string {
	return `{"time":"` + at.Format(time.RFC3339Nano) + `","kind":"` + kind + `","app_id":"` + app + `"}` + "\n"
}

func TestRotationThenIngestNextRun(t *testing.T) {
	e := setup(t, "/nonexistent-root")
	live := filepath.Join(e.cfg.FocusDir(), "focus.jsonl")
	write(t, live, focusLine(t1, "focus", "a"))
	write(t, filepath.Join(e.cfg.Trace2Dir(), "events.jsonl"), `{"event":"version"}`+"\n")

	e.run(t, t1)
	if n := len(focusEvents(t, e.st)); n != 0 {
		t.Fatalf("run 1 ingested %d focus events, want 0", n)
	}
	stamp := t1.Format(rotateLayout)
	if stamp != "20261208T210000.000000000Z" {
		t.Errorf("stamp = %s", stamp)
	}
	for _, p := range []string{
		filepath.Join(e.cfg.FocusDir(), "focus-"+stamp+".jsonl"),
		filepath.Join(e.cfg.Trace2Dir(), "events-"+stamp+".jsonl"),
	} {
		if _, err := os.Stat(p); err != nil {
			t.Errorf("rotated file missing: %v", err)
		}
	}
	if _, err := os.Stat(live); !os.IsNotExist(err) {
		t.Errorf("focus.jsonl still present after rotation")
	}

	// A fresh live file written before run 2 is rotated but not ingested by it.
	write(t, live, focusLine(t2, "focus", "b"))
	e.run(t, t2)
	evs := focusEvents(t, e.st)
	if len(evs) != 1 || *evs[0].AppID != "a" {
		t.Fatalf("run 2 focus events = %+v, want only app a", evs)
	}
	got := append(glob(t, filepath.Join(e.cfg.FocusDir(), "*")), glob(t, filepath.Join(e.cfg.Trace2Dir(), "*"))...)
	want := []string{filepath.Join(e.cfg.FocusDir(), "focus-"+t2.Format(rotateLayout)+".jsonl")}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("files after run 2 = %v, want %v", got, want)
	}

	e.run(t, t3)
	if evs := focusEvents(t, e.st); len(evs) != 2 || *evs[1].AppID != "b" {
		t.Fatalf("run 3 focus events = %+v", evs)
	}
}

func TestFocusIngest(t *testing.T) {
	e := setup(t, "/nonexistent-root")
	body := `{"time":"2026-12-08T21:00:00Z","kind":"start","app_id":null}` + "\n" +
		`{"time":"2026-12-08T21:00:01.5Z","kind":"focus","app_id":"org.gnome.Terminal"}` + "\n" +
		"not json\n" +
		`{"time":"yesterday","kind":"focus","app_id":"x"}` + "\n" +
		`{"time":"2026-12-08T21:00:02Z","kind":"blur","app_id":"x"}` + "\n" +
		`{"time":"2026-12-08T21:05:01Z","kind":"heartbeat","app_id":"org.gnome.Terminal"}` + "\n" +
		`{"time":"2026-12-08T21:06:00Z","kind":"stop","app_id":nu` // partial final line
	write(t, filepath.Join(e.cfg.FocusDir(), "focus-20261208T205959.000000000Z.jsonl"), body)
	e.run(t, t1)

	evs := focusEvents(t, e.st)
	type row struct {
		at   time.Time
		kind string
		app  string
	}
	var got []row
	for _, ev := range evs {
		app := "<nil>"
		if ev.AppID != nil {
			app = *ev.AppID
		}
		got = append(got, row{ev.ObservedAt, ev.Kind, app})
	}
	want := []row{
		{t1, "start", "<nil>"},
		{t1.Add(1500 * time.Millisecond), "focus", "org.gnome.Terminal"},
		{t1.Add(5*time.Minute + time.Second), "heartbeat", "org.gnome.Terminal"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("focus events = %+v, want %+v", got, want)
	}
	if left := glob(t, filepath.Join(e.cfg.FocusDir(), "*")); len(left) != 0 {
		t.Errorf("ingested file not deleted: %v", left)
	}
}

// trace2Extra adds commands the V3 sample lacks: one with credentials in its
// argv, one outside the root, one without def_repo, a start-less one, and a
// malformed line.
const trace2Extra = `{"event":"start","sid":"X-cred","time":"2026-12-08T21:00:00.000001Z","argv":["git","-c","http.extraHeader=Authorization: secret","push","https://user:pw@example.invalid/r.git"]}
{"event":"def_repo","sid":"X-cred","worktree":"/tmp/scratch/repo"}
{"event":"cmd_name","sid":"X-cred","name":"push"}
{"event":"start","sid":"X-out","time":"2026-12-08T21:00:00Z","argv":["git","status"]}
{"event":"def_repo","sid":"X-out","worktree":"/elsewhere/repo"}
{"event":"start","sid":"X-norepo","time":"2026-12-08T21:00:00Z","argv":["git","version"]}
{"event":"def_repo","sid":"X-nostart","worktree":"/tmp/scratch/repo"}
{"event":"exit","sid":"X-nostart","time":"2026-12-08T21:00:00Z","code":0}
{"event":"start","sid":"X-broken
`

func writeTrace2Sample(t *testing.T, e env) {
	t.Helper()
	sample, err := os.ReadFile(filepath.Join("testdata", "trace2", "concurrent.json"))
	if err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(e.cfg.Trace2Dir(), "events-20261208T205959.000000000Z.jsonl"), string(sample)+trace2Extra)
}

func TestTrace2Ingest(t *testing.T) {
	// The sample's worktrees are all /tmp/scratch/repo, which must be below
	// the root (a worktree equal to the root does not count). The sample's four
	// `status` commands are read-only and must not be stored.
	e := setup(t, "/tmp/scratch")
	writeTrace2Sample(t, e)
	e.run(t, t1)

	cmds := gitCommands(t, e.st)
	if len(cmds) != 7 {
		t.Fatalf("got %d commands, want 6 non-read-only from the sample + 1 extra: %+v", len(cmds), cmds)
	}
	var codes []int
	names := map[string]int{}
	for _, c := range cmds {
		if strings.Contains(c.SID, "/") {
			t.Errorf("child sid stored: %s", c.SID)
		}
		if c.RepoPath != "/tmp/scratch/repo" {
			t.Errorf("%s: repo_path = %s", c.SID, c.RepoPath)
		}
		if c.SID == "X-cred" {
			want := []string{"git", "-c", "http.extraHeader=REDACTED", "push", "https://example.invalid/r.git"}
			if !reflect.DeepEqual(c.ArgvRedacted, want) {
				t.Errorf("redacted argv = %q, want %q", c.ArgvRedacted, want)
			}
			if c.EndedAt != nil || c.ExitCode != nil {
				t.Errorf("command without exit has ended_at/exit_code set: %+v", c)
			}
			continue
		}
		if c.EndedAt == nil || c.ExitCode == nil || c.EndedAt.Before(c.StartedAt) {
			t.Errorf("%s: bad exit data %+v", c.SID, c)
			continue
		}
		codes = append(codes, *c.ExitCode)
		names[c.CmdName]++
	}
	sort.Ints(codes)
	if want := []int{0, 0, 0, 0, 1, 128}; !reflect.DeepEqual(codes, want) {
		t.Errorf("exit codes = %v, want %v", codes, want)
	}
	if want := map[string]int{"log": 2, "checkout": 2, "_run_shell_alias_": 2}; !reflect.DeepEqual(names, want) {
		t.Errorf("cmd names = %v, want %v", names, want)
	}
	first := cmds[0]
	if first.SID != "20261208T205149.862678Z-H9e1ce521-P00024a03" ||
		!first.StartedAt.Equal(time.Date(2026, 12, 8, 20, 51, 49, 862879000, time.UTC)) {
		t.Errorf("first command = %+v", first)
	}
}

// A sync killed after the insert commits but before the file is deleted
// ingests the same file again on the next run.
func TestTrace2IngestSameFileTwice(t *testing.T) {
	e := setup(t, "/tmp/scratch")
	writeTrace2Sample(t, e)
	e.run(t, t1)
	writeTrace2Sample(t, e)
	e.run(t, t2)

	cmds := gitCommands(t, e.st)
	if len(cmds) != 7 {
		t.Fatalf("got %d commands, want 7", len(cmds))
	}
	seen := map[string]bool{}
	for _, c := range cmds {
		if seen[c.SID] {
			t.Errorf("duplicate sid %s", c.SID)
		}
		seen[c.SID] = true
	}
}

func TestTrace2IngestNoMatch(t *testing.T) {
	for _, root := range []string{"/srv/other", "/tmp/scratch/repo"} {
		t.Run(root, func(t *testing.T) {
			e := setup(t, root)
			writeTrace2Sample(t, e)
			e.run(t, t1)
			if cmds := gitCommands(t, e.st); len(cmds) != 0 {
				t.Errorf("got %d commands, want 0", len(cmds))
			}
			if left := glob(t, filepath.Join(e.cfg.Trace2Dir(), "*")); len(left) != 0 {
				t.Errorf("ingested file not deleted: %v", left)
			}
		})
	}
}

// The readonly fixture has status, rev-parse and diff commands, all valid
// under the root, next to commit, push and checkout. Only the last three may
// survive parseTrace2, in first-seen order.
func TestParseTrace2DropsReadOnlyCommands(t *testing.T) {
	f, err := os.Open(filepath.Join("testdata", "trace2", "readonly.json"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	cmds, err := parseTrace2(f, "/tmp/scratch")
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, c := range cmds {
		got = append(got, c.CmdName)
	}
	if want := []string{"commit", "push", "checkout"}; !reflect.DeepEqual(got, want) {
		t.Errorf("kept commands = %v, want %v", got, want)
	}
}

func transcriptLines(cwd string) string {
	return `{"type":"session-owner"}` + "\n" +
		`{"type":"user","sessionId":"s","cwd":"` + cwd + `","timestamp":"2026-12-08T20:00:00Z","message":{"content":"hi"}}` + "\n"
}

func TestCopyTranscripts(t *testing.T) {
	root := filepath.Join(t.TempDir(), "code")
	if err := os.MkdirAll(filepath.Join(root, "proj"), 0o700); err != nil {
		t.Fatal(err)
	}
	e := setup(t, root)
	projects := filepath.Join(e.home, ".claude", "projects")
	in := filepath.Join(projects, "-code-proj", "11111111-1111-1111-1111-111111111111.jsonl")
	sub := filepath.Join(projects, "-code-proj", "11111111-1111-1111-1111-111111111111", "subagents", "agent-a1.jsonl")
	out := filepath.Join(projects, "-elsewhere", "22222222-2222-2222-2222-222222222222.jsonl")
	write(t, in, transcriptLines(filepath.Join(root, "proj")))
	write(t, sub, transcriptLines(filepath.Join(root, "proj")))
	write(t, out, transcriptLines("/elsewhere"))
	write(t, in+".superseded-123", transcriptLines(filepath.Join(root, "proj")))

	archive := func(src string) string {
		rel, _ := filepath.Rel(projects, src)
		return filepath.Join(e.cfg.TranscriptsDir(), rel)
	}
	row := func(src string) (store.TranscriptFile, bool) {
		f, ok, err := e.st.TranscriptFileBySourcePath(src)
		if err != nil {
			t.Fatal(err)
		}
		return f, ok
	}
	sameContent := func(src string) {
		t.Helper()
		a, _ := os.ReadFile(src)
		b, err := os.ReadFile(archive(src))
		if err != nil || string(a) != string(b) {
			t.Errorf("archive of %s differs (err %v)", src, err)
		}
	}

	// Run 1: in-root main and subagent files are copied.
	e.run(t, t1)
	for _, src := range []string{in, sub} {
		f, ok := row(src)
		if !ok || f.Tool != "claude" || f.ArchivePath != archive(src) || !f.CopiedAt.Equal(t1) || f.SourceMissingSince != nil {
			t.Fatalf("row for %s = %+v ok=%v", src, f, ok)
		}
		fi, _ := os.Stat(src)
		if f.Size != fi.Size() || !f.Mtime.Equal(fi.ModTime()) {
			t.Errorf("row size/mtime = %d/%v, want %d/%v", f.Size, f.Mtime, fi.Size(), fi.ModTime())
		}
		sameContent(src)
		afi, err := os.Stat(archive(src))
		if err != nil || afi.Mode().Perm() != 0o600 {
			t.Errorf("archive mode = %v (err %v), want 0600", afi.Mode().Perm(), err)
		}
	}
	for _, d := range []string{filepath.Dir(archive(in)), filepath.Dir(archive(sub))} {
		if fi, err := os.Stat(d); err != nil || fi.Mode().Perm() != 0o700 {
			t.Errorf("dir %s mode wrong (err %v)", d, err)
		}
	}
	if _, ok := row(out); ok {
		t.Error("outside-root transcript has a row")
	}
	if _, err := os.Stat(archive(out)); !os.IsNotExist(err) {
		t.Error("outside-root transcript was archived")
	}
	if _, err := os.Stat(archive(in + ".superseded-123")); !os.IsNotExist(err) {
		t.Error("superseded file was archived")
	}

	// Run 2: nothing changed, nothing is re-copied.
	e.run(t, t2)
	if f, _ := row(in); !f.CopiedAt.Equal(t1) {
		t.Errorf("unchanged file re-copied at %v", f.CopiedAt)
	}

	// Run 3: the main file grew, so it is re-copied; the subagent file is not.
	f, err := os.OpenFile(in, os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	f.WriteString(`{"type":"last-prompt"}` + "\n")
	f.Close()
	e.run(t, t3)
	if f, _ := row(in); !f.CopiedAt.Equal(t3) {
		t.Errorf("grown file copied_at = %v, want %v", f.CopiedAt, t3)
	}
	sameContent(in)
	if f, _ := row(sub); !f.CopiedAt.Equal(t1) {
		t.Errorf("unchanged subagent re-copied at %v", f.CopiedAt)
	}

	// Run 4 and 5: the source disappears; the archive copy stays and
	// source_missing_since is set once.
	want, _ := os.ReadFile(in)
	if err := os.Remove(in); err != nil {
		t.Fatal(err)
	}
	e.run(t, t4)
	e.run(t, t4.Add(time.Hour))
	if f, _ := row(in); f.SourceMissingSince == nil || !f.SourceMissingSince.Equal(t4) {
		t.Errorf("source_missing_since = %v, want %v", f.SourceMissingSince, t4)
	}
	if got, err := os.ReadFile(archive(in)); err != nil || string(got) != string(want) {
		t.Errorf("archive copy lost after source removal (err %v)", err)
	}
	if f, _ := row(sub); f.SourceMissingSince != nil {
		t.Errorf("present subagent marked missing")
	}
}

func TestSyncRunRecorded(t *testing.T) {
	e := setup(t, "/nonexistent-root")
	e.run(t, t1)
	r, ok, err := e.st.LatestSyncRun()
	if err != nil || !ok || !r.StartedAt.Equal(t1) || r.Error != "" || r.EndedAt.Before(r.StartedAt) {
		t.Fatalf("sync run = %+v ok=%v err=%v", r, ok, err)
	}

	// A rotated "file" that cannot be read fails its step; the run row is
	// still written with the error, and the file is kept for the next run.
	bad := filepath.Join(e.cfg.Trace2Dir(), "events-20261208T000000.000000000Z.jsonl")
	if err := os.Mkdir(bad, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := Run(e.cfg, e.st, t2); err == nil {
		t.Fatal("Run succeeded with an unreadable trace2 file")
	}
	r, _, _ = e.st.LatestSyncRun()
	if !r.StartedAt.Equal(t2) || !strings.Contains(r.Error, bad) {
		t.Errorf("failed sync run = %+v", r)
	}
	if _, err := os.Stat(bad); err != nil {
		t.Errorf("unreadable file removed: %v", err)
	}
}

func TestLockHeld(t *testing.T) {
	e := setup(t, "/nonexistent-root")
	f, err := os.OpenFile(filepath.Join(e.cfg.DataDir, "sync.lock"), os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		t.Fatal(err)
	}
	live := filepath.Join(e.cfg.FocusDir(), "focus.jsonl")
	write(t, live, focusLine(t1, "focus", "a"))

	err = Run(e.cfg, e.st, t1)
	if err == nil || !strings.Contains(err.Error(), "another sync is running") {
		t.Fatalf("Run with lock held: %v", err)
	}
	if _, err := os.Stat(live); err != nil {
		t.Errorf("focus.jsonl rotated while locked out: %v", err)
	}
	if _, ok, _ := e.st.LatestSyncRun(); ok {
		t.Error("locked-out run wrote a sync_runs row")
	}
}
