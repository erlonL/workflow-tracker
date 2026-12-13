package analyze

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

// runTimeout bounds one CLI run. Tests shorten it.
var runTimeout = 20 * time.Minute

// Model selects the model and effort level of a CLI run. Empty fields leave
// the CLI default.
type Model struct{ Name, Effort string }

// claudeArgs returns the V2 runner flags (docs/research/mvp-verification.md).
// The prompt goes after "--" because --disallowedTools is variadic.
func claudeArgs(m Model, addDirs []string, prompt string) []string {
	args := []string{"-p",
		"--tools", "Read,Grep,Glob",
		"--disallowedTools", "Bash", "Edit", "Write", "NotebookEdit", "WebFetch", "WebSearch",
		"--strict-mcp-config", "--mcp-config", `{"mcpServers":{}}`,
	}
	for _, d := range addDirs {
		args = append(args, "--add-dir", d)
	}
	if m.Name != "" {
		args = append(args, "--model", m.Name)
	}
	if m.Effort != "" {
		args = append(args, "--effort", m.Effort)
	}
	return append(args, "--permission-mode", "dontAsk", "--no-session-persistence",
		"--output-format", "text", "--", prompt)
}

// RunReadOnly runs the CLI as the analysis does: it can read dir and addDirs
// and change nothing.
func RunReadOnly(m Model, dir string, addDirs []string, prompt string) (string, error) {
	return runClaude(m, dir, addDirs, prompt)
}

// runClaude runs `claude -p` (looked up on PATH) in dir with stdin from
// /dev/null and returns its final message (stdout). It fails on a non-zero
// exit, a timeout, or whitespace-only output.
func runClaude(m Model, dir string, addDirs []string, prompt string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), runTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "claude", claudeArgs(m, addDirs, prompt)...)
	cmd.Dir = dir
	cmd.Stdin = nil // the null device
	// Do not wait forever for children that inherited stdout after a kill.
	cmd.WaitDelay = 5 * time.Second
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return "", fmt.Errorf("claude: timed out after %s", runTimeout)
	}
	if err != nil {
		return "", fmt.Errorf("claude: %w: %s", err, tail(stderr.String()))
	}
	out := stdout.String()
	if strings.TrimSpace(out) == "" {
		return "", errors.New("claude: empty output")
	}
	return out, nil
}

// tail returns the last 500 bytes of s, trimmed.
func tail(s string) string {
	s = strings.TrimSpace(s)
	if len(s) > 500 {
		s = s[len(s)-500:]
	}
	return s
}
