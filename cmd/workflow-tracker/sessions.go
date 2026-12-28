package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/erlonL/workflow-tracker/internal/analyze"
	"github.com/erlonL/workflow-tracker/internal/config"
)

// runSessions prints the sessions of a window as JSON, with whether each is
// long enough for a retro and which run covered it. It writes nothing.
func runSessions(args []string) error {
	fs := flag.NewFlagSet("sessions", flag.ExitOnError)
	fs.Usage = flagUsage(fs, usage)
	since := fs.String("since", "", "window start, YYYY-MM-DD or RFC3339 (default 7 days before until)")
	until := fs.String("until", "", "window end, YYYY-MM-DD or RFC3339 (default now)")
	minMessages := fs.Int("min-messages", analyze.DefaultMinMessages, "fewest user messages a session needs for a retro")
	fs.Parse(args)
	if fs.NArg() > 0 || *minMessages < 1 {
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
	if !s.Before(u) {
		return fmt.Errorf("--since %s is not before --until %s", s.Format(time.RFC3339), u.Format(time.RFC3339))
	}
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	list, err := analyze.ListSessions(cfg, s, u, *minMessages)
	if err != nil {
		return err
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(list)
}
