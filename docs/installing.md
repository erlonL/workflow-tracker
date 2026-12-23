# Installing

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

## Panel icon

The extension adds a dot to the top bar. Click it to open the newest `report.md` in your default markdown handler.

| Icon | Meaning |
| --- | --- |
| White dot | Nothing new |
| Blue dot | A sync is running |
| Green dot | An analysis you have not opened (clicking clears it) |
| Warning sign | Writing the focus file failed |

## Uninstall

```
workflow-tracker uninstall
```

It removes the units, binary and extension, and unsets `trace2.eventTarget` only if it still points at the tracker. It keeps your data.

## Settings

Optional, in `~/.config/workflow-tracker/config.json`:

```json
{
  "code_root": "~/Documents/Code",
  "measure_days": 30
}
```

| Key | Default | Meaning |
| --- | --- | --- |
| `code_root` | `~/Documents/Code` | The folder that holds your projects. Sessions and Git commands outside it are not reviewed |
| `measure_days` | `30` | How many days a decision is measured after it takes effect |

## Files

| What | Where |
| --- | --- |
| Data | `~/.local/share/workflow-tracker/`: the database (`tracker.db`), focus and Git events (`focus/`, `trace2/`), transcript copies (`transcripts/`), digests, reports, and the decision log and drafts (`decisions/`) |
| systemd units | `~/.config/systemd/user/` |
| GNOME extension | `~/.local/share/gnome-shell/extensions/workflow-tracker@erlonl/` |

`XDG_DATA_HOME` and `XDG_CONFIG_HOME` replace `~/.local/share` and `~/.config` when set.
