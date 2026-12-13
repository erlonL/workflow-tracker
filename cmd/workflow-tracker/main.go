// Command workflow-tracker captures and analyzes the author's development workflow.
package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/erlonL/workflow-tracker/internal/analyze"
	"github.com/erlonL/workflow-tracker/internal/config"
	"github.com/erlonL/workflow-tracker/internal/decisions"
	"github.com/erlonL/workflow-tracker/internal/install"
	"github.com/erlonL/workflow-tracker/internal/redact"
	"github.com/erlonL/workflow-tracker/internal/store"
	"github.com/erlonL/workflow-tracker/internal/sync"
)

const usage = `usage:
  workflow-tracker sync
  workflow-tracker analyze [--since DATE] [--until DATE] [--model M] [--effort E]
                           [--synth-model M] [--synth-effort E]
  workflow-tracker decisions [--dir DIR]
  workflow-tracker accept N [--report ID] [--dir DIR] [--model M]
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
	case cmd == "accept" && len(os.Args) > 2:
		err = runAccept(os.Args[2], os.Args[3:])
	case cmd == "decisions":
		err = runDecisions(os.Args[2:])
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
	model := fs.String("model", "", "model for per-session retros (claude --model value)")
	effort := fs.String("effort", "", "effort level for per-session retros (claude --effort value)")
	synthModel := fs.String("synth-model", "", "model for per-project sub-runs and the merge")
	synthEffort := fs.String("synth-effort", "", "effort level for per-project sub-runs and the merge")
	fs.Parse(args)
	if fs.NArg() > 0 {
		fs.Usage()
		os.Exit(2)
	}
	opts := analyze.Options{
		Session: analyze.Model{Name: *model, Effort: *effort},
		Synth:   analyze.Model{Name: *synthModel, Effort: *synthEffort},
	}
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
	// Scrub the user's own git name from prompts and replies.
	redact.SetLiterals(gitConfig("user.name"))
	return analyze.Run(cfg, opts)
}

// gitConfig returns a git config value, or "" if it is unset.
func gitConfig(key string) string {
	out, _ := exec.Command("git", "config", "--get", key).Output()
	return strings.TrimSpace(string(out))
}

func runDecisions(args []string) error {
	fs := flag.NewFlagSet("decisions", flag.ExitOnError)
	fs.Usage = func() { fmt.Fprintln(os.Stderr, usage) }
	dir := fs.String("dir", "", "directory of decisions.json; metrics.json is written there")
	fs.Parse(args)
	if fs.NArg() > 0 {
		fs.Usage()
		os.Exit(2)
	}
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if *dir == "" {
		*dir = cfg.DecisionsDir()
		// The daily timer also runs where no decisions are kept.
		if _, err := os.Stat(*dir); os.IsNotExist(err) {
			fmt.Println("no decisions in", *dir)
			return nil
		}
	}
	redact.SetLiterals(gitConfig("user.name"))
	return decisions.Run(cfg, *dir, gitConfig("user.email"), time.Now())
}

// runAccept records suggestion n of a report as a decision and measures it.
func runAccept(n string, args []string) error {
	fs := flag.NewFlagSet("accept", flag.ExitOnError)
	fs.Usage = func() { fmt.Fprintln(os.Stderr, usage) }
	report := fs.String("report", "", "report ID (default the newest)")
	dir := fs.String("dir", "", "directory of decisions.json")
	model := fs.String("model", "sonnet", "model that writes the entry (claude --model value)")
	fs.Parse(args)
	num, err := strconv.Atoi(n)
	if err != nil || num < 1 || fs.NArg() > 0 {
		fs.Usage()
		os.Exit(2)
	}
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if *dir == "" {
		*dir = cfg.DecisionsDir()
	}
	redact.SetLiterals(gitConfig("user.name"))
	agent := func(dirs []string, prompt string) (string, error) {
		return analyze.RunReadOnly(analyze.Model{Name: *model}, dirs[0], dirs, prompt)
	}
	d, err := decisions.Accept(cfg, *dir, *report, num, agent, time.Now())
	if err != nil {
		return err
	}
	fmt.Printf("%s\n\nProblem: %s\nWhere: %s\nDecision: %s\nMetric: %s\n\nSaved to %s/decisions.json. Review it before publishing.\n",
		d.Title, d.Problem, d.Where, d.Decision, d.Metric.Kind, *dir)
	return decisions.Run(cfg, *dir, gitConfig("user.email"), time.Now())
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
