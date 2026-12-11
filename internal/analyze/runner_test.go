package analyze

import (
	"strings"
	"testing"
)

func TestClaudeArgsModel(t *testing.T) {
	got := strings.Join(claudeArgs(Model{Name: "haiku", Effort: "high"}, nil, "p"), " ")
	if !strings.Contains(got, "--model haiku --effort high") {
		t.Errorf("args = %s", got)
	}
	if got := strings.Join(claudeArgs(Model{}, nil, "p"), " "); strings.Contains(got, "--model") || strings.Contains(got, "--effort") {
		t.Errorf("empty Model added flags: %s", got)
	}
}
