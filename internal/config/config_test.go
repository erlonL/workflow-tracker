package config

import (
	"os"
	"path/filepath"
	"testing"
)

func setHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_DATA_HOME", "")
	t.Setenv("XDG_CONFIG_HOME", "")
	return home
}

func TestDefaults(t *testing.T) {
	home := setHome(t)
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(home, ".local/share/workflow-tracker"); cfg.DataDir != want {
		t.Errorf("DataDir = %q, want %q", cfg.DataDir, want)
	}
	if want := filepath.Join(home, "Documents/Code"); cfg.CodeRoot != want {
		t.Errorf("CodeRoot = %q, want %q", cfg.CodeRoot, want)
	}
	paths := map[string]string{
		cfg.DBPath():         "tracker.db",
		cfg.FocusDir():       "focus",
		cfg.Trace2Dir():      "trace2",
		cfg.TranscriptsDir(): "transcripts",
		cfg.RetrosDir():      "retros",
		cfg.DigestsDir():     "digests",
		cfg.ReportsDir():     "reports",
	}
	for got, name := range paths {
		if want := filepath.Join(cfg.DataDir, name); got != want {
			t.Errorf("path = %q, want %q", got, want)
		}
	}
}

func TestEnvOverrides(t *testing.T) {
	setHome(t)
	data, conf := t.TempDir(), t.TempDir()
	t.Setenv("XDG_DATA_HOME", data)
	t.Setenv("XDG_CONFIG_HOME", conf)
	writeConfig(t, conf, `{"code_root": "/srv/code"}`)
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(data, "workflow-tracker"); cfg.DataDir != want {
		t.Errorf("DataDir = %q, want %q", cfg.DataDir, want)
	}
	if cfg.CodeRoot != "/srv/code" {
		t.Errorf("CodeRoot = %q, want /srv/code (read from XDG_CONFIG_HOME)", cfg.CodeRoot)
	}
}

func TestMissingConfigFile(t *testing.T) {
	home := setHome(t)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "does-not-exist"))
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(home, "Documents/Code"); cfg.CodeRoot != want {
		t.Errorf("CodeRoot = %q, want %q", cfg.CodeRoot, want)
	}
}

func TestCodeRootTildeExpansion(t *testing.T) {
	home := setHome(t)
	writeConfig(t, filepath.Join(home, ".config"), `{"code_root": "~/src"}`)
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(home, "src"); cfg.CodeRoot != want {
		t.Errorf("CodeRoot = %q, want %q", cfg.CodeRoot, want)
	}
}

func TestInvalidConfigFile(t *testing.T) {
	home := setHome(t)
	writeConfig(t, filepath.Join(home, ".config"), `{not json`)
	if _, err := Load(); err == nil {
		t.Fatal("Load succeeded on invalid JSON")
	}
}

func TestEnsureDataDirs(t *testing.T) {
	cfg := Config{DataDir: filepath.Join(t.TempDir(), "workflow-tracker")}
	if err := cfg.EnsureDataDirs(); err != nil {
		t.Fatal(err)
	}
	for _, d := range []string{cfg.DataDir, cfg.FocusDir(), cfg.Trace2Dir(), cfg.TranscriptsDir(), cfg.RetrosDir(), cfg.DigestsDir(), cfg.ReportsDir()} {
		fi, err := os.Stat(d)
		if err != nil {
			t.Fatal(err)
		}
		if got := fi.Mode().Perm(); got != 0o700 {
			t.Errorf("%s mode = %o, want 700", d, got)
		}
	}
}

func writeConfig(t *testing.T, configHome, body string) {
	t.Helper()
	dir := filepath.Join(configHome, "workflow-tracker")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "config.json"), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}
