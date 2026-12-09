// Command workflow-tracker captures and analyzes the author's development workflow.
package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/erlonL/workflow-tracker/internal/analyze"
	"github.com/erlonL/workflow-tracker/internal/config"
	"github.com/erlonL/workflow-tracker/internal/install"
	"github.com/erlonL/workflow-tracker/internal/store"
	"github.com/erlonL/workflow-tracker/internal/sync"
)

const usage = `usage:
  workflow-tracker sync
  workflow-tracker analyze [--since DATE] [--until DATE]
  workflow-tracker status
  workflow-tracker install
  workflow-tracker uninstall

DATE is YYYY-MM-DD (local midnight) or RFC3339.`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	var err error
	switch cmd := os.Args[1]; {
	case cmd == "sync" && len(os.Args) == 2:
		err = runSync()
	case cmd == "analyze":
		err = runAnalyze(os.Args[2:])
	case (cmd == "status" || cmd == "install" || cmd == "uninstall") && len(os.Args) == 2:
		err = runInstall(cmd)
	default:
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "workflow-tracker %s: %v\n", os.Args[1], err)
		os.Exit(1)
	}
}

func runAnalyze(args []string) error {
	fs := flag.NewFlagSet("analyze", flag.ExitOnError)
	fs.Usage = func() { fmt.Fprintln(os.Stderr, usage) }
	since := fs.String("since", "", "window start, YYYY-MM-DD or RFC3339")
	until := fs.String("until", "", "window end, YYYY-MM-DD or RFC3339 (default now)")
	fs.Parse(args)
	if fs.NArg() > 0 {
		fs.Usage()
		os.Exit(2)
	}
	var opts analyze.Options
	var err error
	if opts.Since, err = parseDate(*since); err != nil {
		return err
	}
	if opts.Until, err = parseDate(*until); err != nil {
		return err
	}
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	return analyze.Run(cfg, opts)
}

// parseDate parses YYYY-MM-DD as local midnight, or RFC3339. "" gives the zero time.
func parseDate(s string) (time.Time, error) {
	if s == "" {
		return time.Time{}, nil
	}
	if t, err := time.ParseInLocation("2006-01-02", s, time.Local); err == nil {
		return t, nil
	}
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return time.Time{}, fmt.Errorf("bad date %q: want YYYY-MM-DD or RFC3339", s)
	}
	return t, nil
}

func runSync() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if err := cfg.EnsureDataDirs(); err != nil {
		return err
	}
	st, err := store.OpenReadWrite(cfg.DBPath())
	if err != nil {
		return err
	}
	defer st.Close()
	return sync.Run(cfg, st, time.Now())
}

func runInstall(cmd string) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	env, err := install.NewEnv(cfg, os.Stdout)
	if err != nil {
		return err
	}
	switch cmd {
	case "install":
		return env.Install()
	case "uninstall":
		return env.Uninstall()
	}
	return env.Status()
}
