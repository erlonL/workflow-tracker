package analyze

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/erlonL/workflow-tracker/internal/store"
	"github.com/erlonL/workflow-tracker/internal/transcripts"
)

// TestSessionKey checks which inputs move a session's cache key. The
// transcript's size and mtime, its subagent files, and the focus events in
// the session window (plus the one before it) count; focus events outside the
// window do not. DigestVersion is a const, so bumping it is not tested here.
func TestSessionKey(t *testing.T) {
	e := setup(t)
	st, err := store.OpenReadWrite(e.cfg.DBPath())
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	r := &run{cfg: e.cfg, st: st}

	start := time.Date(2026, 12, 8, 21, 0, 0, 0, time.UTC)
	end := start.Add(time.Hour)
	mtime := time.Date(2026, 12, 8, 22, 0, 0, 0, time.UTC)

	dir := t.TempDir()
	path := filepath.Join(dir, "00000000-0000-4000-8000-000000000001.jsonl")
	sub := filepath.Join(dir, "00000000-0000-4000-8000-000000000001", "subagents", "agent-a.jsonl")
	write := func(p, body string, mt time.Time) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(p, mt, mt); err != nil {
			t.Fatal(err)
		}
	}
	write(path, `{"type":"user"}`+"\n", mtime)
	s := transcripts.IndexedSession{
		Session: transcripts.Session{ID: "00000000-0000-4000-8000-000000000001", Start: start, End: end},
		Path:    path,
	}
	key := func(t *testing.T, r *run) string {
		t.Helper()
		k, err := r.sessionKey(s)
		if err != nil {
			t.Fatal(err)
		}
		return k
	}
	insert := func(t *testing.T, at time.Time, app *string) {
		t.Helper()
		if _, err := st.InsertFocusEvent(store.FocusEvent{ObservedAt: at, Kind: "focus", AppID: app}); err != nil {
			t.Fatal(err)
		}
	}

	prev := key(t, r)
	if again := key(t, r); again != prev {
		t.Fatalf("same inputs gave keys %s and %s", prev, again)
	}

	steps := []struct {
		name       string
		mutate     func(t *testing.T)
		wantChange bool
	}{
		{"transcript size", func(t *testing.T) {
			write(path, `{"type":"user"}`+"\n{\"type\":\"assistant\"}\n", mtime)
		}, true},
		{"transcript mtime only", func(t *testing.T) {
			if err := os.Chtimes(path, mtime.Add(time.Minute), mtime.Add(time.Minute)); err != nil {
				t.Fatal(err)
			}
		}, true},
		{"subagent file added", func(t *testing.T) {
			write(sub, `{"type":"user"}`+"\n", mtime)
		}, true},
		{"subagent file mtime only", func(t *testing.T) {
			if err := os.Chtimes(sub, mtime.Add(time.Minute), mtime.Add(time.Minute)); err != nil {
				t.Fatal(err)
			}
		}, true},
		{"focus event before window (becomes lead)", func(t *testing.T) {
			insert(t, start.Add(-time.Hour), ptr("org.gnome.Terminal"))
		}, true},
		{"focus event well before window (not lead)", func(t *testing.T) {
			insert(t, start.Add(-2*time.Hour), ptr("earlier.app"))
		}, false},
		{"focus event inside window", func(t *testing.T) {
			insert(t, start.Add(10*time.Minute), ptr("dev.zed.Zed"))
		}, true},
		{"focus event after window", func(t *testing.T) {
			insert(t, end.Add(time.Hour), ptr("later.app"))
		}, false},
		{"focus event at session end", func(t *testing.T) {
			insert(t, end, nil)
		}, true},
	}
	for _, step := range steps {
		step.mutate(t)
		got := key(t, r)
		if changed := got != prev; changed != step.wantChange {
			t.Errorf("%s: key changed = %v, want %v (%s -> %s)", step.name, changed, step.wantChange, prev, got)
		}
		prev = got
	}

	// A separate read-only handle on the same data gives the same key.
	ro, err := store.OpenReadOnly(e.cfg.DBPath())
	if err != nil {
		t.Fatal(err)
	}
	defer ro.Close()
	if got := key(t, &run{cfg: e.cfg, st: ro}); got != prev {
		t.Errorf("read-only handle key = %s, want %s", got, prev)
	}
}
