package transcripts

import (
	"bufio"
	"bytes"
	"encoding/json"
	"io"
	"os"
	"strings"
	"time"
)

// Record is one user or assistant line of a transcript, decoded for the
// digest. Other line types (attachments, API request blobs and so on) are
// skipped by ReadRecords.
type Record struct {
	Line      int    // 1-based line number in the file
	Src       string // subagent id of the file, empty for the main transcript
	UUID      string
	Type      string // "user" or "assistant"
	Sidechain bool
	Meta      bool // isMeta or isCompactSummary
	TS        time.Time
	AgentID   string
	// Text is the content when it is a plain string.
	Text   string
	Blocks []Block
	// Denied is set when the user rejected the tool use in this record.
	Denied bool
	// ResultAgentID is the agentId of the subagent a tool result started.
	ResultAgentID string
	// MessageID identifies the API reply. One reply spans several records
	// that repeat the same Tokens, so count it once per MessageID.
	MessageID string
	// Tokens is the reply's input, cache-write and output tokens. Cache reads
	// are left out.
	Tokens int
	// Skill is the skill Claude Code attributes the reply to, if any.
	Skill string
	// Model is the model that wrote the reply.
	Model string
}

// IsPrompt reports whether r, a main-transcript record, is a prompt typed by
// the user.
func (r Record) IsPrompt() bool {
	if r.Type != "user" || r.Meta || r.Sidechain {
		return false
	}
	text := r.Text
	for _, b := range r.Blocks {
		if b.Type == "text" {
			text += b.Text
		}
	}
	return isPromptText(strings.TrimLeft(text, " \t\r\n"))
}

// Block is one content block of a message.
type Block struct {
	Type      string
	Text      string
	Name      string // tool_use
	ID        string // tool_use
	Input     map[string]any
	ToolUseID string // tool_result
	Result    string // tool_result content as text
	IsError   bool
}

type rawRecord struct {
	UUID          string          `json:"uuid"`
	Type          string          `json:"type"`
	Timestamp     string          `json:"timestamp"`
	IsSidechain   bool            `json:"isSidechain"`
	IsMeta        bool            `json:"isMeta"`
	IsCompact     bool            `json:"isCompactSummary"`
	AgentID       string          `json:"agentId"`
	DenialKind    string          `json:"toolDenialKind"`
	Message       json.RawMessage `json:"message"`
	ToolUseResult json.RawMessage `json:"toolUseResult"`
	Skill         string          `json:"attributionSkill"`
}

type rawBlock struct {
	Type      string          `json:"type"`
	Text      string          `json:"text"`
	Name      string          `json:"name"`
	ID        string          `json:"id"`
	Input     map[string]any  `json:"input"`
	ToolUseID string          `json:"tool_use_id"`
	Content   json.RawMessage `json:"content"`
	IsError   bool            `json:"is_error"`
}

// ReadRecords returns the user and assistant records of a transcript in file
// order. Lines that do not parse are skipped and their numbers returned in
// bad; a final line without a newline (the file may be mid-append) is
// dropped.
func ReadRecords(path string) (recs []Record, bad []int, err error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, nil, err
	}
	defer f.Close()
	r := bufio.NewReaderSize(f, 1<<20)
	for n := 1; ; n++ {
		raw, rerr := r.ReadBytes('\n')
		if rerr != nil && rerr != io.EOF {
			return nil, nil, rerr
		}
		complete := rerr == nil
		if b := bytes.TrimSpace(raw); len(b) > 0 && complete {
			if rec, ok, perr := parseRecord(n, b); perr != nil {
				bad = append(bad, n)
			} else if ok {
				recs = append(recs, rec)
			}
		}
		if !complete {
			return recs, bad, nil
		}
	}
}

func parseRecord(n int, b []byte) (Record, bool, error) {
	var l rawRecord
	if err := json.Unmarshal(b, &l); err != nil {
		return Record{}, false, err
	}
	if l.Type != "user" && l.Type != "assistant" {
		return Record{}, false, nil
	}
	ts, err := time.Parse(time.RFC3339Nano, l.Timestamp)
	if err != nil {
		return Record{}, false, err
	}
	rec := Record{Line: n, UUID: l.UUID, Type: l.Type, Sidechain: l.IsSidechain,
		Meta: l.IsMeta || l.IsCompact, TS: ts.UTC(), AgentID: l.AgentID,
		Denied: l.DenialKind == "user-rejected"}
	var tur struct {
		AgentID string `json:"agentId"`
	}
	if len(l.ToolUseResult) > 0 && l.ToolUseResult[0] == '{' && json.Unmarshal(l.ToolUseResult, &tur) == nil {
		rec.ResultAgentID = tur.AgentID
	}
	var msg struct {
		ID      string          `json:"id"`
		Model   string          `json:"model"`
		Content json.RawMessage `json:"content"`
		Usage   struct {
			Input      int `json:"input_tokens"`
			CacheWrite int `json:"cache_creation_input_tokens"`
			Output     int `json:"output_tokens"`
		} `json:"usage"`
	}
	if len(l.Message) > 0 {
		if err := json.Unmarshal(l.Message, &msg); err != nil {
			return Record{}, false, err
		}
	}
	rec.MessageID, rec.Skill, rec.Model = msg.ID, l.Skill, msg.Model
	rec.Tokens = msg.Usage.Input + msg.Usage.CacheWrite + msg.Usage.Output
	c := bytes.TrimSpace(msg.Content)
	switch {
	case len(c) == 0 || string(c) == "null":
	case c[0] == '"':
		if err := json.Unmarshal(c, &rec.Text); err != nil {
			return Record{}, false, err
		}
	case c[0] == '[':
		var blocks []rawBlock
		if err := json.Unmarshal(c, &blocks); err != nil {
			return Record{}, false, err
		}
		for _, rb := range blocks {
			rec.Blocks = append(rec.Blocks, Block{Type: rb.Type, Text: rb.Text, Name: rb.Name, ID: rb.ID,
				Input: rb.Input, ToolUseID: rb.ToolUseID, IsError: rb.IsError, Result: contentText(rb.Content)})
		}
	}
	return rec, true, nil
}

// contentText flattens a tool_result content value (a string or an array of
// text blocks) to text. Image blocks give no text.
func contentText(raw json.RawMessage) string {
	c := bytes.TrimSpace(raw)
	if len(c) == 0 {
		return ""
	}
	if c[0] == '"' {
		var s string
		_ = json.Unmarshal(c, &s)
		return s
	}
	var parts []struct {
		Text string `json:"text"`
	}
	if json.Unmarshal(c, &parts) != nil {
		return ""
	}
	var sb strings.Builder
	for _, p := range parts {
		sb.WriteString(p.Text)
	}
	return sb.String()
}
