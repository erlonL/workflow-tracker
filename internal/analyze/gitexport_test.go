package analyze

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/erlonL/workflow-tracker/internal/config"
	"github.com/erlonL/workflow-tracker/internal/store"
)

func TestReadOnlyGit(t *testing.T) {
	cases := []struct {
		name string
		argv []string
		omit bool
	}{
		{"status", []string{"git", "status", "--porcelain"}, true},
		{"rev-parse", []string{"git", "rev-parse", "HEAD"}, true},
		{"diff", []string{"git", "--no-pager", "diff"}, true},
		{"ls-files", []string{"git", "ls-files"}, true},
		{"cat-file", []string{"git", "cat-file", "-p", "HEAD"}, true},
		{"for-each-ref", []string{"git", "for-each-ref"}, true},
		{"show-ref", []string{"git", "show-ref"}, true},
		{"symbolic-ref", []string{"git", "symbolic-ref", "HEAD"}, true},
		{"rev-list", []string{"git", "rev-list", "HEAD"}, true},
		{"merge-base", []string{"git", "merge-base", "a", "b"}, true},
		{"check-ignore", []string{"git", "check-ignore", "x"}, true},
		{"var", []string{"git", "var", "GIT_EDITOR"}, true},
		{"remote", []string{"git", "remote"}, true},
		{"remote", []string{"git", "-C", "/r", "remote", "-v"}, true},
		{"remote", []string{"git", "remote", "get-url", "origin"}, true},
		{"remote", []string{"git", "remote", "show", "origin"}, true},
		{"remote", []string{"git", "remote", "add", "up", "https://example.com/r.git"}, false},
		{"remote", []string{"git", "remote", "set-url", "origin", "https://example.com/r.git"}, false},
		{"config", []string{"git", "config", "--get", "user.name"}, true},
		{"config", []string{"git", "config", "--get-all", "remote.origin.fetch"}, true},
		{"config", []string{"git", "config", "--get-regexp", "^alias"}, true},
		{"config", []string{"git", "config", "--list"}, true},
		{"config", []string{"git", "config", "-l"}, true},
		{"config", []string{"git", "-c", "core.pager=cat", "config", "core.editor"}, true},
		{"config", []string{"git", "config", "--file", "f", "core.editor"}, true},
		{"config", []string{"git", "config", "get", "user.name"}, true},
		{"config", []string{"git", "config", "user.name", "t"}, false},
		{"config", []string{"git", "config", "--unset", "user.name"}, false},
		{"config", []string{"git", "config", "--edit"}, false},
		{"commit", []string{"git", "commit", "-m", "x"}, false},
		{"push", []string{"git", "push"}, false},
		{"log", []string{"git", "log"}, true},
		{"show", []string{"git", "show"}, true},
	}
	for _, c := range cases {
		if got := readOnlyGit(c.name, c.argv); got != c.omit {
			t.Errorf("readOnlyGit(%q, %q) = %v, want %v", c.name, c.argv, got, c.omit)
		}
	}
}

// TestReadOnlyGitOmitted checks the count line and that a project with only
// read-only git commands has no record IDs and gets no sub-run.
func TestReadOnlyGitOmitted(t *testing.T) {
	e := setup(t)
	at := time.Date(2026, 12, 8, 21, 10, 0, 0, time.UTC)
	cmd := func(sid, repo, name string, argv ...string) store.GitCommand {
		return store.GitCommand{SID: sid, RepoPath: filepath.Join(e.root, repo), ArgvRedacted: append([]string{"git"}, argv...),
			CmdName: name, StartedAt: at, EndedAt: ptr(at), ExitCode: ptr(0)}
	}
	seed(t, e.cfg, func(st *store.Store) {
		if err := st.InsertGitCommands([]store.GitCommand{
			cmd("1", "busy", "status", "status"),
			cmd("2", "busy", "commit", "commit", "-m", "x"),
			cmd("3", "busy", "config", "config", "--get", "user.name"),
			cmd("4", "quiet", "rev-parse", "rev-parse", "HEAD"),
			cmd("5", "quiet", "remote", "remote", "-v"),
		}); err != nil {
			t.Fatal(err)
		}
	})
	if err := Run(e.cfg, Options{NoWorkflow: true, Since: since0}); err != nil {
		t.Fatal(err)
	}
	bundleDir := filepath.Join(runDir(e.cfg, now0), "bundle")
	if got, want := read(t, filepath.Join(bundleDir, "busy", "git.md")),
		"# Git commands: busy\n\n- g-2 2026-12-08T21:10:00Z exit=0 commit [\"git\",\"commit\",\"-m\",\"x\"]\n\n2 read-only git commands omitted.\n"; got != want {
		t.Errorf("busy/git.md = %q, want %q", got, want)
	}
	if got, want := read(t, filepath.Join(bundleDir, "quiet", "git.md")),
		"# Git commands: quiet\n\n2 read-only git commands omitted.\n"; got != want {
		t.Errorf("quiet/git.md = %q, want %q", got, want)
	}
	// Sub-run for busy, then the merge. None for quiet or unassigned.
	calls := e.calls(t)
	if len(calls) != 2 || !strings.Contains(calls[0].prompt(), filepath.Join(bundleDir, "busy")) {
		t.Fatalf("CLI calls = %d, first prompt %q", len(calls), calls[0].prompt())
	}
}

// testGit runs git in dir with Trace2 off and a fixed identity.
func testGit(t *testing.T, dir string, date time.Time, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@example.invalid", "-C", dir}, args...)...)
	d := date.Format(time.RFC3339)
	cmd.Env = append(os.Environ(), "GIT_TRACE2_EVENT=0", "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_NOSYSTEM=1",
		"GIT_AUTHOR_DATE="+d, "GIT_COMMITTER_DATE="+d)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v: %s", args, err, out)
	}
}

func TestCommitsNestedAndWorktree(t *testing.T) {
	root := t.TempDir()
	in := time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)

	nested := filepath.Join(root, "group", "sub", "deep")
	main := filepath.Join(root, "main")
	for _, d := range []string{nested, main} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
		testGit(t, d, in, "init", "-q", "-b", "main")
	}
	testGit(t, nested, in, "commit", "-q", "--allow-empty", "-m", "nested work")
	testGit(t, main, in, "commit", "-q", "--allow-empty", "-m", "main work")
	// A linked worktree directly under the root, with its own branch commit.
	testGit(t, main, in, "worktree", "add", "-q", "-b", "feature", filepath.Join(root, "main-feature"))
	testGit(t, filepath.Join(root, "main-feature"), in, "commit", "-q", "--allow-empty", "-m", "feature work")
	// A stash is not on a branch.
	if err := os.WriteFile(filepath.Join(main, "f"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	testGit(t, main, in, "add", "f")
	testGit(t, main, in, "stash", "-q")

	r := &run{cfg: config.Config{CodeRoot: root}, since: since0, until: now0}
	got := map[string][]string{}
	for project, cs := range r.commits() {
		for _, c := range cs {
			if c.author != "t" {
				t.Errorf("author = %q", c.author)
			}
			got[project] = append(got[project], c.subject)
		}
	}
	want := map[string][]string{"group": {"nested work"}, "main": {"feature work", "main work"}}
	for _, subjects := range got {
		sort.Strings(subjects)
	}
	if !reflect.DeepEqual(got, want) || len(r.errs) != 0 {
		t.Errorf("commits = %v, errs = %v, want %v", got, r.errs, want)
	}
}

func TestFocusGaps(t *testing.T) {
	since := time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC)
	until := since.Add(2 * time.Hour)
	if got, want := focusGaps(nil, since, until),
		[]string{"- 2026-12-08T00:00:00Z to 2026-12-08T02:00:00Z: no focus lines"}; !reflect.DeepEqual(got, want) {
		t.Errorf("no events: %q", got)
	}
	focus := []store.FocusEvent{
		{ObservedAt: since.Add(30 * time.Minute), Kind: "start"},
		{ObservedAt: since.Add(35 * time.Minute), Kind: "heartbeat"},
		{ObservedAt: since.Add(110 * time.Minute), Kind: "stop"},
	}
	want := []string{
		"- 2026-12-08T00:00:00Z to 2026-12-08T00:30:00Z: no focus lines for 30m0s",
		"- 2026-12-08T00:35:00Z to 2026-12-08T01:50:00Z: no focus lines for 1h15m0s",
		"- 2026-12-08T01:50:00Z to 2026-12-08T02:00:00Z: focus capture stopped",
	}
	if got := focusGaps(focus, since, until); !reflect.DeepEqual(got, want) {
		t.Errorf("edges:\ngot  %q\nwant %q", got, want)
	}
	// Edges within the 10-minute tolerance are not gaps.
	focus = []store.FocusEvent{{ObservedAt: since.Add(5 * time.Minute), Kind: "start"}}
	if got := focusGaps(focus, since, since.Add(10*time.Minute)); len(got) != 0 {
		t.Errorf("short edges: %q", got)
	}
}
