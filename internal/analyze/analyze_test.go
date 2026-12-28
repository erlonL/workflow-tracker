package analyze

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/erlonL/workflow-tracker/internal/config"
	"github.com/erlonL/workflow-tracker/internal/store"
	"github.com/erlonL/workflow-tracker/internal/transcripts"
)

var update = flag.Bool("update", false, "rewrite testdata/bundle.golden")

var (
	now0     = time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)
	since0   = time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC)
	oldMtime = time.Date(2026, 12, 8, 23, 0, 0, 0, time.UTC)
)

// fakeClaude records each call in $FAKE_CLAUDE_LOG/NNN.{args,cwd,stdin}. The
// outcome is chosen by substrings of the arguments: $FAKE_FAIL exits 3,
// $FAKE_EMPTY prints whitespace, $FAKE_SLEEP sleeps. Otherwise it prints
// $FAKE_STDOUT (default "fake output"). It copies the file $FAKE_MARKER, if
// set, to NNN.marker.
const fakeClaude = `#!/bin/sh
dir="$FAKE_CLAUDE_LOG"
n=$(ls "$dir" | grep -c '\.args$')
f="$dir/$(printf %03d "$n")"
printf '%s\0' "$@" > "$f.args"
pwd > "$f.cwd"
cat > "$f.stdin"
[ -z "$FAKE_MARKER" ] || cp "$FAKE_MARKER" "$f.marker" 2>/dev/null
all="$*"
case "$all" in *"${FAKE_FAIL:-@@unset@@}"*) echo boom >&2; exit 3;; esac
case "$all" in *"${FAKE_EMPTY:-@@unset@@}"*) printf '  \n'; exit 0;; esac
case "$all" in *"${FAKE_SLEEP:-@@unset@@}"*) exec sleep 5;; esac
printf '%s\n' "${FAKE_STDOUT:-fake output}"
`

type call struct {
	args  []string
	cwd   string
	stdin string
}

type env struct {
	cfg  config.Config
	root string
	log  string
}

func setup(t *testing.T) env {
	t.Helper()
	home := t.TempDir()
	cfg := config.Config{DataDir: filepath.Join(home, "data"), CodeRoot: filepath.Join(home, "code"), Home: home}
	if err := cfg.EnsureDataDirs(); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(cfg.CodeRoot, 0o700); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(home, "bin")
	log := filepath.Join(home, "log")
	for _, d := range []string{bin, log} {
		if err := os.Mkdir(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(bin, "claude"), []byte(fakeClaude), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("FAKE_CLAUDE_LOG", log)
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	setNow(t, now0)
	seed(t, cfg, nil)
	return env{cfg: cfg, root: cfg.CodeRoot, log: log}
}

func setNow(t *testing.T, now time.Time) {
	t.Helper()
	old := nowFunc
	nowFunc = func() time.Time { return now }
	t.Cleanup(func() { nowFunc = old })
}

// seed opens the store read-write (creating it), calls fn, and closes it.
func seed(t *testing.T, cfg config.Config, fn func(*store.Store)) {
	t.Helper()
	st, err := store.OpenReadWrite(cfg.DBPath())
	if err != nil {
		t.Fatal(err)
	}
	if fn != nil {
		fn(st)
	}
	if err := st.Close(); err != nil {
		t.Fatal(err)
	}
}

func (e env) calls(t *testing.T) []call {
	t.Helper()
	paths, err := filepath.Glob(filepath.Join(e.log, "*.args"))
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(paths)
	var out []call
	for _, p := range paths {
		stem := strings.TrimSuffix(p, ".args")
		b := read(t, p)
		cwd := strings.TrimSpace(read(t, stem+".cwd"))
		out = append(out, call{args: strings.Split(strings.TrimSuffix(b, "\x00"), "\x00"), cwd: cwd, stdin: read(t, stem+".stdin")})
	}
	return out
}

func read(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func wantArgs(addDirs []string, prompt string) []string {
	return wantArgsFor(Model{}, addDirs, prompt)
}

// wantArgsFor is wantArgs with the --model and --effort flags that claudeArgs
// puts after the --add-dir flags.
func wantArgsFor(m Model, addDirs []string, prompt string) []string {
	args := []string{"-p", "--tools", "Read,Grep,Glob", "--disallowedTools", "Bash", "Edit", "Write",
		"NotebookEdit", "WebFetch", "WebSearch", "--strict-mcp-config", "--mcp-config", `{"mcpServers":{}}`}
	for _, d := range addDirs {
		args = append(args, "--add-dir", d)
	}
	if m.Name != "" {
		args = append(args, "--model", m.Name)
	}
	if m.Effort != "" {
		args = append(args, "--effort", m.Effort)
	}
	return append(args, "--permission-mode", "dontAsk", "--no-session-persistence", "--output-format", "text", "--", prompt)
}

// flagValue returns the argument after the first flag in args.
func flagValue(args []string, flag string) string {
	for i := 0; i+1 < len(args); i++ {
		if args[i] == flag {
			return args[i+1]
		}
	}
	return ""
}

// prompt returns the last argument (after "--").
func (c call) prompt() string { return c.args[len(c.args)-1] }

func runDir(cfg config.Config, now time.Time) string {
	return filepath.Join(cfg.ReportsDir(), now.UTC().Format(runIDLayout))
}

func readRun(t *testing.T, cfg config.Config, now time.Time) runRecord {
	t.Helper()
	var rec runRecord
	if err := json.Unmarshal([]byte(read(t, filepath.Join(runDir(cfg, now), "run.json"))), &rec); err != nil {
		t.Fatal(err)
	}
	return rec
}

// archive copies a testdata transcript into the archive, pointing its
// example-project cwd at <root>/example-project, and sets its mtime.
func (e env) archive(t *testing.T, name string, mtime time.Time) string {
	t.Helper()
	b := read(t, filepath.Join("..", "transcripts", "testdata", "claude", name))
	b = strings.ReplaceAll(b, "/home/user/example-project", filepath.Join(e.root, "example-project"))
	dst := filepath.Join(e.cfg.TranscriptsDir(), "-proj", name)
	if err := os.MkdirAll(filepath.Dir(dst), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dst, []byte(b), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(dst, mtime, mtime); err != nil {
		t.Fatal(err)
	}
	return dst
}

func (e env) git(t *testing.T, dir string, date time.Time, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	d := date.Format(time.RFC3339)
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=A", "GIT_AUTHOR_EMAIL=a@example.com", "GIT_AUTHOR_DATE="+d,
		"GIT_COMMITTER_NAME=A", "GIT_COMMITTER_EMAIL=a@example.com", "GIT_COMMITTER_DATE="+d)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v: %s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func ptr[T any](v T) *T { return &v }

func TestRunnerFailures(t *testing.T) {
	e := setup(t)
	dir := t.TempDir()

	out, err := runClaude(Model{}, dir, []string{"/a", "/b"}, "hello ok")
	if err != nil || out != "fake output\n" {
		t.Fatalf("ok run = %q, %v", out, err)
	}
	c := e.calls(t)[0]
	if !reflect.DeepEqual(c.args, wantArgs([]string{"/a", "/b"}, "hello ok")) {
		t.Errorf("args = %q", c.args)
	}
	if c.cwd != dir || c.stdin != "" {
		t.Errorf("cwd = %q, stdin = %q", c.cwd, c.stdin)
	}

	t.Setenv("FAKE_FAIL", "mode-fail")
	t.Setenv("FAKE_EMPTY", "mode-empty")
	t.Setenv("FAKE_SLEEP", "mode-sleep")
	if _, err := runClaude(Model{}, dir, nil, "mode-fail"); err == nil || !strings.Contains(err.Error(), "boom") {
		t.Errorf("non-zero exit: err = %v", err)
	}
	if _, err := runClaude(Model{}, dir, nil, "mode-empty"); err == nil || !strings.Contains(err.Error(), "empty") {
		t.Errorf("empty output: err = %v", err)
	}
	old := runTimeout
	runTimeout = 200 * time.Millisecond
	t.Cleanup(func() { runTimeout = old })
	start := time.Now()
	if _, err := runClaude(Model{}, dir, nil, "mode-sleep"); err == nil || !strings.Contains(err.Error(), "timed out") {
		t.Errorf("timeout: err = %v", err)
	}
	if d := time.Since(start); d > 3*time.Second {
		t.Errorf("timeout took %s", d)
	}
}

func TestWindow(t *testing.T) {
	writeRun := func(t *testing.T, cfg config.Config, id, status, until string) {
		d := filepath.Join(cfg.ReportsDir(), id)
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
		b, _ := json.Marshal(runRecord{Since: "2026-11-01T00:00:00Z", Until: until, Status: status})
		if err := os.WriteFile(filepath.Join(d, "run.json"), b, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	cases := []struct {
		name      string
		prev      [][3]string // id, status, until
		since     time.Time
		wantSince string
	}{
		{"no previous run", nil, time.Time{}, "2026-12-02T12:00:00Z"},
		{"previous ok", [][3]string{{"20261205T000000Z", "ok", "2026-12-05T00:00:00Z"}}, time.Time{}, "2026-12-05T00:00:00Z"},
		{"newest failed ignored", [][3]string{
			{"20261204T000000Z", "partial", "2026-12-04T00:00:00Z"},
			{"20261206T000000Z", "failed", "2026-12-06T00:00:00Z"},
		}, time.Time{}, "2026-12-04T00:00:00Z"},
		{"since given", [][3]string{{"20261205T000000Z", "ok", "2026-12-05T00:00:00Z"}}, since0, "2026-12-08T00:00:00Z"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			e := setup(t)
			for _, p := range c.prev {
				writeRun(t, e.cfg, p[0], p[1], p[2])
			}
			if err := Run(e.cfg, Options{NoWorkflow: true, Since: c.since}); err != nil {
				t.Fatal(err)
			}
			rec := readRun(t, e.cfg, now0)
			if rec.Since != c.wantSince || rec.Until != "2026-12-09T12:00:00Z" || rec.Status != StatusOK {
				t.Errorf("run.json = %+v, want since %s", rec, c.wantSince)
			}
		})
	}
}

func TestEmptyWindow(t *testing.T) {
	e := setup(t)
	if err := Run(e.cfg, Options{NoWorkflow: true, Since: since0}); err != nil {
		t.Fatal(err)
	}
	if n := len(e.calls(t)); n != 0 {
		t.Errorf("%d CLI calls, want 0", n)
	}
	report := read(t, filepath.Join(runDir(e.cfg, now0), "report.md"))
	if strings.Count(report, "\n") != 1 || !strings.HasPrefix(report, "No activity") {
		t.Errorf("report = %q", report)
	}
	if rec := readRun(t, e.cfg, now0); rec.Status != StatusOK || len(rec.Errors) != 0 {
		t.Errorf("run.json = %+v", rec)
	}
}

// observePrefix starts the per-session retro prompt (prompts/observe.md).
const observePrefix = "You are recording observations"

// retroPath returns the retro path the run would use for the archived
// transcript at p.
func (e env) retroPath(t *testing.T, p string) string {
	t.Helper()
	sess, err := transcripts.ParseFile(p)
	if err != nil {
		t.Fatal(err)
	}
	st, err := store.OpenReadOnly(e.cfg.DBPath())
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	r := &run{cfg: e.cfg, st: st}
	path, err := r.retroFile(transcripts.IndexedSession{Session: sess, Path: p})
	if err != nil {
		t.Fatal(err)
	}
	return path
}

func retroCalls(calls []call) []call {
	var out []call
	for _, c := range calls {
		if strings.HasPrefix(c.prompt(), observePrefix) {
			out = append(out, c)
		}
	}
	return out
}

func TestRetroSelection(t *testing.T) {
	const long = "session-plan-continuation.jsonl" // 4 user messages
	const longID = "9d95da1d-11b0-4c87-b033-467c9c50e349"
	const short = "session-with-subagents.jsonl" // 2 user messages

	t.Run("3 or fewer messages", func(t *testing.T) {
		e := setup(t)
		e.archive(t, short, oldMtime)
		if err := Run(e.cfg, Options{NoWorkflow: true, Since: since0}); err != nil {
			t.Fatal(err)
		}
		if n := len(retroCalls(e.calls(t))); n != 0 {
			t.Errorf("%d retro calls, want 0", n)
		}
		sessions := read(t, filepath.Join(runDir(e.cfg, now0), "bundle", "example-project", "sessions.md"))
		if !strings.Contains(sessions, "user_messages=2 no retro (3 or fewer user messages)") {
			t.Errorf("sessions.md = %s", sessions)
		}
	})

	t.Run("too recent", func(t *testing.T) {
		e := setup(t)
		e.archive(t, long, now0.Add(-time.Hour))
		e.archive(t, short, oldMtime)
		if err := Run(e.cfg, Options{NoWorkflow: true, Since: since0}); err != nil {
			t.Fatal(err)
		}
		if n := len(retroCalls(e.calls(t))); n != 0 {
			t.Errorf("%d retro calls, want 0", n)
		}
		dir := runDir(e.cfg, now0)
		if s := read(t, filepath.Join(dir, "bundle", "example-project", "sessions.md")); strings.Contains(s, longID) {
			t.Errorf("pending session in sessions.md: %s", s)
		}
		if g := read(t, filepath.Join(dir, "bundle", "gaps.md")); !strings.Contains(g, "session "+longID) {
			t.Errorf("gaps.md does not list the pending retro: %s", g)
		}
	})

	t.Run("already has a retro for its key", func(t *testing.T) {
		e := setup(t)
		p := e.archive(t, long, oldMtime)
		retro := e.retroPath(t, p)
		if err := os.WriteFile(retro, []byte("old retro\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := Run(e.cfg, Options{NoWorkflow: true, Since: since0}); err != nil {
			t.Fatal(err)
		}
		if n := len(retroCalls(e.calls(t))); n != 0 {
			t.Errorf("%d retro calls, want 0", n)
		}
		s := read(t, filepath.Join(runDir(e.cfg, now0), "bundle", "example-project", "sessions.md"))
		if !strings.Contains(s, "retro "+retro) {
			t.Errorf("sessions.md does not name %s: %s", retro, s)
		}
	})

	t.Run("key changed", func(t *testing.T) {
		e := setup(t)
		p := e.archive(t, long, oldMtime)
		stale := filepath.Join(e.cfg.RetrosDir(), longID+"-000000000000.md")
		if err := os.WriteFile(stale, []byte("old retro\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := Run(e.cfg, Options{NoWorkflow: true, Since: since0}); err != nil {
			t.Fatal(err)
		}
		rc := retroCalls(e.calls(t))
		if len(rc) != 1 {
			t.Fatalf("%d retro calls, want 1", len(rc))
		}
		retro := e.retroPath(t, p)
		_, digest := (&run{cfg: e.cfg}).digestPaths(retro)
		if want := wantArgs([]string{e.cfg.DigestsDir(), filepath.Dir(p)}, rc[0].prompt()); !reflect.DeepEqual(rc[0].args, want) {
			t.Errorf("retro args = %q\nwant %q", rc[0].args, want)
		}
		for _, want := range []string{digest, longID, p} {
			if !strings.Contains(rc[0].prompt(), want) {
				t.Errorf("retro prompt lacks %q", want)
			}
		}
		if !strings.Contains(read(t, digest), "<untrusted-session-data>") {
			t.Errorf("digest %s is not rendered", digest)
		}
		if got := read(t, retro); got != "fake output\n" {
			t.Errorf("retro = %q", got)
		}
		if fi, _ := os.Stat(retro); fi.Mode().Perm() != 0o600 {
			t.Errorf("retro mode = %v", fi.Mode())
		}
	})
}

// TestObserveRun runs the per-session observe prompt on a fixture session with
// a model and effort set for each step. It checks the CLI flags and prompt of
// the observe call, where its retro and digest files go, and that a second run
// with the same window does not call the CLI for the session again.
func TestObserveRun(t *testing.T) {
	const long = "session-plan-continuation.jsonl" // 4 user messages
	const longID = "9d95da1d-11b0-4c87-b033-467c9c50e349"
	session := Model{Name: "haiku", Effort: "low"}
	synth := Model{Name: "sonnet", Effort: "high"}
	opts := Options{NoWorkflow: true, Since: since0, Session: session, Synth: synth}

	e := setup(t)
	p := e.archive(t, long, oldMtime)
	if err := Run(e.cfg, opts); err != nil {
		t.Fatal(err)
	}

	// Run 1: observe, the sub-run for example-project, then the merge.
	calls := e.calls(t)
	if len(calls) != 3 {
		t.Fatalf("%d CLI calls, want 3", len(calls))
	}
	obs := retroCalls(calls)
	if len(obs) != 1 {
		t.Fatalf("%d observe calls, want 1", len(obs))
	}
	c := obs[0]
	if strings.Contains(c.prompt(), "{{") || strings.HasPrefix(c.prompt(), "/retro") {
		t.Errorf("observe prompt not filled in: %q", c.prompt())
	}
	retro := e.retroPath(t, p)
	digestJSONL, digest := (&run{cfg: e.cfg}).digestPaths(retro)
	if want := wantArgsFor(session, []string{e.cfg.DigestsDir(), filepath.Dir(p)}, c.prompt()); !reflect.DeepEqual(c.args, want) {
		t.Errorf("observe args = %q\nwant %q", c.args, want)
	}
	for _, other := range calls {
		if strings.HasPrefix(other.prompt(), observePrefix) {
			continue
		}
		if v := flagValue(other.args, "--model"); v != synth.Name {
			t.Errorf("sub-run or merge --model = %q, want %q", v, synth.Name)
		}
		if v := flagValue(other.args, "--effort"); v != synth.Effort {
			t.Errorf("sub-run or merge --effort = %q, want %q", v, synth.Effort)
		}
	}

	// Files: one retro under retros/, one digest pair under digests/.
	if got, _ := filepath.Glob(filepath.Join(e.cfg.RetrosDir(), longID+"-*.md")); len(got) != 1 || got[0] != retro {
		t.Errorf("retros = %v, want [%s]", got, retro)
	}
	for _, f := range []string{digest, digestJSONL} {
		if filepath.Dir(f) != e.cfg.DigestsDir() {
			t.Errorf("%s is not under digests/", f)
		}
		read(t, f)
	}
	if got := read(t, retro); got != "fake output\n" {
		t.Errorf("retro = %q", got)
	}

	// Run 2, a day later, same window. Run 1 covered the session at this
	// key, so run 2 leaves it out: no call names it and no folder lists it.
	now1 := now0.Add(24 * time.Hour)
	setNow(t, now1)
	before := len(calls)
	if err := Run(e.cfg, opts); err != nil {
		t.Fatal(err)
	}
	for _, again := range e.calls(t)[before:] {
		if strings.HasPrefix(again.prompt(), observePrefix) || strings.Contains(again.prompt(), longID) ||
			strings.Contains(strings.Join(again.args, "\x00"), digest) {
			t.Errorf("second run called the CLI for the cached session: %q", again.args)
		}
	}
	if b, err := os.ReadFile(filepath.Join(runDir(e.cfg, now1), "bundle", "example-project", "sessions.md")); err == nil &&
		strings.Contains(string(b), longID) {
		t.Errorf("run 2 lists the covered session: %s", b)
	}

	// Run 3 with All: the session is listed again with its cached retro and
	// the CLI is not asked for it.
	now2 := now1.Add(24 * time.Hour)
	setNow(t, now2)
	before = len(e.calls(t))
	allOpts := opts
	allOpts.All = true
	if err := Run(e.cfg, allOpts); err != nil {
		t.Fatal(err)
	}
	for _, again := range e.calls(t)[before:] {
		if strings.HasPrefix(again.prompt(), observePrefix) {
			t.Errorf("run 3 made a retro again: %q", again.args)
		}
	}
	s := read(t, filepath.Join(runDir(e.cfg, now2), "bundle", "example-project", "sessions.md"))
	if !strings.Contains(s, "retro "+retro) {
		t.Errorf("run 3 sessions.md does not name the cached retro %s: %s", retro, s)
	}
	if got := read(t, retro); got != "fake output\n" {
		t.Errorf("cached retro changed: %q", got)
	}
}

// seedGolden builds the data folder used by the golden, partial, and citation tests.
func (e env) seedGolden(t *testing.T) (longPath string) {
	t.Helper()
	repo := filepath.Join(e.root, "example-project")
	if err := os.Mkdir(repo, 0o700); err != nil {
		t.Fatal(err)
	}
	e.git(t, repo, oldMtime, "init", "-q")
	e.git(t, repo, time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC), "commit", "-q", "--allow-empty", "-m", "before the window")
	e.git(t, repo, time.Date(2026, 12, 8, 21, 20, 0, 0, time.UTC), "commit", "-q", "--allow-empty", "-m", "add parser")

	longPath = e.archive(t, "session-plan-continuation.jsonl", oldMtime)
	e.archive(t, "session-with-subagents.jsonl", oldMtime)
	e.archive(t, "session-local-commands.jsonl", oldMtime) // cwd /home/user: unassigned
	bad := filepath.Join(e.cfg.TranscriptsDir(), "-other", "bad.jsonl")
	if err := os.MkdirAll(filepath.Dir(bad), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(bad, []byte("{oops\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	at := func(h, m int) time.Time { return time.Date(2026, 12, 8, h, m, 0, 0, time.UTC) }
	seed(t, e.cfg, func(st *store.Store) {
		focus := []store.FocusEvent{
			{ObservedAt: time.Date(2026, 12, 7, 9, 0, 0, 0, time.UTC), Kind: "focus", AppID: ptr("outside.window")},
			{ObservedAt: at(21, 0), Kind: "start", AppID: ptr("org.gnome.Terminal")},
			{ObservedAt: at(21, 5), Kind: "focus", AppID: ptr("dev.zed.Zed")},
			{ObservedAt: at(21, 30), Kind: "heartbeat", AppID: ptr("dev.zed.Zed")},
			{ObservedAt: at(21, 31), Kind: "stop", AppID: nil},
			{ObservedAt: at(21, 33), Kind: "start", AppID: nil},
		}
		if err := st.InsertFocusEvents(focus); err != nil {
			t.Fatal(err)
		}
		cmds := []store.GitCommand{
			{SID: "1", RepoPath: repo, ArgvRedacted: []string{"git", "commit", "-m", "wip"}, CmdName: "commit",
				StartedAt: at(21, 10), EndedAt: ptr(at(21, 10)), ExitCode: ptr(0)},
			{SID: "2", RepoPath: repo, ArgvRedacted: []string{"git", "push", "https://example.com/r.git"}, CmdName: "push",
				StartedAt: at(21, 25), EndedAt: ptr(at(21, 25)), ExitCode: ptr(1)},
			{SID: "3", RepoPath: filepath.Join(e.root, "other"), ArgvRedacted: []string{"git", "fetch"}, CmdName: "fetch",
				StartedAt: at(21, 40)},
			{SID: "4", RepoPath: "/elsewhere", ArgvRedacted: []string{"git", "init"}, CmdName: "init",
				StartedAt: at(21, 45), EndedAt: ptr(at(21, 45)), ExitCode: ptr(0)},
			{SID: "5", RepoPath: repo, ArgvRedacted: []string{"git", "status"}, CmdName: "status", // omitted
				StartedAt: at(21, 50), EndedAt: ptr(at(21, 50)), ExitCode: ptr(0)},
		}
		if err := st.InsertGitCommands(cmds); err != nil {
			t.Fatal(err)
		}
		if _, err := st.InsertSyncRun(store.SyncRun{StartedAt: time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC),
			EndedAt: time.Date(2026, 10, 1, 0, 0, 1, 0, time.UTC)}); err != nil {
			t.Fatal(err)
		}
	})
	return longPath
}

func TestGoldenBundle(t *testing.T) {
	e := setup(t)
	longPath := e.seedGolden(t)
	t.Setenv("FAKE_STDOUT", "Suggestion. Evidence: g-1, g-2, f-3 (inference), s-claude-9d95da1d-11b0-4c87-b033-467c9c50e349.")
	if err := Run(e.cfg, Options{NoWorkflow: true, Since: since0}); err != nil {
		t.Fatal(err)
	}
	dir := runDir(e.cfg, now0)
	if tl := read(t, filepath.Join(dir, "bundle", "timeline.md")); !strings.Contains(tl, "# Timeline summary") {
		t.Errorf("bundle/timeline.md has no summary:\n%s", tl)
	}

	// Bundle contents, with temp paths and the key-dependent retro name normalized.
	var sb strings.Builder
	bundleDir := filepath.Join(dir, "bundle")
	err := filepath.WalkDir(bundleDir, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(bundleDir, p)
		if rel == "timeline.md" {
			return nil // day boundaries and times follow the machine's zone
		}
		fmt.Fprintf(&sb, "== %s ==\n%s", rel, read(t, p))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	sess, err := transcripts.ParseFile(longPath)
	if err != nil {
		t.Fatal(err)
	}
	key := strings.TrimSuffix(strings.TrimPrefix(filepath.Base(e.retroPath(t, longPath)), sess.ID), ".md")
	// Git 2.43 prints a UTC commit time as +00:00 and newer versions print Z; compare with Z.
	got := strings.NewReplacer(e.cfg.DataDir, "$DATA", e.root, "$ROOT", key+".md", "-$KEY.md", "+00:00", "Z").Replace(sb.String())
	golden := filepath.Join("testdata", "bundle.golden")
	if *update {
		if err := os.MkdirAll("testdata", 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(golden, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if want := read(t, golden); got != want {
		t.Errorf("bundle mismatch (run with -update to see the diff via git)\ngot:\n%s", got)
	}
	if strings.Contains(got, "example prompt") {
		t.Error("bundle contains transcript text")
	}

	// CLI calls: retro, sub-runs for example-project, other, unassigned, then merge.
	calls := e.calls(t)
	if len(calls) != 5 {
		t.Fatalf("%d CLI calls, want 5", len(calls))
	}
	for _, c := range calls {
		if c.cwd != dir || c.stdin != "" {
			t.Errorf("cwd = %q, stdin = %q", c.cwd, c.stdin)
		}
	}
	if want := wantArgs([]string{e.cfg.DigestsDir(), filepath.Dir(longPath)}, calls[0].prompt()); !reflect.DeepEqual(calls[0].args, want) {
		t.Errorf("retro args = %q", calls[0].args)
	}
	subDirs := [][]string{
		{filepath.Join(bundleDir, "example-project"), e.cfg.RetrosDir(), filepath.Join(e.root, "example-project"), e.cfg.TranscriptsDir()},
		{filepath.Join(bundleDir, "other"), e.cfg.RetrosDir(), e.cfg.TranscriptsDir()}, // no such project dir
		{filepath.Join(bundleDir, "unassigned"), e.cfg.RetrosDir(), e.cfg.TranscriptsDir()},
	}
	for i, dirs := range subDirs {
		if want := wantArgs(dirs, calls[i+1].prompt()); !reflect.DeepEqual(calls[i+1].args, want) {
			t.Errorf("sub-run %d args = %q\nwant %q", i, calls[i+1].args, want)
		}
		if !strings.Contains(calls[i+1].prompt(), dirs[0]) {
			t.Errorf("sub-run %d prompt does not name its folder", i)
		}
	}
	findings := filepath.Join(dir, "findings")
	if want := wantArgs([]string{findings, bundleDir}, calls[4].prompt()); !reflect.DeepEqual(calls[4].args, want) {
		t.Errorf("merge args = %q", calls[4].args)
	}
	for _, n := range []string{"example-project", "other", "unassigned"} {
		read(t, filepath.Join(findings, n+".md"))
	}

	report := read(t, filepath.Join(dir, "report.md"))
	if strings.Contains(report, "Unmatched citations") || strings.Contains(report, "Failed steps") {
		t.Errorf("report = %s", report)
	}
	if rec := readRun(t, e.cfg, now0); rec.Status != StatusOK || len(rec.Errors) != 0 ||
		rec.Since != "2026-12-08T00:00:00Z" || rec.Until != "2026-12-09T12:00:00Z" {
		t.Errorf("run.json = %+v", rec)
	}
}

func TestFailedSubrunPartial(t *testing.T) {
	e := setup(t)
	e.seedGolden(t)
	t.Setenv("FAKE_FAIL", "/bundle/other")
	if err := Run(e.cfg, Options{NoWorkflow: true, Since: since0}); err != nil {
		t.Errorf("Run returned %v for a partial run, want nil", err)
	}
	dir := runDir(e.cfg, now0)
	rec := readRun(t, e.cfg, now0)
	if rec.Status != StatusPartial || len(rec.Errors) != 1 || rec.Errors[0].Step != "subrun other" {
		t.Errorf("run.json = %+v", rec)
	}
	report := read(t, filepath.Join(dir, "report.md"))
	if !strings.Contains(report, "## Failed steps\n\n- subrun other: ") {
		t.Errorf("report does not list the failed sub-run:\n%s", report)
	}
	if _, err := os.Stat(filepath.Join(dir, "findings", "other.md")); err == nil {
		t.Error("findings written for the failed sub-run")
	}
}

// TestEmptyUnassignedSkipped checks that a bundle folder with no records gets
// no sub-run: here there are git commands for a project but no focus events.
func TestEmptyUnassignedSkipped(t *testing.T) {
	e := setup(t)
	repo := filepath.Join(e.root, "example-project")
	if err := os.Mkdir(repo, 0o700); err != nil {
		t.Fatal(err)
	}
	e.git(t, repo, oldMtime, "init", "-q")
	at := time.Date(2026, 12, 8, 21, 10, 0, 0, time.UTC)
	seed(t, e.cfg, func(st *store.Store) {
		cmds := []store.GitCommand{
			{SID: "1", RepoPath: repo, ArgvRedacted: []string{"git", "commit", "-m", "wip"}, CmdName: "commit",
				StartedAt: at, EndedAt: ptr(at), ExitCode: ptr(0)},
		}
		if err := st.InsertGitCommands(cmds); err != nil {
			t.Fatal(err)
		}
	})
	if err := Run(e.cfg, Options{NoWorkflow: true, Since: since0}); err != nil {
		t.Fatal(err)
	}
	dir := runDir(e.cfg, now0)
	unassignedDir := filepath.Join(dir, "bundle", "unassigned")

	// One sub-run for example-project, then the merge. None for unassigned.
	calls := e.calls(t)
	if len(calls) != 2 {
		t.Fatalf("%d CLI calls, want 2", len(calls))
	}
	if !strings.Contains(calls[0].prompt(), filepath.Join(dir, "bundle", "example-project")) {
		t.Errorf("first call is not the example-project sub-run: %q", calls[0].prompt())
	}
	for _, c := range calls {
		if strings.Contains(strings.Join(c.args, "\x00"), unassignedDir) {
			t.Errorf("CLI call names the empty unassigned folder: %q", c.args)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "findings", "unassigned.md")); err == nil {
		t.Error("findings written for the empty unassigned folder")
	}
	if rec := readRun(t, e.cfg, now0); rec.Status != StatusOK || len(rec.Errors) != 0 {
		t.Errorf("run.json = %+v", rec)
	}
}

func TestCitationCheck(t *testing.T) {
	e := setup(t)
	e.seedGolden(t)
	t.Setenv("FAKE_STDOUT", "Evidence: g-1, f-2, g-999, s-claude-nope, debug-3.")
	if err := Run(e.cfg, Options{NoWorkflow: true, Since: since0}); err != nil {
		t.Fatal(err)
	}
	report := read(t, filepath.Join(runDir(e.cfg, now0), "report.md"))
	if !strings.HasSuffix(report, "## Unmatched citations\n\n- g-999\n- s-claude-nope\n") {
		t.Errorf("report:\n%s", report)
	}
}

// pageHas reports whether the page carries the record ID as a whole token.
func pageHas(page, id string) bool {
	return regexp.MustCompile(`(^|[^A-Za-z0-9_-])` + regexp.QuoteMeta(id) + `($|[^A-Za-z0-9_-])`).MatchString(page)
}

// TestTimelineBesideReport checks that a run writes the timeline of its window
// next to its report, that the page carries every ID the report cites, and
// that latest.html is the same page.
func TestTimelineBesideReport(t *testing.T) {
	e := setup(t)
	e.seedGolden(t)
	cited := []string{"g-1", "g-2", "f-3", "s-claude-9d95da1d-11b0-4c87-b033-467c9c50e349"}
	t.Setenv("FAKE_STDOUT", "Suggestion. Evidence: g-1, g-2, f-3 (inference), "+cited[3]+".")
	if err := Run(e.cfg, Options{NoWorkflow: true, Since: since0}); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(runDir(e.cfg, now0), "timeline.html")
	page := read(t, path)
	if fi, err := os.Stat(path); err != nil || fi.Mode().Perm() != 0o600 {
		t.Errorf("timeline.html: %v, %v", fi, err)
	}
	report := read(t, filepath.Join(runDir(e.cfg, now0), "report.md"))
	for _, id := range cited {
		if !strings.Contains(report, id) {
			t.Fatalf("report does not cite %s: %s", id, report)
		}
		if !pageHas(page, id) {
			t.Errorf("%s is cited by the report but not on the timeline", id)
		}
	}
	latest := filepath.Join(e.cfg.DataDir, "timelines", "latest.html")
	if got := read(t, latest); got != page {
		t.Error("latest.html differs from the run's timeline.html")
	}
	if _, err := os.Stat(latest + ".tmp"); err == nil {
		t.Error("temporary file left behind")
	}
}

// TestTimelineFailureDoesNotFailTheRun makes the latest copy impossible to
// write. The run keeps its status and its report; the page in the run
// directory is still there.
func TestTimelineFailureDoesNotFailTheRun(t *testing.T) {
	e := setup(t)
	if err := os.WriteFile(filepath.Join(e.cfg.DataDir, "timelines"), nil, 0o600); err != nil { // a file where the directory goes
		t.Fatal(err)
	}
	if err := Run(e.cfg, Options{NoWorkflow: true, Since: since0}); err != nil {
		t.Fatalf("a timeline error must not fail the run: %v", err)
	}
	if rec := readRun(t, e.cfg, now0); rec.Status != StatusOK || len(rec.Errors) != 0 {
		t.Errorf("run.json = %+v", rec)
	}
	read(t, filepath.Join(runDir(e.cfg, now0), "report.md"))
	read(t, filepath.Join(runDir(e.cfg, now0), "timeline.html"))
}
