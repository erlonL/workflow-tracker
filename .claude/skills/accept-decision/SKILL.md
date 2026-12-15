---
name: accept-decision
description: Accepting a report suggestion ("accept 7"), or recording a change to a published decision. Stages the draft, hands approval to the author's terminal, then applies the change.
---

# Accept a decision

A decision is published on the public site, so the author approves it in their own terminal. `approve`, `approve-existing`, `note` and `backfill` need a terminal and are the author's step.

1. Run `workflow-tracker accept N`. It stages a draft outside `site/`, prints it with its hash and publishes nothing. When the author changed the suggestion, pass the change with `--note "<text>"`; it wins over the report text. Done when the draft and its hash are on screen.
2. Show the author the draft, then stop. The author runs `workflow-tracker decisions approve <source>`. Done when the author reports it and `workflow-tracker decisions list` shows the decision as `measuring`. Commit and push only after that: publication adds the entry to `site/decisions/decisions.json` and its hash to `site/decisions/approvals.json`.
3. Make the change the suggestion proposes. Show any edit outside this repo first.

## A published decision changes

Propose the dated item to the author, who adds it with `workflow-tracker decisions note <id> "<text>"`. `workflow-tracker decisions list` shows where each decision stands.

## Why the files are off limits

`decisions.json` and `approvals.json` change only through `workflow-tracker decisions` commands. CI runs `workflow-tracker decisions verify` and refuses a deploy with an entry that has no approval for its current text.
