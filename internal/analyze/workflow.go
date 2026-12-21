package analyze

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

//go:embed prompts/workflow.md
var workflowPrompt string

// earlierRuns is how many earlier runs the workflow step reads (spec 005).
const earlierRuns = 4

// profilePath is the author's profile, outside the repository.
func (r *run) profilePath() string { return filepath.Join(r.cfg.DataDir, "profile.md") }

// earlierReports returns the report.md and workflow.md files of the last
// earlierRuns runs with status ok or partial before this one, oldest first.
func (r *run) earlierReports() []string {
	paths, _ := filepath.Glob(filepath.Join(r.cfg.ReportsDir(), "*", "run.json"))
	sort.Strings(paths)
	var dirs []string
	for _, p := range paths {
		d := filepath.Dir(p)
		if d >= r.dir {
			continue
		}
		b, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		var rec runRecord
		if json.Unmarshal(b, &rec) != nil || (rec.Status != StatusOK && rec.Status != StatusPartial) {
			continue
		}
		dirs = append(dirs, d)
	}
	if len(dirs) > earlierRuns {
		dirs = dirs[len(dirs)-earlierRuns:]
	}
	var files []string
	for _, d := range dirs {
		for _, name := range []string{"report.md", "workflow.md"} {
			if p := filepath.Join(d, name); fileExists(p) {
				files = append(files, p)
			}
		}
	}
	return files
}

func fileExists(p string) bool {
	fi, err := os.Stat(p)
	return err == nil && !fi.IsDir()
}

// profileNote returns the sentence that tells the step whether the profile
// exists, and records a missing one in gaps.md.
func (r *run) profileNote(bundleDir string) string {
	if fi, err := os.Stat(r.profilePath()); err == nil && !fi.IsDir() {
		return ""
	}
	_ = appendFile(filepath.Join(bundleDir, "gaps.md"), "\n## Profile\n\n- not found: "+r.profilePath()+"\n")
	return "The file does not exist. Say so at the top of the output, and tie nothing to goals."
}

// workflow runs the workflow step (spec 005) and returns workflow.md. It reads
// nothing the merge writes, so a failure of either step leaves the other
// usable.
func (r *run) workflow(bundleDir string, ids map[string]bool, note string) (string, error) {
	earlier := "none."
	files := r.earlierReports()
	addDirs := []string{bundleDir, r.cfg.RetrosDir(), filepath.Dir(r.profilePath())}
	if len(files) > 0 {
		earlier = "read these, oldest first:\n- " + strings.Join(files, "\n- ")
		addDirs = append(addDirs, r.cfg.ReportsDir())
	}
	prompt := strings.NewReplacer("{{profile}}", r.profilePath(), "{{profile_note}}", note,
		"{{bundle}}", bundleDir, "{{retros}}", r.cfg.RetrosDir(), "{{earlier}}", earlier).Replace(workflowPrompt)
	out, err := r.exec("workflow", r.synth, addDirs, prompt)
	if err != nil {
		return "", err
	}
	var sb strings.Builder
	sb.WriteString(strings.TrimRight(out, "\n") + "\n")
	if miss := unmatched(out, ids); len(miss) > 0 {
		sb.WriteString("\n## Unmatched citations\n\n")
		for _, id := range miss {
			fmt.Fprintf(&sb, "- %s\n", id)
		}
	}
	return sb.String(), nil
}
