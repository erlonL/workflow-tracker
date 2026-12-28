# 004 Clustered Workflow Timeline

- **Author:** erlonL
- **Status:** Draft, 2026-12-14. A proof of concept exists and its findings are applied in this text: the clustering rule, the git filter, the default gap and the graph form. The findings and the problems still open are in [the timeline POC notes](../docs/research/timeline-poc.md).
- **Input:** Decision of 2026-12-14: show the recorded workflow as clustered timelines, drawn like a Git flow graph, because the text report does not show how sessions, commits and focus time relate over a day.
- **Depends on:** [002 MVP](./002-workflow-tracker-mvp.md). Editor focus time maps to a project only after issue #2 (Zed workspace) is implemented.

## Overview

`workflow-tracker timeline` reads the local database and the transcript archive and writes one self-contained HTML file. The file draws each project as a lane. Work sessions fork off the lane and merge back, commits sit on the lane as nodes, and events that belong together are grouped into labelled blocks. It uses no model and sends nothing off the machine.

## Problem Statement

1. **The report is text.** `report.md` lists patterns with record IDs. It does not show when sessions ran, how they overlapped across projects, or how long they sat between commits.
2. **Related events are scattered.** A session, its commits and the git commands it ran are in three files (`sessions.md`, `commits.md`, `git.md`). Nothing groups them into one piece of work.
3. **Focus time has no project.** Every focus record in the last report was unassigned, so the timeline cannot place editor time on a lane until the workspace is recorded.

## Goals

1. For a date window, one view with a lane per project and a time axis shared by all lanes.
2. Events of one project that are close in time form one block, labelled with its project, length, session count and commit count.
3. Sessions are drawn as branches and commits as nodes, so the picture reads like a Git graph: lanes are long-lived lines, sessions are short-lived branches that start from the lane and merge into it.
4. Every drawn element carries its record ID (`s-…`, `c-…`, `g-…`, `f-…`), the same IDs the report cites, so a finding can be located on the timeline.
5. The output is one HTML file that opens without a server or network.

## Non-Goals

- Live or streaming updates.
- Editing, annotating or publishing the timeline. It is not part of `site/`.
- Any model call. Retro findings are not rendered in this version.
- Windows other than the Zed workspace (see issue #2).

## Proposed Design

### Data

| Source | Gives | Lane |
|---|---|---|
| Transcript index (`transcripts.Index`) and the session's records | Session ID, start, end, user message count, and the time of every record of the main transcript inside the window | The session's project; `unassigned` if empty |
| `git log --branches` per repository (as in `analyze`) | Commit hash, committer time, subject | The repository |
| `git_commands` table, without the commands `gitfilter.ReadOnly` accepts | Command name, time, exit code | The repository |
| `focus_events` table | App ID and, after issue #2, the Zed workspace | The project named by the workspace if a directory of that name exists under the code root; otherwise `unassigned` |

Read-only commands are left out, as in the analysis bundle. They are tool polling, and many exit non-zero by design (`git config --get` on an unset key exits 1), so drawing them buries the failures that matter.

Commit subjects and command arguments pass through the same redaction as the analysis bundle.

### Clustering

A block groups the events of one lane that are close in time. The unit is an activity span, not a session's whole span: a session left open overnight is idle for most of it, and counting it whole holds one block open across the idle hours.

- A commit and a git command are spans of zero length at their time.
- A session is split into runs. Its records inside the window are sorted by time, and a new run starts when the gap to the previous record is longer than `gap`. Each run is a span.
- A session whose records cannot be read counts by its whole span, and the `gaps` panel names it.
- The spans of a lane are sorted by start. A new block starts when a span begins more than `gap` after the latest end so far. The default `gap` is 30 minutes.

A session whose runs fall in several blocks is counted once where it starts, in that block's session count, and as a continuation in each later block. The session counts over all blocks therefore add up to the number of sessions. Blocks of different projects may overlap in time; they stay on their own lanes.

Focus events join a block only when they carry a project. Focus without a project is drawn on a separate `focus` strip at the bottom and is not clustered. Each interval of the strip carries the IDs of all the focus records inside it.

### Layout

- The horizontal axis is time. Days are separated by a labelled rule. Idle spans longer than 4 hours are collapsed to a fixed-width break so a multi-day window stays readable.
- One lane per project, drawn as a horizontal line, ordered by first activity in the window.
- A session is a curve that leaves the lane at its start, runs parallel to it, and rejoins at its end. Its activity runs are drawn solid and the rest dashed. Overlapping sessions of one project stack in parallel tracks.
- A commit is a dot on the lane at its time. A git write that succeeded is a grey tick above the lane, and a failed git command is a red cross.
- A block is a shaded band behind its lane segment, labelled with project, duration, sessions (and continued sessions) and commits. A label that does not fit the band is shortened to `project · duration`, then to the duration, then left to the tooltip.
- The duration of a collapsed idle span is written in its own row above the hour labels.
- A second view reduces each block to one bar. A table lists every block with its counts and record IDs, and the number of blocks at gaps of 10 minutes to 2 hours is shown, so the gap can be chosen from the page.
- Hovering an element shows its record ID, time and, for commits, the subject.
- The solid activity runs of a session carry its record ID in `data-session`, so a viewer that embeds the page ([spec 006](./006-analyze-window.md)) can make the visible part of a branch clickable. `data-id` stays once per record.

### Command

`workflow-tracker timeline [--since DATE] [--until DATE] [--gap DURATION] [--out FILE]`

- Default window: the last 7 days. The window must not be empty and `--gap` must be longer than zero; otherwise the command exits non-zero and says so. Default output: `<data dir>/timelines/<window>.html`, mode 0600.
- Read-only on the database and the archive. Exit code is non-zero on a read error, and the message names the step, as `analyze` does.
- A repository that cannot be read is listed in a `gaps` panel of the file and drawn as an empty lane. It does not stop the run.

### Update with the analysis

`workflow-tracker analyze` writes the timeline of its own window to `reports/<run-id>/timeline.html`, after `report.md` and `run.json`, and copies it to `<data dir>/timelines/latest.html`, replacing the file in one step. The page and the report cover the same window, so every ID the report cites is on the page. A run that failed writes no timeline. The timeline is a view over the recorded data and needs nothing from the analysis, so an error while writing it is printed and does not change the run's status. Both files are mode 0600 under the data directory, not under `site/`.

## Detailed Implementation Plan

1. `internal/timeline`: load events from the sources above into one list of `{lane, kind, id, start, end, label}`. Unit tests with a fixed fixture.
2. Clustering function with tests for the gap rule, overlapping sessions and a lane with no events.
3. SVG renderer and HTML wrapper with inline CSS and script. Tests compare against a golden file for the fixture.
4. `cmd/workflow-tracker`: the `timeline` subcommand, usage text and README row.
5. Run on the live data and check the picture against `report.md` for one known day.

## Verification Plan

- **Fixture test:** two projects, three sessions (two overlapping), five commits, one failed command, one gap longer than `gap`. The golden file has two lanes, the expected number of blocks, and every record ID present once.
- **Citation check:** every `s-`, `c-`, `g-` and `f-` ID in `report.md` for the same window appears in the HTML as a whole token. A test runs this on the fixture. On live data, all 55 IDs of the report of 2026-12-14 appear for the window 2026-12-09 to 2026-12-14.
- **No network:** the file contains no `http` references except inside text.
- **Redaction:** a commit subject containing a known secret pattern is redacted in the output.

## Risks & Mitigations

| Risk | Mitigation |
|---|---|
| One gap value fits some days and not others | `--gap` flag and the block counts per gap on the page. The default of 30 minutes comes from one week of one author's data, where the count fell from 49 at 10 minutes to 24 at 30 and only to 20 at 2 hours; it is to be tuned on more data |
| Many sessions make the view unreadable | Collapse idle spans, stack overlapping sessions, and filter by `--since`/`--until` |
| Unassigned focus dominates until issue #2 lands | Draw it on its own strip and say so in the gaps panel |
| The file holds commit subjects and session IDs | Mode 0600, written under the data directory, not under `site/` |

## Open Questions

1. **Block gap.** Is 30 minutes the right default? One week of data supports it; more is needed.
2. **Activity.** A session's runs use every record of the main transcript, so a long tool run or a model reply counts as activity. Would the author's prompts alone give a better picture?
3. **Retro findings.** Should a later version mark the places where a retro found friction, using the record IDs it already cites?

## Decisions

1. **Graph form.** Lanes with sessions that branch and merge, as drawn here. The alternative, one vertical `git log --graph` style list per day, was not built. The lane form was readable on a week of real data in both views.
