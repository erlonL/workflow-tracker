package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/erlonL/workflow-tracker/internal/config"
	"github.com/erlonL/workflow-tracker/internal/store"
)

// timelineEnv points the tracker at an empty home, with an empty code root.
func timelineEnv(t *testing.T) config.Config {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_DATA_HOME", filepath.Join(home, "data"))
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "config"))
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(cfg.CodeRoot, 0o755); err != nil {
		t.Fatal(err)
	}
	return cfg
}

func TestTimelineRejectsBadWindow(t *testing.T) {
	timelineEnv(t)
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"--since", "2026-12-10", "--until", "2026-12-09"}, "not before --until"},
		{[]string{"--since", "2026-12-10", "--until", "2026-12-10"}, "not before --until"},
		{[]string{"--gap", "0s"}, "--gap"},
		{[]string{"--since", "yesterday"}, "bad date"},
	} {
		err := runTimeline(c.args)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%v: err = %v, want one containing %q", c.args, err, c.want)
		}
	}
}

func TestTimelineNamesTheStepThatFailed(t *testing.T) {
	timelineEnv(t) // no database
	err := runTimeline([]string{"--since", "2026-12-01", "--until", "2026-12-08"})
	if err == nil || !strings.Contains(err.Error(), "open database") {
		t.Errorf("err = %v, want one naming the database", err)
	}
}

func TestTimelineWritesPrivateFile(t *testing.T) {
	cfg := timelineEnv(t)
	if err := os.MkdirAll(cfg.DataDir, 0o700); err != nil {
		t.Fatal(err)
	}
	st, err := store.OpenReadWrite(cfg.DBPath())
	if err != nil {
		t.Fatal(err)
	}
	st.Close()

	out := filepath.Join(t.TempDir(), "sub", "t.html")
	if err := runTimeline([]string{"--since", "2026-12-01", "--until", "2026-12-08", "--out", out}); err != nil {
		t.Fatal(err)
	}
	fi, err := os.Stat(out)
	if err != nil {
		t.Fatal(err)
	}
	if fi.Mode().Perm() != 0o600 {
		t.Errorf("mode = %v, want 0600", fi.Mode().Perm())
	}
	// The default path is under the data directory, not under site/.
	if err := runTimeline([]string{"--since", "2026-12-01", "--until", "2026-12-08"}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(cfg.DataDir, "timelines", "2026-12-01_2026-12-08.html")); err != nil {
		t.Errorf("default output: %v", err)
	}
}
