package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/erlonL/workflow-tracker/internal/config"
	"github.com/erlonL/workflow-tracker/internal/decisions"
	"github.com/erlonL/workflow-tracker/internal/redact"
)

const decisionsUsage = `usage:
  workflow-tracker decisions [--dir DIR] [--publish]         measure the decisions;
                                                             --publish pushes metrics.json
                                                             and the README table
  workflow-tracker decisions readme [--dir DIR]              rewrite the README table
  workflow-tracker decisions show SOURCE
  workflow-tracker decisions approve SOURCE [--hash H]       needs a terminal
  workflow-tracker decisions reject SOURCE [--reason TEXT]
  workflow-tracker decisions note ID TEXT                    needs a terminal
  workflow-tracker decisions remeasure FILE                  needs a terminal
  workflow-tracker decisions close ID [--reason TEXT]
  workflow-tracker decisions list
  workflow-tracker decisions verify [--dir DIR]
  workflow-tracker decisions hash [--dir DIR]                the hash decisions.pt.json holds in "of"
  workflow-tracker decisions backfill                        needs a terminal
  workflow-tracker decisions approve-existing ID             needs a terminal

SOURCE is <report>#<number>; a decision's ID also works once it is staged.
FILE is JSON: {"<id>": {"metric": {...}, "note": "added to the updates"}}.`

// runDecisions measures the decisions, or runs one of the lifecycle commands.
func runDecisions(args []string) error {
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		return runLifecycle(args[0], args[1:])
	}
	fs := flag.NewFlagSet("decisions", flag.ExitOnError)
	fs.Usage = flagUsage(fs, decisionsUsage)
	dir := fs.String("dir", "", "directory of decisions.json; metrics.json is written there")
	publish := fs.Bool("publish", false, "commit and push metrics.json and the README table")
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
	if err := decisions.Run(cfg, *dir, gitConfig("user.email"), time.Now()); err != nil || !*publish {
		return err
	}
	return decisions.Publish(*dir, os.Stdout)
}

func runLifecycle(sub string, args []string) error {
	fs := flag.NewFlagSet("decisions "+sub, flag.ExitOnError)
	fs.Usage = flagUsage(fs, decisionsUsage)
	dir := fs.String("dir", "", "directory of decisions.json")
	hash := fs.String("hash", "", "approve: the hash the staged draft must have")
	reason := fs.String("reason", "", "reject, close: why")
	// Flags may follow the arguments: decisions approve SOURCE --hash H.
	var pos []string
	for len(args) > 0 {
		fs.Parse(args)
		args = fs.Args()
		if len(args) > 0 {
			pos, args = append(pos, args[0]), args[1:]
		}
	}
	want := map[string]int{"show": 1, "approve": 1, "reject": 1, "note": 2, "remeasure": 1, "close": 1, "list": 0, "verify": 0, "hash": 0, "readme": 0, "backfill": 0, "approve-existing": 1}
	if n, ok := want[sub]; !ok || len(pos) != n {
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
	confirm := decisions.TerminalConfirm(os.Stdin, os.Stdout)
	now := time.Now()
	switch sub {
	case "show":
		d, h, err := decisions.Show(cfg, pos[0])
		if err != nil {
			return err
		}
		fmt.Printf("%s\n\nProblem: %s\nWhere: %s\nDecision: %s\nMetric: %s\n\nSource: %s\nHash: %s\n",
			d.Title, d.Problem, d.Where, d.Decision, d.Metric.Kind, d.Source, h)
	case "approve":
		ok, err := decisions.Approve(cfg, *dir, pos[0], *hash, confirm, gitConfig("user.email"), now)
		if ok {
			fmt.Printf("\nPublished to %s. Commit and push it when you are ready.\n", *dir)
		} else if err == nil {
			fmt.Println(pos[0], "is already published.")
		}
		return err
	case "reject":
		return decisions.Reject(cfg, pos[0], *reason, now)
	case "note":
		return decisions.Note(cfg, *dir, pos[0], pos[1], confirm, now)
	case "remeasure":
		b, err := os.ReadFile(pos[0])
		if err != nil {
			return err
		}
		var changes map[string]decisions.Change
		dec := json.NewDecoder(bytes.NewReader(b))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&changes); err != nil {
			return fmt.Errorf("%s: %w", pos[0], err)
		}
		return decisions.Remeasure(cfg, *dir, changes, confirm, now)
	case "close":
		return decisions.Close(cfg, pos[0], *reason, now)
	case "list":
		sts, err := decisions.List(cfg)
		if err != nil {
			return err
		}
		for _, s := range sts {
			state := s.State
			if s.Reason != "" {
				state += " (" + s.Reason + ")"
			}
			fmt.Printf("%-40s %-28s %s\n", s.Name(), state, s.At.Local().Format("2006-01-02 15:04"))
		}
	case "verify":
		if err := decisions.Verify(*dir); err != nil {
			return err
		}
		fmt.Println("every decision has an approval for its current text")
		if missing, _ := decisions.VerifyTranslations(*dir); len(missing) > 0 {
			fmt.Println("no Portuguese text yet (shown in English):", strings.Join(missing, ", "))
		}
	case "readme":
		return decisions.Readme(*dir)
	case "hash":
		hs, err := decisions.Hashes(*dir)
		if err != nil {
			return err
		}
		for _, h := range hs {
			fmt.Printf("%-48s %s\n", h.ID, h.Of)
		}
	case "approve-existing":
		if err := decisions.ApproveExisting(cfg, *dir, pos[0], confirm, now); err != nil {
			return err
		}
		fmt.Printf("\nRecorded %s as approved and measuring.\n", pos[0])
	case "backfill":
		n, err := decisions.Backfill(cfg, *dir, confirm, now)
		if err == nil {
			fmt.Printf("\nRecorded %d decisions as approved and measuring.\n", n)
		}
		return err
	}
	return nil
}
