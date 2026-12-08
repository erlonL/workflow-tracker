# Stage 7: Critic Review

- **Target:** `specs/002-workflow-tracker-mvp.md`, FeatureRange lines 1-346
- **Mode:** uninterrupted (single pass, direct dispatch, no review loop)
- **Reviewers:** `egm-design` (standard `feature-spec-standard`), `egm-structural` (standard `feature-spec-standard`), `egm-style` (no standard)
- **Context:** `specs/001-gnome-activity-capture.md`, `docs/research/*.md`, `docs/archive/design_draft_broad_mvp.md`, `docs/archive/002-workflow-tracker-mvp-pre-review.md`
- **Date:** 2026-12-08 (review run 2)
- **Failed reviewers:** none

**Totals:** Design 1 Blocker / 17 Major / 8 Nit. Structural 0 / 4 / 5. Style 1 / 11 / 16.

---

## Part A: Design Critic (`egm-design`)

**Verdict:** Not ready to stand as "Approved." All required sections are present. The content has one Blocker, several Major gaps, and internal contradictions. The reviewer consulted spec 001 for D001/D002 but not the research docs or archived drafts.

### Blocker
- **D1. Retro path has no fallback if V1 fails** (L79, 111, 218-221, 344-345). Weekly analysis depends on `claude -p` or `codex exec` invoking `/retro` (V1, unverified). Both fallbacks (a tracker-owned retro variant, editing `/retro`) were rejected (L345). If V1 fails there is no working path to retros. *Fix:* gate approval on V1, or record a fallback that does not depend on `/retro` (for example, an inlined retro prompt), with explicit author sign-off if it reopens a rejected alternative.

### Major
- **D2. Global Trace2 has no latency bound** (L176-177, 189). Every git process on the machine writes to `trace2.sock`. Hooks have a 500 ms bound (L197); Trace2 has none. A stalled collector or full accept backlog could block every git command. *Fix:* specify git's behavior on an unresponsive socket; add a gate that measures git latency with the collector stopped, hung, and saturated; require non-blocking accept.
- **D3. Allowed tool set for analysis runs not listed** (L238, 258). Only write and shell are denied. Network (WebFetch, WebSearch), MCP tools, and Codex sandbox network settings are not mentioned, so an injected instruction could exfiltrate data. *Fix:* list allowed tools per runner, deny network and MCP, state Codex sandbox/network settings, make it part of V2.
- **D4. Secrets in transcripts are unprotected** (L203, 254, 256-257). Git arguments are redacted; transcripts (including tool output) are stored and sent in full. L257 accepts this because the CLIs already do it, but analysis reads far more history at once, unattended. *Fix:* add a secret scan/redaction pass before bundle export, or exclude tool output by default; add encryption, redaction, and exclusion to Alternatives.
- **D5. Commit messages redacted in storage but not in the bundle** (L199, 256). `git log` output goes into the bundle unredacted. *Fix:* redact the bundle too, or state and justify sending them in full.
- **D6. Focus-to-project contradiction** (L50 vs L97, 233). *Fix:* "Focus is never assigned to a project in the data; the report may make a labeled time-based inference."
- **D7. Attribution uses only the first working directory** (L40, 178, 244). A session that starts outside the root and moves into a project is never copied; one that moves between projects is attributed to the first. *Fix:* record every distinct working directory, copy if any is under the root, attribute to all; validate in V5.
- **D8. No defined input for sessions whose retro is pending or failed** (L221-222, 228-229, 306). Sub-runs may read transcripts directly only below the retro threshold. *Fix:* omit such sessions with a gap entry, or use a bounded excerpt.
- **D9. Silent copy failure can lose data before anyone notices** (L178, 183, 264, 269-270). Only `status`, `gaps.md`, and the weekly report show it; 30-day pruning can delete originals first. *Fix:* surface a stale-copy state in the panel icon or a desktop notification after a threshold (for example, 24 h).
- **D10. Cost and volume never quantified** (L100, 218-220, 275-277, 293). No token budget per retro, no size ceiling for large transcripts, no re-summarization frequency, no monthly cap, no disk growth estimate; L293 cites a write rate that is never stated. *Fix:* add estimates, a per-retro size cap with defined behavior, and a run cost ceiling.
- **D11. Focus intervals across suspend/resume** (L16, 42). An interval left open over suspend can span days. *Fix:* suspend, shutdown, and collector start close open intervals; state clock-change handling.
- **D12. Hung collector looks healthy** (L138-143, 264, 266). `Restart=on-failure` does not catch hangs; the icon may show connected while nothing is processed. *Fix:* systemd watchdog (`WatchdogSec` + `sd_notify`); drive the icon from last committed write/ack time.
- **D13. pre-push stdin forwarding unspecified** (L191, 197). stdin can be read once; a naive hook starves the chained original hook. *Fix:* buffer stdin (bounded buffer or temp file), replay it, add a test.
- **D14. Alternatives lack reasons** (L285-345; L339 has none; L281 admits gaps). *Fix:* record the reasons, or mark "reason not recorded" with author confirmation.
- **D15. D002 health records silently narrowed** (L18, 98, 176, 328). Spec 001 D002 covers "observations and health"; this spec drops health but L18 says decisions are "kept." *Fix:* amend spec 001 and get the author's acceptance.
- **D16. No MVP success criteria** (L32-63). Only per-suggestion measures (L63). *Fix:* add measurable criteria: coverage of known repos and sessions, citation resolution rate, report time.
- **D17. Report content not treated as untrusted** (L230-232, 238). Suggestions derived from transcripts with possible injected instructions may later be installed by hand as skills. *Fix:* mark quoted transcript text as untrusted in a separate evidence section; warn before applying suggestions.
- **D18. Concurrent analyze runs** (L103, 207-214, 216). Timer and manual runs could overlap and duplicate retro calls. *Fix:* single-flight lock and defined second-invocation behavior. *(Orchestrator note: the implementation plan mentions a flock for analyze at L556; the feature range does not state it.)*

### Nit
- **D19.** L28, 275: 30-day pruning and Codex layout stated without citation.
- **D20.** L210: "successful run" undefined (does a partial run count?).
- **D21.** L189: hard-coded `/run/user/1000`; have `install` re-check and `status` report a mismatch.
- **D22.** L199: partial push (some refs rejected) not specified.
- **D23.** L103: "runs at the next timer start" requires `Persistent=true`; state it.
- **D24.** L4: status "Approved" while V1-V5 are open; use "Approved, pending gates V1-V5."
- **D25.** L101, 223: bundles kept indefinitely with no retention rule, at odds with L254.
- **D26.** L170: state that same-user processes are trusted (they can inject fake records).

**Checks passed:** all standard sections present; non-goals concrete; project boundary (realpath, first directory below root) well specified; record-ID citation check (L234); diagram matches text.

---

## Part B: Structural (`egm-structural`)

**Verdict:** No Blocker. All required sections present; heading hierarchy, mermaid block, and tables are well formed.

### Major
- **S1. Alternatives attributed to the author without links** (L281, 285-344). Many entries say "Rejected by author" with no link; L281 concedes some have no stated rationale. *Fix:* link the session notes or review report, or restate as "Declined; trade-off: X." Where only "Presented trade-off" appears, state the reason.
- **S2. Forward references outside the feature range** (L79, 115, 176, 178, 203, 238, 258). Step 0 checks V1, V2, V5 and anchors `#data-model`, `#socket-protocol-collectorsock`, `#11-internalredactredactgo-create` point into the plan. *Fix:* state each gating requirement in one sentence in the spec ("verified by check V1 in the plan"); ensure every anchor resolves. *(Orchestrator note: the anchored headings live in the DetailedRange; whether they resolve is a Stage 9 check.)*
- **S3. Implementation parameters in Proposed Architecture and Selections** (L100, 111, 177-181, 189-197, 218-222). Marker text and rename scheme (191, 193), `core.hooksPath` refusal (195), 500 ms deadline (197), literal-path installer behavior (189), `<covered-size>.md` (220), pinned commit `9169c92` (111), thresholds 3 messages / 2 hours (218). *Fix:* keep components, flows, decisions, and reasons; move parameters to the plan with a pointer.
- **S4. Open Questions and Selections sit between Non-Goals and Architecture** (L77-104). *Fix:* move Open Questions after Alternatives or into Risks; make Selections follow Non-Goals directly or open Proposed Architecture.

### Nit
- **S5.** L24: "The Problem" vs. standard name "Problem Statement."
- **S6.** L1, 4-5: H1 omits the spec ID; date duplicated in Status and Date.
- **S7.** L339: "Single pass with one runner" has no rejection rationale (only at L100).
- **S8.** L85-104: Selections restate Architecture decisions (L97 vs 16/42; L103 vs 212); two copies can drift.
- **S9.** L279: Alternatives after Risks is optional ordering.

---

## Part C: Style (`egm-style`)

### Blocker
- **T1. Uncalibrated safety claim** (L238, 258). Stated as fact while depending on unverified V2 flags; L238 contradicts itself ("unless the flags confirmed in V2 narrow this"). *Rewrite L238:* "Analysis CLI runs must deny file-write and shell tools. This is the main control against injected instructions in transcripts and project files. The flags that do this are not yet verified (Step 0 check V2). Do not run unattended analysis until V2 passes." *Rewrite L258:* "Injected instructions are a known risk. The design relies on denying write and shell tools (V2), which is not yet verified."

### Major
- **T2.** L28: 30-day pruning stated without version or source; it underpins L46 and L270.
- **T3.** L50, 97, 246: focus-linking contradiction. *Rewrite L97:* "Focus records stay unassigned. Suggestions may connect focus time to a project, and the report labels each such connection as an inference."
- **T4.** L73 vs L103: non-goal "launching agents automatically" conflicts with the weekly timer. *Rewrite:* "...launching agents that change files. Scheduled and manual analysis runs are read-only and are allowed."
- **T5.** L4, 6, 18, 79, 83, 178, 238, 281: "EGM" and "Step 0 check V1/V2/V5" undefined in the feature range.
- **T6.** L122 vs 178, 194, 270: `unregister` and `status` used but not listed as commands.
- **T7.** L42: "Locked or idle time is not removed" is ambiguous. *Rewrite:* "Locked and idle periods are stored as they occur. They are not filtered out."
- **T8.** L104 vs 218: two definitions of "long session"; reference the L218 rule.
- **T9.** L229: "Sessions below the retro threshold are short" is unsupported; few messages can still mean large tool output. *Rewrite:* "...Sub-runs may read them directly, but they can be large, so sub-runs read them in parts."
- **T10.** L111: retro definition is one overlong sentence; split into definition plus source details.
- **T11.** L266: does the extension resend unacked messages? Not stated.
- **T12.** L312: confusing `core.hooksPath` explanation. *Rewrite:* "With a global `core.hooksPath`, git runs only the tracker's five hooks in every repository and skips the others, such as `pre-commit` and `commit-msg`."

### Nit
- **T13.** L88 "no cgo" → "no C compiler needed."
- **T14.** L99 expand MCP.
- **T15.** L18 "narrowed by this design" is vague.
- **T16.** L14, 91, 178, 217, 244: "project directory" / "working directory" / "project" used for one concept.
- **T17.** L191 "its status" → "the original hook's exit status."
- **T18.** L195 "pre-commit" clashes with the hook name; "which" is ambiguous.
- **T19.** L197 "hook client's 500 ms deadline" undefined term.
- **T20.** L207 `[since, until)` notation; spell out.
- **T21.** L216 "sessions that recent" is vague.
- **T22.** L217 "Parsing is per tool" → "Each tool has its own transcript parser."
- **T23.** L220 define `<covered-size>`.
- **T24.** L228 "Grep" as a verb → "search."
- **T25.** L264 "recovers from panics" → "catches its own panics, logs them, and keeps running."
- **T26.** L293 write rate not stated.
- **T27.** L189 git's behavior on an absent socket is uncited; verify in Step 0.
- **T28.** L207/210 "This way" loose connective.

---

## Cross-reviewer overlap (orchestrator)

| Issue | Design | Structural | Style | Comprehension (Stage 6) |
| :--- | :--- | :--- | :--- | :--- |
| Safety boundary depends on unverified V2 | D3 | — | T1 (Blocker) | C1 (Blocker) |
| Focus-to-project contradiction | D6 | — | T3 | C2 |
| "Successful run" undefined | D20 | — | — | C4 |
| Alternatives lack reasons | D14 | S1, S7 | — | — |
| Step 0 / V-check forward references, EGM undefined | D24 | S2 | T5 | C10-C12 |
| Commands listed incompletely | — | — | T6 | C20 |
| "Long session" / `<covered-size>` undefined | — | S3 | T8, T23 | C13, C14 |
| Implementation parameters in the spec | — | S3 | — | — (Zoom Out A9 for the plan) |
