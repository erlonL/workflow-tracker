# 006 Analyze Window

- **Author:** erlonL
- **Status:** Draft, 2026-12-28.
- **Depends on:** [002 MVP](./002-workflow-tracker-mvp.md) (the analysis pipeline, the covered-sessions rule) and [005 Workflow Analysis](./005-workflow-analysis.md) (the merge step).

## Overview

The top bar dot opens a menu. One item opens a window in which the author picks sessions or a whole week, sets the analysis parameters and runs `analyze` now. The findings are added to the newest report. A second page of the window shows the week's timeline ([spec 004](./004-timeline.md)) and lets the author tick sessions on it. The window only calls the CLI, so each desktop needs a thin shell and no analysis or drawing code.

## Problem Statement

1. Analysis runs only from the weekly timer or from a terminal, with flags the author has to remember.
2. A run always writes a new report from the window "since the last run". A week analyzed in several runs ends up in several reports.
3. No view shows which sessions of a week an earlier run covered, so the author cannot tell what a new run would add.
4. The minimum of user messages for a retro is fixed in code.

## Goals

1. Run an analysis of chosen sessions, or of every session of a week that no run covered, from the top bar.
2. Show, for each weekday, how many of the sessions long enough for a retro are analyzed.
3. Add the findings of a run to the newest report. Its suggestions keep their numbers, so `accept N` stays valid.
4. Never analyze a session twice unless the author turns that on.

## Non-Goals

- Changing the covered-sessions rule or the retro key (spec 005). The window adds an explicit override, the existing `--all`.
- Drawing the timeline in the window's own code. The page comes from `workflow-tracker timeline` and a web view shows it.
- Reviewing the report in the window. The report opens in the default markdown handler, as before.
- Changing the weekly timer. It keeps writing a report per run.
- A macOS shell. It is a follow-up that reuses the commands below.

## Proposed Design

### Commands

- `sessions [--since DATE] [--until DATE] [--min-messages N]` prints the sessions that overlap the window as JSON: ID, project, start, end, user messages, whether the session has at least N messages (`valid`) and the ID of the run that covered it at its current transcript (`covered_by`, empty if none). It reads the archive and the run records and writes nothing.
- `analyze --session ID` (repeatable) limits the run to those sessions. The window comes from their start, unless `--since` or `--until` is given. The covered rule still applies, so a covered session is left out unless `--all` is set.
- `analyze --min-messages N` sets the fewest user messages a session needs for a retro. Default 4, which is the earlier "more than 3".
- `analyze --append` makes the merge extend the newest earlier report. The run still has its own `reports/<run-id>/` and `run.json`, which records `appended_to`. The merge reads the earlier report as `bundle/previous-report.md`, keeps each suggestion under its number, adds evidence to a suggestion that new findings match and numbers new ones after the last. Citations of the earlier report are accepted when the citations are checked. With nothing new to analyze, the earlier report is copied unchanged. With no earlier report, `--append` is a plain run.
- While `analyze` runs, the file `analyzing` in the data directory holds its process ID.

### Top bar dot

A click opens a menu: `Open latest report`, `Analyze…` and a line with the latest report time, or `Analyzing…`. The dot is amber while an analysis runs (the `analyzing` file names a live process). The other states are in [installing.md](../docs/installing.md#panel-icon).

### Window

One window with three states.

- **Idle.** A week selector. A strip of seven days, each with a bar and "analyzed of valid" (`3 of 5`); a click on a day ticks that day's new sessions. The sessions, newest day first, each with a checkbox, project, times and message count. Only new sessions start ticked. An already covered session has a green row and a too-short one an amber check button and a dimmed title; a tooltip says why. Every session can be ticked by hand, and a ticked row is tinted. Ticking a covered session adds `--all` to the run, and ticking a too-short one lowers `--min-messages` to 1. The button then reads `Analyze N sessions (M again)` when M ticked sessions were covered. Options: minimum user messages, model and effort of the retros, model and effort of the merge, parallel runs. The result is always added to the newest report. The button reads `Analyze N sessions`.
- **Running.** The list and options are read-only, the log of `analyze` (its stderr) shows, and the button is `Cancel`.
- **Done.** A banner `Added N suggestions to report <id>` with `Open report`, or the failure with the run ID. The coverage strip refreshes.

A `Sessions | Timeline` switcher in the header bar chooses the page. The week selector, the banner and the button are shared by both pages.

- **Timeline page.** The page `workflow-tracker timeline --since MONDAY --until NEXT-MONDAY` draws for the week shown, in a web view. It loads when the page is first opened and again when the week changes. While it draws a spinner shows; if the command fails the page shows the error and `Retry`. The page keeps its own hover tooltips and its Clusters view.
- **Ticking on the page.** A click on a session branch ticks or unticks that session's row, with the same rules as the list. While an analysis runs the click does nothing. The window draws the state back onto the page: ticked sessions are blue and thicker, analyzed ones green, too-short ones dimmed, and the tooltip of an analyzed or too-short session gives the reason, as the list does.
- **No web view library.** Without WebKitGTK 6.0 the switcher is not shown and the window is the Sessions page only.

On GNOME the window is GTK 4 and libadwaita in GJS, started by the extension as a separate process. The extension cannot host GTK 4. The web view is WebKitGTK 6.0. It runs the timeline page's own script, plus one script the window injects for the click and the colors. It may open only that file; a link out is opened in the default browser.

## Detailed Implementation Plan

1. `analyze`: `--session`, `--min-messages`, `--append`, the `analyzing` file; the `sessions` command.
2. The window and the dot menu in the GNOME extension.
3. Documentation.
4. A macOS shell, in a later spec.

## Verification Plan

- Tests for `--session` (selection beyond the window, the covered rule, an unknown ID), `--min-messages`, `--append` (previous report in the merge prompt, earlier citations not flagged, `appended_to`, unchanged report when nothing is new, plain run when none exists), `sessions` and the `analyzing` file.
- `sessions` on the real archive for a week, compared with the `covered` lists of the runs.
- The window opened against a data directory with fixtures, in each of its three states, on both pages. On the Timeline page: a click on a branch ticks its row, a ticked row marks its branch, the click is ignored while running, the failed state shows `Retry`, and without the WebKit typelib the window has no switcher.

## Risks & Mitigations

| Risk | Mitigation |
|---|---|
| The merge drops or renumbers earlier suggestions | The prompt says to keep them. The earlier report stays in its own run directory, so nothing is lost |
| The report grows without bound | Open: a limit or a new report per week |
| A crash leaves `analyzing` behind | The file holds a process ID. The dot checks that the process exists |
| The GNOME shell version changes the extension API | The window is a separate process. Only the menu depends on the shell |

## Open Questions

- Should the weekly timer also use `--append`, so that a week's report keeps growing?
- Does the report need a cap or a weekly reset when runs keep appending?

## Decisions

1. **Reverses the earlier "no desktop window" choice.** [The result review decision](../docs/research/analysis-execution.md#result-review-decision) selected Markdown reports and did not select a desktop window for reviewing results. This window starts analyses and does not show results, so the reports stay Markdown.
2. **A shell for each desktop over the CLI**, not a toolkit shared across desktops. The Go program stays free of CGO.
3. **`sessions` prints JSON only.** Each shell parses it.
4. **The timeline is shown by a web view over the existing page**, not redrawn in GTK. The page already carries the record ID of every session, so the shell only needs a click handler and some colors. The solid activity runs of a session carry `data-session` (the record ID) so the visible part of a branch is clickable; `data-id` stays unique per record, as spec 004 requires.
