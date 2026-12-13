package decisions

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/erlonL/workflow-tracker/internal/config"
)

//go:embed accept.md
var acceptPrompt string

// Agent runs a read-only agent that may read dirs and returns its reply.
type Agent func(dirs []string, prompt string) (string, error)

// publicProjects may be named on the page.
var publicProjects = map[string]bool{"workflow-tracker": true, "unassigned": true}

// Accept has the agent write an entry for suggestion n of a report (the
// newest if report is empty) and appends it to dir/decisions.json.
func Accept(cfg config.Config, dir, report string, n int, agent Agent, now time.Time) (Decision, error) {
	path := filepath.Join(dir, "decisions.json")
	b, err := os.ReadFile(path)
	if err != nil {
		return Decision{}, err
	}
	list, err := parse(b)
	if err != nil {
		return Decision{}, err
	}
	if report == "" {
		if report, err = newestReport(cfg.ReportsDir()); err != nil {
			return Decision{}, err
		}
	}
	source := report + "#" + strconv.Itoa(n)
	for _, d := range list {
		if d.Source == source {
			return Decision{}, fmt.Errorf("suggestion %d is already accepted as %q", n, d.ID)
		}
	}
	reportDir := filepath.Join(cfg.ReportsDir(), report)
	text, err := os.ReadFile(filepath.Join(reportDir, "report.md"))
	if err != nil {
		return Decision{}, err
	}
	sug, err := suggestion(string(text), n)
	if err != nil {
		return Decision{}, err
	}
	private := privateNames(reportDir)
	prompt := strings.NewReplacer("{{suggestion}}", sug, "{{report}}", reportDir,
		"{{private}}", strings.Join(private, ", ")).Replace(acceptPrompt)

	var d Decision
	ask := prompt
	for try := 0; ; try++ {
		out, err := agent([]string{reportDir}, ask)
		if err != nil {
			return Decision{}, err
		}
		d, err = readEntry(out, list, private)
		if err == nil {
			break
		}
		if try == 1 {
			return Decision{}, fmt.Errorf("the agent's entry is not valid: %w", err)
		}
		ask = prompt + "\nYour last reply was rejected: " + err.Error() + "\nIt was:\n" + out
	}
	d.Accepted, d.Source, d.Updates = now.Truncate(time.Second), source, []Update{}

	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(append(list, d)); err != nil {
		return Decision{}, err
	}
	return d, os.WriteFile(path, buf.Bytes(), 0o644)
}

// newestReport returns the ID of the newest run that has a report.
func newestReport(dir string) (string, error) {
	paths, _ := filepath.Glob(filepath.Join(dir, "*", "report.md")) // sorted; IDs are timestamps
	if len(paths) == 0 {
		return "", errors.New("no report found")
	}
	return filepath.Base(filepath.Dir(paths[len(paths)-1])), nil
}

var heading = regexp.MustCompile(`(?m)^#{2,3} .*$`)

// suggestion returns the "### n. " section of a report.
func suggestion(report string, n int) (string, error) {
	prefix := fmt.Sprintf("### %d. ", n)
	locs := heading.FindAllStringIndex(report, -1)
	for i, l := range locs {
		if !strings.HasPrefix(report[l[0]:], prefix) {
			continue
		}
		end := len(report)
		if i+1 < len(locs) {
			end = locs[i+1][0]
		}
		return strings.TrimSpace(report[l[0]:end]), nil
	}
	return "", fmt.Errorf("the report has no suggestion %d", n)
}

// privateNames returns the projects of a report that the page must not name.
func privateNames(reportDir string) []string {
	var out []string
	entries, _ := os.ReadDir(filepath.Join(reportDir, "bundle"))
	for _, e := range entries {
		if e.Type()&fs.ModeDir != 0 && !publicProjects[e.Name()] {
			out = append(out, e.Name())
		}
	}
	return out
}

var idRe = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// readEntry reads and checks the agent's reply.
func readEntry(out string, list []Decision, private []string) (Decision, error) {
	i, j := strings.Index(out, "{"), strings.LastIndex(out, "}")
	if i < 0 || j < i {
		return Decision{}, errors.New("no JSON object")
	}
	var d Decision
	dec := json.NewDecoder(strings.NewReader(out[i : j+1]))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&d); err != nil {
		return Decision{}, err
	}
	if !idRe.MatchString(d.ID) {
		return Decision{}, fmt.Errorf("id %q is not kebab-case", d.ID)
	}
	if d.Problem == "" || d.Where == "" || d.Decision == "" {
		return Decision{}, errors.New("problem, where and decision are required")
	}
	if d.Metric.Kind == "commits" {
		return Decision{}, errors.New(`metric "commits" is reserved`)
	}
	d.Accepted = time.Now()
	for _, o := range list {
		if o.ID == d.ID {
			return Decision{}, fmt.Errorf("id %q is taken", d.ID)
		}
	}
	if err := check(d); err != nil {
		return Decision{}, err
	}
	// The metric is published too, so check the whole entry.
	all, _ := json.Marshal(d)
	for _, p := range private {
		if strings.Contains(strings.ToLower(string(all)), strings.ToLower(p)) {
			return Decision{}, fmt.Errorf("the entry names a private project: %s", p)
		}
	}
	return d, nil
}
