# Stage 7: Critic Review (FeatureRange, lines 1-256)

- **Target:** `specs/002-workflow-tracker-mvp.md`, lines 1-256
- **Date:** 2026-12-08
- **Mode:** uninterrupted, single pass (no review loop)
- **Reviewers:** `egm-design` and `egm-structural` (standard: `feature-spec-standard`), `egm-style`
- **Goldfish context:** the same set as Stage 5. The design critic used only spec 001. The structural reviewer used none.
- **Failed Reviewers:** none

## Orchestrator checks against the full document

The reviewers saw only lines 1-256. I checked their main claims against the whole file:

- **DC-1 (hook stdin and blocking):** the Detailed Implementation Plan already handles this. Line 362 sets a 500 ms total deadline and says the hook always exits 0. Line 366 saves stdin to a temp file and replays it to the repo's hook. The feature spec (lines 87, 160) does not say either, so the finding is **downgraded from Blocker to Major**: the feature spec should state these guarantees.
- **DC-2 (join key) and DC-18 (`/retro` non-interactive):** checks V3 and V1 in Step 0 (lines 267-269) already gate these. The fallback for a missing `/retro` is still undefined.
- **DC-3 (commit fields):** confirmed. `git_hook_records` (line 283) stores only `head_after`. Author, message, and changed paths are never captured, but Goal 1 (line 39) promises them. Zoom-out ZO-M5 offers a cheap fix: read them from git at analysis time.
- **DC-6 (analysis tool restriction):** partly addressed. Line 387 passes `--allowedTools Read,Grep,Glob` and `--sandbox read-only`, which rules out shell and writes. Reads anywhere on the filesystem are still allowed, which matches Stage 5 IC-M8. The feature spec (line 177) mentions only edits.
- **DC-9 (argv secrets):** confirmed. `git_commands.argv_redacted` (line 282) stores the full argv, so the message text from `git commit -m` is stored.

---

## Design critic (`egm-design`)

**Verdict:** The design holds together, but it is not ready to implement as written.

### Major (DC-1 downgraded from Blocker; see above)

- **DC-1 (lines 87, 160): the feature spec does not state hook safety.** It does not say that stdin is buffered and replayed, that the send has a hard timeout, that the hook never waits for an ack, or that Trace2 writes never block. *Fix:* state these guarantees in the Git Capture section. Add acceptance tests: a repo `pre-push` hook still receives refs on stdin, and `git push` finishes with the collector stopped and with the collector hung.
- **DC-2 (lines 87, 162): the `GIT_TRACE2_PARENT_SID` join is an assumption.** *Fix:* the V3 gate exists. Name the fallback join (repo path plus time window) in the spec and label fallback joins as approximate.
- **DC-3 (lines 39, 150, 160): Goal 1 promises commit author, message, and paths that are never captured.** Commits made before install, and commits in husky repos, are not captured either. *Fix:* read the fields from git at analysis time (ZO-M5), or narrow Goal 1. State the pre-install and husky limits.
- **DC-4 (lines 42, 198): the 30-day pruning loss is silent, which contradicts the gap goal.** *Fix:* at startup, compare the last stop time with now. If the outage is longer than 30 days, record an estimated gap. (Same as IC-M5 and CT-10.)
- **DC-5 (lines 42, 151): a rewrite that keeps or grows the size overwrites the old copy, and a partial last line can be archived.** *Fix:* version when the old copy is not a byte prefix of the new one, have the parser skip an incomplete last line, and wait for a stable mtime before copying. This **conflicts with ZO-M4**, which says to drop versioning, so the author must choose. A middle option: compare prefixes, and keep a `.prev` copy only when the prefix changes.
- **DC-6 (lines 93-95, 177): transcripts are untrusted input to the analysis CLIs.** *Fix:* restrict reads to the bundle, the project, and the archive, and make that an acceptance check (same as IC-M8).
- **DC-7 (lines 34, 151, 171): the copy job archives sessions from outside `~/Documents/Code/`.** Goal 1 says retention is limited to projects. *Fix:* filter at copy time, or reword Goal 1 to say the boundary is applied at analysis time.
- **DC-8 (lines 85, 185): there is no way to purge or exclude data.** There is no `forget` command, no list of excluded projects, and `0700`/`0600` covers only the archive. *Fix:* add an exclude list, apply the permissions to all tracker data, and add a note about backups. A `forget` command is optional. Weigh it against the scope cut.
- **DC-9 (lines 150, 160, 187): argv can carry secrets beyond the two redaction patterns.** *Fix:* state which argv fields are stored. Consider storing `cmd_name` plus flags only.
- **DC-10 (lines 91, 194-196): failures of the Trace2 socket, hooks, and copier surface only in the weekly report.** *Fix:* record `last_seen` and the last error per source, and have `status` show freshness.
- **DC-11 (lines 16, 90): focus time includes time while the screen is locked, idle, or suspended.** *Fix:* call the data "focus intervals, not active time", or add lock and idle boundaries.
- **DC-12 (lines 16, 82-91): spec 001 is still a Draft, but line 16 calls it "accepted".** Line 91 also refers to an "animated indicator" that spec 001 does not describe. *Fix:* correct both, and list the spec 001 open questions this MVP depends on.
- **DC-13 (lines 93, 96-97, 172): there is no cost estimate or token ceiling, and re-retro on growth is unbounded.** *Fix:* add expected runs per week, a token ceiling per run, and a maximum transcript size.
- **DC-14 (lines 96-97): nothing stops overlapping runs (timer, catch-up, manual).** *Fix:* take one analysis lock, and make retro inserts conditional on (path, size).
- **DC-15 (lines 147-148): a panic in the collector is not handled.** *Fix:* use `Restart=on-failure`, recover panics in each goroutine, and treat each restart as a gap boundary.
- **DC-16 (lines 97, 171): the "marked" tracker sessions** duplicate CT-7, ZO-N3, and ST-C2. Use the cwd rule.
- **DC-17 (lines 207-255): the alternatives list the rejected option's downside but not why the chosen option wins.** *Fix:* add "Chosen because ...; accepted cost ..." to each entry, or "author selection, no stated rationale".
- **DC-18 (line 72): nothing says what happens if `/retro` cannot run non-interactively.** *Fix:* skip retros and list "retro unavailable" in `gaps.md`. (Moot if ZO-M3 removes retros.)
- **DC-19 (lines 16-18, 174): cited record IDs are never checked.** *Fix:* check each cited ID against the export manifest and mark unmatched ones.

### Nit

- **DC-20 (line 181):** resolve paths with `realpath` before the root check (same as IC-M7).
- **DC-21 (line 150):** name the Trace2 event that carries the path used for filtering (`def_repo`). (Same as CT-6.)
- **DC-22 (lines 38, 87):** tool output is always kept, because the copy is verbatim. Say so. (Same as ST-M1.)
- **DC-23 (line 96):** define the catch-up window (same as IC-M1).

**Open questions the spec should list:** whether history from before install is captured, the sandbox flags for each CLI, whether the data directory is included in home-directory backups, and which spec 001 open questions this MVP resolves.

---

## Structural (`egm-structural`)

**Verdict:** The document does not meet the feature-spec standard. The heading hierarchy is clean, but there is no Risks & Mitigations section, several core decisions have no alternatives, and some content sits in the wrong section.

- **SR-1, Blocker (lines 99-199): there is no Risks & Mitigations section.** Failure Behavior (lines 190-199) lists effects but no mitigations. Privacy sits inside the architecture section, and scale limits are never stated. *Fix:* add `## Risks & Mitigations` before Alternatives. Move Privacy and Security and Failure Behavior into it, and add a mitigation per risk. Add scale limits: the 30-day pruning window, the cost of split runs, and archive growth.
- **SR-2, Blocker (lines 80-86, 201-255): several decisions have no alternatives.** Language (Go), storage (SQLite), the project boundary, retention, and the non-interactive CLI runtime are each chosen without one. The rationale at line 255 is not a trade-off. *Fix:* add alternatives for Language, Storage, and Retention, each with a concrete trade-off.
  - *Orchestrator note:* for a single-author MVP, one line per decision is enough to meet the standard ("SQLite over flat JSONL: needs queries across sources").
- **SR-3, Major (lines 74-97): architecture decisions sit in "Earlier Selections", before the architecture.** The cells are multi-sentence. *Fix:* move each row into its architecture subsection, or shorten each cell to a one-line summary and link to the subsection.
- **SR-4, Major (lines 4, 68-72): Open Questions is stale ("will be decided ... while drafting").** *Fix:* say "Gated by Step 0 check V1", or update the status line.
- **SR-5, Major (line 99): the architecture heading does not use the standard's name.** *Fix:* rename it to `## Proposed Architecture`.
- **SR-6, Major: the sections are out of order.** *Fix:* Overview, Problem, Goals, Non-Goals, Proposed Architecture, Alternatives, Risks & Mitigations, Open Questions.
- **SR-7, Nit (line 20):** this line repeats the non-goals list. Link to Non-Goals instead.
- **SR-8, Nit (line 48):** "Project context is read at analysis time" is a design rule, not a goal. Move it.
- **SR-9, Nit (line 203):** change "Where the author gave no reason" to "Where no reason was recorded".

---

## Style (`egm-style`)

**Verdict:** Needs revision. No Blockers. The prose is mostly plain. The problems are contradictions between sections and overloaded table cells.

### Major

- **ST-M1 (lines 38, 87):** the hedge on tool output contradicts the verbatim copy. *Rewrite line 38:* "Tool output is kept because transcripts are copied verbatim."
- **ST-M2 (lines 16, 40, 90):** "window intervals" contradicts "application ID only". *Rewrite line 40:* "Focused application intervals (application ID, start and end time)". On line 16, change "application window" to "application".
- **ST-M3 (line 70):** the stale Open Questions text (same as SR-4).
- **ST-M4 (lines 74-76):** the rows dated 2026-12-08 are new decisions, not "earlier" ones. *Rename the section to:* "Selections". Reword line 76 to say the rows come from the earlier draft, spec 001, and the 2026-12-08 scope cut.
- **ST-M5 (lines 36-40, 78-97):** the table cells run to several hundred words. *Fix:* one line per cell, with the rationale moved into prose or the Technical Plan. (Same as SR-3.)
- **ST-M6 (lines 93, 95):** the heading "Large periods" sits over "every run is split", so rename it "Run splitting". Line 95 says "config setting", but line 168 uses the `--runner` flag. Align them.
- **ST-C1 (lines 88, 164, 173, 196):** Trace2-only repositories are said to be listed by "the report", "the analysis export", and `gaps.md`. Use `gaps.md` everywhere.
- **ST-C2 (lines 97, 171):** there are two ways of excluding tracker sessions. Keep the cwd rule.
- **ST-J1 (lines 72, 88, 92, 97, 150):** Trace2, framed socket, composed repository hooks, retro, and record ID are undefined. Add a glossary near the Overview. (Same as CT-2, CT-3, and CT-12.)
- **ST-J4 (line 186):** "key contents, or pointer data" should become "keystrokes or mouse positions". Check the term against spec 001.

### Nit

- **ST-C3 (line 153):** collector downtime only delays transcripts, but it means lost Git and focus data. Say so.
- **ST-C4:** use the storage verbs consistently: "retain" for the policy, "archive" for transcripts, "store" for SQLite rows.
- **ST-C5:** use only two terms, "Trace2 events" and "hook records".
- **ST-C6 (lines 88, 187):** "removed" and "dropped" are used for the same thing. Pick one.
- **ST-C7 (line 173):** the "plus" phrasing is awkward.
- **ST-J2:** several sentences run past 50 words (lines 38, 88, 97, 170, 171, 173). Example rewrites are in the reviewer output.
- **ST-J3:** wording at lines 46, 170, 177, and 181. Line 103 says "four pieces of software" and then lists five items, so recount (see CT-18).
- **ST-J5 (line 188):** "same exposure the author already accepts" overclaims, because analysis reads more history in bulk and unattended.
- **ST-J6 (line 198):** "not detectable" sits under the "Visible as" column header.
- **Repetition:** credential stripping (lines 88, 187), the retro thresholds (lines 97, 170-172), collector-down gaps (lines 42, 153, 194, 198), and Trace2-only repositories (lines 88, 164, 173, 196) are each stated in several places. State each rule once.

---

## Decisions the author must make

1. **Retros: keep or drop** (ZO-M3 against DC-13, DC-14, and DC-18). Dropping them removes about six findings.
2. **Transcript versioning: simplify or harden** (ZO-M4 against DC-5).
3. **Git hooks: keep or go Trace2-only** (ZO-M5 against DC-1, DC-2, and the Blocker in comprehension_report #1).
4. **Commit detail in Goal 1: read from git at analysis time, or narrow the goal** (DC-3).
5. **Spec structure: add Risks & Mitigations and short alternatives for language, storage, and retention** (SR-1 and SR-2, the only structural Blockers).
