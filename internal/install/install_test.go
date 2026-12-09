package install

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/erlonL/workflow-tracker/internal/config"
)

type fake struct {
	target string // simulated global trace2.eventTarget
	calls  []string
}

func (f *fake) run(name string, args ...string) (string, error) {
	f.calls = append(f.calls, name+" "+strings.Join(args, " "))
	if name != "git" {
		return "", nil
	}
	switch {
	case contains(args, "--get"):
		if f.target == "" {
			return "", errors.New("exit 1")
		}
		return f.target, nil
	case contains(args, "--unset"):
		f.target = ""
	default:
		f.target = args[len(args)-1]
	}
	return "", nil
}

func contains(a []string, s string) bool {
	for _, x := range a {
		if x == s {
			return true
		}
	}
	return false
}

func setup(t *testing.T) (Env, *fake, *bytes.Buffer) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_DATA_HOME", "")
	t.Setenv("XDG_CONFIG_HOME", "")
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	exe := filepath.Join(t.TempDir(), "wt")
	if err := os.WriteFile(exe, []byte("binary"), 0o755); err != nil {
		t.Fatal(err)
	}
	f := &fake{}
	var out bytes.Buffer
	return Env{Cfg: cfg, Exe: exe, Run: f.run, Out: &out}, f, &out
}

func TestInstallFresh(t *testing.T) {
	e, f, _ := setup(t)
	if err := e.Install(); err != nil {
		t.Fatal(err)
	}
	c := e.Cfg
	if f.target != c.Trace2File() {
		t.Errorf("target = %q", f.target)
	}
	for _, p := range []string{
		c.BinPath(),
		filepath.Join(c.SystemdUserDir(), "workflow-tracker-sync.timer"),
		filepath.Join(c.SystemdUserDir(), "workflow-tracker-analyze.service"),
		filepath.Join(c.ExtensionDir(), "extension.js"),
		filepath.Join(c.ExtensionDir(), "metadata.json"),
		c.FocusDir(),
	} {
		if _, err := os.Stat(p); err != nil {
			t.Errorf("missing %s", p)
		}
	}
	if !contains(f.calls, "systemctl --user enable --now workflow-tracker-sync.timer") {
		t.Errorf("sync timer not enabled: %v", f.calls)
	}
}

func TestInstallIdempotent(t *testing.T) {
	e, f, _ := setup(t)
	for i := 0; i < 2; i++ {
		if err := e.Install(); err != nil {
			t.Fatal(err)
		}
	}
	if f.target != e.Cfg.Trace2File() {
		t.Errorf("target = %q", f.target)
	}
}

func TestInstallKeepsForeignTarget(t *testing.T) {
	e, f, out := setup(t)
	f.target = "/elsewhere/events.jsonl"
	if err := e.Install(); err != nil {
		t.Fatal(err)
	}
	if f.target != "/elsewhere/events.jsonl" {
		t.Errorf("target overwritten: %q", f.target)
	}
	if !strings.Contains(out.String(), "/elsewhere/events.jsonl") || !strings.Contains(out.String(), e.Cfg.Trace2File()) {
		t.Errorf("output lacks both values:\n%s", out)
	}
}

func TestUninstallKeepsData(t *testing.T) {
	e, f, _ := setup(t)
	if err := e.Install(); err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join(e.Cfg.DataDir, "tracker.db")
	os.WriteFile(marker, []byte("data"), 0o600)
	if err := e.Uninstall(); err != nil {
		t.Fatal(err)
	}
	if f.target != "" {
		t.Errorf("target not unset: %q", f.target)
	}
	for _, p := range []string{e.Cfg.BinPath(), e.Cfg.ExtensionDir(), filepath.Join(e.Cfg.SystemdUserDir(), "workflow-tracker-sync.timer")} {
		if _, err := os.Stat(p); err == nil {
			t.Errorf("still present: %s", p)
		}
	}
	if _, err := os.Stat(marker); err != nil {
		t.Error("data was removed")
	}
}

func TestUninstallLeavesForeignTarget(t *testing.T) {
	e, f, _ := setup(t)
	f.target = "/elsewhere/events.jsonl"
	if err := e.Uninstall(); err != nil {
		t.Fatal(err)
	}
	if f.target != "/elsewhere/events.jsonl" {
		t.Errorf("foreign target changed: %q", f.target)
	}
}

func TestStatus(t *testing.T) {
	e, f, out := setup(t)
	f.target = "/elsewhere/events.jsonl"
	if err := e.Status(); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"last sync:       never", "MISMATCH", "last analysis:   none", "workflow-tracker-sync.timer"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("status lacks %q:\n%s", want, out)
		}
	}
}
