# GNOME Activity Capture

- **Author:** Erlo, with Codex
- **Status:** Draft; decisions D001 and D002 accepted by the user
- **Date:** 2026-12-07
- **MVP note (2026-12-09):** The MVP in [spec 002](002-workflow-tracker-mvp.md) implements a narrower capture than this draft. The extension appends to a focus file instead of talking to the D002 socket, records app IDs only (no titles), and shows a two-state panel icon (recording or write failed). The `sync` command ingests the file.

## Overview

Workflow Tracker will observe desktop application activity on GNOME/Ubuntu and produce a structured timeline, such as “opened Zed,” “focused Zed,” and “closed Zed.”

This is a supporting decision document; the active EGM design draft is [`../design_draft.md`](../design_draft.md).

## The Problem

Application activity needs reliable window and focus observations and a durable event model. Process lifetime and window lifetime differ, so the product must define what application events mean.

## Goals

- Observe window lifecycle and focus changes on GNOME.
- Preserve enough source information to distinguish observations from derived application events.
- Support ordered, versioned records and explicit capture gaps.

## Non-Goals

- Implement the application in this documentation change.
- Specify the full collector implementation, SQLite schema, or socket framing in this supporting document.
- Support other desktop environments in the first decision.

## Open Questions

- Which Ubuntu and GNOME Shell versions must be supported?
- Does “closed app” mean its last tracked window closed, or its process exited? The proposed interpretation is the former.
- Which window types count toward application presence, and how should dialogs be grouped?
- Which socket framing, handshake, health fields, freshness thresholds, and reconnect limits should be used?
- Should window titles be collected, and what retention policy should apply?

## Critical User Journeys (CUJs)

### CUJ 1: Application lifecycle

- **Given:** Capture is active and Zed has no tracked windows.
- **When:** A Zed window appears, receives focus, and later closes.
- **Then:** The timeline can show opened, focused, and closed observations with timestamps and application/window identity.

### CUJ 2: Multiple windows

- **Given:** Zed has two tracked windows.
- **When:** Focus moves between them and one closes.
- **Then:** Window events retain both identities; the proposed application projection keeps Zed open until its final tracked window closes.

### CUJ 3: Capture restart

- **Given:** Applications are already open when capture starts or resumes.
- **When:** The collector reconciles a snapshot of existing windows.
- **Then:** Existing windows are recorded as observed; their original opening times are not fabricated. Missing capture periods remain explicit.

## Technical Plan (Architecture)

### D001: Capture desktop activity with a GNOME Shell extension

**Accepted:** Use a GNOME Shell extension as the source of desktop window lifecycle and focus observations. The user explicitly selected GNOME/Ubuntu and accepted this approach on 2026-12-07.

The extension runs in GNOME Shell and observes its window state. Keep event handlers small and avoid blocking Shell with persistence work. A separate Go background service is the selected destination for events; its full implementation is specified in the main design.

```text
GNOME Shell extension
    -> versioned window/focus observations
    -> per-user Unix domain socket
    -> selected Go background collector
    -> SQLite history
    -> application timeline and project correlation
```

### D002: Use the per-user Unix socket for observations and health

**Accepted:** Use the same per-user Unix domain socket as the browser bridge for GNOME observations and collector health updates. The user selected this on 2026-12-07.

The extension maintains one asynchronous connection. It sends versioned window/focus records and reads health records on that connection. The collector acknowledges an observation only after the SQLite transaction commits. A disconnect produces an explicit gap on reconnect; the indicator treats the missing connection as an interruption. If the extension has no prior acknowledged state, it starts a new source epoch and does not claim coverage before it started.

The exact frame format, handshake, maximum record size, health fields, freshness thresholds, and reconnect limits remain implementation decisions. The socket lives under the per-user runtime directory with owner-only permissions. The extension performs bounded work in GNOME Shell signal handlers and does not write SQLite or wait for disk inside a callback.

Session D-Bus for both observations and health, and socket observations with D-Bus health, were presented but not selected. No rejection rationale was supplied beyond the author's selection; their trade-offs are recorded under Alternatives Considered.

### GNOME integration points

| Observation | Integration point | Reference |
| --- | --- | --- |
| New window | `global.display`, `window-created` | [Meta.Display::window-created](https://mutter.gnome.org/meta/signal.Display.window-created.html) |
| Focus changed | `global.display`, `notify::focus-window` | [Meta.Display:focus-window](https://mutter.gnome.org/meta/property.Display.focus-window.html) |
| Window leaves management | Per-window `unmanaged` signal | [Meta.Window::unmanaged](https://mutter.gnome.org/meta/signal.Window.unmanaged.html) |
| Window-to-application association | `Shell.WindowTracker.get_window_app()` | [Shell.WindowTracker.get_window_app](https://gnome.pages.gitlab.gnome.org/gnome-shell/shell/method.WindowTracker.get_window_app.html) |

`unmanaged` is a window-management observation, not proof that an application process exited. Validate the mapping against the target Shell version and selected window types. GNOME uses `notify::focus-window` in its own [focus tracker](https://gitlab.gnome.org/GNOME/gnome-shell/-/blob/main/js/ui/keyboard.js).

### Proposed event semantics and data contract

- Keep primitive window observations separate from the application timeline derived from them.
- Proposed application-open rule: tracked window count changes from zero to one.
- Proposed application-close rule: tracked window count changes from one to zero.
- Proposed application-focus rule: focus changes to a window belonging to a different application, including a transition from no focused application.
- Preserve no-focus transitions and window-to-window transitions within one application.
- Assign internal application and window IDs; process IDs and window titles are not stable primary identities.
- Use a versioned envelope with an event ID, source, source epoch, sequence, UTC observation time, monotonic time scoped to an observation run, event type, and typed payload.
- Reconcile an initial snapshot with live events; emit `window.observed` for pre-existing windows.
- Report restarts and missing periods explicitly. Do not infer exact missing lifecycle times.

These semantics and the storage contract are proposals, not additional accepted technology decisions.

## Alternatives Considered

### Process-only monitoring

- **Pros:** Useful for process start/exit information.
- **Cons:** Does not establish the focused window; multiple processes can belong to one application, and processes can outlive their windows.
- **Disposition:** Insufficient alone for the requested timeline. It may supplement window observations later.

### GNOME observation and health connection

The selected connection is one per-user Unix socket for both observations and health. The author did not supply a rejection rationale for the other options.

| Alternative | Benefit | Cost or failure condition | Disposition |
| --- | --- | --- | --- |
| Session D-Bus for observations and health | Standard desktop service discovery and typed signals; name-owner tracking shows whether the collector is present. | Adds a second intake path beside the browser bridge and a bus dependency; method replies must wait for commit without blocking the bus, and a bus restart or reply timeout interrupts delivery. | Not selected by author; no rejection rationale supplied. |
| Socket for observations, D-Bus for health | Keeps event payloads on the shared socket while using bus signals for status. | Requires two client mechanisms and leaves health able to disagree with event intake unless health aggregates delivery gaps. | Not selected by author; no rejection rationale supplied. |

## Non-Functional Requirements

- Event capture must not block GNOME Shell or change application behavior.
- Disconnect signal handlers and release extension-owned resources when disabled.
- Reconnect without blocking GNOME Shell; emit a gap for the disconnected interval and refresh health before resuming observation delivery.
- Preserve source identity and gaps rather than claiming complete capture through crashes.
- Treat window-title collection as a separate product choice.

### Additional Resources

References recorded on 2026-12-07. The live API pages may describe a newer Shell version than the user's installation; confirm version compatibility before implementation.

- [GNOME extension getting started](https://gjs.guide/extensions/development/creating.html): extension files, lifecycle, and development environment.
- [GNOME extension updates and breakage](https://gjs.guide/extensions/overview/updates-and-breakage.html): compatibility considerations.
- [GJS D-Bus guide](https://gjs.guide/guides/gio/dbus.html): investigated for the extension-to-collector connection; session D-Bus was not selected.
- [systemd graphical session integration](https://www.freedesktop.org/software/systemd/man/latest/systemd.special.html#graphical-session.target): candidate lifecycle for a per-user service.
- [SQLite as an application file format](https://sqlite.org/appfileformat.html): selected local storage in the main design; schema is not specified here.

### Future Improvements

- Correlate desktop observations with agent sessions, Git repositories, and worktrees. See [agent and Git research](../docs/research/agent-and-git-activity.md).
- Add lock, idle, and suspend boundaries before reporting active-use durations.

## Detailed Implementation Plan

This revision records decisions D001 and D002 and references; application implementation is not yet specified.

### Target Files to Create/Modify

1. `specs/001-gnome-activity-capture.md` — record D001/D002, proposed semantics, open questions, and references.
2. `design_draft.md` — record the shared Unix socket for GNOME observations and health.
3. `docs/research/agent-and-git-activity.md` — record the follow-up investigation separately from accepted decisions.
4. `README.md` — link the design and research.

### Verification Plan

- Check local document links and ensure only D001 and D002 are marked accepted.
- Before implementation, verify GNOME signals against the selected Ubuntu/Shell versions.
- A later capture prototype must exercise multiple windows, focus loss, extension disable/re-enable, startup with existing windows, collector restart, socket disconnect/reconnect, gap emission, and health refresh.

---

*Supporting the EGM design draft; not itself an EGM document.*
