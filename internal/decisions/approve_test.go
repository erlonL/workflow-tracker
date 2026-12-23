package decisions

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
	"unsafe"

	"github.com/erlonL/workflow-tracker/internal/config"
	"github.com/erlonL/workflow-tracker/internal/store"
)

func yes(string) (bool, error) { return true, nil }
func no(string) (bool, error)  { return false, nil }

// staged returns a setup with decision "a" staged from suggestion 1, and a
// tracker database to measure against.
func staged(t *testing.T) (config.Config, string) {
	t.Helper()
	cfg, dir := acceptSetup(t)
	st, err := store.OpenReadWrite(cfg.DBPath())
	if err != nil {
		t.Fatal(err)
	}
	st.Close()
	agent := func([]string, string) (string, error) { return fmt.Sprintf(entry, "a", "p"), nil }
	if _, _, err := Draft(cfg, dir, "", 1, "", agent, false, accepted); err != nil {
		t.Fatal(err)
	}
	return cfg, dir
}

func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestHashGolden(t *testing.T) {
	d := Decision{ID: "a", Title: "T", Problem: "x <- y & z", Where: "w", Decision: "d",
		Accepted: accepted, Metric: Metric{Kind: "none", Note: "n"}}
	const want = "f84b6fd5b743b7b41d8b6d09a546071f996577d67e245ef5b454eed33af84401"
	got := Hash(d)
	if got != want {
		t.Fatalf("hash %s changed: the encoding of an entry must not change", got)
	}
	d.Accepted = accepted.Add(time.Hour)
	d.Updates = nil
	if Hash(d) != got {
		t.Error("the accepted time is part of the hash")
	}
	d.Updates = []Update{{"2026-12-12", "u"}}
	if Hash(d) == got {
		t.Error("updates are not part of the hash")
	}
}

func TestApprove(t *testing.T) {
	cfg, dir := staged(t)
	now := accepted.Add(time.Hour)
	if ok, err := Approve(cfg, dir, "a", "", no, "", now); ok || err == nil {
		t.Fatalf("published without approval: %v, %v", ok, err)
	}
	if ok, err := Approve(cfg, dir, "a", "bad", yes, "", now); ok || err == nil {
		t.Fatalf("published with the wrong hash: %v, %v", ok, err)
	}
	if read(t, filepath.Join(dir, "decisions.json")) != "[]" {
		t.Fatal("decisions.json changed before approval")
	}
	if err := Verify(dir); err != nil {
		t.Fatalf("verify of an empty list: %v", err)
	}
	ok, err := Approve(cfg, dir, "a", "", yes, "", now)
	if !ok || err != nil {
		t.Fatalf("approve: %v, %v", ok, err)
	}
	list, _ := parse([]byte(read(t, filepath.Join(dir, "decisions.json"))))
	if len(list) != 1 || !list[0].Accepted.Equal(now) {
		t.Fatalf("entries %+v", list)
	}
	if err := Verify(dir); err != nil {
		t.Errorf("verify right after approve: %v", err)
	}
	if m := read(t, filepath.Join(dir, "metrics.json")); !strings.Contains(m, `"a"`) {
		t.Errorf("not measured: %s", m)
	}
	if sts, _ := List(cfg); sts[0].State != Measuring || sts[0].Owner != OwnerTimer {
		t.Errorf("states %+v", sts)
	}
	// A repeat does nothing.
	before := read(t, filepath.Join(dir, "approvals.json"))
	if ok, err := Approve(cfg, dir, "a", "", yes, "", now.Add(time.Hour)); ok || err != nil {
		t.Errorf("repeat: %v, %v", ok, err)
	}
	if read(t, filepath.Join(dir, "approvals.json")) != before {
		t.Error("the repeat changed approvals.json")
	}
}

func TestApproveRepairsACrash(t *testing.T) {
	cfg, dir := staged(t)
	now := accepted.Add(time.Hour)
	// decisions.json was written, then the process died.
	d, _, _ := Show(cfg, "a")
	d.Accepted = now
	if err := os.WriteFile(filepath.Join(dir, "decisions.json"), encode([]Decision{d}), 0o644); err != nil {
		t.Fatal(err)
	}
	if ok, err := Approve(cfg, dir, "a", "", yes, "", now.Add(time.Minute)); !ok || err != nil {
		t.Fatalf("%v, %v", ok, err)
	}
	list, _ := parse([]byte(read(t, filepath.Join(dir, "decisions.json"))))
	if len(list) != 1 || !list[0].Accepted.Equal(now) {
		t.Errorf("entries %+v", list)
	}
	if err := Verify(dir); err != nil {
		t.Error(err)
	}
}

func TestVerifyCatchesUnapprovedText(t *testing.T) {
	cfg, dir := staged(t)
	if _, err := Approve(cfg, dir, "a", "", yes, "", accepted); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "decisions.json")
	good := read(t, path)
	for name, mutate := range map[string]func(string) string{
		"edited after approval": func(s string) string { return strings.Replace(s, `"decision": "d"`, `"decision": "other"`, 1) },
		"added by hand": func(s string) string {
			return strings.Replace(s, "\n]", `,{"id":"b","title":"B","accepted":"2026-12-10T00:00:00Z","metric":{"kind":"none","note":"n"},"updates":[]}`+"\n]", 1)
		},
	} {
		if err := os.WriteFile(path, []byte(mutate(good)), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := Verify(dir); err == nil {
			t.Errorf("verify passed an entry %s", name)
		}
	}
	// The accepted time is set at approval and is not part of the hash.
	if err := os.WriteFile(path, []byte(strings.Replace(good, "2026-12-10", "2026-11-30", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Verify(dir); err != nil {
		t.Errorf("verify failed on the accepted time: %v", err)
	}
}

func TestRejectAndForce(t *testing.T) {
	cfg, dir := staged(t)
	if err := Reject(cfg, "a", "not now", accepted); err != nil {
		t.Fatal(err)
	}
	if read(t, filepath.Join(dir, "decisions.json")) != "[]" {
		t.Error("reject changed decisions.json")
	}
	if ok, err := Approve(cfg, dir, "a", "", yes, "", accepted); ok || err == nil {
		t.Errorf("approved a rejected draft: %v, %v", ok, err)
	}
	agent := func([]string, string) (string, error) { return fmt.Sprintf(entry, "a", "p"), nil }
	if _, _, err := Draft(cfg, dir, "", 1, "", agent, false, accepted); err == nil {
		t.Error("drafted a rejected suggestion without force")
	}
	if _, _, err := Draft(cfg, dir, "", 1, "", agent, true, accepted); err != nil {
		t.Errorf("force: %v", err)
	}
}

func TestNoteAndClose(t *testing.T) {
	cfg, dir := staged(t)
	if _, err := Approve(cfg, dir, "a", "", yes, "", accepted); err != nil {
		t.Fatal(err)
	}
	now := accepted.Add(24 * time.Hour)
	if err := Note(cfg, dir, "a", "mail me at someone@example.com", yes, now); err == nil {
		t.Error("a note with personal data was accepted")
	}
	if err := Note(cfg, dir, "a", "the rule also holds in CI", no, now); err == nil {
		t.Error("a note was added without approval")
	}
	if err := Note(cfg, dir, "a", "the rule also holds in CI", yes, now); err != nil {
		t.Fatal(err)
	}
	list, _ := parse([]byte(read(t, filepath.Join(dir, "decisions.json"))))
	if len(list[0].Updates) != 1 || list[0].Updates[0].Text != "the rule also holds in CI" {
		t.Errorf("updates %+v", list[0].Updates)
	}
	if err := Verify(dir); err != nil {
		t.Errorf("verify after note: %v", err)
	}
	if err := Close(cfg, "a", "", now); err != nil {
		t.Fatal(err)
	}
	if sts, _ := List(cfg); sts[0].State != Closed || sts[0].Reason != ReasonByAuthor {
		t.Errorf("states %+v", sts)
	}
	if err := Close(cfg, "a", "", now); err == nil {
		t.Error("closed a closed decision")
	}
}

func TestRemeasure(t *testing.T) {
	cfg, dir := staged(t)
	if _, err := Approve(cfg, dir, "a", "", yes, "", accepted); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "decisions.json")
	before := read(t, path)
	changes := map[string]Change{"a": {Metric: Metric{Kind: "none", Note: "m", TokensHead: "Not measured"}, Note: "measured another way"}}
	pipe, _, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	for name, confirm := range map[string]Confirm{"a refusal": no, "a pipe": TerminalConfirm(pipe, io.Discard)} {
		if err := Remeasure(cfg, dir, changes, confirm, accepted); err == nil || read(t, path) != before {
			t.Errorf("%s changed the entry: %v", name, err)
		}
	}
	if err := Remeasure(cfg, dir, map[string]Change{"zz": changes["a"]}, yes, accepted); err == nil {
		t.Error("changed a missing decision")
	}
	if err := Remeasure(cfg, dir, changes, yes, accepted); err != nil {
		t.Fatal(err)
	}
	list, _ := parse([]byte(read(t, path)))
	if list[0].Metric.Note != "m" || len(list[0].Updates) != 1 || list[0].Decision != "d" {
		t.Errorf("entry %+v", list[0])
	}
	if err := Verify(dir); err != nil {
		t.Errorf("verify after remeasure: %v", err)
	}
}

func TestBackfill(t *testing.T) {
	cfg, dir := acceptSetup(t)
	old := `[{"id":"old","title":"Old","accepted":"2026-12-01T00:00:00Z","metric":{"kind":"none","note":"n"},"updates":[]}]`
	if err := os.WriteFile(filepath.Join(dir, "decisions.json"), []byte(old), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Verify(dir); err == nil {
		t.Fatal("verify passed an entry without approval")
	}
	if _, err := Backfill(cfg, dir, no, accepted); err == nil {
		t.Fatal("backfill without confirmation")
	}
	if n, err := Backfill(cfg, dir, yes, accepted); n != 1 || err != nil {
		t.Fatalf("%d, %v", n, err)
	}
	if err := Verify(dir); err != nil {
		t.Error(err)
	}
	if sts, _ := List(cfg); len(sts) != 1 || sts[0].State != Measuring || sts[0].Reason != ReasonPreExisting {
		t.Errorf("states %+v", sts)
	}
	if _, err := Backfill(cfg, dir, yes, accepted); err == nil {
		t.Error("backfill ran twice")
	}
	if read(t, filepath.Join(dir, "decisions.json")) != old {
		t.Error("backfill changed decisions.json")
	}
}

func TestApproveExisting(t *testing.T) {
	cfg, dir := staged(t)
	if ok, err := Approve(cfg, dir, "a", "", yes, "", accepted.Add(time.Hour)); !ok || err != nil {
		t.Fatalf("%v, %v", ok, err)
	}
	// "old" predates approvals, and approvals already exist.
	raw, _, err := readEntries(dir)
	if err != nil {
		t.Fatal(err)
	}
	old := json.RawMessage(`{"id":"old","title":"Old","accepted":"2026-12-01T00:00:00Z","metric":{"kind":"none","note":"n"},"updates":[]}`)
	if err := os.WriteFile(filepath.Join(dir, "decisions.json"), encode(append(raw, old)), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Backfill(cfg, dir, yes, accepted); err == nil {
		t.Fatal("backfill ran with approvals present")
	}
	if err := ApproveExisting(cfg, dir, "old", no, accepted); err == nil {
		t.Fatal("approved without confirmation")
	}
	if err := Verify(dir); err == nil {
		t.Fatal("verify passed an entry without approval")
	}
	if err := ApproveExisting(cfg, dir, "old", yes, accepted); err != nil {
		t.Fatal(err)
	}
	if err := Verify(dir); err != nil {
		t.Error(err)
	}
	if err := ApproveExisting(cfg, dir, "old", yes, accepted); err == nil {
		t.Error("approved twice")
	}
	if err := ApproveExisting(cfg, dir, "missing", yes, accepted); err == nil {
		t.Error("approved an entry that does not exist")
	}
	// "a" went through the lifecycle; an edit after its approval must not be blessed.
	edited := strings.Replace(read(t, filepath.Join(dir, "decisions.json")), `"title": "T"`, `"title": "Edited"`, 1)
	if edited == read(t, filepath.Join(dir, "decisions.json")) {
		t.Skip("fixture title changed")
	}
	if err := os.WriteFile(filepath.Join(dir, "decisions.json"), []byte(edited), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := ApproveExisting(cfg, dir, "a", yes, accepted); err == nil {
		t.Error("blessed an entry edited after approval")
	}
	if err := Verify(dir); err == nil {
		t.Error("verify passed an entry edited after approval")
	}
}

// openPTY returns a pseudo-terminal pair, or skips the test if there is none.
func openPTY(t *testing.T) (master, slave *os.File) {
	t.Helper()
	master, err := os.OpenFile("/dev/ptmx", os.O_RDWR, 0)
	if err != nil {
		t.Skip("no /dev/ptmx:", err)
	}
	var n, unlock uint32
	ioctl := func(req uintptr, arg *uint32) {
		if _, _, e := syscall.Syscall(syscall.SYS_IOCTL, master.Fd(), req, uintptr(unsafe.Pointer(arg))); e != 0 {
			t.Skip("pty ioctl:", e)
		}
	}
	ioctl(syscall.TIOCSPTLCK, &unlock)
	ioctl(syscall.TIOCGPTN, &n)
	slave, err = os.OpenFile(fmt.Sprintf("/dev/pts/%d", n), os.O_RDWR|syscall.O_NOCTTY, 0)
	if err != nil {
		t.Skip("no pty slave:", err)
	}
	t.Cleanup(func() { master.Close(); slave.Close() })
	return master, slave
}

func TestTerminalConfirm(t *testing.T) {
	var out strings.Builder
	r, w, _ := os.Pipe()
	w.WriteString("yes\n")
	null, _ := os.Open(os.DevNull)
	for name, f := range map[string]*os.File{"pipe": r, "/dev/null": null} {
		if ok, err := TerminalConfirm(f, &out)("s"); ok || err == nil {
			t.Errorf("%s approved: %v, %v", name, ok, err)
		}
	}
	for answer, want := range map[string]bool{"yes\n": true, "no\n": false, "\n": false} {
		master, slave := openPTY(t)
		master.WriteString(answer)
		if ok, err := TerminalConfirm(slave, &out)("s"); ok != want || err != nil {
			t.Errorf("%q: %v, %v", answer, ok, err)
		}
	}
}

func TestConcurrentWriters(t *testing.T) {
	cfg, dir := staged(t)
	if _, err := Approve(cfg, dir, "a", "", yes, "", accepted); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	errs := make(chan error, 20)
	for i := 0; i < 5; i++ {
		wg.Add(4)
		go func() { defer wg.Done(); _, err := Approve(cfg, dir, "a", "", yes, "", accepted); errs <- err }()
		go func(i int) {
			defer wg.Done()
			errs <- Note(cfg, dir, "a", fmt.Sprintf("note %d", i), yes, accepted)
		}(i)
		go func() { defer wg.Done(); errs <- Run(cfg, dir, "", accepted.Add(time.Hour)) }()
		go func() { defer wg.Done(); errs <- Close(cfg, "a", "", accepted) }()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		_ = err // a note may lose a race with another note or with close; the files must stay valid
	}
	for _, name := range []string{"decisions.json", "approvals.json", "metrics.json"} {
		var v any
		if err := json.Unmarshal([]byte(read(t, filepath.Join(dir, name))), &v); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	if _, err := readState(cfg); err != nil {
		t.Errorf("state log: %v", err)
	}
	if err := Verify(dir); err != nil {
		t.Errorf("verify: %v", err)
	}
	list, _ := parse([]byte(read(t, filepath.Join(dir, "decisions.json"))))
	if len(list) != 1 {
		t.Errorf("%d entries", len(list))
	}
}

func TestRun(t *testing.T) {
	cfg, dir := acceptSetup(t)
	st, err := store.OpenReadWrite(cfg.DBPath())
	if err != nil {
		t.Fatal(err)
	}
	st.Close()
	cfg.MeasureDays = 30
	list := []Decision{
		{ID: "ends", Title: "T", Accepted: accepted.AddDate(0, 0, -31), Metric: Metric{Kind: "none", Note: "n"}, Updates: []Update{}},
		{ID: "broken", Title: "T", Accepted: accepted, Metric: Metric{Kind: "commits", Unit: "u"}, Updates: []Update{}}, // no git email
		{ID: "closed", Title: "T", Accepted: accepted, Metric: Metric{Kind: "none", Note: "n"}, Updates: []Update{}},
		{ID: "flow", Title: "T", Accepted: accepted, Metric: Metric{Kind: "none", Note: "n"}, Updates: []Update{}},
		{ID: "last", Title: "T", Accepted: accepted, Metric: Metric{Kind: "none", Note: "n"}, Updates: []Update{}},
	}
	if err := os.WriteFile(filepath.Join(dir, "decisions.json"), encode(list), 0o644); err != nil {
		t.Fatal(err)
	}
	old := `{"measured":"2026-12-01","decisions":{"closed":{"before":{"followed":1,"total":2},"after":{"followed":0,"total":0},"days":[]},"gone":{}}}`
	if err := os.WriteFile(filepath.Join(dir, "metrics.json"), []byte(old), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := appendEvents(cfg,
		Event{At: accepted, ID: "ends", State: Measuring, Owner: OwnerTimer},
		Event{At: accepted, ID: "closed", State: Closed, Reason: ReasonByAuthor},
		Event{At: accepted, ID: "flow", State: Measuring, Owner: "workflow"},
	); err != nil {
		t.Fatal(err)
	}
	err = Run(cfg, dir, "", accepted)
	if err == nil || !strings.Contains(err.Error(), "broken") {
		t.Fatalf("the failure of one decision is not reported: %v", err)
	}
	var m struct {
		Measured  string
		Decisions map[string]json.RawMessage
	}
	if err := json.Unmarshal([]byte(read(t, filepath.Join(dir, "metrics.json"))), &m); err != nil {
		t.Fatal(err)
	}
	for id, want := range map[string]bool{"ends": true, "broken": false, "closed": true, "flow": false, "last": true, "gone": false} {
		if _, got := m.Decisions[id]; got != want {
			t.Errorf("metrics of %s: %v, want %v", id, got, want)
		}
	}
	if !strings.Contains(string(m.Decisions["closed"]), `"followed": 1`) {
		t.Errorf("a closed decision lost its last result: %s", m.Decisions["closed"])
	}
	sts, _ := List(cfg)
	got := map[string]string{}
	for _, s := range sts {
		got[s.ID] = s.State + "/" + s.Reason
	}
	if got["ends"] != "closed/"+ReasonWindowEnded || got["flow"] != "measuring/" || got["closed"] != "closed/"+ReasonByAuthor {
		t.Errorf("states %v", got)
	}
	events, _ := readState(cfg)
	failed := 0
	for _, e := range events {
		if e.Event == "measure-failed" && e.ID == "broken" {
			failed++
		}
	}
	if failed != 1 {
		t.Errorf("%d measure-failed events for broken", failed)
	}
}

// H4: the metrics a run writes keep the format of before the lifecycle.
func TestRunKeepsTheMetricsFormat(t *testing.T) {
	cfg, dir := acceptSetup(t)
	st, _ := store.OpenReadWrite(cfg.DBPath())
	st.Close()
	d := Decision{ID: "a", Title: "T", Accepted: accepted, Metric: Metric{Kind: "none", Note: "n"}, Updates: []Update{}}
	if err := os.WriteFile(filepath.Join(dir, "decisions.json"), encode([]Decision{d}), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Run(cfg, dir, "", accepted); err != nil {
		t.Fatal(err)
	}
	want, _ := json.MarshalIndent(map[string]any{
		"measured":  accepted.Local().Format(time.DateOnly),
		"decisions": map[string]Result{"a": {Days: []Day{}}},
	}, "", "  ")
	if got := read(t, filepath.Join(dir, "metrics.json")); got != string(want)+"\n" {
		t.Errorf("metrics.json\n%s\nwant\n%s", got, want)
	}
}
