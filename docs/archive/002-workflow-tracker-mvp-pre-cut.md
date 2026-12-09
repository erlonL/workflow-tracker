# Workflow Tracker

- **Author:** erlonL
- **Status:** Approved design, 2026-12-08. Revised the same day after the EGM review ([consolidated report](../consolidated_review_report.md), [resolution](../goldfish_review_report.md)). Implementation not started.
- **Date:** 2026-12-08
- **Input:** The author's scope reduction, agreed in an EGM drafting session on 2026-12-08: "track my development workflow, log it, then later have an agent be insightful on how I can improve, having the context of my projects." The earlier broad-scope draft is archived at [docs/archive/design_draft_broad_mvp.md](../docs/archive/design_draft_broad_mvp.md).

## Overview

Workflow Tracker keeps a local record of how the author develops software. An AI agent can later read that record together with the projects themselves and suggest concrete ways to work with less repeated effort.

The MVP records three things for projects under `~/Documents/Code/`:

1. **Coding-agent sessions:** the author's prompts and the agent's responses in Claude Code and Codex, with the project directory and timestamps.
2. **Git activity:** the git commands run in those projects (including failed ones) and the commits they produced.
3. **Desktop focus:** which application had focus, and when. This is captured by the GNOME Shell extension from [spec 001](./001-gnome-activity-capture.md). It measures focus intervals, not active time.

Spec 001 is still a Draft. Two of its decisions are accepted and kept here: desktop focus is captured by a GNOME Shell extension (D001), and the extension reports to the collector over a per-user Unix socket (D002). Spec 001's other proposals, window lifecycle records and a health indicator, are narrowed by this design.

Once a week, and whenever the author asks, an analysis job runs. An installed Claude Code or Codex CLI first condenses each long agent session into a short summary (a *retro*). It then reads those summaries, a Git and focus timeline, and the project files, and writes a Markdown report with improvement suggestions. Each suggestion cites the records that support it.

Everything else in the earlier draft is outside the MVP; see [Non-Goals](#non-goals).

## The Problem

The author directs most development work through coding agents, across several projects. The useful information about that work is spread across agent transcripts, Git repositories, and the author's memory: what was asked, what had to be corrected, which instructions were repeated, and how long a task took.

Some of it already exists but is not kept. Claude Code deletes local transcripts after 30 days by default, and Codex session files are not organized per project. Git records what was committed, but not the conversation that produced it. Neither records which application the author was working in.

Without a retained, project-linked record, an improvement agent has to rely on recollection or give generic advice. With one, it can point to a specific repeated pattern and propose a fix. For example, it might find the same project rule re-explained to an agent in five sessions and propose a project instruction file or a reusable skill.

## Goals

### 1. Keep a local record of development activity

For projects under `~/Documents/Code/`, retain the following in local storage:

| Source | Retained information |
| --- | --- |
| Claude Code and Codex sessions | Author prompts, agent responses, session identity, project directory, and timestamps. Tool output is kept too, because transcripts are copied verbatim. Only sessions whose working directory is under `~/Documents/Code/` are copied. |
| Git repositories | Git commands captured live as they run, including failed attempts such as rejected pushes and aborted rebases. Commits (hash, author, time, message, changed paths) are read from the repository at analysis time. |
| GNOME desktop | Focused-application intervals: application ID, start time, and end time. Locked or idle time is not removed. |

Retained records must outlive their sources: a transcript that its tool prunes after the tracker copied it stays in the tracker's history. Periods when a source was not being recorded must show up as gaps, not as inactivity.

There is one known exception. If the collector is down for more than 30 days, Claude Code may prune transcripts before the tracker copies them, and those transcripts cannot be recovered. The analysis warns about that interval (see [Failure Behavior](#failure-behavior)).

### 2. Connect activity to projects

Associate each record with a project under `~/Documents/Code/` when the source states one, such as an agent session's working directory or a repository path. Records with no stated project stay unassigned. The tracker does not guess a project from timing alone.

Project context (goals, specifications, instruction files, documentation) is read from the project directories at analysis time. It is not copied into the tracker.

### 3. Produce evidence-backed improvement suggestions weekly and on request

Each week, or when the author starts an analysis, an installed Claude Code or Codex CLI reads the retained record for a chosen period and the relevant project files, then writes a Markdown report. Suggestions target repeated effort:

- instructions re-explained across sessions
- recurring corrections
- repeated manual steps between tools
- work that stalls between sessions

Each suggestion names the records that support it, the change it proposes (for example, an instruction-file addition or a skill draft), and how the author could tell whether it helped. The tracker does not apply suggestions.

## Non-Goals

- Browser capture of any kind (pages, URLs, snapshots).
- Editor integrations or per-document timing (Zed, VSCode, Orca, Obsidian).
- GitHub API polling, Actions results, or milestone tracking.
- Watching project files for changes outside Git.
- Persisting workflow groups (named sets of related sessions from the earlier draft) or tracking recommendations over time.
- Measuring whether the author's productivity improved.
- Installing generated skills, editing projects, or launching agents automatically.
- Platforms other than GNOME/Ubuntu.
- Monitoring anyone other than the author.

## Open Questions

- **Retro from non-interactive runs:** gated by Step 0 check V1. `/retro` is marked `disable-model-invocation: true`, and it is not yet verified that `claude -p` and `codex exec` can call it.

## Selections

These selections come from the earlier draft, from spec 001, and from the 2026-12-08 scope reduction and review. The mechanisms are described in [Proposed Architecture](#proposed-architecture).

| Decision | Selection |
| --- | --- |
| Collector language | Go. |
| Storage | Local SQLite through the pure-Go driver `modernc.org/sqlite` (no cgo). |
| Desktop capture | GNOME Shell extension (spec 001, D001). |
| Desktop connection | Per-user Unix domain socket (spec 001, D002), carrying NDJSON messages. |
| Project boundary | Projects under `~/Documents/Code/`. The project is the first directory below that root. |
| Retention | Keep all captured in-scope history. No age-based deletion. |
| Analysis runtime | Installed Claude Code or Codex CLI, run as a separate non-interactive job. |
| Agent session capture | Every 15 minutes, the collector copies transcripts whose working directory is under the root into an archive, verbatim. No agent-side hooks. |
| Git capture | Global Git Trace2 tracing of every git command, plus tracker hooks registered per repository. |
| Collector process | One long-running Go collector, run as a systemd user unit. It is the only SQLite writer. |
| Focus detail | Application ID and focus intervals only. No window titles are sent, stored, or logged. Focus is linked to projects only by time, and that link is labeled as an inference. |
| Capture indicator | A static top-panel icon with two states: connected to the collector, or not. No per-source health display. |
| Analysis input | An exported Markdown bundle. The agent reads files only: no MCP server, no database access. |
| Run splitting | One sub-run per project with activity, one sub-run for unassigned focus data, then a merge run. This costs more runs than a single pass, even for small weeks. |
| Report location | `~/.local/share/workflow-tracker/reports/<run-id>/`. Nothing is written into project folders or the Obsidian vault. |
| Analysis runner | `--runner claude\|codex` per run, with the default taken from config. Sessions from both tools are always analyzed. |
| Analysis trigger | A weekly systemd timer (Sunday 22:00) plus manual runs. A missed week runs at the next timer start. |
| Session retros | Long, finished sessions are summarized by the author's `/retro` skill, so the analysis reads retros instead of whole transcripts. |

## Proposed Architecture

### Terms

- **Epoch:** one continuous connection of the GNOME extension to the collector.
- **Retro:** a short Markdown summary of one finished agent session, produced by running the author's `/retro` skill (`~/.agents/skills/retro/SKILL.md`, from `mattpocock/skills` at commit `9169c92`, with its dependency `writing-for-agents`) on the archived transcript.
- **Trace2 event:** one JSON line from Git Trace2, git's built-in tracing.
- **Hook record:** one message sent by a tracker git hook each time it runs.
- **Bundle:** the Markdown files exported for one analysis run.
- **Record ID:** a stable ID that bundle lines carry so reports can cite them. See [Data model](#data-model).
- **NDJSON:** newline-delimited JSON, with one JSON object per line.

### Components and Data Flow

The MVP has three pieces of software, plus three systemd user units:

- One Go binary, `workflow-tracker`. It runs as the collector and also provides the `analyze`, `install`, and `register` commands.
- A GNOME Shell extension.
- Git hook scripts that are registered per repository.

The three units are the collector service, the analysis service, and the analysis timer.

```mermaid
flowchart LR
    subgraph Sources
        GNOME[GNOME Shell extension<br/>app ID focus changes]
        GIT[git commands<br/>Trace2 JSON lines]
        HOOKS[Tracker git hooks<br/>registered per repository]
        CL[~/.claude/projects/**/*.jsonl]
        CX[~/.codex/sessions/**/*.jsonl]
        REPOS[Project repositories]
    end
    subgraph Collector[workflow-tracker collector - systemd user service]
        SOCK[collector.sock<br/>NDJSON, acknowledged]
        T2[trace2.sock<br/>raw JSON lines]
        COPY[Transcript copy job<br/>every 15 min, cwd under root only]
        DB[(tracker.db SQLite)]
    end
    ARCH[transcripts/ archive]
    GNOME -- focus messages --> SOCK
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
        RETRO[/retro per finished session/]
        EXP[Export bundle]
        SUB[Sub-run per project + one for unassigned focus]
        MERGE[Merge run]
    end
    RETROS[retros/]
    ARCH --> RETRO
    RETRO --> RETROS
    DB --> EXP
    RETROS --> EXP
    REPOS -- git log --> EXP
    EXP --> SUB --> MERGE --> REPORT[reports/run-id/report.md]
```

All tracker data lives under `~/.local/share/workflow-tracker/`: `tracker.db`, `transcripts/`, `retros/`, and `reports/`. Both sockets live under `$XDG_RUNTIME_DIR/workflow-tracker/`. All of these are owner-only.

### Collector

The collector is the only process that writes `tracker.db`. It runs three independent loops, each with its own error handling, so a failure in one does not stop the others:

1. **Socket (`collector.sock`)**: the spec 001 connection. The GNOME extension sends focus messages and receives a connected state. Tracker git hooks send one hook record per run. Each message is validated, written to SQLite in a transaction, and acknowledged after the commit. The message format is in [Socket protocol](#socket-protocol-collectorsock).
2. **Trace2 socket (`trace2.sock`)**: accepts git's raw Trace2 event stream. Git sends one JSON object per line and expects no reply. The collector assembles each top-level git command from its `start`, `def_repo`, `cmd_name`, and `exit` events, joined by Trace2 session ID. It keeps the command when its repository worktree is under `~/Documents/Code/`. When the command has no repository, it uses the process working directory instead. Everything else is discarded on arrival.
3. **Transcript copy job**: every 15 minutes, lists `~/.claude/projects/**/*.jsonl` and `~/.codex/sessions/**/*.jsonl`. For each new or changed file, it reads lines until it finds the first working-directory field. The location of that field is confirmed in Step 0 check V5. Only files whose working directory resolves under `~/Documents/Code/` are copied into `transcripts/`, mirroring the source path. Skipped files are counted in `status`.
   - If a source file was rewritten instead of appended to, the earlier archive copy is kept as a separate version.
   - A source file that disappears (pruned by its tool) keeps its archive copy.
   - The job records each copy in SQLite (source path, archive path, size, modification time, copy time). Apart from the working-directory field, it does not parse transcript content.

The collector records its own start and stop times. Analysis treats time when the collector was not running as a gap for Git and focus data. Transcripts are copied on the next start, so for them the gap is a delay, not a loss (except for the 30-day pruning case). Time when the GNOME extension was not connected is a gap for focus data.

### Git Capture

Git capture has two parts.

- **Trace2 (global):** `workflow-tracker install` sets the global `trace2.eventTarget` to the literal path of `trace2.sock`. Git does not expand environment variables in config values, so the installer writes the actual runtime directory, for example `/run/user/1000`. Every git process on the machine connects to the socket, and the collector discards commands outside `~/Documents/Code/`. When the socket is absent, git drops events silently and runs normally.
- **Hooks (per repository):** `workflow-tracker register [<repo>]` (default: the current repository) installs five tracker hooks into the repository's shared hooks folder, `$(git rev-parse --path-format=absolute --git-common-dir)/hooks/`. Linked worktrees use the same folder. The five hooks are `post-commit`, `post-merge`, `post-rewrite`, `post-checkout`, and `pre-push`.
  - If a hook file of the same name already exists, it is renamed to `<name>.pre-workflow-tracker`. The tracker hook runs it afterwards with the same arguments and stdin, and exits with its status.
  - Every other hook in the repository, such as `pre-commit` or `commit-msg`, is left untouched and keeps working.
  - Each tracker hook file carries the marker line `# workflow-tracker hook v1` and the absolute path of the binary, both written at register time.
  - `unregister [<repo>]` removes the marked files and restores the renamed originals.
  - `register` refuses repositories outside `~/Documents/Code/`. It also refuses repositories that set a local `core.hooksPath` (husky, pre-commit), which stay Trace2-only.

Each hook sends one hook record to the collector: the hook name, the repository path, `GIT_TRACE2_PARENT_SID`, and the hook's own arguments and stdin (for example, the refs `pre-push` was asked to update). A failure to reach the collector never changes the exit status and never blocks git for more than the hook client's 500 ms deadline.

Trace2 alone answers which command ran, where, when, and whether it exited successfully. Hooks add what the command produced: the new commit, the rewritten commits, and the refs a push attempted. A push counts as successful when the push command exited 0. Git has no hook that reports which refs the remote accepted. Commit details (author, message, changed paths) are read with `git log` when the bundle is exported, so they also cover unregistered repositories and commits made while the collector was down.

The installer does not overwrite an existing global `trace2.eventTarget` that it did not set. It prints what it found. `gaps.md` lists repositories under the root that had git commands in the period but no tracker hooks.

Arguments are stored with three kinds of values removed: URL credentials, the values of `http.*` and `credential.*` config options, and commit message values. The exact rules are in [redact.go](#11-internalredactredactgo-create).

### Analysis Run

`workflow-tracker analyze [--since YYYY-MM-DD] [--until YYYY-MM-DD] [--runner claude|codex]` analyzes the window `[since, until)` in local time.

- `--until` defaults to now.
- Without `--since`, the window starts at the `until` of the newest successful run (from its `run.json`), or 7 days ago when there is none. This way a late or missed week is still covered.
- A window longer than 14 days is shortened to the most recent 14 days, and the skipped start is noted in `gaps.md`.
- The weekly timer calls `analyze` with no dates.

`analyze` opens SQLite read-only and writes only files, under `reports/<run-id>/` and `retros/`. It does not need the collector to be running. It runs these steps:

1. **Snapshot:** uses the transcript archive and SQLite as they are. The archive is at most 15 minutes behind, and sessions that recent are skipped by the 2-hour retro cutoff anyway.
2. **Index sessions:** parses the archived transcripts that overlap the window. For each session it records the session ID, tool, working directory, start and end times, and user-message count. Parsing is per tool. A file that fails to parse is listed in the bundle as unparsed, with its path, rather than dropped. The tracker's own CLI runs are excluded because their working directory is under `reports/`, outside `~/Documents/Code/`.
3. **Retros:** a session gets a retro when it has more than 3 user messages, has been unchanged for at least 2 hours, and has no retro for its current size.
   - For each such session, the selected CLI runs non-interactively inside `reports/<run-id>/` with a prompt that invokes `/retro` on the archived transcript path.
   - The runner captures the CLI's final message, and the tracker writes it to `retros/<tool>/<session-id>/<covered-size>.md`. A retro is done when that file exists. When a transcript grows, a new retro is made, and earlier retros are kept.
   - A failed retro is listed in `gaps.md` and retried on the next run.
   - Sessions changed within the last 2 hours are listed in `gaps.md` as pending.
4. **Export:** writes `reports/<run-id>/bundle/` in three parts:
   - one folder per project, holding its timeline (git commands, hook records, and commits from `git log`, each with a record ID) and its session index (with retro paths);
   - an `unassigned/` folder holding focus intervals;
   - `gaps.md`.
5. **Sub-runs:** one CLI run per bundle folder.
   - Each sub-run reads its folder, the retros it lists, and the project directory.
   - It does not read whole archived transcripts. It may Grep a transcript to quote a cited passage. Sessions below the retro threshold are short and may be read directly.
   - Its final message is captured as `findings.md`: candidate improvements, each citing record IDs or transcript paths.
6. **Merge:** one CLI run reads every `findings.md` and `gaps.md`, and its final message becomes `reports/<run-id>/report.md`.
   - Each suggestion states the repeated effort, the cited evidence, the proposed change, and how to tell whether it helped.
   - Suggestions that connect focus time to a project are labeled as inferences.
   - Afterwards, `analyze` checks every cited ID against the bundle and lists the ones that do not match.

If the window has no records, `analyze` writes a one-line report and starts no CLI. A failed sub-run is listed in the report, and the merge runs with the findings that exist.

CLI runs cannot edit files or run commands. They can read files the author can read, unless the flags confirmed in V2 narrow this. Transcripts can contain injected instructions, so denying write and shell tools is the safety boundary.

### Project Association

A record belongs to a project when it carries a working directory or repository path under `~/Documents/Code/`. Paths are resolved with `realpath` before the comparison, and the project is the first directory below the root.

- Claude Code and Codex sessions use the first working directory recorded in the transcript.
- Git records use the repository path. Commits from `git log` take their repository's project.
- Focus records carry no path and stay unassigned.

Nested repositories get no special handling in the MVP. A linked worktree outside `~/Documents/Code/` is outside the boundary.

## Risks & Mitigations

### Privacy and Security

- Copied transcripts include tool output and may include secrets that an agent read. All tracker data is owner-only: `0700` directories, and `0600` files including `tracker.db` and its `-wal` and `-shm` files. It never leaves the machine except as content that the selected analysis CLI sends to its model provider.
- No window titles, keystrokes, or mouse positions are captured.
- Git arguments are stored with URL credentials, `http.*` and `credential.*` config values, and commit message values removed.
- Analysis sends retros, bundle files, project files, and quoted transcript passages to the model provider behind the selected CLI. This matches the exposure of using those CLIs on the same projects. However, analysis reads more history at once, and it runs unattended.
- Transcripts and project files can contain injected instructions. CLI runs are denied write and shell tools (V2), which limits what an injected instruction can do.

### Failure Behavior

| Failure | Effect | Visible as | Mitigation |
| --- | --- | --- | --- |
| Collector stopped or crashed | Trace2 events and hook records dropped. Transcripts copied on next start. | Gap in `gaps.md`; panel icon disconnected | systemd `Restart=on-failure`; each loop recovers from panics |
| GNOME extension disabled or Shell restarted | Focus messages missing | Gap in `gaps.md`; no icon | None needed; the gap is visible |
| Focus message rejected or not acknowledged | Connection closed; messages since the last ack lost | The epoch ends, shown as a gap | The extension reconnects every 10 seconds |
| Repository not registered, or has a local `core.hooksPath` | No hook records for it | Listed as Trace2-only in `gaps.md` | Run `workflow-tracker register` |
| Commit later rebased or amended, or repository moved | Commit missing from `git log` | The Trace2 command is still listed | None in the MVP |
| Transcript format changed | Session indexing fails for those files | Listed as unparsed; raw copies kept | Update the parser; the archive is unaffected |
| Collector down for more than 30 days | Claude Code transcripts may be pruned before they are copied | `gaps.md` warns for that interval | `status` shows the last copy time |
| CLI run fails or times out | Missing retro or findings for that part | Listed in the report and `gaps.md` | A failed retro is retried on the next run |

### Scale Limits

- Claude Code prunes transcripts after 30 days by default. The tracker copies them only while the collector runs.
- The archive, retros, and database grow without deletion.
- Each retro-eligible session costs one model call, plus another each time it grows. Each run costs one sub-run per active project plus one merge.

## Alternatives Considered

All decisions below were made by the author on 2026-12-08. Entries marked "after review" were decided during the EGM review. Where no reason was recorded, the entry records the trade-off that was presented when the option was declined; it is not a stated rationale.

### Scope

- **Broad MVP** (archived draft: browser semantic YAML, Zed accessibility timing, editor integrations, GitHub polling, workflow groups, outcome measurement). Rejected by author: it opened too much scope and depended on unverified hypotheses before the core record-and-analyze loop existed.
- **Existing logs only** (no daemon; copy transcripts and Git history). Rejected by author. Presented trade-off: loses where time went across applications.
- **Logs plus browser visits.** Rejected by author. Presented trade-off: needs an extension and native host, and dev-site filtering can leak unrelated browsing.

### Language, storage, and runtime

- **Python collector.** Not chosen: the collector is long-running, and a single static binary is simpler to install.
- **Flat JSONL files instead of SQLite.** Not chosen: analysis needs time-range queries across sources.
- **`mattn/go-sqlite3` (cgo).** Rejected after review: it needs gcc and cgo builds. The pure-Go driver is simpler to build and maintain, and SQLite speed does not matter at this write rate.
- **Age-based retention.** Not chosen: the point is history that outlives tool pruning.
- **Direct model API calls for analysis.** Not chosen: they would duplicate the CLIs' file tools and authentication.

### Agent session capture

- **Live hooks only.** Rejected by author. Presented trade-off: no backfill, no intermediate messages, and gaps when hooks are disabled or untrusted.
- **Hooks plus history reconciliation** (earlier selection). Rejected by author. Presented trade-off: two paths per tool, deduplication rules, and an import cutoff.
- **Archive every session on the machine.** Rejected after review: sessions outside the project boundary, which may hold secrets, would be kept forever.

### Retro timing and purpose

- **After each session ends** and **nightly batch.** Rejected by author. Presented trade-off: both spend tokens on sessions that may never be analyzed.
- **No retros; sub-runs read transcripts directly.** Rejected after review: the author does not want whole transcripts passed to the analysis, because that would take too long.

### Git capture

- **Read history on sync** and **history plus reflog.** Rejected by author. Presented trade-off: neither records failed commands or pushes. The author amended Goal 1 to include live command attempts and failures.
- **Trace2 spool directory.** Rejected by author. Presented trade-off: it survives collector downtime, but creates many small files that grow while the collector is down.
- **Global `core.hooksPath`** (earlier selection). Rejected after review: git then ignores every repository hook outside the tracker's five, such as `pre-commit` and `commit-msg`. Replaced by per-repository registration.
- **No hooks, read repository state after Trace2 events.** Rejected by author. Presented trade-off: can record the wrong commit if another command runs in between, and gives no per-ref push intent.

### Collector process

- **Separate timer command for transcript copying.** Rejected by author. Presented trade-off: isolates copier failures from live intake, but needs two SQLite writers and two units.
- **Collector plus on-demand sync from `analyze`.** Rejected by author. Presented trade-off: adds a control message for at most 15 minutes of freshness.
- **`analyze` writes its records through the collector socket** (earlier selection). Rejected after review: the weekly job then fails whenever the collector is down. `analyze` writes files only.

### Focus detail

- **Titles for development apps only** and **all titles.** Rejected by author. Presented trade-off: titles link focus to projects, but terminal titles can show secrets, and other titles carry private content to the analysis model.

### Capture indicator

- **Defer the indicator.** Rejected by author. Presented trade-off: capture failure is noticed only in the next report.
- **Full animated health indicator** (spec 001 as written). Rejected by author. Presented trade-off: requires health fields, freshness thresholds, and partial-failure display.

### Analysis input

- **Read-only SQLite access** and **read-only MCP tools** (earlier selection). Rejected by author. Presented trade-off: SQLite makes the schema an agent-facing interface; MCP adds a server, tool schemas, and per-CLI configuration.

### Analysis trigger and size

- **On request only.** Rejected by author. Presented trade-off: easy to forget, so periods accumulate.
- **Daily plus on request** (earlier selection). Rejected by author. Presented trade-off: the highest recurring cost, and one day often shows too little repetition.
- **Index with on-demand reads** and **hard size cap.** Rejected by author. Presented trade-off: the agent may skim past patterns, and a cap produces no report for heavy weeks.
- **Single pass with one runner.** Considered after review. The author kept split runs and both runners.

### Runner and report location

- **Claude Code only** and **Codex only.** Rejected by author. Presented trade-off: one CLI to verify, but no choice per run.
- **Obsidian vault folder** and **per-project folders.** Rejected by author. Presented trade-off: vault sync can carry prompts to a cloud service, and per-project folders need `.gitignore` entries and split the report.
- **Tracker-owned retro variant** and **editing `/retro` itself** (to drop the missing `writing-for-agents` step). Rejected by author; the missing skill was installed instead.

## Detailed Implementation Plan

Target environment, as recorded on 2026-12-08 (Step 0 re-checks behavior, not versions): Ubuntu 24.04, GNOME Shell 46 (ES-module extensions), Git 2.43, Go 1.27, Claude Code 2.1.339, codex-cli 0.167.0. SQLite driver: `modernc.org/sqlite` (pure Go, driver name `sqlite`). Go module path: `github.com/erlonL/workflow-tracker`. No other third-party Go dependencies.

### Step 0: Verification checks (before any product code)

The first action is to create `docs/research/mvp-verification.md`. Each check runs by hand, and its result and exact command lines are recorded in that file. A failed check returns to the author before the step that depends on it is built.

| Check | Method | Blocks step |
| --- | --- | --- |
| V1 `/retro` from non-interactive runs | Run `claude -p "/retro <archived transcript path>"` and `codex exec "/retro <path>"` in a scratch folder. Confirm the skill loads despite `disable-model-invocation: true`, reads the given file, and returns its findings as the final message. Record the prompt syntax that works for each CLI. | Analysis step 3 (retros) |
| V2 Runner flags | For each CLI, confirm: (a) the exact flags that deny Write, Edit, shell, and web tools. Claude: `--disallowedTools` or `--tools`, whichever exists in 2.1.339; `--allowedTools` only auto-approves. Codex: `--sandbox read-only`, plus `--skip-git-repo-check` if it is needed outside a git repository. (b) Whether reads outside the working directory are allowed, and the flag that adds the project and archive directories (for example `--add-dir`). (c) That the final message is available on stdout (Claude) or through `--output-last-message <file>` (Codex). (d) The absolute paths of `claude` and `codex`. | Runner (item 17) |
| V3 Hook session ID | In a scratch repository with a registered tracker hook that prints `GIT_TRACE2_PARENT_SID`, confirm the value is set and matches the `sid` prefix in the Trace2 events for the same command. If it is absent, hook records keep a null `sid`, and the bundle joins them to the nearest Trace2 command in the same repository within 5 seconds, marked `(approx)`. | Git join |
| V4 Trace2 socket | With `GIT_TRACE2_EVENT=af_unix:stream:<path>` and a test listener: confirm one JSON object per line; record the key names for argv, time, worktree, command name, and exit code; record the `sid` format of child processes. Save sample streams to `internal/collector/testdata/trace2/`. Also confirm three behaviors: git runs normally when the socket is absent; git does not hang when the listener accepts but never reads; `GIT_TRACE2_EVENT=0` suppresses a `trace2.eventTarget` set in global config. | Trace2 loop |
| V5 Transcript fields | From five real files per tool, confirm where Claude Code JSONL and Codex session JSONL store the session ID, working directory, timestamps, and user-message entries in the installed versions. Record the directory layout, including whether subagent transcripts are separate files. Save trimmed, secret-free copies to `internal/transcripts/testdata/{claude,codex}/`. | Copier filter, session index |

### Phases

Each phase ends in a state that builds and passes `make lint test`.

1. **Core libraries:** items 1, 2, 4, 5, 6, and 11, with their tests. *Checkpoint:* `make lint test` passes.
2. **Collector:** items 3 (`collect`, `status`), 7, 8, 9, and 10, plus the collector unit from item 20. *Checkpoint:* a test client gets acks, and its rows appear. `git status` under the root produces a `git_commands` row, and `git status` in `/tmp` does not.
3. **Git hooks:** items 12 and 13, plus `register`, `unregister`, and the Trace2 config steps of item 19. *Checkpoint:* a commit in a registered scratch repository produces a joined hook record, and that repository's original `pre-commit` still runs.
4. **GNOME extension:** item 21. *Checkpoint:* the manual connect and reconnect checks in the Verification Plan pass.
5. **Analysis:** items 14 to 18, the analyze unit and timer from item 20, and the rest of item 19. *Checkpoint:* `analyze` on a seeded data folder writes a report whose record IDs all exist in the bundle.
6. **Documentation:** items 23 to 26.

### Data model

`internal/store/schema.sql` is applied at collector start, with `PRAGMA user_version` as the schema version. A mismatch with a newer version stops the collector with a message. The writer connection runs `PRAGMA journal_mode=WAL`, `busy_timeout=5000`, and `foreign_keys=on` after opening. The collector is the only writer. `analyze` opens `file:<path>?mode=ro`.

| Table | Columns (all times UTC, RFC 3339 with milliseconds) |
| --- | --- |
| `collector_runs` | `id`, `started_at`, `stopped_at`. `stopped_at` stays null until a clean stop. A row with a null `stopped_at` found at startup marks a crash, with an unknown end time. |
| `source_epochs` | `id`, `source` (`gnome`), `started_at`, `ended_at`, `end_reason` (`disconnect`, `collector_stop`, `unknown`) |
| `focus_events` | `id`, `epoch_id`, `seq`, `observed_at`, `app_id`. `app_id` is null when no window has focus, and `unknown` when a focused window has no app. Unique on (`epoch_id`, `seq`). |
| `git_commands` | `id`, `sid`, `repo_path`, `cwd`, `argv_redacted` (JSON array), `cmd_name`, `started_at`, `ended_at`, `exit_code` |
| `git_hook_records` | `id`, `hook`, `sid` (from `GIT_TRACE2_PARENT_SID`, nullable), `repo_path`, `args_redacted` (JSON array), `stdin_redacted`, `truncated`, `head_after`, `observed_at` |
| `transcript_files` | `id`, `tool` (`claude`/`codex`), `source_path`, `archive_path`, `version`, `size`, `mtime`, `copied_at`, `source_missing_since` |

Each table has an index on its time columns.

Bundle record IDs are `<prefix>-<id>`: `f-` focus_events, `g-` git_commands, `h-` git_hook_records, `t-` transcript_files, and `c-<short-hash>` for commits read from `git log`. Retros and `run.json` are files, not tables (see [File formats](#file-formats)).

### Socket protocol (`collector.sock`)

Messages are NDJSON in UTF-8, at most 64 KiB per line. Every client message has the form `{"v":1,"type":...,"id":<client-unique string>, ...}`.

Replies:

- `hello` gets `{"v":1,"type":"status","connected":true}`.
- Every other message gets `{"v":1,"type":"ack","id":...}` after the SQLite commit, or `{"v":1,"type":"error","id":...,"reason":...}`.
- Invalid JSON, or a line over 64 KiB, gets an `error` with a null `id`, and the connection is closed.
- An unknown `type`, a missing field, or a wrong `v` gets an `error`, and the connection stays open.

| Type | Sender | Payload |
| --- | --- | --- |
| `hello` | extension, hook client | `source` (`gnome`/`git-hook`). For `gnome`, the collector opens a new `source_epochs` row and closes any open one as `unknown`. |
| `focus` | extension | `seq` (starts at 1 after each `hello`), `observed_at`, `app_id` (string, `unknown`, or null). A `seq` other than the previous value plus 1 gets an `error`. |
| `hook` | hook client | `hook`, `sid` (nullable), `repo_path`, `args`, `stdin`, `truncated`, `head_after`, `observed_at` |

### File formats

- **Timeline line** (`bundle/<project>/timeline.md`): `<record-id> | <local time> | <kind> | <summary>`, sorted by time. Example: `g-42 | 2026-12-08 14:03 | git push | exit 1 | repo=another-project`. A commit line: `c-1a2b3c4 | 2026-12-08 14:01 | commit | <author> | <subject> | <changed paths>`.
- **Session line** (`bundle/<project>/sessions.md`): `<tool>:<session-id> | <start>–<end> | <user messages> | <retro path, or "pending", or "below threshold"> | <archive path>`.
- **Focus line** (`bundle/unassigned/focus.md`): `f-<id> | <start>–<end> | <app_id>`.
- **`gaps.md`:** one section per kind: collector downtime (with the 30-day pruning warning where it applies), GNOME epoch gaps, Trace2-only repositories, unparsed transcripts, pending sessions, failed retros, and a shortened window.
- **`findings.md`:** `## Finding: <title>`, followed by the bullets `Evidence:` (record IDs or transcript paths), `Repeated effort:`, `Proposed change:`, `How to tell if it helped:`, and `Confidence: high|low`.
- **`report.md`:** the same fields for each suggestion, followed by `## Gaps` and, when needed, `## Unverified citations`.
- **`run.json`:** `run_id` (`YYYYMMDD-HHMMSS`), `since`, `until`, `runner`, `started_at`, `ended_at`, `status` (`ok`, `partial`, or `failed`), and `steps` (a list of `{name, status, error}`).
- **Retro file:** `retros/<tool>/<session-id>/<covered-size>.md`, holding the captured final message of the `/retro` run.

### Target Files to Create/Modify

#### 1. `./go.mod`, `./go.sum` (Create)

*   **Type / Scope**: Go module definition.
*   **Proposed Changes**: Module `github.com/erlonL/workflow-tracker`, Go 1.27, single dependency `modernc.org/sqlite`.

#### 2. `./Makefile` (Create)

*   **Type / Scope**: Build script.
*   **Proposed Changes**: These targets:
    *   `build`: `go build -o bin/workflow-tracker ./cmd/workflow-tracker`.
    *   `test`: `go test ./...`.
    *   `lint`: `go vet ./...` and `test -z "$(gofmt -l .)"`.
    *   `install`: builds, then runs `bin/workflow-tracker install`.

#### 3. `./cmd/workflow-tracker/main.go` (Create)

*   **Type / Scope**: CLI entry point.
*   **Proposed Changes**: Standard library `flag` per subcommand. Subcommands:
    *   `collect`: runs the collector in the foreground; used by systemd.
    *   `hook <name> [args]`: the hook client.
    *   `analyze [--since] [--until] [--runner]`.
    *   `install` and `uninstall`.
    *   `register [<repo>]` and `unregister [<repo>]`.
    *   `status`: prints whether the collector is reachable (socket connect with a 1-second timeout), the last copy time, the number of transcripts skipped as outside the root, the open GNOME epoch, the last-seen time per source, and the last analysis run (from the newest `run.json`).

#### 4. `./internal/config/config.go` (Create)

*   **Type / Scope**: Paths and settings.
*   **Proposed Changes**:
    *   Paths: resolves `$XDG_DATA_HOME/workflow-tracker` (default `~/.local/share/workflow-tracker`), `$XDG_RUNTIME_DIR/workflow-tracker`, and `$XDG_CONFIG_HOME/workflow-tracker/config.json` (default config folder `~/.config`).
    *   Settings with defaults: `code_root` (`~/Documents/Code`), `runner` (`claude`), `copy_interval` (15m), `retro_min_user_messages` (3; a session needs strictly more), `retro_idle` (2h), `claude_projects_dir` (`~/.claude/projects`), `codex_sessions_dir` (`~/.codex/sessions`).
    *   A missing file means defaults. Unknown keys and invalid values are errors. `~` is expanded.

#### 5. `./internal/store/schema.sql`, `./internal/store/store.go` (Create)

*   **Type / Scope**: Persistence.
*   **Proposed Changes**: The schema from the Data model above, embedded with `embed`. Functions:
    *   `Open(path string, readOnly bool) (*Store, error)`.
    *   `Insert(tx *sql.Tx, row any) error`, a type switch over the row types in item 7.
    *   Read functions for `analyze`: `FocusEvents(from, to)`, `Epochs(from, to)`, `GitCommands(from, to)`, `HookRecords(from, to)`, `TranscriptFiles()`, and `CollectorRuns(from, to)`.

#### 6. `./internal/protocol/protocol.go` (Create)

*   **Type / Scope**: Wire types.
*   **Proposed Changes**:
    *   Structs for the socket messages above.
    *   A line reader that enforces the 64 KiB limit.
    *   Validation: required fields, `v == 1`, timestamp parsing.
    *   Error reasons as constants.

#### 7. `./internal/collector/collector.go` (Create)

*   **Type / Scope**: Collector lifecycle and the single writer.
*   **Proposed Changes**:
    *   **Startup:** creates the runtime folder (`0700`), then takes `flock` on `$XDG_RUNTIME_DIR/workflow-tracker/collector.lock` and exits if another process holds it. Only after taking the lock does it remove leftover socket files. It closes open GNOME epochs with `unknown` and inserts a `collector_runs` row.
    *   **Writer:** all writes go through one `chan writeReq` owned by a writer goroutine. `writeReq{row any; done chan error}`, where `row` is one of `FocusEvent`, `EpochOpen`, `EpochClose`, `GitCommand`, `HookRecord`, or `TranscriptCopy`. The server, Trace2, and copier loops send requests and never open a write transaction. The writer redacts with item 11, inserts in one transaction, and replies on `done`.
    *   **Loops:** starts the three loops as goroutines. Each recovers from panics, logs, and restarts after 5 seconds.
    *   **Shutdown:** on SIGTERM, closes the listeners, closes the open GNOME epoch with `collector_stop`, and sets `stopped_at`.
    *   Logs go to stderr (journald).

#### 8. `./internal/collector/server.go` (Create)

*   **Type / Scope**: Socket loop for `collector.sock`.
*   **Proposed Changes**:
    *   Listens on `collector.sock` (`0600`), with one goroutine per connection.
    *   Applies the reply rules from the Socket protocol and checks `seq` continuity per connection.
    *   Sends the ack only after the writer returns nil on `done`.
    *   When a `gnome` connection closes, ends its epoch with `disconnect`.

#### 9. `./internal/collector/trace2.go` (Create)

*   **Type / Scope**: Trace2 loop.
*   **Proposed Changes**:
    *   Listens on `trace2.sock` (`0600`) and parses one event per line. The JSON key names come from the V4 fixtures.
    *   Keeps only top-level processes; a child process `sid` contains `/` (format confirmed in V4). Child processes are dropped.
    *   Per-`sid` state: argv and time from `start`; worktree from `def_repo`; name from `cmd_name`; exit code and time from `exit`. `atexit` is used only if no `exit` arrived.
    *   On exit, the command is kept when its `def_repo` worktree, or else its process cwd, resolves under `code_root`. A kept command goes to the writer as a `GitCommand`; any other command is dropped.
    *   A 5-minute ticker writes states older than 1 hour with a null `ended_at`. In-memory state is lost on restart, which falls inside the collector-down gap.
    *   Unknown event types are ignored.

#### 10. `./internal/collector/copier.go` (Create)

*   **Type / Scope**: Transcript copy job.
*   **Proposed Changes**: Runs on start and every `copy_interval`, walking both source folders for `*.jsonl`.
    *   **Filter:** for a file with no `transcript_files` row yet, reads lines until it finds the working-directory field (V5 location). It copies the file only if that directory resolves under `code_root`. Files outside the root, and files with no working directory yet, are skipped and counted for `status`; files without one are checked again next time.
    *   **Archive path:** mirrors the source path under `transcripts/claude/` or `transcripts/codex/`, with `0700` directories and `0600` files. Copies go through a temp file and a rename.
    *   **Decision table:**

        | Source state | Action |
        | --- | --- |
        | Size and mtime match the latest row | Skip. |
        | Size grew, and the first `old size` bytes equal the current archive copy | Overwrite the archive copy and add a row. |
        | Anything else (shrank, same size with changed mtime, earlier bytes differ) | Rename the current copy to `<name>.v<N>.jsonl` (N = 1, 2, …), write the new copy at the unsuffixed path, and add a row with `version` N+1. |
        | Source missing | Set `source_missing_since` on the latest row. |

    *   The unsuffixed path always holds the newest copy.

#### 11. `./internal/redact/redact.go` (Create)

*   **Type / Scope**: Argument scrubbing.
*   **Proposed Changes**: Applied once, in the collector's writer before insert, to the git command argv, the hook arguments, and the hook stdin. Rules:
    1.  Remove `user[:password]@` from any URL-like value. This includes the pre-push remote URL in `$2`.
    2.  For `-c key=value` and `--config-env=key=envvar`, replace the value with `REDACTED` when the key starts with `http.` or `credential.`. The key is kept.
    3.  Replace the values of `-m`, `--message`, `-F`, and `--file` with `REDACTED`. Commit messages are read from `git log` at analysis time.

#### 12. `./internal/hookclient/hookclient.go` (Create)

*   **Type / Scope**: `workflow-tracker hook` implementation.
*   **Proposed Changes**:
    *   **Input:** reads at most 16 KiB of stdin and 16 KiB of arguments, setting `truncated: true` when it cuts. Resolves the repository path (`git rev-parse --show-toplevel`) and `head_after` (`git rev-parse HEAD`, empty on error), and reads `GIT_TRACE2_PARENT_SID`.
    *   **Scope check:** skips sending if the repository is outside `code_root`.
    *   **Send:** sends `hello` and `hook`, and waits for the ack until a 500 ms total deadline.
    *   **Output:** always exits 0 and prints nothing; errors are discarded.
    *   **Tracing:** sets `GIT_TRACE2_EVENT=0` for its own git calls.

#### 13. `./assets/hooks/hook.sh.tmpl` (Create)

*   **Type / Scope**: POSIX shell hook template. `register` renders it once for each of the five hook names.
*   **Proposed Changes**: Line 2 is `# workflow-tracker hook v1`. The script then does the following, in order:
    1.  Exports `GIT_TRACE2_EVENT=0` before any git call.
    2.  Saves stdin to a temp file under `$XDG_RUNTIME_DIR/workflow-tracker/`. A `trap` removes the file on exit and on signals.
    3.  Runs `<absolute binary path> hook <name> "$@" < tmpfile` in the foreground and ignores its status. The hook client's deadline bounds the delay.
    4.  If `<name>.pre-workflow-tracker` exists and is executable, runs it with the same arguments and stdin, and exits with its status. Otherwise exits 0.

#### 14. `./internal/transcripts/claude.go`, `./internal/transcripts/codex.go`, `./internal/transcripts/index.go` (Create)

*   **Type / Scope**: Transcript parsing. `analyze` uses all of it; the copier uses only `FirstCwd`.
*   **Proposed Changes**:
    *   **Parsers:** one per tool. Each streams a JSONL file and returns the session ID, the first recorded cwd, the first and last timestamps, the user-message count, and the format markers it relied on, using the field locations confirmed in V5. `FirstCwd(path)` returns only the cwd. Unknown line types are skipped and counted, and an incomplete last line is skipped. A file with no recognizable session ID or cwd returns a parse error.
    *   **`index.go`:** builds the session list for a window. A session is keyed by tool and session ID, and only the unsuffixed (newest) archive copy is indexed. It assigns projects (the first path segment below `code_root`, after `realpath`) and excludes sessions whose cwd is outside `code_root`. If V5 finds subagent transcripts in separate files, they are indexed under their parent session and do not get retros of their own.

#### 15. `./internal/analyze/analyze.go` (Create)

*   **Type / Scope**: Analysis orchestration.
*   **Proposed Changes**: Implements the window rules and the six steps of the Analysis Run.
    *   **Lock and setup:** takes `flock` on `reports/.analyze.lock`. A second run exits non-zero with a message. Creates `reports/<run-id>/` (`0700`).
    *   **Retro selection:** candidates have more user messages than `retro_min_user_messages`, a source mtime (from the latest `transcript_files` row) older than `retro_idle`, and no retro file for the current size.
    *   **Order:** runs the retros one after another, then the sub-runs one after another, then the merge.
    *   **Citation check:** after the merge, checks every cited ID against the bundle and appends `## Unverified citations` to the report.
    *   **Result:** writes `run.json`. Exit status is non-zero only when `status` is `failed`.

#### 16. `./internal/analyze/bundle.go` (Create)

*   **Type / Scope**: Bundle export.
*   **Proposed Changes**: Writes these files in the formats from [File formats](#file-formats):
    *   `bundle/<project>/timeline.md`: git commands, hook records, and commits from `git log --since --until --name-only` for each repository with activity.
    *   `bundle/<project>/sessions.md`.
    *   `bundle/unassigned/focus.md`: focus intervals derived from consecutive `focus_events` within an epoch. The last event of an epoch ends at the epoch end.
    *   `bundle/gaps.md`.
    *   Hook records with a null `sid` are joined to the nearest Trace2 command in the same repository within 5 seconds and marked `(approx)`.

#### 17. `./internal/analyze/runner.go` (Create)

*   **Type / Scope**: CLI invocation.
*   **Proposed Changes**: `Run(kind, prompt, workdir, outputPath)`:
    *   **`claude`:** `claude -p <prompt>`, with the deny and read flags confirmed in V2; stdout goes to the output file.
    *   **`codex`:** `codex exec --sandbox read-only --output-last-message <outputPath> <prompt>`, with any extra flags confirmed in V2.
    *   **Process:** the working directory is always inside `reports/<run-id>/`. Uses `exec.CommandContext` with a 20-minute deadline, in its own process group, and kills the group on timeout. stderr goes to `<outputPath>.log`.
    *   **Failure:** a run fails when it exits non-zero, times out, or leaves an empty output file.

#### 18. `./internal/analyze/prompts/retro.md`, `subrun.md`, `merge.md` (Create)

*   **Type / Scope**: Embedded prompt templates, with a separate variant per runner where V1 shows the syntax differs.
*   **Proposed Changes**:
    *   **`retro.md`** (`{{TRANSCRIPT_PATH}}`): invokes `/retro` on one archived transcript and asks for the findings as the final message.
    *   **`subrun.md`** (`{{BUNDLE_DIR}}`, `{{PROJECT_DIR}}`, `{{RETROS_DIR}}`): asks the agent to:
        *   read the bundle folder and its retros;
        *   not read whole transcripts, but Grep them only to quote a cited passage;
        *   return findings in the `findings.md` format as its final message;
        *   say when the evidence is thin.
    *   **`merge.md`** (`{{FINDINGS_FILES}}`, `{{GAPS_FILE}}`): asks the agent to:
        *   deduplicate the findings and add patterns that span projects;
        *   label focus-to-project links as inferences;
        *   return the report in the `report.md` format.

#### 19. `./internal/install/install.go`, `./internal/install/register.go` (Create)

*   **Type / Scope**: Setup, removal, and per-repository hook registration.
*   **Proposed Changes**: Hooks, units, and the extension are embedded with `//go:embed`.
    *   **`install`** runs these steps in order:
        1.  Copy the binary to `~/.local/bin/workflow-tracker`.
        2.  Run `git config --global --get trace2.eventTarget`. If it is unset, set it to `af_unix:stream:/run/user/<uid>/workflow-tracker/trace2.sock` (the literal runtime path). If it holds another value, skip this step, print both values, and continue.
        3.  Write the units to `~/.config/systemd/user/`, with `Environment=PATH=` set to the directories of `claude` and `codex` found at install time. Then run `systemctl --user daemon-reload` and `systemctl --user enable --now workflow-tracker.service workflow-tracker-analyze.timer`.
        4.  Copy the GNOME extension to `~/.local/share/gnome-shell/extensions/` and print the `gnome-extensions enable` command (enabling needs a Shell session reload).
        5.  Warn if `~/.claude/skills/retro` or `~/.agents/skills/retro` is missing.
        6.  Print a reminder to run `workflow-tracker register` in each project repository.
    *   **`uninstall`** undoes each step only where the current value exactly equals what `install` wrote. It runs `unregister` for every repository under `code_root` that has marked hooks, and it leaves the data in place.
    *   **`register [<repo>]`**:
        1.  Refuse when the repository is outside `code_root` or sets a local `core.hooksPath`.
        2.  Resolve the hooks folder with `git rev-parse --path-format=absolute --git-common-dir`.
        3.  For each of the five names, rename an existing unmarked file to `<name>.pre-workflow-tracker`, then write the rendered template (`0755`).
        4.  Re-running `register` is a no-op for files that are already marked.
    *   **`unregister [<repo>]`:** removes the marked files and renames the `.pre-workflow-tracker` files back.

#### 20. `./assets/systemd/workflow-tracker.service`, `workflow-tracker-analyze.service`, `workflow-tracker-analyze.timer` (Create)

*   **Type / Scope**: systemd user units.
*   **Proposed Changes**: Each unit has a `Description=`.
    *   **Collector service:** `ExecStart=%h/.local/bin/workflow-tracker collect`, `Restart=on-failure`, `WantedBy=default.target`.
    *   **Analyze service:** `Type=oneshot`, `ExecStart=%h/.local/bin/workflow-tracker analyze` (no dates; uses the run cursor), `TimeoutStartSec=infinity`, and the `Environment=PATH=` line written at install. No ordering on the collector, because `analyze` does not need it.
    *   **Timer:** `OnCalendar=Sun 22:00`, `Persistent=true` (a missed run happens at the next timer start).

#### 21. `./gnome-extension/workflow-tracker@erlonl/metadata.json`, `extension.js` (Create)

*   **Type / Scope**: GNOME Shell 46 extension (ES modules).
*   **Proposed Changes**:
    *   **`metadata.json`:** `uuid`, `name`, `description`, `shell-version: ["46"]`.
    *   **Imports:** `gi://Gio`, `gi://GLib`, `gi://Shell`, `gi://St`, `resource:///org/gnome/shell/ui/main.js`, `resource:///org/gnome/shell/ui/panelMenu.js`, `resource:///org/gnome/shell/extensions/extension.js`.
    *   **On `enable`:**
        1.  Add a `PanelMenu.Button` with `Main.panel.addToStatusArea(this.uuid, button)`. The icon is `media-record-symbolic` when connected and `dialog-warning-symbolic` when disconnected; confirm both names exist during Phase 4.
        2.  Connect asynchronously with `Gio.SocketClient` to `Gio.UnixSocketAddress` at `GLib.get_user_runtime_dir() + '/workflow-tracker/collector.sock'`. Read replies with `Gio.DataInputStream.read_line_async`.
        3.  Send `hello`, then a `focus` message for the window in `global.display.focus_window`.
        4.  Send one more for each `global.display` `notify::focus-window` change where the app ID differs from the last value sent.
    *   **App ID:** `Shell.WindowTracker.get_default().get_window_app(win)?.get_id() ?? 'unknown'`, or null when no window has focus.
    *   **Message ids:** the message `id` is the `seq` as a string, and `seq` starts at 1 after each `hello`.
    *   **Sending and reconnects:** messages are sent only while connected. If a write fails, an `error` arrives, or an ack does not arrive within 5 seconds, the extension closes the connection. Unacknowledged messages are not replayed. It then retries every 10 seconds with no blocking calls.
    *   **On `disable`:** disconnect signals, close the socket, and remove the icon.
    *   Window titles are never read.

#### 22. Tests (Create)

*   **Type / Scope**: Go unit and integration tests, plus fixture folders `internal/collector/testdata/trace2/` (V4), `internal/transcripts/testdata/{claude,codex}/` (V5), and `internal/analyze/testdata/bundle/` (golden files).
*   **Proposed Changes**:
    *   `internal/redact/redact_test.go`: URL userinfo in argv and in pre-push `$2`; `-c http.extraHeader=...`; `credential.helper`; `-m` and `--message`; non-matching arguments unchanged.
    *   `internal/protocol/protocol_test.go`: line limit, version check, missing fields.
    *   `internal/config/config_test.go`: defaults, unknown keys, `~` expansion, invalid runner.
    *   `internal/store/store_test.go`: schema version, read-only open refuses writes.
    *   `internal/collector/trace2_test.go`: replays the V4 fixtures. Covers kept inside the root, dropped outside it, child processes dropped, interleaved sids, and an incomplete command flushed by the sweep.
    *   `internal/collector/copier_test.go`: every row of the decision table; a source outside the root is skipped; file and directory modes.
    *   `internal/collector/server_test.go`: ack only after commit; epoch closed on disconnect; invalid JSON, oversize line, unknown type, and `seq` gap; second collector refused by the lock.
    *   `internal/transcripts/*_test.go`: the V5 fixtures; an unparsed file is reported, not dropped; an incomplete last line is skipped; project assignment.
    *   `internal/analyze/select_test.go`: `> 3` is strict; idle cutoff; existing retro skipped; cursor window and the 14-day cap.
    *   `internal/analyze/bundle_test.go`: a seeded database and fake git repository produce the golden bundle; the last focus event ends at the epoch end; approximate joins are marked.
    *   `internal/analyze/runner_test.go`: a fake CLI script records its arguments; timeout, non-zero exit, and empty output each count as failures.
    *   `internal/install/register_test.go`: in a temp repository, an existing hook is renamed and chained and its exit status propagates; a repository with a local `core.hooksPath` is refused; a linked worktree uses the common hooks folder; `unregister` restores the original. Runs the rendered hook script with a fake binary.
    *   `internal/hookclient/hookclient_test.go`: sends the right record when the socket is present; exits 0 and prints nothing when it is absent; respects the deadline; truncates large stdin.
    *   The GNOME extension has manual verification only.

#### 23. `./docs/research/mvp-verification.md` (Create)

*   **Type / Scope**: Documentation.
*   **Proposed Changes**: Created first in Step 0. Holds the results of V1–V5, with dates, tool versions, and exact command lines.

#### 24. `./specs/001-gnome-activity-capture.md` (Modify)

*   **Type / Scope**: Documentation.
*   **Proposed Changes**: Add a status note. The MVP implements focus changes only (no window lifecycle records) and app IDs only (titles are not collected). It uses NDJSON messages as specified in this design, and a two-state static icon instead of the health indicator. The remaining proposals stay labeled as future work.

#### 25. `./README.md` (Modify)

*   **Type / Scope**: Documentation.
*   **Proposed Changes**: Replace the sentence "The MVP design has completed EGM drafting; `design_draft.md` is the working copy." with build, install, `register`, uninstall, and `analyze` usage. State what is captured and where the data lives.

#### 26. `./docs/research/agent-and-git-activity.md`, `./docs/research/analysis-execution.md` (Modify)

*   **Type / Scope**: Documentation.
*   **Proposed Changes**: Status lines only:
    *   Agent capture is now transcript copying (agent-side hooks are not used).
    *   Git hooks are registered per repository.
    *   Analysis input is an exported bundle (MCP is not used).
    *   Daily analysis is replaced by weekly plus manual runs.

    No other content changes.

### Verification Plan

1.  **Step 0:** checks V1–V5 recorded. Any failure is resolved with the author before the dependent work.
2.  **Automated:** `make lint test` passes, covering the tests listed in item 22.
3.  **Manual end-to-end, on the author's desktop:**
    *   Run `make install`, enable the extension, and log out and back in. The panel icon shows connected, and `workflow-tracker status` shows an open GNOME epoch.
    *   Stop the collector. The icon shows disconnected within 10 seconds. Start it again: the extension reconnects and a new epoch starts. `kill -9` the collector: after the restart, `collector_runs` keeps a crash marker and the next bundle shows the gap.
    *   Run `workflow-tracker register` in a project under `~/Documents/Code/`. Then commit, amend, make a rejected push (to a read-only remote), and check out a branch. Confirm `git_commands` rows with exit codes, and `git_hook_records` joined by `sid`. Run `git status` in `/tmp`: no `git_commands` row.
    *   In a registered repository with its own failing `pre-commit`: the commit still fails. `commit-msg` still receives its argument. In a linked worktree, a commit produces a hook record. `unregister` restores the original hooks.
    *   In a repository with husky or another local `core.hooksPath`: `register` refuses, commits work unchanged, and the repository appears as Trace2-only in the next bundle.
    *   With the collector stopped, a commit in a registered repository finishes in under 1 second.
    *   Run one Claude Code and one Codex session under the root with more than 3 prompts, and one session outside the root. Wait 15 minutes. The in-root sessions have `transcript_files` rows and archive copies with `0600` files and `0700` directories. The outside session is not copied and is counted in `status`.
    *   Run `workflow-tracker analyze --since <yesterday> --runner claude`, then again with `--runner codex`. Retros are created once per session; the second run creates none unless a transcript grew. `report.md` cites record IDs that exist in the bundle, and commits from `git log` appear in the timeline. Tracker sessions do not appear in the next run's session index. Make one sub-run fail (for example, an invalid runner path): it is listed in the report, and `run.json` shows `partial`.
4.  **Weekly timer:** `systemctl --user list-timers` shows the next Sunday run. After it fires, a new `reports/<run-id>/run.json` exists with `status: ok`, and its `since` equals the previous run's `until`.
5.  **Uninstall:** `workflow-tracker uninstall` unsets the global `trace2.eventTarget`, unregisters every repository, removes the units and the extension, and keeps `~/.local/share/workflow-tracker/`.

## Additional Resources

- [GNOME activity capture](./001-gnome-activity-capture.md): Draft; D001 and D002 accepted.
- [Agent and Git activity research](../docs/research/agent-and-git-activity.md): source capabilities and limits for agent and Git capture.
- [Analysis execution research](../docs/research/analysis-execution.md): verified CLI capabilities for non-interactive analysis.
- [Earlier broad-scope draft](../docs/archive/design_draft_broad_mvp.md): archived; its browser, editor, GitHub, and evaluation sections are out of scope.
- [Pre-review version of this spec](../docs/archive/002-workflow-tracker-mvp-pre-review.md): the approved text before the 2026-12-08 review fixes.
- Research on browser state, editor activity, Zed focus, and revision storage in [docs/research/](../docs/research/): kept for reference; out of MVP scope.

---

*Drafted with EGM*
