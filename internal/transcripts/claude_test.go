package transcripts

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func ts(t *testing.T, s string) time.Time {
	t.Helper()
	v, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func TestParseFileSamples(t *testing.T) {
	cases := []struct {
		file, id, cwd, start, end string
		users                     int
	}{
		// 1: "example prompt 1". Excluded: isCompactSummary line, isMeta
		// <local-command-caveat>, <command-name>/compact, <local-command-stdout>.
		{"session-compacted.jsonl", "42c61ec5-5092-4d1d-9c0b-422a3b4f29fb", "/home/user/example-project",
			"2026-12-08T22:31:21.684Z", "2026-12-08T22:31:33.143Z", 1},
		// 1: "example prompt 1". Excluded: tool_result-only line, isMeta caveat,
		// <command-name>/model, <local-command-stdout>. cwd later changes to ~/.claude.
		{"session-local-commands.jsonl", "a0b6a4f1-d86d-49b3-91e3-04656d51d6a9", "/home/user",
			"2026-12-08T18:49:12.312Z", "2026-12-08T18:49:52.213Z", 1},
		// 4: prompts 1-4. Excluded: two tool_result-only lines and the
		// "[Request interrupted by user for tool use]" text block.
		{"session-plan-continuation.jsonl", "9d95da1d-11b0-4c87-b033-467c9c50e349", "/home/user/example-project",
			"2026-12-08T17:40:45.977Z", "2026-12-08T18:06:47.628Z", 4},
		// 2: array-text prompts 1 and 2. Excluded: <command-message> skill line,
		// isMeta injection, two tool_result-only lines.
		{"session-with-subagents.jsonl", "a5ca77a2-4ae9-4909-9dad-c45a1550aa48", "/home/user/example-project",
			"2026-12-08T19:41:51.868Z", "2026-12-08T20:26:51.009Z", 2},
	}
	for _, c := range cases {
		t.Run(c.file, func(t *testing.T) {
			s, err := ParseFile(filepath.Join("testdata", "claude", c.file))
			if err != nil {
				t.Fatal(err)
			}
			want := Session{ID: c.id, Tool: "claude", FirstCWD: c.cwd,
				Start: ts(t, c.start), End: ts(t, c.end), UserMessages: c.users}
			if s != want {
				t.Errorf("got %+v\nwant %+v", s, want)
			}
		})
	}
}

func TestParseFileIDFromFilename(t *testing.T) {
	dir := t.TempDir()
	src, err := os.ReadFile(filepath.Join("testdata", "claude", "session-compacted.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(dir, "11111111-2222-3333-4444-555555555555.jsonl")
	if err := os.WriteFile(p, src, 0o600); err != nil {
		t.Fatal(err)
	}
	s, err := ParseFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if s.ID != "11111111-2222-3333-4444-555555555555" {
		t.Errorf("ID = %q, want filename stem", s.ID)
	}
}

func TestParseFileTruncatedLastLine(t *testing.T) {
	src, err := os.ReadFile(filepath.Join("testdata", "claude", "session-plan-continuation.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(t.TempDir(), "x.jsonl")
	trunc := string(src) + `{"type":"user","sessionId":"9d95da1d-11b0-4c87-b033-467c9c50e349","timestamp":"2026-12-09T00:00:00.000Z","message":{"content":"partial`
	if err := os.WriteFile(p, []byte(trunc), 0o600); err != nil {
		t.Fatal(err)
	}
	s, err := ParseFile(p)
	if err != nil {
		t.Fatalf("truncated final line should be tolerated: %v", err)
	}
	if s.UserMessages != 4 || !s.End.Equal(ts(t, "2026-12-08T18:06:47.628Z")) {
		t.Errorf("truncated line was not skipped: %+v", s)
	}
}

func TestParseFileErrors(t *testing.T) {
	dir := t.TempDir()
	for name, body := range map[string]string{
		"bad-middle.jsonl": `{"type":"user","sessionId":"s","timestamp":"2026-12-08T00:00:00Z"}` + "\n{not json\n" +
			`{"type":"user","sessionId":"s","timestamp":"2026-12-08T00:00:01Z"}` + "\n",
		"no-ts.jsonl":  `{"type":"last-prompt","sessionId":"s"}` + "\n",
		"no-sid.jsonl": `{"type":"user","timestamp":"2026-12-08T00:00:00Z"}` + "\n",
		"empty.jsonl":  "",
	} {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := ParseFile(p); err == nil {
			t.Errorf("%s: expected error", name)
		}
	}
}

func copyFile(t *testing.T, src, dst string) {
	t.Helper()
	b, err := os.ReadFile(src)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dst, b, 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestIndex(t *testing.T) {
	td := filepath.Join("testdata", "claude")
	archive := t.TempDir()
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "example-project"), 0o700); err != nil {
		t.Fatal(err)
	}
	// Rewrite /home/user/example-project to a real dir under root.
	proj := filepath.Join(archive, "-proj")
	for _, f := range []string{"session-with-subagents.jsonl", "session-local-commands.jsonl"} {
		b, err := os.ReadFile(filepath.Join(td, f))
		if err != nil {
			t.Fatal(err)
		}
		b = []byte(strings.ReplaceAll(string(b), "/home/user/example-project", filepath.Join(root, "example-project", "sub")))
		if err := os.MkdirAll(proj, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(proj, f), b, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	sub := filepath.Join(td, "session-with-subagents", "subagents")
	copyFile(t, filepath.Join(sub, "agent-a0878190fcb3d312d.jsonl"), filepath.Join(proj, "session-with-subagents", "subagents", "agent-a0878190fcb3d312d.jsonl"))
	copyFile(t, filepath.Join(sub, "agent-a0878190fcb3d312d.meta.json"), filepath.Join(proj, "session-with-subagents", "subagents", "agent-a0878190fcb3d312d.meta.json"))
	copyFile(t, filepath.Join(td, "session-compacted.jsonl"), filepath.Join(proj, "old.jsonl.superseded-20261208T000000"))
	copyFile(t, filepath.Join(td, "session-compacted.jsonl"), filepath.Join(proj, "old.jsonl.orphaned-20261208T000000"))
	bad := filepath.Join(archive, "-other", "bad.jsonl")
	if err := os.MkdirAll(filepath.Dir(bad), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(bad, []byte("{oops\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	sessions, unparsed := Index(archive, root)

	if len(unparsed) != 1 || unparsed[0].Path != bad || unparsed[0].Err == nil {
		t.Errorf("unparsed = %+v, want only %s", unparsed, bad)
	}
	got := map[string]IndexedSession{}
	for _, s := range sessions {
		got[filepath.Base(s.Path)] = s
	}
	if len(sessions) != 2 {
		t.Fatalf("got %d sessions, want 2 (subagent, meta, superseded, orphaned skipped): %+v", len(sessions), sessions)
	}
	if s := got["session-with-subagents.jsonl"]; s.Project != "example-project" || s.UserMessages != 2 {
		t.Errorf("with-subagents: %+v", s)
	}
	if s := got["session-local-commands.jsonl"]; s.Project != "" || s.UserMessages != 1 {
		t.Errorf("local-commands (cwd /home/user, outside root): %+v", s)
	}
}

func TestProject(t *testing.T) {
	base := t.TempDir()
	real := filepath.Join(base, "real-code")
	if err := os.MkdirAll(filepath.Join(real, "alpha", "deep", "er"), 0o700); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(base, "code-link")
	if err := os.Symlink(real, link); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name, cwd, root, want string
		ok                    bool
	}{
		{"symlinked root, real cwd", filepath.Join(real, "alpha"), link, "alpha", true},
		{"real root, cwd via symlink", filepath.Join(link, "alpha", "deep"), real, "alpha", true},
		{"nested path", filepath.Join(real, "alpha", "deep", "er"), real, "alpha", true},
		{"nonexistent nested path", filepath.Join(real, "gone", "x"), real, "gone", true},
		{"root itself", link, real, "", false},
		{"outside", base, real, "", false},
		{"sibling prefix", real + "-other", real, "", false},
		{"empty cwd", "", real, "", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, ok := Project(c.cwd, c.root)
			if got != c.want || ok != c.ok {
				t.Errorf("Project(%q, %q) = %q, %v; want %q, %v", c.cwd, c.root, got, ok, c.want, c.ok)
			}
		})
	}
}

func TestFirstCWD(t *testing.T) {
	for _, f := range []string{"session-with-subagents.jsonl", "session-with-subagents/subagents/agent-a0878190fcb3d312d.jsonl"} {
		got, err := FirstCWD(filepath.Join("testdata", "claude", f))
		if err != nil || got != "/home/user/example-project" {
			t.Errorf("%s: FirstCWD = %q, %v", f, got, err)
		}
	}
	path := filepath.Join(t.TempDir(), "x.jsonl")
	if err := os.WriteFile(path, []byte("{\"type\":\"mode\"}\nnot json\n{\"cwd\":\"/a\"}\n{\"cwd\":\"/b\"}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got, err := FirstCWD(path); err != nil || got != "/a" {
		t.Errorf("FirstCWD = %q, %v, want /a", got, err)
	}
	if err := os.WriteFile(path, []byte("{\"type\":\"mode\"}\n{\"cwd\":\"/a"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got, err := FirstCWD(path); err != nil || got != "" {
		t.Errorf("FirstCWD on partial file = %q, %v, want empty", got, err)
	}
}
