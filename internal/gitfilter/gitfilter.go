// Package gitfilter decides which git commands are noise.
package gitfilter

import "strings"

// readOnlyCmds are git commands that only read repository state. Editors
// and agents run them hundreds of times an hour.
var readOnlyCmds = map[string]bool{
	"rev-parse": true, "status": true, "diff": true, "ls-files": true, "cat-file": true,
	"for-each-ref": true, "show-ref": true, "symbolic-ref": true, "rev-list": true,
	"merge-base": true, "check-ignore": true, "var": true,
	"log": true, "show": true, "blame": true,
}

// ReadOnly reports whether a git command is read-only plumbing that the
// tracker does not record: the commands in readOnlyCmds, `remote` listing or
// showing remotes, `stash list` and `stash show`, `worktree list`, and
// `config` reads.
func ReadOnly(name string, argv []string) bool {
	if readOnlyCmds[name] {
		return true
	}
	if name != "remote" && name != "config" && name != "stash" && name != "worktree" {
		return false
	}
	// Skip argv[0] and git's global options to find the arguments after
	// the subcommand.
	var rest []string
	for i := 1; i < len(argv); i++ {
		a := argv[i]
		switch {
		case a == "-C" || a == "-c" || a == "--git-dir" || a == "--work-tree" || a == "--namespace":
			i++
		case strings.HasPrefix(a, "-"):
		default:
			rest = argv[i+1:]
			i = len(argv)
		}
	}
	switch name {
	case "stash":
		return len(rest) > 0 && (rest[0] == "list" || rest[0] == "show")
	case "worktree":
		return len(rest) > 0 && rest[0] == "list"
	case "remote":
		for len(rest) > 0 && (rest[0] == "-v" || rest[0] == "--verbose") {
			rest = rest[1:]
		}
		return len(rest) == 0 || rest[0] == "get-url" || rest[0] == "show"
	}
	if len(rest) > 0 && (rest[0] == "get" || rest[0] == "list") {
		return true
	}
	positional := 0
	for i := 0; i < len(rest); i++ {
		switch a := rest[i]; a {
		case "--get", "--get-all", "--get-regexp", "--list", "-l":
			return true
		case "-f", "--file", "--blob", "--type", "--default":
			i++
		case "--unset", "--unset-all", "--add", "--replace-all", "--rename-section", "--remove-section", "--edit", "-e":
			return false
		default:
			if !strings.HasPrefix(a, "-") {
				positional++
			}
		}
	}
	return positional == 1
}
