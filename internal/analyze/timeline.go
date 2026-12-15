package analyze

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"

	"github.com/erlonL/workflow-tracker/internal/timeline"
)

// writeTimeline draws the timeline (spec 004) of the run's window into the
// run directory, next to the report that cites the same record IDs, and
// refreshes <data dir>/timelines/latest.html. The timeline is a view over the
// recorded data and needs nothing from the analysis, so the caller treats an
// error here as a warning: it never changes the run's status.
func (r *run) writeTimeline() error {
	d, err := timeline.Load(r.cfg, r.st, r.since, r.until)
	if err != nil {
		return fmt.Errorf("load: %w", err)
	}
	var page bytes.Buffer
	if err := timeline.Render(&page, d, timeline.DefaultGap); err != nil {
		return fmt.Errorf("render: %w", err)
	}
	if err := writeFile(filepath.Join(r.dir, "timeline.html"), page.String()); err != nil {
		return err
	}
	latest := filepath.Join(r.cfg.DataDir, "timelines", "latest.html")
	if err := os.MkdirAll(filepath.Dir(latest), 0o700); err != nil {
		return err
	}
	// Replace the file in one step, so a browser reload never reads half a page.
	tmp := latest + ".tmp"
	if err := writeFile(tmp, page.String()); err != nil {
		return err
	}
	return os.Rename(tmp, latest)
}
