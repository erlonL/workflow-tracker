package store

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

var t0 = time.Date(2026, 12, 1, 10, 0, 0, 123456789, time.UTC)

func openRW(t *testing.T) (*Store, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "tracker.db")
	s, err := OpenReadWrite(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s, path
}

func ptr[T any](v T) *T { return &v }

func TestSchemaAndPragmas(t *testing.T) {
	s, path := openRW(t)
	var v int
	if err := s.db.QueryRow("PRAGMA user_version").Scan(&v); err != nil {
		t.Fatal(err)
	}
	if v != 1 {
		t.Errorf("user_version = %d, want 1", v)
	}
	var mode string
	if err := s.db.QueryRow("PRAGMA journal_mode").Scan(&mode); err != nil {
		t.Fatal(err)
	}
	if mode != "wal" {
		t.Errorf("journal_mode = %q, want wal", mode)
	}
	for _, table := range []string{"focus_events", "git_commands", "transcript_files", "sync_runs"} {
		var n int
		if err := s.db.QueryRow("SELECT count(*) FROM sqlite_master WHERE type='table' AND name=?", table).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 1 {
			t.Errorf("table %s missing", table)
		}
	}
	fi, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := fi.Mode().Perm(); got != 0o600 {
		t.Errorf("db mode = %o, want 600", got)
	}
}

func TestReopenDoesNotReapplySchema(t *testing.T) {
	s, path := openRW(t)
	if _, err := s.InsertSyncRun(SyncRun{StartedAt: t0, EndedAt: t0}); err != nil {
		t.Fatal(err)
	}
	s.Close()
	// Re-applying the schema would fail with "table already exists".
	s2, err := OpenReadWrite(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s2.Close()
	if _, ok, err := s2.LatestSyncRun(); err != nil || !ok {
		t.Fatalf("LatestSyncRun after reopen: ok=%v err=%v", ok, err)
	}
}

func TestReadOnlyRejectsWrites(t *testing.T) {
	s, path := openRW(t)
	if _, err := s.InsertFocusEvent(FocusEvent{ObservedAt: t0, Kind: "start"}); err != nil {
		t.Fatal(err)
	}
	ro, err := OpenReadOnly(path)
	if err != nil {
		t.Fatal(err)
	}
	defer ro.Close()
	evs, err := ro.FocusEvents(t0, t0.Add(time.Second))
	if err != nil || len(evs) != 1 {
		t.Fatalf("read-only read: %v, %d rows", err, len(evs))
	}
	if _, err := ro.InsertFocusEvent(FocusEvent{ObservedAt: t0, Kind: "stop"}); err == nil {
		t.Fatal("insert on read-only store succeeded")
	}
}

func TestOpenReadOnlyMissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tracker.db")
	if _, err := OpenReadOnly(path); err == nil {
		t.Fatal("OpenReadOnly on missing file succeeded")
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("OpenReadOnly created the file")
	}
}

func TestFocusEventsRoundTripAndRange(t *testing.T) {
	s, _ := openRW(t)
	in := []FocusEvent{
		{ObservedAt: t0.Add(-time.Nanosecond), Kind: "start"},
		{ObservedAt: t0, Kind: "focus", AppID: ptr("org.gnome.Terminal")},
		{ObservedAt: t0.Add(time.Minute), Kind: "focus"},
		{ObservedAt: t0.Add(time.Hour), Kind: "stop"},
	}
	for i := range in {
		id, err := s.InsertFocusEvent(in[i])
		if err != nil {
			t.Fatal(err)
		}
		in[i].ID = id
	}
	got, err := s.FocusEvents(t0, t0.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if want := in[1:3]; !reflect.DeepEqual(got, want) {
		t.Errorf("FocusEvents = %+v, want %+v", got, want)
	}
	// Non-UTC input is stored as the same instant.
	got, err = s.FocusEvents(t0.In(time.FixedZone("x", 3600)), t0.Add(time.Nanosecond))
	if err != nil || len(got) != 1 || got[0].ID != in[1].ID {
		t.Errorf("zone-shifted range = %+v, %v", got, err)
	}
}

func TestFocusEventsWithLead(t *testing.T) {
	s, _ := openRW(t)
	var ids []int64
	for _, e := range []FocusEvent{
		{ObservedAt: t0.Add(-time.Hour), Kind: "focus", AppID: ptr("a")},
		{ObservedAt: t0.Add(-time.Minute), Kind: "focus", AppID: ptr("b")},
		{ObservedAt: t0.Add(time.Minute), Kind: "focus", AppID: ptr("c")},
	} {
		id, err := s.InsertFocusEvent(e)
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, id)
	}
	got, err := s.FocusEventsWithLead(t0, t0.Add(time.Hour))
	if err != nil || len(got) != 2 || got[0].ID != ids[1] || got[1].ID != ids[2] {
		t.Errorf("with lead = %+v, %v; want ids %v", got, err, ids[1:])
	}
	got, err = s.FocusEventsWithLead(t0.Add(-2*time.Hour), t0.Add(-30*time.Minute))
	if err != nil || len(got) != 1 || got[0].ID != ids[0] {
		t.Errorf("no lead = %+v, %v", got, err)
	}
}

func TestGitCommandsRoundTripAndRange(t *testing.T) {
	s, _ := openRW(t)
	in := []GitCommand{
		{SID: "a", RepoPath: "/r", ArgvRedacted: []string{"git", "status"}, CmdName: "status",
			StartedAt: t0, EndedAt: ptr(t0.Add(time.Second)), ExitCode: ptr(0)},
		{SID: "b", RepoPath: "/r", ArgvRedacted: []string{"git", "push"}, CmdName: "push",
			StartedAt: t0.Add(time.Minute)},
		{SID: "c", RepoPath: "/r", ArgvRedacted: []string{"git", "log"}, CmdName: "log",
			StartedAt: t0.Add(2 * time.Minute), EndedAt: ptr(t0.Add(3 * time.Minute)), ExitCode: ptr(128)},
	}
	for i := range in {
		id, err := s.InsertGitCommand(in[i])
		if err != nil {
			t.Fatal(err)
		}
		in[i].ID = id
	}
	got, err := s.GitCommands(t0, t0.Add(2*time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	if want := in[:2]; !reflect.DeepEqual(got, want) {
		t.Errorf("GitCommands = %+v, want %+v", got, want)
	}
	var raw string
	if err := s.db.QueryRow("SELECT argv_redacted FROM git_commands WHERE id = ?", in[0].ID).Scan(&raw); err != nil {
		t.Fatal(err)
	}
	if raw != `["git","status"]` {
		t.Errorf("argv_redacted = %s", raw)
	}
}

func TestGitCommandsDuplicateSID(t *testing.T) {
	s, _ := openRW(t)
	cmds := []GitCommand{
		{SID: "a", RepoPath: "/r", ArgvRedacted: []string{"git", "status"}, CmdName: "status", StartedAt: t0},
		{SID: "b", RepoPath: "/r", ArgvRedacted: []string{"git", "log"}, CmdName: "log", StartedAt: t0},
	}
	for range 2 {
		if err := s.InsertGitCommands(cmds); err != nil {
			t.Fatal(err)
		}
	}
	got, err := s.GitCommands(t0, t0.Add(time.Second))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Errorf("got %d rows after inserting the same batch twice, want 2", len(got))
	}
	if _, err := s.InsertGitCommand(cmds[0]); err == nil {
		t.Error("InsertGitCommand with a stored SID succeeded")
	}
}

func TestSIDIndexAddedToExistingDatabase(t *testing.T) {
	s, path := openRW(t)
	// A version 1 database created before the index existed.
	if _, err := s.db.Exec("DROP INDEX git_commands_sid"); err != nil {
		t.Fatal(err)
	}
	s.Close()
	s2, err := OpenReadWrite(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s2.Close()
	var n int
	if err := s2.db.QueryRow("SELECT count(*) FROM sqlite_master WHERE type='index' AND name='git_commands_sid'").Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Error("git_commands_sid index not created on reopen")
	}
}

func TestTranscriptFileUpsertAndLookup(t *testing.T) {
	s, _ := openRW(t)
	if _, ok, err := s.TranscriptFileBySourcePath("/nope"); err != nil || ok {
		t.Fatalf("lookup of missing path: ok=%v err=%v", ok, err)
	}
	f := TranscriptFile{Tool: "claude", SourcePath: "/src/a.jsonl", ArchivePath: "/arch/a.jsonl",
		Size: 100, Mtime: t0, CopiedAt: t0.Add(time.Second)}
	id, err := s.UpsertTranscriptFile(f)
	if err != nil {
		t.Fatal(err)
	}
	f.ID = id
	got, ok, err := s.TranscriptFileBySourcePath(f.SourcePath)
	if err != nil || !ok || !reflect.DeepEqual(got, f) {
		t.Fatalf("lookup = %+v ok=%v err=%v, want %+v", got, ok, err, f)
	}
	f.Size, f.Mtime, f.SourceMissingSince = 200, t0.Add(time.Hour), ptr(t0.Add(2*time.Hour))
	id2, err := s.UpsertTranscriptFile(f)
	if err != nil {
		t.Fatal(err)
	}
	if id2 != id {
		t.Errorf("upsert changed id %d -> %d", id, id2)
	}
	got, _, err = s.TranscriptFileBySourcePath(f.SourcePath)
	if err != nil || !reflect.DeepEqual(got, f) {
		t.Fatalf("after update = %+v err=%v, want %+v", got, err, f)
	}
}

func TestSyncRunsLatest(t *testing.T) {
	s, _ := openRW(t)
	if _, ok, err := s.LatestSyncRun(); err != nil || ok {
		t.Fatalf("empty LatestSyncRun: ok=%v err=%v", ok, err)
	}
	runs := []SyncRun{
		{StartedAt: t0, EndedAt: t0.Add(time.Second)},
		{StartedAt: t0.Add(15 * time.Minute), EndedAt: t0.Add(16 * time.Minute), Error: "boom"},
	}
	for i := range runs {
		id, err := s.InsertSyncRun(runs[i])
		if err != nil {
			t.Fatal(err)
		}
		runs[i].ID = id
	}
	got, ok, err := s.LatestSyncRun()
	if err != nil || !ok || !reflect.DeepEqual(got, runs[1]) {
		t.Fatalf("LatestSyncRun = %+v ok=%v err=%v, want %+v", got, ok, err, runs[1])
	}
}

func TestBatchInserts(t *testing.T) {
	s, _ := openRW(t)
	if err := s.InsertFocusEvents([]FocusEvent{
		{ObservedAt: t0, Kind: "start"},
		{ObservedAt: t0.Add(time.Second), Kind: "focus", AppID: ptr("a")},
	}); err != nil {
		t.Fatal(err)
	}
	if evs, err := s.FocusEvents(t0, t0.Add(time.Minute)); err != nil || len(evs) != 2 {
		t.Fatalf("focus events = %d, %v", len(evs), err)
	}
	// A failing row rolls back the whole batch.
	if err := s.InsertFocusEvents([]FocusEvent{
		{ObservedAt: t0.Add(2 * time.Second), Kind: "stop"},
		{ObservedAt: t0.Add(3 * time.Second), Kind: "bogus"},
	}); err == nil {
		t.Fatal("insert with invalid kind succeeded")
	}
	if evs, _ := s.FocusEvents(t0, t0.Add(time.Minute)); len(evs) != 2 {
		t.Errorf("after rollback: %d focus events, want 2", len(evs))
	}
	if err := s.InsertGitCommands([]GitCommand{
		{SID: "a", RepoPath: "/r", ArgvRedacted: []string{"git"}, CmdName: "x", StartedAt: t0},
		{SID: "b", RepoPath: "/r", CmdName: "y", StartedAt: t0.Add(time.Second)},
	}); err != nil {
		t.Fatal(err)
	}
	if cmds, err := s.GitCommands(t0, t0.Add(time.Minute)); err != nil || len(cmds) != 2 {
		t.Fatalf("git commands = %d, %v", len(cmds), err)
	}
}

func TestTranscriptFilesList(t *testing.T) {
	s, _ := openRW(t)
	for _, p := range []string{"/a", "/b"} {
		if _, err := s.UpsertTranscriptFile(TranscriptFile{Tool: "claude", SourcePath: p, ArchivePath: p, Mtime: t0, CopiedAt: t0}); err != nil {
			t.Fatal(err)
		}
	}
	fs, err := s.TranscriptFiles()
	if err != nil || len(fs) != 2 || fs[0].SourcePath != "/a" || fs[1].SourcePath != "/b" {
		t.Fatalf("TranscriptFiles = %+v, %v", fs, err)
	}
}
