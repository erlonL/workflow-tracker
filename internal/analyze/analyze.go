// Package analyze runs an analysis: it indexes sessions in a window, makes
// retros, exports the bundle, runs one read-only CLI sub-run per bundle folder,
// merges the findings into report.md, checks citations, and writes run.json.
//
// Layout of reports/<run-id>/:
//
//	bundle/<project>/{git,commits,sessions}.md, bundle/unassigned/focus.md, bundle/gaps.md,
//	bundle/inventory.md, bundle/timeline.md
//	findings/<folder>.md, report.md, workflow.md, run.json, timeline.html
package analyze

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/erlonL/workflow-tracker/internal/config"
	"github.com/erlonL/workflow-tracker/internal/gitrepo"
	"github.com/erlonL/workflow-tracker/internal/store"
	"github.com/erlonL/workflow-tracker/internal/timeline"
	"github.com/erlonL/workflow-tracker/internal/transcripts"
)

// Options selects the window. A zero Since applies the window rule; a zero
// Until means now.
type Options struct {
	Since, Until time.Time
	// Session runs the per-session retros; Synth runs the per-project
	// sub-runs and the merge. Empty fields leave the CLI default.
	Session, Synth Model
	// Parallel is the number of CLI runs at once in the retro phase and the
	// sub-run phase. Zero or less means one. The merge is always alone.
	Parallel int
	// All includes sessions that an earlier run already covered.
	All bool
	// NoWorkflow skips the workflow step (spec 005).
	NoWorkflow bool
	// Sessions limits the run to these session IDs. The window then comes
	// from the sessions unless Since or Until is set, and a session an earlier
	// run covered is still left out unless All is set.
	Sessions []string
	// MinMessages is the fewest user messages a session needs for a retro.
	// Zero means DefaultMinMessages.
	MinMessages int
	// Append makes the merge extend the newest earlier report instead of
	// writing a new one from scratch: its suggestions keep their numbers.
	Append bool
}

// DefaultMinMessages is the fewest user messages a session needs for a retro
// (more than 3).
const DefaultMinMessages = 4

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
	//go:embed prompts/merge_append.md
	appendPrompt string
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

// stepTiming is one CLI run of a run: what it was, how long it took and how
// large its input and output were.
type stepTiming struct {
	Step        string  `json:"step"`
	Model       string  `json:"model"`
	Effort      string  `json:"effort,omitempty"`
	Started     string  `json:"started"`
	Seconds     float64 `json:"seconds"`
	PromptBytes int     `json:"prompt_bytes"`
	OutputBytes int     `json:"output_bytes"`
	OK          bool    `json:"ok"`
}

// coveredRef names a session at one key (see sessionKey) that a run analyzed.
type coveredRef struct {
	ID  string `json:"id"`
	Key string `json:"key"`
}

type runRecord struct {
	Since    string       `json:"since"`
	Until    string       `json:"until"`
	Status   string       `json:"status"`
	Errors   []stepError  `json:"errors"`
	Seconds  float64      `json:"seconds"`
	Parallel int          `json:"parallel"`
	Steps    []stepTiming `json:"steps"`
	Covered  []coveredRef `json:"covered"`
	// AppendedTo is the ID of the report that this run extended.
	AppendedTo string `json:"appended_to,omitempty"`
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
	parallel       int
	all            bool
	noWorkflow     bool
	minMessages    int
	only           map[string]bool // session IDs to analyze; nil means the window
	prevID         string          // report that --append extends; empty if none
	prevReport     string
	appendedTo     string          // set once the merge used prevReport
	covered        map[string]bool // "<session id> <key>" of earlier runs
	mu             sync.Mutex      // guards steps
	steps          []stepTiming
	coveredNow     []coveredRef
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
		if len(opts.Sessions) > 0 {
			var err error
			if since, err = sessionsStart(cfg, opts.Sessions); err != nil {
				return err
			}
		} else {
			since = defaultSince(cfg.ReportsDir(), until)
		}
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
	var prevID, prevReport string
	if opts.Append {
		prevID, prevReport = newestReport(cfg.ReportsDir())
	}
	dir := filepath.Join(cfg.ReportsDir(), now.Format(runIDLayout))
	if err := os.Mkdir(dir, 0o700); err != nil {
		return err
	}
	// The marker tells the top bar dot that an analysis is running. It holds
	// the process ID, so a marker left by a crash is told apart from a live one.
	marker := filepath.Join(cfg.DataDir, "analyzing")
	if os.WriteFile(marker, []byte(strconv.Itoa(os.Getpid())), 0o600) == nil {
		defer os.Remove(marker)
	}

	r := &run{cfg: cfg, st: st, now: now, since: since, until: until, dir: dir,
		session: opts.Session, synth: opts.Synth, parallel: max(opts.Parallel, 1), all: opts.All, noWorkflow: opts.NoWorkflow,
		minMessages: opts.MinMessages, prevID: prevID, prevReport: prevReport,
		covered: coveredSessions(cfg.ReportsDir())}
	if r.minMessages < 1 {
		r.minMessages = DefaultMinMessages
	}
	if len(opts.Sessions) > 0 {
		r.only = map[string]bool{}
		for _, id := range opts.Sessions {
			r.only[id] = true
		}
	}
	started := time.Now()
	status, err := r.do()
	if err != nil {
		r.fail("run", err)
		status = StatusFailed
	}
	errs := r.errs
	if errs == nil {
		errs = []stepError{}
	}
	steps := r.sortedSteps()
	covered := r.coveredNow
	if status == StatusFailed || covered == nil {
		covered = []coveredRef{}
	}
	rec := runRecord{Since: since.Format(time.RFC3339), Until: until.Format(time.RFC3339), Status: status, Errors: errs,
		Seconds: time.Since(started).Seconds(), Parallel: r.parallel, Steps: steps, Covered: covered, AppendedTo: r.appendedTo}
	b, err := json.MarshalIndent(rec, "", "  ")
	if err != nil {
		return err
	}
	if err := writeFile(filepath.Join(dir, "run.json"), string(b)+"\n"); err != nil {
		return err
	}
	if status != StatusFailed {
		if err := r.writeTimeline(); err != nil {
			fmt.Fprintf(os.Stderr, "analyze: timeline: %v\n", err)
		}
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

// coveredSessions returns the sessions that runs with status ok or partial
// analyzed, as "<session id> <key>". A failed run covers nothing.
func coveredSessions(reportsDir string) map[string]bool {
	out := map[string]bool{}
	for k := range coveredRuns(reportsDir) {
		out[k] = true
	}
	return out
}

// coveredRuns is coveredSessions with the ID of the earliest run that
// covered each session.
func coveredRuns(reportsDir string) map[string]string {
	out := map[string]string{}
	paths, _ := filepath.Glob(filepath.Join(reportsDir, "*", "run.json"))
	sort.Strings(paths)
	for _, p := range paths {
		b, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		var rec runRecord
		if json.Unmarshal(b, &rec) != nil || (rec.Status != StatusOK && rec.Status != StatusPartial) {
			continue
		}
		for _, c := range rec.Covered {
			k := c.ID + " " + c.Key
			if _, ok := out[k]; !ok {
				out[k] = filepath.Base(filepath.Dir(p))
			}
		}
	}
	return out
}

// exec runs one CLI step, times it, records it for run.json and reports it on
// stderr, which the systemd journal keeps. It is safe to call from several
// goroutines.
func (r *run) exec(step string, m Model, addDirs []string, prompt string) (string, error) {
	start := time.Now()
	out, err := runClaude(m, r.dir, addDirs, prompt)
	d := time.Since(start)
	name := m.Name
	if name == "" {
		name = "default"
	}
	t := stepTiming{Step: step, Model: name, Effort: m.Effort, Started: start.UTC().Format(time.RFC3339),
		Seconds: d.Seconds(), PromptBytes: len(prompt), OutputBytes: len(out), OK: err == nil}
	r.mu.Lock()
	r.steps = append(r.steps, t)
	r.mu.Unlock()
	state := "done"
	if err != nil {
		state = "failed"
	}
	fmt.Fprintf(os.Stderr, "analyze: %s %s in %s\n", step, state, d.Round(time.Second))
	return out, err
}

// sortedSteps returns the recorded steps by start time.
func (r *run) sortedSteps() []stepTiming {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := append([]stepTiming{}, r.steps...)
	sort.SliceStable(out, func(i, j int) bool { return out[i].Started < out[j].Started })
	return out
}

// each calls fn for 0..n-1, at most r.parallel at a time, and returns when all
// calls have returned. fn must only write to state that belongs to its index.
func (r *run) each(n int, fn func(i int)) {
	sem := make(chan struct{}, r.parallel)
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		sem <- struct{}{}
		wg.Add(1)
		go func(i int) {
			defer func() { <-sem; wg.Done() }()
			fn(i)
		}(i)
	}
	wg.Wait()
}

// retroState of a session with enough user messages (see Options.MinMessages).
type retroState int

const (
	retroNone retroState = iota // fewer user messages than the minimum
	retroDone
	retroPending
	retroFailed
)

type session struct {
	transcripts.IndexedSession
	key       string // sessionKey at selection; empty if it could not be read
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
	skipped := 0
	for _, s := range indexed {
		if r.only != nil {
			if !r.only[s.ID] {
				continue
			}
		} else if !(!s.End.Before(r.since) && s.Start.Before(r.until)) && !r.retryRetro(s) {
			continue
		}
		// A session that an earlier run analyzed at this key has nothing new.
		key, err := r.sessionKey(s)
		if err == nil && !r.all && r.covered[s.ID+" "+key] {
			skipped++
			continue
		}
		sessions = append(sessions, &session{IndexedSession: s, key: key})
	}
	if skipped > 0 {
		fmt.Fprintf(os.Stderr, "analyze: %d sessions already analyzed are left out\n", skipped)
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
		if r.prevReport != "" {
			// Nothing to add: the report stays as it was.
			msg, r.appendedTo = r.prevReport, r.prevID
		}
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
	var projects []string
	for _, n := range b.names() {
		if n != unassigned {
			projects = append(projects, n)
		}
	}
	if err := writeFile(filepath.Join(bundleDir, "inventory.md"), inventory(r.cfg, projects)); err != nil {
		return "", err
	}
	// The text timeline is a view over the recorded data. When it cannot be
	// built, the run goes on and gaps.md says so.
	if d, err := timeline.Load(r.cfg, r.st, r.since, r.until); err != nil {
		if err := appendFile(filepath.Join(bundleDir, "gaps.md"), "\n## Timeline summary\n\n- not written: "+strings.Join(strings.Fields(err.Error()), " ")+"\n"); err != nil {
			return "", err
		}
	} else if err := writeFile(filepath.Join(bundleDir, "timeline.md"), timeline.Summary(d, timeline.DefaultGap)); err != nil {
		return "", err
	}

	findingsDir := filepath.Join(r.dir, "findings")
	if err := os.Mkdir(findingsDir, 0o700); err != nil {
		return "", err
	}
	var findings, withRecords int
	var failedSubruns []string
	type subrun struct {
		name, prompt string
		addDirs      []string
		out          string
		err          error
	}
	var subruns []*subrun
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
		subruns = append(subruns, &subrun{name: name, prompt: prompt, addDirs: addDirs})
	}
	// The workflow step shares the pool with the sub-runs, as its last item.
	// It does not read their findings, and the merge does not read its output.
	var wf struct {
		out string
		err error
	}
	runWorkflow := !r.noWorkflow && withRecords > 0
	note := ""
	if runWorkflow {
		note = r.profileNote(bundleDir)
	}
	n := len(subruns)
	if runWorkflow {
		n++
	}
	r.each(n, func(i int) {
		if i == len(subruns) {
			wf.out, wf.err = r.workflow(bundleDir, b.ids, note)
			return
		}
		s := subruns[i]
		s.out, s.err = r.exec("subrun "+s.name, r.synth, s.addDirs, s.prompt)
	})
	if runWorkflow {
		if wf.err != nil {
			r.fail("workflow", wf.err)
		} else if err := writeFile(filepath.Join(r.dir, "workflow.md"), wf.out); err != nil {
			return "", err
		}
	}
	withFindings := map[string]bool{}
	for _, s := range subruns {
		if s.err != nil {
			r.fail("subrun "+s.name, s.err)
			failedSubruns = append(failedSubruns, fmt.Sprintf("- sub-run %s: %s", s.name, strings.Join(strings.Fields(s.err.Error()), " ")))
			continue
		}
		if err := writeFile(filepath.Join(findingsDir, s.name+".md"), s.out); err != nil {
			return "", err
		}
		withFindings[s.name] = true
		findings++
	}
	for _, s := range sessions {
		name := s.Project
		if name == "" {
			name = unassigned
		}
		if withFindings[name] && s.key != "" && (s.retro == retroDone || s.retro == retroNone) {
			r.coveredNow = append(r.coveredNow, coveredRef{ID: s.ID, Key: s.key})
		}
	}

	if len(failedSubruns) > 0 {
		lines := append([]string{"## Failed sub-runs (folders without findings)", ""}, failedSubruns...)
		if err := appendFile(filepath.Join(bundleDir, "gaps.md"), strings.Join(lines, "\n")+"\n"); err != nil {
			return "", err
		}
	}

	var report string
	merged := false
	known := b.ids
	if findings == 0 {
		report = "No findings: every sub-run failed.\n"
		if withRecords == 0 {
			report = "No findings: no bundle folder has records.\n"
		}
		if r.prevReport != "" {
			report, r.appendedTo = r.prevReport, r.prevID
		}
	} else {
		prompt := strings.NewReplacer("{{findings}}", findingsDir, "{{bundle}}", bundleDir).Replace(mergePrompt)
		if r.prevReport != "" {
			if err := writeFile(filepath.Join(bundleDir, "previous-report.md"), r.prevReport); err != nil {
				return "", err
			}
			prompt += strings.ReplaceAll(appendPrompt, "{{bundle}}", bundleDir)
			// The earlier report cites records of its own run.
			known = map[string]bool{}
			for id := range b.ids {
				known[id] = true
			}
			for _, id := range citationRe.FindAllString(r.prevReport, -1) {
				known[id] = true
			}
		}
		out, err := r.exec("merge", r.synth, []string{findingsDir, bundleDir}, prompt)
		if err != nil {
			r.fail("merge", err)
			report = fmt.Sprintf("The merge failed. Per-folder findings are in %s.\n", findingsDir)
		} else {
			report, merged = out, true
			if r.prevReport != "" {
				r.appendedTo = r.prevID
			}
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
	if miss := unmatched(report, known); len(miss) > 0 {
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

// retros makes a retro for each finished session with enough user messages
// that has none for its current archive size.
func (r *run) retros(sessions []*session) {
	// Build every candidate's events first: the slow-tool baseline is the
	// p90 over all of them.
	events := map[*session][]transcripts.Event{}
	var logs [][]transcripts.Event
	for _, s := range sessions {
		if s.UserMessages < r.minMessages {
			continue
		}
		if evs, _, err := transcripts.BuildEvents(s.Path); err == nil {
			events[s] = evs
			logs = append(logs, evs)
		}
	}
	baseline := transcripts.SlowBaseline(logs...)

	var jobs []*retroJob
	for _, s := range sessions {
		if s.UserMessages < r.minMessages {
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
		// Build the digest and prompt here, one session at a time; only the
		// CLI runs go in parallel below.
		abs, err := filepath.Abs(s.Path)
		var prompt string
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
				prompt = strings.TrimSpace(strings.NewReplacer("{{session}}", s.ID, "{{digest}}", digest, "{{transcript}}", abs).Replace(observePrompt))
			}
		}
		if err != nil {
			s.retro, s.retroErr = retroFailed, err.Error()
			r.fail("retro "+s.ID, err)
			continue
		}
		jobs = append(jobs, &retroJob{s: s, path: path, jsonl: jsonl, prompt: prompt,
			addDirs: []string{r.cfg.DigestsDir(), filepath.Dir(abs)}})
	}

	r.each(len(jobs), func(i int) {
		j := jobs[i]
		out, err := r.exec("retro "+j.s.ID, r.session, j.addDirs, j.prompt)
		if err == nil {
			err = writeFile(j.path, out)
		}
		j.err = err
	})
	for _, j := range jobs {
		if j.err != nil {
			j.s.retro, j.s.retroErr = retroFailed, j.err.Error()
			r.fail("retro "+j.s.ID, j.err)
			continue
		}
		j.s.eventIDs = loadEventIDs(j.jsonl)
		j.s.retro, j.s.retroPath = retroDone, j.path
	}
}

// retroJob is one retro whose digest is built and whose CLI run is waiting.
type retroJob struct {
	s           *session
	path, jsonl string
	prompt      string
	addDirs     []string
	err         error
}

// retryRetro reports whether a session that ended in the 7 days before the
// window still has no retro for its current size, because it was pending or
// failed in an earlier run. Such sessions are retried and, once they have a
// retro, join the sub-runs.
func (r *run) retryRetro(s transcripts.IndexedSession) bool {
	if r.only != nil || s.UserMessages < r.minMessages || !s.End.Before(r.since) || s.End.Before(r.since.AddDate(0, 0, -7)) {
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
// the commits in the window by project.
func (r *run) commits() map[string][]commit {
	out := map[string][]commit{}
	root := r.cfg.CodeRoot
	err := gitrepo.Walk(root, func(p string) {
		project, _ := transcripts.Project(p, root)
		lines, err := gitLog(p, r.since, r.until)
		if err != nil {
			rel, _ := filepath.Rel(root, p)
			r.fail("commits "+rel, err)
			return
		}
		for _, l := range lines {
			f := strings.SplitN(l, "\t", 4)
			if len(f) != 4 {
				continue
			}
			out[project] = append(out[project], commit{hash: f[0], date: f[1], author: f[2], subject: f[3]})
		}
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

// newestReport returns the ID and text of the newest report under reportsDir,
// without the sections that a run appends to it (failed steps, unmatched
// citations). The text is empty when there is no report. Run IDs sort by time.
func newestReport(reportsDir string) (id, text string) {
	paths, _ := filepath.Glob(filepath.Join(reportsDir, "*", "report.md"))
	sort.Strings(paths)
	if len(paths) == 0 {
		return "", ""
	}
	p := paths[len(paths)-1]
	b, err := os.ReadFile(p)
	if err != nil {
		return "", ""
	}
	text = string(b)
	for _, h := range []string{"\n## Failed steps\n", "\n## Unmatched citations\n"} {
		if i := strings.Index(text, h); i >= 0 {
			text = text[:i]
		}
	}
	return filepath.Base(filepath.Dir(p)), strings.TrimRight(text, "\n") + "\n"
}

// sessionsStart returns the earliest start of the named sessions. It is an
// error when one is not in the transcript archive.
func sessionsStart(cfg config.Config, ids []string) (time.Time, error) {
	indexed, _ := transcripts.Index(cfg.TranscriptsDir(), cfg.CodeRoot)
	byID := map[string]transcripts.IndexedSession{}
	for _, s := range indexed {
		byID[s.ID] = s
	}
	var start time.Time
	for _, id := range ids {
		s, ok := byID[id]
		if !ok {
			return time.Time{}, fmt.Errorf("analyze: no session %q in %s", id, cfg.TranscriptsDir())
		}
		if start.IsZero() || s.Start.Before(start) {
			start = s.Start
		}
	}
	return start.UTC(), nil
}
