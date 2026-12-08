// Command workflow-tracker captures and analyzes the author's development workflow.
package main

import (
	"fmt"
	"os"
	"time"

	"github.com/erlonL/workflow-tracker/internal/config"
	"github.com/erlonL/workflow-tracker/internal/store"
	"github.com/erlonL/workflow-tracker/internal/sync"
)

const usage = "usage: workflow-tracker sync"

func main() {
	if len(os.Args) != 2 || os.Args[1] != "sync" {
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	if err := runSync(); err != nil {
		fmt.Fprintln(os.Stderr, "workflow-tracker sync:", err)
		os.Exit(1)
	}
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
