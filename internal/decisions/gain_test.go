package decisions

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"testing"
)

// toolUse is a reply that calls one tool.
func toolUse(min int, id, tool string, input map[string]string) string {
	in, _ := json.Marshal(input)
	return fmt.Sprintf(`{"type":"assistant","sessionId":"s","timestamp":"%s","message":{"id":"%s","model":"claude-sonnet-5","usage":{"output_tokens":100},"content":[{"type":"tool_use","name":"%s","id":"%s","input":%s}]}}`,
		stamp(min), id, tool, id, in)
}

// result is the result of the call with the same id.
func result(min int, id, text string, failed bool) string {
	b, _ := json.Marshal(text)
	return fmt.Sprintf(`{"type":"user","sessionId":"s","timestamp":"%s","message":{"content":[{"type":"tool_result","tool_use_id":"%s","content":%s,"is_error":%v}]}}`,
		stamp(min), id, b, failed)
}

func bash(min int, id, cmd string) string {
	return toolUse(min, id, "Bash", map[string]string{"command": cmd})
}

func TestRetries(t *testing.T) {
	cfg := writeSession(t, prompt(1),
		bash(1, "a", "git add x && git commit -m bad"), result(1, "a", "⧗ --- input ---\nbad\n✖ type may not be empty", true),
		bash(2, "b", "git -C d commit -m 'feat: x'"), result(2, "b", "ok", false),
		bash(3, "c", "go test ./... && git commit -m 'feat: y'"), result(3, "c", "FAIL", true), // tests failed, not the hook
		bash(4, "d", "grep -r 'git commit' ."), result(4, "d", "", false),
	)
	if g := retries(cfg, accepted); g.N["commits"] != 3 || g.N["rejected"] != 1 {
		t.Fatalf("got %+v", g.N)
	}
}

func TestCaptured(t *testing.T) {
	edit := func(f string) call { return call{name: "Edit", file: f} }
	shot := call{name: "Bash", command: "node shots.mjs"}
	obs := captured([]turn{
		{calls: []call{edit("/code/a.svelte"), shot}},
		{calls: []call{shot, edit("/code/a.css")}},    // captured before the last edit
		{calls: []call{edit("/code/a.svelte")}},       // never captured
		{calls: []call{edit("/code/a.go"), shot}},     // not a UI file
		{calls: []call{edit("/tmp/mock.html"), shot}}, // outside the code root
		{calls: []call{edit("/code/a.html"), {name: "Bash", command: "node shots.mjs", failed: true}}},
	}, "/code", regexp.MustCompile(`\.(svelte|css|html)$`), regexp.MustCompile(`shots`))
	var got []bool
	for _, o := range obs {
		got = append(got, o.followed)
	}
	if want := []bool{true, false, false, false}; !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestCaptureEffort(t *testing.T) {
	cfg := writeSession(t,
		prompt(-10), bash(-10, "a", "node shot.mjs"), result(-9, "a", "err", true),
		bash(-9, "b", "node shot.mjs"), result(-9, "b", "ok", false),
		toolUse(-9, "c", "Read", map[string]string{"file_path": "/x/a.png"}), result(-8, "c", "", false),
		prompt(1), bash(1, "d", "node shot.mjs"), result(1, "d", "ok", false),
		toolUse(1, "e", "Read", map[string]string{"file_path": "/x/b.png"}), result(2, "e", "", false),
	)
	g := captureEffort(turns(cfg), regexp.MustCompile(`shot`), accepted, accepted.Add(-baseline))
	want := map[string]int{"secBefore": 120, "secAfter": 60, "nBefore": 1, "nAfter": 1, "failBefore": 1, "failAfter": 0}
	if fmt.Sprint(g.N) != fmt.Sprint(want) || g.Verdict != "few" {
		t.Fatalf("got %+v", g)
	}
}

func TestShipping(t *testing.T) {
	cfg := writeSession(t,
		prompt(1), bash(1, "a", `echo "run gh pr checks after gh pr create"`), // quoted text
		prompt(2), bash(2, "b", "git push -u origin x && gh pr create"), result(2, "b", "", false), bash(3, "c", "git status"), result(3, "c", "", true),
	)
	re := regexp.MustCompile(`(?m)(^|&&|;)\s*gh pr create`)
	g := shipping(cfg, re, accepted, accepted.Add(-baseline))
	if g.N["nAfter"] != 1 || g.N["callsAfter"] != 2 || g.N["failAfter"] != 1 {
		t.Fatalf("got %+v", g.N)
	}
	obs, _ := skillUse(cfg, "ship", re, true, accepted)
	if len(obs) != 1 {
		t.Fatalf("got %+v", obs)
	}
}

func TestModels(t *testing.T) {
	cfg := writeSession(t, prompt(1), bash(1, "a", "ls"))
	subs := filepath.Join(cfg.TranscriptsDir(), "p", "11111111-1111-1111-1111-111111111111", "subagents")
	if err := os.MkdirAll(subs, 0o700); err != nil {
		t.Fatal(err)
	}
	for name, model := range map[string]string{"a": "claude-haiku-5", "b": "claude-sonnet-5"} {
		line := fmt.Sprintf(`{"type":"assistant","timestamp":"%s","message":{"id":"%s","model":"%s","usage":{"output_tokens":50},"content":[]}}`+"\n", stamp(2), name, model)
		if err := os.WriteFile(filepath.Join(subs, "agent-"+name+".jsonl"), []byte(line), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	g := models(cfg, accepted)
	if g.N["cheaper"] != 50 || g.N["total"] != 100 || g.N["costlier"] != 0 || g.N["sessionsBefore"] != 0 {
		t.Fatalf("got %+v", g.N)
	}
}

func TestArms(t *testing.T) {
	cfg := writeSession(t,
		prompt(-5), toolUse(-5, "z", "Edit", map[string]string{"file_path": "/c/a.go"}), // before the log
		prompt(1), toolUse(1, "a", "Edit", map[string]string{"file_path": "/c/a.go"}), bash(1, "b", "go test ./..."),
		prompt(2), toolUse(2, "c", "Write", map[string]string{"file_path": "/h/.claude/plans/p.md"}),
	)
	if err := os.MkdirAll(filepath.Join(cfg.DataDir, "ab"), 0o700); err != nil {
		t.Fatal(err)
	}
	log := fmt.Sprintf(`{"time":"%s","session_id":"11111111-1111-1111-1111-111111111111","arm":"on"}`+"\n", stamp(0))
	if err := os.WriteFile(filepath.Join(cfg.DataDir, "ab", "v.jsonl"), []byte(log), 0o600); err != nil {
		t.Fatal(err)
	}
	r, err := arms(cfg, "v", regexp.MustCompile(`go test`))
	if err != nil {
		t.Fatal(err)
	}
	if r.After != (Count{1, 1}) || r.Before != (Count{}) || r.Gain.N["nWith"] != 2 || r.Gain.Verdict != "few" || !r.Gain.FollowedChance {
		t.Fatalf("got %+v %+v", r, r.Gain)
	}
}

func TestIncludesZero(t *testing.T) {
	med := func(v []int) float64 { return float64(median(v)) }
	low, high := [][]int{{1}, {2}, {3}, {2}, {1}}, [][]int{{90}, {91}, {92}, {93}, {94}}
	if includesZero(low, high, med) {
		t.Error("a clear difference includes zero")
	}
	if !includesZero(low, low, med) {
		t.Error("no difference excludes zero")
	}
}

func TestGainFields(t *testing.T) {
	base := `[{"id":"a","title":"t","accepted":"2026-12-10T00:00:00Z","metric":%s}]`
	for in, ok := range map[string]bool{
		`{"kind":"random-split","unit":"u","match":"x","arms":"verification"}`: true,
		`{"kind":"random-split","unit":"u","match":"x","arms":"../x"}`:         false,
		`{"kind":"commits","unit":"u","gain":"retries"}`:                       true,
		`{"kind":"commits","unit":"u","gain":"models"}`:                        false,
		`{"kind":"skill","unit":"u","skill":"s","gain":"capture"}`:             false,
		`{"kind":"skill","unit":"u","skill":"s","gain":"shipping"}`:            false,
		`{"kind":"skill","unit":"u","skill":"s","files":"x","match":"y"}`:      false,
	} {
		if _, err := parse([]byte(fmt.Sprintf(base, in))); (err == nil) != ok {
			t.Errorf("%s: %v", in, err)
		}
	}
}
