# Workflow Tracker

- **Author:** erlonL
- **Status:** Draft — scope reduced on 2026-12-08. Overview & Goals, Technical Plan, and Alternatives Considered approved 2026-12-08; Detailed Implementation Plan awaiting approval.
- **Date:** 2026-12-08
- **Input:** Author's scope reduction in conversation (2026-12-08): "track my development workflow, log it, then later have an agent be insightful on how I can improve, having the context of my projects." Earlier broad-scope draft archived at [docs/archive/design_draft_broad_mvp.md](./docs/archive/design_draft_broad_mvp.md).

## Overview

Workflow Tracker keeps a local record of how the author develops software, so that an AI agent can later read that record together with the projects themselves and suggest concrete ways to work with less repeated effort.

The MVP records three things for projects under `~/Documents/Code/`:

1. **Coding-agent sessions** — the author's prompts and the agent's responses in Claude Code and Codex, with the project directory and timestamps.
2. **Git history** — commits and other local repository activity in those projects.
3. **Desktop focus** — which application window was in front and for how long, captured by the GNOME Shell extension already accepted in [spec 001](./specs/001-gnome-activity-capture.md).

Once a week, and whenever the author asks, an analysis job runs. An installed Claude Code or Codex CLI reads the retained record and the project files, and writes a Markdown report with improvement suggestions. Each suggestion cites the records that support it.

Everything else in the earlier draft — browser capture, editor document timing, GitHub API polling, file watching, workflow-group storage, and outcome measurement — is outside the MVP.

## The Problem

The author directs most development work through coding agents, across several projects. The useful information about that work — what was asked, what had to be corrected, which instructions were repeated, how long a task took — is spread across agent transcripts, Git repositories, and the author's memory.

Some of it already exists but is not kept. Claude Code deletes local transcripts after 30 days by default, and Codex session files are not organized per project. Git records what was committed but not the conversation that produced it. Neither records which application the author was working in.

Without a retained, project-linked record, an improvement agent has to rely on recollection or give generic advice. With one, it can point to a specific repeated pattern — for example, the same project rule re-explained to an agent in five sessions — and propose a fix such as a project instruction file or a reusable skill.

## Goals

### 1. Keep a local record of development activity

Retain, in local storage, for projects under `~/Documents/Code/`:

| Source | Retained information |
| --- | --- |
| Claude Code and Codex sessions | Author prompts, agent responses, session identity, project directory, and timestamps. Intermediate tool calls are retained only if the copy mechanism keeps them at no extra cost; they are not a requirement. |
| Git repositories | Commits (hash, author, time, message, changed paths), plus git commands captured live as they run, including failed attempts such as rejected pushes and aborted rebases. |
| GNOME desktop | Focused application and window intervals, as defined by spec 001. |

Retained records must outlive their sources: a transcript pruned by its tool after it was recorded stays in the tracker's history. Periods when a source was not being recorded must be visible as gaps, not presented as inactivity.

### 2. Connect activity to projects

Associate each record with a project under `~/Documents/Code/` when the source states it (an agent session's working directory, a repository path). Records with no stated project stay unassigned; the tracker does not guess a project from timing alone.

Project context — goals, specifications, instruction files, documentation — is read from the project directories at analysis time. It is not copied into the tracker.

### 3. Produce evidence-backed improvement suggestions weekly and on request

Each week, or when the author starts an analysis, an installed Claude Code or Codex CLI reads the retained record for a chosen period and the relevant project files, and writes a Markdown report. Suggestions target repeated effort: instructions re-explained across sessions, recurring corrections, repeated manual steps between tools, and work that stalls between sessions.

Each suggestion names the records that support it, the change it proposes (for example, an instruction-file addition or a skill draft), and how the author could tell whether it helped. The tracker does not apply suggestions.

## Non-Goals

- Browser capture of any kind (pages, URLs, snapshots).
- Editor integrations or per-document timing (Zed, VSCode, Orca, Obsidian).
- GitHub API polling, Actions results, or milestone tracking.
- Watching project files for changes outside Git.
- Persisting workflow groups or tracking recommendations over time.
- Measuring whether the author's productivity improved.
- Installing generated skills, editing projects, or launching agents automatically.
- Platforms other than GNOME/Ubuntu.
- Monitoring anyone other than the author.

## Open Questions

Carried over from the earlier draft where still relevant, plus questions raised by the reduced scope. Each will be decided one at a time while drafting the Technical Plan.

- **Retro from non-interactive runs:** Calling `/retro` (marked `disable-model-invocation: true`) from `claude -p` and `codex exec` is not yet verified; the implementation plan starts with that check.

## Earlier Selections Still in Force

From the earlier draft and spec 001; each still applies under the reduced scope unless revised.

| Decision | Selection |
| --- | --- |
| Collector language | Go. |
| Storage | Local SQLite. |
| Desktop capture | GNOME Shell extension (spec 001, D001). |
| Desktop connection | Per-user Unix domain socket for observations and health (spec 001, D002). |
| Project boundary | Projects under `~/Documents/Code/`. |
| Retention | Keep all captured in-scope history; no age-based deletion. |
| Analysis runtime | Installed Claude Code or Codex CLI, run as a separate non-interactive job. |
| Agent session capture (2026-12-08) | A scheduled job copies new and changed transcript files from `~/.claude/projects/` and `~/.codex/sessions/` verbatim into the tracker archive. No hooks. Parsing happens at analysis time, so a format change breaks parsing but not the archive. Copies include tool output and may contain secrets. |
| Git capture (2026-12-08) | Global Trace2 tracing of every git command plus composed repository hooks, delivered live to the collector. Goal 1 was amended to include command attempts and failures. Requires a global Git config change and coexistence with existing hooks. Commands run while the collector is down are lost and recorded as a gap. Trace2 target: global `trace2.eventTarget=af_unix:stream:<runtime-dir>/workflow-tracker/trace2.sock`, where the installer writes the literal runtime directory path (for example `/run/user/1000`) because Git does not expand environment variables in config values. It is a second socket owned by the collector and separate from the framed spec 001 socket; git streams JSON lines with no acknowledgment and silently drops events when the socket is absent. Only commands whose working directory is under `~/Documents/Code/` are kept; the rest are discarded on arrival. Hooks: global `core.hooksPath` points to a tracker hook folder with `post-commit`, `post-merge`, `post-rewrite`, `post-checkout`, and `pre-push`. Each hook sends one record to the collector, then runs the repo's own `.git/hooks/<name>` if it exists and exits with that hook's status; a failure to reach the collector never changes the exit status or blocks git. Repos that set their own `core.hooksPath` (husky, pre-commit) override the global one, so they get Trace2 data only; the report lists them. Hook records carry `GIT_TRACE2_PARENT_SID`, which git passes to hook processes, so each hook record joins its Trace2 command exactly. Command arguments are stored with URL credentials (`user:token@`) removed and the values of `-c http.*` and `-c credential.*` options dropped. |
| Collector process (2026-12-08) | One long-running Go collector, run as a systemd user unit. It receives GNOME focus and Git Trace2/hook events on the per-user socket and runs the transcript copy job on an internal timer. It is the only SQLite writer. Scan errors must be contained so they do not stop live intake. |
| Focus detail (2026-12-08) | Application ID and focus intervals only. No window titles are sent, stored, or logged. Focus time is therefore not linked to a project; analysis relates it to agent and Git activity by time only, and labels that link as an inference. |
| Capture indicator (2026-12-08) | A static top-panel icon in the GNOME extension with two states, based on the socket connection: connected to the collector, or not. No animation, per-source health, or freshness rules in the MVP; this narrows spec 001's animated indicator. Per-source failures (Trace2, copy job) show up as gaps in reports. |
| Analysis input (2026-12-08) | The analyze command exports a bundle folder for the chosen period: a Markdown timeline of focus intervals and git commands, a session index with archived transcript paths, and the retros. The agent reads files only; no MCP server and no database access. Replaces the earlier read-only MCP selection. Each timeline entry carries a stable record ID so report suggestions can cite it. |
| Large periods (2026-12-08) | Every run is split: one sub-run per project with activity in the period, plus one sub-run for unassigned records and focus intervals. Each sub-run writes partial findings with record IDs; a final merge run reads only those partial findings and writes the report, looking for patterns that span projects. Costs more runs than a single pass, even for small weeks. |
| Report location (2026-12-08) | Bundles and reports are written under `~/.local/share/workflow-tracker/reports/<run-id>/`, next to the transcript archive and SQLite database. The tracker writes nothing into project folders or the Obsidian vault. |
| Analysis runner (2026-12-08) | A config setting picks Claude Code (`claude -p`) or Codex (`codex exec`) per run, for both the retro passes and the report. `/retro` and its dependency `writing-for-agents` (both from `mattpocock/skills` at commit `9169c92`) live in `~/.agents/skills/` and are symlinked into `~/.claude/skills/`, so both CLIs can see them. Installed 2026-12-08. The runner choice does not affect which transcripts are analyzed: both tools' sessions are always included. |
| Analysis trigger (2026-12-08) | A systemd user timer runs analysis for the previous seven days every Sunday night; the author can also run it by hand for any period. Weekly runs spend tokens on retros and the report even when the report goes unread. A missed weekly run (machine off) runs at next login and covers the missed days. |
| Session retros (2026-12-08) | Run only during an analysis run (weekly or manual): transcripts in the chosen period with more than 3 user messages, unchanged for at least 2 hours, and with no retro of their current size are first passed through the author's `/retro` skill (`~/.agents/skills/retro/SKILL.md`), given the exact archived transcript path. Retros are stored as derived records linked to their transcript and the transcript size they covered, never as raw activity. A transcript that has grown since its last retro gets a new one; earlier retros are kept. Transcripts changed within the last 2 hours are skipped and listed as pending in the report. Sessions started by the tracker are marked and never retro'd or analyzed as the author's work. Retro covers the agent's environment; cross-session and desktop-focus patterns come from the analysis step. |

## Technical Plan (Architecture)

### Components and Data Flow

The MVP has four pieces of software: one Go binary (`workflow-tracker`) that runs as the collector and also provides the `analyze` and `install` commands, a GNOME Shell extension, a folder of git hook scripts, and the two systemd user units that start them.

```mermaid
flowchart LR
    subgraph Sources
        GNOME[GNOME Shell extension<br/>app ID focus changes]
        GIT[git commands<br/>Trace2 JSON lines]
        HOOKS[Tracker git hooks<br/>commit, merge, rewrite, checkout, pre-push]
        CL[~/.claude/projects/*.jsonl]
        CX[~/.codex/sessions/**.jsonl]
    end
    subgraph Collector[workflow-tracker collector - systemd user service]
        SOCK[collector.sock<br/>framed, acknowledged]
        T2[trace2.sock<br/>raw JSON lines]
        COPY[Transcript copy job<br/>every 15 min]
        DB[(tracker.db SQLite)]
    end
    ARCH[transcripts/ archive]
    GNOME -- focus records --> SOCK
    SOCK -- connected / not --> GNOME
    HOOKS -- hook records --> SOCK
    GIT --> T2
    SOCK --> DB
    T2 --> DB
    CL --> COPY
    CX --> COPY
    COPY --> ARCH
    COPY -- file index --> DB
    subgraph Analysis[workflow-tracker analyze - weekly timer or manual]
        EXP[Export bundle]
        RETRO[/retro per finished session/]
        SUB[Sub-run per project + one for focus/unassigned]
        MERGE[Merge run]
    end
    DB --> EXP
    ARCH --> EXP
    EXP --> RETRO --> SUB --> MERGE --> REPORT[reports/run-id/report.md]
    RETRO -- retro records --> DB
```

All tracker data lives under `~/.local/share/workflow-tracker/`: `tracker.db`, `transcripts/`, and `reports/`. Both sockets live under `$XDG_RUNTIME_DIR/workflow-tracker/` with owner-only permissions.

### Collector

The collector is the only process that writes `tracker.db`. It runs three independent loops, each with its own error handling, so a failure in one does not stop the others:

1. **Framed socket (`collector.sock`)** — the spec 001 connection. The GNOME extension sends focus records and receives a connected state; tracker git hooks send one record per hook run. Each record is validated, written to SQLite in a transaction, and acknowledged after commit. Frame format and handshake are specified in the Detailed Implementation Plan.
2. **Trace2 socket (`trace2.sock`)** — accepts git's raw Trace2 event stream. Git sends one JSON object per line and expects no reply. The collector keeps `start`, `cmd_name`, `exit`, and `atexit` events for commands whose working directory is under `~/Documents/Code/`, joined by Trace2 session ID; it discards everything else on arrival.
3. **Transcript copy job** — every 15 minutes, lists `~/.claude/projects/**/*.jsonl` and `~/.codex/sessions/**/*.jsonl`, and copies files whose size or modification time changed into `transcripts/`, mirroring the source path. If a source file shrank or was rewritten, the earlier archive copy is kept as a separate version rather than overwritten. A source file that disappears (pruned by its tool) keeps its archive copy. The job records each copy in SQLite (source path, archive path, size, modification time, copy time) but does not parse transcript content.

The collector records its own start and stop times. Analysis treats time when the collector was not running as a gap for all three inputs, and time when the GNOME extension was not connected as a gap for focus data.

### Git Capture

Git capture uses two global Git config entries, written by `workflow-tracker install`:

- `trace2.eventTarget` set to the literal path of `trace2.sock`. Every git process on the machine connects to it; the collector discards commands outside `~/Documents/Code/`.
- `core.hooksPath` set to the tracker hook folder. Each hook sends a small record (hook name, repository path, `GIT_TRACE2_PARENT_SID`, and the hook's own arguments and stdin, e.g. the refs `pre-push` was asked to update), then runs the repository's own hook from `.git/hooks/` if present and exits with its status.

Trace2 alone answers which command ran, where, when, and whether it succeeded. Hooks add what it produced: the new commit, the rewritten commits, the refs a push attempted. A successful push is the `git push` Trace2 exit status 0 after a `pre-push` record; Git has no hook that reports which refs the remote accepted.

The installer refuses to overwrite an existing global `core.hooksPath` or `trace2.eventTarget` that it did not set, and prints what it found. Repositories with their own local `core.hooksPath` are listed by the analysis export as Trace2-only.

### Analysis Run

`workflow-tracker analyze --since <date> [--until <date>] [--runner claude|codex]` performs these steps. The weekly systemd timer calls it with the previous seven days.

1. **Snapshot** — uses the transcript archive and SQLite as they are; the archive is at most 15 minutes behind, and sessions that recent are skipped by the 2-hour retro cutoff anyway. `analyze` reads SQLite in read-only mode; only retro records are written back, through the collector's socket.
2. **Index sessions** — parses archived transcripts in the period: session ID, tool, working directory, start/end times, user-message count. Parsing is per tool and per format version; a file that fails to parse is listed in the bundle as unparsed, with its path, rather than dropped. Sessions whose working directory is outside `~/Documents/Code/` are excluded, which also excludes the tracker's own runs because they run in `reports/<run-id>/`.
3. **Retros** — for each session with more than 3 user messages, unchanged for 2 hours, and without a retro of its current size, starts the selected CLI non-interactively in `reports/<run-id>/retros/` with a prompt that invokes `/retro` on the archived transcript path and writes the result to a file. Retros are stored in SQLite linked to transcript and size.
4. **Export** — writes `reports/<run-id>/bundle/`: one folder per project with its timeline (git commands and hook records with record IDs), session index, and retros; plus an `unassigned/` folder with focus intervals and records without a project; plus `gaps.md` listing collector downtime, extension disconnections, Trace2-only repositories, unparsed transcripts, and pending (still active) sessions.
5. **Sub-runs** — one CLI run per bundle folder. Each reads its folder (and may read the project directory and archived transcripts) and writes `findings.md`: candidate improvements, each citing record IDs or transcript paths.
6. **Merge** — one CLI run reads all `findings.md` files and `gaps.md` and writes `reports/<run-id>/report.md`. Each suggestion states the repeated effort, the cited evidence, the proposed change, and how to tell whether it helped. Suggestions that connect focus time to a project are labeled as inferences.

CLI runs are non-interactive and read-only toward projects: the runner grants no file-edit tools outside the run folder. A failed sub-run is listed in the report; the merge runs with the findings that exist.

### Project Association

A record belongs to a project when it carries a working directory or repository path under `~/Documents/Code/`; the project is the first directory below that root. Claude Code and Codex sessions use their recorded working directory; git records use the repository path. Focus records carry no path and stay unassigned. Nested repositories and linked worktrees outside the root are not specially handled in the MVP: a worktree outside `~/Documents/Code/` is outside the boundary.

### Privacy and Security

- Copied transcripts include tool output and may include secrets that an agent read. The archive is owner-only (`0700` directories, `0600` files) and never leaves the machine except as content the selected analysis CLI sends to its model provider.
- No window titles, key contents, or pointer data are captured.
- Git arguments are stored with URL credentials and `-c http.*` / `-c credential.*` values removed.
- Analysis sends transcripts and project files to the model provider behind the selected CLI. This is the same exposure the author already accepts when using those CLIs on the same projects.

### Failure Behavior

| Failure | Effect | Visible as |
| --- | --- | --- |
| Collector stopped | Trace2 events and hook records dropped; transcripts copied on next start | Gap in `gaps.md`; panel icon disconnected |
| GNOME extension disabled or Shell restarted | Focus records missing | Gap in `gaps.md`; no icon |
| Repository overrides `core.hooksPath` | No hook records for that repository | Listed as Trace2-only |
| Transcript format changed | Session indexing fails for those files | Listed as unparsed; raw copies kept |
| Collector down for more than 30 days | Claude Code transcripts pruned before copy | Missing sessions; not detectable |
| CLI run fails | Missing retro or findings for that part | Listed in report |

## Alternatives Considered

All decisions below were made by the author on 2026-12-08. Where the author gave no reason, the entry records the trade-off that was presented when the option was declined; it is not a stated rationale.

### Scope

- **Broad MVP** (archived draft: browser semantic YAML, Zed accessibility timing, editor integrations, GitHub polling, workflow groups, outcome measurement). Rejected by author: it opened too much scope and depended on unverified hypotheses before the core record-and-analyze loop existed.
- **Existing logs only** (no daemon; copy transcripts and Git history). Rejected by author. Presented trade-off: loses where time went across applications.
- **Logs plus browser visits.** Rejected by author. Presented trade-off: needs an extension and native host, and dev-site filtering can leak unrelated browsing.

### Agent session capture

- **Live hooks only.** Rejected by author. Presented trade-off: no backfill, no intermediate messages, gaps when hooks are disabled or untrusted.
- **Hooks plus history reconciliation** (earlier selection). Rejected by author. Presented trade-off: two paths per tool, deduplication rules, import cutoff.

### Retro timing

- **After each session ends** and **nightly batch.** Rejected by author. Presented trade-off: both spend tokens on sessions that may never be analyzed.

### Git capture

- **Read history on sync** and **history plus reflog.** Rejected by author. Presented trade-off: neither records failed commands or pushes. The author amended Goal 1 to include live command attempts and failures.
- **Trace2 spool directory.** Rejected by author. Presented trade-off: survives collector downtime, but many small files that grow while the collector is down.
- **Per-repository hook install.** Rejected by author. Presented trade-off: touches every repository's `.git/hooks` and must integrate with hook managers.
- **No hooks, read repository state after Trace2 events.** Rejected by author. Presented trade-off: can record the wrong commit if another command runs in between; no per-ref push intent.

### Collector process

- **Separate timer command for transcript copying.** Rejected by author. Presented trade-off: isolates copier failures from live intake, but needs two SQLite writers and two units.
- **Collector plus on-demand sync from `analyze`.** Rejected by author. Presented trade-off: adds a control message for at most 15 minutes of freshness.

### Focus detail

- **Titles for development apps only** and **all titles.** Rejected by author. Presented trade-off: titles link focus to projects, but terminal titles can show secrets and other titles carry private content to the analysis model.

### Capture indicator

- **Defer the indicator.** Rejected by author. Presented trade-off: capture failure noticed only in the next report.
- **Full animated health indicator** (spec 001 as written). Rejected by author. Presented trade-off: requires health fields, freshness thresholds, and partial-failure display.

### Analysis input

- **Read-only SQLite access** and **read-only MCP tools** (earlier selection). Rejected by author. Presented trade-off: SQLite makes the schema an agent-facing interface; MCP adds a server, tool schemas, and per-CLI configuration.

### Analysis trigger and size

- **On request only.** Rejected by author. Presented trade-off: easy to forget, so periods accumulate.
- **Daily plus on request** (earlier selection). Rejected by author. Presented trade-off: highest recurring cost; one day often shows too little repetition.
- **Index with on-demand reads** and **hard size cap.** Rejected by author. Presented trade-off: the agent may skim past patterns; a cap produces no report for heavy weeks.

### Runner and report location

- **Claude Code only** and **Codex only.** Rejected by author. Presented trade-off: one CLI to verify, but no choice per run.
- **Obsidian vault folder** and **per-project folders.** Rejected by author. Presented trade-off: vault sync can carry prompts to a cloud service; per-project folders need `.gitignore` entries and split the report.
- **Tracker-owned retro variant** and **editing `/retro` itself** (to drop the missing `writing-for-agents` step). Rejected by author; the missing skill was installed instead.

## Detailed Implementation Plan

Target environment, verified 2026-12-08: Ubuntu 24.04, GNOME Shell 46 (ES-module extensions), Git 2.43, Go 1.27, gcc 13, Claude Code 2.1.339, codex-cli 0.167.0. SQLite driver: `github.com/mattn/go-sqlite3` (cgo; selected by author). Go module path: `github.com/erlonL/workflow-tracker`. No other third-party Go dependencies.

### Step 0: Verification checks (before any product code)

Each check runs by hand and its result is recorded in `docs/research/mvp-verification.md`. A failed check returns to the author before the dependent step is built.

| Check | Method | Blocks |
| --- | --- | --- |
| V1 `/retro` from non-interactive runs | Run `claude -p "/retro <archived transcript path>"` and `codex exec "/retro <path>"` in a scratch folder; confirm the skill loads despite `disable-model-invocation: true`, reads the given file, and returns findings as the final message. | Analysis step 3 |
| V2 Read-only runner flags | Confirm `claude -p --allowedTools Read,Grep,Glob` and `codex exec --sandbox read-only` block file edits and shell commands, and that the final message is available on stdout (Claude) or via `--output-last-message <file>` (Codex). | Runner |
| V3 Hook session ID | In a scratch repo with a temporary `core.hooksPath` hook that prints `GIT_TRACE2_PARENT_SID`, confirm the value is set and matches the `sid` prefix in Trace2 events for the same command. If absent, hook records join Trace2 commands by repository path and nearest time instead, labeled as approximate. | Git join |
| V4 Trace2 socket | With `GIT_TRACE2_EVENT=af_unix:stream:<path>` and a test listener, confirm one JSON object per line, and that git runs normally with no error when the socket is absent. | Trace2 loop |
| V5 Transcript fields | From five real files each, confirm where Claude Code JSONL and Codex session JSONL store session ID, working directory, timestamps, and user-message entries in the installed versions; save trimmed, secret-free copies as test fixtures. | Session index |

### Data model

`internal/store/schema.sql`, applied at collector start with `PRAGMA user_version` as the schema version. WAL mode; the collector is the only writer; `analyze` opens read-only.

| Table | Columns (all times UTC, RFC 3339 with milliseconds) |
| --- | --- |
| `collector_runs` | `id`, `started_at`, `stopped_at` (null until clean stop; a null on the previous row at startup means a crash, end time unknown) |
| `source_epochs` | `id`, `source` (`gnome`), `started_at`, `ended_at`, `end_reason` (`disconnect`, `collector_stop`, `unknown`) |
| `focus_events` | `id`, `epoch_id`, `seq`, `observed_at`, `app_id` (null = no focused window) |
| `git_commands` | `id`, `sid`, `parent_sid`, `repo_path`, `cwd`, `argv_redacted`, `cmd_name`, `started_at`, `ended_at`, `exit_code` |
| `git_hook_records` | `id`, `hook`, `sid` (from `GIT_TRACE2_PARENT_SID`, nullable), `repo_path`, `args`, `stdin_redacted`, `head_after`, `observed_at` |
| `transcript_files` | `id`, `tool` (`claude`/`codex`), `source_path`, `archive_path`, `version`, `size`, `mtime`, `copied_at`, `source_missing_since` |
| `retros` | `id`, `transcript_file_id`, `covered_size`, `runner`, `run_id`, `created_at`, `path` |
| `analysis_runs` | `id` (run ID, `YYYYMMDD-HHMMSS`), `since`, `until`, `runner`, `started_at`, `ended_at`, `status`, `report_path` |

Record IDs in bundles are `<table-prefix>-<id>`: `f-`, `g-`, `h-`, `t-`, `r-`.

### Socket protocol (`collector.sock`)

Newline-delimited JSON, UTF-8, one object per line, maximum 64 KiB per line; longer lines close the connection. Every client message: `{"v":1,"type":...,"id":<client-unique string>, ...}`. The collector replies `{"v":1,"type":"ack","id":...}` after the SQLite commit, or `{"v":1,"type":"error","id":...,"reason":...}`.

| Type | Sender | Payload |
| --- | --- | --- |
| `hello` | extension, hook client | `source` (`gnome`/`git-hook`/`analyze`). The collector replies `{"type":"status","connected":true}`. For `gnome`, opens a new `source_epochs` row and closes any open one as `unknown`. |
| `focus` | extension | `seq`, `observed_at`, `app_id` or null |
| `hook` | hook client | `hook`, `sid`, `repo_path`, `args`, `stdin`, `head_after`, `observed_at` |
| `retro` | `analyze` | `transcript_file_id`, `covered_size`, `runner`, `run_id`, `path` |
| `run` | `analyze` | full `analysis_runs` row (insert or update) |

### Target Files to Create/Modify

#### 1. `./go.mod`, `./go.sum` (Create)

*   **Type / Scope**: Go module definition.
*   **Proposed Changes**: Module `github.com/erlonL/workflow-tracker`, Go 1.27, single dependency `github.com/mattn/go-sqlite3`.

#### 2. `./Makefile` (Create)

*   **Type / Scope**: Build script.
*   **Proposed Changes**: Targets `build` (`CGO_ENABLED=1 go build -o bin/workflow-tracker ./cmd/workflow-tracker`), `test` (`go test ./...`), `lint` (`go vet ./...` and `gofmt -l` failing on output), `install` (build, then `bin/workflow-tracker install`).

#### 3. `./cmd/workflow-tracker/main.go` (Create)

*   **Type / Scope**: CLI entry point.
*   **Proposed Changes**: Subcommands `collect` (run the collector in the foreground; used by systemd), `hook <name> [args]` (hook client), `analyze --since <date> [--until <date>] [--runner claude|codex]`, `install`, `uninstall`, `status` (prints collector reachability, last copy time, open GNOME epoch, last analysis run). Standard library `flag` per subcommand.

#### 4. `./internal/config/config.go` (Create)

*   **Type / Scope**: Paths and settings.
*   **Proposed Changes**: Resolves `$XDG_DATA_HOME/workflow-tracker` (default `~/.local/share/workflow-tracker`), `$XDG_RUNTIME_DIR/workflow-tracker`, `$XDG_CONFIG_HOME/workflow-tracker/config.json`. Settings with defaults: `code_root` (`~/Documents/Code`), `runner` (`claude`), `copy_interval` (15m), `retro_min_user_messages` (3, strict "more than"), `retro_idle` (2h), `claude_projects_dir`, `codex_sessions_dir`. Missing file means defaults; unknown keys are an error.

#### 5. `./internal/store/schema.sql`, `./internal/store/store.go` (Create)

*   **Type / Scope**: Persistence.
*   **Proposed Changes**: Schema from the Data model above, embedded with `embed`. `Open(path, readOnly)`; for writers sets `journal_mode=WAL`, `busy_timeout=5000`, `foreign_keys=on`. One insert function per table, each in its own transaction. Query functions used by `analyze`: records in a time range per table, collector-run and epoch gaps in a range.

#### 6. `./internal/protocol/protocol.go` (Create)

*   **Type / Scope**: Wire types.
*   **Proposed Changes**: Structs for the socket messages above; line reader enforcing the 64 KiB limit; validation (required fields, `v == 1`, timestamp parse).

#### 7. `./internal/collector/collector.go` (Create)

*   **Type / Scope**: Collector lifecycle.
*   **Proposed Changes**: Creates the runtime folder (`0700`), removes stale socket files, inserts a `collector_runs` row, starts the three loops below as goroutines with their own recover-and-log wrappers, and on SIGTERM closes listeners, closes the open GNOME epoch with `collector_stop`, and sets `stopped_at`. Logs to stderr (journald).

#### 8. `./internal/collector/server.go` (Create)

*   **Type / Scope**: Framed socket loop.
*   **Proposed Changes**: Listens on `collector.sock` (`0600`). One goroutine per connection; messages from all connections go through one channel to a single writer goroutine that commits and returns ack/error. On a `gnome` connection close, ends its epoch with `disconnect`.

#### 9. `./internal/collector/trace2.go` (Create)

*   **Type / Scope**: Trace2 loop.
*   **Proposed Changes**: Listens on `trace2.sock` (`0600`). Parses lines; keeps state per `sid` from `start` (argv, time), `def_repo`/`cmd_name` and `exit`/`atexit` (exit code, time); takes `cwd` from the `start` event's process working directory if present, else the repo worktree. On exit, if the repo path or cwd is under `code_root`, sends a `git_commands` row to the writer with argv passed through `redact`; otherwise drops it. Incomplete states older than 1 hour are written with null `ended_at`. Unknown event types are ignored.

#### 10. `./internal/collector/copier.go` (Create)

*   **Type / Scope**: Transcript copy job.
*   **Proposed Changes**: On start and every `copy_interval`: walks both source folders for `*.jsonl`; for each file compares size and mtime with its latest `transcript_files` row. Unchanged: skip. Grown with same prefix (first 4 KiB hash equal): overwrite the archive copy (`0600`) and insert a new row. Shrunk or prefix changed: write a new archive file with a `.v<N>` suffix. Sets `source_missing_since` for files no longer present. Archive path mirrors source path under `transcripts/claude/` or `transcripts/codex/`. Copies via temp file and rename.

#### 11. `./internal/redact/redact.go` (Create)

*   **Type / Scope**: Argument scrubbing.
*   **Proposed Changes**: Removes `user[:password]@` from any URL-like argument; for `-c key=value` and `--config-env`, drops the value when the key starts with `http.` or `credential.`; same URL rule applied to hook stdin lines (pre-push remote URL).

#### 12. `./internal/hookclient/hookclient.go` (Create)

*   **Type / Scope**: `workflow-tracker hook` implementation.
*   **Proposed Changes**: Reads args and stdin (max 64 KiB), resolves repo path (`git rev-parse --show-toplevel`) and `head_after` (`git rev-parse HEAD`, empty on error), reads `GIT_TRACE2_PARENT_SID`. Skips sending if the repo is outside `code_root`. Sends `hello` + `hook` with a 500 ms total deadline. Always exits 0 and prints nothing; errors go nowhere. Sets `GIT_TRACE2_EVENT=0` for its own git calls so they do not reach the Trace2 socket.

#### 13. `./assets/hooks/{post-commit,post-merge,post-rewrite,post-checkout,pre-push}` (Create)

*   **Type / Scope**: POSIX shell hook scripts (installed copies, executable).
*   **Proposed Changes**: Each script saves stdin to a temp file, runs `workflow-tracker hook <name> "$@" < tmpfile` in the background-safe way (ignoring its status), then, if `$(git rev-parse --git-dir)/hooks/<name>` is executable, runs it with the same args and stdin and exits with its status; otherwise exits 0. Temp file removed on exit.

#### 14. `./internal/transcripts/claude.go`, `./internal/transcripts/codex.go`, `./internal/transcripts/index.go` (Create)

*   **Type / Scope**: Transcript parsing, used only by `analyze`.
*   **Proposed Changes**: Per tool, a parser that streams a JSONL file and returns session ID, cwd, first and last timestamps, user-message count, and the format markers it relied on, using the field locations confirmed in V5. Unknown line types are skipped and counted. A file with no recognizable session ID or cwd returns a parse error. `index.go` combines both into a session list for a time range, assigns projects (first path segment below `code_root`), and excludes sessions whose cwd is outside `code_root`.

#### 15. `./internal/analyze/analyze.go` (Create)

*   **Type / Scope**: Analysis orchestration.
*   **Proposed Changes**: Implements the six steps of the Technical Plan. Creates `reports/<run-id>/` (`0700`), records the run through the socket (`run` message; if the collector is down, the run aborts with a message, because retros could not be recorded). Selects retro candidates (user messages > `retro_min_user_messages`, file mtime older than `retro_idle`, no `retros` row with `covered_size` equal to current size). Runs retros sequentially, then sub-runs sequentially, then the merge. Writes `run.json` with step outcomes. Exit status non-zero only if the merge failed.

#### 16. `./internal/analyze/bundle.go` (Create)

*   **Type / Scope**: Bundle export.
*   **Proposed Changes**: Writes `bundle/<project>/timeline.md` (git commands and hook records sorted by time, each line prefixed by its record ID), `bundle/<project>/sessions.md` (session ID, tool, times, user-message count, archive path, retro path or "pending"/"below threshold"), `bundle/unassigned/focus.md` (focus intervals derived from consecutive `focus_events` within an epoch; the last event of an epoch ends at the epoch end), and `bundle/gaps.md` (collector downtime, GNOME epochs gaps, repos with a local `core.hooksPath`, unparsed transcripts, pending sessions).

#### 17. `./internal/analyze/runner.go` (Create)

*   **Type / Scope**: CLI invocation.
*   **Proposed Changes**: `Run(kind, prompt, workdir, outputPath)` for `claude` (`claude -p <prompt> --allowedTools Read,Grep,Glob`, stdout to output file) and `codex` (`codex exec --sandbox read-only --output-last-message <outputPath> <prompt>`), using the flags confirmed in V2. Working directory is always inside `reports/<run-id>/`. Timeout 20 minutes per run. Captures stderr to `<outputPath>.log`.

#### 18. `./internal/analyze/prompts/retro.md`, `subrun.md`, `merge.md` (Create)

*   **Type / Scope**: Embedded prompt templates.
*   **Proposed Changes**: `retro.md` invokes `/retro` on one archived transcript path and asks for the findings as the final message. `subrun.md` names one bundle folder, the project directory (read-only), and asks for `findings.md` content: repeated effort with cited record IDs or transcript paths, proposed change, how to judge it; and to state when evidence is thin. `merge.md` reads all findings and `gaps.md`, deduplicates, adds cross-project patterns, labels focus-to-project links as inferences, and produces the report in the format of Goal 3.

#### 19. `./internal/install/install.go` (Create)

*   **Type / Scope**: Setup and removal.
*   **Proposed Changes**: `install`: copies the binary to `~/.local/bin/workflow-tracker`; copies hooks to `$XDG_DATA_HOME/workflow-tracker/hooks/`; sets global `core.hooksPath` and `trace2.eventTarget` (literal runtime path) only if unset or already equal, else stops and prints the existing values; installs and enables the systemd units; copies the GNOME extension to `~/.local/share/gnome-shell/extensions/` and prints the `gnome-extensions enable` command (enabling needs a Shell session reload); checks that `~/.claude/skills/retro` and `~/.agents/skills/retro` exist and warns if not. `uninstall`: reverses each step only where the current value is the tracker's; leaves data in place.

#### 20. `./assets/systemd/workflow-tracker.service`, `workflow-tracker-analyze.service`, `workflow-tracker-analyze.timer` (Create)

*   **Type / Scope**: systemd user units.
*   **Proposed Changes**: Collector service: `ExecStart=%h/.local/bin/workflow-tracker collect`, `Restart=on-failure`, `WantedBy=default.target`. Analyze service: oneshot, `ExecStart=... analyze --since "7 days ago"` resolved by the binary. Timer: `OnCalendar=Sun 22:00`, `Persistent=true` (runs a missed week at next start).

#### 21. `./gnome-extension/workflow-tracker@erlonl/metadata.json`, `extension.js` (Create)

*   **Type / Scope**: GNOME Shell 46 extension (ES modules).
*   **Proposed Changes**: `metadata.json`: `shell-version: ["46"]`. `extension.js`: on `enable`, adds a panel icon (`PanelMenu.Button` with a symbolic system icon; dimmed with a warning icon when disconnected), connects to `collector.sock` with `Gio.SocketClient` asynchronously, sends `hello`, then a `focus` record for the current focus window's app ID (`Shell.WindowTracker.get_window_app`), then one per `global.display` `notify::focus-window` change where the app ID differs from the last sent value. Sequence numbers restart per connection. Unacknowledged records are kept in a queue of at most 100 and dropped oldest-first; on disconnect, retries every 10 seconds with no blocking calls. On `disable`, disconnects signals, closes the socket, removes the icon. Window titles are never read.

#### 22. Tests (Create)

*   **Type / Scope**: Go unit and integration tests.
*   **Proposed Changes**:
    *   `internal/redact/redact_test.go` — URL userinfo, `-c http.extraHeader=...`, `credential.helper`, non-matching args unchanged.
    *   `internal/protocol/protocol_test.go` — line limit, version check, missing fields.
    *   `internal/collector/trace2_test.go` — replays `testdata/trace2/*.jsonl` (recorded in V4): kept inside root, dropped outside, incomplete command flushed.
    *   `internal/collector/copier_test.go` — temp source folder: new file, append, shrink → `.v2`, deleted source keeps archive.
    *   `internal/collector/server_test.go` — ack only after commit; epoch closed on disconnect.
    *   `internal/transcripts/*_test.go` — fixtures from V5; unparsed file reported, not dropped.
    *   `internal/analyze/bundle_test.go` — seeded database → expected bundle files (golden files under `testdata/bundle/`).
    *   `internal/hookclient/hookclient_test.go` — exits 0 and prints nothing when the socket is absent.
    *   `internal/analyze/runner_test.go` — runner with a fake CLI script on `PATH` that records its args.

#### 23. `./docs/research/mvp-verification.md` (Create)

*   **Type / Scope**: Documentation.
*   **Proposed Changes**: Results of V1–V5 with dates and tool versions.

#### 24. `./specs/001-gnome-activity-capture.md` (Modify)

*   **Type / Scope**: Documentation.
*   **Proposed Changes**: Status note: the MVP implements focus changes only (no window lifecycle records), app ID only (titles not collected), NDJSON framing as specified in this design, and a two-state static icon instead of the animated health indicator. Remaining proposals stay labeled as future work.

#### 25. `./README.md` (Modify)

*   **Type / Scope**: Documentation.
*   **Proposed Changes**: Replace the "EGM workflow has not been started" line with a link to the finalized design; add build, install, uninstall, and `analyze` usage; state what is captured and where data lives.

#### 26. `./docs/research/agent-and-git-activity.md`, `./docs/research/analysis-execution.md` (Modify)

*   **Type / Scope**: Documentation.
*   **Proposed Changes**: Status lines only: agent capture is now transcript copying (hooks not used); analysis input is an exported bundle (MCP not used); daily analysis replaced by weekly plus manual. No other content changes.

### Verification Plan

1.  **Step 0** checks V1–V5 recorded; any failure resolved with the author before dependent work.
2.  **Automated**: `make lint test` passes; tests listed in item 22.
3.  **Manual end-to-end, on the author's desktop**:
    *   `make install`; enable the extension and log out/in; panel icon shows connected; `workflow-tracker status` shows an open GNOME epoch.
    *   Stop the collector: icon shows disconnected within 10 seconds; start it: reconnects, new epoch.
    *   In a project under `~/Documents/Code/`: commit, amend, a rejected push (to a read-only remote), and a checkout. Confirm `git_commands` rows with exit codes and matching `git_hook_records` joined by `sid`. Run `git status` in `/tmp`: no row.
    *   In a repo with husky or another local `core.hooksPath`: commit works unchanged; repo appears as Trace2-only in the next bundle.
    *   A repo with its own `.git/hooks/pre-commit` that fails: commit still fails as before.
    *   Run one Claude Code and one Codex session with more than 3 prompts; wait 15 minutes; confirm `transcript_files` rows and archive copies with `0600`.
    *   `workflow-tracker analyze --since <yesterday> --runner claude`, then again with `--runner codex`: retros created once per session (second run creates none unless a transcript grew); `report.md` cites record IDs that exist in the bundle; tracker sessions do not appear in the next run's session index.
4.  **Weekly timer**: `systemctl --user list-timers` shows the next Sunday run; after it fires, a new `analysis_runs` row exists.
5.  **Uninstall**: `workflow-tracker uninstall` restores global Git config to unset, removes units and extension, keeps `~/.local/share/workflow-tracker/`.

## Additional Resources

- [GNOME activity capture](./specs/001-gnome-activity-capture.md) — D001 and D002 accepted.
- [Agent and Git activity research](./docs/research/agent-and-git-activity.md) — source capabilities and limits for agent and Git capture.
- [Analysis execution research](./docs/research/analysis-execution.md) — verified CLI capabilities for non-interactive analysis.
- [Earlier broad-scope draft](./docs/archive/design_draft_broad_mvp.md) — archived; its browser, editor, GitHub, and evaluation sections are out of scope.
- Research on browser state, editor activity, Zed focus, and revision storage in [docs/research/](./docs/research/) — retained for reference; out of MVP scope.

---

*Drafted with EGM*
