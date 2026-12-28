# Commands

Each command is `workflow-tracker <command>`. `DATE` is `YYYY-MM-DD` (local midnight) or RFC3339. `analyze`, `timeline`, `accept` and `decisions` list their flags with `--help`.

## Everyday

### `status`

Shows the last sync, the newest focus and transcript activity, the Trace2 wiring, the last analysis and the timer state.

### `sync`

Ingests the focus and Trace2 files and copies the transcripts.

### `analyze [--since DATE] [--until DATE] [--parallel N] [--all] [--no-workflow] [--session ID]... [--min-messages N] [--append]`

Runs the analysis and writes `report.md`.

- The window starts by default at the end of the last successful run. Sessions that an earlier successful run already analyzed (same transcript size and time) are left out; `--all` includes them.
- Retros and per-project sub-runs run `--parallel` at a time (default 3). The merge runs alone.
- `--model` and `--effort` apply to the retros, `--synth-model` and `--synth-effort` to the sub-runs and the merge.
- It also writes `workflow.md`, on how the days ran and which skills and practices to develop. Its inputs are `profile.md` in the data directory, an inventory of your skills, hooks and instruction files, a text timeline, the retros and the last four runs. `--no-workflow` skips it. `report.md` does not depend on it.
- `run.json` records the duration, model and input size of every step. Each step is also printed to stderr (the journal).
- `--session ID` (repeatable) analyzes only those sessions. The window then starts at the earliest of them, and a covered session is still left out unless `--all` is set. `--min-messages N` sets the fewest user messages a session needs for a retro (default 4).
- `--append` extends the newest report instead of writing a new one: its suggestions keep their numbers, and the findings of this run are added. The run still has its own directory, and `run.json` records `appended_to`. The window behind the top bar dot runs this ([spec 006](../specs/006-analyze-window.md)).
- While it runs, the file `analyzing` in the data directory holds the process ID.
- The timeline of the window goes to `reports/<run-id>/timeline.html` and `timelines/latest.html` under the data directory.

### `sessions [--since DATE] [--until DATE] [--min-messages N]`

Prints the sessions that overlap the window (default the last 7 days) as JSON: ID, project, start, end, user messages, `valid` (enough messages for a retro) and `covered_by` (the run that analyzed the session at its current transcript, or empty). It writes nothing. The analyze window reads it.

### `timeline [--since DATE] [--until DATE] [--gap DURATION] [--out FILE]`

Draws the recorded workflow as one HTML file: a lane per project, sessions as branches, commits as nodes, and nearby events grouped into blocks.

It reads the database and the archive without writing to them, calls no model and makes no network request. The window defaults to the last 7 days and the gap to 30 minutes. The file goes to `<data dir>/timelines/` with mode 0600. `analyze` runs the same code for its own window.

### `accept N [--report ID] [--note TEXT] [--force]`

Stages suggestion N of the newest report as a draft: an agent writes the entry and picks how to measure it. It publishes nothing and does not apply the change.

`--note` records your change to the suggestion, which wins over the report text. `--force` drafts a rejected suggestion again.

## Decisions

These manage the [decisions page](https://erlonl.github.io/workflow-tracker/decisions/). `SOURCE` is `<report>#<number>`, or a decision's ID once it is staged. "Terminal" means the command asks you to confirm and refuses to run when standard input is not a terminal.

| Command | Purpose |
| --- | --- |
| `decisions show SOURCE` | Read a staged draft |
| `decisions approve SOURCE` | Publish a draft (terminal). It shows the entry and its hash, asks for `yes`, adds the entry to `decisions.json` and its hash to `approvals.json`, then measures it |
| `decisions reject SOURCE` | Discard a draft |
| `decisions list` | Show each decision's state |
| `decisions note ID TEXT` | Add a dated update to a published decision (terminal) |
| `decisions close ID` | End a decision's measurement |
| `decisions remeasure FILE` | Change how published decisions are measured, with a dated note for each (terminal). It shows every change and asks once |

### `decisions [--dir DIR] [--publish]`

Measures whether the decisions in `site/decisions/decisions.json` are followed and writes `metrics.json` beside it. It also runs daily at 21:00, with `--publish`, which then commits and pushes `metrics.json` and the decisions table in `README.md` ([when it does not](deploying.md#decision-metrics)).

## Maintenance

| Command | Purpose |
| --- | --- |
| `decisions verify` | Check that every published entry has an approval for its current text. CI runs it before the site deploys |
| `decisions readme` | Rewrite the decisions table in `README.md` from `decisions.json` and `metrics.json`, without committing |
| `decisions hash` | Print the hashes that `decisions.pt.json` holds in `of` |
| `decisions backfill` | Record the decisions that predate approvals as approved (terminal, once) |
| `decisions approve-existing ID` | The same for one decision, when `backfill` no longer runs because approvals exist (terminal). It refuses a decision that has an approval or a state-log history |

## Setup

`install` puts the pieces in place and `uninstall` takes them out. See [installing.md](installing.md).
