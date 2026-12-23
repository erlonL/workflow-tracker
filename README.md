<h1 align="center">Workflow Tracker</h1>

<p align="center">
  <b>Your agents forget. So do you.</b><br>
  Window focus, Git and Claude Code sessions, merged into one timeline, with the friction flagged and the pain points cited.
</p>

<p align="center">
  <a href="https://erlonl.github.io/workflow-tracker/"><img src="assets/readme/timeline.gif" alt="Scroll animation: browser research, Claude sessions and Git commits merge into one timeline, friction is flagged, and each finding cites its evidence" width="820"></a><br>
  <sub>All data in the animation is mocked. <a href="https://erlonl.github.io/workflow-tracker/">Scroll through it on the site</a>.</sub>
</p>

A Linux tool that records development activity (Claude Code sessions, Git commands, GNOME window focus) and has an agent review it weekly. It never applies a suggestion. You decide.

## Why

You direct most of your work through coding agents. What you asked, what you corrected and what you repeated is scattered across transcripts, repos and memory. Claude Code deletes its transcripts after 30 days, Git records commits but not the conversation behind them, and nothing records which app you were in. Without a record, an improvement agent can only give generic advice. With one, it can say "you re-explained this rule in five sessions" and point at the evidence.

## How it works

1. **Capture.** A GNOME Shell extension appends window-focus events (app IDs only). Git writes Trace2 events through the global `trace2.eventTarget` setting. Claude Code transcripts are copied before they expire.
2. **Merge.** `workflow-tracker sync` runs every 15 minutes: it rotates both files, ingests them into SQLite and copies transcripts. For each session a script builds a digest, a timeline table of what you and the agent did, with the focused app beside it. A digest is 13–22 KB where the raw transcript is 2.2–6.6 MB.
3. **Flag.** The digest lists heuristic signals: retries, corrections, rephrasings, loops, re-reads, interrupts, slow steps and long idle gaps.
4. **Observe.** `workflow-tracker analyze` runs weekly. An agent reads each digest and records pain points, each with evidence cited by row id, a cause and an intent. It gives no recommendations at this stage.
5. **Report.** A merge pass looks for pain points that recur across sessions and writes `report.md`, with suggestions, evidence and how you would tell a change helped. Missing data is reported as a gap, not as inactivity.

Secrets and personal details are scrubbed before anything is sent to the agent. Everything else stays on your machine. The details and numbers are in [docs/evaluation/digest-observe.md](docs/evaluation/digest-observe.md).

## Panel icon

The extension adds a dot to the top bar. It is blue while a sync runs, green while there is an analysis you have not opened, and a warning icon if writing the focus file fails. Clicking it opens the newest `report.md` in your default markdown handler and clears the green.

## Requirements

Go, Git, systemd (user session), GNOME Shell 46, and the `claude` CLI for `analyze`.

## Build and install

```
make build test lint
make install
```

`make install` builds `bin/workflow-tracker` and runs `workflow-tracker install`, which:

- copies the binary to `~/.local/bin/workflow-tracker`;
- sets global `trace2.eventTarget` if it is unset (if it points elsewhere, it prints both values and leaves it);
- writes the systemd user units (`workflow-tracker-{sync,analyze,decisions}.{service,timer}`) and enables the three timers;
- copies the GNOME extension and prints the command to enable it. A new extension needs a log out and in on Wayland.

## Commands

| Command | Purpose |
| --- | --- |
| `workflow-tracker sync` | Ingest focus and Trace2 files, copy transcripts |
| `workflow-tracker status` | Show last sync, newest focus and transcript activity, Trace2 wiring, last analysis, timer state |
| `workflow-tracker analyze [--since DATE] [--until DATE] [--parallel N] [--all] [--no-workflow]` | Run the analysis; the window defaults to the end of the last successful run. Sessions that an earlier successful run already analyzed (same transcript size and time) are left out; `--all` includes them. Retros and per-project sub-runs run `--parallel` at a time (default 3); the merge runs alone. Besides `report.md` it writes `workflow.md`, an analysis of how the days ran and which skills and practices to develop, from `profile.md` in the data directory, an inventory of your skills, hooks and instruction files, a text timeline, the retros and the last four runs; `--no-workflow` skips it. `report.md` does not depend on it. `run.json` records the duration, model and input size of every step, and each step is also printed to stderr (the journal). It also writes the timeline of the window to `reports/<run-id>/timeline.html` and `timelines/latest.html` under the data directory |
| `workflow-tracker timeline [--since DATE] [--until DATE] [--gap DURATION] [--out FILE]` | Draw the recorded workflow as one HTML file: a lane per project, sessions as branches, commits as nodes, and nearby events grouped into blocks. It reads the database and the archive without writing to them, calls no model and makes no network request. The window defaults to the last 7 days and the gap to 30 minutes; the file goes to `<data dir>/timelines/` with mode 0600. `analyze` runs the same code for its own window |
| `workflow-tracker accept N [--report ID] [--note TEXT] [--force]` | Stage suggestion N of the newest report as a draft: an agent writes the entry and picks how to measure it. It publishes nothing and does not apply the change. `--note` records your change to the suggestion, which wins over the report text. `--force` drafts a rejected suggestion again |
| `workflow-tracker decisions [--dir DIR] [--publish]` | Measure whether the decisions in `site/decisions/decisions.json` are followed and write `metrics.json` beside it, daily at 21:00 as well. With `--publish`, which the daily run uses, it then commits and pushes `metrics.json` ([when it does not](docs/deploying.md#decision-metrics)). It feeds the [decisions page](https://erlonl.github.io/workflow-tracker/decisions/) |
| `workflow-tracker decisions show\|approve\|reject SOURCE` | Read a staged draft, publish it, or discard it. `approve` shows the entry and its hash and asks for `yes` on a terminal; it refuses when standard input is not one. It adds the entry to `decisions.json` and its hash to `approvals.json`, then measures it |
| `workflow-tracker decisions note ID TEXT`, `close ID` | Add a dated update to a published decision (terminal), or end its measurement |
| `workflow-tracker decisions remeasure FILE` | Change how published decisions are measured, with a dated note for each (terminal). It shows every change and asks once |
| `workflow-tracker decisions list`, `verify`, `backfill` | Show each decision's state; check that every published entry has an approval for its current text (CI runs it before the site deploys); record the decisions that predate approvals as approved (terminal, once) |
| `workflow-tracker decisions approve-existing ID` | Record one published decision that predates approvals as approved, when `backfill` no longer runs because approvals exist (terminal). It refuses a decision that has an approval or a state-log history |
| `workflow-tracker install` / `uninstall` | Put the pieces in place or take them out |

`uninstall` removes the units, binary and extension, and unsets `trace2.eventTarget` only if it still points at the tracker. It keeps your data.

How the site is published and how to roll it back: [docs/deploying.md](docs/deploying.md).

## Where things live

- Data: `$XDG_DATA_HOME/workflow-tracker` (default `~/.local/share/workflow-tracker`): `tracker.db`, `focus/`, `trace2/`, `transcripts/`, `digests/`, `reports/`, `decisions/` (the state log and staged drafts).
- Settings: `$XDG_CONFIG_HOME/workflow-tracker/config.json`, with the keys `code_root` (default `~/Documents/Code`) and `measure_days` (default 30: how long a decision is measured after it took effect).
- Units: `~/.config/systemd/user/`. Extension: `~/.local/share/gnome-shell/extensions/workflow-tracker@erlonl/`.

## Documents

- Specs: [001 GNOME activity capture](specs/001-gnome-activity-capture.md), [002 MVP](specs/002-workflow-tracker-mvp.md), [003 decision lifecycle](specs/003-decision-workflow-temporal.md), [004 timeline](specs/004-timeline.md), [005 workflow analysis](specs/005-workflow-analysis.md)
- [Agent and Git activity research](docs/research/agent-and-git-activity.md)
- [MVP verification results](docs/research/mvp-verification.md)
- [Design history](docs/history.md)
- [Digest and observe evaluation](docs/evaluation/digest-observe.md)
- [Animation site source](site/) (`npm run dev` to preview, `npm run record` to regenerate the README loop)
