# Live data snapshot (2026-12-08)

Read-only snapshot of `~/.local/share/workflow-tracker/tracker.db` and the data folders. No contents, argv, transcript text or project names are included.

## 1. Row counts

| Table | Rows |
|---|---|
| focus_events | 1 |
| git_commands | 0 |
| sync_runs | 4 |
| transcript_files | 43 |

## 2. Time ranges

Timestamps are stored as integer nanoseconds since the Unix epoch.

- focus_events.observed_at: min = max = 2026-12-08 22:56:20 UTC (single row)
- git_commands.started_at / ended_at: no rows, no range

## 3. Top 10 git_commands repo_path values

None. The git_commands table is empty.

## 4. NULL exit_code in git_commands

0 of 0 rows (no data, share not applicable).

## 5. sync_runs with non-empty errors

None. All 4 sync_runs rows have an `error` value of type text with length 0 (empty).

Sync run ids and start times (UTC, for reference): 1 (22:54:52), 2 (22:54:57), 3 (22:56:31), 4 (22:56:57).

## 6. Data folder file counts and sizes

| Folder | Files | Size |
|---|---|---|
| ~/.local/share/workflow-tracker/focus/ | 1 | 8.0K |
| ~/.local/share/workflow-tracker/trace2/ | 1 | 2.2M |
| ~/.local/share/workflow-tracker/transcripts/ | 43 | 26M |

## Schema reference (column names only)

- focus_events: id, observed_at, kind, app_id
- git_commands: id, sid, repo_path, argv_redacted, cmd_name, started_at, ended_at, exit_code
- sync_runs: id, started_at, ended_at, error
- transcript_files: id, tool, source_path, archive_path, size, mtime, copied_at, source_missing_since
