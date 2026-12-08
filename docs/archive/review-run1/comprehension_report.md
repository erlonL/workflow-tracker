# Stage 6: Comprehension Test

- **Target:** `specs/002-workflow-tracker-mvp.md`. FeatureRange: lines 1-256. DetailedRange: lines 257-468.
- **Date:** 2026-12-08
- **Reviewer:** `egm-comprehension`. It read the document only: no Goldfish context and no document standard.
- **Failed Reviewers:** none

## Paraphrase: FeatureRange (lines 1-256)

The system is a local, GNOME-only recorder for one developer (the author). It keeps a project-linked history of development activity under `~/Documents/Code/`. It records three sources:

- Claude Code and Codex session transcripts, copied verbatim by a scheduled job.
- Git activity: every git command in those projects via Git Trace2, plus five repository hooks that add commit and push details.
- Desktop focus: application ID and focus intervals from a GNOME Shell extension, with no window titles.

The point is that a coding agent can later read this record and the project files, then suggest concrete ways to cut repeated effort, such as an addition to an instruction file or a new skill.

A single Go collector process runs as a systemd user service. It is the only writer of a SQLite database and receives focus and hook events on a Unix socket. A weekly systemd timer, or a manual `analyze` run, does the following:

1. Exports a Markdown bundle for the period.
2. Runs a `/retro` summary on finished sessions.
3. Runs one agent pass per project, plus one for unassigned focus data.
4. Runs a merge pass that writes a report citing record IDs.

Gaps are meant to be visible, not read as inactivity. They come from collector downtime, a disconnected extension, or repositories that only have Trace2 data. Non-goals are browser capture, editor integration, GitHub API polling, and applying suggestions automatically.

## Paraphrase: DetailedRange (lines 257-468)

The work is ordered. Step 0 is five manual checks (V1 to V5). They confirm that `/retro` runs non-interactively, that the read-only runner flags work, that hook records carry the Trace2 session ID, that the Trace2 socket behaves as expected, and where the transcript fields are.

After Step 0, the plan builds these parts:

- A Go module with one SQLite dependency, and a Makefile.
- A CLI with `collect`, `hook`, `analyze`, `install`, `uninstall`, and `status`, plus config.
- A SQLite schema with eight tables.
- A framed, acknowledged socket protocol with a 64 KiB line limit.
- A collector with three goroutine loops: socket, Trace2, and transcript copier.
- A redaction package for URL credentials and http/credential config values.
- A hook client and five shell hook scripts.
- Per-tool transcript parsers.
- Analysis orchestration, bundle export, and the CLI runner.
- Prompt templates.
- Install and uninstall logic.
- Three systemd units.
- The GNOME Shell 46 extension.
- Tests and documentation updates.

A manual end-to-end check on the author's desktop closes the plan.

## Findings

### Blocker

1. **The hooks cannot coexist as described (lines 88, 160, 364, 452).** Lines 88 and 160 say the global `core.hooksPath` coexists with each repository's own hooks. Line 364 installs only five hook names. Once `core.hooksPath` is set, git reads hooks only from that folder. A repository's `.git/hooks/pre-commit`, `commit-msg`, `prepare-commit-msg`, and similar hooks therefore stop running. Line 452 expects a failing repository `pre-commit` to still block the commit, which this mechanism cannot do. *The orchestrator checked lines 364-367 and 452 and confirms this.* **Fix:** install a forwarding script for every hook name git supports. Otherwise, drop the coexistence claim and rewrite line 452.

### Major

2. **"Retro" and related terms are never defined (lines 72, 97, 172, 255, 267).** The document does not say what a retro contains or how it differs from `findings.md` and the report. "Skill", `disable-model-invocation`, `writing-for-agents`, and "derived records" are also undefined. **Fix:** add a short glossary at the start of the Technical Plan.
3. **"Epoch" is never defined (lines 153, 280, 296, 342, 382, 407).** **Fix:** define it once in the Data model, for example "one continuous period in which the GNOME extension stayed connected".
4. **The document contradicts itself about what `analyze` writes (lines 170, 300, 377).** Line 170 says retro records only. Lines 300 and 377 add `run` rows, and line 377 aborts the run when the collector is down. The Failure table (lines 192-199) does not mention that abort. **Fix:** change line 170 to "retro and run records" and add a Failure row for it.
5. **The diagram and the text disagree on order (lines 137-140, 172-173, 382).** The diagram has `EXP --> RETRO`, but the text runs retros before the export, and the bundle includes the retros. **Fix:** correct the diagram arrows.
6. **The Trace2 filter rule is inconsistent (lines 88, 150, 347).** Lines 88 and 150 filter by cwd. Line 347 filters by "repo path or cwd" and also uses `def_repo`, which is missing from line 150's event list. **Fix:** pick one rule and align the event list.
7. **The "marking" of tracker-owned sessions has no mechanism (lines 97, 171).** Line 171 already excludes them by working directory. **Fix:** delete "marked", or describe how sessions get marked.
8. **The catch-up behavior for a missed weekly run is wrong (lines 96, 402).** `--since "7 days ago"` is resolved at run time, so a late run loses days. "Next login" and "next start" also mean different things. **Fix:** start from the last successful `analysis_runs` row, and pick one wording.
9. **Focus events can be lost without a gap record (lines 42, 407).** Dropping events once the queue holds 100 records no gap, which breaks the requirement at line 42. **Fix:** record a gap row, or narrow line 42.
10. **Transcripts pruned during downtime contradict the gap requirement (lines 42, 198).** Line 198 says these losses are "not detectable". **Fix:** state this exception explicitly in one of the two places.
11. **It is unclear who writes the output files (lines 172, 174, 177, 387).** The runner grants only `Read,Grep,Glob`, yet the text says the agent "writes `findings.md`". **Fix:** say that the runner captures the agent's final message into the file and the agent writes nothing.
12. **"Framed" and "NDJSON" are used for the same thing (lines 88, 115, 149, 292, 431).** **Fix:** use "newline-delimited JSON (NDJSON)" throughout.
13. **The copier rules miss one case (lines 151, 352).** A file whose size stays the same but whose content changes matches none of the three cases. **Fix:** add a rule for it, for example "treat as prefix changed".
14. **The design depends on spec 001 without summarizing it (lines 16, 82-83, 88, 92, 427-431).** The reader cannot tell what D001 and D002 decided. **Fix:** add a short summary paragraph of spec 001.

### Minor

15. **The V3 fallback join contradicts the "exact" join (lines 88, 269, 282-283).** V3 allows an approximate join by repository path and nearest time, while line 88 calls the join exact. **Fix:** describe the fallback in line 88 and the Data model, or remove it from V3.
16. **"Background-safe way" is vague (line 366).** **Fix:** state that the call is synchronous with the 500 ms deadline, or name the mode chosen.
17. **The `--since` format is unspecified (lines 168, 402).** **Fix:** list the accepted formats.
18. **The number of systemd units is inconsistent (lines 103, 399-402).** Line 103 says "two units", but lines 399-402 list three files. **Fix:** align the count.
19. **The contents of `unassigned/` differ between sections (lines 173, 382).** **Fix:** align the two descriptions. Git records always have a project.

### Nit

20. Define "workflow groups" (lines 20, 62).
21. "Copy mechanism ... at no extra cost" is a vague forward reference (line 38).
22. The table cells for Agent session and Git capture are about 1,500 characters each (line 87). Split them into rows.
23. Expand "MCP" on first use (lines 92, 243).
24. Define or link the Trace2 event names `start`, `cmd_name`, `def_repo`, `exit`, `atexit`, and `sid` (lines 150, 347).
25. "Pointer data" is unclear (line 186).
26. Name the "three inputs" (line 153).
27. Open Questions says the questions "will be decided one at a time", but the only one is covered by V1 (lines 70-72). Say "Resolved by Step 0 check V1".
28. The provenance "in conversation" cannot be checked (line 6). Add a dated decision note.

## Summary

A fresh reader can paraphrase both ranges, so the document mostly stands on its own. There is one Blocker: hook coexistence (#1). The Major issues fall into two groups. Some are undefined core terms (retro, epoch, framed). Others are contradictions: the analyze write path, the pipeline order in the diagram, and silent loss of focus records. Findings #8 and #9 match Stage 5 findings IC-M1 and IC-M9 from different angles.
