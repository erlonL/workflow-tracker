# Goldfish review: spec 003 (decision Workflow on Temporal)

> **Historical.** This reviews the first draft of the spec. The spec was revised afterwards and Layer 1 was built; read the spec, not this file, for the current design. Temporal (Layer 2) is roadmap, not started.

Target: `specs/003-decision-workflow-temporal.md`, reviewed 2026-12-13.
Reviewers run: design, zoom-out, codebase-details, implementation-readiness, inventive-catalyst, comprehension. Not run: structural, style.
Models and effort were not set for the run, so they follow the `egm:*` agent defaults.

Caveats: reviewers read the code but ran nothing, so "H3 cannot fail" and "H4 is false" are conclusions from reading, not test results. Claims about Temporal behaviour come from general knowledge and are marked (verify); nobody read Temporal's docs. This file is a condensed copy of the compiled report.

## Verdict

Step 0 (a throwaway spike outside the repo) is fine. Steps 1-4 commit the repo to Temporal on a case the spec itself says is not made. Five points recur:

1. The simple baseline (a state field plus an approve command) is never tested. Non-Goal "do not change the decisions.json format" rules it out by definition.
2. The approval gate guards the working tree, not commit or push, and the agent can run `approve` itself. The old `accept N` path bypasses it.
3. H4 ("existing code runs unchanged") is false against the code.
4. H3 tests a failure that cannot occur.
5. The Workflow ID needs a decision ID that does not exist until the agent drafts.

## Hypothesis verdicts

| # | Verdict | Reason |
| --- | --- | --- |
| H1 | Weak | Claims reboot, tests a process restart. "Lost" is undefined. Two claims in one. |
| H2 | Untestable | "Acceptable" and "unbounded" have no threshold. Two weeks of one daily timer proves nothing about growth. Dev-server history retention may be short (verify), which would void Goal 3 and H6. |
| H3 | Circular | `measure` is a full rescan (`internal/decisions/decisions.go:205-279`) and `workflow-tracker-decisions.timer` already has `Persistent=true`. A `Timer(24h)` drifts from 21:00. The old timer would still measure Workflow decisions, so they are measured twice. |
| H4 | False | `Accept` (`accept.go:31-91`) drafts and writes in one call. `measure` is unexported. `Run` rewrites all of `metrics.json`. |
| H5 | Weak | "Review the signatures" cannot fail. Error strings, the unapproved draft and free-text updates leak into history. |
| H6 | Unfalsifiable | No threshold, compares against the wrong baseline, no exit action. |
| H7 | Mis-scoped | Claim covers every change, test covers one. Only matters because the design chose unbounded-lifetime Workflows. |

Missing hypotheses: baseline sufficiency (H0); gate enforceability; file/Workflow state drift; bounded retries on the paid LLM Activity; dependency and install cost; suspend/reconnect behaviour; Query with the Worker down; concurrent writers to `decisions.json` and `metrics.json`; history growth (Continue-As-New); stale approval with no notification; secret leak on the error path.

## Ranked findings

Blockers:

1. **Baseline never tested.** Choose: (a) build the baseline first (pending directory outside `site/`, append-only state log, `approve`/`reject` re-running `check`, about 50 lines); (b) shrink to a time-boxed spike whose product is `docs/research/temporal-spike.md`, then decide; or (c) put both behind one interface and run one table-driven test against each.
2. **Approval gate guards the wrong point.** State the threat model honestly. For a real gate, enforce at publish time (pre-commit/pre-push hook or a site-build step that rejects entries lacking an approval marker) plus a channel the agent cannot call (a TTY prompt). CLAUDE.md line 9 also tells the agent to edit `decisions.json` directly. Add a bypass test.
3. **"Unchanged" code is not.** Split `Accept` into `Draft` and `Append`. Export a single-decision measure that returns in memory. Name one atomic, locked writer for `metrics.json` (`writeAtomic` exists at `internal/install/install.go:185`). Define whether `Accepted` means draft time or approval time (it is the before/after split). `redact.SetLiterals` is process-global and the Worker must set it.
4. **Workflow ID.** Key on the sanitised `Source` (`<report>#<n>`), which `Accept` already uses for dedupe. Re-check uniqueness in `WriteEntry`.
5. **H3.** Delete it, or replace it with testable claims: the loop terminates and does not drift; a failed measurement is recorded without blocking others; after suspend, the day's entry is correct. Decide how the old timer skips Workflow decisions, and the end condition for measurement.
6. **Author cannot see what they approve.** Add a `draft` Query and `show <id>`. `approve` should carry a hash of the draft and be ignored before `awaiting-approval`. Define the redraft path.

Major:

7. Private data reaches history through error strings (`decisions.go:199`, `accept.go:169`, `analyze/runner.go:65`, `accept.go:77,79`), the unapproved draft, and free-text updates. Return fixed-category non-retryable errors, run `redact` and `check` at the boundary, test with a seeded secret and grep the DB and WAL.
8. Workflow state is not "a view": `drafting`, `awaiting-approval` and `rejected` exist only in Temporal, and `closed` has no effect on `Run`. Pick one owner of lifecycle truth and add a drift check.
9. H2 needs numbered pass/fail items (growth limit, CLI upgrade with an open Workflow, journal restarts, restore test) and an explicit retention setting.
10. H6 needs a written rule before building, a deadline, and an exit action.
11. The loop is not implementable as drawn: signals during a blocking Activity need a Selector or coroutine, timers must use a fixed deadline, legal-state table and typed Signal names are missing, `update` collides with Temporal's Updates feature, `update`/`close` have no CLI command.
12. `WriteEntry` must be idempotent (no-op for same ID and content, non-retryable failure for same ID with different content). Specify timeouts, `MaximumAttempts` and non-retryable errors. Temporal's default retry is unlimited (verify) and `claude` runs have a 20-minute timeout (`runner.go:14`).
13. `install.go:83` copies every file in `assets/systemd` but enables only the hardcoded timers (line 25). `Uninstall` would leave a server and Worker running. The Temporal CLI is a separate binary not in `go.mod` or `install`. `claude` must be on the Worker's PATH.
14. The dependency question is answerable now: `go.mod` has one direct dependency and `specs/002:150` says so. The Temporal Go SDK pulls in gRPC, protobuf and many modules. State that it breaks the habit, or measure it.
15. Queries are answered by a Worker (verify), so `status` may fail exactly when the Worker is down. Consider search attributes or a memo.
16. Scope is out of proportion for about 4 decisions today. Stop after Step 0 and decide with data. If Temporal stays, shrink to a short-lived Workflow per pending decision (draft, wait with a reminder timeout, write, end) and leave measurement to the existing timer.
17. Plan and verification gaps: replay test is in Step 1 but the Workflow exists in Step 2; Verification lacks tests for most behaviours; the Files table omits `internal/decisions`, `internal/install`, `go.mod`, CLAUDE.md and `specs/002`. `docs/changelog-design.md` Open Question 5 may propose the same approve-before-commit flow (unconfirmed); if so, make the gate generic.
18. Vocabulary: state names differ across sections, "retired" is undefined, "update" and "measure" each mean three things.

Nits: reword the Safety boundary as a requirement with its test; "no trace except stderr" ignores the journal; a Workflow decision has no metrics for a day because `accept` measures immediately on the old path (`main.go:156`) and the Workflow waits 24h; `Run` aborts the batch on the first failing decision (`decisions.go:132-137`), a bug to fix regardless.

## Where reviewers differed

- H7: drop it (zoom-out) or re-specify as a recorded-history replay (implementation-readiness). Suggested: the second, as a spike item.
- Baseline form: a `state` field in `decisions.json` plus a hook (zoom-out, design) versus a private pending directory plus log (inventive-catalyst), because a field in the public file is not a gate.
- Temporal Schedules or a short-lived Workflow as alternatives to the loop were raised only by zoom-out and design (verify).

## Suggested order of work on the spec

1. Decide the scope: full feature or spike first (findings 1, 16). Decided 2026-12-13: Temporal is a product feature.
2. Fix what the code already settles: the H4 refactors, Workflow ID, `metrics.json` ownership, meaning of `Accepted` (3, 4, 5).
3. Restate the gate honestly and enforce it at publish time (2, 6).
4. Rewrite H1, H2, H5, H6, H7 with thresholds; delete H3 and H4; add the missing hypotheses.
5. Specify Workflow, Signals, Activity options, install and status (11, 12, 13, 15).
6. Complete the Files table and Verification Plan (17).
