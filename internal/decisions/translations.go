package decisions

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// translationsFile holds the Portuguese texts of the published decisions. It
// sits beside decisions.json so the approved entries and their hashes stay as
// they are.
const translationsFile = "decisions.pt.json"

// Translation is an entry of decisions.pt.json. Of is the Hash of the English
// entry it translates, so a changed English text is noticed.
type Translation struct {
	ID string `json:"id"`
	Of string `json:"of"`
}

// Hashes returns every entry of decisions.json, in file order, with its hash
// in Of: what the "of" field of its translation must hold.
func Hashes(dir string) ([]Translation, error) {
	_, list, err := readEntries(dir)
	if err != nil {
		return nil, err
	}
	out := make([]Translation, len(list))
	for i, d := range list {
		out[i] = Translation{d.ID, Hash(d)}
	}
	return out, nil
}

// VerifyTranslations fails if decisions.pt.json translates an entry that no
// longer exists, or an English text that has since changed. A decision with no
// translation yet is returned in missing and does not fail: the Portuguese
// page shows it in English. A directory without the file has nothing to check.
func VerifyTranslations(dir string) (missing []string, err error) {
	b, err := os.ReadFile(filepath.Join(dir, translationsFile))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var tr []Translation
	if err := json.Unmarshal(b, &tr); err != nil {
		return nil, fmt.Errorf("%s: %w", translationsFile, err)
	}
	current, err := Hashes(dir)
	if err != nil {
		return nil, err
	}
	want := map[string]string{}
	for _, c := range current {
		want[c.ID] = c.Of
	}
	have := map[string]bool{}
	var bad []string
	for _, t := range tr {
		have[t.ID] = true
		switch h, ok := want[t.ID]; {
		case !ok:
			bad = append(bad, fmt.Sprintf("%s: no such decision", t.ID))
		case t.Of != h:
			bad = append(bad, fmt.Sprintf("%s: translates %.12s, the text is now %.12s", t.ID, t.Of, h))
		}
	}
	for _, c := range current {
		if !have[c.ID] {
			missing = append(missing, c.ID)
		}
	}
	if len(bad) > 0 {
		return missing, fmt.Errorf("%s is out of date:\n  %s", translationsFile, strings.Join(bad, "\n  "))
	}
	return missing, nil
}
