# Goldfish Annotated Review Report

**Status:** resolved (2026-12-08). 27 fixes applied; E1 kept two runners and split runs; E2 filter at copy time; E3 `modernc.org/sqlite`.

**Target:** `specs/002-workflow-tracker-mvp.md` (full file: FeatureRange 1-256, DetailedRange 257-468)
**Findings source:** `consolidated_review_report.md`. Items use its IDs (B*, D*, M*, N*). Raw reviewer IDs are in brackets.

**Author decisions applied (2026-12-08):**
1. Git hooks are registered per repository, not through a global `core.hooksPath`.
2. Retros stay. Their purpose is to compress transcripts so the analysis does not read whole transcripts.
3. `analyze` writes files only. It never writes SQLite and does not need the collector to be running.
4. One runner or two, and single pass or split: **no decision yet**. Both stay as approved (see ESCALATE).

Counts: 27 PROPOSE FIX, 3 ESCALATE, 2 CONTEST, 9 DECLINE.

---

## ESCALATE (needs your knowledge)

### [E1] One runner or two, and single pass or split [`egm-zoom-out`, `egm-inventive-catalyst`]: Severity: Major
*   **Affected Scope:** [Lines 93-95](specs/002-workflow-tracker-mvp.md#L93-L95), [174-177](specs/002-workflow-tracker-mvp.md#L174-L177), [386-388](specs/002-workflow-tracker-mvp.md#L386-L388)
*   **Discrepancy Description:** Every run is split into sub-runs per project plus a merge. Both CLIs are built and verified before the first report exists. [ZO-M1, ZO-M6, IC-M3]
*   **Rationale:** This multiplies the number of runs and doubles the CLI surface.
*   ***AI Suggestion:*** ESCALATE
*   ***Justification:*** You left item 4 open. Keeping retros changes the trade-off: if sub-runs read retros instead of transcripts, the bundle for one week is small, and the main reason for splitting goes away. My recommendation is a single pass with no merge, one runner first (Claude, which `/retro` was built for), and the `Run(...)` interface kept so Codex can be added later. If you keep both, nothing below breaks.
*   ***Proposed Edit:*** None until you decide.

### [E2] Archive scope: all sessions, or only sessions under `~/Documents/Code/` [`egm-design`]: Severity: Major
*   **Affected Scope:** [Lines 34](specs/002-workflow-tracker-mvp.md#L34), [151](specs/002-workflow-tracker-mvp.md#L151), [171](specs/002-workflow-tracker-mvp.md#L171)
*   **Discrepancy Description:** The copier archives every Claude Code and Codex transcript on the machine, but Goal 1 says retention covers only projects under the root. [DC-7, Stage 8 N-8]
*   **Rationale:** Sessions outside the root, which may contain secrets, are kept forever.
*   ***AI Suggestion:*** ESCALATE
*   ***Justification:*** This is a privacy choice. Option (a): copy everything and reword Goal 1 so it says the boundary is applied at analysis time. Option (b): filter at copy time by reading the session's cwd. That needs light parsing in the copier, which V5 makes possible. I lean to (b), because the `0700` archive then holds only what you will analyze.
*   ***Proposed Edit:*** (a) Goal 1, add: "The transcript archive holds every Claude Code and Codex session on this machine; the project boundary is applied at analysis." (b) copier.go: "Copies a file only when the first cwd recorded in it (V5 field) is under `code_root`; other files are skipped and counted in `status`."

### [E3] SQLite driver [`egm-zoom-out`]: Severity: Nit
*   **Affected Scope:** [Line 259](specs/002-workflow-tracker-mvp.md#L259)
*   **Discrepancy Description:** `mattn/go-sqlite3` needs cgo. Another project of the author already uses `modernc.org/sqlite`, which is pure Go. [ZO-N1]
*   **Rationale:** Pure Go removes gcc and `CGO_ENABLED=1` from the build.
*   ***AI Suggestion:*** ESCALATE
*   ***Justification:*** The spec records this as "selected by author", and I don't know your reason.
*   ***Proposed Edit:*** None unless you want the switch.

---

## Blockers

### [1] Git hook coexistence: a global `core.hooksPath` disables repo hooks [`egm-comprehension`, `egm-codebase-details`]: Severity: Blocker
*   **Affected Scope:** [Lines 88](specs/002-workflow-tracker-mvp.md#L88), [157-164](specs/002-workflow-tracker-mvp.md#L157-L164), [196](specs/002-workflow-tracker-mvp.md#L196), [224](specs/002-workflow-tracker-mvp.md#L224), [269](specs/002-workflow-tracker-mvp.md#L269), [362-367](specs/002-workflow-tracker-mvp.md#L362-L367), [397](specs/002-workflow-tracker-mvp.md#L397), [450-452](specs/002-workflow-tracker-mvp.md#L450-L452)
*   **Discrepancy Description:** With a global `core.hooksPath`, git never runs `.git/hooks/pre-commit` and the other hooks not in the tracker's list of five. Line 452 expects the opposite. [comprehension #1, CD-B1, IR-B4, CD-M1, CD-M2]
*   **Rationale:** Installing the tracker would silently break existing repo hooks.
*   ***AI Suggestion:*** PROPOSE FIX (per your decision 1)
*   ***Justification:*** Registering per repository writes only the five tracker hook files and leaves every other hook alone.
*   ***Proposed Edit:***
    *   Location: Selections row "Git capture", the Git Capture section, the Failure table, Alternatives "Git capture", V3, items 3, 12, 13, 19, and the Verification Plan.
    *   Change: Replace the global `core.hooksPath` design with this text:
        > **Hook registration.** `workflow-tracker register [<repo>]` (default: the current repository) installs the five tracker hooks into `$(git rev-parse --path-format=absolute --git-common-dir)/hooks/`, which linked worktrees share. If a hook file of the same name already exists, it is renamed to `<name>.pre-workflow-tracker` and the tracker hook runs it afterwards with the same arguments and stdin, exiting with its status. Each tracker hook file carries the marker line `# workflow-tracker hook v1` and the absolute path of the binary, written at register time. `unregister [<repo>]` removes the marked files and restores the renamed originals. Repositories that set a local `core.hooksPath` (husky, pre-commit) are refused with a message and stay Trace2-only. At export time, `gaps.md` lists the repositories under the root that had git commands in the period but no marked hooks.
    *   Item 13 (hook script): "Exports `GIT_TRACE2_EVENT=0` before any git call. Saves stdin to a temp file under `$XDG_RUNTIME_DIR/workflow-tracker/`, removed by `trap` on exit. Runs `<abs-binary> hook <name> "$@" < tmpfile` in the foreground and ignores its status (the hook client's 500 ms deadline bounds the delay). Then runs `<name>.pre-workflow-tracker` if it is executable, and exits with its status."
    *   Install: remove `core.hooksPath` from the install step. Keep only the global `trace2.eventTarget`.
    *   Alternatives: "Per-repository hook install" becomes the selection. Add **Global `core.hooksPath`**: "Rejected: git then ignores every repo hook not in the tracker's list, such as `pre-commit` and `commit-msg`."
    *   Verification: "In a repo with a failing `pre-commit`, run `register`: the commit still fails. Check that `commit-msg` still receives its argument. In a linked worktree, a commit produces a hook record. `unregister` restores the original hook."

### [2] Redaction: wrong target and no single redaction point [`egm-implementation-readiness`, `egm-codebase-details`, `egm-design`]: Severity: Blocker
*   **Affected Scope:** [Lines 88](specs/002-workflow-tracker-mvp.md#L88), [187](specs/002-workflow-tracker-mvp.md#L187), [283](specs/002-workflow-tracker-mvp.md#L283), [357](specs/002-workflow-tracker-mvp.md#L357)
*   **Discrepancy Description:** The pre-push remote URL is `$2`, not stdin. It is unclear whether hook `args` are redacted. `git commit -m` message text is stored as-is. [IR-B3, CD-B2, DC-9]
*   **Rationale:** A `https://user:token@host` remote would be stored in SQLite.
*   ***AI Suggestion:*** PROPOSE FIX
*   ***Justification:*** Factual error; the leak path is real.
*   ***Proposed Edit:***
    *   Location: item 11 (redact.go).
    *   Change: "Applied once, in the collector's writer goroutine before insert, to `git_commands.argv`, `git_hook_records.args`, and `git_hook_records.stdin`. Rules: (1) remove `user[:password]@` from any URL-like value, which includes pre-push `$2`; (2) for `-c key=value` and `--config-env=key=envvar`, replace the value with `REDACTED` when the key starts with `http.` or `credential.`; (3) replace the values of `-m`, `--message`, `-F`, and `--file` with `REDACTED`. Commit messages are read from git at analysis time (see [14])." In the data model, rename the columns to `args_redacted` and `stdin_redacted`. Make line 88 and line 187 match. Add redact tests for pre-push `$2` and `-m`.

### [3] No phases or checkpoints [`egm-implementation-readiness`, `egm-codebase-details`]: Severity: Blocker
*   **Affected Scope:** [Lines 302-441](specs/002-workflow-tracker-mvp.md#L302-L441)
*   **Discrepancy Description:** 26 items in a flat list with no dependency order. [IR-B1, CD-M16]
*   ***AI Suggestion:*** PROPOSE FIX
*   ***Justification:*** The standard requires phases that each build and test on their own.
*   ***Proposed Edit:*** Insert a `### Phases` subsection after Step 0:
    > 1. **Core libraries:** items 1, 2, 4, 5, 6, 11 and their tests. *Checkpoint:* `make lint test` passes.
    > 2. **Collector:** items 3 (`collect`, `status`), 7, 8, 9, 10, 20 (collector unit). *Checkpoint:* a test client gets acks and rows appear; `git status` under the root produces a `git_commands` row.
    > 3. **Git hooks:** items 12, 13, 19 (`register`, `unregister`, Trace2 config). *Checkpoint:* a commit in a registered scratch repo produces a joined hook record, and the original `pre-commit` still runs.
    > 4. **GNOME extension:** item 21. *Checkpoint:* the manual connect and reconnect checks pass.
    > 5. **Analysis:** items 14-18 and the analyze unit and timer. *Checkpoint:* `analyze` on a seeded data folder writes a report whose record IDs exist in the bundle.
    > 6. **Docs:** items 23-26.

### [4] Collector internal interface is undefined [`egm-implementation-readiness`]: Severity: Blocker
*   **Affected Scope:** [Lines 327](specs/002-workflow-tracker-mvp.md#L327), [337-352](specs/002-workflow-tracker-mvp.md#L337-L352)
*   **Discrepancy Description:** The plan does not say that the Trace2 and copier loops use the single writer. It gives no writer message type and no store signatures. [IR-B2]
*   ***AI Suggestion:*** PROPOSE FIX
*   ***Justification:*** The engineer would otherwise have to invent the core interface.
*   ***Proposed Edit:*** Add to item 7:
    > All writes go through one `chan writeReq` owned by a writer goroutine. `writeReq{row any; done chan error}`, where `row` is one of `FocusEvent`, `EpochOpen`, `EpochClose`, `GitCommand`, `HookRecord`, `TranscriptCopy`. The server, Trace2, and copier loops send requests and never open a write transaction. The writer redacts (see [2]), inserts in one transaction, and replies on `done`. The server sends the ack only after `done` returns nil.

    In item 5, list the store functions:
    > `Open(path string, readOnly bool) (*Store, error)`; `Insert(tx, row)` with a type switch; read functions `FocusEvents(from, to)`, `Epochs(from, to)`, `GitCommands(from, to)`, `HookRecords(from, to)`, `TranscriptFiles()`, `CollectorRuns(from, to)`.

### [5] No Risks & Mitigations section; decisions with no alternatives [`egm-structural`, `egm-design`]: Severity: Blocker
*   **Affected Scope:** [Lines 80-86](specs/002-workflow-tracker-mvp.md#L80-L86), [183-199](specs/002-workflow-tracker-mvp.md#L183-L199), [201-255](specs/002-workflow-tracker-mvp.md#L201-L255)
*   **Discrepancy Description:** The feature-spec standard requires a Risks section and alternatives for every decision. [SR-1, SR-2, DC-17]
*   ***AI Suggestion:*** PROPOSE FIX
*   ***Justification:*** Structural requirement. A smaller version is enough for a single-author MVP.
*   ***Proposed Edit:***
    *   Add `## Risks & Mitigations` after the Technical Plan. Move Privacy and Security and Failure Behavior under it as H3s. Add a "Mitigation" column to the Failure table. Add `### Scale limits`: the 30-day Claude pruning window, archive growth with no deletion, and one model call per retro-eligible session.
    *   Under Alternatives, add one line each:
        > **Language:** Python (rejected: the collector is long-running and a single static binary is simpler to install).
        > **Storage:** flat JSONL files (rejected: analysis needs time-range queries across sources).
        > **Retention:** age-based deletion (rejected: the point is history that outlives tool pruning).
        > **Analysis runtime:** direct model API calls (rejected: they would duplicate the CLIs' file tools and authentication).

        Mark entries with no reason as "no reason recorded" (wording change only at line 203).

---

## Major

### [6] Retro purpose and mechanics [`egm-zoom-out`, `egm-design`, `egm-codebase-details`, `egm-comprehension`]: Severity: Major
*   **Affected Scope:** [Lines 72](specs/002-workflow-tracker-mvp.md#L72), [97](specs/002-workflow-tracker-mvp.md#L97), [172-174](specs/002-workflow-tracker-mvp.md#L172-L174), [267](specs/002-workflow-tracker-mvp.md#L267), [285](specs/002-workflow-tracker-mvp.md#L285), [299](specs/002-workflow-tracker-mvp.md#L299), [377](specs/002-workflow-tracker-mvp.md#L377), [392](specs/002-workflow-tracker-mvp.md#L392)
*   **Discrepancy Description:** The purpose of retros is not stated. "Writes the result to a file" contradicts the read-only runner. Duplicate or failed retros repeat forever. The term "retro" is undefined. [ZO-M3, CD-M11, CD-M19, DC-14, DC-18, comprehension #2, #11]
*   ***AI Suggestion:*** PROPOSE FIX (keeps retros, per your decision 2)
*   ***Justification:*** Stating the compression purpose answers ZO-M3. The other findings are mechanical.
*   ***Proposed Edit:***
    *   Selections row "Session retros": add "Purpose: compress each long session into a short summary so that the analysis reads retros, not whole transcripts."
    *   Analysis step 3: "The runner captures the CLI's final message (stdout for Claude, `--output-last-message` for Codex), and the tracker writes it to `~/.local/share/workflow-tracker/retros/<tool>/<session-id>/<covered-size>.md` (`0600`). A retro is done when that file exists, so no SQLite table is used. A failed retro is listed in `gaps.md` and retried on the next run."
    *   Step 5: "Sub-runs read the session index and retros. They do not read whole archived transcripts. They may Grep an archived transcript to quote a cited passage. Sessions below the retro threshold are short and may be read directly."
    *   Glossary: "**Retro**: a short Markdown summary of one finished agent session, produced by the author's `/retro` skill on the archived transcript."
    *   Remove the `retros` table and the `retro` socket message.

### [7] `analyze` writes files only [`egm-zoom-out`, `egm-inventive-catalyst`, `egm-comprehension`]: Severity: Major
*   **Affected Scope:** [Lines 89](specs/002-workflow-tracker-mvp.md#L89), [170](specs/002-workflow-tracker-mvp.md#L170), [286](specs/002-workflow-tracker-mvp.md#L286), [296-300](specs/002-workflow-tracker-mvp.md#L296-L300), [377](specs/002-workflow-tracker-mvp.md#L377), [455](specs/002-workflow-tracker-mvp.md#L455)
*   **Discrepancy Description:** `analyze` depends on a running collector and aborts without it. [ZO-M2, IC-M10, comprehension #4, SY-8]
*   ***AI Suggestion:*** PROPOSE FIX (your decision 3)
*   ***Proposed Edit:*** Delete the `analysis_runs` table and the `run` socket message. Remove `analyze` from `hello.source`. Line 170 becomes: "`analyze` opens SQLite read-only and writes only files under `reports/<run-id>/` and `retros/`. It does not need the collector to be running." `run.json` fields: `run_id`, `since`, `until`, `runner`, `started_at`, `ended_at`, `status` (`ok`, `partial`, `failed`), and `steps` (a list of `{name, status, error}`). Exit status is non-zero when `status` is `failed`. Verification item 4 becomes "a new `reports/<run-id>/run.json` with `status: ok`".

### [8] Missed-week catch-up and `--since` format [`egm-inventive-catalyst`, `egm-comprehension`, `egm-implementation-readiness`]: Severity: Major
*   **Affected Scope:** [Lines 96](specs/002-workflow-tracker-mvp.md#L96), [168](specs/002-workflow-tracker-mvp.md#L168), [402](specs/002-workflow-tracker-mvp.md#L402)
*   **Discrepancy Description:** `--since "7 days ago"` is resolved at run time, so a late run loses days. The format is also undefined. [IC-M1, comprehension #8, #17, IR-M11, SY-10]
*   ***AI Suggestion:*** PROPOSE FIX
*   ***Proposed Edit:*** "`--since` and `--until` take `YYYY-MM-DD` in local time, and the window is `[since, until)`. `--until` defaults to now. With no `--since`, `analyze` starts at the `until` of the newest `run.json` with `status: ok`, or 7 days ago if there is none. The window covers at most 14 days, and an older start is moved forward and noted in `gaps.md`." The timer runs `analyze` with no `--since`. Sessions are selected when they overlap the window. Use one wording for catch-up: "runs at the next timer start after a missed Sunday".

### [9] Focus loss and the extension queue [`egm-inventive-catalyst`, `egm-comprehension`, `egm-implementation-readiness`, `egm-codebase-details`]: Severity: Major
*   **Affected Scope:** [Lines 42](specs/002-workflow-tracker-mvp.md#L42), [281](specs/002-workflow-tracker-mvp.md#L281), [407](specs/002-workflow-tracker-mvp.md#L407)
*   **Discrepancy Description:** Dropping from the queue of 100 is silent and assigns time to the wrong app. The reconnect and replay epoch is undefined. A null `app_id` means two different things. [IC-M9, comprehension #9, IR-M6, IR-M7, CD-M8, CD-M9]
*   ***AI Suggestion:*** PROPOSE FIX (Stage 8 N-2)
*   ***Proposed Edit:*** Item 21: "Records are sent only while connected. If a write fails or an ack does not arrive within 5 seconds, the extension closes the connection. The collector ends the epoch (`disconnect`), which makes the gap visible, and unacknowledged records are not replayed. The extension retries the connection every 10 seconds. `seq` starts at 1 after each `hello`. The collector rejects a `focus` whose `seq` is not the previous value plus 1 with an `error`, and the extension then reconnects." Data model: "`app_id` is null when no window has focus, and `unknown` when a focused window has no app." Remove the queue limit of 100.

### [10] GNOME API accuracy [`egm-codebase-details`, `egm-implementation-readiness`]: Severity: Major
*   **Affected Scope:** [Lines 404-407](specs/002-workflow-tracker-mvp.md#L404-L407)
*   **Discrepancy Description:** `get_window_app` is an instance method. The imports, socket path, icons, and id scheme are not named. [CD-M7, IR-M18]
*   ***AI Suggestion:*** PROPOSE FIX
*   ***Proposed Edit:*** "App ID: `Shell.WindowTracker.get_default().get_window_app(win)?.get_id() ?? 'unknown'`. Imports: `gi://Gio`, `gi://GLib`, `gi://Shell`, `gi://St`, `resource:///org/gnome/shell/ui/main.js`, `resource:///org/gnome/shell/ui/panelMenu.js`, `resource:///org/gnome/shell/extensions/extension.js`. Socket path: `GLib.get_user_runtime_dir() + '/workflow-tracker/collector.sock'` through `Gio.UnixSocketAddress`. Replies are read with `Gio.DataInputStream.read_line_async`. Icons: `media-record-symbolic` when connected, `dialog-warning-symbolic` when disconnected. Message `id`: `<seq>`. Initial focus is read from `global.display.focus_window`. Button added with `Main.panel.addToStatusArea(this.uuid, button)`. `metadata.json` fields: `uuid`, `name`, `description`, `shell-version: ["46"]`. Confirm the icon names exist on the target system during Phase 4."

### [11] Runner read scope [`egm-inventive-catalyst`, `egm-design`, `egm-implementation-readiness`, `egm-codebase-details`]: Severity: Major
*   **Affected Scope:** [Lines 177](specs/002-workflow-tracker-mvp.md#L177), [188](specs/002-workflow-tracker-mvp.md#L188), [268](specs/002-workflow-tracker-mvp.md#L268), [386-388](specs/002-workflow-tracker-mvp.md#L386-L388)
*   **Discrepancy Description:** `--allowedTools` approves tools rather than restricting them. Reads are not limited to any path. V2 does not test reads. Transcripts are untrusted input. [IC-M8, DC-6, IR-M8, CD-M12, CD-M13, ST-J5]
*   ***AI Suggestion:*** PROPOSE FIX
*   ***Proposed Edit:*** Extend V2: "Also confirm: (a) the exact flags that deny Write, Edit, Bash, and web tools (Claude: `--disallowedTools` or `--tools`, whichever exists in 2.1.339; Codex: `--sandbox read-only`, plus `--skip-git-repo-check` if needed outside a git repo); (b) whether reads outside the working directory are allowed, and the flag that adds the project and archive directories (`--add-dir`). Record the exact command lines." Line 177 becomes: "CLI runs cannot edit files or run commands. They can read files the author can read, and the V2 flags may narrow this. Transcripts can contain injected instructions, so the denial of write and shell tools is the safety boundary." Rewrite line 188 the same way (ST-J5).

### [12] Trace2 rules [`egm-implementation-readiness`, `egm-codebase-details`, `egm-comprehension`, `egm-design`]: Severity: Major
*   **Affected Scope:** [Lines 88](specs/002-workflow-tracker-mvp.md#L88), [150](specs/002-workflow-tracker-mvp.md#L150), [270](specs/002-workflow-tracker-mvp.md#L270), [347](specs/002-workflow-tracker-mvp.md#L347), [362](specs/002-workflow-tracker-mvp.md#L362)
*   **Discrepancy Description:** The keep rule is inconsistent. Child processes would get their own rows. The JSON keys are not named. The sweep has no interval. `GIT_TRACE2_EVENT=0` is unverified against a target set in config. [IR-M1-M3, IR-M20, CD-M3, CD-M4, comprehension #6, DC-21, SY-4]
*   ***AI Suggestion:*** PROPOSE FIX
*   ***Proposed Edit:*** One rule, used at lines 88, 150, and 347: "A command is kept when its `def_repo` worktree, or else its process cwd, is under `code_root`." Item 9 becomes a list:
    > - Keep only top-level processes, whose `sid` has no `/` (confirm in V4). Child processes are dropped.
    > - Per-`sid` state comes from `start` (argv, time), `def_repo` (worktree), `cmd_name` (name), and `exit` (code, time). `atexit` is used only if no `exit` event arrived.
    > - A 5-minute ticker writes states older than 1 hour with a null `ended_at`. In-memory state is lost on restart, which falls inside the collector-down gap.
    > - The JSON key names are taken from the V4 fixtures.

    Extend V4: "Save sample streams to `internal/collector/testdata/trace2/`. Record the key names and the child `sid` format. Confirm that `GIT_TRACE2_EVENT=0` suppresses a `trace2.eventTarget` set in global config. Confirm that git does not hang when the listener accepts the connection but never reads."

### [13] Socket protocol details [`egm-implementation-readiness`, `egm-codebase-details`, `egm-style`]: Severity: Major
*   **Affected Scope:** [Lines 292-300](specs/002-workflow-tracker-mvp.md#L292-L300), [362](specs/002-workflow-tracker-mvp.md#L362)
*   **Discrepancy Description:** The `status` reply is missing from the reply rules. Error cases are undefined. A 64 KiB stdin can exceed the 64 KiB line limit. The ack wait is undefined. [IR-M6, CD-M5, CD-M6, SY-3, CD-N6]
*   ***AI Suggestion:*** PROPOSE FIX
*   ***Proposed Edit:*** "Replies: `hello` gets `status`; every other message gets `ack` or `error`. Invalid JSON or a line over 64 KiB gets an `error` with `id` null, and the connection is closed. An unknown `type` or a missing field gets an `error`, and the connection stays open." Hook client: "Reads at most 16 KiB of stdin and 16 KiB of arguments, sets `truncated: true` when it cuts, and waits for the ack until the 500 ms deadline. It exits 0 in every case." `hook.sid` may be null.

### [14] Commit detail promised in Goal 1 [`egm-design`]: Severity: Major
*   **Affected Scope:** [Lines 39](specs/002-workflow-tracker-mvp.md#L39), [162](specs/002-workflow-tracker-mvp.md#L162), [382](specs/002-workflow-tracker-mvp.md#L382)
*   **Discrepancy Description:** Goal 1 promises commit author, message, and paths, but only `head_after` is captured. [DC-3, Stage 8 N-10]
*   ***AI Suggestion:*** PROPOSE FIX
*   ***Justification:*** Reading from git at export time covers unregistered repositories and commits made while the collector was down. It needs no new capture path.
*   ***Proposed Edit:*** Bundle export: "For each repository with activity in the window, runs `git log --since --until --format=... --name-only` and adds commit lines to the timeline with ID `c-<short-hash>`." Goal 1: "Commits (hash, author, time, message, changed paths) are read from the repository at analysis time; git commands are captured live." Failure table: "A rebased or amended commit is missing from `git log` (the Trace2 command is still recorded). A moved or deleted repository has no commit lines."

### [15] Transcript copier decision table [`egm-design`, `egm-implementation-readiness`, `egm-codebase-details`, `egm-comprehension`]: Severity: Major
*   **Affected Scope:** [Lines 151](specs/002-workflow-tracker-mvp.md#L151), [284](specs/002-workflow-tracker-mvp.md#L284), [352](specs/002-workflow-tracker-mvp.md#L352)
*   **Discrepancy Description:** The case of equal size with changed content is undefined. The `.v<N>` naming and the current archive path are unclear. A 4 KiB prefix check misses rewrites past 4 KiB. A partial last line is not handled. [DC-5, IR-M4, CD-M10, comprehension #13, ZO-M4]
*   ***AI Suggestion:*** PROPOSE FIX (keeps the approved versioning, specified exactly)
*   ***Proposed Edit:*** Item 10:
    > | Source state | Action |
    > | --- | --- |
    > | Size and mtime match the latest row | Skip. |
    > | Size grew, and the first `old size` bytes equal the current archive copy | Overwrite the archive copy and add a row. |
    > | Anything else (shrank, same size with changed mtime, earlier bytes differ) | Rename the current copy to `<name>.v<N>.jsonl` (N = 1, 2, …), write the new copy at the unsuffixed path, and add a row. |
    > | Source missing | Set `source_missing_since`. |

    The unsuffixed path always holds the newest copy. Parsers skip an incomplete last line. Add tests for each row of the table.

### [16] Concurrency and crash recovery [`egm-implementation-readiness`, `egm-design`]: Severity: Major
*   **Affected Scope:** [Lines 337](specs/002-workflow-tracker-mvp.md#L337), [377](specs/002-workflow-tracker-mvp.md#L377)
*   **Discrepancy Description:** Two collectors could run at once. Stale socket removal could delete a live socket. Two analyze runs could overlap. Orphaned epochs are never closed. [IR-M12, DC-15, CD-N4]
*   ***AI Suggestion:*** PROPOSE FIX
*   ***Proposed Edit:*** collector.go: "Takes `flock` on `$XDG_RUNTIME_DIR/workflow-tracker/collector.lock` and exits if the lock is held. It removes socket files only after taking the lock. At startup it closes open epochs with `unknown`, and the previous `collector_runs` row with a null `stopped_at` stays as a crash marker. Each loop recovers from panics and restarts after 5 seconds." analyze.go: "Takes `flock` on `reports/.analyze.lock`. A second run exits non-zero with a message."

### [17] Output formats and prompt contents [`egm-implementation-readiness`]: Severity: Major
*   **Affected Scope:** [Lines 378-392](specs/002-workflow-tracker-mvp.md#L378-L392)
*   **Discrepancy Description:** The bundle, findings, and report formats are not defined, and the prompts are described in prose only. [IR-M13, IR-M14, SY-19, DC-19]
*   ***AI Suggestion:*** PROPOSE FIX
*   ***Proposed Edit:*** Add `### File formats`:
    > - Timeline line: `<record-id> | <local time> | <kind> | <summary>`, for example `g-42 | 2026-12-08 14:03 | git push | exit 1 | repo=another-project`.
    > - Sessions line: `<tool>:<session-id> | <start>-<end> | <user msgs> | <retro path or pending/below-threshold> | <archive path>`.
    > - `findings.md` sections: `## Finding: <title>` with the bullets `Evidence:` (record IDs or transcript paths), `Repeated effort:`, `Proposed change:`, `How to tell if it helped:`, `Confidence: high/low`.
    > - `report.md`: the same fields per suggestion, plus `## Gaps`. After the merge, `analyze` checks every cited ID against the bundle and appends `## Unverified citations`.

    Prompt placeholders: `{{TRANSCRIPT_PATH}}` for the retro prompt; `{{BUNDLE_DIR}}`, `{{PROJECT_DIR}}`, `{{RETROS_DIR}}` for the sub-run prompt; `{{FINDINGS_FILES}}`, `{{GAPS_FILE}}` for the merge prompt.

### [18] Install, embedding, and systemd [`egm-implementation-readiness`, `egm-codebase-details`]: Severity: Major
*   **Affected Scope:** [Lines 397](specs/002-workflow-tracker-mvp.md#L397), [399-402](specs/002-workflow-tracker-mvp.md#L399-L402)
*   **Discrepancy Description:** Nothing says how the installer gets its assets. The exact commands and strings are not given. There is no timeout, no PATH for the user manager, and no unit ordering. [IR-M10, IR-M16, IR-M17, CD-M14, CD-M15, SY-11]
*   ***AI Suggestion:*** PROPOSE FIX
*   ***Proposed Edit:*** "Hooks, units, and the extension are embedded with `//go:embed assets gnome-extension`. `install` runs in this order: (1) copy the binary to `~/.local/bin/`; (2) `git config --global --get trace2.eventTarget`, and if it is unset, `--set` it to `af_unix:stream:/run/user/<uid>/workflow-tracker/trace2.sock`; if it holds another value, skip this step, print both values, and continue; (3) write the units to `~/.config/systemd/user/`, then `systemctl --user daemon-reload` and `enable --now workflow-tracker.service workflow-tracker-analyze.timer`; (4) copy the extension; (5) warn if `/retro` is missing. `uninstall` undoes each step only where the value exactly equals what `install` wrote." Analyze unit: `TimeoutStartSec=infinity`, plus `Environment=PATH=` with the directories of `claude` and `codex` found at install time. No ordering on the collector is needed, because analyze no longer depends on it (see [7]). Split install and uninstall into sub-bullets.

### [19] Pruning gap and privacy permissions [`egm-design`, `egm-comprehension`, `egm-codebase-details`]: Severity: Major
*   **Affected Scope:** [Lines 42](specs/002-workflow-tracker-mvp.md#L42), [185-186](specs/002-workflow-tracker-mvp.md#L185-L186), [198](specs/002-workflow-tracker-mvp.md#L198)
*   **Discrepancy Description:** Loss from 30-day pruning is silent. Permissions cover only the archive. Focus time is presented as if it were active time. [DC-4, DC-8, DC-11, comprehension #10, CD-N9, ST-J4]
*   ***AI Suggestion:*** PROPOSE FIX
*   ***Proposed Edit:*** Line 198: "Visible as: `gaps.md` warns that Claude transcripts older than 30 days from the collector-down interval X-Y may be missing (derived from `collector_runs`)." Line 185: "All tracker data (`tracker.db` and its `-wal`/`-shm` files, `transcripts/`, `retros/`, `reports/`) is owner-only." Line 186: "No window titles, keystrokes, or mouse positions are captured." Goals and Overview: "focus intervals (which app had focus), not active time: locked or idle time is not removed".

### [20] Session indexing rules [`egm-implementation-readiness`, `egm-codebase-details`]: Severity: Major
*   **Affected Scope:** [Lines 271](specs/002-workflow-tracker-mvp.md#L271), [369-372](specs/002-workflow-tracker-mvp.md#L369-L372)
*   **Discrepancy Description:** The session key, the choice of archive version, the cwd rule, and the handling of subagent transcripts are undefined. [IR-M5, CD-M21]
*   ***AI Suggestion:*** PROPOSE FIX
*   ***Proposed Edit:*** "A session is keyed by tool and session ID. Only the unsuffixed (newest) archive copy is indexed. Project is taken from the first cwd recorded in the file. V5 also records the directory layout, including whether subagent transcripts are separate files. If they are, they are indexed under their parent session and not retro'd on their own."

### [21] Test and verification gaps [`egm-implementation-readiness`, `egm-codebase-details`]: Severity: Major
*   **Affected Scope:** [Lines 409-421](specs/002-workflow-tracker-mvp.md#L409-L421), [443-456](specs/002-workflow-tracker-mvp.md#L443-L456)
*   **Discrepancy Description:** These have no tests: install/register, hook scripts, retro selection, project association, config, server error paths, analyze orchestration, and focus derivation. Fixture directories are not listed. [IR-M19, IR-M21, CD-M17, CD-M18]
*   ***AI Suggestion:*** PROPOSE FIX
*   ***Proposed Edit:*** Add these tests:
    > - `internal/install/register_test.go`: temp repo; the existing hook is renamed and chained; status propagates; a linked worktree works; unregister restores the original.
    > - `assets/hooks/hooks_test.sh`: run through `go test` with a fake binary.
    > - `internal/analyze/select_test.go`: `> 3` is strict, the idle cutoff, the existing-retro skip, and the cursor window.
    > - `internal/transcripts/index_test.go`: project assignment.
    > - `internal/config/config_test.go`: defaults and unknown keys.
    > - `server_test.go`: invalid JSON, oversize lines, unknown types, `seq` gaps.
    > - `bundle_test.go`: the last focus event ends at the epoch end.

    List these fixture directories as Create targets: `internal/collector/testdata/trace2/`, `internal/transcripts/testdata/{claude,codex}/`, `internal/analyze/testdata/bundle/`. Add verification steps: gap lines after stopping the collector, a crash marker after `kill -9`, a failed sub-run listed in the report, commit latency with the collector stopped under 1 second, `0700` directory modes. State that the GNOME extension is verified manually only.

### [22] Runner timeout handling and empty weeks [`egm-implementation-readiness`, `egm-inventive-catalyst`]: Severity: Major
*   **Affected Scope:** [Line 387](specs/002-workflow-tracker-mvp.md#L387)
*   **Discrepancy Description:** The timeout mechanism is unspecified, failure is undefined, and a merge runs even on empty weeks. [IR-M9, IC-N4]
*   ***AI Suggestion:*** PROPOSE FIX
*   ***Proposed Edit:*** "`exec.CommandContext` with a 20-minute deadline, run in its own process group, and the group is killed on timeout. A run fails when it exits non-zero, times out, or leaves an empty output file. If the window has no records, `analyze` writes a one-line `report.md` ('No activity recorded in this period') and starts no CLI."

### [23] Glossary and term consistency [`egm-comprehension`, `egm-style`]: Severity: Major
*   **Affected Scope:** Whole document
*   **Discrepancy Description:** Epoch, retro, framed, NDJSON, Trace2 event, record ID, and sub-run are undefined or used inconsistently. [comprehension #2, #3, #12, #25, ST-J1, ST-C5, SY-2, SY-12, SY-23]
*   ***AI Suggestion:*** PROPOSE FIX
*   ***Proposed Edit:*** Add `### Terms` at the top of the Technical Plan:
    > - **Epoch:** one continuous connection of the GNOME extension to the collector.
    > - **Retro:** see [6].
    > - **Trace2 event:** one JSON line from git's built-in tracing (Git Trace2).
    > - **Hook record:** one message sent per tracker hook run.
    > - **Bundle:** the Markdown files exported for one analysis run.
    > - **Record ID:** `<prefix>-<id>`, where the prefix is `f-` focus_events, `g-` git_commands, `h-` git_hook_records, `t-` transcript_files, or `c-` commit.
    > - **NDJSON:** newline-delimited JSON, one object per line.

    Replace "framed" with "NDJSON". Write "sub-run" everywhere. Use "message" for socket data, "row" for stored data, and "event" only for Trace2 and focus.

### [24] Internal contradictions [`egm-comprehension`, `egm-style`, `egm-structural`, `egm-design`]: Severity: Major
*   **Affected Scope:** Lines 4, 16, 38, 40, 70, 91, 95, 97, 103, 137-140, 164, 171, 173
*   **Discrepancy Description:** [comprehension #5, #7, #18, #19; ST-M1, ST-M2, ST-M3, ST-M6, ST-C1, ST-C2; SR-4; DC-12, DC-16, DC-22]
*   ***AI Suggestion:*** PROPOSE FIX
*   ***Proposed Edit:***
    > - Diagram: `EXP --> RETRO` becomes `RETRO --> EXP`, and the `RETRO -- retro records --> DB` edge is removed.
    > - Line 97: delete "marked"; tracker sessions are excluded by cwd (line 171).
    > - Line 103: "four pieces of software (binary, extension, hook scripts) and three systemd user units".
    > - Line 173 and line 382: `unassigned/` holds focus intervals only.
    > - Line 38: "Tool output is kept, because transcripts are copied verbatim."
    > - Lines 16 and 40: "focused application", not "window".
    > - Lines 4 and 70: Open Questions becomes "`/retro` from non-interactive runs: gated by Step 0 check V1."
    > - Line 16: "decisions D001 and D002 of spec 001 (still a Draft)".
    > - Line 91: remove "animated"; spec 001's indicator had health states.
    > - Line 95: "the `--runner` flag (default from config)".
    > - Lines 88, 164, 196: Trace2-only repositories are listed in `gaps.md`.
    > - Line 93 heading: "Run splitting".

### [25] Selections table readability and placement [`egm-structural`, `egm-style`]: Severity: Major
*   **Affected Scope:** [Lines 74-97](specs/002-workflow-tracker-mvp.md#L74-L97), [99](specs/002-workflow-tracker-mvp.md#L99)
*   **Discrepancy Description:** Cells run to several hundred words. "Earlier" is wrong for rows dated 2026-12-08. The heading is not the standard name. [SR-3, SR-5, ST-M4, ST-M5, comprehension #22]
*   ***AI Suggestion:*** PROPOSE FIX
*   ***Proposed Edit:*** Rename the section to `## Selections`, with the intro "From the earlier draft, spec 001, and the 2026-12-08 scope reduction." Cut each cell to one line naming the choice and link to its Technical Plan subsection. The mechanism text already appears in those subsections, so nothing is lost. Rename `## Technical Plan (Architecture)` to `## Proposed Architecture`.

### [26] Spec 001 dependency not summarized [`egm-comprehension`]: Severity: Major
*   **Affected Scope:** [Line 16](specs/002-workflow-tracker-mvp.md#L16)
*   **Discrepancy Description:** The reader cannot tell what D001 and D002 decided. [comprehension #14]
*   ***AI Suggestion:*** PROPOSE FIX
*   ***Proposed Edit:*** Add to the Overview: "Spec 001 decided two things that this design keeps: desktop focus is captured by a GNOME Shell extension (D001), and the extension reports to the collector over a per-user Unix socket (D002). Its other proposals (window lifecycle records, the health indicator) are narrowed here."

### [27] README target text and "verified" claim [`egm-codebase-details`, `egm-style`]: Severity: Major
*   **Affected Scope:** [Lines 259](specs/002-workflow-tracker-mvp.md#L259), [436](specs/002-workflow-tracker-mvp.md#L436)
*   **Discrepancy Description:** Line 436 quotes README text that does not exist (orchestrator confirmed). "Verified 2026-12-08" overstates the evidence, because Step 0 has not run. [CD-M20, SY-1]
*   ***AI Suggestion:*** PROPOSE FIX
*   ***Proposed Edit:*** Line 436: "Replace the sentence 'The MVP design has completed EGM drafting; `design_draft.md` is the working copy.' with usage instructions". Line 259: "Target environment as recorded on 2026-12-08 (Step 0 re-checks behavior):".

---

## CONTEST

### [C1] Implementation plan too detailed (fixed numbers, file list) [`egm-zoom-out`]: Severity: Major
*   **Affected Scope:** [Lines 257-441](specs/002-workflow-tracker-mvp.md#L257-L441)
*   **Discrepancy Description:** Defer the file list and the tuning values until V1-V5 have run. [ZO-M7]
*   ***AI Suggestion:*** CONTEST
*   ***Justification:*** The implementation-readiness standard (`resources/document_standards/implementation-readiness-standard.md`, the zero-decision rule) requires exact files and values, and both Stage 9 reviewers failed the plan for having too few of them. The values are cheap to change after Step 0. Collapsing the packages is a matter of taste with no defect behind it. One part is kept: [27] marks the environment as "recorded", not "verified".

### [C2] Forward every git hook name [`egm-codebase-details`]: Severity: Blocker (B1 fix variant)
*   **Affected Scope:** [Lines 364-367](specs/002-workflow-tracker-mvp.md#L364-L367)
*   **Discrepancy Description:** CD-B1 proposes forwarding scripts for every client-side hook name.
*   ***AI Suggestion:*** CONTEST (the fix, not the finding)
*   ***Justification:*** Your decision 1 (per-repo registration, [1]) fixes the defect without touching any hook name outside the five, so forwarding every name is no longer needed.

---

## DECLINE (recorded, not fixed)

- **[D1]** Hook journal for downtime [IC-M4]: adds a second durable queue. Downtime is already a visible gap.
- **[D2]** Regex redaction of the transcript archive [IC-M6]: makes the archive non-verbatim. The exposure is stated instead ([19]).
- **[D3]** Checking or changing `cleanupPeriodDays` [IC-M5]: the setting name is unverified and the change would touch your Claude config. A derived gap is used instead ([19]).
- **[D4]** Worktree mapping with `git-common-dir` for project association, and title matching [IC-M7, IC-N3]: the limits are already stated. Titles were declined twice. (Paths are resolved with `realpath` before the root check, a one-line addition to Project Association [DC-20].)
- **[D5]** Merge cross-project index and worker pool [IC-M2, IC-N1]: scope.
- **[D6]** Per-source health thresholds, lock/idle detection, cost ceilings [DC-10, DC-11, DC-13]: already declined (indicator decision), or only a wording fix ([19]). `status` shows the last-seen time per source.
- **[D7]** Reordering the spec's sections, storage-verb normalization [SR-6, ST-C4]: churn.
- **[D8]** Dropping `config.json`, `--config-env`, and the merged coverage tables [ZO-N2, ZO-N5, ZO-N6, Stage 8 N-5]: these are minor and do not affect correctness.
- **[D9]** Remaining style nits [ST-J2, ST-J3, ST-J6, ST-C3, ST-C6, ST-C7, SY-13-SY-24, comprehension #20-#28 not covered above, IR-N*, CD-N* not covered above]: I will fix the ones inside sections I rewrite anyway. The others are left.
