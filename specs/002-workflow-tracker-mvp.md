# 002 Workflow Tracker MVP

- **Author:** erlonL
- **Status:** Approved design, simplified on 2026-12-08 after a second review run ([intermediate zoom-out report](../intermediate_zoom_out_report.md)). Implemented in phases 1-5 (2026-12-09). Checks V1-V4 are recorded in [docs/research/mvp-verification.md](../docs/research/mvp-verification.md).
- **Input:** The author's scope reduction of 2026-12-08: "track my development workflow, log it, then later have an agent be insightful on how I can improve, having the context of my projects." Earlier versions: [broad draft](../docs/archive/design_draft_broad_mvp.md), [pre-review](../docs/archive/002-workflow-tracker-mvp-pre-review.md), [pre-simplification](../docs/archive/002-workflow-tracker-mvp-pre-cut.md). First review run: [docs/archive/review-run1/](../docs/archive/review-run1/).

## Overview

Workflow Tracker keeps a local record of how the author develops software. Later, an AI agent reads that record together with the projects and suggests concrete ways to cut repeated effort.

The MVP records three things for projects under `~/Documents/Code/`:

1. **Coding-agent sessions:** Claude Code transcripts, copied verbatim.
2. **Git activity:** every git command run in those projects, including failed ones, from git's built-in tracing (Trace2). Commits are read with `git log` at analysis time.
3. **Desktop focus:** which application had focus, and when, written by a small GNOME Shell extension.

Nothing runs all the time. Git and the GNOME extension append lines to files. A `sync` command, run by a timer every 15 minutes, copies new transcripts and moves new lines into SQLite.

Once a week, and whenever the author asks, `analyze` runs. An installed Claude Code CLI condenses each long session into a short summary (a *retro*). It then reads those summaries, a Git and focus timeline, and the project files, and writes a Markdown report. Each suggestion cites the records that support it.

## Problem Statement

The author directs most development work through coding agents across several projects. What was asked, what had to be corrected, which instructions were repeated, and how long tasks took is spread across agent transcripts, Git repositories, and memory.

Some of it exists but is not kept. Claude Code deletes local transcripts after 30 days by default (verified in Step 0, V4). Git records commits, not the conversation behind them. Nothing records which application the author was working in.

Without a retained, project-linked record, an improvement agent can only give generic advice. With one, it can point to a pattern, such as the same project rule re-explained in five sessions, and propose a fix, such as an instruction-file line or a skill.

## Goals

1. **Keep a local record.** For projects under `~/Documents/Code/`, retain agent transcripts, git commands (with exit codes), and focus intervals. A transcript that its tool later prunes stays in the tracker. Times when a source was not recording show up as gaps, not as inactivity.
2. **Connect activity to projects.** Sessions and git commands belong to a project when they carry a path under `~/Documents/Code/`. Focus records carry no path and stay unassigned in the data. The report may connect focus time to a project, and labels each such connection as an inference. Project files are read in place at analysis time, not copied.
3. **Produce evidence-backed suggestions weekly and on request.** Suggestions target instructions re-explained across sessions, recurring corrections, repeated manual steps between tools, and work that stalls between sessions. Each names its evidence, the proposed change, and how the author could tell whether it helped. The tracker does not apply suggestions.

## Non-Goals

- Browser capture, editor integrations, per-document timing.
- GitHub polling, Actions results, milestones.
- Watching project files outside Git.
- Workflow groups, tracking recommendations over time, measuring productivity.
- Installing generated skills or editing projects. Analysis runs are read-only; scheduled and manual runs are allowed.
- Platforms other than GNOME/Ubuntu; anyone other than the author.

## Proposed Architecture

### Terms

- **Retro:** a short Markdown summary of one finished agent session, produced by running the author's `/retro` skill on the archived transcript.
- **Trace2:** git's built-in tracing. With `trace2.eventTarget` set to a file path, every git process appends one JSON line per event to that file.
- **Bundle:** the Markdown files exported for one analysis run.
- **Record ID:** a stable ID on each bundle line, so reports can cite it.

### Components

- **`workflow-tracker`**, one Go binary with the commands `sync`, `analyze`, `status`, `install`, and `uninstall`.
- **A GNOME Shell extension** that appends focus lines to a file and shows a two-state panel icon.
- **Four systemd user units:** `sync` service and 15-minute timer, `analyze` service and weekly timer.

```mermaid
flowchart LR
    GNOME[GNOME extension] -- append --> FF[focus/focus.jsonl]
    GIT[every git process] -- Trace2 append --> TF[trace2/events.jsonl]
    CL[~/.claude/projects] --> SYNC
    FF --> SYNC[sync, every 15 min]
    TF --> SYNC
    SYNC --> DB[(tracker.db)]
    SYNC --> ARCH[transcripts/ archive]
    ARCH --> AN[analyze, weekly or manual]
    DB --> AN
    REPOS[project repositories] -- git log --> AN
    AN --> REPORT[reports/run-id/report.md]
```

All data lives under `~/.local/share/workflow-tracker/` (`tracker.db`, `focus/`, `trace2/`, `transcripts/`, `retros/`, `reports/`), with `0700` directories and `0600` files.

### Capture

- **Focus.** The extension appends one JSON line per focus change (application ID, or null when nothing has focus), plus a `start` line on enable, a `stop` line on disable, and a heartbeat line every 5 minutes. No window titles are read. More than 10 minutes without a line is a gap. GNOME disables extensions on the lock screen, so locked time appears as a gap (confirmed in Phase 4).
- **Git.** `install` sets the global `trace2.eventTarget` to the absolute path of `trace2/events.jsonl` (only if it is unset). Git writes there whether or not `sync` is running, so sync downtime delays git data but does not lose it.
- **Transcripts.** `sync` copies a transcript when its first recorded working directory is under `~/Documents/Code/` and its size or modification time changed since the last copy. The copy overwrites the previous one. When the source disappears, the archive copy is kept.

### Sync

`sync` takes a lock so that two runs never overlap. It then:

1. Renames `focus.jsonl` and `events.jsonl` to timestamped files, so writers start new files.
2. Ingests files renamed in an earlier run, so a writer that opened a file just before the rename has finished. For Trace2, it joins each top-level command's `start`, `def_repo`, `cmd_name`, and `exit` events by session ID, keeps commands whose repository worktree (`def_repo`) is under the root, redacts their arguments, and drops everything else. Trace2 records no working directory (V3), so commands outside a repository are dropped. Ingested files are deleted.
3. Copies changed transcripts.
4. Records the sync time.

Raw Trace2 lines for every git command on the machine sit on disk, owner-only, for up to two sync intervals before they are filtered.

### Analysis Run

`workflow-tracker analyze [--since DATE] [--until DATE]`. Without `--since`, the window starts at the `until` of the newest run whose status is `ok` or `partial`, or 7 days ago. `analyze` takes a lock, opens SQLite read-only, and writes only under `reports/<run-id>/` and `retros/`.

1. **Index sessions** in the window from the archive: session ID, tool, project, start and end, user-message count. Unparseable files are listed, not dropped.
2. **Retros** for sessions with more than 3 user messages, unchanged for 2 hours, and without a retro for their current size. Pending and failed retros are listed in `gaps.md`; failed ones are retried next run. Sessions whose retro is pending or failed are left out of the sub-runs.
3. **Export the bundle:** one folder per project (git commands, commits from `git log` for every repository under the root, session index with retro paths), an `unassigned/` folder for focus, and `gaps.md`. Read-only git plumbing (such as `status`, `diff`, `rev-parse`, `remote -v`, and `config` reads) is omitted from the bundle; each project's `git.md` states how many commands were omitted.
4. **Sub-runs:** one CLI run per bundle folder. It reads the folder, its retros, and the project directory. It may search a transcript to quote a passage, but does not read whole transcripts with retros.
5. **Merge:** one CLI run turns the findings into `report.md`. Quoted transcript text is marked as untrusted. Afterwards, `analyze` checks every cited record ID against the bundle and lists the ones that do not match.

An empty window writes a one-line report and starts no CLI. A failed sub-run is listed in the report, and the merge uses the findings that exist.

**Safety boundary.** Analysis CLI runs must deny file-write, shell, network, and MCP tools, because transcripts and project files can contain injected instructions. The flags that do this are not yet verified (V2). Do not enable the weekly timer until V2 passes.

## Risks & Mitigations

### Privacy and Security

- Transcripts include tool output and may include secrets. They are stored owner-only and leave the machine only as content the analysis CLI sends to its model provider. Analysis sends more history at once than normal CLI use, unattended.
- Git arguments are stored with URL credentials and `http.*`/`credential.*` config values removed. Commit messages are sent as read from `git log`.
- No window titles, keystrokes, or mouse positions are captured.
- Same-user processes are trusted; they can write fake lines to the capture files.

### Failure Behavior

| Failure | Effect | Visible as |
| --- | --- | --- |
| Sync timer not running | Data waits on disk. After 30 days, Claude Code may prune uncopied transcripts. | `status` shows the last sync time; `gaps.md` warns for intervals over 30 days. |
| Extension disabled, Shell restarted, or screen locked | No focus lines | Gap in `gaps.md` |
| Global `trace2.eventTarget` changed by something else | No git commands | `status` reports the mismatch |
| Transcript format changed | Indexing fails for those files | Listed as unparsed; raw copies kept |
| Commit rebased away or repository moved | Commit missing from `git log` | The git command is still listed |
| CLI run fails or times out | Missing retro or findings | Listed in the report and `gaps.md` |

Volume: about one retro call per long session per week, plus one sub-run per active project and one merge. The archive and database grow without deletion.

## Alternatives Considered

Decisions were made by the author on 2026-12-08. "Reason not recorded" marks entries where only the presented trade-off is known.

- **Broad MVP** (browser, editor, GitHub, evaluation). Rejected: too much scope built on unverified hypotheses.
- **Existing logs only** (no focus capture). Rejected; reason not recorded. Trade-off: loses where time went across applications.
- **Long-running collector with Unix sockets** for focus, Trace2, and hook records (the design until the simplification). Replaced: it needed an acknowledgement protocol, epochs, reconnect logic, a single-writer goroutine, and crash markers. With append-only files, collector downtime no longer loses git or focus data. This narrows spec 001 D002 (socket for observations and health); spec 001 gets a status note.
- **Per-repository git hooks** (selected after review run 1 to record commit hashes and push refs). Removed in the simplification: commits come from `git log`, push success from the push exit code. Lost: the refs a push attempted. Gained: no `register`/`unregister`, no hook chaining, nothing written into repositories.
- **Global `core.hooksPath`.** Rejected: git then skips every repository's own hooks.
- **Trace2 directory target** (one file per git process). Rejected; reason not recorded. Trade-off: many small files. A single append file avoids this.
- **Flat JSONL files instead of SQLite.** Not chosen: analysis queries time ranges across sources, and SQLite IDs give stable record IDs.
- **Versioned transcript copies.** Removed in the simplification: rewrites of transcripts have not been observed. Revisit if V4 finds them.
- **Window titles.** Rejected: terminal titles can show secrets; other titles carry private content to the model.
- **Analysis through SQLite or MCP tools.** Rejected; reason not recorded. Trade-off: the schema becomes an agent interface; MCP adds a server and per-CLI config.
- **No retros; sub-runs read whole transcripts.** Rejected: too slow, and the author does not want whole transcripts passed to analysis.
- **Single analysis pass, or one runner only.** Considered after review run 1. The author kept per-project sub-runs. Codex was dropped on 2026-12-08 after Step 0; Claude Code is the only runner.
- **Daily or on-request-only analysis.** Rejected: daily costs the most and shows little repetition; on-request-only is easy to forget.
- **Reports in the Obsidian vault or project folders.** Rejected: vault sync can carry prompts to a cloud service; project folders need `.gitignore` entries.

## Detailed Implementation Plan

Target environment (recorded 2026-12-08): Ubuntu 24.04, GNOME Shell 46, Git 2.43, Go 1.27, Claude Code 2.1.339. One third-party Go dependency: `modernc.org/sqlite` (pure Go, no C compiler). Module `github.com/erlonL/workflow-tracker`.

### Step 0: Verification checks

Record each result and the exact commands in `docs/research/mvp-verification.md`. If a check fails, stop the steps it blocks and revise this plan with the author.

| Check | Method | Blocks |
| --- | --- | --- |
| V1 `/retro` non-interactive | Run `claude -p "/retro <transcript>"`. Confirm the skill loads despite `disable-model-invocation: true` and returns its findings as the final message. Record the working syntax. | Retros |
| V2 Runner flags | Flags that deny write, edit, shell, web, and MCP tools (`--disallowedTools` or `--tools`; `--allowedTools` only auto-approves). The flag that grants read access to the project and archive folders. Where the final message appears. | Runner, weekly timer |
| V3 Trace2 file target | Set `GIT_TRACE2_EVENT=<abs path>`. Run concurrent git commands and confirm every line is a whole JSON object. Record key names for argv, time, worktree, command name, exit code, and the child-process `sid` format. Confirm git runs normally when the file's folder is missing. Save samples to `internal/sync/testdata/trace2/`. | Trace2 ingest |
| V4 Transcript fields | From five real Claude Code files, record where session ID, working directory, timestamps, and user messages are stored, and whether subagent transcripts are separate files. Confirm Claude Code's pruning default and whether transcripts are ever rewritten. Save trimmed, secret-free samples to `internal/transcripts/testdata/`. | Copier, session index |

### Phases

Each phase ends with `make lint test` passing.

1. **Store, config, redaction, transcript parsers.** *Checkpoint:* parser tests pass on the V4 samples.
2. **Sync.** *Checkpoint:* with `trace2.eventTarget` set by hand, `git status` under the root becomes a `git_commands` row after two `sync` runs; `git status` in `/tmp` does not. A transcript under the root is copied.
3. **GNOME extension.** *Checkpoint:* focus lines appear; disabling the extension and locking the screen each produce a gap.
4. **Analysis.** *Checkpoint:* `analyze` on a seeded data folder writes a report whose cited IDs all exist in the bundle.
5. **Install, units, docs.**

### Data model

SQLite at `tracker.db`, WAL mode, schema version in `PRAGMA user_version`. `sync` is the only writer; `analyze` opens it read-only. Times are UTC.

| Table | Columns |
| --- | --- |
| `focus_events` | `id`, `observed_at`, `kind` (`start`, `focus`, `heartbeat`, `stop`), `app_id` (nullable) |
| `git_commands` | `id`, `sid`, `repo_path`, `argv_redacted` (JSON), `cmd_name`, `started_at`, `ended_at`, `exit_code` (both nullable if the exit event was never seen) |
| `transcript_files` | `id`, `tool`, `source_path`, `archive_path`, `size`, `mtime`, `copied_at`, `source_missing_since` |
| `sync_runs` | `id`, `started_at`, `ended_at`, `error` |

Record IDs in the bundle: `f-<id>`, `g-<id>`, `s-<tool>-<session-id>` for sessions, and `c-<short-hash>` for commits.

### Files

| Path | Contents |
| --- | --- |
| `go.mod`, `Makefile` | Targets `build`, `test`, `lint` (`go vet`, `gofmt -l`), `install`. |
| `cmd/workflow-tracker/main.go` | Subcommands `sync`, `analyze`, `status`, `install`, `uninstall`. `status` prints the last sync, the newest focus line time, whether `trace2.eventTarget` points at the tracker file, and the last analysis run. |
| `internal/config` | Paths from XDG variables. Settings file `~/.config/workflow-tracker/config.json` with one key: `code_root` (default `~/Documents/Code`). |
| `internal/store` | Embedded schema, open (read-write or read-only), inserts, and range queries. |
| `internal/redact` | Remove `user:password@` from URL values; replace values of `-c http.*=` and `-c credential.*=` (and `--config-env`, `--config`, and the value after such a key in `git config`) with `REDACTED`. |
| `internal/sync` | Lock, rotate, ingest focus and Trace2 files (Trace2 keeps top-level commands only), copy transcripts, record the run. |
| `internal/transcripts` | The Claude Code parser (fields from V4) and the session index with project assignment (`realpath`, first directory below `code_root`). |
| `internal/analyze` | Window rule, lock, retro selection, bundle export, sub-runs, merge, citation check, `run.json` (`since`, `until`, `status` `ok`/`partial`/`failed`, per-step errors). |
| `internal/analyze/runner.go` | Runs `claude -p` with the V2 flags, working directory inside `reports/<run-id>/`, a 20-minute timeout. A run fails on non-zero exit, timeout, or empty output. |
| `internal/analyze/prompts/` | `retro.md`, `subrun.md`, `merge.md`. |
| `internal/install` | Copy the binary to `~/.local/bin`; set `trace2.eventTarget` only if unset (else print both values); write and enable the four units; copy the extension and print the enable command; warn if `/retro` is missing. `uninstall` reverses only what `install` wrote and keeps the data. |
| `assets/systemd/` | `workflow-tracker-sync.service` + `.timer` (`OnCalendar=*:0/15`, `Persistent=true`); `workflow-tracker-analyze.service` + `.timer` (`OnCalendar=Sun 22:00`, `Persistent=true`). Both services `Type=oneshot`. |
| `gnome-extension/workflow-tracker@erlonl/` | `metadata.json` (`shell-version: ["46"]`) and `extension.js`: on `notify::focus-window`, when the app ID changes, append a line with `Gio.File.append_to_async` (private flag); heartbeat every 5 minutes; `start`/`stop` lines on enable and disable. Icon shows recording, or a warning after a failed write. |
| Tests | Suites for redact, store, sync (V3 samples, rotation, filtering), transcripts (V4 samples), analyze (selection, window, golden bundle, runner failures with a fake CLI). The extension is checked by hand. |
| `docs/research/mvp-verification.md` | Step 0 results. |
| `specs/001-gnome-activity-capture.md` | Status note: the MVP uses an append-only focus file instead of the D002 socket, app IDs only, and a two-state icon. |
| `README.md` | Build, install, `sync`, `status`, `analyze`, and where data lives. |

### Verification Plan

1. Step 0 checks V1-V4 recorded as passed.
2. `make lint test` passes.
3. On the author's desktop:
   - `make install`, enable the extension, log out and in. Switch apps; after two sync intervals, `focus_events` has the changes. Lock the screen for 15 minutes; the next bundle shows a gap.
   - In a project, commit, make a rejected push, and check out a branch. After two sync intervals, `git_commands` has each with its exit code. `git status` in `/tmp` leaves no row.
   - Stop the sync timer for an hour, run git commands, restart it: the commands still arrive.
   - Run two Claude Code sessions under the root with more than 3 prompts, and one outside. After a sync, only the in-root sessions are archived.
   - Run `analyze --since <yesterday's date>` twice. Retros are made once per session. Every cited ID exists in the bundle. Make one sub-run fail: the report lists it and `run.json` shows `partial`.
4. After the weekly timer fires, a new `run.json` has `status: ok`, and its `since` equals the previous run's `until`.
5. `uninstall` unsets `trace2.eventTarget`, removes the units and extension, and keeps the data.

## Additional Resources

- [GNOME activity capture (spec 001)](./001-gnome-activity-capture.md): Draft; D001 accepted, D002 narrowed by this design.
- [Agent and Git activity research](../docs/research/agent-and-git-activity.md): Trace2 targets and agent transcript sources.
- [Analysis execution research](../docs/research/analysis-execution.md): CLI capabilities for non-interactive runs.
- Out-of-scope research (browser, editor, Zed focus, revision storage): [docs/research/](../docs/research/).
