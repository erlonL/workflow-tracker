package decisions

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/erlonL/workflow-tracker/internal/config"
)

// States of a decision.
const (
	Drafting         = "drafting"
	AwaitingApproval = "awaiting-approval"
	Measuring        = "measuring"
	Closed           = "closed"
)

// Reasons a decision is closed.
const (
	ReasonRejected    = "rejected"
	ReasonDraftFailed = "draft-failed"
	ReasonWindowEnded = "window-ended"
	ReasonByAuthor    = "by-author"
	ReasonPreExisting = "pre-existing"
)

// Owners of the measurement of a decision: exactly one of them measures it.
const OwnerTimer = "timer"

// Event is one line of the state log. A line with a State changes the state
// of a decision; a line with only an Event (measured, measure-failed, noted)
// records something that happened in the state.
type Event struct {
	At     time.Time `json:"at"`
	Source string    `json:"source,omitempty"`
	ID     string    `json:"id,omitempty"`
	State  string    `json:"state,omitempty"`
	Event  string    `json:"event,omitempty"`
	Reason string    `json:"reason,omitempty"`
	Detail string    `json:"detail,omitempty"` // free text of the author, kept locally
	Owner  string    `json:"owner,omitempty"`
}

func (e Event) key() string {
	if e.Source != "" {
		return e.Source
	}
	return e.ID
}

// Status is the current state of a decision, from the state log.
type Status struct {
	Source, ID, State, Reason, Owner string
	At                               time.Time // of the last change of state
}

// Name is how the decision is shown: its ID once known, else its source.
func (s Status) Name() string {
	if s.ID != "" {
		return s.ID
	}
	return s.Source
}

// stateDir holds what is not published: the state log and the drafts.
func stateDir(cfg config.Config) string { return filepath.Join(cfg.DataDir, "decisions") }

func statePath(cfg config.Config) string { return filepath.Join(stateDir(cfg), "state.jsonl") }

var sourceRe = regexp.MustCompile(`^[A-Za-z0-9._-]+#[0-9]+$`)

// draftPath is where the draft of a source is staged.
func draftPath(cfg config.Config, source string) (string, error) {
	if !sourceRe.MatchString(source) {
		return "", fmt.Errorf("%q is not a source, want <report>#<number>", source)
	}
	return filepath.Join(stateDir(cfg), "pending", strings.Replace(source, "#", "-", 1)+".json"), nil
}

// readState reads the state log; a missing log is empty.
func readState(cfg config.Config) ([]Event, error) {
	b, err := os.ReadFile(statePath(cfg))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []Event
	for i, line := range bytes.Split(b, []byte("\n")) {
		if len(bytes.TrimSpace(line)) == 0 {
			continue
		}
		var e Event
		if err := json.Unmarshal(line, &e); err != nil {
			return nil, fmt.Errorf("state.jsonl line %d: %w", i+1, err)
		}
		out = append(out, e)
	}
	return out, nil
}

// appendEvents adds lines to the state log.
func appendEvents(cfg config.Config, evs ...Event) error {
	if len(evs) == 0 {
		return nil
	}
	return lockedUpdate(statePath(cfg), 0o600, func(old []byte) ([]byte, error) {
		out := bytes.Clone(old)
		if len(out) > 0 && out[len(out)-1] != '\n' {
			out = append(out, '\n')
		}
		for _, e := range evs {
			b, err := json.Marshal(e)
			if err != nil {
				return nil, err
			}
			out = append(append(out, b...), '\n')
		}
		return out, nil
	})
}

// statuses folds the log into the current state of each decision, in order of
// first appearance.
func statuses(events []Event) []Status {
	var out []Status
	index := map[string]int{}
	for _, e := range events {
		if e.State == "" {
			continue
		}
		i, ok := index[e.key()]
		if !ok {
			i = len(out)
			index[e.key()] = i
			out = append(out, Status{})
		}
		s := &out[i]
		if e.Source != "" {
			s.Source = e.Source
		}
		if e.ID != "" {
			s.ID = e.ID
		}
		s.State, s.Reason, s.At = e.State, e.Reason, e.At
		if e.Owner != "" {
			s.Owner = e.Owner
		}
	}
	return out
}

// find returns the status of a decision named by its source or its ID.
func find(sts []Status, ref string) (Status, bool) {
	for _, s := range sts {
		if s.Source == ref || s.ID == ref {
			return s, true
		}
	}
	return Status{}, false
}

// List returns the current state of every decision in the state log.
func List(cfg config.Config) ([]Status, error) {
	events, err := readState(cfg)
	if err != nil {
		return nil, err
	}
	return statuses(events), nil
}
