<h1 align="center">Workflow Tracker</h1>

<p align="center">
  <b>Stop telling your agent the same thing twice.</b><br>
  A weekly review of your Claude Code sessions: what keeps going wrong, the evidence, and a fix to accept or ignore.
</p>

<p align="center">
  <a href="https://erlonl.github.io/workflow-tracker/en/decisions/"><img src="assets/readme/timeline.gif" alt="Scroll animation: the same request made eleven times in one week comes back on Sunday as six suggestions; accepting one turns it into the /endpoint skill, which handles nine requests the next week" width="820"></a><br>
</p>

## Decisions I took

<!-- decisions:start https://erlonl.github.io/workflow-tracker/en/decisions/ -->
| | Decision | Result |
| --- | --- | --- |
| Latest | [Say where 'repositories seen' comes from](https://erlonl.github.io/workflow-tracker/en/decisions/#define-repositories-seen) | Not measured |
| Biggest change | [Screenshot every UI edit before calling it done](https://erlonl.github.io/workflow-tracker/en/decisions/#screenshot-after-ui-edits) | First screenshot in 18 s, down from 48 s. Skill used 28 times |
| Latest skill | [One ship skill from branch check to CI watch](https://erlonl.github.io/workflow-tracker/en/decisions/#ship-skill-for-branch-to-pr) | Followed 1 of 5 times, too few to tell. Skill used 2 times |

<sub>Updated at 2026-12-24</sub>
<!-- decisions:end -->

## How it works

1. **Records** your agent sessions, Git commands and focused app.
2. **Reviews** them weekly, looking for what recurs across sessions.
3. **Reports** suggestions in `report.md`, each with its evidence and a way to tell if it helped.

It never applies a suggestion. [The full pipeline](docs/how-it-works.md).

## Install

Needs Linux with GNOME Shell 46, systemd, Go, Git and the `claude` CLI.

```
git clone https://github.com/erlonL/workflow-tracker.git
cd workflow-tracker
make install
```

[See the docs for more info](docs/installing.md). Then:

```
workflow-tracker status     # is it recording
workflow-tracker analyze    # review now instead of waiting for the week
workflow-tracker accept 7   # draft suggestion 7 as a decision
```

[All commands](docs/commands.md).

## Your data

Recordings are stored on your machine. `analyze` uses your own `claude` CLI, so what it reads goes to the model: scrubbed session digests and, where needed, your project folders and raw transcripts. It can read them, not change them.

## More

[Specs](specs/) · [Evaluation](docs/evaluation/digest-observe.md) · [Design history](docs/history.md) · [MIT license](LICENSE)
