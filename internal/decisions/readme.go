package decisions

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// The README holds a table of decisions between these two comments. The first
// one may name the address of the decisions page, to link each title to it:
// <!-- decisions:start https://example.org/decisions/ -->
var readmeBlock = regexp.MustCompile(`(?s)(<!-- decisions:start(?: +(\S+))? -->\n).*?(<!-- decisions:end -->)`)

// metricsFile is the part of metrics.json the table reads.
type metricsFile struct {
	Measured  string            `json:"measured"`
	Decisions map[string]Result `json:"decisions"`
}

// row is one line of the table: why the decision is listed, and which one.
type row struct {
	slot string
	d    Decision
}

// Readme rewrites the decisions table in the README.md of the repository that
// holds dir. A repository with no README, or no block in it, is left as it is.
func Readme(dir string) error {
	path, text, err := readReadme(dir)
	if err != nil || path == "" {
		return err
	}
	next, err := renderReadme(dir, text)
	if err != nil || next == text {
		return err
	}
	return os.WriteFile(path, []byte(next), 0o644)
}

// readReadme returns the README of the repository that holds dir and its text.
// The path is empty when there is no README with a block.
func readReadme(dir string) (path, text string, err error) {
	root, err := git(dir, "rev-parse", "--show-toplevel")
	if err != nil {
		return "", "", err
	}
	path = filepath.Join(root, "README.md")
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) || err == nil && !readmeBlock.Match(b) {
		return "", "", nil
	}
	if err != nil {
		return "", "", err
	}
	return path, string(b), nil
}

// outsideBlock is the text of a README without the inside of its block.
func outsideBlock(text string) string {
	return strings.TrimSpace(readmeBlock.ReplaceAllString(text, "${1}${3}"))
}

// renderReadme returns text with the block holding the table for dir.
func renderReadme(dir, text string) (string, error) {
	_, list, err := readEntries(dir)
	if err != nil {
		return "", err
	}
	b, err := os.ReadFile(filepath.Join(dir, "metrics.json"))
	if err != nil {
		return "", err
	}
	var m metricsFile
	if err := json.Unmarshal(b, &m); err != nil {
		return "", fmt.Errorf("metrics.json: %w", err)
	}
	loc := readmeBlock.FindStringSubmatchIndex(text)
	if loc == nil {
		return text, nil
	}
	url := ""
	if loc[4] >= 0 {
		url = text[loc[4]:loc[5]]
	}
	return text[:loc[3]] + table(pickRows(list, m.Decisions), m, url) + text[loc[6]:], nil
}

// pickRows fills the slots of the table in order. A decision fills one slot
// only, and a slot that no decision fits is left out.
func pickRows(list []Decision, results map[string]Result) []row {
	rest := slices.Clone(list)
	slices.SortStableFunc(rest, func(a, b Decision) int { return b.Accepted.Compare(a.Accepted) })
	var rows []row
	take := func(slot string, i int) {
		if i >= 0 {
			rows = append(rows, row{slot, rest[i]})
			rest = slices.Delete(rest, i, i+1)
		}
	}
	if len(rest) > 0 {
		take("Latest", 0)
	}
	take("Biggest change", biggestChange(rest, results))
	take("Latest skill", slices.IndexFunc(rest, func(d Decision) bool { return d.Metric.Kind == "skill" }))
	return rows
}

// biggestChange is the index of the decision with the largest drop in tokens,
// time or commands or, when no decision has one, of the most used skill. It is
// -1 when there is neither.
func biggestChange(list []Decision, results map[string]Result) int {
	best, top := -1, 0.0
	for i, d := range list {
		if _, drop := improvement(results[d.ID].Gain); drop > top {
			best, top = i, drop
		}
	}
	if best >= 0 {
		return best
	}
	uses := 0
	for i, d := range list {
		if s := results[d.ID].Skill; s != nil && s.Uses > uses {
			best, uses = i, s.Uses
		}
	}
	return best
}

// improvement words a gain and gives the share by which it dropped. A gain
// with a verdict (too few samples, or could be chance) or with no drop gives 0.
func improvement(g *Gain) (string, float64) {
	if g == nil || g.Verdict != "" {
		return "", 0
	}
	var before, after int
	switch g.Kind {
	case "capture":
		before, after = g.N["secBefore"], g.N["secAfter"]
	case "tokens":
		before, after = g.N["without"], g.N["with"]
	case "shipping":
		before, after = g.N["callsBefore"], g.N["callsAfter"]
	}
	if before <= 0 || after >= before {
		return "", 0
	}
	drop := float64(before-after) / float64(before)
	switch g.Kind {
	case "capture":
		return fmt.Sprintf("First screenshot in %s s, down from %s s", count(after), count(before)), drop
	case "tokens":
		return fmt.Sprintf("%.0f%% fewer tokens per task", drop*100), drop
	}
	return fmt.Sprintf("%s Git commands per pull request, down from %s", count(after), count(before)), drop
}

// resultText says what a decision achieved.
func resultText(d Decision, r Result) string {
	text, _ := improvement(r.Gain)
	switch {
	case d.Metric.Kind == "none" || text == "" && r.After.Total == 0:
		text = "Not measured"
	case text != "":
	default:
		text = fmt.Sprintf("Followed %s of %s times", count(r.After.Followed), count(r.After.Total))
		if r.After.Total < minSample {
			text += ", too few to tell"
		} else if r.Before.Total > 0 {
			before := "before"
			if d.Metric.Kind == "random-split" {
				before = "without the rules"
			}
			text += fmt.Sprintf("; %s of %s %s", count(r.Before.Followed), count(r.Before.Total), before)
		}
	}
	if d.Metric.Kind == "skill" && r.Skill != nil && r.Skill.Uses > 0 {
		times := "once"
		if r.Skill.Uses > 1 {
			times = count(r.Skill.Uses) + " times"
		}
		text += ". Skill used " + times
	}
	return text
}

// count writes a number with a comma between thousands.
func count(n int) string {
	s := strconv.Itoa(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}

// cell keeps a title from breaking the table or the link around it.
var cell = strings.NewReplacer("\n", " ", "|", `\|`, "[", `\[`, "]", `\]`, "<", "&lt;")

func table(rows []row, m metricsFile, url string) string {
	var b strings.Builder
	b.WriteString("| | Decision | Result |\n| --- | --- | --- |\n")
	for _, r := range rows {
		title := cell.Replace(r.d.Title)
		if url != "" {
			title = fmt.Sprintf("[%s](%s#%s)", title, url, r.d.ID)
		}
		fmt.Fprintf(&b, "| %s | %s | %s |\n", r.slot, title, resultText(r.d, m.Decisions[r.d.ID]))
	}
	fmt.Fprintf(&b, "\n<sub>Updated at %s</sub>\n", m.Measured)
	return b.String()
}
