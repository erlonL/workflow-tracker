package analyze

import (
	"reflect"
	"testing"
)

func TestUnmatchedEventHandles(t *testing.T) {
	const sid = "9d95da1d-11b0-4c87-b033-467c9c50e349"
	ids := map[string]bool{
		"s-claude-" + sid:                     true,
		"s-claude-" + sid + "#3fa9c21b04.2":   true,
		"s-claude-" + sid + "#i-3fa9c21b04.0": true,
		"g-1":                                 true,
	}
	report := "Evidence: s-claude-" + sid + "#3fa9c21b04.2, s-claude-" + sid + "#i-3fa9c21b04.0, " +
		"s-claude-" + sid + "#3fa9c21b04.2+3, g-1. Bad: s-claude-" + sid + "#deadbeef00.9 and s-claude-" + sid + "#3fa9c21b04.7."
	got := unmatched(report, ids)
	want := []string{"s-claude-" + sid + "#deadbeef00.9", "s-claude-" + sid + "#3fa9c21b04.7"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("unmatched = %q, want %q", got, want)
	}
	// A handle without the ".N" suffix is checked against the known handles.
	if got := unmatched("a s-claude-"+sid+"#3fa9c21b04, b s-claude-"+sid+"#deadbeef00.", ids); !reflect.DeepEqual(got, []string{"s-claude-" + sid + "#deadbeef00"}) {
		t.Errorf("bare handles: unmatched = %q", got)
	}
	// A session citation without a handle still matches on the session alone.
	if got := unmatched("see s-claude-"+sid+".", ids); len(got) != 0 {
		t.Errorf("plain session citation flagged: %q", got)
	}
}
