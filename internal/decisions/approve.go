package decisions

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/erlonL/workflow-tracker/internal/config"
)

// Approval records that the author approved an entry as it was, by its hash.
// It holds no text, so it is safe to publish.
type Approval struct {
	ID   string    `json:"id"`
	Hash string    `json:"hash"`
	At   time.Time `json:"at"`
}

// entries is decisions.json with each entry kept as written, so that adding
// or changing one does not reorder the keys of the others.
type entries []json.RawMessage

func readEntries(dir string) (entries, []Decision, error) {
	b, err := os.ReadFile(filepath.Join(dir, "decisions.json"))
	if err != nil {
		return nil, nil, err
	}
	return parseEntries(b)
}

func parseEntries(b []byte) (entries, []Decision, error) {
	list, err := parse(b)
	if err != nil {
		return nil, nil, err
	}
	var raw entries
	if err := json.Unmarshal(b, &raw); err != nil {
		return nil, nil, err
	}
	return raw, list, nil
}

func readApprovals(dir string) ([]Approval, error) {
	b, err := os.ReadFile(filepath.Join(dir, "approvals.json"))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []Approval
	if err := json.Unmarshal(b, &out); err != nil {
		return nil, fmt.Errorf("approvals.json: %w", err)
	}
	return out, nil
}

// addApprovals appends records that are not there yet.
func addApprovals(dir string, add ...Approval) error {
	return lockedUpdate(filepath.Join(dir, "approvals.json"), 0o644, func(old []byte) ([]byte, error) {
		var list []Approval
		if len(old) > 0 {
			if err := json.Unmarshal(old, &list); err != nil {
				return nil, fmt.Errorf("approvals.json: %w", err)
			}
		}
		changed := false
		for _, a := range add {
			dup := false
			for _, o := range list {
				dup = dup || (o.ID == a.ID && o.Hash == a.Hash)
			}
			if !dup {
				list, changed = append(list, a), true
			}
		}
		if !changed {
			return nil, nil
		}
		return encode(list), nil
	})
}

func approved(approvals []Approval, d Decision) bool {
	h := Hash(d)
	for _, a := range approvals {
		if a.ID == d.ID && a.Hash == h {
			return true
		}
	}
	return false
}

// summary is what the author reads before approving.
func summary(d Decision, hash string) string {
	return fmt.Sprintf("%s\n\nProblem: %s\nWhere: %s\nDecision: %s\nMetric: %s\n\nSource: %s\nHash: %s",
		d.Title, d.Problem, d.Where, d.Decision, d.Metric.Kind, d.Source, hash)
}

// Show returns the staged draft of a decision and its hash.
func Show(cfg config.Config, ref string) (Decision, string, error) {
	sts, err := List(cfg)
	if err != nil {
		return Decision{}, "", err
	}
	s, ok := find(sts, ref)
	if !ok || s.Source == "" {
		return Decision{}, "", fmt.Errorf("no draft for %q", ref)
	}
	d, err := readDraft(cfg, s.Source)
	if err != nil {
		return Decision{}, "", err
	}
	return d, Hash(d), nil
}

func readDraft(cfg config.Config, source string) (Decision, error) {
	path, err := draftPath(cfg, source)
	if err != nil {
		return Decision{}, err
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return Decision{}, fmt.Errorf("no staged draft for %s: %w", source, err)
	}
	var d Decision
	if err := json.Unmarshal(b, &d); err != nil {
		return Decision{}, err
	}
	return d, nil
}

// Approve publishes the draft of a decision after the author confirms it. It
// appends the entry to decisions.json and its hash to approvals.json, logs
// "measuring" and measures the decision once. It is safe to repeat after a
// crash, and a repeat after publication does nothing (published is false).
// wantHash, if set, must match the staged draft.
func Approve(cfg config.Config, dir, ref, wantHash string, confirm Confirm, email string, now time.Time) (published bool, err error) {
	events, err := readState(cfg)
	if err != nil {
		return false, err
	}
	s, ok := find(statuses(events), ref)
	switch {
	case !ok:
		return false, fmt.Errorf("no decision %q", ref)
	case s.State == Measuring || (s.State == Closed && s.Reason != ReasonRejected && s.Reason != ReasonDraftFailed):
		return false, nil
	case s.State != AwaitingApproval:
		return false, fmt.Errorf("%s is %s, not awaiting approval", s.Name(), s.State)
	}
	d, err := readDraft(cfg, s.Source)
	if err != nil {
		return false, err
	}
	hash := Hash(d)
	if wantHash != "" && wantHash != hash {
		return false, fmt.Errorf("the staged draft has hash %s, not %s", hash, wantHash)
	}
	if ok, err := confirm(summary(d, hash)); err != nil || !ok {
		if err == nil {
			err = errors.New("not approved")
		}
		return false, err
	}

	// Publish in order: decisions.json, approvals.json, the state log. A crash
	// between two of them is repaired by running approve again.
	d.Accepted = now.Truncate(time.Second)
	err = lockedUpdate(filepath.Join(dir, "decisions.json"), 0o644, func(old []byte) ([]byte, error) {
		raw, list, err := parseEntries(old)
		if err != nil {
			return nil, err
		}
		for _, o := range list {
			if o.Source == d.Source {
				d.Accepted = o.Accepted // published before the crash
				return nil, nil
			}
			if o.ID == d.ID {
				return nil, fmt.Errorf("id %q is taken", d.ID)
			}
		}
		if err := check(d); err != nil {
			return nil, err
		}
		return encode(append(raw, json.RawMessage(bytes.TrimSpace(encode(d))))), nil
	})
	if err != nil {
		return false, err
	}
	if err := addApprovals(dir, Approval{d.ID, hash, now}); err != nil {
		return false, err
	}
	if err := appendEvents(cfg, Event{At: now, Source: d.Source, ID: d.ID, State: Measuring, Owner: OwnerTimer}); err != nil {
		return false, err
	}
	if err := measureOne(cfg, dir, d, email, now); err != nil {
		return true, fmt.Errorf("published, but the first measurement failed: %w", err)
	}
	return true, nil
}

// measureOne measures a decision now and merges the result into metrics.json.
func measureOne(cfg config.Config, dir string, d Decision, email string, now time.Time) error {
	r, err := Measure(cfg, d, email, now)
	ev := Event{At: now, Source: d.Source, ID: d.ID, Event: "measured"}
	if err != nil {
		ev.Event, ev.Reason = "measure-failed", err.Error()
	} else if err = mergeMetrics(dir, now, map[string]Result{d.ID: r}); err != nil {
		ev.Event, ev.Reason = "measure-failed", err.Error()
	}
	if aerr := appendEvents(cfg, ev); err == nil {
		err = aerr
	}
	return err
}

// Reject closes a draft that the author does not want.
func Reject(cfg config.Config, ref, detail string, now time.Time) error {
	return changeState(cfg, ref, now, func(s Status) (Event, error) {
		if s.State != AwaitingApproval {
			return Event{}, fmt.Errorf("%s is %s, not awaiting approval", s.Name(), s.State)
		}
		return Event{State: Closed, Reason: ReasonRejected, Detail: detail}, nil
	})
}

// Close ends the measurement of a published decision.
func Close(cfg config.Config, ref, detail string, now time.Time) error {
	return changeState(cfg, ref, now, func(s Status) (Event, error) {
		if s.State != Measuring {
			return Event{}, fmt.Errorf("%s is %s, not measuring", s.Name(), s.State)
		}
		return Event{State: Closed, Reason: ReasonByAuthor, Detail: detail}, nil
	})
}

func changeState(cfg config.Config, ref string, now time.Time, f func(Status) (Event, error)) error {
	sts, err := List(cfg)
	if err != nil {
		return err
	}
	s, ok := find(sts, ref)
	if !ok {
		return fmt.Errorf("no decision %q", ref)
	}
	e, err := f(s)
	if err != nil {
		return err
	}
	e.At, e.Source, e.ID, e.Owner = now, s.Source, s.ID, s.Owner
	return appendEvents(cfg, e)
}

// Note adds a dated item to the updates of a published decision, after the
// author confirms it, and records the approval of the new entry. Only an entry
// that was approved as it stands can be changed this way.
func Note(cfg config.Config, dir, id, text string, confirm Confirm, now time.Time) error {
	_, list, err := readEntries(dir)
	if err != nil {
		return err
	}
	approvals, err := readApprovals(dir)
	if err != nil {
		return err
	}
	var old, d Decision
	for _, o := range list {
		if o.ID == id {
			old = o
		}
	}
	if old.ID == "" {
		return fmt.Errorf("no decision %q", id)
	}
	if !approved(approvals, old) {
		return fmt.Errorf("%s has no approval for its current text; review it, then run decisions backfill", id)
	}
	d = old
	up := Update{Date: now.Local().Format(time.DateOnly), Text: strings.TrimSpace(text)}
	d.Updates = append(append([]Update{}, old.Updates...), up)
	if err := check(d); err != nil {
		return err
	}
	hash := Hash(d)
	if ok, err := confirm(fmt.Sprintf("Add to %s:\n%s %s\n\nHash: %s", id, up.Date, up.Text, hash)); err != nil || !ok {
		if err == nil {
			err = errors.New("not approved")
		}
		return err
	}
	err = lockedUpdate(filepath.Join(dir, "decisions.json"), 0o644, func(cur []byte) ([]byte, error) {
		raw, list, err := parseEntries(cur)
		if err != nil {
			return nil, err
		}
		for i, o := range list {
			if o.ID == id {
				if Hash(o) != Hash(old) {
					return nil, fmt.Errorf("%s changed while you were reading it", id)
				}
				raw[i] = bytes.TrimSpace(encode(d))
				return encode(raw), nil
			}
		}
		return nil, fmt.Errorf("no decision %q", id)
	})
	if err != nil {
		return err
	}
	if err := addApprovals(dir, Approval{id, hash, now}); err != nil {
		return err
	}
	return appendEvents(cfg, Event{At: now, Source: d.Source, ID: id, Event: "noted"})
}

// Change is a new way to measure a published decision.
type Change struct {
	Metric Metric `json:"metric"`
	// Note, if set, is added to the updates.
	Note string `json:"note,omitempty"`
}

// Remeasure replaces the metric of published decisions, by id, after the
// author confirms all of them at once, and records the approval of each new
// entry. It changes nothing else but the updates, and only an entry that was
// approved as it stands.
func Remeasure(cfg config.Config, dir string, changes map[string]Change, confirm Confirm, now time.Time) error {
	_, list, err := readEntries(dir)
	if err != nil {
		return err
	}
	approvals, err := readApprovals(dir)
	if err != nil {
		return err
	}
	next := map[string]Decision{}
	old := map[string]string{} // hash by id
	var shown strings.Builder
	for _, o := range list {
		c, ok := changes[o.ID]
		if !ok {
			continue
		}
		if !approved(approvals, o) {
			return fmt.Errorf("%s has no approval for its current text; review it, then run decisions backfill", o.ID)
		}
		d := o
		d.Metric = c.Metric
		fmt.Fprintf(&shown, "== %s: %s\nMetric was: %sMetric now: %s", d.ID, d.Title, encode(o.Metric), encode(d.Metric))
		if text := strings.TrimSpace(c.Note); text != "" {
			up := Update{Date: now.Local().Format(time.DateOnly), Text: text}
			d.Updates = append(append([]Update{}, o.Updates...), up)
			fmt.Fprintf(&shown, "Update: %s %s\n", up.Date, up.Text)
		}
		if err := check(d); err != nil {
			return err
		}
		fmt.Fprintf(&shown, "Hash: %s\n\n", Hash(d))
		next[d.ID], old[d.ID] = d, Hash(o)
	}
	for id := range changes {
		if _, ok := next[id]; !ok {
			return fmt.Errorf("no decision %q", id)
		}
	}
	if len(next) == 0 {
		return errors.New("no change")
	}
	if ok, err := confirm(shown.String()); err != nil || !ok {
		if err == nil {
			err = errors.New("not approved")
		}
		return err
	}
	err = lockedUpdate(filepath.Join(dir, "decisions.json"), 0o644, func(cur []byte) ([]byte, error) {
		raw, list, err := parseEntries(cur)
		if err != nil {
			return nil, err
		}
		done := 0
		for i, o := range list {
			d, ok := next[o.ID]
			if !ok {
				continue
			}
			if Hash(o) != old[o.ID] {
				return nil, fmt.Errorf("%s changed while you were reading it", o.ID)
			}
			raw[i], done = bytes.TrimSpace(encode(d)), done+1
		}
		if done != len(next) {
			return nil, errors.New("a decision was removed while you were reading")
		}
		return encode(raw), nil
	})
	if err != nil {
		return err
	}
	var add []Approval
	var evs []Event
	for _, o := range list {
		if d, ok := next[o.ID]; ok {
			add = append(add, Approval{d.ID, Hash(d), now})
			evs = append(evs, Event{At: now, Source: d.Source, ID: d.ID, Event: "remeasured"})
		}
	}
	if err := addApprovals(dir, add...); err != nil {
		return err
	}
	return appendEvents(cfg, evs...)
}

// Backfill records the entries that predate approvals as approved and
// measuring. It is for the one-time move to this lifecycle, so it refuses once
// any approval exists.
func Backfill(cfg config.Config, dir string, confirm Confirm, now time.Time) (int, error) {
	_, list, err := readEntries(dir)
	if err != nil {
		return 0, err
	}
	approvals, err := readApprovals(dir)
	if err != nil {
		return 0, err
	}
	if len(approvals) > 0 {
		return 0, errors.New("approvals.json already has records")
	}
	var names []string
	for _, d := range list {
		names = append(names, d.ID)
	}
	if ok, err := confirm(fmt.Sprintf("Record %d published decisions as approved as they stand:\n%s", len(list), strings.Join(names, "\n"))); err != nil || !ok {
		if err == nil {
			err = errors.New("not approved")
		}
		return 0, err
	}
	var add []Approval
	var evs []Event
	for _, d := range list {
		add = append(add, Approval{d.ID, Hash(d), now})
		evs = append(evs, Event{At: now, Source: d.Source, ID: d.ID, State: Measuring, Reason: ReasonPreExisting, Owner: OwnerTimer})
	}
	if err := addApprovals(dir, add...); err != nil {
		return 0, err
	}
	return len(list), appendEvents(cfg, evs...)
}

// ApproveExisting records one published entry that predates approvals as
// approved and measuring. It is the per-entry form of Backfill, for when
// approvals already exist. It refuses an entry that has any approval or any
// state-log history: that entry went through the lifecycle, so a text that no
// longer matches its approval was edited afterwards and needs review, not
// blessing.
func ApproveExisting(cfg config.Config, dir, id string, confirm Confirm, now time.Time) error {
	_, list, err := readEntries(dir)
	if err != nil {
		return err
	}
	var d Decision
	for _, o := range list {
		if o.ID == id {
			d = o
		}
	}
	if d.ID == "" {
		return fmt.Errorf("no decision %q", id)
	}
	approvals, err := readApprovals(dir)
	if err != nil {
		return err
	}
	for _, a := range approvals {
		if a.ID == id {
			return fmt.Errorf("%s already has an approval record; a changed text needs decisions note, not approve-existing", id)
		}
	}
	events, err := readState(cfg)
	if err != nil {
		return err
	}
	if _, ok := find(statuses(events), id); ok {
		return fmt.Errorf("%s has a state-log history, so it did not predate approvals", id)
	}
	hash := Hash(d)
	if ok, err := confirm(fmt.Sprintf("Record this published decision as approved as it stands:\n\n%s", summary(d, hash))); err != nil || !ok {
		if err == nil {
			err = errors.New("not approved")
		}
		return err
	}
	if err := addApprovals(dir, Approval{id, hash, now}); err != nil {
		return err
	}
	return appendEvents(cfg, Event{At: now, Source: d.Source, ID: id, State: Measuring, Reason: ReasonPreExisting, Owner: OwnerTimer})
}

// Verify fails if an entry of decisions.json has no approval for its current
// text, or a translation in decisions.pt.json is out of date. It reads only the published files, so CI can run it.
func Verify(dir string) error {
	b, err := os.ReadFile(filepath.Join(dir, "decisions.json"))
	if err != nil {
		return err
	}
	var list []Decision
	if err := json.Unmarshal(b, &list); err != nil {
		return fmt.Errorf("decisions.json: %w", err)
	}
	approvals, err := readApprovals(dir)
	if err != nil {
		return err
	}
	var bad []string
	for _, d := range list {
		if !approved(approvals, d) {
			bad = append(bad, d.ID)
		}
	}
	if len(bad) > 0 {
		return fmt.Errorf("no approval for the current text of: %s", strings.Join(bad, ", "))
	}
	_, err = VerifyTranslations(dir)
	return err
}
