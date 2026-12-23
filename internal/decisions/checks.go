package decisions

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/erlonL/workflow-tracker/internal/config"
	"github.com/erlonL/workflow-tracker/internal/gitfilter"
	"github.com/erlonL/workflow-tracker/internal/gitrepo"
	"github.com/erlonL/workflow-tracker/internal/store"
	"github.com/erlonL/workflow-tracker/internal/transcripts"
)

var commitHeader = regexp.MustCompile(`^(feat|fix|chore|docs|refactor|test|perf|build|ci|style)(\([^)]*\))?!?: \S`)

// commitFollows reports whether a commit keeps the commit rules: an allowed
// type, a header of at most 72 characters and no Claude co-author.
func commitFollows(subject, coAuthors string) bool {
	co := strings.ToLower(coAuthors)
	return commitHeader.MatchString(subject) && utf8.RuneCountInString(subject) <= 72 &&
		!strings.Contains(co, "claude") && !strings.Contains(co, "noreply@anthropic.com")
}

// commits checks the user's own non-merge commits on local branches of every
// repository under root, leaving out the ones Publish made. A repository git cannot read is reported on stderr.
func commits(root, email string, since time.Time) ([]observation, error) {
	if email == "" {
		return nil, fmt.Errorf("git user.email is not set")
	}
	var out []observation
	err := gitrepo.Walk(root, func(p string) {
		cmd := exec.Command("git", "-C", p, "log", "--branches", "--no-merges", "--fixed-strings",
			"--author=<"+email+">", "--since="+since.Format(time.RFC3339),
			"--format=%cI%x1f%s%x1f%(trailers:key=Co-Authored-By,valueonly,separator=%x2C)%x1f%(trailers:key="+publishTrailer+",valueonly,separator=%x2C)")
		cmd.Env = append(os.Environ(), "GIT_TRACE2_EVENT=0") // keep it out of the activity log
		b, err := cmd.Output()
		if err != nil {
			fmt.Fprintf(os.Stderr, "decisions: skipped %s: %v\n", p, err)
			return
		}
		for _, l := range strings.Split(string(b), "\n") {
			f := strings.Split(l, "\x1f")
			if len(f) != 4 || f[3] != "" { // f[3]: a commit Publish made
				continue
			}
			if at, err := time.Parse(time.RFC3339, f[0]); err == nil {
				out = append(out, observation{at, commitFollows(f[1], f[2])})
			}
		}
	})
	return out, err
}

// gitNoise checks the recorded git commands: a read-only one is noise.
func gitNoise(st *store.Store, since, until time.Time) ([]observation, error) {
	cmds, err := st.GitCommands(since, until)
	if err != nil {
		return nil, err
	}
	var out []observation
	for _, c := range cmds {
		out = append(out, observation{c.StartedAt, !gitfilter.ReadOnly(c.CmdName, c.ArgvRedacted)})
	}
	return out, nil
}

func sessions(cfg config.Config) []string {
	indexed, _ := transcripts.Index(cfg.TranscriptsDir(), cfg.CodeRoot)
	var paths []string
	for _, s := range indexed {
		paths = append(paths, s.Path)
	}
	return paths
}

func subagentFiles(session string) []string {
	p, _ := filepath.Glob(filepath.Join(strings.TrimSuffix(session, ".jsonl"), "subagents", "agent-*.jsonl"))
	return p
}

// subagents checks that each subagent call names a model. Explore and
// web-fetch set their own model.
func subagents(cfg config.Config) (obs []observation) {
	for _, s := range sessions(cfg) {
		for _, p := range append([]string{s}, subagentFiles(s)...) {
			recs, _, err := transcripts.ReadRecords(p)
			if err != nil {
				continue
			}
			for _, r := range recs {
				for _, b := range r.Blocks {
					if b.Type != "tool_use" || (b.Name != "Agent" && b.Name != "Task") {
						continue
					}
					if t, _ := b.Input["subagent_type"].(string); t == "Explore" || t == "web-fetch" {
						continue
					}
					model, _ := b.Input["model"].(string)
					obs = append(obs, observation{r.TS, model != ""})
				}
			}
		}
	}
	return obs
}

// commands checks the Bash commands that match: one that also matches avoid
// breaks the decision.
func commands(cfg config.Config, match, avoid *regexp.Regexp) []observation {
	var obs []observation
	for _, s := range sessions(cfg) {
		for _, p := range append([]string{s}, subagentFiles(s)...) {
			recs, _, err := transcripts.ReadRecords(p)
			if err != nil {
				continue
			}
			for _, r := range recs {
				for _, b := range r.Blocks {
					c, _ := b.Input["command"].(string)
					if b.Type == "tool_use" && b.Name == "Bash" && match.MatchString(c) {
						obs = append(obs, observation{r.TS, !avoid.MatchString(c)})
					}
				}
			}
		}
	}
	return obs
}

// replyTokens returns the tokens of r's reply, or 0 if seen already counted it.
func replyTokens(r transcripts.Record, seen map[string]bool) int {
	if r.MessageID != "" {
		if seen[r.MessageID] {
			return 0
		}
		seen[r.MessageID] = true
	}
	return r.Tokens
}

// orcaHooks checks each session on each day for records left by Orca hooks.
// A day split by the acceptance counts as two, by the hour of each record.
func orcaHooks(cfg config.Config) ([]observation, error) {
	type key struct {
		path, hour string
	}
	var out []observation
	for _, p := range sessions(cfg) {
		f, err := os.Open(p)
		if err != nil {
			return nil, err
		}
		idx := map[key]int{}
		r := bufio.NewReaderSize(f, 1<<20)
		for {
			raw, rerr := r.ReadBytes('\n')
			var l struct {
				Type       string    `json:"type"`
				Timestamp  time.Time `json:"timestamp"`
				Attachment struct {
					Type string `json:"type"`
				} `json:"attachment"`
			}
			if json.Unmarshal(raw, &l) == nil && !l.Timestamp.IsZero() {
				k := key{p, l.Timestamp.Format("2006-01-02T15")}
				if _, ok := idx[k]; !ok {
					idx[k] = len(out)
					out = append(out, observation{l.Timestamp, true})
				}
				if l.Type == "attachment" && l.Attachment.Type == "hook_success" &&
					bytes.Contains(bytes.ToLower(raw), []byte("orca")) {
					out[idx[k]].followed = false
				}
			}
			if rerr == io.EOF {
				break
			}
			if rerr != nil {
				f.Close()
				return nil, rerr
			}
		}
		f.Close()
	}
	return out, nil
}

// call is one tool call and how it ended.
type call struct {
	name    string
	command string // Bash
	file    string // Read, Edit, Write
	at      time.Time
	done    time.Time // zero if there is no result
	failed  bool
	result  string // of a failed call
}

// addCalls appends the tool calls of r to calls and records the results r
// carries. pending maps a tool use still open to its index in calls.
func addCalls(calls []call, pending map[string]int, r transcripts.Record) []call {
	for _, b := range r.Blocks {
		switch b.Type {
		case "tool_use":
			c := call{name: b.Name, at: r.TS}
			c.command, _ = b.Input["command"].(string)
			c.file, _ = b.Input["file_path"].(string)
			pending[b.ID] = len(calls)
			calls = append(calls, c)
		case "tool_result":
			if i, ok := pending[b.ToolUseID]; ok {
				delete(pending, b.ToolUseID)
				calls[i].done, calls[i].failed = r.TS, b.IsError
				if b.IsError {
					calls[i].result = b.Result
				}
			}
		}
	}
	return calls
}

// turn is one user prompt and the work until the next.
type turn struct {
	session string // path of its transcript
	start   time.Time
	tokens  int
	calls   []call
	skills  map[string]int // tokens by skill
}

func (t turn) matches(re *regexp.Regexp) bool {
	for _, c := range t.calls {
		if c.name == "Bash" && re.MatchString(c.command) {
			return true
		}
	}
	return false
}

// turns splits every session at its user prompts. Subagent tokens are not
// included.
func turns(cfg config.Config) []turn {
	var out []turn
	seen := map[string]bool{}
	for _, p := range sessions(cfg) {
		recs, _, err := transcripts.ReadRecords(p)
		if err != nil {
			continue
		}
		open := false
		pending := map[string]int{}
		for _, r := range recs {
			if r.IsPrompt() {
				out = append(out, turn{session: p, start: r.TS, skills: map[string]int{}})
				open, pending = true, map[string]int{}
				continue
			}
			if !open {
				continue
			}
			t := &out[len(out)-1]
			t.calls = addCalls(t.calls, pending, r)
			if r.Type != "assistant" {
				continue
			}
			n := replyTokens(r, seen)
			t.tokens += n
			if r.Skill != "" {
				t.skills[r.Skill] += n
			}
		}
	}
	return out
}

// skillUse checks the turns that match pattern, or that use the skill, for
// use of the skill. With no pattern every observation is a use. matchedOnly
// leaves out a turn that uses the skill without matching.
func skillUse(cfg config.Config, name string, pattern *regexp.Regexp, matchedOnly bool, accepted time.Time) ([]observation, *SkillUse) {
	var obs []observation
	use := &SkillUse{}
	for _, t := range turns(cfg) {
		n, used := t.skills[name]
		matched := pattern != nil && t.matches(pattern)
		if used && !t.start.Before(accepted) {
			use.Uses++
			use.Tokens += n
		}
		if !matched && (matchedOnly || !used) {
			continue
		}
		obs = append(obs, observation{t.start, used})
	}
	return obs, use
}
