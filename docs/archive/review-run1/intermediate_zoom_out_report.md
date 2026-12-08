# Stage 8: Intermediate Zoom Out Review

- **Target:** `specs/002-workflow-tracker-mvp.md` (lines 1-468). It has not been edited since Stages 5-7.
- **Date:** 2026-12-08
- **Reviewer:** `egm-zoom-out` (standard: `zoom-out-standard`). It also read `zoom_out_report.md`, `comprehension_report.md`, and `critic_report.md`.
- **Task:** Audit the fixes proposed in Stages 6 and 7 for scope growth. Classify each one as ADOPT, ADOPT-SIMPLER, or DEFER/REJECT.
- **Failed Reviewers:** none

## Summary

Most proposed fixes are text edits, and those are cheap. About ten proposals would add new mechanisms instead. They are listed below as rejected or deferred:

- a hook forwarder for every git hook name
- prefix-hash versioning
- approximate joins
- a hook journal
- per-source health fields
- analysis locks
- regex redaction of secrets in the archive
- a path-restriction layer for reads
- carrying sessions forward between runs
- worker pools

Three cuts remove the largest share of findings across all reports:

1. Git hooks (ZO-M5)
2. Retros (ZO-M3)
3. SQLite writes from `analyze` (ZO-M2, files only)

Make these cuts first. Then write the glossary and the text fixes, so they describe the final design.

## 1. Cuts that remove other findings

### A. Drop the git hooks and use Trace2 plus `git log` at analysis time (ZO-M5)

| Finding | Verdict | Reason |
| :--- | :--- | :--- |
| Comprehension #1 (Blocker: hook coexistence) | REJECT the "forward every hook name" fix. ADOPT-SIMPLER: drop the hooks | A forwarder for about 25 hook names would sit in the commit path of every repository. That is the riskiest code in the MVP. |
| DC-3 (commit fields promised but not captured) | ADOPT via `git log` at analysis time | This also covers commits made while the collector was down, and commits in husky repos. |
| DC-1 (hook stdin and timeout) | ADOPT-SIMPLER | Becomes moot. Keep one check: `git push` finishes when the Trace2 listener accepts the connection and never reads. Add it to V4. |
| DC-2 (approximate join) | REJECT | Becomes moot. |
| DC-9 (argv secrets) | ADOPT-SIMPLER | Add one rule: drop the values of `-m` and `--message`. Commit messages come from `git log`. |
| IC-M4 (hook journal), IC-N2 (chain to global hooks) | REJECT | Becomes moot. A journal is a second durable queue. |

### B. `analyze` writes files only, never SQLite (ZO-M2)

- **ADOPT-SIMPLER.** Drop the `retro` and `run` socket messages, the `analysis_runs` table, the `analyze` value of `hello.source`, and the abort when the collector is down. This removes comprehension #4, IC-M10, and the question of timer ordering.
- **N-1 (new): ZO-M2's first option would be a regression.** That option lets `analyze` open its own writable connection. This creates a second SQLite writer, which the Alternatives section already rejected (line 229, "needs two SQLite writers"). **Use the files option.**
- **Catch-up window (comprehension #8, IC-M1, DC-23): ADOPT-SIMPLER.** The cursor is the `until` value in the latest successful `reports/*/run.json`. The first window is capped at 14 days. Drop `--since "7 days ago"`. `--since` accepts `YYYY-MM-DD` only (comprehension #17).
- **IC-M1 carry-forward: REJECT.** Select sessions that overlap the window. A session that spans two windows appears in both reports, and that is harmless.

### C. Drop retros (ZO-M3)

- This makes DC-18 moot. It also removes the installer's skill symlinks and the pinned dependency on the third-party skill repository.
- **DC-13 (cost ceiling): DEFER.** Keep the 20-minute timeout. Add one sentence with the expected number of runs per week.
- **DC-14 (analysis lock): DEFER.** Run IDs are unique and `analyze` no longer writes SQLite, so overlapping runs waste tokens but cannot corrupt data.
- **Glossary (comprehension #2, ST-J1): ADOPT after the cuts.** Define only the terms that remain: Trace2 event, bundle, sub-run/merge, record ID, and epoch.

### D. Transcript copier (ZO-M4 against DC-5)

- Skip an incomplete last line when parsing: **ADOPT.**
- Versioning: **ADOPT-SIMPLER.** Copy when size or mtime changes. Keep one `.prev` copy, and only when the file shrank. Do not hash prefixes. State that a rewrite which keeps the same size, or grows, is a known loss. This also covers comprehension #13, because the mtime changes in that case.
- Wait for a stable mtime before copying: **REJECT.**
- IC-M6 (regex redaction of secrets in the archive): **REJECT.** It makes the archive non-verbatim, which defeats the reason for copying. State the exposure, and apply the `0700`/`0600` permissions to all tracker data (the permissions part of DC-8: **ADOPT**).
- DC-4 and comprehension #10 (pruning loss): **ADOPT-SIMPLER.** At analysis time, derive the warning from `collector_runs`: "down from X to Y; transcripts from that window that are older than 30 days may be missing." **REJECT** the IC-M5 check of the `cleanupPeriodDays` config, because the setting name is unverified and it would change the user's config.
- DC-7 (the archive holds sessions from outside the root): filtering at copy time needs the transcripts to be parsed, which the spec forbids. The alternative is to reword Goal 1. **This widens the privacy exposure, so the author must decide (N-8).**
- DC-20 (`realpath` before the root check): **ADOPT.** IC-M7 worktree mapping with `git-common-dir`: **REJECT.** Line 181 already states this limit.

### E. Focus capture

- **IC-M9 and comprehension #9 (dropped focus events): ADOPT-SIMPLER.** The collector treats a skipped per-connection `seq` as a gap, so no new message type is needed. A new `hello` resets `seq` (N-11).
- **DC-10 (source freshness): ADOPT-SIMPLER.** `status` prints the last-seen time per source. REJECT thresholds and health fields, which the author already declined.
- **DC-11 (locked or idle time): wording only.** Say "focused-application intervals, not active time".
- **DC-12: ADOPT as wording.** Spec 001 is a Draft with D001 and D002 accepted. Remove the reference to an "animated indicator" (line 91), which does not appear in spec 001.
- **IC-N3 (match window titles to projects): REJECT.** The author has declined window titles twice.
- **Comprehension #14 (summarize spec 001 in 2-3 sentences): ADOPT.**

### F. Runner

- **DC-6 and IC-M8 (read scope): ADOPT-SIMPLER.** Do not build a path-restriction layer. Extend V2 to record what each CLI's flags can restrict. State the real exposure in Privacy. "Read-only toward projects" overstates the control.
- **IC-M3 and ZO-M1: ADOPT.** The MVP ships a single pass only, as one code path. Add splitting only when a measured bundle exceeds a budget.
- **IC-M2 (cross-project index): REJECT** for the MVP. **IC-N1 (worker pool): REJECT.** **IC-N4 (skip the merge when the week is empty): ADOPT.**

### G. Structure and style

- **SR-1: ADOPT-SIMPLER.** Move Failure Behavior and Privacy under `## Risks & Mitigations`, and add one sentence on scale limits.
- **SR-2: ADOPT-SIMPLER.** One line each for language, storage, retention, and the runtime. For the runtime, the alternative is "call the model API directly".
- **SR-3 and ST-M5: ADOPT-SIMPLER.** Cut each table cell to one line and move the rationale into Alternatives. Do not move the rows into architecture subsections.
- **SR-6 (reorder sections) and ST-C4 (storage verbs): DEFER.** This is churn with little value.
- **DC-17: ADOPT-SIMPLER.** Add "chosen because" only where a reason is known. Otherwise write "no reason recorded". Do not invent rationales.
- **ADOPT these one-line edits:** SR-4, SR-5, SR-7, SR-8, SR-9, ST-M1, ST-M2, ST-M3, ST-M4, ST-M6, ST-C1, ST-C2, ST-J4, ST-J5, ST-J6, DC-16, DC-21, DC-22, and comprehension #5, #7, #12, #16, #18, #19, #21, #24, #25, #26, #28.
- Comprehension #20 and #23: delete "workflow groups" (line 20) and the MCP mention instead of defining them.

## 2. Recommended resolutions for the author's decisions

1. **Retros: drop them.** Sub-runs read the transcripts directly.
2. **Transcript versioning: simplify.** Copy on size or mtime change, keep a `.prev` copy on shrink, and skip a partial last line.
3. **Git hooks: drop them.** Use Trace2 plus `git log` at analysis time. This removes the comprehension Blocker, DC-1, DC-2, V3, and the installer guard. What is lost: per-ref push intent, which git cannot confirm anyway (ZO-N8).
4. **Goal 1 commit detail:** "Git commands and outcomes are captured live. Commit details are read from the repositories at analysis time." *Trade-off:* `git log` shows the current history, so commits that were later rebased or amended can be missing, although Trace2 still records the rebase or amend. A repository that has been moved or deleted becomes unreadable (N-10). Add both to Failure Behavior.
5. **Structure:** rename sections, move sections, shorten cells, and add one-line alternatives. Do not reorder.

## 3. New simplicity issues (not in zoom_out_report.md)

- **N-1:** ZO-M2's writable-connection option is a regression. See 1B.
- **N-2: Remove the extension's queue of unacknowledged records (lines 149, 407).** When the extension disconnects, the epoch closes and the gap is recorded anyway. Send only while connected, and keep the single in-flight record and the 10-second reconnect. This removes the 100/10 s tuning values and the IC-M9 drop policy.
- **N-3: Simplify the Trace2 state machine (lines 347-348).** Track which `sid`s started under the root, store the kept raw lines, and join `start`, `cmd_name`, `exit`, and `atexit` at export. This removes the one-hour flush.
- **N-4: Use one bundle layout for a single pass.** One `timeline.md` with a project column, one `sessions.md`, and one `gaps.md`. Add per-project folders only when splitting arrives.
- **N-5: Drop `config.json`.** Use flags for runner and dates, and env overrides for test paths.
- **N-6:** with retros gone, the 2-hour rule only marks sessions that may be incomplete. List them in `gaps.md`.
- **N-7: Step 0 shrinks** to V2 (now including read scope), V4 (now with the hang test), and V5. V1 and V3 are no longer needed.
- **N-8: Archiving every session (DC-7) widens what is stored about non-project work.** This is an author decision, not a wording fix.
- **N-9:** remove `analyze` from the `hello.source` enum.
- **N-10:** `git log` cannot be read for repositories that were moved or deleted. Add this to Failure Behavior.
- **N-11:** state that a new `hello` resets `seq`.
- **N-12: Order of work:** cut hooks, then retros, then the analyze write path, then fix the wording of what remains.

## Orchestrator note

Several of the recommendations above reverse decisions the author approved on 2026-12-08: hooks, retros, the single writer for analysis records, two runners, and transcript versioning. This stage treats them as proposals for the author to confirm. None has been applied to the spec.
