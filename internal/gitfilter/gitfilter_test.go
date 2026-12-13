package gitfilter

import "testing"

func TestReadOnly(t *testing.T) {
	cases := []struct {
		name string
		argv []string
		want bool
	}{
		{"status", []string{"git", "status"}, true},
		{"rev-parse", []string{"git", "rev-parse", "HEAD"}, true},
		{"diff", []string{"git", "diff", "--stat"}, true},
		{"ls-files", []string{"git", "ls-files"}, true},
		{"log", []string{"git", "log", "-1"}, true},
		{"show", []string{"git", "show", "HEAD"}, true},
		{"blame", []string{"git", "blame", "x.go"}, true},
		{"stash", []string{"git", "-c", "a=b", "stash", "list"}, true},
		{"stash", []string{"git", "stash", "show"}, true},
		{"stash", []string{"git", "stash"}, false},
		{"stash", []string{"git", "stash", "pop"}, false},
		{"worktree", []string{"git", "worktree", "list", "--porcelain"}, true},
		{"worktree", []string{"git", "worktree", "add", "x"}, false},
		{"commit", []string{"git", "commit", "-m", "x"}, false},
		{"push", []string{"git", "push"}, false},
		{"checkout", []string{"git", "checkout", "main"}, false},
		{"remote", []string{"git", "remote"}, true},
		{"remote", []string{"git", "remote", "-v"}, true},
		{"remote", []string{"git", "remote", "get-url", "origin"}, true},
		{"remote", []string{"git", "remote", "add", "o", "u"}, false},
		{"remote", []string{"git", "remote", "remove", "o"}, false},
		{"remote", []string{"git", "-C", "/x", "remote", "-v"}, true},
		{"config", []string{"git", "config", "user.name"}, true},
		{"config", []string{"git", "config", "--get", "user.name"}, true},
		{"config", []string{"git", "config", "--list"}, true},
		{"config", []string{"git", "config", "get", "user.name"}, true},
		{"config", []string{"git", "config", "user.name", "Bob"}, false},
		{"config", []string{"git", "config", "--unset", "user.name"}, false},
		{"config", []string{"git", "config", "--add", "a.b", "c"}, false},
	}
	for _, c := range cases {
		if got := ReadOnly(c.name, c.argv); got != c.want {
			t.Errorf("ReadOnly(%q, %v) = %v, want %v", c.name, c.argv, got, c.want)
		}
	}
}
