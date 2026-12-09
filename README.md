# Workflow Tracker

A Linux tool that records development activity (Claude Code sessions, Git commands, GNOME window focus) and has an agent review it weekly.

## How it works

- A GNOME Shell extension appends window-focus events (app IDs only) to a focus file.
- Git writes Trace2 events to a file through the global `trace2.eventTarget` setting.
- `workflow-tracker sync` runs every 15 minutes: it rotates both files, ingests them into SQLite, and copies Claude Code transcripts.
- `workflow-tracker analyze` runs weekly: it builds a bundle of the window's activity and runs the `/retro` skill through the `claude` CLI to write a report.

## Panel icon

The extension adds a dot to the top bar. It is blue while a sync runs, green while there is an analysis you have not opened, and a warning icon if writing the focus file fails. Clicking it opens the newest `report.md` in your default markdown handler and clears the green.

## Requirements

Go, Git, systemd (user session), GNOME Shell 46, and the `claude` CLI with the `/retro` skill for `analyze`.

## Build and install

```
make build test lint
make install
```

`make install` builds `bin/workflow-tracker` and runs `workflow-tracker install`, which:

- copies the binary to `~/.local/bin/workflow-tracker`;
- sets global `trace2.eventTarget` if it is unset (if it points elsewhere, it prints both values and leaves it);
- writes four systemd user units (`workflow-tracker-sync.{service,timer}`, `workflow-tracker-analyze.{service,timer}`) and enables both timers;
- copies the GNOME extension and prints the command to enable it. A new extension needs a log out and in on Wayland.

## Commands

| Command | Purpose |
| --- | --- |
| `workflow-tracker sync` | Ingest focus and Trace2 files, copy transcripts |
| `workflow-tracker status` | Show last sync, newest focus and transcript activity, Trace2 wiring, last analysis, timer state |
| `workflow-tracker analyze [--since DATE] [--until DATE]` | Run the analysis; the window defaults to the end of the last successful run |
| `workflow-tracker install` / `uninstall` | Put the pieces in place or take them out |

`uninstall` removes the units, binary and extension, and unsets `trace2.eventTarget` only if it still points at the tracker. It keeps your data.

## Where things live

- Data: `$XDG_DATA_HOME/workflow-tracker` (default `~/.local/share/workflow-tracker`): `tracker.db`, `focus/`, `trace2/`, `transcripts/`, `retros/`, `reports/`.
- Settings: `$XDG_CONFIG_HOME/workflow-tracker/config.json`, with one key, `code_root` (default `~/Documents/Code`).
- Units: `~/.config/systemd/user/`. Extension: `~/.local/share/gnome-shell/extensions/workflow-tracker@erlonl/`.

## Documents

- [MVP design](specs/002-workflow-tracker-mvp.md)
- [GNOME activity capture design](specs/001-gnome-activity-capture.md)
- [Agent and Git activity research](docs/research/agent-and-git-activity.md)
- [MVP verification results](docs/research/mvp-verification.md)
- [Review reports](docs/reviews/)
