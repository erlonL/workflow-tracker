package timeline

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/erlonL/workflow-tracker/internal/config"
	"github.com/erlonL/workflow-tracker/internal/store"
)

const secret = "AKIAIOSFODNN7EXAMPLE" // the AWS documentation example key

func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_NOSYSTEM=1",
		"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

// TestLoadRedactsAndKeepsGoing loads a code root with one readable repository,
// whose commit subject and recorded git command hold a secret, and one whose
// .git is broken. The secret must not reach the data, and the broken
// repository must be a gap and an empty lane, not an error.
func TestLoadRedactsAndKeepsGoing(t *testing.T) {
	root, dataDir := t.TempDir(), t.TempDir()
	repo := filepath.Join(root, "proj")
	if err := os.Mkdir(repo, 0o755); err != nil {
		t.Fatal(err)
	}
	git(t, repo, "init", "-q")
	git(t, repo, "-c", "commit.gpgsign=false", "commit", "-q", "--allow-empty", "-m", "rotate "+secret+" key")
	if err := os.MkdirAll(filepath.Join(root, "broken", ".git"), 0o755); err != nil {
		t.Fatal(err)
	}

	cfg := config.Config{DataDir: dataDir, CodeRoot: root}
	st, err := store.OpenReadWrite(cfg.DBPath())
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	now := time.Now()
	exit := 1
	if _, err := st.InsertGitCommand(store.GitCommand{SID: "sid", RepoPath: repo, CmdName: "commit",
		ArgvRedacted: []string{"commit", "-m", "use " + secret}, StartedAt: now, ExitCode: &exit}); err != nil {
		t.Fatal(err)
	}

	d, err := Load(cfg, st, now.Add(-time.Hour), now.Add(time.Hour))
	if err != nil {
		t.Fatalf("an unreadable repository must not stop the run: %v", err)
	}
	var kinds = map[string]int{}
	for _, e := range d.Events {
		kinds[e.Kind]++
		if strings.Contains(e.Label, secret) {
			t.Errorf("%s label holds the secret: %q", e.ID, e.Label)
		}
	}
	if kinds[Commit] != 1 || kinds[Git] != 1 {
		t.Errorf("events by kind = %v, want one commit and one failed git command", kinds)
	}
	var gap bool
	for _, g := range d.Gaps {
		gap = gap || strings.HasPrefix(g, "repository broken:")
	}
	if !gap {
		t.Errorf("broken repository is not a gap: %v", d.Gaps)
	}
	var lane bool
	for _, l := range d.Lanes {
		lane = lane || l == "broken"
	}
	if !lane {
		t.Errorf("broken repository has no lane: %v", d.Lanes)
	}
}
