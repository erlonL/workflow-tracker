# Workflow tracker

## Published decisions

- `site/decisions/decisions.json` and `approvals.json` are public. Change them through `workflow-tracker decisions` commands.
- To accept a report suggestion ("accept 7") or record a change to a published decision, use the `accept-decision` skill.

## Shipping

- Work goes straight to `main`; there is no PR step. Run `make lint test` before pushing.
- A push that changes `site/**` or `.github/workflows/pages.yml` publishes the site through `pages.yml`, which first runs `decisions verify`. After such a push, run `gh run watch` on that run. See [docs/deploying.md](docs/deploying.md).
- `make install` changes the local machine (binary, systemd units, extension). Ask for a yes with the exact command before running it.
