# Zed active-document timing

Research date: 2026-12-07. Design research only; no capture integration has been implemented.

## Agreed requirement and order

The author initially selected verified active-document identity and foreground timing in Zed, VSCode, and Orca as an MVP release prerequisite, then asked to focus on Zed first. The author later narrowed the release requirement to Zed only; VSCode and Orca document timing is outside the MVP scope. Zed is therefore the integration to design and validate. The other tools remain in scope for available activity signals.

The author clarified the capture rule: record time for the selected in-scope document while its editor window is foreground, then classify activity during later analysis. Other open tabs do not accumulate time. No reading label or minimum reading duration is applied at capture. Document-pane keyboard focus is not an additional requirement; terminal/sidebar focus alone does not stop timing if the selected document and foreground window are unchanged. Idle and interruption semantics remain unresolved.

## Version and source evidence

A read-only invocation of the installed executable reported:

- Zed version: `1.31.0`.
- Commit: `d62d34e7670e83f6972ce583a54530bab66e8d9e`.
- Executable reported by the launcher: `~/.local/zed.app/libexec/zed-editor`.

This is a research baseline, not a selected supported-version range. No editor window, buffer content, or private session was inspected.

The public extension API research has not established a generic document-focus callback. A Zed discussion requests such a signal and describes restored files and agent-opened files producing document-open events. That report supports testing these cases; it is not a current maintainer guarantee about every build. [File-focused event discussion](https://github.com/zed-industries/zed/discussions/40999), [public extension API](https://github.com/zed-industries/zed/blob/main/crates/extension_api/src/extension_api.rs).

At the installed commit, the internal workspace event enumeration includes `ActiveItemChanged` and user-save events. These are application-internal Rust interfaces, not a public extension or external event stream. The revised timing rule needs selected-item identity plus foreground-window evidence; it does not require a separate document-pane keyboard-focus test. [Pinned workspace source](https://github.com/zed-industries/zed/blob/d62d34e7670e83f6972ce583a54530bab66e8d9e/crates/workspace/src/workspace.rs).

At the same commit, the editor registers focus callbacks, providing a possible location for an application-side observer. That observation does not establish an exported integration, a stable contract, or a finished path from focus to an unambiguous file identity. [Pinned editor source](https://github.com/zed-industries/zed/blob/d62d34e7670e83f6972ce583a54530bab66e8d9e/crates/editor/src/editor.rs).

Linux accessibility is a separate candidate route. AT-SPI lets clients observe exposed object roles, names, states, and events, but applications must implement the relevant interfaces. No evidence gathered here proves that this Zed build exposes both the selected document and an unambiguous file path. A basename or selected tab is insufficient when several files share the same name. [Ubuntu accessibility stack](https://ubuntu.com/desktop/docs/en/latest/explanation/accessibility-stack/).

## Integration route: author selected option 1

The author selected investigation of an external read-only AT-SPI observer for stock Zed. This is the selected investigation route, not a claim that it already meets the release gate. The source-integration alternative is not selected; no additional rejection rationale has been attributed to the author.

| Option | Mechanism | Trade-off | Failure condition |
| --- | --- | --- | --- |
| 1. Investigate an external observer for stock Zed | Design a local read-only AT-SPI observer, scoped to Zed, and combine verified selected-document identity with GNOME window focus. Require a capability test before adopting it. | Avoids maintaining an editor build, but depends on what the installed application exposes. A failed capability test leads back to an architecture decision. | Accessibility lacks a unique document path or cannot identify the selected document or correlate it with the foreground Zed window. The release gate remains unmet; no heuristic fallback is silently adopted. |
| 2. Design a Zed source integration | Add an opt-in observer to a maintained Zed build, using internal workspace/editor focus and file identity, and export bounded events to the local Go collector. | Provides access to application state but adds Rust changes, custom builds, update/rebase work, and a new integration contract. Upstream acceptance is not assumed. | The author cannot maintain the build, internal changes break coverage, or the observer cannot correctly distinguish the required focus states. |

Selecting the second route would authorize its design, not replacing the user's installed editor during this drafting workflow. Transport, installation, version pinning, and the exact external source files would then need definition. The Go service language remains unchanged.

## Required behavior for the selected route

- A file path must resolve inside `~/Documents/Code/` before retaining its identity or content. Missing, ambiguous, remote, virtual, and untitled identities must not be mapped to a local file without evidence.
- Only the selected document in the foreground Zed window accumulates active-document time. Other open tabs and background windows do not. A terminal/sidebar receiving keyboard focus does not by itself stop timing if the selected document and foreground window remain unchanged; the resulting interval is not a claim of reading.
- Restoring several tabs, agent-opened files, and background file changes must not create active-document intervals by themselves.
- Two visible documents and two documents with the same basename must be distinguishable. Multi-buffer views must resolve the selected underlying document or remain unknown.
- Startup reconciliation, editor/collector restarts, lock/suspend, focus loss, and observer failure must terminate or suspend the interval under the eventual timing contract. A missing signal is not permission to extend time indefinitely.
- Observation must preserve normal editing behavior. Event handling must not wait for durable collector writes on the UI thread.

The eventual implementation validation must exercise these cases on the selected supported build and desktop session. This document specifies acceptance cases; it does not claim they were run.

## Capability probe attempted in this environment

The session-bus and display environment variables were present, and `gdbus` was installed. The first read-only bus query was:

```sh
gdbus call --session --dest org.freedesktop.DBus --object-path /org/freedesktop/DBus --method org.freedesktop.DBus.NameHasOwner --timeout 3 org.a11y.Bus
```

It exited with `Error connecting: Could not connect: Operation not permitted`. The failure occurred before determining whether the accessibility broker was running. No Zed accessibility object, file path, or document content was read. No accessibility setting was changed and no service or editor was started. This is an environment access limitation, not a failed Zed capability test. No privileged retry was attempted.

The command syntax was checked against the [GIO gdbus documentation](https://github.com/GNOME/glib/blob/main/docs/reference/gio/gdbus.rst). Reading broker availability is only the first diagnostic step and cannot establish document-focus support.

## Required desktop-session validation

The first implementation investigation must run in the actual supported desktop session. It must complete these checks before claiming a working Zed integration:

1. Establish access to the existing accessibility broker and identify the Zed application through process/application identity. Do not inspect other applications' contents as part of Zed discovery.
2. Inspect only the minimum Zed structure needed to identify the selected document and its identity. AT-SPI's Accessible interface exposes object roles, state, relations, and attributes; a generic object name is not a guaranteed filesystem path. Its Document interface allows document attributes, but does not promise that Zed implements it or supplies a file URI. [Accessible interface](https://github.com/GNOME/at-spi2-core/blob/main/xml/Accessible.xml), [Document interface](https://github.com/GNOME/at-spi2-core/blob/main/xml/Document.xml).
3. Validate a document-to-file association against a known fixture under the allowed project root, including two files with the same basename. If the exposed identity cannot resolve uniquely, mark the capability insufficient. Do not select a file by timing, basename, or the last file opened.
4. Exercise document selection changes, background tabs/windows, and terminal/sidebar/agent-pane keyboard focus, correlating the selected document with GNOME foreground-window evidence. Verify that keyboard focus alone does not change the timer while its selected-document/window conditions remain true. Check both initial state and subsequent signals; a static tree snapshot does not establish reliable transition coverage.
5. Run the required behavior cases above, including observer disconnect/reconnect. Record supported/unsupported capabilities with the exact Zed build and desktop versions. Raw UI trees and unrelated content are not the diagnostic report format.

The diagnostic outcome is one of: sufficient evidence for the tested cases, insufficient selected-document identity/foreground evidence, or probe unavailable. Only the first permits proceeding with the adapter for that tested configuration. The other outcomes leave the release requirement unmet and return to design review. Go bindings, subscription strategy, timeouts, reconnect behavior, and the collector delivery contract remain to be selected after capability evidence is available.

## Raw timing selected; classification deferred

The author superseded the proposed 15-second reading rule with raw active-document timing, then selected active-document time rather than time for every open file. Short and long observed intervals are retained on the same basis. For example, an 8-second interval and a 90-second interval both remain timing evidence with no reading label attached.

The author approved the revised timing section: the selected document in foreground Zed accumulates raw time, other open tabs do not, and classification happens later. This approval does not establish that the accessibility capability test has passed.

Document selection and foreground-window transitions define the observed activity. The timing schema, precision, idle context, and recovery boundaries remain to be specified. Classification in later analysis must retain evidence links and distinguish an interpretation from a source observation. This change does not relax project inclusion or excluded-browser content boundaries.

## Inactivity context: author selected option 1

The approved raw timer does not establish that the user was looking at the document. An absence of mouse or keyboard input can mean reading, thinking, or being away. Neither option below classifies those possibilities during capture or changes the selected active-document timer.

| Option | Mechanism | Trade-off | Failure condition |
| --- | --- | --- | --- |
| 1. Retain inactivity context separately | Where the desktop provides it, record observed time since last input with observation timestamps, separately from document intervals. Collect no key contents or pointer coordinates for this signal. Leave interpretation to later analysis. | Gives analysis additional evidence but adds a source, event-trigger contract, and compatibility checks. It cannot establish presence or attention. | Analysis treats no recent input as proof that the user was away; or unavailable observations are mistaken for zero inactivity. |
| 2. Omit inactivity context from the MVP | Retain selected-document and foreground-window timing without collecting a time-since-input signal. | Reduces collection and adapter work; analysis cannot distinguish silent reading from an unattended foreground document using this history alone. | Reports treat raw foreground duration as verified attention or productive time. |

The author selected option 1: retain time since last input as separate evidence, leaving document timing unchanged and classification to later analysis. No key contents or pointer coordinates are collected for this signal. The author subsequently selected event-driven capture instead of periodic sampling. Document/window and supported lifecycle events, plus source-connection reconciliation, were then selected as its triggers. Its desktop interface, availability states, and timestamp contract still need definition and verification before implementation. This selection does not settle lock/suspend or source-interruption boundaries.

### Source evidence and limits

Mutter documents `Meta.IdleMonitor.get_idletime()` as returning the current idle time in milliseconds, or `-1` when unsupported. That is a candidate signal for the selected inactivity evidence; it is not a human-attention measurement. The exact monitor accessor and interface must be checked against the supported GNOME/Mutter build before selecting implementation calls. The current documentation advertises API version 52; it does not establish the locally installed version. [Mutter idle-time method](https://mutter.gnome.org/meta/method.IdleMonitor.get_idletime.html).

The Context7 GJS lookup did not return the requested Meta idle-monitor contract; it returned unrelated main-loop-idle APIs. The primary Mutter reference above supplied the relevant return-value documentation. Main-loop idle callbacks are not a substitute for time since user input.

An unsupported result must remain unavailable evidence, not a zero-duration value. Read failures, missing source permissions, and source interruption also need distinct provenance. An observation has its own timestamp and source; it is not attributed to a particular file, application, or user action merely because it was collected near a document interval. No idle-monitor call was executed in this research environment, where session-bus access was already denied.

### Event-driven collection selected

The author selected event-driven inactivity capture rather than any of the proposed periodic sampling cadences. There is no fixed-rate inactivity observation loop. The author then selected document/window and supported lifecycle events, plus source-connection reconciliation, as the triggers; idle/resume watches are not selected. This decision concerns inactivity evidence; it does not change the selected browser snapshot triggers, GitHub polling, or analysis schedule.

Current Mutter documentation describes an idle watch that fires when its configured inactivity duration is reached. It reports positive crossings; resumption uses a separate user-active watch. The documented default idle watch is affected by idle inhibitors and considers inactivity that began before registration. [Idle-watch documentation](https://mutter.gnome.org/meta/method.IdleMonitor.add_idle_watch.html).

The user-active watch is one-shot, so an implementation must manage registration and cleanup. It is not documented as a durable stream of every keyboard or pointer event. [User-active-watch documentation](https://mutter.gnome.org/meta/method.IdleMonitor.add_user_active_watch.html). The D-Bus interface likewise provides watch registration, removal, and a watch-fired signal; its current idle-time read is a separate operation. [Mutter D-Bus interface](https://github.com/GNOME/mutter/blob/main/data/dbus-interfaces/org.gnome.Mutter.IdleMonitor.xml).

Context7 had no matching Mutter watch documentation; the primary references above supplied these contracts. They still need validation against the selected desktop version. No monitor/watch was registered during drafting.

These are source-level inactivity observations, not classifications of reading, being away, or productivity. Reading the idle counter in response to a supported event is compatible with event-driven capture. Neither route requires retaining input contents or pointer coordinates. Document duration is derived from observed interval boundaries, rather than saved as a new activity record every elapsed second.

### Event triggers: author selected option 1

| Option | Mechanism | Trade-off | Failure condition |
| --- | --- | --- | --- |
| 1. Document/window events only | Observe the idle counter when selected-document, foreground-window, and supported lifecycle events arrive. Reconcile state when the source connects. | Uses existing activity boundaries with fewer observations and no separate inactivity-watch threshold. | A long visit to one document can contain input/inactivity changes that never appear in retained evidence. |
| 2. Also observe idle/resume events | Keep the event-boundary observations and add native idle-watch and user-active-watch notifications. On those callbacks, retain the source event and available idle measurement. | Adds context during a long unchanged document visit, plus watch registration, a source-notification threshold, inhibitor semantics, and reconnect handling. | Missing/inhibited callbacks hide transitions; the event stream is mistaken for every input event or a complete last-input history. |

The author selected option 1: observe inactivity at document/window and supported lifecycle events, plus source-connection reconciliation. No periodic sampling, idle watch, user-active watch, or inactivity notification threshold is selected. The watch documentation above records researched capabilities, not an implementation requirement. An inactivity measurement does not terminate the raw document interval. Exact clocks, measurement timestamps, source availability, and lock/suspend behavior remain implementation contracts to define.

The author approved the consolidated Active-Document and Inactivity Observations section in the design draft of that time. This records the selected behavior; source capability validation remains pending.

## File capture: high-level activity selected

The author superseded saved-file revision capture with high-level file activity: permitted paths, change types, and summaries linked to retained evidence. Most low-level code edits are made by agents, so the intended view concerns what was accomplished and how the user directed, delegated, corrected, or reviewed the work.

Full saved-file bodies, diffs, baseline/delta/checkpoint chains, and unsaved buffers are not retained by the file observer. The earlier saved-revision approval and subsequent delta-storage selection are superseded; the [revision-storage exploration](./revision-storage.md) is historical only. This is a capture boundary, not just a report presentation choice.

A watcher can report activity at a path without explaining the semantic change or its author. Later summaries can connect that activity to user prompts, agent responses, commits, Actions, and milestone evidence. Agent claims, confirmed source outcomes, and inferences must remain distinguishable. Filesystem events must not be attributed to the user merely because Zed was foreground. Documentation updates remain high-level file events; complete verbatim document history cannot be reconstructed from this source.

The raw active-document timing and separate boundary-triggered inactivity observations remain selected. The stock-Zed external observer still needs capability validation for selected-document identity and foreground correlation; it no longer needs full buffer/revision extraction. Exact file-event metadata, coalescing, summary validation, and correlation remain implementation decisions.

The author approved the revised High-Level File and Workflow Evidence section, including replacement of the saved-revision archive with high-level file activity and separation of agent activity from the user's own actions.

## Observer process placement: author selected option 1

The stock-Zed external accessibility route is selected for investigation. “External” means outside the Zed application. The author selected an observer inside the Go collector process, not a separate helper. Both options below preserve the selected capture boundary and require the same desktop capability validation. Neither can recover document identity that the application does not expose.

| Option | Mechanism | Trade-off | Failure condition |
| --- | --- | --- | --- |
| 1. Observer inside the Go service | Run the accessibility adapter within the Go collector process, owning its source connection and forwarding observations internally. Keep source work separate from persistence processing. | Fewer executables and no separate observer-to-collector IPC contract; source stalls or process-level failures can affect the collector. | Unbounded source work consumes collector resources or a process failure interrupts other capture sources. |
| 2. Separate Go helper | Run the accessibility adapter as a separate process and deliver observations to the collector through a versioned local IPC contract. Report disconnects as source gaps and supervise helper restarts. | Separates observer process failures from the collector but adds process supervision, deployment, IPC, and reconnect/version handling. | The helper is absent or incompatible, restart loops hide gaps, or delivery failure is mistaken for durable collection. |

The author selected option 1: run the observer inside the Go service and forward observations internally. No separate observer helper, helper supervision, or observer-to-collector IPC contract is required. The unselected helper alternative has no additional author-provided rejection rationale. This process-boundary choice remains conditional on proving the accessibility capability. Native libatspi through a Go/C binding was subsequently selected. The specific binding/glue implementation, native dependency versions, supported desktop builds, resource limits, and source lifecycle remain unresolved. File-event metadata and the GNOME extension's separate desktop/inactivity observations must remain distinguishable from Zed accessibility observations.

The author approved the Zed Observer Inside the Go Service section. The accessibility source remains unverified on the actual desktop.

## Go accessibility implementation: author selected option 2

Both choices run inside the selected Go service process. Neither adds a separate helper, modifies Zed, collects full document text, or changes the event-driven observation rule. Both require the same successful capability test before claiming selected-document support.

### Verified dependency surfaces

`github.com/godbus/dbus/v5` provides Go D-Bus client bindings, arbitrary-bus connections, signal subscriptions/channels, and context-aware method calls. It is a D-Bus implementation rather than a complete AT-SPI client: the tracker would still need to implement the required accessibility object queries, registry interaction, subscriptions, and reconnection behavior. An API/example alone is not proof of bounded delivery or lossless observation. [Go D-Bus package](https://pkg.go.dev/github.com/godbus/dbus/v5), [project README](https://github.com/godbus/dbus).

GNOME's native libatspi exposes accessibility objects and event listeners as C/GObject APIs. Its published build metadata names `atspi/atspi.h` and the `atspi-2` pkg-config package. A Go integration through C would therefore need an explicit binding/glue layer, native build/runtime dependencies, callback and ownership handling, and lifecycle validation. No existing Go wrapper has been selected or validated. [Native AT-SPI library](https://gnome.pages.gitlab.gnome.org/at-spi2-core/libatspi/index.html), [event listener API](https://gnome.pages.gitlab.gnome.org/at-spi2-core/libatspi/class.EventListener.html).

Context7 resolved and returned the Go D-Bus interfaces. Its libatspi lookup returned a Python wrapper rather than the requested C client reference; the official native documentation above supplied that surface. No dependency was installed, no module version was pinned, and no accessibility client was executed.

### Options

| Option | Mechanism | Trade-off | Failure condition |
| --- | --- | --- | --- |
| 1. Direct D-Bus from Go | Use godbus v5 for the bus connection and implement the narrow read-only AT-SPI client required for Zed identity and events. | Avoids linking the observer to native libatspi; the application owns protocol decoding, event registration, object state, and reconnection. | The implementation mishandles accessibility contracts, stale objects, or event delivery and presents incomplete state as current. |
| 2. Native libatspi through a Go/C binding | Call the native accessibility client from inside the Go service using an explicitly maintained binding/glue layer. | Uses libatspi's accessibility abstractions but adds C build/runtime dependencies and cross-language lifecycle/callback work. | Incompatible native packages, unsafe ownership, or callback/lifecycle faults affect the shared collector process. |

The author selected option 2 after comparing maintenance effort and Linux-app compatibility: use native libatspi through a Go/C binding inside the Go service. This accepts native dependencies and cross-language lifecycle work to reduce custom accessibility-client implementation. A specific wrapper package or glue layer has not been selected. Dependency versions, operation deadlines, buffering, stale-object recovery, scope filtering, and source-health semantics still need an implementation contract. This choice does not authorize its broader text or input-event interfaces.

### Maintenance and Linux-app compatibility criteria

The author asked which implementation would be easier to maintain while covering Linux applications broadly. These criteria motivated the subsequent native-libatspi selection; they do not add applications to the agreed MVP scope. Actual compatibility still requires per-application validation.

The native client already exposes object hierarchy/state APIs, event listeners, and cache controls. Its cache-mask documentation explicitly discusses accommodating toolkits that fail to emit expected events. Those are accessibility-client concerns a direct D-Bus implementation would otherwise need to evaluate and implement where required. This supports considering libatspi when minimizing custom cross-application protocol code; it does not establish an end-to-end maintenance advantage for an untested Go/C binding. [Accessible client API](https://gnome.pages.gitlab.gnome.org/at-spi2-core/libatspi/class.Accessible.html), [cache controls](https://gnome.pages.gitlab.gnome.org/at-spi2-core/libatspi/method.Accessible.set_cache_mask.html).

The native client's event-listener API can scope notifications to a particular application, which must be used consistently with the selected capture boundary. [Application-scoped registration](https://gnome.pages.gitlab.gnome.org/at-spi2-core/libatspi/method.EventListener.register_with_app.html).

Both routes consume the AT-SPI interfaces provided by applications. Linux-app coverage still depends on the toolkit/application exposing sufficient data; Ubuntu documents this requirement for non-GTK toolkits. Neither client route can manufacture missing Zed document identity. Native libatspi reduces the amount of accessibility-client behavior the project owns; direct Go avoids that native binding dependency. Their actual operational reliability and total maintenance effort must be assessed on the target build, not claimed as measured facts here. [Ubuntu accessibility stack](https://ubuntu.com/desktop/docs/en/latest/explanation/accessibility-stack/).

See the [MVP design](../../specs/002-workflow-tracker-mvp.md) and [cross-editor research](./editor-activity.md).
