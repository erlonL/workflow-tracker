package analyze

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/erlonL/workflow-tracker/internal/config"
	"github.com/erlonL/workflow-tracker/internal/redact"
)

// maxDescription is the longest skill description the inventory keeps.
const maxDescription = 200

// settingsFile lists the only fields of a Claude settings file that the
// inventory reads. Decoding into this type leaves every other key, such as
// environment values, unread.
type settingsFile struct {
	Hooks map[string][]struct {
		Matcher string `json:"matcher"`
		Hooks   []struct {
			Command string `json:"command"`
		} `json:"hooks"`
	} `json:"hooks"`
	Permissions struct {
		Allow []string `json:"allow"`
		Deny  []string `json:"deny"`
	} `json:"permissions"`
}

// inventory lists what the author already has (spec 005): skills, instruction
// files, hooks, permission rules, commands and agents, for the user and for
// each project directory. The merge and workflow steps use it to tell a gap
// from something that exists. It reads only the fields named above and passes
// the text through redaction.
func inventory(cfg config.Config, projects []string) string {
	user := filepath.Join(cfg.Home, ".claude")
	type scope struct{ label, root, claude string }
	scopes := []scope{{"user", cfg.Home, user}}
	for _, p := range projects {
		dir := filepath.Join(cfg.CodeRoot, p)
		if isDir(dir) {
			scopes = append(scopes, scope{p, dir, filepath.Join(dir, ".claude")})
		}
	}

	var skills, files, hooks, perms, named []string
	for _, sc := range scopes {
		skills = append(skills, skillLines(sc.label, filepath.Join(sc.claude, "skills"))...)
		for _, name := range []string{"CLAUDE.md", "AGENTS.md"} {
			for _, p := range []string{filepath.Join(sc.root, name), filepath.Join(sc.claude, name)} {
				if sc.label == "user" && p == filepath.Join(sc.root, name) {
					continue // the home directory is not a project root
				}
				if fi, err := os.Stat(p); err == nil && !fi.IsDir() {
					files = append(files, fmt.Sprintf("- %s: %s", sc.label, p))
				}
			}
		}
		for _, f := range []string{"settings.json", "settings.local.json"} {
			h, p := settingsLines(sc.label, filepath.Join(sc.claude, f))
			hooks, perms = append(hooks, h...), append(perms, p...)
		}
		for _, kind := range []string{"commands", "agents"} {
			for _, n := range mdNames(filepath.Join(sc.claude, kind)) {
				named = append(named, fmt.Sprintf("- %s %s: %s", sc.label, strings.TrimSuffix(kind, "s"), n))
			}
		}
	}

	var sb strings.Builder
	sb.WriteString("# Inventory\n\nWhat the author already has. Read the instruction files for their content.\n")
	section := func(title string, lines []string) {
		fmt.Fprintf(&sb, "\n## %s\n\n", title)
		if len(lines) == 0 {
			sb.WriteString("- none\n")
			return
		}
		sb.WriteString(strings.Join(lines, "\n") + "\n")
	}
	section("Skills", skills)
	section("Instruction files", files)
	section("Hooks", hooks)
	section("Permission rules", perms)
	section("Commands and agents", named)
	return sb.String()
}

// skillLines returns one line per skill directory under dir that has a
// SKILL.md, with the name and the first line of the description.
func skillLines(scope, dir string) []string {
	ents, _ := os.ReadDir(dir)
	var out []string
	for _, e := range ents {
		data, err := os.ReadFile(filepath.Join(dir, e.Name(), "SKILL.md"))
		if err != nil {
			continue
		}
		name, desc := e.Name(), ""
		if fm, ok := frontmatter(string(data)); ok {
			if v := fm["name"]; v != "" {
				name = v
			}
			desc = fm["description"]
		}
		if len(desc) > maxDescription {
			desc = desc[:maxDescription] + "..."
		}
		out = append(out, fmt.Sprintf("- %s skill %s: %s", scope, redact.Text(name), redact.Text(desc)))
	}
	sort.Strings(out)
	return out
}

// frontmatter returns the top-level `key: value` lines between the opening
// and closing `---` of a Markdown file.
func frontmatter(s string) (map[string]string, bool) {
	rest, ok := strings.CutPrefix(s, "---\n")
	if !ok {
		return nil, false
	}
	block, _, ok := strings.Cut(rest, "\n---")
	if !ok {
		return nil, false
	}
	out := map[string]string{}
	for _, line := range strings.Split(block, "\n") {
		k, v, ok := strings.Cut(line, ":")
		if !ok || strings.HasPrefix(line, " ") {
			continue
		}
		out[strings.TrimSpace(k)] = strings.Trim(strings.TrimSpace(v), `"'`)
	}
	return out, true
}

// settingsLines returns the hook and permission lines of one settings file.
// A missing or unreadable file gives none.
func settingsLines(scope, path string) (hooks, perms []string) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, nil
	}
	var s settingsFile
	if json.Unmarshal(data, &s) != nil {
		return nil, nil
	}
	events := make([]string, 0, len(s.Hooks))
	for ev := range s.Hooks {
		events = append(events, ev)
	}
	sort.Strings(events)
	for _, ev := range events {
		for _, g := range s.Hooks[ev] {
			matcher := g.Matcher
			if matcher == "" {
				matcher = "*"
			}
			for _, h := range g.Hooks {
				hooks = append(hooks, fmt.Sprintf("- %s %s %s: %s", scope, ev, redact.Text(matcher), commandName(h.Command)))
			}
		}
	}
	for _, kind := range []struct {
		name  string
		rules []string
	}{{"allow", s.Permissions.Allow}, {"deny", s.Permissions.Deny}} {
		for _, r := range kind.rules {
			perms = append(perms, fmt.Sprintf("- %s %s: %s", scope, kind.name, redact.Text(r)))
		}
	}
	return hooks, perms
}

// commandName returns the program or script a hook command runs, without its
// arguments and without the directory.
func commandName(cmd string) string {
	f := strings.Fields(cmd)
	if len(f) == 0 {
		return ""
	}
	return redact.Text(filepath.Base(f[0]))
}

// mdNames returns the names of the .md files in dir without the extension.
func mdNames(dir string) []string {
	ents, _ := os.ReadDir(dir)
	var out []string
	for _, e := range ents {
		if n, ok := strings.CutSuffix(e.Name(), ".md"); ok && !e.IsDir() {
			out = append(out, n)
		}
	}
	sort.Strings(out)
	return out
}
