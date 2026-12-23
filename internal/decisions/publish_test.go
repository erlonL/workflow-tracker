package decisions

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func run(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, err := git(dir, args...)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

// publishRepo returns a repository on main, in step with a bare origin, that
// holds metrics.json and other.txt. No git configuration of the machine applies.
func publishRepo(t *testing.T) (root, repo, origin string) {
	t.Helper()
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	for _, k := range []string{"GIT_AUTHOR_NAME", "GIT_COMMITTER_NAME"} {
		t.Setenv(k, "t")
	}
	for _, k := range []string{"GIT_AUTHOR_EMAIL", "GIT_COMMITTER_EMAIL"} {
		t.Setenv(k, "t@example.invalid")
	}
	root, origin = t.TempDir(), t.TempDir()
	repo = filepath.Join(root, "repo")
	run(t, origin, "init", "--quiet", "--bare", "--initial-branch=main")
	run(t, root, "clone", "--quiet", origin, repo)
	run(t, repo, "symbolic-ref", "HEAD", "refs/heads/main")
	write(t, filepath.Join(repo, "metrics.json"), "1")
	write(t, filepath.Join(repo, "other.txt"), "1")
	run(t, repo, "add", "metrics.json", "other.txt")
	run(t, repo, "commit", "--quiet", "-m", "feat: start")
	run(t, repo, "push", "--quiet", "origin", "main")
	return root, repo, origin
}

func publish(t *testing.T, dir string) string {
	t.Helper()
	var out strings.Builder
	if err := Publish(dir, &out); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

func TestPublishOnlyMetrics(t *testing.T) {
	_, repo, origin := publishRepo(t)
	write(t, filepath.Join(repo, "metrics.json"), "2")
	write(t, filepath.Join(repo, "other.txt"), "2")
	run(t, repo, "add", "other.txt")

	publish(t, repo)

	if got := run(t, origin, "show", "--name-only", "--format=%s", "main"); got != publishSubject+"\n\nmetrics.json" {
		t.Errorf("pushed commit:\n%s", got)
	}
	if got := run(t, repo, "diff", "--cached", "--name-only"); got != "other.txt" {
		t.Errorf("staged after publishing: %q", got)
	}
}

func TestPublishSkips(t *testing.T) {
	for name, tc := range map[string]struct {
		setup func(t *testing.T, repo string)
		why   string
	}{
		"other branch": {func(t *testing.T, repo string) {
			run(t, repo, "switch", "--quiet", "-c", "work")
		}, "not main"},
		"unpushed commit": {func(t *testing.T, repo string) {
			write(t, filepath.Join(repo, "other.txt"), "2")
			run(t, repo, "commit", "--quiet", "-m", "feat: mine", "--", "other.txt")
		}, "not pushed yet"},
		"behind": {func(t *testing.T, repo string) {
			write(t, filepath.Join(repo, "other.txt"), "2")
			run(t, repo, "commit", "--quiet", "-m", "feat: theirs", "--", "other.txt")
			run(t, repo, "push", "--quiet", "origin", "main")
			run(t, repo, "reset", "--quiet", "--hard", "HEAD~1")
		}, "behind"},
	} {
		t.Run(name, func(t *testing.T) {
			_, repo, origin := publishRepo(t)
			tc.setup(t, repo)
			write(t, filepath.Join(repo, "metrics.json"), "2")
			before := run(t, origin, "rev-parse", "main")
			head := run(t, repo, "rev-parse", "HEAD")

			if out := publish(t, repo); !strings.Contains(out, tc.why) {
				t.Errorf("output %q does not say %q", out, tc.why)
			}
			if run(t, origin, "rev-parse", "main") != before || run(t, repo, "rev-parse", "HEAD") != head {
				t.Error("committed or pushed")
			}
		})
	}
}

func TestPublishRetriesFailedPush(t *testing.T) {
	_, repo, origin := publishRepo(t)
	write(t, filepath.Join(repo, "metrics.json"), "2")
	run(t, repo, "remote", "set-url", "--push", "origin", filepath.Join(origin, "missing"))
	if err := Publish(repo, io.Discard); err == nil {
		t.Fatal("push to a missing repository succeeded")
	}
	run(t, repo, "remote", "set-url", "--push", "origin", origin)

	publish(t, repo)

	if run(t, origin, "rev-parse", "main") != run(t, repo, "rev-parse", "HEAD") {
		t.Error("the earlier commit was not pushed")
	}
}

func TestCommitsSkipPublished(t *testing.T) {
	root, repo, _ := publishRepo(t)
	write(t, filepath.Join(repo, "metrics.json"), "2")
	publish(t, repo)

	obs, err := commits(root, "t@example.invalid", time.Now().Add(-time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if len(obs) != 1 { // the commit publishRepo made
		t.Errorf("%d commits counted, want 1", len(obs))
	}
}
