# Capture-side conformance review (2026-12-08)

Scope: `internal/config`, `internal/store`, `internal/redact`, `internal/sync`, `cmd/workflow-tracker`, `gnome-extension/`. Judged against `specs/002-workflow-tracker-mvp.md` (Capture, Sync, Data model, Files, Privacy and Security, Failure Behavior) and `docs/research/mvp-verification.md` (V3, V4). Phase 5 code is absent by design and is not counted. Accepted items are not repeated: `git_commands` has no cwd, and the focus line format lives in `internal/sync/sync.go`.

`go test ./...` passes (run with HOME and the XDG dirs set to a temp dir). `gofmt -l` is clean.

## Summary

| # | Severity | Finding |
|---|---|---|
| B1 | bug | A crash between the ingest commit and the file delete inserts the same rows twice |
| G1 | spec gap | `git config http.* <value>` and `git clone --config http.*=...` are stored without redaction |
| G2 | spec gap | When the transcript format changes, the file is never copied ("raw copies kept" does not hold) |
| N1 | nit | Git creates Trace2 files 0644, not 0600 |
| N2 | nit | Exit codes are lost for git commands that outlive one sync interval, or when sync runs twice back to back |
| N3 | nit | The store is opened and its schema created before the sync lock is taken |
| N4 | nit | An existing `tracker.db` keeps its mode; 0600 is applied only when the file is created |
| N5 | nit | A transcript deleted during the walk marks the sync run as failed |
| N6 | nit (Phase 5) | The live capture file names are hard-coded in `sync`, so `install` and `status` would have to copy them |

## Findings

### B1. A crash after commit and before delete duplicates rows (bug)

- **Where:** `internal/sync/sync.go:139-151` (`ingestFile`: insert transaction, then `os.Remove`). `internal/store/schema.sql:3-9, 11-20` have no uniqueness on any natural key.
- **Scenario:** sync commits a rotated `events-*.jsonl` and is then killed before `os.Remove`. Causes include systemd stopping the unit at shutdown, OOM, or a power loss. The next run inserts every command in the file again, with new IDs. The same happens on every run if `os.Remove` keeps failing. Duplicate `g-<id>` and `f-<id>` rows then inflate counts in the bundle, and the analysis reads them as repeated manual steps.
- **Smallest fix:** make re-ingest idempotent. Add `UNIQUE (sid)` to `git_commands`; a top-level sid is unique per git process (V3). Add `UNIQUE (observed_at, kind)` to `focus_events`. Change both inserts to `INSERT OR IGNORE`. Schema v1 has not been installed yet, so changing it in place is still cheap.

### G1. Redaction misses config values not passed through `-c` (spec gap)

- **Where:** `internal/redact/redact.go:31-49`. Only `-c`, `-c<kv>`, `--config-env` and `--config-env=` are recognised.
- **Spec:** Privacy and Security says "Git arguments are stored with ... `http.*`/`credential.*` config values removed." The Files row names only the `-c` and `--config-env` forms, so the Privacy goal is not fully met.
- **Scenario:** `git config --local http.https://github.com/.extraheader "AUTHORIZATION: basic <token>"` is a common pattern, used for example by checkout scripts. Its argv is stored verbatim, because the value is a separate argument with no `=`. `git clone --config http.extraHeader=Authorization:... <url>` (or `--config=...`) also passes through unchanged. In both cases the token lands in `git_commands.argv_redacted` and later goes to the model in the bundle.
- **Smallest fix:** in `Argv`, handle `--config <kv>` and `--config=<kv>` the same way as `-c`. When the subcommand is `config`, replace the argument that follows a sensitive key (`isSensitiveKey`) with `REDACTED`. Add these cases to `redact_test.go`.

### G2. A changed transcript format means the file is never copied, so nothing is "kept" (spec gap)

- **Where:** `internal/sync/sync.go:305-311`, which uses `internal/transcripts/claude.go:140-162`. `FirstCWD` returns `""` with a nil error when no line has a `cwd`, and `Project("")` is false, so the file is skipped silently.
- **Spec:** the Failure Behavior row "Transcript format changed: indexing fails for those files; listed as unparsed; raw copies kept." Goal 1 also requires that pruned transcripts stay in the tracker.
- **Scenario:** a Claude Code update renames or moves `cwd`. From then on no new session is archived, no sync error is recorded, `analyze` sees nothing to list as unparsed, and after 30 days Claude Code prunes the originals. All the data the record exists to keep is lost without any visible signal.
- **Smallest fix:** when `FirstCWD` finds no `cwd`, fall back to the project directory name. Copy the file if `filepath.Base` of its `~/.claude/projects/<encoded>` directory equals the encoded `code_root`, or starts with it followed by `-`. The encoding is `/`, `.` and `_` replaced by `-` (V4). The encoding is lossy, but only toward copying too much, which is the safe direction. With this fallback, the existing unparsed listing in `analyze` makes the format change visible.

### N1. Trace2 files are 0644 (nit)

- **Where:** `internal/sync/sync.go:127-135`. Git creates `trace2/events.jsonl` itself with `open(..., 0666)`, so after umask 022 the file is 0644. Rotation keeps that mode.
- **Spec:** "`0700` directories and `0600` files". The 0700 `trace2/` directory already makes the file owner-only in practice, which is why this is only a nit.
- **Smallest fix:** after the rename, create an empty `events.jsonl` with `os.OpenFile(..., O_CREATE|O_EXCL, 0600)` and ignore `EEXIST`. Git appends to an existing file and keeps its mode. Do the same for `focus.jsonl` if you want consistency, although the extension already uses `PRIVATE`.

### N2. Commands that outlive the gap between runs lose their exit event (nit)

- **Where:** `internal/sync/sync.go:113-124`. Files rotated by any earlier run are ingested, however recently that run happened.
- **Scenario:** Git keeps its Trace2 fd open for the life of the process. The rename therefore does not cut a command in half, but the later events of a long-running process go to the rotated inode. Examples are `git commit` with the editor open, `git rebase -i`, or `git log` sitting in a pager across a timer tick. Running `workflow-tracker sync` twice by hand, or a `Persistent=true` catch-up run followed shortly by the regular one, shortens the gap to seconds. The file is then ingested and unlinked while the process is still writing. The row is stored with `exit_code`/`ended_at` NULL, and the exit event is lost.
- **Status:** the spec allows NULL ("if the exit event was never seen"), so this conforms. The rationale "a writer ... has finished" in Sync step 2 assumes that runs are about 15 minutes apart. No fix is needed. If you do want one, the smallest is to skip rotated files whose name stamp is less than one interval old.

### N3. The DB is opened and initialised before the lock (nit)

- **Where:** `cmd/workflow-tracker/main.go:91` opens the store and runs `init` (`internal/store/store.go:71-116`, the schema transaction) before `sync.Run` takes `sync.lock` at `internal/sync/sync.go:45`. No `busy_timeout` is set.
- **Scenario:** a manual `sync` and the timer start together on a fresh install. Both read `user_version = 0`, and one of them fails with `SQLITE_BUSY` or "table already exists" instead of reporting "another sync is running". This is harmless but noisy. The spec says sync "takes a lock so that two runs never overlap".
- **Smallest fix:** take the lock in `runSync` (or at the start of a `sync` entry point) before `store.OpenReadWrite`.

### N4. The mode of an existing `tracker.db` is not enforced (nit)

- **Where:** `internal/store/store.go:72`. `O_CREATE` with 0600 applies only when the file is new. `EnsureDataDirs` chmods the directories (`internal/config/config.go:97`) but not the files.
- **Smallest fix:** `os.Chmod(path, 0o600)` after the open, to match how `EnsureDataDirs` handles directories. SQLite creates `-wal` and `-shm` with the main file's mode.

### N5. A transcript that disappears during the walk fails the run (nit)

- **Where:** `internal/sync/sync.go:290-292, 305-315`. The `fs.ErrNotExist` returned by `FirstCWD` or `os.Stat` is reported as an error.
- **Scenario:** Claude Code's cleanup sweep deletes an old session between `WalkDir` listing it and the copy. The `sync_runs.error` field is then set and the unit exits 1. Phase 5's `status` and systemd would show a spurious failure.
- **Smallest fix:** in `copyIfChanged`, return nil when the error is `fs.ErrNotExist`. `markMissing` already records the disappearance.

### N6. Live file names are not exposed by config (nit, eases Phase 5)

- **Where:** `internal/sync/sync.go:128-129` hard-codes `focus.jsonl` and `events.jsonl`. `internal/config/config.go:76-80` exposes only the directories. `gnome-extension/.../extension.js:68-70` builds the focus path separately.
- **Why:** `install` must write the absolute `trace2/events.jsonl` path into `trace2.eventTarget`, and `status` must compare against it and read the newest focus line. Without a shared accessor, the rotation code and the install code can drift apart.
- **Smallest fix:** add `Config.FocusFile()` and `Config.Trace2File()` and use them in `rotate`.

## Checked and conforming

- **Rotation and ingest order:** rotated files are listed before the live files are renamed, so only files from earlier runs are ingested. Each file is ingested in one transaction and deleted only after commit. A failed insert keeps the file for the next run, so no data is lost (duplication is B1). Partial lines are skipped.
- **Trace2 join:** sids containing `/` are dropped. `start`, `def_repo`, `cmd_name` and `exit` are joined, the first `def_repo` worktree is used, and commands are filtered under `code_root` through `transcripts.Project`. A missing exit leaves the fields NULL. Commands outside a repository are dropped (V3).
- **Times:** Trace2 and extension times are parsed as RFC3339 with `Z` and stored as UTC unix nanoseconds. The rotation stamp and the `sync_runs` times are UTC.
- **Transcripts:** a file is copied when its first `cwd` is under the root and its size or mtime changed. The copy goes through a 0600 temp file and a rename into 0700 directories and overwrites the old copy. `source_missing_since` is set and cleared, and the archive is kept. `*.superseded-*` and `*.orphaned-*` files are ignored (V4).
- **Data model:** the tables and columns match, WAL mode is on, `user_version` is 1, and `analyze` opens the store read-only.
- **Extension:** it reads app IDs only and never window titles. It writes on `notify::focus-window` only when the app ID changes. It also writes a heartbeat every 300 s, a `start` line on enable and a `stop` line on disable. It writes with `append_to_async` and the `PRIVATE` flag (0600). A module-level queue keeps the stop line before the next start line. The icon switches to a warning after a failed write and back after a successful one. `metadata.json` has no `session-modes`, so GNOME 46 disables the extension on the lock screen and locked time shows as a stop/start gap, as specified. The extension does not create the data directory, so before `install` it shows the warning icon instead of creating a world-readable directory.
- **Idle (observation, not a finding):** when the screen is idle but not locked, heartbeats keep recording the last app. The spec defines only lock as a gap, so this conforms.
