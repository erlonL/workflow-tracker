# 005 Workflow Analysis and Actionable Suggestions

- **Author:** erlonL
- **Status:** Accepted, 2026-12-21.
- **Input:** Review of the report of 2026-12-21 (run `20261221T025419Z`). Eight of its ten suggestions end in a line for an instructions file or a one-off script, and no step looks at how the whole day was spent.
- **Depends on:** [002 MVP](./002-workflow-tracker-mvp.md) (the analysis pipeline) and [004 Timeline](./004-timeline.md) (the timeline data).

## Overview

`workflow-tracker analyze` gains three changes:

1. The per-session retro also records routines that went well, not only pain points.
2. The merge step turns pain points and routines into fixes, chosen from a stated set of mechanisms and checked against an inventory of what the author already has.
3. A new, independent step writes `workflow.md`: how the days in the window were spent and which skills or practices to develop next. It reads a profile of the author, the inventory, a text form of the timeline, the retros and earlier reports. `report.md` does not depend on it.

## Problem Statement

1. **The retro sees only pain.** `observe.md` asks for moments where work slowed down, was redone, was corrected or waited. A repeated prompt opening or command chain that works is never recorded, so it cannot become a skill or a command.
2. **Suggestions default to a rule.** The merge step names a skill once, among other examples, and has no criteria for choosing between a rule, a skill, a hook, a subagent or a script.
3. **The analysis does not know what already exists.** It cannot tell a missing skill from one the author already has.
4. **No step looks at the day.** The timeline is drawn for a person to read (spec 004). Parallel work, waits, project switching and use of the available hours are not in any model input.
5. **Nothing says what to develop next.** The report fixes friction. It does not connect the recorded work to the author's goals.

## Goals

1. Retros record recurring routines that went well, with evidence IDs, and still make no recommendation.
2. Every suggestion in `report.md` names its mechanism and, when it is only a rule, says why a skill or hook does not fit.
3. A suggestion never proposes something the inventory shows already exists.
4. `workflow.md` describes how the window's days were spent, from timeline data, and proposes skills and practices to develop, tied to the profile.
5. The failure of one step leaves the other usable.

## Non-Goals

- Applying any suggestion. The author decides, as today.
- Changing the retro key, the covered-sessions rule or the timeline page.
- A model call from the `timeline` command. It stays read-only and model-free.
- Publishing the profile, the inventory or `workflow.md` under `site/`.

## Proposed Design

### Profile

`<data dir>/profile.md`, written and edited by the author, mode 0600, never under the repository. Sections, each a list of bullets:

- `## Goals`: what the author is working toward.
- `## Projects`: each active project with one line on what it is and its stack.
- `## Tools`: editors, agents, CLIs and services in regular use.
- `## Skills and practices`: what the author already does well or has automated.
- `## Constraints`: time, budget, preferences that limit a suggestion.

`workflow-tracker analyze` reads the file when present. When it is missing or has no bullets, the run goes on without it, and `gaps.md` says so. Nothing in the profile is copied into a report except by quoting a bullet the suggestion relies on.

### Inventory

Written by the code to `bundle/inventory.md` at each run, listing only what exists, as lines the model can cite:

- Skills in the user skills directory and in each project's `.claude/skills`: name and one-line description.
- Instruction files (`CLAUDE.md`, `AGENTS.md`) of the user and of each project: path only. The model reads them through a read-only directory grant.
- Hooks: event, matcher and command name from the user and project settings.
- Permission rules from the settings, as written.
- Slash commands and agent definitions: name only.

Environment values and any settings key outside these lists are never read. Text passes through the redaction the bundle already uses.

### Retro: routines that worked

`observe.md` gets a second section, `Routines`, after the pain points. A routine is something the author or the agent did in the same way at least twice in the session and that went through without correction: a prompt opening, a command chain, a first step. Each entry has a one-sentence description, the evidence IDs and the intent. The prompt still forbids recommendations. Retros written before the change have no such section. Only those of one run are regenerated (decision 3).

### Merge: from findings to fixes

`subrun.md` and `merge.md` read the `Routines` sections together with the pain points. `merge.md` states the mechanisms and when each fits:

| Mechanism | Fits |
|---|---|
| Skill | A procedure of several steps that repeats across sessions |
| Hook | Something that must happen every time and can be checked by a script |
| Subagent or command | Work that can be delegated with a fixed brief |
| Script | A deterministic sequence with no judgment |
| Instruction-file line | A short fact or rule that applies to every session |

Each suggestion states its mechanism. A suggestion that proposes only an instruction-file line says in one sentence why none of the others fits. A suggestion that the inventory shows already exists is dropped, and a suggestion that extends an existing item names it.

### Text timeline

`timeline.Summary` returns Markdown for a window, one section per day, built from the same loaded data and the same blocks as the page:

- Active span of the day and the blocks of each lane, with start, end and the session and commit IDs in it.
- Peak number of sessions open at once and the periods it lasted.
- Number of switches between lanes, and the idle gaps longer than 2 hours.
- Focus time per app, without a project.

Days and times are in the local zone. Waits inside a session are in the retros, not here.

`analyze` writes it to `bundle/timeline.md`. Focus without a project is listed as such and labelled "(inference)" if linked to a project.

### Workflow step

Runs after the retros, in parallel with the sub-runs, with the same model as the merge. Inputs, all read-only: `profile.md`, `bundle/inventory.md`, `bundle/timeline.md`, `bundle/gaps.md`, the retros of the window, and the `report.md` and `workflow.md` of the last four earlier runs. Output `workflow.md` beside `report.md`, with:

1. **How the days ran.** Parallelism, waits, switching and unused hours, each with record IDs. Compared with earlier runs where they exist.
2. **Skills and practices to develop.** Each tied to a profile bullet and to the evidence that shows the need, with external material where it helps. At most five.
3. **Link to the report.** Optional. Names the report suggestions the section supports or contradicts. The report does not read this file.

The same citation rules as the merge apply: IDs exactly as in the bundle, quoted transcript text short and marked "untrusted:", and every link from focus time to a project labelled "(inference)". The step cannot change files or run commands.

### Failure and status

A failed workflow step is recorded in `run.json` and in `Failed steps` of `report.md`, and the run's status is `partial`. A failed merge leaves `workflow.md` in place. Citations in `workflow.md` are checked as in `report.md`, and unmatched ones are listed at its end.

### Commands

- `analyze` gains `--no-workflow`, which skips the new step and the earlier-report reads. Default: the step runs.
- `timeline` is unchanged.

## Detailed Implementation Plan

1. Inventory: collect and write `bundle/inventory.md`. Unit tests with a fixture home and project, including a settings file with an environment value that must not appear.
2. `observe.md`: add `Routines`. Run on three archived sessions and read the output.
3. `merge.md` and `subrun.md`: routines input, mechanism table, drop-if-exists rule. Re-run only the merge on the stored findings of `20261221T025419Z`.
4. `timeline.Summary` with golden tests on the spec 004 fixture.
5. Workflow step: prompt `workflow.md`, wiring in `analyze.go`, profile read, earlier-report read, citation check and `--no-workflow`.
6. README rows and the `status` command line for the last `workflow.md`.
7. Full run on the same window and comparison with the report of 2026-12-21.

## Verification Plan

- **Inventory:** fixture with two skills, one hook and a settings environment value. The file lists the skills and the hook, and the value is absent.
- **Retro:** on three sessions with a known repeated prompt, the `Routines` section cites the events of the repeats and contains no recommendation.
- **Merge:** on the stored findings, every suggestion names a mechanism. Suggestions for a skill, hook or rule that the fixture inventory already lists are absent.
- **Summary:** the golden file for the fixture has the expected spans, peak concurrency and switch count, and every record ID of the blocks appears once.
- **Independence:** with the workflow step forced to fail, `report.md` is written and the status is `partial`. With the merge forced to fail, `workflow.md` is written.
- **Citations:** unmatched IDs in `workflow.md` are listed, as in `report.md`.
- **Privacy:** `profile.md`, `inventory.md` and `workflow.md` are mode 0600 and do not appear under `site/`.

## Risks & Mitigations

| Risk | Mitigation |
|---|---|
| The profile goes stale and misdirects suggestions | Each suggestion quotes the bullet it relies on, so a stale bullet is visible. `status` shows the profile's age |
| The model proposes a skill for a one-off task | The mechanism table requires a repetition across sessions, with the IDs |
| The workflow step is speculative | Every claim carries record IDs and the "(inference)" rule. The report does not depend on it |
| The inventory leaks settings values | Only listed fields are read, then redacted. A test covers an environment value |
| One more model call per run | It runs in parallel with the sub-runs, and `--no-workflow` skips it |

## Open Questions

None.

## Decisions

1. **Independent step.** `workflow.md` is a separate file and a separate step, not a section of `report.md`, so that neither step depends on the other.
2. **Retro stays observational.** Fixes are proposed only by the merge step, so a retro never biases itself toward a recommendation.
3. **Old retros.** Retros made before the change are regenerated once, for the sessions of the run `20261221T025419Z` only, by moving their files aside and running `analyze --all` over that window. Earlier retros keep their form.
4. **Earlier reports.** The workflow step reads the last four runs.
5. **External material.** `workflow.md` may name external material for a proposed skill or practice, next to the evidence that shows the need.
6. **Profile.** The author writes `profile.md`, with help in a one-time interview. No command drafts it.
