// Package store is the SQLite store at tracker.db.
//
// Times are stored as INTEGER unix nanoseconds in UTC and returned as UTC time.Time values.
package store

import (
	"database/sql"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"time"

	_ "modernc.org/sqlite"
)

//go:embed schema.sql
var schema string

const schemaVersion = 1

// sidIndexSQL matches the statement in schema.sql.
const sidIndexSQL = `CREATE UNIQUE INDEX IF NOT EXISTS git_commands_sid ON git_commands (sid)`

// Store wraps an open tracker database.
type Store struct {
	db *sql.DB
}

// FocusEvent is a focus_events row. AppID is nil when nothing has focus.
type FocusEvent struct {
	ID         int64
	ObservedAt time.Time
	Kind       string // start, focus, heartbeat, stop
	AppID      *string
}

// GitCommand is a git_commands row. EndedAt and ExitCode are nil if the exit event was never seen.
type GitCommand struct {
	ID           int64
	SID          string
	RepoPath     string
	ArgvRedacted []string
	CmdName      string
	StartedAt    time.Time
	EndedAt      *time.Time
	ExitCode     *int
}

// TranscriptFile is a transcript_files row. SourceMissingSince is nil while the source exists.
type TranscriptFile struct {
	ID                 int64
	Tool               string
	SourcePath         string
	ArchivePath        string
	Size               int64
	Mtime              time.Time
	CopiedAt           time.Time
	SourceMissingSince *time.Time
}

// SyncRun is a sync_runs row. Error is empty on success.
type SyncRun struct {
	ID        int64
	StartedAt time.Time
	EndedAt   time.Time
	Error     string
}

// OpenReadWrite opens the database at path for writing, creating it with mode 0600,
// enabling WAL, and applying the schema when user_version is 0.
func OpenReadWrite(path string) (*Store, error) {
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return nil, err
	}
	f.Close()
	db, err := sql.Open("sqlite", dsn(path, "rw"))
	if err != nil {
		return nil, err
	}
	s := &Store{db: db}
	if err := s.init(); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) init() error {
	if _, err := s.db.Exec("PRAGMA journal_mode=WAL"); err != nil {
		return err
	}
	var v int
	if err := s.db.QueryRow("PRAGMA user_version").Scan(&v); err != nil {
		return err
	}
	switch v {
	case schemaVersion:
		// Databases created before the index was added to schema.sql.
		_, err := s.db.Exec(sidIndexSQL)
		return err
	case 0:
	default:
		return fmt.Errorf("store: unsupported schema version %d", v)
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(schema); err != nil {
		return err
	}
	if _, err := tx.Exec(fmt.Sprintf("PRAGMA user_version=%d", schemaVersion)); err != nil {
		return err
	}
	return tx.Commit()
}

// OpenReadOnly opens an existing database at path with mode=ro.
func OpenReadOnly(path string) (*Store, error) {
	if _, err := os.Stat(path); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", dsn(path, "ro"))
	if err != nil {
		return nil, err
	}
	var v int
	if err := db.QueryRow("PRAGMA user_version").Scan(&v); err != nil {
		db.Close()
		return nil, err
	}
	if v != schemaVersion {
		db.Close()
		return nil, fmt.Errorf("store: unsupported schema version %d", v)
	}
	return &Store{db: db}, nil
}

func dsn(path, mode string) string {
	return (&url.URL{Scheme: "file", Path: path, RawQuery: "mode=" + mode}).String()
}

// Close closes the database.
func (s *Store) Close() error { return s.db.Close() }

func enc(t time.Time) int64 { return t.UTC().UnixNano() }

func dec(n int64) time.Time { return time.Unix(0, n).UTC() }

func encPtr(t *time.Time) any {
	if t == nil {
		return nil
	}
	return enc(*t)
}

func decPtr(n sql.NullInt64) *time.Time {
	if !n.Valid {
		return nil
	}
	t := dec(n.Int64)
	return &t
}

// InsertFocusEvent inserts e and returns its ID.
func (s *Store) InsertFocusEvent(e FocusEvent) (int64, error) {
	res, err := s.db.Exec(insertFocusSQL, enc(e.ObservedAt), e.Kind, e.AppID)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// InsertFocusEvents inserts evs in one transaction.
func (s *Store) InsertFocusEvents(evs []FocusEvent) error {
	return s.inTx(func(tx *sql.Tx) error {
		for _, e := range evs {
			if _, err := tx.Exec(insertFocusSQL, enc(e.ObservedAt), e.Kind, e.AppID); err != nil {
				return err
			}
		}
		return nil
	})
}

// InsertGitCommand inserts c and returns its ID. It fails if c.SID is already stored.
func (s *Store) InsertGitCommand(c GitCommand) (int64, error) {
	args, err := gitCommandArgs(c)
	if err != nil {
		return 0, err
	}
	res, err := s.db.Exec(insertGitSQL, args...)
	if err != nil {
		return 0, err
	}
	if n, err := res.RowsAffected(); err != nil {
		return 0, err
	} else if n == 0 {
		return 0, fmt.Errorf("store: git command %s already stored", c.SID)
	}
	return res.LastInsertId()
}

// InsertGitCommands inserts cmds in one transaction. A command whose SID is
// already stored is skipped.
func (s *Store) InsertGitCommands(cmds []GitCommand) error {
	return s.inTx(func(tx *sql.Tx) error {
		for _, c := range cmds {
			args, err := gitCommandArgs(c)
			if err != nil {
				return err
			}
			if _, err := tx.Exec(insertGitSQL, args...); err != nil {
				return err
			}
		}
		return nil
	})
}

const insertFocusSQL = `INSERT INTO focus_events (observed_at, kind, app_id) VALUES (?, ?, ?)`

const insertGitSQL = `INSERT OR IGNORE INTO git_commands
	(sid, repo_path, argv_redacted, cmd_name, started_at, ended_at, exit_code)
	VALUES (?, ?, ?, ?, ?, ?, ?)`

func gitCommandArgs(c GitCommand) ([]any, error) {
	argv := c.ArgvRedacted
	if argv == nil {
		argv = []string{}
	}
	argvJSON, err := json.Marshal(argv)
	if err != nil {
		return nil, err
	}
	return []any{c.SID, c.RepoPath, string(argvJSON), c.CmdName, enc(c.StartedAt), encPtr(c.EndedAt), c.ExitCode}, nil
}

func (s *Store) inTx(fn func(*sql.Tx) error) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}

// UpsertTranscriptFile inserts f, or replaces the row with the same SourcePath, and returns its ID.
func (s *Store) UpsertTranscriptFile(f TranscriptFile) (int64, error) {
	var id int64
	err := s.db.QueryRow(`INSERT INTO transcript_files
		(tool, source_path, archive_path, size, mtime, copied_at, source_missing_since)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (source_path) DO UPDATE SET
			tool = excluded.tool,
			archive_path = excluded.archive_path,
			size = excluded.size,
			mtime = excluded.mtime,
			copied_at = excluded.copied_at,
			source_missing_since = excluded.source_missing_since
		RETURNING id`,
		f.Tool, f.SourcePath, f.ArchivePath, f.Size, enc(f.Mtime), enc(f.CopiedAt), encPtr(f.SourceMissingSince)).Scan(&id)
	return id, err
}

// TranscriptFileBySourcePath returns the row for sourcePath; ok is false if there is none.
func (s *Store) TranscriptFileBySourcePath(sourcePath string) (f TranscriptFile, ok bool, err error) {
	f, err = scanTranscriptFile(s.db.QueryRow(transcriptFileSelect+` WHERE source_path = ?`, sourcePath))
	if errors.Is(err, sql.ErrNoRows) {
		return TranscriptFile{}, false, nil
	}
	if err != nil {
		return TranscriptFile{}, false, err
	}
	return f, true, nil
}

// TranscriptFiles returns every transcript_files row, ordered by ID.
func (s *Store) TranscriptFiles() ([]TranscriptFile, error) {
	rows, err := s.db.Query(transcriptFileSelect + ` ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []TranscriptFile
	for rows.Next() {
		f, err := scanTranscriptFile(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

const transcriptFileSelect = `SELECT id, tool, source_path, archive_path, size, mtime, copied_at, source_missing_since
	FROM transcript_files`

func scanTranscriptFile(row interface{ Scan(...any) error }) (TranscriptFile, error) {
	var f TranscriptFile
	var mtime, copied int64
	var missing sql.NullInt64
	if err := row.Scan(&f.ID, &f.Tool, &f.SourcePath, &f.ArchivePath, &f.Size, &mtime, &copied, &missing); err != nil {
		return TranscriptFile{}, err
	}
	f.Mtime, f.CopiedAt, f.SourceMissingSince = dec(mtime), dec(copied), decPtr(missing)
	return f, nil
}

// InsertSyncRun inserts r and returns its ID.
func (s *Store) InsertSyncRun(r SyncRun) (int64, error) {
	res, err := s.db.Exec(`INSERT INTO sync_runs (started_at, ended_at, error) VALUES (?, ?, ?)`,
		enc(r.StartedAt), enc(r.EndedAt), r.Error)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// LatestSyncRun returns the sync run with the newest started_at; ok is false if there is none.
func (s *Store) LatestSyncRun() (r SyncRun, ok bool, err error) {
	var started, ended int64
	err = s.db.QueryRow(`SELECT id, started_at, ended_at, error FROM sync_runs
		ORDER BY started_at DESC, id DESC LIMIT 1`).Scan(&r.ID, &started, &ended, &r.Error)
	if errors.Is(err, sql.ErrNoRows) {
		return SyncRun{}, false, nil
	}
	if err != nil {
		return SyncRun{}, false, err
	}
	r.StartedAt, r.EndedAt = dec(started), dec(ended)
	return r, true, nil
}

// FocusEvents returns focus events with since <= observed_at < until, oldest first.
func (s *Store) FocusEvents(since, until time.Time) ([]FocusEvent, error) {
	rows, err := s.db.Query(`SELECT id, observed_at, kind, app_id FROM focus_events
		WHERE observed_at >= ? AND observed_at < ? ORDER BY observed_at, id`, enc(since), enc(until))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []FocusEvent
	for rows.Next() {
		var e FocusEvent
		var at int64
		var app sql.NullString
		if err := rows.Scan(&e.ID, &at, &e.Kind, &app); err != nil {
			return nil, err
		}
		e.ObservedAt = dec(at)
		if app.Valid {
			e.AppID = &app.String
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// FocusEventsWithLead returns FocusEvents(since, until) preceded by the last
// event before since, if any, so the caller knows which app was in focus when
// the window opened.
func (s *Store) FocusEventsWithLead(since, until time.Time) ([]FocusEvent, error) {
	var lead []FocusEvent
	rows, err := s.db.Query(`SELECT id, observed_at, kind, app_id FROM focus_events
		WHERE observed_at < ? ORDER BY observed_at DESC, id DESC LIMIT 1`, enc(since))
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var e FocusEvent
		var at int64
		var app sql.NullString
		if err := rows.Scan(&e.ID, &at, &e.Kind, &app); err != nil {
			rows.Close()
			return nil, err
		}
		e.ObservedAt = dec(at)
		if app.Valid {
			e.AppID = &app.String
		}
		lead = append(lead, e)
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	in, err := s.FocusEvents(since, until)
	return append(lead, in...), err
}

// GitCommands returns git commands with since <= started_at < until, oldest first.
func (s *Store) GitCommands(since, until time.Time) ([]GitCommand, error) {
	rows, err := s.db.Query(`SELECT id, sid, repo_path, argv_redacted, cmd_name, started_at, ended_at, exit_code
		FROM git_commands WHERE started_at >= ? AND started_at < ? ORDER BY started_at, id`, enc(since), enc(until))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []GitCommand
	for rows.Next() {
		var c GitCommand
		var argv string
		var started int64
		var ended, exit sql.NullInt64
		if err := rows.Scan(&c.ID, &c.SID, &c.RepoPath, &argv, &c.CmdName, &started, &ended, &exit); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(argv), &c.ArgvRedacted); err != nil {
			return nil, fmt.Errorf("store: git_commands %d argv_redacted: %w", c.ID, err)
		}
		c.StartedAt, c.EndedAt = dec(started), decPtr(ended)
		if exit.Valid {
			code := int(exit.Int64)
			c.ExitCode = &code
		}
		out = append(out, c)
	}
	return out, rows.Err()
}
