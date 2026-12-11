// Package analyze runs an analysis: it indexes sessions in a window, makes
// retros, exports the bundle, runs one read-only CLI sub-run per bundle folder,
// merges the findings into report.md, checks citations, and writes run.json.
//
// Layout of reports/<run-id>/:
//
//	bundle/<project>/{git,commits,sessions}.md, bundle/unassigned/focus.md, bundle/gaps.md
//	findings/<folder>.md, report.md, run.json
package analyze

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"syscall"
	"time"

	"github.com/erlonL/workflow-tracker/internal/config"
	"github.com/erlonL/workflow-tracker/internal/store"
	"github.com/erlonL/workflow-tracker/internal/transcripts"
)

// Options selects the window. A zero Since applies the window rule; a zero
// Until means now.
type Options struct {
	Since, Until time.Time
	// Session runs the per-session retros; Synth runs the per-project
	// sub-runs and the merge. Empty fields leave the CLI default.
	Session, Synth Model
}

// Run statuses in run.json.
const (
	StatusOK      = "ok"
	StatusPartial = "partial"
	StatusFailed  = "failed"
)

const runIDLayout = "20060102T150405Z"

// nowFunc is the clock. Tests replace it.
var nowFunc = time.Now

var (
	//go:embed prompts/observe.md
	observePrompt string
	//go:embed prompts/subrun.md
	subrunPrompt string
	//go:embed prompts/merge.md
	mergePrompt string
)

// citationRe matches record IDs: g-<id>, f-<id>, s-claude-<session-id>, with an
// optional #<event handle> from the session digest, and c-<short-hash>.
var citationRe = regexp.MustCompile(`\b(?:[gf]-[0-9]+|s-claude-[A-Za-z0-9-]*[A-Za-z0-9](?:#[A-Za-z0-9-]+(?:\.[0-9]+)?)?|c-[0-9a-f]{4,40})\b`)

// sessionIDRe is the session ID form used in retro file names and s- IDs.
var sessionIDRe = regexp.MustCompile(`^[A-Za-z0-9-]+$`)

type stepError struct {
	Step  string `json:"step"`
	Error string `json:"error"`
}

type runRecord struct {
	Since  string      `json:"since"`
	Until  string      `json:"until"`
	Status string      `json:"status"`
	Errors []stepError `json:"errors"`
}

// run holds the state of one analysis run.
type run struct {
	cfg            config.Config
	st             *store.Store
	now            time.Time
	since, until   time.Time
	dir            string
	session, synth Model
	errs           []stepError
}

// Run performs one analysis. It returns an error if the lock is held, the
// store cannot be opened, or the run's status is failed (a partial run is nil).
func Run(cfg config.Config, opts Options) error {
	now := nowFunc().UTC()
	lock, err := acquireLock(filepath.Join(cfg.DataDir, "analyze.lock"))
	if err != nil {
		return err
	}
	defer lock.Close()

	until := opts.Until.UTC()
	if opts.Until.IsZero() {
		until = now
	}
	since := opts.Since.UTC()
	if opts.Since.IsZero() {
		since = defaultSince(cfg.ReportsDir(), until)
	}
	if !since.Before(until) {
		return fmt.Errorf("analyze: since %s is not before until %s", since.Format(time.RFC3339), until.Format(time.RFC3339))
	}

	st, err := store.OpenReadOnly(cfg.DBPath())
	if err != nil {
		return err
	}
	defer st.Close()

	for _, d := range []string{cfg.ReportsDir(), cfg.RetrosDir()} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			return err
		}
	}
	dir := filepath.Join(cfg.ReportsDir(), now.Format(runIDLayout))
	if err := os.Mkdir(dir, 0o700); err != nil {
		return err
	}

	r := &run{cfg: cfg, st: st, now: now, since: since, until: until, dir: dir,
		session: opts.Session, synth: opts.Synth}
	status, err := r.do()
	if err != nil {
		r.fail("run", err)
		status = StatusFailed
	}
	errs := r.errs
	if errs == nil {
		errs = []stepError{}
	}
	rec := runRecord{Since: since.Format(time.RFC3339), Until: until.Format(time.RFC3339), Status: status, Errors: errs}
	b, err := json.MarshalIndent(rec, "", "  ")
	if err != nil {
		return err
	}
	if err := writeFile(filepath.Join(dir, "run.json"), string(b)+"\n"); err != nil {
		return err
	}
	if status == StatusFailed {
		return fmt.Errorf("analyze: status %s, see %s", status, filepath.Join(dir, "run.json"))
	}
	return nil
}

// defaultSince returns the latest until of the runs whose status is ok or
// partial, or until minus 7 days. The latest until, not the newest run ID,
// keeps a backfill run (--until in the past) from rewinding the window.
func defaultSince(reportsDir string, until time.Time) time.Time {
	paths, _ := filepath.Glob(filepath.Join(reportsDir, "*", "run.json"))
	var latest time.Time
	for _, p := range paths {
		b, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		var rec runRecord
		if json.Unmarshal(b, &rec) != nil || (rec.Status != StatusOK && rec.Status != StatusPartial) {
			continue
		}
		if t, err := time.Parse(time.RFC3339, rec.Until); err == nil && t.After(latest) {
			latest = t.UTC()
		}
	}
	if latest.IsZero() {
		return until.AddDate(0, 0, -7)
	}
	return latest
}

func (r *run) fail(step string, err error) {
	msg := strings.Join(strings.Fields(err.Error()), " ")
	r.errs = append(r.errs, stepError{Step: step, Error: msg})
}

// retroState of a session with more than 3 user messages.
type retroState int

const (
	retroNone retroState = iota // 3 or fewer user messages
	retroDone
	retroPending
	retroFailed
)

type session struct {
	transcripts.IndexedSession
	retro     retroState
	retroPath string
	retroErr  string
	eventIDs  []string // event handles of the session digest, for citations
}

// do runs the steps and returns the status. An error means the run could
// not continue.
func (r *run) do() (string, error) {
	indexed, unparsed := transcripts.Index(r.cfg.TranscriptsDir(), r.cfg.CodeRoot)
	var sessions []*session
	for _, s := range indexed {
		if (!s.End.Before(r.since) && s.Start.Before(r.until)) || r.retryRetro(s) {
			sessions = append(sessions, &session{IndexedSession: s})
		}
	}
	sort.SliceStable(sessions, func(i, j int) bool { return sessions[i].Start.Before(sessions[j].Start) })

	gitCmds, err := r.st.GitCommands(r.since, r.until)
	if err != nil {
		return "", err
	}
	focus, err := r.st.FocusEvents(r.since, r.until)
	if err != nil {
		return "", err
	}
	commits := r.commits()

	if len(sessions)+len(gitCmds)+len(focus)+len(commits) == 0 {
		msg := fmt.Sprintf("No activity between %s and %s.\n", r.since.Format(time.RFC3339), r.until.Format(time.RFC3339))
		if err := writeFile(filepath.Join(r.dir, "report.md"), msg); err != nil {
			return "", err
		}
		return r.statusWithReport(), nil
	}

	r.retros(sessions)

	b := newBundle()
	b.add(r, sessions, gitCmds, focus, commits, unparsed)
	bundleDir := filepath.Join(r.dir, "bundle")
	if err := b.write(bundleDir); err != nil {
		return "", err
	}

	findingsDir := filepath.Join(r.dir, "findings")
	if err := os.Mkdir(findingsDir, 0o700); err != nil {
		return "", err
	}
	var findings, withRecords int
	var failedSubruns []string
	for _, name := range b.names() {
		if b.folders[name].empty() {
			continue
		}
		withRecords++
		folder := filepath.Join(bundleDir, name)
		project := "none"
		addDirs := []string{folder, r.cfg.RetrosDir()}
		if name != unassigned {
			if p := filepath.Join(r.cfg.CodeRoot, name); isDir(p) {
				project = p
				addDirs = append(addDirs, p)
			}
		}
		if isDir(r.cfg.TranscriptsDir()) {
			addDirs = append(addDirs, r.cfg.TranscriptsDir())
		}
		prompt := strings.NewReplacer("{{folder}}", folder, "{{retros}}", r.cfg.RetrosDir(),
			"{{project}}", project, "{{transcripts}}", r.cfg.TranscriptsDir()).Replace(subrunPrompt)
		out, err := runClaude(r.synth, r.dir, addDirs, prompt)
		if err != nil {
			r.fail("subrun "+name, err)
			failedSubruns = append(failedSubruns, fmt.Sprintf("- sub-run %s: %s", name, strings.Join(strings.Fields(err.Error()), " ")))
			continue
		}
		if err := writeFile(filepath.Join(findingsDir, name+".md"), out); err != nil {
			return "", err
		}
		findings++
	}

	if len(failedSubruns) > 0 {
		lines := append([]string{"## Failed sub-runs (folders without findings)", ""}, failedSubruns...)
		if err := appendFile(filepath.Join(bundleDir, "gaps.md"), strings.Join(lines, "\n")+"\n"); err != nil {
			return "", err
		}
	}

	var report string
	merged := false
	if findings == 0 {
		report = "No findings: every sub-run failed.\n"
		if withRecords == 0 {
			report = "No findings: no bundle folder has records.\n"
		}
	} else {
		prompt := strings.NewReplacer("{{findings}}", findingsDir, "{{bundle}}", bundleDir).Replace(mergePrompt)
		out, err := runClaude(r.synth, r.dir, []string{findingsDir, bundleDir}, prompt)
		if err != nil {
			r.fail("merge", err)
			report = fmt.Sprintf("The merge failed. Per-folder findings are in %s.\n", findingsDir)
		} else {
			report, merged = out, true
		}
	}

	var sb strings.Builder
	sb.WriteString(strings.TrimRight(report, "\n") + "\n")
	if len(r.errs) > 0 {
		sb.WriteString("\n## Failed steps\n\n")
		for _, e := range r.errs {
			fmt.Fprintf(&sb, "- %s: %s\n", e.Step, e.Error)
		}
	}
	if miss := unmatched(report, b.ids); len(miss) > 0 {
		sb.WriteString("\n## Unmatched citations\n\n")
		for _, id := range miss {
			fmt.Fprintf(&sb, "- %s\n", id)
		}
	}
	if err := writeFile(filepath.Join(r.dir, "report.md"), sb.String()); err != nil {
		return "", err
	}
	if !merged && withRecords > 0 {
		return StatusFailed, nil
	}
	return r.statusWithReport(), nil
}

func (r *run) statusWithReport() string {
	if len(r.errs) > 0 {
		return StatusPartial
	}
	return StatusOK
}

// retros makes a retro for each finished session with more than 3 user
// messages that has none for its current archive size.
func (r *run) retros(sessions []*session) {
	// Build every candidate's events first: the slow-tool baseline is the
	// p90 over all of them.
	events := map[*session][]transcripts.Event{}
	var logs [][]transcripts.Event
	for _, s := range sessions {
		if s.UserMessages <= 3 {
			continue
		}
		if evs, _, err := transcripts.BuildEvents(s.Path); err == nil {
			events[s] = evs
			logs = append(logs, evs)
		}
	}
	baseline := transcripts.SlowBaseline(logs...)

	for _, s := range sessions {
		if s.UserMessages <= 3 {
			continue
		}
		fi, err := os.Stat(s.Path)
		if err != nil {
			s.retro, s.retroErr = retroFailed, err.Error()
			continue
		}
		path, err := r.retroFile(s.IndexedSession)
		if err != nil {
			s.retro, s.retroErr = retroFailed, err.Error()
			continue
		}
		jsonl, _ := r.digestPaths(path)
		if _, err := os.Stat(path); err == nil {
			s.retro, s.retroPath, s.eventIDs = retroDone, path, loadEventIDs(jsonl)
			continue
		}
		if fi.ModTime().After(r.now.Add(-2 * time.Hour)) {
			s.retro = retroPending
			continue
		}
		abs, err := filepath.Abs(s.Path)
		var out string
		if err == nil {
			evs, ok := events[s]
			if !ok {
				_, err = os.Stat(s.Path)
				if err == nil {
					err = errors.New("cannot build the session digest")
				}
			}
			var digest string
			if err == nil {
				digest, err = r.buildDigest(s, path, evs, baseline, sessions)
			}
			if err == nil {
				prompt := strings.NewReplacer("{{session}}", s.ID, "{{digest}}", digest, "{{transcript}}", abs).Replace(observePrompt)
				out, err = runClaude(r.session, r.dir, []string{r.cfg.DigestsDir(), filepath.Dir(abs)}, strings.TrimSpace(prompt))
			}
			if err == nil {
				err = writeFile(path, out)
			}
			if err == nil {
				s.eventIDs = loadEventIDs(jsonl)
			}
		}
		if err != nil {
			s.retro, s.retroErr = retroFailed, err.Error()
			r.fail("retro "+s.ID, err)
			continue
		}
		s.retro, s.retroPath = retroDone, path
	}
}

// retryRetro reports whether a session that ended in the 7 days before the
// window still has no retro for its current size, because it was pending or
// failed in an earlier run. Such sessions are retried and, once they have a
// retro, join the sub-runs.
func (r *run) retryRetro(s transcripts.IndexedSession) bool {
	if s.UserMessages <= 3 || !s.End.Before(r.since) || s.End.Before(r.since.AddDate(0, 0, -7)) {
		return false
	}
	path, err := r.retroFile(s)
	if err != nil {
		return true
	}
	_, err = os.Stat(path)
	return err != nil
}

// commit is one line of git log output for a project.
type commit struct {
	hash, date, author, subject string
}

// commits runs git log for each repository under the code root and returns
// the commits in the window by project. A directory with a .git directory is
// a repository and is not descended into. A .git file (a linked worktree or
// submodule) is skipped: its branches are in the main repository.
func (r *run) commits() map[string][]commit {
	out := map[string][]commit{}
	root := r.cfg.CodeRoot
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			if p == root {
				return err
			}
			return nil // unreadable subdirectory
		}
		if !d.IsDir() || p == root {
			return nil
		}
		fi, err := os.Lstat(filepath.Join(p, ".git"))
		switch {
		case err != nil:
			return nil
		case !fi.IsDir():
			return filepath.SkipDir
		}
		project, _ := transcripts.Project(p, root)
		lines, err := gitLog(p, r.since, r.until)
		if err != nil {
			rel, _ := filepath.Rel(root, p)
			r.fail("commits "+rel, err)
			return filepath.SkipDir
		}
		for _, l := range lines {
			f := strings.SplitN(l, "\t", 4)
			if len(f) != 4 {
				continue
			}
			out[project] = append(out[project], commit{hash: f[0], date: f[1], author: f[2], subject: f[3]})
		}
		return filepath.SkipDir
	})
	if err != nil {
		r.fail("commits", err)
	}
	return out
}

// unmatched returns the record IDs cited in report that are not in ids, in
// order of first appearance.
func unmatched(report string, ids map[string]bool) []string {
	var out []string
	seen := map[string]bool{}
	for _, id := range citationRe.FindAllString(report, -1) {
		if !ids[id] && !seen[id] && !bareHandleKnown(id, ids) {
			seen[id] = true
			out = append(out, id)
		}
	}
	return out
}

// bareHandleKnown reports whether id is an event citation without the ".N"
// suffix, such as "s-claude-S#3fa9c21b04", whose handle matches the start of
// some known "…#3fa9c21b04.N" ID. Models often drop the suffix.
func bareHandleKnown(id string, ids map[string]bool) bool {
	i := strings.IndexByte(id, '#')
	if i < 0 || strings.Contains(id[i:], ".") {
		return false
	}
	for k := range ids {
		if strings.HasPrefix(k, id+".") {
			return true
		}
	}
	return false
}

func acquireLock(path string) (*os.File, error) {
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		f.Close()
		if errors.Is(err, syscall.EWOULDBLOCK) {
			return nil, errors.New("another analyze is running")
		}
		return nil, fmt.Errorf("lock %s: %w", path, err)
	}
	return f, nil
}

func writeFile(path, s string) error {
	return os.WriteFile(path, []byte(s), 0o600)
}

func appendFile(path, s string) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	if _, err := f.WriteString(s); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

func isDir(p string) bool {
	fi, err := os.Stat(p)
	return err == nil && fi.IsDir()
}
