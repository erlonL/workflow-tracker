# Consolidated Review Report: specs/002-workflow-tracker-mvp.md

- **Date:** 2026-12-08
- **Mode:** Consolidated (uninterrupted): Stages 5, 6, 7, 8, and 9
- **FeatureRange:** lines 1-256. **DetailedRange:** lines 257-468 (boundary at `## Detailed Implementation Plan`).
- **Goldfish context:**
  - README.md
  - specs/001-gnome-activity-capture.md
  - docs/research/agent-and-git-activity.md, analysis-execution.md, zed-focus-capture.md, revision-storage.md
  - docs/archive/design_draft_broad_mvp.md
  - Left out: browser-state-feega.md and editor-activity.md, because browser and editor capture are non-goals.
- **Reviewer model:** Haiku for every reviewer, per the author's subagent preference.
- **Failed Reviewers:** none

## Stage reports

| Stage | Report | Verdict |
| :--- | :--- | :--- |
| 5. Initial Zoom Out | [zoom_out_report.md](zoom_out_report.md) | No Blockers. 7 Major simplifications and 10 false compromises. |
| 6. Comprehension | [comprehension_report.md](comprehension_report.md) | A reader can paraphrase both ranges. 1 Blocker (hook coexistence) and 13 Major. |
| 7. Critic (FeatureRange) | [critic_report.md](critic_report.md) | Not ready. 2 structural Blockers (no Risks section, missing alternatives). DC-1 was downgraded after checking the plan. |
| 8. Intermediate Zoom Out | [intermediate_zoom_out_report.md](intermediate_zoom_out_report.md) | Rejects about 10 proposed mechanisms. Recommends 3 cuts that remove most findings. |
| 9. Implementation Readiness | [implementation_readiness_report.md](implementation_readiness_report.md) | **NOT READY.** 5 Blockers, about 30 Major. |

## Overall verdict

The design's core is sound and worth keeping: three sources, a bundle and then a report, explicit gaps, and the `~/Documents/Code/` boundary. Every reviewer said so.

The spec is not ready to implement. Most of the problems sit in four features that add a lot of complexity for little gain:

1. **Git hooks.** They cause the one Blocker found independently by two reviewers: a global `core.hooksPath` silently disables repo hooks such as `pre-commit`. They also cause the credential leak through pre-push `$2`, the worktree bug, PATH lookup, and the second join algorithm.
2. **Retros.** They add an extra LLM pass, a third-party skill, the V1 gate, a contradiction with the read-only runner, and duplicate or endlessly retried runs.
3. **Analysis writing through the collector socket.** It adds two message types and a dependency on the running collector, and it aborts the weekly job when the collector is down.
4. **Two runners and the split into sub-runs per project.** Together they double the CLI surface and multiply the number of runs.

All four were approved on 2026-12-08. **Reversing any of them is your decision.** The reviewers recommend it but have not applied anything.

---

## Prioritized action items

### 🔴 Blocker

| # | Action | Sources |
| :--- | :--- | :--- |
| B1 | **Decide the git hooks.** Option (a): drop them, use Trace2 only, and read commit details with `git log` at analysis time. Option (b): keep them and install a forwarding script for every client-side hook name. Then fix line 452 and lines 88/160 to match. | comprehension #1, CD-B1, ZO-M5, Stage 8 §1A |
| B2 | **Redaction.** If hooks stay, apply the URL rule to hook `args` (pre-push `$2`), correct the "stdin" claim, and name a single redaction point. In all cases, drop `-m`/`--message` values from the stored argv. | IR-B3, CD-B2, DC-9 |
| B3 | **Add phases with checkpoints** to the Detailed Implementation Plan. | IR-B1, CD-M16 |
| B4 | **Define the collector's internal interface:** the writer message type, the store function signatures, the single-writer rule for the Trace2 and copier loops, and the reply for each message type. | IR-B2 |
| B5 | **Add `## Risks & Mitigations`.** Move Failure Behavior and Privacy under it, and add mitigations and scale limits. **Add one-line alternatives** for language, storage, retention, and runtime. | SR-1, SR-2, DC-17 |

### 🟡 Major: author decisions (resolve before editing text)

| # | Decision | Recommendation (Stage 8) | Sources |
| :--- | :--- | :--- | :--- |
| D1 | Keep or drop retros | Drop. Sub-runs read the transcripts directly. V1 is no longer a gate. | ZO-M3, DC-13, DC-14, DC-18, CD-M11, CD-M19 |
| D2 | How analyze writes its records | Files only, under `reports/<run-id>/`. Do **not** add a second SQLite writer, because that option is a regression. | ZO-M2, IC-M10, comprehension #4, Stage 8 N-1, SY-8 |
| D3 | Single pass or split runs | Single pass in the MVP. Split only above a measured size budget. | ZO-M1, IC-M3, IC-M2 |
| D4 | One runner or two | One runner behind the `Run(...)` interface. | ZO-M6, CD-M13 |
| D5 | Transcript versioning | Copy on size or mtime change, keep a `.prev` copy on shrink, and skip a partial last line. No prefix hash. | ZO-M4, DC-5, IR-M4, CD-M10, comprehension #13 |
| D6 | Commit detail in Goal 1 | Read it from `git log` at analysis time. State the rebase and moved-repo limits. | DC-3, Stage 8 N-10 |
| D7 | Archive scope: all sessions, or only sessions under the root | Pick one explicitly, because archiving all sessions widens the privacy exposure. | DC-7, Stage 8 N-8 |

### 🟡 Major: fixes

| # | Action | Sources |
| :--- | :--- | :--- |
| M1 | Replace the catch-up window with a cursor taken from the last successful run. `--since` accepts `YYYY-MM-DD`. Cap the first window at 14 days. | IC-M1, comprehension #8, #17, IR-M11, CD-M14, SY-10 |
| M2 | Focus loss: detect gaps from skipped `seq` values, or remove the extension's 100-entry queue. A new `hello` resets `seq`. | IC-M9, comprehension #9, IR-M7, CD-M8, Stage 8 N-2, N-11 |
| M3 | Null `app_id`: separate "no window" from "unknown app". | IR-M7, CD-M9 |
| M4 | GNOME API: `Shell.WindowTracker.get_default().get_window_app(w).get_id()`. Name the imports, the socket path, the icons, and the id scheme. | CD-M7, IR-M18 |
| M5 | Runner read scope: extend V2 to test reads outside the allowed set, and state the real exposure in Privacy. Name the flags. | IC-M8, DC-6, IR-M8, CD-M12 |
| M6 | Trace2: a single keep rule, top-level commands only, the JSON keys taken from V4 fixtures, a sweep interval, and restart behavior. Prove that `GIT_TRACE2_EVENT=0` suppresses the config target. | IR-M1, M2, M3, M20, CD-M3, CD-M4, comprehension #6, DC-21 |
| M7 | Socket protocol: an idempotency key, the reconnect rule, a payload cap with a truncation flag, error replies, and `status` in the reply rules. | IR-M6, CD-M5, CD-M6, SY-3 |
| M8 | Concurrency and crashes: a collector `flock`, orphaned epochs closed at startup, `analysis_runs`/`run.json` status values, and `Restart=on-failure` with panic recovery. | IR-M12, DC-15, CD-N4 |
| M9 | Formats: bundle lines, `findings.md`, `report.md`, `run.json`, and prompt placeholders. | IR-M13, IR-M14, SY-19 |
| M10 | Install and systemd: `//go:embed` for the assets, the exact config strings and commands, `TimeoutStartSec`, `Environment=PATH` (or absolute CLI paths), and the unit ordering. | IR-M16, IR-M10, IR-M17, CD-M14, CD-M15 |
| M11 | Runner timeout handling: `CommandContext`, kill the process group, and treat empty output as a failure. Skip the merge when the week is empty. | IR-M9, IC-N4 |
| M12 | Pruning loss: derive a "may be pruned" gap from `collector_runs` at analysis time. Do not change the user's Claude config. | DC-4, IC-M5, comprehension #10 |
| M13 | Privacy: `0700`/`0600` on all tracker data, including `tracker.db` and its `-wal` and `-shm` files. Say that focus intervals are "focus, not active time". Add a note about backups. | DC-8, DC-11, CD-N9 |
| M14 | Session indexing: the session key, version dedup, the cwd rule, and whether nested subagent transcripts are included (V5 records the layout). | IR-M5, CD-M21 |
| M15 | Test plan and verification: add the missing cases listed in IR-M19, CD-M18, and IR-M21, plus the fixture directories. | IR-M19, IR-M21, CD-M17, CD-M18 |
| M16 | Line 436: quote the actual README text. | CD-M20 |
| M17 | Define terms once in a glossary (epoch, Trace2 event, bundle, sub-run, record ID, NDJSON) after the cuts. Map record-ID prefixes to tables. | comprehension #2, #3, #12, ST-J1, SY-2, SY-12, SY-23 |
| M18 | Fix internal contradictions: the diagram order, the "marked" tracker sessions (keep the cwd rule), the location of Trace2-only repos (`gaps.md`), the tool-output hedge, focus "window" against "app", the unit count, the stale Open Questions, the spec 001 status, and the "animated indicator". | comprehension #5, #7, #18, #19, ST-M1, ST-M2, ST-C1, ST-C2, SR-4, ST-M3, DC-12, DC-16 |
| M19 | Restructure: shorten the cells in the Selections table and rename the section, rename the heading to Proposed Architecture, and summarize spec 001 in 2-3 sentences. | SR-3, SR-5, ST-M4, ST-M5, comprehension #14 |
| M20 | Remove "verified" from line 259 (Step 0 has not run). Shrink Step 0 to V2, V4, and V5 if the cuts are taken. | SY-1, Stage 8 N-7 |

### 🟢 Nit

| # | Action | Sources |
| :--- | :--- | :--- |
| N1 | Consider `modernc.org/sqlite` (pure Go, already used in another project) to avoid cgo. | ZO-N1 |
| N2 | Drop `config.json`, `--config-env`, and the duplicate run-outcome records. | ZO-N2, N4, N6, Stage 8 N-5 |
| N3 | Resolve paths with `realpath` before the root check. | DC-20, IC-M7 |
| N4 | One bundle layout for the single pass, and a simpler Trace2 state machine. | Stage 8 N-3, N-4 |
| N5 | Wording: "the push command exited 0", "keystrokes or mouse positions", "errors are discarded", expand MCP or remove it, and delete "workflow groups". | ZO-N8, ST-J4, SY-17, comprehension #20, #23, #24 |
| N6 | Split sentences over 50 words and long bullets. Use consistent terms (message/row/event, sub-run). | ST-J2, SY-4, SY-11, SY-16, SY-12 |
| N7 | Schema details: time-column indexes, the encoding of `args`, nullable `sid` in the protocol, and the gofmt test command. | IR-N8, IR-N9, CD-N6, CD-N7 |
| N8 | Remaining nits are in the individual stage reports. | ZO-N3, N5, N7, N9; IR-N1-N12; CD-N1-N10; SY-13-24; ST-C3-C7, ST-J3, J5, J6; SR-6-9 |

### Deferred or rejected (Stage 8)

These are recorded so they are not raised again:

- Hook journal (IC-M4)
- Chaining to an existing global `core.hooksPath` (IC-N2)
- Regex redaction of secrets in the archive (IC-M6)
- Checking or changing `cleanupPeriodDays` (IC-M5)
- Worktree mapping with `git-common-dir` for project association (IC-M7)
- Cross-project index for the merge (IC-M2)
- Worker pool (IC-N1)
- Matching window titles to projects (IC-N3)
- Carrying pending sessions forward (IC-M1)
- Per-source health fields and thresholds (DC-10, all except the `status` last-seen time)
- Lock and idle detection (DC-11, all except the wording)
- Cost ceilings and analysis locks (DC-13, DC-14)
- Reordering the spec sections (SR-6)
- Normalizing storage verbs (ST-C4)

---

## Traceability matrix

| Raw finding | Stage | Consolidated item |
| :--- | :--- | :--- |
| ZO-M1, IC-M3, IC-M2 | 5 | D3 |
| ZO-M2, IC-M10 | 5 | D2, M10 |
| ZO-M3 | 5 | D1 |
| ZO-M4 | 5 | D5 |
| ZO-M5 | 5 | B1 |
| ZO-M6 | 5 | D4 |
| ZO-M7 | 5 | B3, M20 |
| ZO-N1 to N9 | 5 | N1, N2, N5, N8 |
| IC-M1 | 5 | M1 |
| IC-M4, IC-M6, IC-N1, IC-N2, IC-N3 | 5 | Deferred or rejected |
| IC-M5 | 5 | M12 |
| IC-M7 | 5 | N3 |
| IC-M8 | 5 | M5 |
| IC-M9 | 5 | M2 |
| IC-N4 | 5 | M11 |
| Comprehension #1 | 6 | B1 |
| Comprehension #2, #3, #12 | 6 | M17 |
| Comprehension #4 | 6 | D2 |
| Comprehension #5, #7, #18, #19 | 6 | M18 |
| Comprehension #6 | 6 | M6 |
| Comprehension #8, #17 | 6 | M1 |
| Comprehension #9 | 6 | M2 |
| Comprehension #10 | 6 | M12 |
| Comprehension #11 | 6 | D1 (retro output), M9 |
| Comprehension #13 | 6 | D5 |
| Comprehension #14 | 6 | M19 |
| Comprehension #15 | 6 | B1 (V3 fallback) |
| Comprehension #16 | 6 | B1 |
| Comprehension #20 to #28 | 6 | N5, N8, M18 |
| DC-1, DC-2 | 7 | B1 |
| DC-3 | 7 | D6 |
| DC-4 | 7 | M12 |
| DC-5 | 7 | D5 |
| DC-6 | 7 | M5 |
| DC-7 | 7 | D7 |
| DC-8, DC-11 | 7 | M13 |
| DC-9 | 7 | B2 |
| DC-10, DC-13, DC-14 | 7 | Deferred (partly M13) |
| DC-12, DC-16 | 7 | M18 |
| DC-15 | 7 | M8 |
| DC-17 | 7 | B5 |
| DC-18 | 7 | D1 |
| DC-19 | 7 | M9 (cited-ID check against the manifest) |
| DC-20 | 7 | N3 |
| DC-21 | 7 | M6 |
| DC-22, DC-23 | 7 | M18, M1 |
| SR-1, SR-2 | 7 | B5 |
| SR-3, SR-5 | 7 | M19 |
| SR-4 | 7 | M18 |
| SR-6 to SR-9 | 7 | Deferred, N8 |
| ST-M1, ST-M2, ST-M3, ST-C1, ST-C2 | 7 | M18 |
| ST-M4, ST-M5 | 7 | M19 |
| ST-M6 | 7 | D4, M18 |
| ST-J1 | 7 | M17 |
| ST-J4 | 7 | N5 |
| ST-J2, ST-J3, ST-J5, ST-J6, ST-C3 to ST-C7 | 7 | N6, N8 |
| Stage 8 N-1 | 8 | D2 |
| Stage 8 N-2, N-11 | 8 | M2 |
| Stage 8 N-3, N-4 | 8 | N4 |
| Stage 8 N-5 | 8 | N2 |
| Stage 8 N-6 | 8 | D1 |
| Stage 8 N-7 | 8 | M20 |
| Stage 8 N-8 | 8 | D7 |
| Stage 8 N-9 | 8 | D2 |
| Stage 8 N-10 | 8 | D6 |
| Stage 8 N-12 | 8 | Order of work (below) |
| IR-B1, CD-M16 | 9 | B3 |
| IR-B2 | 9 | B4 |
| IR-B3, CD-B2 | 9 | B2 |
| IR-B4, CD-B1, CD-M1, CD-M2 | 9 | B1 |
| IR-M1, IR-M2, IR-M3, IR-M20, CD-M3, CD-M4 | 9 | M6 |
| IR-M4, CD-M10 | 9 | D5 |
| IR-M5, CD-M21 | 9 | M14 |
| IR-M6, CD-M5, CD-M6 | 9 | M7 |
| IR-M7, CD-M8, CD-M9 | 9 | M2, M3 |
| IR-M8, CD-M12 | 9 | M5 |
| IR-M9 | 9 | M11 |
| IR-M10, IR-M16, IR-M17, CD-M14, CD-M15 | 9 | M10 |
| IR-M11 | 9 | M1 |
| IR-M12, CD-M19 | 9 | M8, D1 |
| IR-M13, IR-M14 | 9 | M9 |
| IR-M15 | 9 | B1 |
| IR-M18, CD-M7 | 9 | M4 |
| IR-M19, IR-M21, CD-M17, CD-M18 | 9 | M15 |
| CD-M11 | 9 | D1 |
| CD-M13 | 9 | D4 |
| CD-M20 | 9 | M16 |
| SY-1 | 9 | M20 |
| SY-2, SY-12, SY-23 | 9 | M17 |
| SY-3 | 9 | M7 |
| SY-4 to SY-11, SY-13 to SY-24 | 9 | M6, M8, M10, N6, N8 |
| IR-N*, CD-N* | 9 | N1, N7, N8, M13 |

## Recommended order of work

1. Make decisions D1-D7. The hooks decision (B1) and D1-D4 change the most text.
2. Apply the cuts to both ranges: delete the sections and tables that go away, and shrink Step 0.
3. Fix the remaining Blockers: B2 (if hooks stay), B3, B4, and B5.
4. Apply the Major fixes, then the glossary and the wording fixes.
5. Re-run Stage 9 (`/egm:egm-review` with `Step: 9`) on the revised plan.
