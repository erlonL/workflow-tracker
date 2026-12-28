# Design history

The design began in a drafting session on 2026-12-08 and went through two review runs the same day. The outcomes are in the specs, not in separate files:

| Question | Where it is recorded |
|---|---|
| What the MVP is, and what was cut from the broad first draft | [Spec 002](../specs/002-workflow-tracker-mvp.md), Goals, Non-Goals and Alternatives Considered |
| Per-repository hooks, Unix sockets, versioned transcript copies, window titles: tried or considered, then removed or rejected | Spec 002, Alternatives Considered |
| Why retros exist and why analysis runs per project and then merges | Spec 002, Alternatives Considered and Analysis Run |
| Which runner is supported (Claude Code only) and why | Spec 002, Alternatives Considered; [MVP verification](research/mvp-verification.md) |
| Which sessions are archived, and the SQLite driver | Spec 002, Capture and Detailed Implementation Plan |
| How decisions are staged, approved and published | [Spec 003](../specs/003-decision-workflow-temporal.md) |
| How an analysis is started from the top bar, and how a run is added to the newest report | [Spec 006](../specs/006-analyze-window.md) |

Open work is tracked as GitHub issues, grouped by milestone.

## Earlier drafts and review reports

The first drafts of spec 002 (the broad-scope draft, the pre-review text and the pre-simplification text), the reports of both review runs, and the review of spec 003's first draft were removed from the tree once the specs and issues carried their outcomes. They remain in Git history at commit `53bca5d`, under `design_draft.md`, `*_report.md`, `docs/archive/` and `docs/reviews/2026-12-13-spec-003/`.
