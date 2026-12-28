# Deploying

The tracker has two outputs: the public site and the local install. Neither needs a server.

## Site

`.github/workflows/pages.yml` publishes `site/` to GitHub Pages. The site has an English and a Portuguese (pt-br) version: `/en/` and `/br/` for the landing page, `/en/decisions/` and `/br/decisions/` for the register. `/` and the older `/decisions/` only redirect, by the browser's language, and `/decisions/` keeps the query and `#id`. It runs on a push to `main` that changes `site/**` or the workflow, and on manual dispatch (`workflow_dispatch`).

1. Run `make lint test`. The `CI` workflow runs the same targets on every push and pull request.
2. Push to `main`.
3. Watch the run: `gh run watch`. The `build` job runs `workflow-tracker decisions verify --dir site/decisions`, then `npm ci` and `npm run build -- --base=./` in `site/`. The `deploy` job publishes the result.

`decisions verify` fails when a published decision has no approval for its current text, or when an entry of `site/decisions/decisions.pt.json` translates an English text that has since changed (`workflow-tracker decisions hash` prints the hash to put in `of`). A decision with no Portuguese entry yet does not fail; `/br/` shows it in English. Change `site/decisions/decisions.json` and `approvals.json` only through `workflow-tracker decisions` commands.

Rollback: revert the commit and push. Pages redeploys the previous content.

In `site/`, `npm run dev` previews the site and `npm run record` regenerates the README animation. `npm run record -- --vertical` writes the 9:16 video, `assets/readme/timeline-9x16.mp4`, and leaves the README files alone.

## Decision metrics

The daily run (`workflow-tracker decisions --publish`) commits `site/decisions/metrics.json` and the decisions table in `README.md`, and nothing else, and pushes them to `main`, which deploys the site. It publishes nothing, and says why in the journal, when the checkout is on another branch, is behind `origin/main`, or has an unpushed commit of yours. A failed push is tried again on the next run. These commits carry a `Decisions-Publish` trailer and are left out of the commit measure.

The table sits between the `<!-- decisions:start -->` and `<!-- decisions:end -->` comments of `README.md`; `workflow-tracker decisions readme` rewrites it without committing. A README with uncommitted changes outside those comments is left alone, and only `metrics.json` is published.

The table has up to three rows, and a decision fills one only: the latest accepted; the biggest drop in tokens, time or commands (or else the most used skill); and the latest skill.

The run commits under your git hooks, with the `PATH` of the systemd user manager. A hook that needs a tool outside that `PATH` (Node installed through nvm, for example) needs a drop-in at `~/.config/systemd/user/workflow-tracker-decisions.service.d/path.conf`:

```ini
[Service]
Environment=PATH=%h/.nvm/versions/node/<version>/bin:%h/.local/bin:/usr/local/bin:/usr/bin:/bin
```

Then run `systemctl --user daemon-reload`.

## Local install

`make install` builds `bin/workflow-tracker` and runs `workflow-tracker install` (see [installing.md](installing.md)). `workflow-tracker uninstall` removes what it placed and keeps the data. Neither is part of CI.
