package decisions

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// published returns a directory with decision "a" approved and published.
func published(t *testing.T) string {
	t.Helper()
	cfg, dir := staged(t)
	if _, err := Approve(cfg, dir, "a", "", yes, "", accepted); err != nil {
		t.Fatal(err)
	}
	return dir
}

func writePT(t *testing.T, dir, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, translationsFile), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestVerifyTranslations(t *testing.T) {
	dir := published(t)
	hs, err := Hashes(dir)
	if err != nil || len(hs) != 1 || hs[0].ID != "a" {
		t.Fatalf("hashes %+v, %v", hs, err)
	}
	cases := []struct {
		name, file  string
		wantErr     string
		wantMissing int
	}{
		{"no file", "", "", 0},
		{"fresh", `[{"id":"a","of":"` + hs[0].Of + `","title":"T"}]`, "", 0},
		{"none yet", `[]`, "", 1},
		{"stale", `[{"id":"a","of":"0000000000000000","title":"T"}]`, "a: translates 000000000000", 0},
		{"orphan", `[{"id":"a","of":"` + hs[0].Of + `"},{"id":"gone","of":"x"}]`, "gone: no such decision", 0},
		{"not json", `{`, "decisions.pt.json", 0},
	}
	for _, c := range cases {
		os.Remove(filepath.Join(dir, translationsFile))
		if c.file != "" {
			writePT(t, dir, c.file)
		}
		missing, err := VerifyTranslations(dir)
		if c.wantErr == "" && err != nil {
			t.Errorf("%s: %v", c.name, err)
		}
		if c.wantErr != "" && (err == nil || !strings.Contains(err.Error(), c.wantErr)) {
			t.Errorf("%s: error %v, want %q", c.name, err, c.wantErr)
		}
		if c.wantErr == "" && len(missing) != c.wantMissing {
			t.Errorf("%s: missing %v", c.name, missing)
		}
		// Verify, the CI gate, fails exactly when the translations do.
		if got := Verify(dir); (got != nil) != (c.wantErr != "") {
			t.Errorf("%s: Verify returned %v", c.name, got)
		}
	}
}
