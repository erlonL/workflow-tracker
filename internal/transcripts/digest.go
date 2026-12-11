package transcripts

import (
	"encoding/json"
	"fmt"
	"io"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/erlonL/workflow-tracker/internal/redact"
)

// DigestVersion is part of the digest cache key. Bump it on any change to
// the rules in this file.
const DigestVersion = 1

// IdleGap is the human gap, between the end of agent work and the next user
// prompt, that becomes an idle event.
const IdleGap = 5 * time.Minute

// waitFlag is the tool duration above which a gated tool call gets wait=true,
// a proxy for a permission prompt or a slow command.
const waitFlag = 60 * time.Second

// Activities of an Event.
const (
	ActPrompt    = "prompt"
	ActReply     = "reply"
	ActPlan      = "plan"
	ActRead      = "read"
	ActEdit      = "edit"
	ActRun       = "run"
	ActTest      = "test"
	ActGit       = "git"
	ActDelegate  = "delegate"
	ActAsk       = "ask"
	ActInterrupt = "interrupt"
	ActRejected  = "rejected"
	ActIdle      = "idle"
	ActOther     = "other"
)

// Truncation limits of Event.Object and result lines, in characters.
const (
	maxPrompt  = 500
	maxReply   = 300
	maxCommand = 200
	maxResult  = 120
)

// Event is one row of a session's event log.
type Event struct {
	// ID is the stable handle of the first source record: the first 10
	// characters of its uuid, hyphens removed (or L<line> without one), a dot, and the block
	// index. It is cited as s-claude-<session>#<ID>.
	ID       string         `json:"id"`
	Case     string         `json:"case"`
	Start    time.Time      `json:"start"`
	End      *time.Time     `json:"end,omitempty"` // nil: unpaired tool call, or a point event
	Actor    string         `json:"actor"`         // user, agent, sub:<agentId>
	Activity string         `json:"activity"`
	Object   string         `json:"object,omitempty"`
	Lane     string         `json:"lane,omitempty"` // focus app, set by the renderer
	Attrs    map[string]any `json:"attrs,omitempty"`
}

type tagged struct {
	rec   Record
	actor string
	first bool // first record of a subagent file: the delegation prompt
}

// BuildEvents turns the transcript at path, and the subagent transcripts in
// <path minus .jsonl>/subagents/, into one time-ordered event log. bad lists
// the unparseable line numbers of the main file.
func BuildEvents(path string) (events []Event, bad []int, err error) {
	recs, bad, err := ReadRecords(path)
	if err != nil {
		return nil, nil, err
	}
	session := strings.TrimSuffix(filepath.Base(path), ".jsonl")
	var all []tagged
	for _, r := range recs {
		all = append(all, tagged{rec: r, actor: map[string]string{"user": "user", "assistant": "agent"}[r.Type]})
	}
	subs, _ := filepath.Glob(filepath.Join(strings.TrimSuffix(path, ".jsonl"), "subagents", "agent-*.jsonl"))
	sort.Strings(subs)
	for _, p := range subs {
		srecs, _, err := ReadRecords(p)
		if err != nil {
			continue
		}
		id := strings.TrimSuffix(strings.TrimPrefix(filepath.Base(p), "agent-"), ".jsonl")
		for i, r := range srecs {
			r.Src = id
			all = append(all, tagged{rec: r, actor: "sub:" + id, first: i == 0})
		}
	}
	sort.SliceStable(all, func(i, j int) bool { return all[i].rec.TS.Before(all[j].rec.TS) })

	b := &builder{session: session, open: map[string]int{}}
	for _, t := range all {
		b.add(t)
	}
	return b.finish(), bad, nil
}

type builder struct {
	session string
	events  []Event
	open    map[string]int // tool_use id -> index of its event
}

func handle(r Record, block int) string {
	h := "L" + fmt.Sprint(r.Line)
	if r.Src != "" {
		h = r.Src[:min(4, len(r.Src))] + h
	}
	if u := strings.ReplaceAll(r.UUID, "-", ""); len(u) >= 10 {
		h = u[:10]
	}
	return fmt.Sprintf("%s.%d", h, block)
}

func (b *builder) push(r Record, block int, actor, activity, object string, attrs map[string]any, end *time.Time) int {
	b.events = append(b.events, Event{ID: handle(r, block), Case: b.session, Start: r.TS, End: end,
		Actor: actor, Activity: activity, Object: object, Attrs: attrs})
	return len(b.events) - 1
}

func (b *builder) add(t tagged) {
	r := t.rec
	if r.Meta {
		return
	}
	blocks := r.Blocks
	if r.Text != "" {
		blocks = []Block{{Type: "text", Text: r.Text}}
	}
	for i, bl := range blocks {
		switch {
		case r.Type == "assistant" && bl.Type == "text":
			if s := strings.TrimSpace(bl.Text); s != "" {
				b.push(r, i, t.actor, ActReply, short(s, maxReply), nil, nil)
			}
		case r.Type == "assistant" && bl.Type == "tool_use":
			act, obj, attrs := classify(bl)
			b.open[bl.ID] = b.push(r, i, t.actor, act, obj, attrs, nil)
			b.events[b.open[bl.ID]].Attrs["tool"] = bl.Name
		case r.Type == "user" && bl.Type == "tool_result":
			b.result(r, i, t.actor, bl)
		case r.Type == "user" && bl.Type == "text":
			text := strings.TrimLeft(bl.Text, " \t\r\n")
			switch {
			case strings.HasPrefix(text, "[Request interrupted"):
				b.push(r, i, t.actor, ActInterrupt, short(text, maxResult), nil, nil)
			case t.actor != "user":
				if t.first {
					b.push(r, i, t.actor, ActPrompt, short(text, maxPrompt), nil, nil)
				}
			case !isPromptText(text):
			default:
				b.push(r, i, t.actor, ActPrompt, short(text, maxPrompt), nil, nil)
			}
		}
	}
}

func isPromptText(text string) bool {
	if strings.TrimSpace(text) == "" {
		return false
	}
	for _, p := range nonPromptPrefixes {
		if strings.HasPrefix(text, p) {
			return false
		}
	}
	return true
}

func (b *builder) result(r Record, block int, actor string, bl Block) {
	idx, ok := b.open[bl.ToolUseID]
	if !ok {
		return
	}
	delete(b.open, bl.ToolUseID)
	ev := &b.events[idx]
	end := r.TS
	ev.End = &end
	res := "ok"
	if bl.IsError {
		res = "err"
	}
	rejected := r.Denied || strings.Contains(bl.Result, "doesn't want to proceed")
	if rejected {
		res = "rejected"
	}
	ev.Attrs["result"] = res
	if ev.Activity == ActRead {
		ev.Attrs["lines"] = strings.Count(bl.Result, "\n") + 1
	} else if line := firstLine(bl.Result); line != "" && (res != "ok" || ev.Activity != ActEdit) {
		ev.Attrs["first"] = short(redact.Text(line), maxResult)
	}
	if r.ResultAgentID != "" {
		ev.Attrs["agent"] = r.ResultAgentID
	}
	if rejected {
		b.push(r, block, actor, ActRejected, ev.Attrs["tool"].(string), nil, nil)
	}
}

// finish fills in durations and inserts idle events.
func (b *builder) finish() []Event {
	ev := b.events
	var out []Event
	for i := range ev {
		e := ev[i]
		// A point event (prompt, reply, interrupt, rejected) lasts until the
		// next event, unless the next event is a prompt after an idle gap.
		if e.End == nil && (e.Activity == ActPrompt || e.Activity == ActReply) && i+1 < len(ev) {
			end := ev[i+1].Start
			e.End = &end
		}
		if e.End != nil && e.Activity != ActPrompt && e.Activity != ActReply && e.End.Sub(e.Start) > waitFlag {
			switch e.Activity {
			case ActRun, ActTest, ActGit, ActEdit:
				e.Attrs["wait"] = true
			}
		}
		out = append(out, e)
		if i+1 >= len(ev) {
			continue
		}
		next := ev[i+1]
		if next.Activity != ActPrompt || next.Actor != "user" || b.isOpen(i) {
			continue
		}
		from := e.Start
		if e.End != nil && e.Activity != ActPrompt && e.Activity != ActReply {
			from = *e.End
		}
		if e.Activity == ActReply || e.Activity == ActPrompt {
			from = e.Start
		}
		if next.Start.Sub(from) > IdleGap {
			// Subtract the idle time from the row before it.
			if e.Activity == ActReply || e.Activity == ActPrompt {
				end := e.Start
				out[len(out)-1].End = &end
			}
			end := next.Start
			out = append(out, Event{ID: "i-" + next.ID, Case: b.session, Start: from, End: &end,
				Actor: "user", Activity: ActIdle})
		}
	}
	return out
}

// isOpen reports whether event i is a tool call that never got a result.
func (b *builder) isOpen(i int) bool {
	for _, idx := range b.open {
		if idx == i {
			return true
		}
	}
	return false
}

var (
	testWord   = regexp.MustCompile(`(?i)\b(test|tests|pytest|jest|vitest|lint|vet|build|check|clippy|tsc)\b`)
	cmdSplit   = regexp.MustCompile(`&&|\|\||;|\||\n`)
	envAssign  = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*=\S*$`)
	toolPathKV = []string{"file_path", "path", "notebook_path"}
)

// classify maps a tool_use block to its activity, object and attributes.
func classify(bl Block) (activity, object string, attrs map[string]any) {
	attrs = map[string]any{}
	in := bl.Input
	str := func(keys ...string) string {
		for _, k := range keys {
			if s, ok := in[k].(string); ok && s != "" {
				return s
			}
		}
		return ""
	}
	switch bl.Name {
	case "ExitPlanMode", "TodoWrite":
		return ActPlan, bl.Name, attrs
	case "Read", "Grep", "Glob", "WebFetch", "WebSearch":
		obj := str(append([]string{"url", "query"}, toolPathKV...)...)
		if obj == "" {
			obj = str("pattern")
		}
		return ActRead, short(redact.Text(obj), maxCommand), attrs
	case "Edit", "Write", "NotebookEdit":
		for _, k := range []string{"new_string", "content", "new_source"} {
			if s, ok := in[k].(string); ok {
				attrs["size"] = len(s)
			}
		}
		return ActEdit, short(redact.Text(str(toolPathKV...)), maxCommand), attrs
	case "Agent", "Task", "SendMessage":
		return ActDelegate, short(redact.Text(str("description", "subagent_type", "to")), maxCommand), attrs
	case "AskUserQuestion":
		return ActAsk, "", attrs
	case "Bash":
		cmd := str("command")
		act := ActRun
		for _, seg := range cmdSplit.Split(cmd, -1) {
			words := strings.Fields(seg)
			for len(words) > 0 && envAssign.MatchString(words[0]) {
				words = words[1:]
			}
			if len(words) == 0 || words[0] == "cd" {
				continue
			}
			switch {
			case words[0] == "git":
				act = ActGit
			case testWord.MatchString(strings.Join(words, " ")):
				act = ActTest
			}
			break
		}
		return act, short(redact.Text(cmd), maxCommand), attrs
	}
	return ActOther, bl.Name, attrs
}

func firstLine(s string) string {
	for _, l := range strings.Split(s, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			return l
		}
	}
	return ""
}

// short redacts and truncates s to n characters, collapsing whitespace.
func short(s string, n int) string {
	s = strings.Join(strings.Fields(redact.Text(s)), " ")
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	return string([]rune(s)[:n]) + "…"
}

// WriteEventsJSONL writes events as JSON lines.
func WriteEventsJSONL(w io.Writer, events []Event) error {
	enc := json.NewEncoder(w)
	for _, e := range events {
		if err := enc.Encode(e); err != nil {
			return err
		}
	}
	return nil
}
