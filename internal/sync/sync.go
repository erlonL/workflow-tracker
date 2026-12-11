// Package sync moves captured data into the store: it rotates the focus and
// Trace2 files, ingests files rotated by an earlier run, copies changed Claude
// Code transcripts into the archive, and records the run.
//
// # Focus file format
//
// The GNOME extension appends one JSON object per line to focus/focus.jsonl:
//
//	{"time":"<RFC3339 UTC>","kind":"start|focus|heartbeat|stop","app_id":"<id>"|null}
//
// time may carry fractional seconds. app_id is null when nothing has focus.
// Lines that do not match this format (for example a partial line left by a
// writer) are skipped.
package sync

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"time"

	"github.com/erlonL/workflow-tracker/internal/config"
	"github.com/erlonL/workflow-tracker/internal/gitfilter"
	"github.com/erlonL/workflow-tracker/internal/redact"
	"github.com/erlonL/workflow-tracker/internal/store"
	"github.com/erlonL/workflow-tracker/internal/transcripts"
)

// rotateLayout is the UTC timestamp in rotated file names.
const rotateLayout = "20060102T150405.000000000Z"

// Run performs one sync at time now. If another sync holds the lock it
// returns an error without touching anything. Otherwise every step runs, step
// errors are joined, recorded in a sync_runs row, and returned.
func Run(cfg config.Config, st *store.Store, now time.Time) error {
	now = now.UTC()
	lock, err := acquireLock(filepath.Join(cfg.DataDir, "sync.lock"))
	if err != nil {
		return err
	}
	defer lock.Close()

	// The panel extension shows this marker as "syncing". Best effort.
	marker := filepath.Join(cfg.DataDir, "syncing")
	os.WriteFile(marker, nil, 0o600)
	defer os.Remove(marker)

	var errs []error
	focusFiles, trace2Files, err := rotate(cfg, now)
	if err != nil {
		errs = append(errs, fmt.Errorf("rotate: %w", err))
	}
	for _, p := range focusFiles {
		err := ingestFile(p, func(r io.Reader) error {
			evs, err := parseFocus(r)
			if err != nil {
				return err
			}
			return st.InsertFocusEvents(evs)
		})
		if err != nil {
			errs = append(errs, fmt.Errorf("focus %s: %w", p, err))
		}
	}
	for _, p := range trace2Files {
		err := ingestFile(p, func(r io.Reader) error {
			cmds, err := parseTrace2(r, cfg.CodeRoot)
			if err != nil {
				return err
			}
			return st.InsertGitCommands(cmds)
		})
		if err != nil {
			errs = append(errs, fmt.Errorf("trace2 %s: %w", p, err))
		}
	}
	if err := copyTranscripts(cfg, st, now); err != nil {
		errs = append(errs, fmt.Errorf("transcripts: %w", err))
	}

	runErr := errors.Join(errs...)
	msg := ""
	if runErr != nil {
		msg = runErr.Error()
	}
	if _, err := st.InsertSyncRun(store.SyncRun{StartedAt: now, EndedAt: time.Now().UTC(), Error: msg}); err != nil {
		return errors.Join(runErr, fmt.Errorf("record sync run: %w", err))
	}
	return runErr
}

func acquireLock(path string) (*os.File, error) {
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		f.Close()
		if errors.Is(err, syscall.EWOULDBLOCK) {
			return nil, errors.New("another sync is running")
		}
		return nil, fmt.Errorf("lock %s: %w", path, err)
	}
	return f, nil
}

// rotate lists the files rotated by earlier runs, then renames the live files
// aside. Only the listed files are returned for ingest, so a writer that
// opened a live file just before the rename has finished by the next run.
func rotate(cfg config.Config, now time.Time) (focus, trace2 []string, err error) {
	focus, err = filepath.Glob(filepath.Join(cfg.FocusDir(), "focus-*.jsonl"))
	if err != nil {
		return nil, nil, err
	}
	trace2, err = filepath.Glob(filepath.Join(cfg.Trace2Dir(), "events-*.jsonl"))
	if err != nil {
		return nil, nil, err
	}
	sort.Strings(focus)
	sort.Strings(trace2)

	stamp := now.Format(rotateLayout)
	var errs []error
	for _, r := range []struct{ dir, live, prefix string }{
		{cfg.FocusDir(), cfg.FocusFile(), "focus-"},
		{cfg.Trace2Dir(), cfg.Trace2File(), "events-"},
	} {
		err := os.Rename(r.live, filepath.Join(r.dir, r.prefix+stamp+".jsonl"))
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			errs = append(errs, err)
		}
	}
	return focus, trace2, errors.Join(errs...)
}

// ingestFile passes the file to insert and deletes it once insert succeeds.
func ingestFile(path string, insert func(io.Reader) error) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	err = insert(f)
	f.Close()
	if err != nil {
		return err
	}
	return os.Remove(path)
}

// forEachLine calls fn with every non-empty line of r, including a final line
// without a newline. It returns the first read error other than io.EOF.
func forEachLine(r io.Reader, fn func([]byte)) error {
	br := bufio.NewReaderSize(r, 1<<20)
	for {
		raw, err := br.ReadBytes('\n')
		if b := bytes.TrimSpace(raw); len(b) > 0 {
			fn(b)
		}
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
	}
}

func parseFocus(r io.Reader) ([]store.FocusEvent, error) {
	var out []store.FocusEvent
	err := forEachLine(r, func(b []byte) {
		var l struct {
			Time  string  `json:"time"`
			Kind  string  `json:"kind"`
			AppID *string `json:"app_id"`
		}
		if json.Unmarshal(b, &l) != nil {
			return
		}
		t, err := time.Parse(time.RFC3339Nano, l.Time)
		if err != nil {
			return
		}
		switch l.Kind {
		case "start", "focus", "heartbeat", "stop":
		default:
			return
		}
		out = append(out, store.FocusEvent{ObservedAt: t.UTC(), Kind: l.Kind, AppID: l.AppID})
	})
	return out, err
}

// trace2Event holds the Trace2 keys sync reads (docs/research/mvp-verification.md, V3).
type trace2Event struct {
	Event    string   `json:"event"`
	SID      string   `json:"sid"`
	Time     string   `json:"time"`
	Argv     []string `json:"argv"`     // start
	Worktree string   `json:"worktree"` // def_repo
	Name     string   `json:"name"`     // cmd_name
	Code     *int     `json:"code"`     // exit
}

// parseTrace2 joins the start, def_repo, cmd_name and exit events of each
// top-level command (sid without "/") and keeps commands that have a start
// event and a def_repo worktree under codeRoot, except read-only commands
// (gitfilter.ReadOnly). If a command has several
// cmd_name events (aliases), the last one wins.
func parseTrace2(r io.Reader, codeRoot string) ([]store.GitCommand, error) {
	bySID := map[string]*store.GitCommand{}
	var order []string
	hasStart := map[string]bool{}
	err := forEachLine(r, func(b []byte) {
		var e trace2Event
		if json.Unmarshal(b, &e) != nil || e.SID == "" || strings.Contains(e.SID, "/") {
			return
		}
		var t time.Time
		if e.Event == "start" || e.Event == "exit" {
			var err error
			if t, err = time.Parse(time.RFC3339Nano, e.Time); err != nil {
				return
			}
			t = t.UTC()
		}
		c := bySID[e.SID]
		if c == nil {
			c = &store.GitCommand{SID: e.SID}
			bySID[e.SID] = c
			order = append(order, e.SID)
		}
		switch e.Event {
		case "start":
			hasStart[e.SID] = true
			c.ArgvRedacted = redact.Argv(e.Argv)
			c.StartedAt = t
		case "def_repo":
			if c.RepoPath == "" {
				c.RepoPath = e.Worktree
			}
		case "cmd_name":
			c.CmdName = e.Name
		case "exit":
			c.EndedAt = &t
			c.ExitCode = e.Code
		}
	})
	if err != nil {
		return nil, err
	}
	var out []store.GitCommand
	for _, sid := range order {
		c := bySID[sid]
		if !hasStart[sid] || c.RepoPath == "" {
			continue
		}
		if _, ok := transcripts.Project(c.RepoPath, codeRoot); !ok {
			continue
		}
		if gitfilter.ReadOnly(c.CmdName, c.ArgvRedacted) {
			continue
		}
		out = append(out, *c)
	}
	return out, nil
}

// copyTranscripts archives every Claude Code transcript (main and subagent
// *.jsonl) whose first recorded cwd is under the code root. A file is copied
// when the store has no row for it or its size or mtime differs from the row.
// Rows whose source is gone get source_missing_since; the archive copy stays.
func copyTranscripts(cfg config.Config, st *store.Store, now time.Time) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	src := filepath.Join(home, ".claude", "projects")
	var errs []error
	err = filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			if path == src && errors.Is(err, fs.ErrNotExist) {
				return nil
			}
			errs = append(errs, err)
			return nil
		}
		// *.superseded-* and *.orphaned-* files do not end in .jsonl.
		if !d.Type().IsRegular() || !strings.HasSuffix(d.Name(), ".jsonl") {
			return nil
		}
		if err := copyIfChanged(cfg, st, src, path, now); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", path, err))
		}
		return nil
	})
	if err != nil {
		errs = append(errs, err)
	}
	if err := markMissing(st, now); err != nil {
		errs = append(errs, err)
	}
	return errors.Join(errs...)
}

func copyIfChanged(cfg config.Config, st *store.Store, srcRoot, path string, now time.Time) error {
	cwd, err := transcripts.FirstCWD(path)
	if err != nil {
		return err
	}
	if _, ok := transcripts.Project(cwd, cfg.CodeRoot); !ok {
		return nil
	}
	fi, err := os.Stat(path)
	if err != nil {
		return err
	}
	row, ok, err := st.TranscriptFileBySourcePath(path)
	if err != nil {
		return err
	}
	if ok && row.Size == fi.Size() && row.Mtime.Equal(fi.ModTime()) {
		if row.SourceMissingSince != nil { // the source came back unchanged
			row.SourceMissingSince = nil
			_, err = st.UpsertTranscriptFile(row)
		}
		return err
	}
	rel, err := filepath.Rel(srcRoot, path)
	if err != nil {
		return err
	}
	dst := filepath.Join(cfg.TranscriptsDir(), rel)
	if err := copyFile(path, dst); err != nil {
		return err
	}
	_, err = st.UpsertTranscriptFile(store.TranscriptFile{
		Tool:        transcripts.ToolClaude,
		SourcePath:  path,
		ArchivePath: dst,
		Size:        fi.Size(),
		Mtime:       fi.ModTime(),
		CopiedAt:    now,
	})
	return err
}

// copyFile copies src to dst through a 0600 temp file in dst's directory and
// a rename, creating missing directories with mode 0700.
func copyFile(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o700); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	tmp, err := os.CreateTemp(filepath.Dir(dst), "."+filepath.Base(dst)+".tmp-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // no-op after a successful rename
	if _, err := io.Copy(tmp, in); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), dst)
}

func markMissing(st *store.Store, now time.Time) error {
	rows, err := st.TranscriptFiles()
	if err != nil {
		return err
	}
	var errs []error
	for _, f := range rows {
		if f.SourceMissingSince != nil {
			continue
		}
		if _, err := os.Stat(f.SourcePath); !errors.Is(err, fs.ErrNotExist) {
			continue
		}
		f.SourceMissingSince = &now
		if _, err := st.UpsertTranscriptFile(f); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}
