-- Schema version 1. Times are INTEGER unix nanoseconds, UTC.

CREATE TABLE focus_events (
    id          INTEGER PRIMARY KEY,
    observed_at INTEGER NOT NULL,
    kind        TEXT    NOT NULL CHECK (kind IN ('start', 'focus', 'heartbeat', 'stop')),
    app_id      TEXT
);
CREATE INDEX focus_events_observed_at ON focus_events (observed_at);

CREATE TABLE git_commands (
    id            INTEGER PRIMARY KEY,
    sid           TEXT    NOT NULL,
    repo_path     TEXT    NOT NULL,
    argv_redacted TEXT    NOT NULL, -- JSON array of strings
    cmd_name      TEXT    NOT NULL,
    started_at    INTEGER NOT NULL,
    ended_at      INTEGER,          -- NULL if the exit event was never seen
    exit_code     INTEGER           -- NULL if the exit event was never seen
);
CREATE INDEX git_commands_started_at ON git_commands (started_at);
-- A re-ingested Trace2 file (sync killed before deleting it) adds no rows.
-- Also created on open for version 1 databases made before this index.
CREATE UNIQUE INDEX IF NOT EXISTS git_commands_sid ON git_commands (sid);

CREATE TABLE transcript_files (
    id                   INTEGER PRIMARY KEY,
    tool                 TEXT    NOT NULL,
    source_path          TEXT    NOT NULL UNIQUE,
    archive_path         TEXT    NOT NULL,
    size                 INTEGER NOT NULL,
    mtime                INTEGER NOT NULL,
    copied_at            INTEGER NOT NULL,
    source_missing_since INTEGER          -- NULL while the source exists
);

CREATE TABLE sync_runs (
    id         INTEGER PRIMARY KEY,
    started_at INTEGER NOT NULL,
    ended_at   INTEGER NOT NULL,
    error      TEXT    NOT NULL -- empty on success
);
