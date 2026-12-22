# Workflow tracker

## Glossary

- **Cluster**: grouping events into blocks by time gap in the timeline (spec 004, "Clustering"). **Job similarity** is grouping across sessions, a different thing.
- **Consolidate docs**: grep the whole repo for the topic first, then merge into one place. Temporal material lives in spec 003 only.
- **Repositories seen**: the project directories in the Claude transcripts. The copy kept past the 30-day deletion is `~/.local/share/workflow-tracker/transcripts/`; the live one is `~/.claude/projects/`.
- **H1, H2, …**: the numbered hypotheses in `specs/003-decision-workflow-temporal.md`, section "Hypotheses". Spell out the hypothesis on first use in new text.

## Published decisions

- `site/decisions/decisions.json` and `approvals.json` are public. Change them through `workflow-tracker decisions` commands.
- `site/decisions/decisions.pt.json` holds the Portuguese texts, by decision id. Each entry's `of` is the hash of the English entry it translates (`workflow-tracker decisions hash`). `decisions verify` fails when one is out of date, so after any change to a published decision, update its pt entry and `of` before pushing.
- To accept a report suggestion ("accept 7") or record a change to a published decision, use the `accept-decision` skill.

## Shipping

- Work goes straight to `main`; there is no PR step. Run `make lint test` before pushing.
- A push that changes `site/**` or `.github/workflows/pages.yml` publishes the site through `pages.yml`, which first runs `decisions verify`. After such a push, run `gh run watch` on that run. See [docs/deploying.md](docs/deploying.md).
- `make install` changes the local machine (binary, systemd units, extension). Ask for a yes with the exact command before running it.
