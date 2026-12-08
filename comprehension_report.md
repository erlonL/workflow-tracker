# Stage 6: Comprehension Test

- **Target:** `specs/002-workflow-tracker-mvp.md`. FeatureRange lines 1-346, DetailedRange lines 347-712.
- **Reviewer:** `egm-comprehension` (no document standard, no Goldfish context; read only the persona and the target)
- **Date:** 2026-12-08 (review run 2)

## Paraphrase: FeatureRange (lines 1-346)

**What this proposes.** A local, owner-only record of how the author develops software, followed by a weekly (or on-demand) AI analysis that reads that record and proposes evidence-backed ways to cut repeated effort. Three sources are recorded for projects under `~/Documents/Code/`: (1) Claude Code and Codex session transcripts, copied verbatim, with working directory and timestamps (L12-14, L40); (2) git commands run in those projects, including failed ones, captured live through Git Trace2 and per-repository hooks, with commits read from `git log` at analysis time (L15, L41, L94-95, L189-199); (3) GNOME focused-application intervals, captured by a GNOME Shell extension from spec 001 (L16, L42). Records are linked to projects only when the source states a project path; focus is linked by time and labeled as an inference (L50, L97). The analysis condenses long sessions into "retros" using the author's `/retro` skill, then runs per-project sub-runs and a merge run through an installed Claude Code or Codex CLI, and writes a Markdown report whose suggestions cite record IDs (L20, L93-104, L207-236). The MVP is scoped to GNOME/Ubuntu and the author only; browsers, editors, GitHub, and outcome measurement are out (L65-75).

**How the existing system works, per this document.** The document describes no code that exists yet ("Implementation not started", L4). The "existing" parts are external: Claude Code prunes local transcripts after 30 days by default and Codex session files are not per project (L28); Git records commits but not the conversation behind them (L28); spec 001 (a Draft) already decides that focus is captured by a GNOME Shell extension (D001) and reported over a per-user Unix socket (D002) (L18). The paraphrase is coherent and I could write it without a Blocker.

## Paraphrase: DetailedRange (lines 347-712)

**What this proposes.** An ordered build plan for the Go binary `workflow-tracker`, a GNOME Shell 46 extension, POSIX git hook scripts, and three systemd user units. Step 0 (L351-361) runs five manual checks (V1-V5) before any product code: `/retro` from non-interactive CLI runs, runner flags, the hook session ID, the Trace2 socket format, and transcript field locations. Then six phases (L363-372) build core libraries, the collector, git hooks, the extension, analysis, and docs. The data model (L374-389) has SQLite tables for GNOME epochs, focus events, git commands, hook records, and transcript copies. The socket protocol (L391-407) is NDJSON with acks sent only after commit. The copier (L501-516) uses a decision table for appended, rewritten, and pruned transcripts. Redaction (L518-524), the hook client and shell template (L526-543), transcript parsers (L545-550), analysis orchestration, bundle export, and CLI runner (L552-579), prompts (L581-594), install and register (L596-613), units (L615-621), the extension (L623-638), tests (L640-657), and a manual verification plan (L685-699) follow.

**How the existing system works, per this document.** Nothing is built yet. The plan treats the Claude Code and Codex transcript formats, the `/retro` skill behavior, and the CLI flags as unknown until Step 0 confirms them (L357-361). The Git side relies on Trace2 and `core.hooksPath` behavior, the GNOME side on Shell 46 APIs (L625-634), and the analysis side on the two CLIs running in a sandboxed, non-interactive mode. Per the document, a repository's own hooks are preserved by renaming and chaining (L611), and the global Trace2 setting is written only if unset (L602). The paraphrase is coherent.

## Findings

### Blocker

1. **Safety boundary for analysis runs is asserted but not specified for Codex.** L238 says "CLI runs cannot edit files or run commands" and L258 says "denying write and shell tools is the safety boundary." The only Codex runner specified is `codex exec --sandbox read-only` (L577). The document never says that this sandbox denies shell execution, and the exact flags are deferred to V2 (L358). There is no fallback if V2 finds that the flags do not exist. A newcomer cannot tell what the mitigation for injected instructions in transcripts actually guarantees (L258). Step 0 gates this, but the feature range states the guarantee as settled.

### Major

2. **Contradiction about linking focus to projects.** L50 says "The tracker does not guess a project from timing alone." L97 says "Focus is linked to projects only by time, and that link is labeled as an inference." L233 and L593 say the merge run labels focus-to-project links as inferences. The document does not explain who makes the link (the tracker or the analysis model) or where. The reader cannot tell whether the tracker assigns focus records to projects (L246 says focus stays unassigned).
3. **Unclear and possibly conflicting focus semantics.** L42 says "Locked or idle time is not removed," but does not say whether locked or idle time is recorded as focus, as null focus, or as a gap. Detailed L382 says `app_id` is null when no window has focus, and L634 says the same. L183 says disconnected time is a gap. A newcomer cannot connect these three statements.
4. **"Successful run" is undefined, and it drives the analysis window.** L210 says the window starts at "the `until` of the newest successful run (from its `run.json`)." Detailed L416 defines `status` as `ok`, `partial`, or `failed`, and L236 and L698 show that partial runs happen. The document does not say whether a `partial` run advances the cursor. This determines whether a failed sub-run causes its week to be skipped.
5. **Which repositories get commit data is undefined.** L199 says commit details are read with `git log` and "also cover unregistered repositories and commits made while the collector was down." Detailed L566 reads `git log` only "for each repository with activity." Activity is not defined. If the collector was down, there are no `git_commands` rows for that repo, so the commits may never be read. This contradicts the promise at L199.
6. **Self-containment depends on spec 001.** L16, L18, and L89-90 depend on spec 001 and on the labels D001 and D002, which are not defined here. L176 says "the spec 001 connection" and gives no definition. L266 and L636 describe reconnect behavior that is only partly described in this document. The feature range cannot be fully understood without spec 001, which is still a Draft (L18). Detailed L391-407 covers the protocol, but only the detailed range does.
7. **The `/retro` skill is an unexplained external dependency.** L104 and L111 say retros are made by the author's `/retro` skill, at a specific path, from a specific repository and commit, with a dependency on `writing-for-agents`. The document never says what the skill produces, what its output format is, or what it does with a transcript. L79 mentions `disable-model-invocation: true` without explaining it. L345 says "the missing skill was installed instead" but does not name it. The entire retro stage rests on this skill.
8. **Session records cannot be cited by ID, so the citation check does not cover them.** L230 and L234 say findings cite "record IDs or transcript paths," and the check at L559 verifies only IDs. Detailed L389 defines record ID prefixes (`f-`, `g-`, `h-`, `t-`, `c-`) but none for sessions. Session lines (L411) use `<tool>:<session-id>` and a path. Session citations, and path citations in general, are therefore not verified by the citation check.
9. **Phase 2 checkpoint cannot be met as written.** L368 requires that `git status` under the root produces a `git_commands` row. That requires the global `trace2.eventTarget` to be set. L369 places "the Trace2 config steps of item 19" in Phase 3. Item 19 says the Trace2 config step belongs to `install` (L602), and L371 puts "the rest of item 19" in Phase 5. The phase order does not support the Phase 2 checkpoint.

### Nit

10. **EGM and Goldfish are never explained.** L4, L6, L281, and L345 use the terms. They are process terms, not design terms, but a newcomer has no way to know what they mean. Consider a one-line glossary entry.
11. **Forward reference to Step 0.** L79 says "gated by Step 0 check V1." Step 0 and V1 are defined only at L351-357. The Open Questions section does not explain what Step 0 is.
12. **Open Questions list is incomplete.** L79 lists only V1. Step 0 also has V2 (runner flags), V3 (hook session ID), V4 (Trace2 socket), and V5 (transcript fields) (L358-361). Each gates a build step.
13. **"Long" sessions is vague.** L20 and L104 say "long, finished sessions." The actual threshold is "more than 3 user messages" and "unchanged for 2 hours" (L218, L557). "Long" is not defined in the feature range.
14. **"Covered size" is undefined.** L220 and L417 name retro files `<covered-size>.md`. The unit (bytes? the source file's size at retro time?) is not stated in either range.
15. **Redaction list differs between ranges.** L203 says "commit message values" are removed. Detailed L524 also removes `-F` and `--file` values, which are not commit messages for every git command. The feature range does not mention this.
16. **Focus end times are not stored.** L42 says focus records have "start time, and end time." The `focus_events` table (L382) stores only `observed_at` and `app_id`. End times are derived (L568), but this is not said in the feature range.
17. **Empty-window behavior is not in the plan.** L236 says an empty window writes a one-line report and starts no CLI. Detailed L555-560 does not describe this, and it is not stated what `run.json` looks like for that case.
18. **Terms used before they are defined.** Trace2 appears at L95 and NDJSON at L90, but both are defined later (L112, L116). "Sub-run" and "merge run" appear at L93 and L100, and are defined at L227 and L231. "Epoch" is defined at L110 after its use at L97 and later. Consider moving the Terms section above Selections.
19. **Undefined project-specific names.** "Obsidian vault" (L68, L101, L344), "MCP" (L99, L332, L345), and "writing-for-agents" (L111) are not defined. The `mattpocock/skills` repository (L111) has no link.
20. **Commands listed in the feature range are a subset of the plan.** L122 lists `collect`, `analyze`, `install`, and `register`. Detailed L442-444 also lists `hook`, `uninstall`, `unregister`, and `status`.
21. **Config location and keys are only in the detailed range.** L102 says the default runner comes "from config," but the config file path and keys appear only at L450-452.
22. **Uninstall discovery is unstated.** Detailed L607 says `uninstall` runs `unregister` for "every repository under code_root that has marked hooks." It does not say how such repositories are found.
23. **Hook file collision is unhandled.** Detailed L611 renames an unmarked hook to `<name>.pre-workflow-tracker`. It does not say what happens if that file already exists.
24. **Copier edge cases are unstated.** Detailed L505 says files outside the root are skipped and counted, but the filter applies only to files with no row (L504-505). Such files are re-read every 15 minutes, which is not stated. L514 does not say what happens if a source file marked missing reappears.
25. **Tests are not assigned to phases.** Detailed L640-657 lists tests, but no phase at L363-372 names them, though each checkpoint requires `make lint test`.
26. **Unparsed-transcript statement is not fully true.** L217 says a file that fails to parse is listed as unparsed. A file with no working directory is never copied (L505), so it cannot reach the bundle.
27. **Trace2 null `ended_at` is not explained in the feature range.** Detailed L498 writes commands with null `ended_at` after one hour, and L496 says `atexit` is used when no `exit` event arrives. The feature range (L41, L177) does not mention this case.
28. **Alternatives section uses undefined terms.** L285 ("browser semantic YAML, Zed accessibility timing") and L339 ("hard size cap") refer to archived designs.
29. **Verification-plan step 4 wording.** Detailed L698 says `since` "equals the previous run's `until`." This holds only if the previous run was `ok` (see Finding 4).

## Summary of mismatches between the two ranges

- Focus-to-project linking: L50 and L97 (feature) versus L246 and L568 (detailed). Finding 2.
- Commit reading and repository scope: L199 (feature) versus L566 (detailed). Finding 5.
- Cursor and run status: L210 (feature) versus L416 and L560 (detailed). Finding 4.
- Trace2 config timing: L368-369 (Phase 2 and 3) versus L602 and L371 (item 19). Finding 9.
- Redaction scope: L203 (feature) versus L524 (detailed). Finding 15.
- Focus end times: L42 (feature) versus L382 (detailed). Finding 16.

**Reviewer limitations:** Read only the persona and the target. Did not open spec 001, the archived drafts, the `/retro` skill, or any linked file; claims depending on them are unverified.
