package analyze

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/erlonL/workflow-tracker/internal/transcripts"
)

// sessionKey returns the cache key of a session's digest and retro: a hash of
// the transcript's and its subagent files' size and mtime, the focus events
// in the session window, and the digest rules version. Any change to these
// gives a new key, so the digest and retro are made again.
func (r *run) sessionKey(s transcripts.IndexedSession) (string, error) {
	h := sha256.New()
	fmt.Fprintf(h, "v%d\n", transcripts.DigestVersion)
	files := []string{s.Path}
	// ReadDir, not Glob: the archive path may contain glob characters.
	subDir := filepath.Join(strings.TrimSuffix(s.Path, ".jsonl"), "subagents")
	ents, err := os.ReadDir(subDir)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return "", err
	}
	var subs []string
	for _, e := range ents {
		if n := e.Name(); !e.IsDir() && strings.HasPrefix(n, "agent-") && strings.HasSuffix(n, ".jsonl") {
			subs = append(subs, filepath.Join(subDir, n))
		}
	}
	sort.Strings(subs)
	files = append(files, subs...)
	for _, f := range files {
		fi, err := os.Stat(f)
		if err != nil {
			return "", err
		}
		fmt.Fprintf(h, "%s %d %d\n", filepath.Base(f), fi.Size(), fi.ModTime().UnixNano())
	}
	focus, err := r.st.FocusEventsWithLead(s.Start, s.End.Add(time.Nanosecond))
	if err != nil {
		return "", err
	}
	for _, e := range focus {
		fmt.Fprintf(h, "f%d\n", e.ID)
	}
	return hex.EncodeToString(h.Sum(nil))[:12], nil
}

// retroFile returns the retro path for a session at its current key.
func (r *run) retroFile(s transcripts.IndexedSession) (string, error) {
	if !sessionIDRe.MatchString(s.ID) {
		return "", errors.New("session ID is not usable in a file name")
	}
	key, err := r.sessionKey(s)
	if err != nil {
		return "", err
	}
	return filepath.Join(r.cfg.RetrosDir(), fmt.Sprintf("%s-%s.md", s.ID, key)), nil
}

// digestPaths returns the event log and rendered digest paths for a retro path.
func (r *run) digestPaths(retro string) (jsonl, md string) {
	stem := strings.TrimSuffix(filepath.Base(retro), ".md")
	return filepath.Join(r.cfg.DigestsDir(), stem+".jsonl"), filepath.Join(r.cfg.DigestsDir(), stem+".md")
}

// buildDigest writes the event log and the rendered digest for a session and
// returns the rendered path and the event IDs.
func (r *run) buildDigest(s *session, retro string, events []transcripts.Event, baseline map[string]time.Duration, all []*session) (string, error) {
	pts, err := r.st.FocusEventsWithLead(s.Start, s.End.Add(time.Nanosecond))
	if err != nil {
		return "", err
	}
	var points []transcripts.FocusPoint
	for _, e := range pts {
		p := transcripts.FocusPoint{At: e.ObservedAt, Kind: e.Kind}
		if e.AppID != nil {
			p.App = *e.AppID
		}
		points = append(points, p)
	}
	focus := transcripts.FocusIntervals(points, s.Start, s.End)
	transcripts.AssignLanes(events, focus)
	sigs := transcripts.Signals(events, baseline)

	var overlaps []string
	for _, o := range all {
		if o != s && o.Start.Before(s.End) && o.End.After(s.Start) {
			overlaps = append(overlaps, o.ID)
		}
	}
	jsonl, md := r.digestPaths(retro)
	var sb strings.Builder
	if err := transcripts.WriteEventsJSONL(&sb, events); err != nil {
		return "", err
	}
	if err := os.MkdirAll(r.cfg.DigestsDir(), 0o700); err != nil {
		return "", err
	}
	if err := writeFile(jsonl, sb.String()); err != nil {
		return "", err
	}
	text := transcripts.Render(events, focus, sigs, transcripts.Header{Session: s.ID, Project: s.Project, Overlaps: overlaps})
	if err := writeFile(md, text); err != nil {
		return "", err
	}
	return md, nil
}

// loadEventIDs reads the event IDs of a digest's event log. A missing file
// gives no IDs.
func loadEventIDs(jsonl string) []string {
	f, err := os.Open(jsonl)
	if err != nil {
		return nil
	}
	defer f.Close()
	var ids []string
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		var e struct {
			ID string `json:"id"`
		}
		if json.Unmarshal(sc.Bytes(), &e) == nil && e.ID != "" {
			ids = append(ids, e.ID)
		}
	}
	return ids
}
