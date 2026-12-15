package decisions

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/erlonL/workflow-tracker/internal/config"
)

var accepted = time.Date(2026, 12, 10, 12, 0, 0, 0, time.Local)

func TestSummarize(t *testing.T) {
	at := func(h int) time.Time { return accepted.Add(time.Duration(h) * time.Hour) }
	r := summarize([]observation{
		{at(-40 * 24), false}, // older than the baseline
		{at(-1), false},
		{at(0), true}, {at(11), false}, // same local day
		{at(13), true}, // next local day
	}, accepted, accepted.Add(-baseline))
	if r.Before != (Count{0, 1}) || r.After != (Count{2, 3}) {
		t.Fatalf("before %v after %v", r.Before, r.After)
	}
	want := []Day{{"2026-12-10", Count{1, 2}}, {"2026-12-11", Count{1, 1}}}
	if fmt.Sprint(r.Days) != fmt.Sprint(want) {
		t.Fatalf("days %v, want %v", r.Days, want)
	}
}

func TestEffectiveStartsMeasuring(t *testing.T) {
	d := Decision{Accepted: accepted}
	if !d.start().Equal(accepted) {
		t.Fatalf("start %v, want accepted", d.start())
	}
	eff := accepted.Add(20 * time.Hour)
	d.Effective = &eff
	if !d.start().Equal(eff) {
		t.Fatalf("start %v, want effective", d.start())
	}
	// A chance between acceptance and effect is before, not after.
	r := summarize([]observation{{accepted.Add(time.Hour), false}, {eff, true}}, d.start(), d.start().Add(-baseline))
	if r.Before != (Count{0, 1}) || r.After != (Count{1, 1}) {
		t.Fatalf("before %v after %v", r.Before, r.After)
	}
	if _, err := parse([]byte(`[{"id":"a","title":"t","accepted":"2026-12-10T00:00:00Z","effective":"2026-12-11T00:00:00Z","metric":{"kind":"none","note":"n"}}]`)); err != nil {
		t.Fatal(err)
	}
}

func TestCompareMinimum(t *testing.T) {
	var s []sample
	for i := 1; i <= minSample; i++ {
		s = append(s, sample{accepted.Add(-time.Hour), i * 100}, sample{accepted, i * 10})
	}
	got := compare(s, accepted, accepted.Add(-baseline))
	if got.Before == nil || *got.Before != 300 || *got.After != 30 {
		t.Fatalf("got %+v", got)
	}
	got = compare(s[1:], accepted, accepted.Add(-baseline))
	if got.Before != nil || got.After != nil || got.NBefore != minSample-1 {
		t.Fatalf("too few samples: got %+v", got)
	}
}

func TestCommitFollows(t *testing.T) {
	for _, c := range []struct {
		subject, co string
		want        bool
	}{
		{"feat(ui): add page", "", true},
		{"fix!: break it", "Someone <a@b.c>", true},
		{"reinit project", "", false},
		{"feat: x", "Claude Sonnet <noreply@anthropic.com>", false},
		{"feat: " + strings.Repeat("x", 67), "", false},
	} {
		if got := commitFollows(c.subject, c.co); got != c.want {
			t.Errorf("%q %q: got %v", c.subject, c.co, got)
		}
	}
}

func writeSession(t *testing.T, lines ...string) config.Config {
	t.Helper()
	cfg := config.Config{DataDir: t.TempDir(), CodeRoot: t.TempDir()}
	dir := filepath.Join(cfg.TranscriptsDir(), "p")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(dir, "11111111-1111-1111-1111-111111111111.jsonl")
	if err := os.WriteFile(p, []byte(strings.Join(lines, "\n")+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return cfg
}

func stamp(min int) string {
	return accepted.Add(time.Duration(min) * time.Minute).UTC().Format(time.RFC3339)
}

func prompt(min int) string {
	return fmt.Sprintf(`{"type":"user","sessionId":"s","timestamp":"%s","message":{"content":"do it"}}`, stamp(min))
}

func reply(min int, id, skill, cmd string) string {
	return fmt.Sprintf(`{"type":"assistant","sessionId":"s","timestamp":"%s","attributionSkill":"%s","message":{"id":"%s","usage":{"input_tokens":1,"cache_creation_input_tokens":10,"cache_read_input_tokens":999,"output_tokens":100},"content":[{"type":"tool_use","name":"Bash","id":"t","input":{"command":"%s"}}]}}`,
		stamp(min), skill, id, cmd)
}

func TestSkillUse(t *testing.T) {
	cfg := writeSession(t,
		prompt(-60), reply(-60, "m1", "", "git push"),
		prompt(1), reply(1, "m2", "ship", "git push"), reply(1, "m2", "ship", "ls"), // one reply, two records
		prompt(2), reply(2, "m3", "", "git push"),
		prompt(3), reply(3, "m4", "", "ls"), // no match
	)
	obs, samples, use := skillUse(cfg, "ship", regexp.MustCompile(`git push`), accepted)
	if *use != (SkillUse{1, 111}) {
		t.Errorf("use %+v", *use)
	}
	if len(samples) != 3 || samples[1].tokens != 111 {
		t.Errorf("samples %+v", samples)
	}
	r := summarize(obs, accepted, accepted.Add(-baseline))
	if r.Before != (Count{0, 1}) || r.After != (Count{1, 2}) {
		t.Errorf("before %v after %v", r.Before, r.After)
	}
	if obs, _, _ := skillUse(cfg, "ship", nil, accepted); len(obs) != 1 || !obs[0].followed {
		t.Errorf("no pattern: %+v", obs)
	}
}

func TestSubagents(t *testing.T) {
	call := func(in string) string {
		return fmt.Sprintf(`{"type":"assistant","sessionId":"s","timestamp":"%s","message":{"id":"x","content":[{"type":"tool_use","name":"Agent","id":"t","input":%s}]}}`, stamp(1), in)
	}
	obs, _ := subagents(writeSession(t, call(`{"model":"haiku"}`), call(`{}`), call(`{"subagent_type":"Explore"}`)))
	if len(obs) != 2 || !obs[0].followed || obs[1].followed {
		t.Fatalf("got %+v", obs)
	}
}

func TestOrcaHooks(t *testing.T) {
	hook := fmt.Sprintf(`{"type":"attachment","timestamp":"%s","attachment":{"type":"hook_success","command":"~/.orca/x"}}`, stamp(-90))
	obs, err := orcaHooks(writeSession(t, prompt(-90), hook, prompt(90)))
	if err != nil || len(obs) != 2 || obs[0].followed || !obs[1].followed {
		t.Fatalf("got %+v, %v", obs, err)
	}
}

func TestParseRejects(t *testing.T) {
	for _, in := range []string{
		`[{"id":"a","title":"t"}]`,
		`[{"id":"a","title":"mail me at someone@example.com","accepted":"2026-12-10T00:00:00Z"}]`,
	} {
		if _, err := parse([]byte(in)); err == nil {
			t.Errorf("accepted %s", in)
		}
	}
}

func TestCommands(t *testing.T) {
	cfg := writeSession(t, prompt(1), reply(1, "a", "", "git add x.go"), reply(2, "b", "", "git add -A"), reply(3, "c", "", "ls"))
	obs := commands(cfg, regexp.MustCompile(`git add`), regexp.MustCompile(`git add (-A|\.)`))
	if len(obs) != 2 || !obs[0].followed || obs[1].followed {
		t.Fatalf("got %+v", obs)
	}
}

const entry = `{"id":"%s","title":"T","problem":"%s","where":"w","decision":"d","metric":{"kind":"none","note":"n"}}`

func acceptSetup(t *testing.T) (config.Config, string) {
	t.Helper()
	cfg := config.Config{DataDir: t.TempDir()}
	run := filepath.Join(cfg.ReportsDir(), "20261211T000000Z")
	if err := os.MkdirAll(filepath.Join(run, "bundle", "secretapp"), 0o700); err != nil {
		t.Fatal(err)
	}
	report := "## Suggestions\n\n### 1. First\nbody one\n\n### 2. Second\nbody two\n\n## Gaps\nnone\n"
	if err := os.WriteFile(filepath.Join(run, "report.md"), []byte(report), 0o600); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "decisions.json"), []byte("[]"), 0o600); err != nil {
		t.Fatal(err)
	}
	return cfg, dir
}

func TestDraftNote(t *testing.T) {
	cfg, dir := acceptSetup(t)
	var got string
	agent := func(_ []string, p string) (string, error) {
		got = p
		return fmt.Sprintf(entry, "a", "x"), nil
	}
	if _, _, err := Draft(cfg, dir, "", 2, "drop the open items", agent, false, accepted); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "<author-change>\ndrop the open items\n</author-change>") {
		t.Errorf("the note is not in the prompt:\n%s", got)
	}
	if strings.Contains(noteBlock("  "), "author-change") {
		t.Error("a blank note added a section")
	}
}

func TestDraft(t *testing.T) {
	cfg, dir := acceptSetup(t)
	var prompts []string
	replies := []string{
		fmt.Sprintf(entry, "a", "SecretApp broke"), // rejected: names a private project
		"Here it is:\n```json\n" + fmt.Sprintf(entry, "a", "x <- y & z") + "\n```",
	}
	agent := func(_ []string, p string) (string, error) {
		prompts = append(prompts, p)
		return replies[len(prompts)-1], nil
	}
	d, hash, err := Draft(cfg, dir, "", 2, "", agent, false, accepted)
	if err != nil {
		t.Fatal(err)
	}
	if d.Source != "20261211T000000Z#2" || hash != Hash(d) {
		t.Errorf("got %+v, %s", d, hash)
	}
	if !strings.Contains(prompts[0], "body two") || strings.Contains(prompts[0], "body one") || strings.Contains(prompts[0], "Gaps") {
		t.Errorf("prompt has the wrong suggestion")
	}
	if len(prompts) != 2 || !strings.Contains(prompts[1], "private project") {
		t.Errorf("no retry with the reason")
	}
	// H8: accept stages the draft and leaves the published file alone.
	if b, _ := os.ReadFile(filepath.Join(dir, "decisions.json")); string(b) != "[]" {
		t.Errorf("decisions.json changed: %s", b)
	}
	if got, h, err := Show(cfg, "a"); err != nil || h != hash || !strings.Contains(got.Problem, "x <- y & z") {
		t.Errorf("show: %+v, %s, %v", got, h, err)
	}
	if sts, _ := List(cfg); len(sts) != 1 || sts[0].State != AwaitingApproval || sts[0].ID != "a" {
		t.Errorf("states %+v", sts)
	}
	if _, _, err := Draft(cfg, dir, "", 2, "", agent, false, accepted); err == nil {
		t.Error("drafted a staged suggestion twice")
	}
	if _, _, err := Draft(cfg, dir, "", 9, "", agent, false, accepted); err == nil {
		t.Error("drafted a missing suggestion")
	}
}

func TestDraftGivesUp(t *testing.T) {
	cfg, dir := acceptSetup(t)
	agent := func([]string, string) (string, error) { return "no", nil }
	if _, _, err := Draft(cfg, dir, "", 1, "", agent, false, accepted); err == nil {
		t.Fatal("want an error")
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "decisions.json")); string(b) != "[]" {
		t.Errorf("file changed: %s", b)
	}
	sts, _ := List(cfg)
	if len(sts) != 1 || sts[0].State != Closed || sts[0].Reason != ReasonDraftFailed {
		t.Fatalf("states %+v", sts)
	}
	good := func([]string, string) (string, error) { return fmt.Sprintf(entry, "b", "p"), nil }
	if _, _, err := Draft(cfg, dir, "", 1, "", good, false, accepted); err != nil {
		t.Errorf("a failed draft cannot be redone: %v", err)
	}
}
