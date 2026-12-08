# Stage 8: Intermediate Zoom Out Review

- **Target:** `specs/002-workflow-tracker-mvp.md` (full file, lines 1-712; unchanged since Stage 5)
- **Reviewer:** `egm-zoom-out` (standard `zoom-out-standard`), second pass
- **Inputs audited:** `zoom_out_report.md`, `comprehension_report.md`, `critic_report.md`, and the pre-review copy `docs/archive/002-workflow-tracker-mvp-pre-review.md` (cited as PR Lxxx; target cited as T Lxxx)
- **Date:** 2026-12-08 (review run 2)

**Overall verdict:** The previous run made real simplifications and also added new mechanisms. The core loop (record sessions, git activity, focus; weekly analysis with cited suggestions) is intact. The largest remaining cost is the daemon, the sockets, and the per-repository hooks. The status line says "Approved design" while the Step 0 gates (V1-V5, T L351-361) are still open.

## Orchestrator note: author decisions on record

The reviewer treats per-repository hooks as an unconfirmed reversal (Part 1 item 1). The run-1 resolution record (`docs/archive/review-run1/goldfish_review_report.md`, decision 1 and finding [1]) shows the author chose per-repository registration explicitly on 2026-12-08, to fix a Blocker: a global `core.hooksPath` disables repository hooks. The reversal was decided. The gap is that the spec's Alternatives section dropped the old "Per-repository hook install: Rejected by author" entry and does not say the decision was reversed or why. The same applies to two runners, split sub-runs, and keeping retros: the author confirmed all three after run 1. The reviewer's items that reopen them (Part 3 items 1, 10, 13) are questions for the author, not open defects.

---

## Part 1. Complexity added or kept by the previous run's fixes

**Simplifications the previous run made:**
- Retros and `analysis_runs` removed as DB tables and socket messages; retros are files (T L389, L416).
- `analyze` writes only files and no longer depends on the collector (PR L170 → T L214).
- The health indicator was narrowed to a two-state icon (T L91, L98, L327-328).
- V2 now says `--allowedTools` only auto-approves and does not deny (T L358).

**Complexity added:**
1. **Major. Per-repository hook registration** (T L95, L187-195, L536-543, L596-613, L655). Replaces PR L224's rejected entry; the Alternatives (T L308-313) no longer record the reversal. Costs: `register`/`unregister`, rename-and-chain (L191), marker lines (L193), `core.hooksPath` refusal (L195), uninstall discovery with no registry (L607), stdin buffering (L541-542). Value: commit hashes and push refs; push success is still inferred from exit code (L199). *(See orchestrator note: the author decided this; record the reversal in Alternatives.)* The reviewer re-rates the Stage 5 Blocker A1 to Major.
2. **Major. Hook-channel guards for unobserved cases.** 16 KiB truncation plus two `git rev-parse` calls per hook (L530), 500 ms deadline (L197, L532), `GIT_TRACE2_EVENT=0` (L534), V3 fallback and 5 s approximate join (L359, L570).
3. **Major. Analysis window rules without a recorded reason** (L207-211). "Newest successful run" undefined; `partial` ambiguous (L416, L698). The 14-day cap is not in Alternatives, while a "hard size cap" was rejected (L249). Record the cap with a reason or drop it; define the cursor as the `until` of the newest `ok` or `partial` run.
4. **Major. Copier decision table** (L507-516) replaced a one-paragraph rule. The full-prefix comparison reads the whole old copy on every changed file every 15 minutes (PR L352 used a 4 KiB prefix hash). The `.v<N>` rewrite case is unobserved.
5. **Major. Runner additions:** process-group kill and empty-output failure (L578-579), per-runner prompt variants (L583), V2 matrix with `--add-dir` and absolute paths (L358). Defer prompt variants until V1 shows a syntax difference.
6. **Major. Redaction rule 3 protects nothing** (L203, L524). Commit messages reach the bundle unredacted through `git log` (L199, L566), and storage is owner-only (L254). Delete rule 3; keep rules 1-2.
7. **Major. Altitude and test-list growth.** Terms (L108-116), Open Questions (L77-79), File formats (L408-417), phased checkpoints (L363-372), Scale Limits (L273-277), a longer test list (L640-657), a longer verification plan (L686-699), and Go-level detail (L459, L476).
8. **Nit.** Alternatives grew with "after review" entries and repeated "Presented trade-off" boilerplate (L281-345).
9. **Nit.** Failure table rows that say "None in the MVP" (L268) are not mitigations.
10. **Nit.** Scale Limits (L273-277) repeats Privacy and Failure facts.

**Carried over, still the largest cost:** socket protocol with seq, acks, epochs, 64 KiB limits (L381-382, L391-405, L636); three-loop collector with writer channel (L474-479); flock; epoch and run tables (L380-381).

---

## Part 2. Audit of Stage 6 and Stage 7 fixes

Key: **Accept** = cheap clarification; **Accept-with-change**; **Decline** = adds scope or machinery; **Conflict** = contradicts Stage 5.

### Comprehension (C1-C29)
- **Accept:** C1 (rewrite L238/L258 as "not yet verified; do not run unattended until V2 passes"), C2, C3, C4, C6, C7, C8 (pick one: cite session path or add a session prefix), C9 (move Trace2 config into the phase that first needs it), C11, C12, C13, C14 (byte size), C16, C17, C20, C21, C26, C28, C29.
- **Accept-with-change:** C5 ("repositories under `code_root` with a `.git` directory, scanned at analysis time"; this makes L199's promise true), C18 (trim Terms), C19 (drop MCP and Obsidian mentions from the body), C22 (find repositories by scanning for marker lines), C24 (wording only).
- **Decline:** C10 (EGM glossary; remove process references from the body), C15 (delete rule 3 instead), C23 (refuse registration if the `.pre-workflow-tracker` file exists, if hooks stay), C25 (phase-to-test map), C27 (one-line label only).

### Critic: Design (D1-D26)
| ID | Verdict | Reason |
| :--- | :--- | :--- |
| D1 retro fallback (Blocker) | Decline | An inlined prompt reopens a rejected alternative (T L345). Keep the Step 0 gate: if V1 fails, return to the author. |
| D2 Trace2 latency | Accept as V4 check only | V4 already asks whether git hangs (L360). |
| D3 tool allowlist | Accept | One line. |
| D4 secret scanner / exclude tool output | Decline | Excluding tool output requires parsing in the copier, against L181; the author accepted the exposure (L257). |
| D5 bundle redaction | Decline | Delete rule 3 instead. |
| D6 focus linking | Accept | Same as C2, T3. |
| D7 multi-directory sessions | Decline for MVP | One sentence: first working directory decides; list as known limitation. |
| D8 pending/failed retro input | Accept-with-change | Omit with a gap entry; no excerpts. |
| D9 stale-copy notification | Decline | New UI; conflicts with A12. |
| D10 cost | Accept estimate sentence | Decline caps (reopens L249). |
| D11 suspend/resume | Accept one sentence | |
| D12 watchdog | Decline | New subsystem; `Restart=on-failure` (L264). |
| D13 pre-push stdin | No change | Already handled at L541-542. |
| D14 alternatives reasons | Accept "reason not recorded" label | Do not invent rationales. |
| D15 D002 narrowed | Accept wording | Amend spec 001. |
| D16 success criteria | Decline | Conflicts with non-goal L72; the Verification Plan is the acceptance test. |
| D17 untrusted report text | Accept | One line in the report format. |
| D18 single-flight analyze | Accept | Already at L556; state it in the feature range. |
| D19 cite 30-day pruning | Accept | Verify in V5. |
| D20 successful run | Accept | Same as C4. |
| D21 `/run/user/1000` | Decline | |
| D22 partial push | Decline | Exit code only. |
| D23 `Persistent=true` | Accept | Already at L621. |
| D24 status vs open gates | Accept | |
| D25 bundle retention | Decline | Author chose keep-everything (L92). |
| D26 same-user trust | Accept one sentence | |

### Critic: Structural and Style
- **Accept:** S1 ("reason not recorded" label), S2, S3 (strongly), S8 (strongly: one-line Selections rows pointing to Architecture), S5-S7, S9 (cosmetic).
- **Decline:** S4 (reorder churn unless combined with cuts).
- **Accept:** T1 (Blocker rewrite; adds no mechanism), T2, T3, T4 (real contradiction L73 vs L103), T6-T10, T11 (answer is "no resend", L636; decline any replay buffer), cheap T13-T28.
- **Decline:** T5 glossary.
- **Conflict:** T12's rewrite describes the rejected global design (L312); do not apply verbatim.

### Conflicts with the Stage 5 report
- **A1 vs B4:** prefer A1 (reflog reads contradict L199), subject to the author.
- **A2 vs B2:** direct conflict; prefer A2, decline B2.
- **A2 vs B1:** the same idea twice; do not add both a socket and a spool.
- **A3 vs B3:** under A3 the freshness problem disappears; decline B3.
- **A3 caveat:** Git's Trace2 target can be a file path, removing the listener; verify in V4.
- **A4 vs D4, B7:** both add a second content path; decline.
- **A5, A6 vs B5:** decline B5 (second bundle mode, token estimator). A5 and A6 reopen author decisions; ask the author.
- **A8 vs D2, D12, D13, B6:** decline the guards unless real data loss is shown.
- **A9 vs C25; A10 vs D10; A12 vs D9, D12; A13 vs D4, D5:** decline the additions.
- **A14:** record what existing tools were evaluated.

---

## Part 3. Prioritized cuts that keep the core loop

Items 1-3 change the architecture and need author sign-off.

1. **Author decision. Remove per-repository hooks.** Commands from Trace2 exit codes; commits from `git log` over repositories under `code_root` at analysis time. Removes hook parts of L95, L177-199, V3 (L359), L536-543, L570, L596-613, L655, and hook tables. Cost: no push refs, no hook-side commit hashes. *(Orchestrator: the author chose hooks in run 1; this is a request to revisit, not a defect.)*
2. **Author decision plus spec 001 amendment. Replace the focus socket with an owner-only append file** with start/stop markers and a periodic heartbeat (required so "no lines" can mean "extension off"). Removes L381-382, L391-405, L636, most of L630. Requires amending D002.
3. **Author decision. Trace2 file target plus a 15-minute `sync` timer instead of a daemon** (verify file target in V4). Removes L172-183, L474-479, `collector_runs`, `source_epochs`, and the D2/D12 concerns. Trade-off: raw Trace2 for every git command on the machine sits on disk until the next sync, losing "discard on arrival" (L177, L498). SQLite stays the store.
4. **Shrink the copier** to "copy on size or mtime change; keep the last copy when the source disappears." Drop `.v<N>` unless V5 observes rewrites. Verify whether Claude Code's `cleanupPeriodDays` can disable pruning.
5. **Delete redaction rule 3** (L203, L524).
6. **Move speculative constants** (64 KiB, 16 KiB, 500 ms, atexit, 5-minute sweep, 5 s join, process-group kill) to one "decide when it happens" list.
7. **Cut config** to `code_root` and `runner` (L319-323, L450-452).
8. **Move implementation detail out of the feature range** (S3); trim tests to named suites, Terms to terms used, delete Scale Limits, drop File formats unless a parser needs them, one-line Selections rows.
9. **One analysis window rule:** cursor = `until` of the newest `ok` or `partial` run, else 7 days; record or drop the 14-day cap.
10. **Author decision. One runner** until V1/V2 show a need for two (author kept two runners, L343).
11. **Apply the cheap clarifications in one pass:** T1, C2/D6/T3, C4/D20, C6, C8, C13/T8, C14, C21, C22, D3, D17, D18, D24, D15 wording, S2, S3, S8, T4, T7, T9, T11.
12. **Decline:** D1, D4, D5, D7, D9, D10 caps, D12, D16, D25, B1 (unless hooks remain), B2, B3, B5, B6, B7, C10, C25, S4.
13. **Re-confirm with the author (not defects):** split sub-runs (L100, L339), two runners (L343), the external `/retro` skill (L111, L345), per-repo hooks (record the reversal of PR L224).

**Re-rating of Stage 5:** A1 Blocker → Major (reopens a recorded decision). A5 and A6 → "ask the author." A2 needs an explicit author call because of D002.

**Verification still needed:** spec 001 D002 wording; Trace2 file target in git 2.43 (V4); Claude Code retention setting (V5); source for the 30-day pruning claim (L28, D19).
