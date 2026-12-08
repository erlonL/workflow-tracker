// Package transcripts parses archived Claude Code transcripts and builds the
// session index used by analyze (fields from docs/research/mvp-verification.md, V4).
package transcripts

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// ToolClaude is the Session.Tool value for Claude Code transcripts.
const ToolClaude = "claude"

// Session is the summary of one transcript file.
type Session struct {
	ID           string
	Tool         string
	FirstCWD     string
	Start, End   time.Time
	UserMessages int
}

// uuidRe matches the <sessionId>.jsonl filename stem Claude Code uses.
var uuidRe = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// Prefixes (after trimming leading whitespace) that mark a user line as
// not being a human prompt (V4 rule 5).
var nonPromptPrefixes = []string{
	"<command-name>", "<command-message>",
	"<local-command-stdout>", "<local-command-stderr>", "<local-command-caveat>",
	"<bash-input>", "<bash-stdout>", "<bash-stderr>",
	"<system-reminder>", "<task-notification>",
	"[Request interrupted by user",
}

type line struct {
	Type             string          `json:"type"`
	SessionID        string          `json:"sessionId"`
	CWD              string          `json:"cwd"`
	Timestamp        string          `json:"timestamp"`
	IsSidechain      bool            `json:"isSidechain"`
	IsMeta           bool            `json:"isMeta"`
	IsCompactSummary bool            `json:"isCompactSummary"`
	Message          json.RawMessage `json:"message"`
}

type block struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

// ParseFile parses one Claude Code transcript (JSONL). Any unparseable line
// is an error, except a final line without a trailing newline (the file may
// be mid-append), which is skipped.
func ParseFile(path string) (Session, error) {
	f, err := os.Open(path)
	if err != nil {
		return Session{}, err
	}
	defer f.Close()

	s := Session{Tool: ToolClaude}
	stem := strings.TrimSuffix(filepath.Base(path), ".jsonl")
	if uuidRe.MatchString(stem) {
		s.ID = stem
	}
	var firstSID string
	var haveTS bool

	r := bufio.NewReaderSize(f, 1<<20)
	for n := 1; ; n++ {
		raw, rerr := r.ReadBytes('\n')
		if rerr != nil && rerr != io.EOF {
			return Session{}, rerr
		}
		complete := rerr == nil
		if b := bytes.TrimSpace(raw); len(b) > 0 {
			var l line
			if err := json.Unmarshal(b, &l); err != nil {
				if !complete {
					break // truncated final line
				}
				return Session{}, fmt.Errorf("line %d: %w", n, err)
			}
			if firstSID == "" {
				firstSID = l.SessionID
			}
			if s.FirstCWD == "" {
				s.FirstCWD = l.CWD
			}
			if l.Timestamp != "" {
				ts, err := time.Parse(time.RFC3339Nano, l.Timestamp)
				if err != nil {
					return Session{}, fmt.Errorf("line %d: timestamp: %w", n, err)
				}
				ts = ts.UTC()
				if !haveTS || ts.Before(s.Start) {
					s.Start = ts
				}
				if !haveTS || ts.After(s.End) {
					s.End = ts
				}
				haveTS = true
			}
			isPrompt, err := isUserPrompt(&l)
			if err != nil {
				return Session{}, fmt.Errorf("line %d: %w", n, err)
			}
			if isPrompt {
				s.UserMessages++
			}
		}
		if !complete {
			break
		}
	}
	if firstSID == "" {
		return Session{}, errors.New("no line with a sessionId")
	}
	if !haveTS {
		return Session{}, errors.New("no line with a timestamp")
	}
	if s.ID == "" {
		s.ID = firstSID
	}
	return s, nil
}

// FirstCWD returns the first non-empty .cwd in a transcript file (main or
// subagent), or "" if no line has one yet. Unparseable lines are skipped, so a
// file that is mid-append still gives an answer.
func FirstCWD(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	r := bufio.NewReaderSize(f, 1<<20)
	for {
		raw, rerr := r.ReadBytes('\n')
		if rerr != nil && rerr != io.EOF {
			return "", rerr
		}
		var l struct {
			CWD string `json:"cwd"`
		}
		if json.Unmarshal(raw, &l) == nil && l.CWD != "" {
			return l.CWD, nil
		}
		if rerr == io.EOF {
			return "", nil
		}
	}
}

// isUserPrompt applies the V4 user-message filter rules.
func isUserPrompt(l *line) (bool, error) {
	if l.Type != "user" || l.IsSidechain || l.IsMeta || l.IsCompactSummary {
		return false, nil
	}
	var msg struct {
		Content json.RawMessage `json:"content"`
	}
	if len(l.Message) > 0 {
		if err := json.Unmarshal(l.Message, &msg); err != nil {
			return false, fmt.Errorf("message: %w", err)
		}
	}
	c := bytes.TrimSpace(msg.Content)
	var text string
	switch {
	case len(c) == 0 || string(c) == "null":
	case c[0] == '"':
		if err := json.Unmarshal(c, &text); err != nil {
			return false, fmt.Errorf("content: %w", err)
		}
	case c[0] == '[':
		var blocks []block
		if err := json.Unmarshal(c, &blocks); err != nil {
			return false, fmt.Errorf("content: %w", err)
		}
		onlyToolResults := len(blocks) > 0
		var sb strings.Builder
		for _, b := range blocks {
			if b.Type != "tool_result" {
				onlyToolResults = false
			}
			if b.Type == "text" {
				sb.WriteString(b.Text)
			}
		}
		if onlyToolResults {
			return false, nil
		}
		text = sb.String()
	default:
		return false, errors.New("content: neither string nor array")
	}
	text = strings.TrimLeft(text, " \t\r\n")
	for _, p := range nonPromptPrefixes {
		if strings.HasPrefix(text, p) {
			return false, nil
		}
	}
	return true, nil
}

// Project returns the first path component of cwd below codeRoot, after
// resolving symlinks in both. The root itself or a path outside it gives ok=false.
func Project(cwd, codeRoot string) (name string, ok bool) {
	if cwd == "" || codeRoot == "" {
		return "", false
	}
	rel, err := filepath.Rel(resolve(codeRoot), resolve(cwd))
	if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
		return "", false
	}
	return strings.SplitN(rel, string(filepath.Separator), 2)[0], true
}

func resolve(p string) string {
	if r, err := filepath.EvalSymlinks(p); err == nil {
		return r
	}
	return filepath.Clean(p)
}

// IndexedSession is a parsed session with its project and archive path.
type IndexedSession struct {
	Session
	Project string // empty if the session is not under codeRoot
	Path    string
}

// Unparsed is a transcript file that could not be parsed.
type Unparsed struct {
	Path string
	Err  error
}

// Index walks an archive laid out like ~/.claude/projects
// (<encoded-project>/<session>.jsonl) and parses every main transcript.
// Subagent files, *.meta.json, and *.superseded-*/*.orphaned-* files are skipped.
func Index(dir, codeRoot string) (sessions []IndexedSession, unparsed []Unparsed) {
	_ = filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			unparsed = append(unparsed, Unparsed{Path: path, Err: err})
			if d != nil && d.IsDir() && path != dir {
				return filepath.SkipDir
			}
			return nil
		}
		name := d.Name()
		if d.IsDir() {
			if name == "subagents" {
				return filepath.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() || !strings.HasSuffix(name, ".jsonl") {
			return nil // covers *.meta.json, *.superseded-*, *.orphaned-*
		}
		s, perr := ParseFile(path)
		if perr != nil {
			unparsed = append(unparsed, Unparsed{Path: path, Err: perr})
			return nil
		}
		proj, _ := Project(s.FirstCWD, codeRoot)
		sessions = append(sessions, IndexedSession{Session: s, Project: proj, Path: path})
		return nil
	})
	return sessions, unparsed
}
