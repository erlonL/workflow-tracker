// Package gitrepo finds git repositories.
package gitrepo

import (
	"io/fs"
	"os"
	"path/filepath"
)

// Walk calls fn with the path of each repository under root. A directory with
// a .git directory is a repository and is not descended into. A .git file (a
// linked worktree or submodule) is skipped: its branches are in the main
// repository. Unreadable subdirectories are skipped.
func Walk(root string, fn func(path string)) error {
	return filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			if p == root {
				return err
			}
			return nil
		}
		if !d.IsDir() || p == root {
			return nil
		}
		fi, err := os.Lstat(filepath.Join(p, ".git"))
		if err != nil {
			return nil
		}
		if fi.IsDir() {
			fn(p)
		}
		return filepath.SkipDir
	})
}
