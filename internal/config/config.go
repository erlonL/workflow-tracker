// Package config resolves the tracker's data paths and settings file.
package config

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Config holds the resolved data directory and settings.
type Config struct {
	// DataDir is $XDG_DATA_HOME/workflow-tracker (default ~/.local/share/workflow-tracker).
	DataDir string
	// CodeRoot is the code_root setting with a leading ~ expanded (default ~/Documents/Code).
	CodeRoot string
}

type fileSettings struct {
	CodeRoot string `json:"code_root"`
}

// Load resolves paths from the XDG variables and reads
// $XDG_CONFIG_HOME/workflow-tracker/config.json. A missing file means defaults.
func Load() (Config, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return Config{}, err
	}
	dataHome := os.Getenv("XDG_DATA_HOME")
	if dataHome == "" {
		dataHome = filepath.Join(home, ".local", "share")
	}
	configHome := os.Getenv("XDG_CONFIG_HOME")
	if configHome == "" {
		configHome = filepath.Join(home, ".config")
	}

	cfg := Config{
		DataDir:  filepath.Join(dataHome, "workflow-tracker"),
		CodeRoot: filepath.Join(home, "Documents", "Code"),
	}

	data, err := os.ReadFile(filepath.Join(configHome, "workflow-tracker", "config.json"))
	if errors.Is(err, fs.ErrNotExist) {
		return cfg, nil
	}
	if err != nil {
		return Config{}, err
	}
	var s fileSettings
	if err := json.Unmarshal(data, &s); err != nil {
		return Config{}, err
	}
	if s.CodeRoot != "" {
		cfg.CodeRoot = expandHome(s.CodeRoot, home)
	}
	return cfg, nil
}

func expandHome(p, home string) string {
	if p == "~" {
		return home
	}
	if strings.HasPrefix(p, "~/") {
		return filepath.Join(home, p[2:])
	}
	return p
}

// DBPath returns the SQLite database path.
func (c Config) DBPath() string { return filepath.Join(c.DataDir, "tracker.db") }

// FocusDir returns the directory for focus files.
func (c Config) FocusDir() string { return filepath.Join(c.DataDir, "focus") }

// Trace2Dir returns the directory for Trace2 files.
func (c Config) Trace2Dir() string { return filepath.Join(c.DataDir, "trace2") }

// TranscriptsDir returns the transcript archive directory.
func (c Config) TranscriptsDir() string { return filepath.Join(c.DataDir, "transcripts") }

// RetrosDir returns the retro directory.
func (c Config) RetrosDir() string { return filepath.Join(c.DataDir, "retros") }

// ReportsDir returns the reports directory.
func (c Config) ReportsDir() string { return filepath.Join(c.DataDir, "reports") }

// EnsureDataDirs creates the data directory and its subdirectories with mode 0700.
func (c Config) EnsureDataDirs() error {
	for _, d := range []string{c.DataDir, c.FocusDir(), c.Trace2Dir(), c.TranscriptsDir(), c.RetrosDir(), c.ReportsDir()} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			return err
		}
		if err := os.Chmod(d, 0o700); err != nil {
			return err
		}
	}
	return nil
}
