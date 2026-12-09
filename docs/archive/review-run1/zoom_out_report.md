# Stage 5: Initial Zoom Out Review

- **Target:** `specs/002-workflow-tracker-mvp.md` (lines 1-468)
- **Date:** 2026-12-08
- **Reviewers:** `egm-zoom-out` (standard: `zoom-out-standard`), `egm-inventive-catalyst` (Mode: REVIEW)
- **Goldfish context:** README.md, specs/001-gnome-activity-capture.md, docs/research/{agent-and-git-activity, analysis-execution, zed-focus-capture, revision-storage}.md, docs/archive/design_draft_broad_mvp.md
- **Failed Reviewers:** none

Several findings would reverse decisions the author already approved. Those are marked **[reopens decision]**. They ask the author to confirm the trade-off again; they do not override it.

---

## Part A: Zoom-out (simplicity and scope)

**Verdict:** Context sufficiency passes. The goal is clear, and the cut from the broad draft is justified. No Blockers. Revise the Major items before implementation.

**Reuse search:** The workspace has no application code yet. The stdlib choices (`flag`, `embed`, systemd user units) are the platform defaults. The author's other project uses `modernc.org/sqlite`, a pure-Go driver (`~/Documents/Code/another-project/backend/go.mod:7`). This search timed out, so it is partial.

### Major

- **ZO-M1. Every analysis run is split into many CLI runs (lines 92-93, 174-177). [reopens decision]** Each run makes one sub-run per project, one focus/unassigned sub-run, and a merge run, and the doc admits this costs more "even for small weeks". The size problem behind it has not been measured. *Fix:* run one pass over one bundle by default. Keep the per-project folders, and split only above a stated size threshold, which goes in Open Questions.
- **ZO-M2. The weekly batch job needs the live collector to write (lines 170, 299-300, 377). [reopens decision]** `analyze` sends retro and run rows over the collector socket and aborts if the collector is down. *Fix:* let `analyze` open its own writable connection (WAL plus `busy_timeout`), or write retro and run records as files under `reports/<run-id>/` for the collector to import later. Drop the `retro` and `run` socket messages.
- **ZO-M3. The retro stage is an extra LLM pass the analysis does not need (lines 97, 172, 267, 282-285).** It runs one model call per transcript through a third-party skill. It needs its own selection rules, a `retros` table, and check V1. Its output appears in none of Goals 1-4, and the sub-runs already read the archived transcripts (line 174). *Fix:* remove retros from the MVP. That also takes V1 off the critical path.
- **ZO-M4. Transcript copier versioning is speculative (lines 151, 171, 284, 352).** The design versions copies (`.v<N>` files, a 4 KiB prefix hash, `source_missing_since`, a `version` column), but no research shows transcripts being rewritten. *Fix:* copy whenever size or mtime changes, with one archive path per source. If a file ever shrinks, log it and keep a single `.prev` copy.
- **ZO-M5. The git hook layer costs a lot for a small gain (lines 157-164, 196, 364-367, 396-397). [reopens decision]** It adds five hook scripts, a global `core.hooksPath`, hook chaining, installer guards, a second record type, and check V3. Over Trace2, the hooks add only `head_after` and the refs a push attempted. Commit details can be read from git when the analysis runs. *Fix:* ship with Trace2 plus analysis-time git reads. If the hooks stay, add the wrong-commit risk (line 225) to the Failure Behavior table.
- **ZO-M6. The runner supports two CLIs before the first report exists (lines 95, 168, 267-268, 386-387).** `claude -p` and `codex exec` each need their own flags, output handling, checks, and tests. *Fix:* implement one runner behind the `Run(...)` interface. Add the second later, with its V2 check required only at that point.
- **ZO-M7. The implementation plan goes into too much detail (lines 257-441).** It lists 26 target files and about ten packages for one binary. It also fixes tuning numbers (500 ms, a 100-entry queue, 10 s, 64 KiB, 20 min, 4 KiB) that checks V1-V5, which have not run yet, could change. *Fix:* use about three packages, mark the numbers as provisional, and defer the file list until V1-V5 are recorded.

### Nit

- **ZO-N1 (lines 259, 312):** `mattn/go-sqlite3` needs cgo. Confirm this choice against the author's pure-Go `modernc.org/sqlite` setup in another project.
- **ZO-N2 (lines 96, 168, 322):** the `runner` setting in `config.json` duplicates the `--runner` flag. Consider flags only and drop the config file.
- **ZO-N3 (lines 97, 171):** the rule for excluding the tracker's own runs is stated twice (marking and cwd). The cwd rule is enough.
- **ZO-N4 (lines 286, 377):** `analysis_runs` and `run.json` both record run outcomes. Keep one.
- **ZO-N5 (lines 279-280):** `collector_runs` and `source_epochs` could be one `coverage` table.
- **ZO-N6 (line 357):** `--config-env` is not used anywhere else. Remove it.
- **ZO-N7 (line 366):** "background-safe way" is unclear. State that the hook runs synchronously, its status is ignored, and its temp file is removed on exit.
- **ZO-N8 (line 162):** git push exit status 0 does not prove every ref was pushed (see the research doc). Say "the push command exited 0" instead.
- **ZO-N9 (lines 96, 402):** "runs at next login" and `Persistent=true` describe catch-up differently. Use one phrasing.

**Keep:** the three sources, the bundle-then-report flow, the explicit gap model, the attempt-versus-outcome split, the `~/Documents/Code/` boundary, and the first-directory project rule.

---

## Part B: Inventive Catalyst (false compromises)

**Verdict:** False compromises found. "No false compromise detected" does not apply.

### Major

- **IC-M1. The weekly window is set relative to the run time, so a late run leaves gaps (lines 96, 97, 168, 171, 286, 402).** `--since "7 days ago"` is resolved when the run starts. A catch-up run on Tuesday therefore skips days. Sessions that start before the boundary and were marked pending can fall outside the next window. *Fix:* use a cursor that starts at the last successful `analysis_runs.until`, select sessions that overlap the window, and carry pending sessions forward. *Liability:* adds state, and a long gap gives a very large first window.
- **IC-M2. The merge run sees only partial findings (lines 93, 174-175, 177).** Cross-project patterns are the merge's job, yet it gets only per-project summaries. *Fix:* also give it the paths to the session index and timeline, plus a compact cross-project index. *Liability:* more tokens.
- **IC-M3. Every week is split into sub-runs, even small weeks (lines 93, 174).** This duplicates ZO-M1. *Fix:* run a single pass when the bundle is under a size budget. *Liability:* two code paths to maintain, and a timeout fallback is needed.
- **IC-M4. Git events are lost while the collector is down (lines 88, 150, 153, 194, 223, 362, 367). [reopens decision]** *Fix:* hooks append to one bounded local journal that the collector imports when it starts. This differs from the rejected spool directory. (A file target for Trace2 would write unfiltered argv to disk, so it is not recommended.)
- **IC-M5. Transcript pruning after 30 days is accepted as silent loss (lines 194, 198).** *Fix:* in `status` and `analyze`, warn when the last successful copy is more than about 20 days old, and record that as a gap. The reviewer also suggests that `install` check Claude Code's transcript retention setting, which it thinks is `cleanupPeriodDays`. **This setting name is unverified.** Any change to the user's Claude config needs explicit consent. Add it to the Step 0 checks before relying on it.
- **IC-M6. Archived transcripts keep secrets as-is (lines 87, 185, 352).** *Fix:* on copy, redact known secret patterns line by line. This does not need to parse the transcript format. *Liability:* some secrets will be missed, the archive is no longer byte-identical, and append detection must use a hash of the source.
- **IC-M7. Linked worktrees and symlinked roots are dropped without notice (lines 164, 171, 181).** *Fix:* compare resolved real paths, and map each worktree to its repository with `git rev-parse --git-common-dir`.
- **IC-M8. Reads by the analysis CLI are not limited to the run folder, and V2 does not test that (lines 174, 177, 268, 387).** Read, Grep, and Glob can reach credential files, and the captured transcripts may contain injected instructions. *Fix:* restrict reads to the bundle, the project directory, and the archive, and extend V2 to check that other reads are refused.
- **IC-M9. Dropped focus events produce no gap record (lines 149, 155-156, 407).** Dropping the oldest event from the queue stretches the previous app's interval, so time is attributed to the wrong app. *Fix:* count the drops and send a `gap` record when the queue drains.
- **IC-M10. Analysis depends on the collector, and the timer does not wait for it (lines 89, 228, 327, 377, 402). [reopens decision]** This overlaps ZO-M2. Also, the analyze unit has no `After=`/`Wants=workflow-tracker.service`, so a catch-up run at login can start before the collector. *Fix:* add the unit ordering, and write directly under WAL or spool to a file.

### Nit

- **IC-N1 (lines 377, 387):** retros and sub-runs run one at a time with no overall deadline. Use a small worker pool and a total time limit.
- **IC-N2 (lines 164, 196, 224):** the installer refuses to install when a global `core.hooksPath` already exists. It could chain to the existing global hooks instead. *Liability:* a chaining bug would affect every repository.
- **IC-N3 (lines 90, 234):** focus time could be tied to a project by matching window titles to project names locally and sending only the matched name. This conflicts with "no window titles are sent", so it needs an author decision.
- **IC-N4 (line 96):** skip the merge run and write a one-line "no activity" report when the week has no records.

---

## Cross-reviewer agreement

| Theme | Zoom-out | Catalyst |
| :--- | :--- | :--- |
| Single pass by default, split only when large | ZO-M1 | IC-M3, IC-M2 |
| Analysis must not need the collector to be running | ZO-M2 | IC-M10 |
| Run time and token cost | ZO-M3, ZO-M6 | IC-N1, IC-N4 |

Most important to settle first: ZO-M3 (drop retros) and ZO-M1/IC-M3 (single pass). Each removes a whole stage and simplifies several other findings.
