package install

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/erlonL/workflow-tracker/internal/store"
)

// Status prints what the tracker is doing: last sync, newest focus and
// transcript activity, git wiring, last analysis run and timer state.
func (e Env) Status() error {
	c := e.Cfg
	w := e.Out

	if _, err := os.Stat(c.DBPath()); err != nil {
		fmt.Fprintln(w, "last sync:       never (no database)")
	} else if st, err := store.OpenReadOnly(c.DBPath()); err != nil {
		fmt.Fprintf(w, "last sync:       cannot open database: %v\n", err)
	} else {
		r, ok, err := st.LatestSyncRun()
		st.Close()
		switch {
		case err != nil:
			fmt.Fprintf(w, "last sync:       error reading: %v\n", err)
		case !ok:
			fmt.Fprintln(w, "last sync:       never")
		case r.Error != "":
			fmt.Fprintf(w, "last sync:       %s FAILED: %s\n", r.StartedAt.Local().Format(time.RFC3339), r.Error)
		default:
			fmt.Fprintf(w, "last sync:       %s ok\n", r.StartedAt.Local().Format(time.RFC3339))
		}
	}

	fmt.Fprintf(w, "newest focus:    %s\n", newest(c.FocusDir()))
	fmt.Fprintf(w, "newest transcript copy: %s\n", newest(c.TranscriptsDir()))

	switch cur := e.gitTarget(); cur {
	case "":
		fmt.Fprintf(w, "trace2 target:   UNSET (want %s)\n", c.Trace2File())
	case c.Trace2File():
		fmt.Fprintln(w, "trace2 target:   ok")
	default:
		fmt.Fprintf(w, "trace2 target:   MISMATCH: %s (want %s)\n", cur, c.Trace2File())
	}

	fmt.Fprintf(w, "last analysis:   %s\n", lastAnalysis(c.ReportsDir()))
	fmt.Fprintf(w, "last workflow:   %s\n", lastWorkflow(c.ReportsDir()))
	fmt.Fprintf(w, "profile:         %s\n", profileAge(filepath.Join(c.DataDir, "profile.md")))

	for _, t := range timers {
		out, _ := e.Run("systemctl", "--user", "is-active", t)
		if out == "" {
			out = "unknown"
		}
		fmt.Fprintf(w, "%-38s %s\n", t+":", out)
	}
	return nil
}

// newest returns the newest file modification time under dir.
func newest(dir string) string {
	var best time.Time
	filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if info, err := d.Info(); err == nil && info.ModTime().After(best) {
			best = info.ModTime()
		}
		return nil
	})
	if best.IsZero() {
		return "none"
	}
	return best.Local().Format(time.RFC3339)
}

// lastAnalysis describes the run.json with the newest run directory name.
func lastAnalysis(reportsDir string) string {
	paths, _ := filepath.Glob(filepath.Join(reportsDir, "*", "run.json"))
	if len(paths) == 0 {
		return "none"
	}
	p := paths[len(paths)-1] // glob returns sorted; run IDs sort by time
	b, err := os.ReadFile(p)
	if err != nil {
		return "unreadable " + p
	}
	var rec struct {
		Status string `json:"status"`
		Until  string `json:"until"`
	}
	if json.Unmarshal(b, &rec) != nil {
		return "unreadable " + p
	}
	return fmt.Sprintf("%s (window ends %s)", rec.Status, rec.Until)
}

// lastWorkflow returns the run ID of the newest workflow.md, or "none".
func lastWorkflow(reportsDir string) string {
	paths, _ := filepath.Glob(filepath.Join(reportsDir, "*", "workflow.md"))
	if len(paths) == 0 {
		return "none"
	}
	return filepath.Base(filepath.Dir(paths[len(paths)-1])) // run IDs sort by time
}

// profileAge returns how long ago the profile was changed, or "missing".
func profileAge(path string) string {
	fi, err := os.Stat(path)
	if err != nil {
		return "missing (" + path + ")"
	}
	return fmt.Sprintf("changed %d days ago", int(time.Since(fi.ModTime()).Hours()/24))
}
