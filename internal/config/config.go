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
	// Home is the user's home directory.
	Home string
	// ConfigHome is $XDG_CONFIG_HOME (default ~/.config).
	ConfigHome string
	// DataHome is $XDG_DATA_HOME (default ~/.local/share).
	DataHome string
	// MeasureDays is how long a decision is measured after it took effect
	// (the measure_days setting, default 30).
	MeasureDays int
}

type fileSettings struct {
	CodeRoot    string `json:"code_root"`
	MeasureDays int    `json:"measure_days"`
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
		DataDir:    filepath.Join(dataHome, "workflow-tracker"),
		CodeRoot:   filepath.Join(home, "Documents", "Code"),
		Home:       home,
		ConfigHome: configHome,
		DataHome:   dataHome,

		MeasureDays: 30,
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
	if s.MeasureDays > 0 {
		cfg.MeasureDays = s.MeasureDays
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

// FocusFile returns the live focus file the GNOME extension appends to.
func (c Config) FocusFile() string { return filepath.Join(c.FocusDir(), "focus.jsonl") }

// Trace2File returns the live Trace2 event file git appends to.
func (c Config) Trace2File() string { return filepath.Join(c.Trace2Dir(), "events.jsonl") }

// BinPath returns where install copies the binary.
func (c Config) BinPath() string { return filepath.Join(c.Home, ".local", "bin", "workflow-tracker") }

// SystemdUserDir returns the systemd user unit directory.
func (c Config) SystemdUserDir() string { return filepath.Join(c.ConfigHome, "systemd", "user") }

// ExtensionUUID is the GNOME Shell extension UUID.
const ExtensionUUID = "workflow-tracker@erlonl"

// ExtensionDir returns where the GNOME Shell extension is installed.
func (c Config) ExtensionDir() string {
	return filepath.Join(c.DataHome, "gnome-shell", "extensions", ExtensionUUID)
}

// FocusDir returns the directory for focus files.
func (c Config) FocusDir() string { return filepath.Join(c.DataDir, "focus") }

// Trace2Dir returns the directory for Trace2 files.
func (c Config) Trace2Dir() string { return filepath.Join(c.DataDir, "trace2") }

// TranscriptsDir returns the transcript archive directory.
func (c Config) TranscriptsDir() string { return filepath.Join(c.DataDir, "transcripts") }

// DecisionsDir returns the directory of decisions.json, in the tracker's own
// repository under CodeRoot.
func (c Config) DecisionsDir() string {
	return filepath.Join(c.CodeRoot, "workflow-tracker", "site", "decisions")
}

// RetrosDir returns the retro directory.
func (c Config) RetrosDir() string { return filepath.Join(c.DataDir, "retros") }

// DigestsDir returns the session digest directory.
func (c Config) DigestsDir() string { return filepath.Join(c.DataDir, "digests") }

// ReportsDir returns the reports directory.
func (c Config) ReportsDir() string { return filepath.Join(c.DataDir, "reports") }

// EnsureDataDirs creates the data directory and its subdirectories with mode 0700.
func (c Config) EnsureDataDirs() error {
	for _, d := range []string{c.DataDir, c.FocusDir(), c.Trace2Dir(), c.TranscriptsDir(), c.RetrosDir(), c.DigestsDir(), c.ReportsDir()} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			return err
		}
		if err := os.Chmod(d, 0o700); err != nil {
			return err
		}
	}
	return nil
}
