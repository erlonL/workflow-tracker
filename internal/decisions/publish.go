package decisions

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
)

const (
	// publishTrailer marks the commits Publish makes. The commit measure skips
	// them: they are not commits the author wrote.
	publishTrailer = "Decisions-Publish"
	publishSubject = "chore(decisions): refresh metrics"
)

// Publish commits dir/metrics.json, with the README.md table made from it, and
// pushes them to origin/main. It commits no other file. It does nothing, and
// says why on out, unless the branch is main, is not behind origin/main and has
// no unpushed commit other than its own, so the author's unfinished work is
// never pushed. A push that failed is tried again on the next call.
func Publish(dir string, out io.Writer) error {
	skip := func(why string) error {
		fmt.Fprintln(out, "metrics not published:", why)
		return nil
	}
	branch, err := git(dir, "rev-parse", "--abbrev-ref", "HEAD")
	if err != nil {
		return err
	}
	if branch != "main" {
		return skip("the branch is " + branch + ", not main")
	}
	if _, err := git(dir, "fetch", "--quiet", "origin", "main"); err != nil {
		return err
	}
	behind, err := git(dir, "rev-list", "--count", "HEAD..origin/main")
	if err != nil {
		return err
	}
	if behind != "0" {
		return skip("main is behind origin/main")
	}
	ahead, err := git(dir, "log", "--format=%h%x1f%(trailers:key="+publishTrailer+",valueonly,separator=%x2C)", "origin/main..HEAD")
	if err != nil {
		return err
	}
	var unpushed []string
	if ahead != "" {
		unpushed = strings.Split(ahead, "\n")
	}
	for _, l := range unpushed {
		if hash, mark, _ := strings.Cut(l, "\x1f"); mark == "" {
			return skip("commit " + hash + " is not pushed yet")
		}
	}
	paths := []string{"metrics.json"}
	readme, err := publishReadme(dir)
	switch {
	case err != nil: // the metrics are published without the table
		fmt.Fprintln(out, "README.md not updated:", err)
	case readme != "":
		paths = append(paths, readme)
	}
	changed, err := git(dir, append([]string{"status", "--porcelain", "--"}, paths...)...)
	if err != nil {
		return err
	}
	switch {
	case changed != "":
		commit := []string{"commit", "--quiet", "-m", publishSubject, "-m", publishTrailer + ": auto", "--"}
		if _, err := git(dir, append(commit, paths...)...); err != nil {
			return err
		}
	case len(unpushed) == 0:
		return skip("no change")
	}
	if _, err := git(dir, "push", "--quiet", "origin", "main"); err != nil {
		return err
	}
	fmt.Fprintln(out, "metrics published to origin/main")
	return nil
}

// publishReadme rewrites the README table and returns the file to commit, or ""
// when there is no table. It leaves alone a README that differs from HEAD
// outside the table, so the author's edits are never committed.
func publishReadme(dir string) (string, error) {
	path, text, err := readReadme(dir)
	if err != nil || path == "" {
		return "", err
	}
	head, err := git(dir, "show", "HEAD:README.md")
	if err != nil {
		return "", err
	}
	if outsideBlock(head) != outsideBlock(text) {
		return "", errors.New("it has uncommitted changes outside the table")
	}
	if err := Readme(dir); err != nil {
		return "", err
	}
	return path, nil
}

// git runs a git command in dir and returns its trimmed standard output.
func git(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_TRACE2_EVENT=0") // keep it out of the activity log
	var stderr strings.Builder
	cmd.Stderr = &stderr
	b, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git %s: %w: %s", args[0], err, strings.TrimSpace(stderr.String()))
	}
	return strings.TrimSpace(string(b)), nil
}
