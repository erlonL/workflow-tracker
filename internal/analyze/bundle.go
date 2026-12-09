package analyze

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/erlonL/workflow-tracker/internal/store"
	"github.com/erlonL/workflow-tracker/internal/transcripts"
)

// unassigned is the bundle folder for records without a project.
const unassigned = "unassigned"

// focusGap is the longest silence between focus lines that is not a gap.
const focusGap = 10 * time.Minute

// syncStale is the age of the newest sync run that triggers a warning.
const syncStale = 30 * 24 * time.Hour

// folder holds the lines of one bundle folder's files.
type folder struct {
	git, commits, sessions, focus []string
	omitted                       int // read-only git commands left out of git
}

// bundle is the exported bundle: folders by name, gaps.md lines, and the
// record IDs it contains.
type bundle struct {
	folders map[string]*folder
	gaps    []string
	ids     map[string]bool
}

func newBundle() *bundle {
	return &bundle{folders: map[string]*folder{unassigned: {}}, ids: map[string]bool{}}
}

// empty reports whether the folder has no records in any of its files.
// Omitted read-only git commands are not records.
func (f *folder) empty() bool {
	return len(f.git)+len(f.commits)+len(f.sessions)+len(f.focus) == 0
}

func (b *bundle) folder(project string) *folder {
	if project == "" {
		project = unassigned
	}
	f := b.folders[project]
	if f == nil {
		f = &folder{}
		b.folders[project] = f
	}
	return f
}

// names returns the folder names, projects sorted, then unassigned.
func (b *bundle) names() []string {
	var out []string
	for n := range b.folders {
		if n != unassigned {
			out = append(out, n)
		}
	}
	sort.Strings(out)
	return append(out, unassigned)
}

func ts(t time.Time) string { return t.UTC().Format(time.RFC3339) }

// add fills the bundle. Sessions whose retro is pending or failed go to
// gaps.md only.
func (b *bundle) add(r *run, sessions []*session, gitCmds []store.GitCommand, focus []store.FocusEvent,
	commits map[string][]commit, unparsed []transcripts.Unparsed) {
	for _, c := range gitCmds {
		project, _ := transcripts.Project(c.RepoPath, r.cfg.CodeRoot)
		if readOnlyGit(c.CmdName, c.ArgvRedacted) {
			b.folder(project).omitted++
			continue
		}
		id := fmt.Sprintf("g-%d", c.ID)
		exit := "?"
		if c.ExitCode != nil {
			exit = fmt.Sprint(*c.ExitCode)
		}
		argv, _ := json.Marshal(c.ArgvRedacted)
		f := b.folder(project)
		f.git = append(f.git, fmt.Sprintf("- %s %s exit=%s %s %s", id, ts(c.StartedAt), exit, c.CmdName, argv))
		b.ids[id] = true
	}
	for project, cs := range commits {
		f := b.folder(project)
		for _, c := range cs {
			id := "c-" + c.hash
			f.commits = append(f.commits, fmt.Sprintf("- %s %s by %s: %s", id, c.date, c.author, c.subject))
			b.ids[id] = true
		}
	}

	var pending, failed []string
	for _, s := range sessions {
		switch s.retro {
		case retroPending:
			pending = append(pending, fmt.Sprintf("- session %s (%s): changed within the last 2 hours", s.ID, s.Path))
			continue
		case retroFailed:
			failed = append(failed, fmt.Sprintf("- session %s (%s): %s", s.ID, s.Path, s.retroErr))
			continue
		}
		id := "s-" + s.Tool + "-" + s.ID
		retro := "no retro (3 or fewer user messages)"
		if s.retro == retroDone {
			retro = "retro " + s.retroPath
		}
		f := b.folder(s.Project)
		f.sessions = append(f.sessions, fmt.Sprintf("- %s start=%s end=%s user_messages=%d %s",
			id, ts(s.Start), ts(s.End), s.UserMessages, retro))
		b.ids[id] = true
	}

	u := b.folders[unassigned]
	for _, e := range focus {
		id := fmt.Sprintf("f-%d", e.ID)
		app := "none"
		if e.AppID != nil {
			app = *e.AppID
		}
		u.focus = append(u.focus, fmt.Sprintf("- %s %s %s %s", id, ts(e.ObservedAt), e.Kind, app))
		b.ids[id] = true
	}

	focusGaps := focusGaps(focus, r.since, r.until)
	var unparsedLines []string
	for _, u := range unparsed {
		unparsedLines = append(unparsedLines, fmt.Sprintf("- %s: %s", u.Path, strings.Join(strings.Fields(u.Err.Error()), " ")))
	}
	var syncLines []string
	last, ok, err := r.st.LatestSyncRun()
	switch {
	case err != nil:
		syncLines = append(syncLines, "- warning: cannot read sync runs: "+err.Error())
	case !ok:
		syncLines = append(syncLines, "- warning: no sync run recorded")
	case r.now.Sub(last.StartedAt) > syncStale:
		syncLines = append(syncLines, fmt.Sprintf("- warning: the newest sync run started %s, more than 30 days ago; uncopied transcripts may have been pruned", ts(last.StartedAt)))
	}

	b.gaps = append(b.gaps, "# Gaps", "")
	for _, sec := range []struct {
		title string
		lines []string
	}{
		{"Focus gaps", focusGaps},
		{"Unparsed transcripts", unparsedLines},
		{"Pending retros (sessions left out of the sub-runs)", pending},
		{"Failed retros (sessions left out of the sub-runs)", failed},
		{"Sync", syncLines},
	} {
		b.gaps = append(b.gaps, "## "+sec.title, "")
		if len(sec.lines) == 0 {
			b.gaps = append(b.gaps, "- none")
		}
		b.gaps = append(b.gaps, sec.lines...)
		b.gaps = append(b.gaps, "")
	}
}

// focusGaps returns the gaps.md lines for focus gaps in [since, until]. The
// window edges count as boundary points, and a window without focus events
// is one gap.
func focusGaps(focus []store.FocusEvent, since, until time.Time) []string {
	if len(focus) == 0 {
		return []string{fmt.Sprintf("- %s to %s: no focus lines", ts(since), ts(until))}
	}
	type point struct {
		at   time.Time
		stop bool
	}
	points := []point{{at: since}}
	for _, e := range focus {
		points = append(points, point{at: e.ObservedAt, stop: e.Kind == "stop"})
	}
	points = append(points, point{at: until})
	var out []string
	for i := 1; i < len(points); i++ {
		prev, next := points[i-1], points[i]
		switch {
		case prev.stop:
			out = append(out, fmt.Sprintf("- %s to %s: focus capture stopped", ts(prev.at), ts(next.at)))
		case next.at.Sub(prev.at) > focusGap:
			out = append(out, fmt.Sprintf("- %s to %s: no focus lines for %s",
				ts(prev.at), ts(next.at), next.at.Sub(prev.at).Round(time.Second)))
		}
	}
	return out
}

// readOnlyGitCmds are git commands that only read repository state. Editors
// and agents run them hundreds of times an hour.
var readOnlyGitCmds = map[string]bool{
	"rev-parse": true, "status": true, "diff": true, "ls-files": true, "cat-file": true,
	"for-each-ref": true, "show-ref": true, "symbolic-ref": true, "rev-list": true,
	"merge-base": true, "check-ignore": true, "var": true,
}

// readOnlyGit reports whether a git command is read-only plumbing that the
// bundle omits: the commands in readOnlyGitCmds, `remote` listing or
// showing remotes, and `config` reads.
func readOnlyGit(name string, argv []string) bool {
	if readOnlyGitCmds[name] {
		return true
	}
	if name != "remote" && name != "config" {
		return false
	}
	// Skip argv[0] and git's global options to find the arguments after
	// the subcommand.
	var rest []string
	for i := 1; i < len(argv); i++ {
		a := argv[i]
		switch {
		case a == "-C" || a == "-c" || a == "--git-dir" || a == "--work-tree" || a == "--namespace":
			i++
		case strings.HasPrefix(a, "-"):
		default:
			rest = argv[i+1:]
			i = len(argv)
		}
	}
	if name == "remote" {
		for len(rest) > 0 && (rest[0] == "-v" || rest[0] == "--verbose") {
			rest = rest[1:]
		}
		return len(rest) == 0 || rest[0] == "get-url" || rest[0] == "show"
	}
	if len(rest) > 0 && (rest[0] == "get" || rest[0] == "list") {
		return true
	}
	positional := 0
	for i := 0; i < len(rest); i++ {
		switch a := rest[i]; a {
		case "--get", "--get-all", "--get-regexp", "--list", "-l":
			return true
		case "-f", "--file", "--blob", "--type", "--default":
			i++
		case "--unset", "--unset-all", "--add", "--replace-all", "--rename-section", "--remove-section", "--edit", "-e":
			return false
		default:
			if !strings.HasPrefix(a, "-") {
				positional++
			}
		}
	}
	return positional == 1
}

// write writes the bundle under dir.
func (b *bundle) write(dir string) error {
	if err := os.Mkdir(dir, 0o700); err != nil {
		return err
	}
	for _, name := range b.names() {
		f := b.folders[name]
		fd := filepath.Join(dir, name)
		if err := os.Mkdir(fd, 0o700); err != nil {
			return err
		}
		git := f.git
		if f.omitted > 0 {
			if len(git) > 0 {
				git = append(git[:len(git):len(git)], "")
			}
			git = append(git, fmt.Sprintf("%d read-only git commands omitted.", f.omitted))
		}
		files := []struct {
			file, title string
			lines       []string
		}{
			{"git.md", "Git commands", git},
			{"commits.md", "Commits", f.commits},
			{"sessions.md", "Sessions", f.sessions},
			{"focus.md", "Focus events", f.focus},
		}
		for _, x := range files {
			if len(x.lines) == 0 && !(name == unassigned && x.file == "focus.md") {
				continue
			}
			content := fmt.Sprintf("# %s: %s\n\n%s\n", x.title, name, strings.Join(x.lines, "\n"))
			if err := writeFile(filepath.Join(fd, x.file), content); err != nil {
				return err
			}
		}
	}
	return writeFile(filepath.Join(dir, "gaps.md"), strings.Join(b.gaps, "\n"))
}

// gitLog returns `git log --branches` lines (short hash, committer date,
// author name, subject, tab-separated) for commits in [since, until]. Local
// branches leave out other authors' remote-tracking commits and stash
// internals. Trace2 is turned off so the call is not recorded as the
// author's activity.
func gitLog(repo string, since, until time.Time) ([]string, error) {
	cmd := exec.Command("git", "-C", repo, "log", "--branches",
		"--since="+ts(since), "--until="+ts(until), "--format=%h%x09%cI%x09%an%x09%s")
	cmd.Env = append(os.Environ(), "GIT_TRACE2_EVENT=0")
	out, err := cmd.Output()
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			return nil, fmt.Errorf("git log: %w: %s", err, tail(string(ee.Stderr)))
		}
		return nil, err
	}
	var lines []string
	for _, l := range strings.Split(string(out), "\n") {
		if l != "" {
			lines = append(lines, l)
		}
	}
	return lines, nil
}
