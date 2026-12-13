// Package install puts the binary, systemd units, git setting and GNOME
// extension in place, and takes them out again. It never touches the data dir.
package install

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"

	workflowtracker "github.com/erlonL/workflow-tracker"
	"github.com/erlonL/workflow-tracker/internal/config"
)

const (
	trace2Key = "trace2.eventTarget"
	unitsDir  = "assets/systemd"
	extSrcDir = "gnome-extension/" + config.ExtensionUUID
)

var timers = []string{"workflow-tracker-sync.timer", "workflow-tracker-analyze.timer", "workflow-tracker-decisions.timer"}

// Env carries everything install, uninstall and status touch, so tests can fake it.
type Env struct {
	Cfg config.Config
	// Exe is the binary to copy to Cfg.BinPath.
	Exe string
	// Run runs a command and returns its combined output.
	Run func(name string, args ...string) (string, error)
	Out io.Writer
}

// NewEnv returns an Env that runs real commands and prints to out.
func NewEnv(cfg config.Config, out io.Writer) (Env, error) {
	exe, err := os.Executable()
	if err != nil {
		return Env{}, err
	}
	return Env{Cfg: cfg, Exe: exe, Run: runCmd, Out: out}, nil
}

func runCmd(name string, args ...string) (string, error) {
	out, err := exec.Command(name, args...).CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

// gitTarget returns the global trace2.eventTarget; "" means unset.
func (e Env) gitTarget() string {
	out, err := e.Run("git", "config", "--global", "--get", trace2Key)
	if err != nil {
		return ""
	}
	return out
}

// Install is idempotent: running it twice changes nothing the second time.
func (e Env) Install() error {
	c := e.Cfg
	if err := c.EnsureDataDirs(); err != nil {
		return err
	}
	if err := copyFile(e.Exe, c.BinPath(), 0o755); err != nil {
		return fmt.Errorf("install binary: %w", err)
	}
	fmt.Fprintf(e.Out, "binary: %s\n", c.BinPath())

	switch cur := e.gitTarget(); cur {
	case "":
		if _, err := e.Run("git", "config", "--global", trace2Key, c.Trace2File()); err != nil {
			return fmt.Errorf("set %s: %w", trace2Key, err)
		}
		fmt.Fprintf(e.Out, "git: set %s = %s\n", trace2Key, c.Trace2File())
	case c.Trace2File():
		fmt.Fprintf(e.Out, "git: %s already set\n", trace2Key)
	default:
		fmt.Fprintf(e.Out, "git: %s is already set to %s; leaving it. Tracker wants %s\n", trace2Key, cur, c.Trace2File())
	}

	if err := e.copyTree(workflowtracker.Assets, unitsDir, c.SystemdUserDir(), 0o644); err != nil {
		return fmt.Errorf("write units: %w", err)
	}
	if _, err := e.Run("systemctl", "--user", "daemon-reload"); err != nil {
		return fmt.Errorf("systemctl daemon-reload: %w", err)
	}
	for _, t := range timers {
		if out, err := e.Run("systemctl", "--user", "enable", "--now", t); err != nil {
			return fmt.Errorf("enable %s: %w: %s", t, err, out)
		}
	}
	fmt.Fprintf(e.Out, "units: enabled %s\n", strings.Join(timers, ", "))

	if err := e.copyTree(workflowtracker.Assets, extSrcDir, c.ExtensionDir(), 0o644); err != nil {
		return fmt.Errorf("copy extension: %w", err)
	}
	fmt.Fprintf(e.Out, "extension: %s\n  enable with: gnome-extensions enable %s\n  a new extension needs a log out and in on Wayland\n",
		c.ExtensionDir(), config.ExtensionUUID)

	if _, err := os.Stat(filepath.Join(c.Home, ".claude", "skills", "retro")); err != nil {
		fmt.Fprintln(e.Out, "warning: ~/.claude/skills/retro not found; analyze needs the /retro skill")
	}
	return nil
}

// Uninstall removes what Install wrote and keeps all data.
func (e Env) Uninstall() error {
	c := e.Cfg
	for _, t := range timers {
		// Ignore errors: the timer may already be gone.
		e.Run("systemctl", "--user", "disable", "--now", t)
	}
	for _, n := range unitNames() {
		if err := os.Remove(filepath.Join(c.SystemdUserDir(), n)); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	e.Run("systemctl", "--user", "daemon-reload")

	if e.gitTarget() == c.Trace2File() {
		if _, err := e.Run("git", "config", "--global", "--unset", trace2Key); err != nil {
			return fmt.Errorf("unset %s: %w", trace2Key, err)
		}
		fmt.Fprintf(e.Out, "git: unset %s\n", trace2Key)
	} else {
		fmt.Fprintf(e.Out, "git: %s does not point at the tracker; left alone\n", trace2Key)
	}
	for _, p := range []string{c.BinPath(), c.ExtensionDir()} {
		if err := os.RemoveAll(p); err != nil {
			return err
		}
	}
	fmt.Fprintf(e.Out, "removed units, binary and extension; data kept in %s\n", c.DataDir)
	return nil
}

func unitNames() []string {
	ents, _ := fs.ReadDir(workflowtracker.Assets, unitsDir)
	var out []string
	for _, en := range ents {
		out = append(out, en.Name())
	}
	return out
}

// copyTree copies the embedded tree at src into dst, writing only changed files.
func (e Env) copyTree(fsys fs.FS, src, dst string, mode os.FileMode) error {
	return fs.WalkDir(fsys, src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel := strings.TrimPrefix(strings.TrimPrefix(p, src), "/")
		target := filepath.Join(dst, filepath.FromSlash(path.Clean(rel)))
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		b, err := fs.ReadFile(fsys, p)
		if err != nil {
			return err
		}
		return writeIfChanged(target, b, mode)
	})
}

func writeIfChanged(target string, b []byte, mode os.FileMode) error {
	if old, err := os.ReadFile(target); err == nil && string(old) == string(b) {
		return nil
	}
	return writeAtomic(target, b, mode)
}

func copyFile(src, dst string, mode os.FileMode) error {
	b, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	if src == dst {
		return nil
	}
	return writeAtomic(dst, b, mode)
}

func writeAtomic(target string, b []byte, mode os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	tmp := target + ".tmp"
	if err := os.WriteFile(tmp, b, mode); err != nil {
		return err
	}
	if err := os.Chmod(tmp, mode); err != nil {
		return err
	}
	return os.Rename(tmp, target)
}
