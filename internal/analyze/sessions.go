package analyze

import (
	"sort"
	"time"

	"github.com/erlonL/workflow-tracker/internal/config"
	"github.com/erlonL/workflow-tracker/internal/store"
	"github.com/erlonL/workflow-tracker/internal/transcripts"
)

// SessionInfo is one session of the archive as the window that picks sessions
// shows it. It is the JSON output of "sessions".
type SessionInfo struct {
	ID           string    `json:"id"`
	Project      string    `json:"project"`
	Start        time.Time `json:"start"`
	End          time.Time `json:"end"`
	UserMessages int       `json:"user_messages"`
	// Valid is true when the session has enough user messages for a retro.
	Valid bool `json:"valid"`
	// CoveredBy is the ID of the run that analyzed the session at its current
	// transcript; empty if none did.
	CoveredBy string `json:"covered_by"`
}

// ListSessions returns the sessions that overlap [since, until), oldest first.
// It reads the archive and the run records and writes nothing. minMessages
// below 1 means DefaultMinMessages.
func ListSessions(cfg config.Config, since, until time.Time, minMessages int) ([]SessionInfo, error) {
	if minMessages < 1 {
		minMessages = DefaultMinMessages
	}
	st, err := store.OpenReadOnly(cfg.DBPath())
	if err != nil {
		return nil, err
	}
	defer st.Close()
	r := &run{cfg: cfg, st: st}
	covered := coveredRuns(cfg.ReportsDir())
	indexed, _ := transcripts.Index(cfg.TranscriptsDir(), cfg.CodeRoot)
	out := []SessionInfo{}
	for _, s := range indexed {
		if s.End.Before(since) || !s.Start.Before(until) {
			continue
		}
		info := SessionInfo{ID: s.ID, Project: s.Project, Start: s.Start.UTC(), End: s.End.UTC(),
			UserMessages: s.UserMessages, Valid: s.UserMessages >= minMessages}
		if key, err := r.sessionKey(s); err == nil {
			info.CoveredBy = covered[s.ID+" "+key]
		}
		out = append(out, info)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Start.Before(out[j].Start) })
	return out, nil
}
