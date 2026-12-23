package decisions

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

const (
	tableStart = "<!-- decisions:start https://example.invalid/d/ -->\n"
	tableEnd   = "<!-- decisions:end -->"
)

func TestPickRows(t *testing.T) {
	at := func(day int) time.Time { return time.Date(2026, 1, day, 0, 0, 0, 0, time.UTC) }
	list := []Decision{
		{ID: "old-skill", Accepted: at(1), Metric: Metric{Kind: "skill"}},
		{ID: "faster", Accepted: at(2), Metric: Metric{Kind: "skill"}},
		{ID: "newest", Accepted: at(3), Metric: Metric{Kind: "none"}},
	}
	faster := &Gain{Kind: "capture", N: map[string]int{"secBefore": 40, "secAfter": 10}}
	unsure := &Gain{Kind: "shipping", N: map[string]int{"callsBefore": 9, "callsAfter": 1}, Verdict: "few"}
	for name, tc := range map[string]struct {
		list    []Decision
		results map[string]Result
		want    []string
	}{
		"one of each": {list, map[string]Result{"faster": {Gain: faster}, "old-skill": {Gain: unsure}},
			[]string{"Latest newest", "Biggest change faster", "Latest skill old-skill"}},
		"no drop takes the most used skill": {list, map[string]Result{
			"old-skill": {Skill: &SkillUse{Uses: 5}}, "faster": {Skill: &SkillUse{Uses: 2}}},
			[]string{"Latest newest", "Biggest change old-skill", "Latest skill faster"}},
		"empty slots are left out": {list[2:], nil, []string{"Latest newest"}},
		"no decisions":             {nil, nil, nil},
	} {
		var got []string
		for _, r := range pickRows(tc.list, tc.results) {
			got = append(got, r.slot+" "+r.d.ID)
		}
		if !slices.Equal(got, tc.want) {
			t.Errorf("%s: %q, want %q", name, got, tc.want)
		}
	}
}

func TestResultText(t *testing.T) {
	skill := Metric{Kind: "skill"}
	for want, tc := range map[string]struct {
		m Metric
		r Result
	}{
		"Not measured": {Metric{Kind: "none"}, Result{}},
		"Followed 143 of 143 times; 9 of 1,077 before":        {Metric{Kind: "commits"}, Result{Before: Count{9, 1077}, After: Count{143, 143}}},
		"Followed 39 of 53 times; 27 of 48 without the rules": {Metric{Kind: "random-split"}, Result{Before: Count{27, 48}, After: Count{39, 53}}},
		"Followed 1 of 3 times, too few to tell. Skill used once": {skill,
			Result{Before: Count{0, 19}, After: Count{1, 3}, Skill: &SkillUse{Uses: 1}}},
		"First screenshot in 18 s, down from 48 s. Skill used 20 times": {skill, Result{
			Gain: &Gain{Kind: "capture", N: map[string]int{"secBefore": 48, "secAfter": 18}}, Skill: &SkillUse{Uses: 20}}},
		"25% fewer tokens per task": {Metric{Kind: "random-split"},
			Result{Gain: &Gain{Kind: "tokens", N: map[string]int{"without": 400, "with": 300}}}},
	} {
		if got := resultText(Decision{Metric: tc.m}, tc.r); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}

// readmeRepo adds a committed and pushed README with a table block to
// publishRepo, and the files the table is made from.
func readmeRepo(t *testing.T, readme string) (repo, origin, dir string) {
	t.Helper()
	_, repo, origin = publishRepo(t)
	dir = filepath.Join(repo, "site")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(dir, "decisions.json"),
		`[{"id":"a","title":"Use a | b","accepted":"2026-01-01T00:00:00Z","metric":{"kind":"none","note":"n"},"updates":[]}]`)
	write(t, filepath.Join(dir, "metrics.json"), `{"measured":"2026-01-02","decisions":{}}`)
	write(t, filepath.Join(repo, "README.md"), readme)
	run(t, repo, "add", "README.md", "site")
	run(t, repo, "commit", "--quiet", "-m", "docs: readme")
	run(t, repo, "push", "--quiet", "origin", "main")
	write(t, filepath.Join(dir, "metrics.json"), `{"measured":"2026-01-03","decisions":{}}`)
	return repo, origin, dir
}

func TestPublishReadme(t *testing.T) {
	repo, origin, dir := readmeRepo(t, "# T\n\n"+tableStart+"old\n"+tableEnd+"\n\nafter\n")

	publish(t, dir)

	got := run(t, origin, "show", "main:README.md")
	want := "# T\n\n" + tableStart + "| | Decision | Result |\n| --- | --- | --- |\n" +
		`| Latest | [Use a \| b](https://example.invalid/d/#a) | Not measured |` + "\n\n" +
		"<sub>Updated at 2026-01-03</sub>\n" + tableEnd + "\n\nafter"
	if got != want {
		t.Errorf("README:\n%s\nwant:\n%s", got, want)
	}
	if s := run(t, repo, "status", "--porcelain"); s != "" {
		t.Errorf("left uncommitted: %q", s)
	}
}

func TestPublishKeepsReadmeEdits(t *testing.T) {
	block := tableStart + "old\n" + tableEnd + "\n"
	repo, origin, dir := readmeRepo(t, "# T\n\n"+block)
	edited := "# Draft\n\n" + block
	write(t, filepath.Join(repo, "README.md"), edited)

	if out := publish(t, dir); !strings.Contains(out, "outside the table") {
		t.Errorf("output %q does not say why", out)
	}

	if got := run(t, origin, "show", "--name-only", "--format=", "main"); got != "site/metrics.json" {
		t.Errorf("pushed files: %q", got)
	}
	if b, err := os.ReadFile(filepath.Join(repo, "README.md")); err != nil || string(b) != edited {
		t.Errorf("README changed: %q %v", b, err)
	}
}

func TestReadmeWithoutBlock(t *testing.T) {
	repo, _, dir := readmeRepo(t, "# T\n")
	if err := Readme(dir); err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(filepath.Join(repo, "README.md")); err != nil || string(b) != "# T\n" {
		t.Errorf("README changed: %q %v", b, err)
	}
}
