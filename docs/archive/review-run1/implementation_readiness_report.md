# Stage 9: Implementation Readiness Test (DetailedRange, lines 257-468)

- **Target:** `specs/002-workflow-tracker-mvp.md`, lines 257-468
- **Date:** 2026-12-08
- **Mode:** uninterrupted, single pass
- **Reviewers:** `egm-implementation-readiness` and `egm-codebase-details` (standard: `implementation-readiness-standard`), plus `egm-style`
- **Failed Reviewers:** none
- **Overall verdict:** **NOT READY.** Both technical reviewers fail the plan under the zero-decision rule: an engineer would have to invent interfaces, formats, phase order, and several behaviors that affect security.

Prefixes: **IR-** implementation readiness, **CD-** codebase details, **SY-** style. When two reviewers raised the same issue, the entries are merged and both IDs are listed.

## Orchestrator checks

- **CD-M20 (README target text is missing): confirmed.** `README.md` does not contain "EGM workflow has not been started". Line 436 cannot be done as written.
- **IR-B3 / CD-B2 (redaction):** line 357 applies the URL rule to "any URL-like argument" and then to "hook stdin lines (pre-push remote URL)". The stdin part is factually wrong: git passes the pre-push remote URL as `$2`, and stdin carries the ref lines. The text does not say whether "any URL-like argument" covers `git_hook_records.args`. **Kept as a Blocker**, because a credential could be stored and the redaction point is not named.
- The `~/.claude/skills/retro` symlink exists, which resolves CD's UNVERIFIED note.
- Many findings below concern git hooks, retros, or analysis writes over the socket. Stage 8 recommends cutting those features. Findings that would go away with a cut are marked **[moot if cut]**.

---

## Blockers

- **IR-B1 / CD-M16. No phases or checkpoints (lines 302-441).** The 26 file items are a flat list in no dependency order. *Fix:* add phases, each ending in a buildable and testable checkpoint. Suggested order:
  1. config, store, protocol, redact
  2. collector loops
  3. hook client, hook scripts, and git-side install
  4. GNOME extension
  5. transcripts, bundle, runner, prompts, analyze
  6. systemd units and docs
- **CD-B1 / comprehension #1. A global `core.hooksPath` turns off every repo hook not in the list of five (lines 364-367, 452).** *Fix:* add a forwarding script for every client-side hook name, or drop the hooks (Stage 8). **[moot if cut]**
- **IR-B2. The collector's write path and store API are undefined (lines 327, 337-342, 347, 352).** The plan does not say that the copier and Trace2 loops send to the single writer goroutine. It gives no insert or query function signatures and no writer message type. server.go has no handling for `retro` or `run`. *Fix:* add a short interface section covering the writer message type, the store.go signatures, the rule that only the writer touches the database, and the reply each message type gets.
- **IR-B3 / CD-B2. Redaction is pointed at the wrong data, and the redaction point is not named (lines 283, 298, 357).** The pre-push remote URL is in `$2`, not stdin. The `git_hook_records.args` column is not clearly redacted. *Fix:* apply the URL rule to hook args, name one redaction point (the collector before insert is suggested), and add tests with credentials in pre-push `$2`. **[moot if hooks are cut]**
- **IR-B4 / CD-M2 / SY-6. Hook script execution is ambiguous (lines 362, 366-367).** "Background-safe way" does not say foreground or background. The script calls `workflow-tracker` by bare name, and PATH may not include `~/.local/bin` when git is started from a GUI. *Fix:* run it in the foreground within the 500 ms deadline, have the installer write the binary's absolute path, and ignore the exit status. **[moot if cut]**

## Major

### Git and Trace2

- **IR-B4 / CD-M1. Linked worktrees: `--git-dir` points to `.git/worktrees/<name>`, which has no hooks.** Use `--path-format=absolute --git-common-dir`. Do not use `--git-path hooks/<name>`: with `core.hooksPath` set, it points back at the tracker folder and recurses. **[moot if cut]**
- **IR-M1. The Trace2 keep rule is inconsistent: "repo or cwd" (line 347) against cwd only (lines 88, 150, 159).** Pick one rule and add a test for each combination.
- **IR-M2 / CD-M3. The Trace2 JSON keys, the child-process handling, and the `parent_sid` fill are not specified (line 347).** Child processes such as `rev-parse` and `remote-https` would get rows of their own. Whether `cwd` arrives as a separate event is UNVERIFIED. *Fix:* extend V4 to save fixtures under `internal/collector/testdata/trace2/` and record the exact keys. Keep only top-level commands. State which of `exit` and `atexit` wins.
- **IR-M3 / SY-4. The one-hour sweep has no interval, and in-memory state is lost on restart (line 347).** *Fix:* add a 5-minute ticker, discard in-flight state on restart, and record a gap row.
- **IR-M20 / CD-M4. `GIT_TRACE2_EVENT=0` may not override a `trace2.eventTarget` set in config, and the shell scripts' own `git rev-parse` calls leak into Trace2 (lines 362, 366).** *Fix:* export the variable at the top of each script, and add a V6 check (or extend V4) to prove that it suppresses the config target.
- **IR-M15. The V3 fallback join (line 269) is a second algorithm, and the schema has no `join_method` column.** Make V3 a hard gate, or specify the fallback fully. **[moot if cut]**

### Socket protocol and extension

- **IR-M6 / CD-M5 / CD-M6. The protocol has no idempotency key, the reconnect and replay epoch is undefined, the hook client's ack wait is undefined, and a 64 KiB stdin can exceed the 64 KiB line limit.** *Fix:* add a unique `(source, id)` constraint and treat a duplicate as an ack. Define replay, or drop records on reconnect and record a gap. Wait for the ack up to the deadline. Cap the payload at 16-32 KiB and add a `truncated` flag. State the error reply for malformed JSON, an unknown type, and missing fields.
- **SY-3. The `hello` reply `status` is missing from the reply rules on line 292.**
- **CD-M7 / IR-M18. GNOME API: `Shell.WindowTracker.get_window_app` is an instance method.** Use `Shell.WindowTracker.get_default().get_window_app(window)` and then `.get_id()`. The plan leaves these unnamed: the ESM imports, `Main.panel.addToStatusArea`, `GLib.get_user_runtime_dir()`, the `Gio.SocketClient` / `UnixSocketAddress` calls, `DataInputStream.read_line_async`, the icon names, how initial focus is read (`global.display.focus_window`), the `metadata.json` fields, and the id scheme. Confirm these against the Shell 46 source.
- **IR-M7 / CD-M9. A null `app_id` means two different things.** It is used both for "no focused window" and for "a window that has no app". *Fix:* use `app_id="unknown"`, or add a `focus_kind` field.
- **IR-M7 / CD-M8 (also IC-M9 and comprehension #9). Dropping from the 100-entry queue loses focus records silently.** *Fix:* detect gaps from `seq`, or remove the queue (Stage 8 N-2).

### Transcripts and analysis

- **IR-M4 / CD-M10 / SY-7. The copier's decision table is incomplete.** Not covered: a file whose size is unchanged but whose mtime changed, which archive path is current after a version split, the `.v<N>` name format, the prefix hash algorithm and the column that stores it, and a partial trailing line. *Fix:* write out a decision table for every case, or adopt the simpler Stage 8 rule (copy on change, keep a `.prev` copy on shrink, skip a partial last line).
- **IR-M5. The session key, version dedup, cwd rule, "current size", and which mtime is meant are all undefined (lines 371-377).**
- **CD-M21. `**/*.jsonl` may pick up nested subagent transcripts (UNVERIFIED).** V5 should record the directory layout, and the plan should say whether those files are included.
- **CD-M11. Retro output contradicts the read-only runner.** Line 172 says the agent "writes the result to a file", but the runner has no Write tool. *Fix:* the runner captures stdout or `--output-last-message` and the tracker writes the file. **[moot if retros are cut]**
- **IR-M8 / CD-M12. The runner's read scope is undefined, and `--allowedTools` approves tools rather than restricting them.** The comma-separated form is UNVERIFIED. The plan does not say whether sub-runs can read the project and the archive, or anything at all. *Fix:* extend V2 to test reads inside and outside the allowed set. Name the flags, such as `--add-dir` and `--disallowedTools`, if they exist in the pinned version.
- **CD-M13. Codex: `codex exec` may need `--skip-git-repo-check` because `reports/<run-id>/` is not a git repo. Slash-command syntax differs between CLIs. Nothing says what happens if V1 fails for one runner (UNVERIFIED).** *Fix:* add these to V2, and write a prompt per runner. **[partly moot if one runner ships, ZO-M6]**
- **IR-M9. The runner timeout is not defined.** *Fix:* use `exec.CommandContext` and kill the process group. Record `status=timeout`. An empty output file counts as a failure.
- **IR-M13. The bundle, `findings.md`, `report.md`, and `run.json` formats are not specified.** Golden-file tests cannot be written without them. *Fix:* add one example line or heading set per file.
- **IR-M14 / SY-19. The prompts are prose only.** *Fix:* name the placeholders (`{{BUNDLE_DIR}}`, `{{PROJECT_DIR}}`, `{{OUTPUT_PATH}}`) and the required output headings.
- **IR-M11 / SY-10 / CD-M14. `--since "7 days ago"` is not a defined format.** *Fix:* define `YYYY-MM-DD` (or a cursor taken from the last run). Make the window `[since, until)`.
- **IR-M12 / CD-M19. Concurrency is not handled.** Two collectors could run at once, and "stale socket" removal could delete a live socket. Two analyze runs could overlap. Failed retros are retried forever. The `analysis_runs.status` values are not listed. Orphaned epochs are not closed after a crash. *Fix:* use a `flock` for the collector, use an analyze lock or rely on unique run folders, list the status values, and close orphaned epochs at startup.
- **SY-8. Analyze exit status contradicts itself.** An abort when the collector is down exits 0 under the "merge failed only" rule. **[moot if analyze stops writing over the socket]**

### Install and systemd

- **IR-M16 / CD-M15. Installer assets: there is no `//go:embed` for the hooks, units, or extension. The exact expected config strings, the `git config` and `systemctl --user` commands, the destination paths, and the uninstall matching rule are not given.**
- **IR-M10 / IR-M17 / CD-M14. The systemd units are incomplete.** They have no `TimeoutStartSec` and no `Environment=PATH` (the user manager may not find `claude` or `codex`), and no `After=`/`Wants=` on the collector. *Fix:* add those, or config keys `claude_bin` and `codex_bin`.
- **SY-11. One 140-word bullet covers install and uninstall, and "stops" is ambiguous (line 397).** Split it into steps and state what "stop" covers.

### Tests and verification

- **IR-M19 / CD-M18. These have no tests:** retro selection, project association, config defaults and unknown keys, store schema version, server error paths and duplicate ids, hook client, install and uninstall, the hook scripts (no shell test at all), analyze orchestration, focus interval derivation, and copier edge cases. State that the GNOME extension is verified manually only.
- **IR-M21. These checks are missing:** gap rows after an outage, crash recovery, a failed sub-run appearing in the report, commit latency with the collector absent, directory modes `0700`, `GIT_TRACE2_EVENT=0`, and the locks.
- **CD-M17 / IR-N11. Fixture directories are not listed as Create targets** (`testdata/trace2`, `testdata/bundle`, `internal/transcripts/testdata/{claude,codex}`).
- **CD-M20 (confirmed). Line 436 quotes README text that does not exist.** *Fix:* quote README line 9 instead.

### Style (Major)

- **SY-1 (line 259).** "verified 2026-12-08" overstates what happened, because Step 0 has not run. Say "recorded at drafting".
- **SY-2 (line 288).** Map the record-ID prefixes to tables: `f-` focus_events, `g-` git_commands, `h-` git_hook_records, `t-` transcript_files, `r-` retros.
- **SY-5 (line 357).** Name the replacement value (`REDACTED`, key kept). Explain what `--config-env` redaction means, since its value is an environment variable name, not a secret.
- **SY-9 / IR-N2 / CD-N3 (line 322).** Give defaults for `claude_projects_dir` and `codex_sessions_dir`.
- **SY-12.** The terms drift. Use "message" for socket payloads, "row" for stored data, and "event" for Trace2 and focus input only. Write "sub-run" and "subrun" the same way everywhere.

## Nits

- **IR-N1:** create `docs/research/mvp-verification.md` as the first Step 0 action.
- **IR-N3:** state the `$XDG_CONFIG_HOME` default.
- **IR-N4:** define how `status` tests that the collector is reachable.
- **IR-N5:** the Trace2 tests should cover interleaved sids and parent/child processes.
- **IR-N7:** V5 fixture path: `internal/transcripts/testdata/{claude,codex}/`.
- **IR-N8:** state the encoding of `git_hook_records.args`, for example a JSON array.
- **IR-N9:** add indexes on the time columns.
- **IR-N10:** add `Description=` to the units.
- **IR-N12:** give the retro file naming and location.
- **CD-N1:** Go 1.27, Claude Code 2.1.339, and codex-cli 0.167.0 are UNVERIFIED by the reviewer.
- **CD-N2:** say whether the pragmas go in the DSN or are PRAGMA statements, and state how read-only mode is opened (`mode=ro`).
- **CD-N4:** remove a stale socket only after a probe or lock confirms nothing owns it.
- **CD-N6:** `sid` is nullable in the table but not in the protocol.
- **CD-N7:** write the gofmt check as `test -z "$(gofmt -l .)"`.
- **CD-N8:** give the hook temp file location and its cleanup on signals.
- **CD-N9:** set `0600` on `tracker.db`, `-wal`, and `-shm`.
- **CD-N10:** "marked" (spec line 97) does not match the cwd-only exclusion.
- **Style SY-13 to SY-24:**
  - Simplify the `collector_runs` parenthetical.
  - Remove the duplicates of the "single dependency" and "one object per line" statements.
  - Split the 60+ word sentences (lines 327, 342, 407).
  - Change "errors go nowhere" to "errors are discarded".
  - Name the literal paths.
  - Line 450: say "no `git_commands` row".
  - Lines 426 and 441: say "agent-side hooks".
  - Expand NDJSON on first use.
  - Define "epoch" at line 280.
  - Make the Step 0 "Blocks" column name the full step.

## Checked and consistent (UNVERIFIED against live documentation)

- Git: `trace2.eventTarget`, `core.hooksPath`, `GIT_TRACE2_PARENT_SID`, the `af_unix:stream:` form, and the hook args and stdin for post-rewrite, pre-push, post-checkout, and post-merge.
- systemd: `%h`, `Type=oneshot`, `Restart=on-failure`, `OnCalendar=Sun 22:00`, `Persistent=true`.
- CLI: `claude -p`, `codex exec --sandbox read-only`, `--output-last-message`.
- GNOME 46: ESM modules, `PanelMenu.Button`, `notify::focus-window`, and the extension paths.
- SQLite: WAL, `busy_timeout`, `foreign_keys`, `user_version`.

## Zero-decision list (the plan must decide these)

1. Hook execution mode and timeout (or drop the hooks).
2. The Trace2 keep rule, the top-level filter, and the JSON keys.
3. Socket dedup, reconnect, and replay.
4. Null focus against an unknown app.
5. Archive version naming and the partial-line rule.
6. Session key and version selection.
7. The V3 fallback join.
8. Bundle, findings, report, and `run.json` formats.
9. Prompt contents and placeholders.
10. Runner read permissions and flags.
11. Extension icons, socket path, and id scheme.
12. The embed mechanism for installer assets.
13. The `--since` format.
14. Phase order and checkpoints.

## Effect of the Stage 8 cuts

If the author drops hooks, retros, socket writes from analyze, and the second runner, these findings go away or shrink: CD-B1, IR-B3/CD-B2, IR-B4, IR-M15, CD-M1, CD-M2, CD-M4 (partly), CD-M5, CD-M11, CD-M13 (partly), CD-M19, SY-8, and parts of IR-M6, IR-M12, IR-M16, IR-M18, and IR-M19. **Decide on the cuts before revising this section.**
