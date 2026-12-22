# Deploying

The tracker has two outputs: the public site and the local install. Neither needs a server.

## Site

`.github/workflows/pages.yml` publishes `site/` to GitHub Pages. The site has an English and a Portuguese (pt-br) version: `/en/` and `/br/` for the landing page, `/en/decisions/` and `/br/decisions/` for the register. `/` and the older `/decisions/` only redirect, by the browser's language, and `/decisions/` keeps the query and `#id`. It runs on a push to `main` that changes `site/**` or the workflow, and on manual dispatch (`workflow_dispatch`).

1. Run `make lint test`. The `CI` workflow runs the same targets on every push and pull request.
2. Push to `main`.
3. Watch the run: `gh run watch`. The `build` job runs `workflow-tracker decisions verify --dir site/decisions`, then `npm ci` and `npm run build -- --base=./` in `site/`. The `deploy` job publishes the result.

`decisions verify` fails when a published decision has no approval for its current text, or when an entry of `site/decisions/decisions.pt.json` translates an English text that has since changed (`workflow-tracker decisions hash` prints the hash to put in `of`). A decision with no Portuguese entry yet does not fail; `/br/` shows it in English. Change `site/decisions/decisions.json` and `approvals.json` only through `workflow-tracker decisions` commands.

Rollback: revert the commit and push. Pages redeploys the previous content.

## Local install

`make install` builds `bin/workflow-tracker` and runs `workflow-tracker install` (see the README). `workflow-tracker uninstall` removes what it placed and keeps the data. Neither is part of CI.
