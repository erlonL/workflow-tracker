package analyze

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/erlonL/workflow-tracker/internal/config"
)

func put(t *testing.T, path, s string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(s), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestInventory(t *testing.T) {
	home := t.TempDir()
	code := filepath.Join(home, "Code")
	put(t, filepath.Join(home, ".claude", "skills", "deploy", "SKILL.md"),
		"---\nname: deploy\ndescription: Deploys the worker\n---\nbody that is not listed\n")
	put(t, filepath.Join(home, ".claude", "skills", "notaskill", "README.md"), "x")
	put(t, filepath.Join(home, ".claude", "CLAUDE.md"), "rules")
	put(t, filepath.Join(home, ".claude", "commands", "ship.md"), "x")
	put(t, filepath.Join(home, ".claude", "settings.json"), `{
  "env": {"API_TOKEN": "supersecretvalue123"},
  "model": "opus",
  "hooks": {"PreToolUse": [{"matcher": "Bash", "hooks": [{"type": "command", "command": "$HOME/.claude/hooks/check-commit.sh --flag"}]}]},
  "permissions": {"allow": ["Bash(go test:*)"], "deny": ["Bash(rm -rf:*)"]}
}`)
	put(t, filepath.Join(code, "app", "CLAUDE.md"), "project rules")
	put(t, filepath.Join(code, "app", ".claude", "skills", "release", "SKILL.md"),
		"---\nname: release\ndescription: Cuts a release\n---\n")
	put(t, filepath.Join(code, "app", ".claude", "agents", "reviewer.md"), "x")

	got := inventory(config.Config{Home: home, CodeRoot: code}, []string{"app", "missing"})

	for _, want := range []string{
		"- user skill deploy: Deploys the worker",
		"- app skill release: Cuts a release",
		"- user: " + filepath.Join(home, ".claude", "CLAUDE.md"),
		"- app: " + filepath.Join(code, "app", "CLAUDE.md"),
		"- user PreToolUse Bash: check-commit.sh",
		"- user allow: Bash(go test:*)",
		"- user deny: Bash(rm -rf:*)",
		"- user command: ship",
		"- app agent: reviewer",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
	for _, bad := range []string{"supersecretvalue123", "API_TOKEN", "body that is not listed", "notaskill", "--flag", "missing"} {
		if strings.Contains(got, bad) {
			t.Errorf("%q must not appear in:\n%s", bad, got)
		}
	}
}

func TestInventoryEmpty(t *testing.T) {
	got := inventory(config.Config{Home: t.TempDir(), CodeRoot: t.TempDir()}, nil)
	if strings.Count(got, "- none") != 5 {
		t.Errorf("want five empty sections, got:\n%s", got)
	}
}
