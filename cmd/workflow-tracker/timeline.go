package main

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/erlonL/workflow-tracker/internal/config"
	"github.com/erlonL/workflow-tracker/internal/redact"
	"github.com/erlonL/workflow-tracker/internal/store"
	"github.com/erlonL/workflow-tracker/internal/timeline"
)

// runTimeline writes the clustered timeline HTML for a window (spec 004).
func runTimeline(args []string) error {
	fs := flag.NewFlagSet("timeline", flag.ExitOnError)
	fs.Usage = func() { fmt.Fprintln(os.Stderr, usage) }
	since := fs.String("since", "", "window start, YYYY-MM-DD or RFC3339 (default 7 days before until)")
	until := fs.String("until", "", "window end, YYYY-MM-DD or RFC3339 (default now)")
	gap := fs.Duration("gap", timeline.DefaultGap, "longest gap inside one block")
	out := fs.String("out", "", "output file (default <data dir>/timelines/<window>.html)")
	fs.Parse(args)
	if fs.NArg() > 0 {
		fs.Usage()
		os.Exit(2)
	}
	u, err := parseDate(*until)
	if err != nil {
		return err
	}
	if u.IsZero() {
		u = time.Now()
	}
	s, err := parseDate(*since)
	if err != nil {
		return err
	}
	if s.IsZero() {
		s = u.AddDate(0, 0, -7)
	}
	if *gap <= 0 {
		return fmt.Errorf("window: --gap must be longer than zero, got %s", *gap)
	}
	if !s.Before(u) {
		return fmt.Errorf("window: --since %s is not before --until %s, so there is nothing to draw",
			s.Format("2006-01-02 15:04"), u.Format("2006-01-02 15:04"))
	}
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("config: %w", err)
	}
	st, err := store.OpenReadOnly(cfg.DBPath())
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer st.Close()
	redact.SetLiterals(gitConfig("user.name"))
	d, err := timeline.Load(cfg, st, s, u)
	if err != nil {
		return fmt.Errorf("load: %w", err)
	}
	var buf bytes.Buffer
	if err := timeline.Render(&buf, d, *gap); err != nil {
		return fmt.Errorf("render: %w", err)
	}
	if *out == "" {
		*out = timeline.DefaultOut(cfg, s, u)
	}
	if err := os.MkdirAll(filepath.Dir(*out), 0o700); err != nil {
		return fmt.Errorf("write: %w", err)
	}
	if err := os.WriteFile(*out, buf.Bytes(), 0o600); err != nil {
		return fmt.Errorf("write: %w", err)
	}
	fmt.Printf("%d events in %d lanes, %d blocks at gap %s. Wrote %s\n",
		len(d.Events), len(d.Lanes), len(timeline.Cluster(d.Events, *gap)), *gap, *out)
	return nil
}
