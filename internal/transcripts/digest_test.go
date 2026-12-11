package transcripts

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func jl(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b) + "\n"
}

type m = map[string]any

// fakeUUID pads a short test id to the length of a real uuid.
func fakeUUID(s string) string { return strings.ReplaceAll(s, "-", "") + "0000000000000000" }

func userText(uuid, ts, text string) string {
	b, _ := json.Marshal(m{"type": "user", "uuid": fakeUUID(uuid), "timestamp": ts, "sessionId": "s", "message": m{"role": "user", "content": text}})
	return string(b) + "\n"
}

func asst(uuid, ts string, block m) string {
	b, _ := json.Marshal(m{"type": "assistant", "uuid": fakeUUID(uuid), "timestamp": ts, "sessionId": "s", "message": m{"role": "assistant", "content": []m{block}}})
	return string(b) + "\n"
}

func result(uuid, ts, id, content string, extra m) string {
	r := m{"type": "user", "uuid": fakeUUID(uuid), "timestamp": ts, "sessionId": "s",
		"message": m{"role": "user", "content": []m{{"type": "tool_result", "tool_use_id": id, "content": content, "is_error": extra["is_error"] == true}}}}
	for k, v := range extra {
		if k != "is_error" {
			r[k] = v
		}
	}
	b, _ := json.Marshal(r)
	return string(b) + "\n"
}

func use(id, name string, in m) m { return m{"type": "tool_use", "id": id, "name": name, "input": in} }

// fixture writes a session with every activity, a subagent, an idle gap, a
// rejection, an interrupt, a credential, a thinking block, a bad line and a
// truncated final line.
func fixture(t *testing.T) string {
	dir := t.TempDir()
	path := filepath.Join(dir, "3c8e881d-0b4a-4b6a-821c-70d217c86625.jsonl")
	var sb strings.Builder
	sb.WriteString(userText("aaaaaaaa-1", "2026-12-08T10:00:00Z", "please fix the parser"))
	sb.WriteString(`{"type":"attachment","timestamp":"2026-12-08T10:00:01Z"}` + "\n")
	sb.WriteString(asst("bbbbbbbb-1", "2026-12-08T10:00:02Z", m{"type": "thinking", "thinking": "", "signature": "xxxx"}))
	sb.WriteString(asst("bbbbbbbb-2", "2026-12-08T10:00:03Z", m{"type": "text", "text": "Looking at it."}))
	sb.WriteString(asst("bbbbbbbb-3", "2026-12-08T10:00:04Z", use("t1", "Read", m{"file_path": "/p/parser.go"})))
	sb.WriteString(result("cccccccc-1", "2026-12-08T10:00:05Z", "t1", "package p\nfunc F() {}\n", nil))
	sb.WriteString(asst("bbbbbbbb-4", "2026-12-08T10:00:06Z", use("t2", "Edit", m{"file_path": "/p/parser.go", "new_string": "abc"})))
	sb.WriteString(result("cccccccc-2", "2026-12-08T10:00:07Z", "t2", "updated", nil))
	sb.WriteString(asst("bbbbbbbb-5", "2026-12-08T10:00:08Z", use("t3", "Bash", m{"command": "cd /p && go test ./..."})))
	sb.WriteString(result("cccccccc-3", "2026-12-08T10:01:30Z", "t3", "FAIL\nexit status 1", m{"is_error": true}))
	sb.WriteString(asst("bbbbbbbb-6", "2026-12-08T10:01:31Z", use("t4", "Bash", m{"command": "git -C /p push https://u:pw@example.com/r.git"})))
	sb.WriteString(result("cccccccc-4", "2026-12-08T10:01:32Z", "t4", "The user doesn't want to proceed with this tool use.", m{"is_error": true, "toolDenialKind": "user-rejected"}))
	sb.WriteString(asst("bbbbbbbb-7", "2026-12-08T10:01:33Z", use("t5", "Bash", m{"command": "TOKEN=abc ls"})))
	sb.WriteString(userText("aaaaaaaa-2", "2026-12-08T10:01:34Z", "[Request interrupted by user]"))
	sb.WriteString(asst("bbbbbbbb-8", "2026-12-08T10:01:40Z", use("t6", "Agent", m{"description": "survey docs"})))
	sb.WriteString(result("cccccccc-5", "2026-12-08T10:02:00Z", "t6", "started", m{"toolUseResult": m{"agentId": "a1b2"}}))
	sb.WriteString(asst("bbbbbbbb-9", "2026-12-08T10:02:01Z", use("t7", "mcp__x__thing", m{})))
	sb.WriteString(result("cccccccc-6", "2026-12-08T10:02:02Z", "t7", "ok", nil))
	sb.WriteString("{not json}\n")
	sb.WriteString(asst("bbbbbbbb-10", "2026-12-08T10:02:03Z", m{"type": "text", "text": "Done."}))
	sb.WriteString(userText("aaaaaaaa-3", "2026-12-08T10:20:00Z", "no, use the other approach"))
	sb.WriteString(`{"type":"user","uuid":"dddd`) // truncated final line
	if err := os.WriteFile(path, []byte(sb.String()), 0o600); err != nil {
		t.Fatal(err)
	}
	sub := filepath.Join(dir, "3c8e881d-0b4a-4b6a-821c-70d217c86625", "subagents")
	if err := os.MkdirAll(sub, 0o700); err != nil {
		t.Fatal(err)
	}
	sl := `{"type":"user","uuid":"eeeeeeee10000000000000000","isSidechain":true,"agentId":"a1b2","timestamp":"2026-12-08T10:01:41Z","message":{"role":"user","content":"survey the docs"}}` + "\n" +
		`{"type":"assistant","uuid":"ffffffff10000000000000000","isSidechain":true,"agentId":"a1b2","timestamp":"2026-12-08T10:01:45Z","message":{"role":"assistant","content":[{"type":"tool_use","id":"s1","name":"Grep","input":{"pattern":"foo"}}]}}` + "\n"
	if err := os.WriteFile(filepath.Join(sub, "agent-a1b2.jsonl"), []byte(sl), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestBuildEvents(t *testing.T) {
	events, bad, err := BuildEvents(fixture(t))
	if err != nil {
		t.Fatal(err)
	}
	if len(bad) != 1 {
		t.Errorf("bad lines = %v, want 1", bad)
	}
	var got []string
	for _, e := range events {
		got = append(got, e.Actor+" "+e.Activity+" "+e.Object)
	}
	want := []string{
		"user prompt please fix the parser",
		"agent reply Looking at it.",
		"agent read /p/parser.go",
		"agent edit /p/parser.go",
		"agent test cd /p && go test ./...",
		"agent git git -C /p push https://example.com/r.git",
		"user rejected Bash",
		"agent run TOKEN=REDACTED ls",
		"user interrupt [Request interrupted by user]",
		"agent delegate survey docs",
		"sub:a1b2 prompt survey the docs",
		"sub:a1b2 read foo",
		"agent other mcp__x__thing",
		"agent reply Done.",
		"user idle ",
		"user prompt no, use the other approach",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("events:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	byAct := map[string]Event{}
	for _, e := range events {
		if _, ok := byAct[e.Activity]; !ok {
			byAct[e.Activity] = e
		}
	}
	if e := byAct["read"]; e.ID != "bbbbbbbb30.0" || e.Attrs["lines"] != 3 || e.End == nil {
		t.Errorf("read event = %+v", e)
	}
	if e := byAct["test"]; e.Attrs["wait"] != true || e.Attrs["result"] != "err" {
		t.Errorf("test event attrs = %+v", e.Attrs)
	}
	if e := byAct["delegate"]; e.Attrs["agent"] != "a1b2" {
		t.Errorf("delegate attrs = %+v", e.Attrs)
	}
	if e := byAct["run"]; e.End != nil {
		t.Errorf("unpaired call has end %v", e.End)
	}
	if e := byAct["idle"]; e.End == nil || e.End.Sub(e.Start).Minutes() < 17 {
		t.Errorf("idle = %+v", e)
	}
	// The reply before the idle gap must not absorb the gap.
	for i, e := range events {
		if e.Activity == "reply" && e.Object == "Done." && e.End.Sub(e.Start) != 0 {
			t.Errorf("reply %d absorbed idle time: %v", i, e.End.Sub(e.Start))
		}
	}
}

func TestBuildEventsStableHandles(t *testing.T) {
	path := fixture(t)
	a, _, _ := BuildEvents(path)
	f, _ := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0)
	f.WriteString("\n" + userText("aaaaaaaa-9", "2026-12-08T11:00:00Z", "later prompt"))
	f.Close()
	b, _, _ := BuildEvents(path)
	for i := range a {
		if a[i].ID != b[i].ID {
			t.Fatalf("handle %d changed: %s -> %s", i, a[i].ID, b[i].ID)
		}
	}
}

func TestBuildEventsNoBodies(t *testing.T) {
	events, _, _ := BuildEvents(fixture(t))
	var sb strings.Builder
	if err := WriteEventsJSONL(&sb, events); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"func F()", "signature", "xxxx", "pw@", "TOKEN=abc"} {
		if strings.Contains(sb.String(), bad) {
			t.Errorf("event log contains %q", bad)
		}
	}
}
