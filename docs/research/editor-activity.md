# Editor activity and required tool coverage

Research date: 2026-12-07. This records capabilities and open design choices, not implemented integrations.

## Required tools

The author named Codex/Claude, Zed/VSCode/Orca, and Firefox as the required toolset. All remain in MVP scope for available activity signals. The author later limited the verified active-document timing requirement to Zed; VSCode and Orca document timing is outside the MVP scope. This answer identifies product families; exact client routes, supported versions, and adapter contracts remain to be verified. Obsidian remains in the previously agreed documentation scope.

The selected agent collection architecture combines live hooks with read-only stored-history reconciliation. The selected Firefox architecture captures foreground development pages as semantic YAML through a local extension. Neither choice establishes editor document-focus coverage.

## What the public interfaces establish

| Tool | Verified interface or evidence | Limit for this tracker |
| --- | --- | --- |
| VSCode | The extension API exposes active-text-editor changes, window state, document changes, and saves. | Validate that reported editor identity corresponds to the selected document in each supported layout. The revised rule does not require document-pane keyboard focus. VSCode document timing is outside the MVP scope after the author's Zed-only decision. |
| Zed | Its public extension interface supports language-server integrations and other extension features. WakaTime's Zed integration demonstrates document-open, edit, and save activity through a language-server approach. | These sources do not establish a public passive selected-document feed. An open-file event alone cannot distinguish the selected tab from other open/restored tabs. |
| Orca | The current host API documents workspace context, agent status/session metadata, and an explicit-save hook containing the file path and text. | Workspace context is not document focus; explicit-save coverage excludes autosave. The inspected event list does not expose a general focused-document event. Orca document timing is outside the MVP scope after the author's Zed-only decision. |
| Codex/Claude | Native hooks and retained session readers were researched separately. | Their coverage must be checked for each actual client route. An editor hosting an agent does not automatically expose that agent's prompt and response bodies. |
| Firefox | Foreground semantic YAML capture is already selected. | Browser observation does not establish editor document focus or replace agent session capture. |

VSCode's relevant events include `window.onDidChangeActiveTextEditor`, `window.onDidChangeWindowState`, `workspace.onDidChangeTextDocument`, and `workspace.onDidSaveTextDocument`. A document-change notification can also reflect a dirty-state change, so adapters must inspect the event rather than assume a text revision. These APIs support a candidate adapter; they do not prove attention or comprehension. [VSCode API reference](https://code.visualstudio.com/api/references/vscode-api).

Zed's published extension guide describes its supported extension features, and its Rust extension trait does not provide the generic document-focus callbacks sought here. Internal editor methods are not equivalent to exported extension methods. [Zed extension guide](https://zed.dev/docs/extensions/developing-extensions), [Zed extension API source](https://github.com/zed-industries/zed/blob/main/crates/extension_api/src/extension_api.rs).

The WakaTime integration provides evidence that a language-server adapter can observe file activity in Zed. Its existing pipeline sends heartbeats to WakaTime; this research does not select that product, install it, or authorize sending tracker data to its service. A tracker-owned local adapter would be a separate design choice and would still need a source for actual document focus. [WakaTime Zed integration source](https://github.com/wakatime/zed-wakatime).

Orca's current host reference provides `workspace.readContext`, `agents.list`, `agent.listSessions`, `workspace.changed`, and `agent.status.changed`. Session listing returns metadata rather than conversation bodies. Its `editor.save.before` hook covers explicit saves, not autosave. Its `agent.prompt.before` hook explicitly excludes prompts submitted by a person; `terminal.send` also excludes direct typing. These hooks cannot alone satisfy user-prompt capture. The documented events lack a generic active-document callback. The reference is from the repository's current branch; the installed build must be checked before selecting any API. [Orca host API reference](https://github.com/stablyai/orca/blob/main/docs/reference/plugin-host-api.md).

## Local inspection boundary

The installed Orca executable was resolved to `~/.local/bin/orca-ide`. Its version-matched CLI guide and command schema were read. The inspected schema documents workspace/terminal operations and file-opening commands, but did not establish a passive focused-document feed. Opening a file through the CLI is a mutation, not evidence of an observed user focus transition.

No editor plugin was installed, no application or agent was launched, no private conversation was queried, and no capture configuration was changed during this research. Public documentation and installed command help do not establish end-to-end capture support.

## Required editor coverage: author selected option 2, timing rule revised

The author initially selected option 2: verified active-document identity and foreground timing in Zed, VSCode, and Orca as an MVP release prerequisite, accepting possible delays. The author then asked to focus on Zed first and later narrowed the release requirement to Zed only. VSCode and Orca document timing is outside the MVP scope; their other available activity signals remain in scope. The [Zed research](./zed-focus-capture.md) develops the Zed integration. Investigation of a stock-Zed external AT-SPI observer was selected; capability support remains unverified.

The coverage choices below were evaluated before the author revised the capture semantics and before the author narrowed document timing to Zed. Their original reading-candidate wording is historical, not the current rule: capture now records raw duration for the selected document in a foreground Zed window, with no minimum reading duration and with activity classification deferred to later analysis. The requirement to validate selected-document identity and timing now applies only to Zed.

| Option | Mechanism | Trade-off | Failure condition |
| --- | --- | --- | --- |
| 1. Ship verified evidence with explicit reading gaps | Use verified source interfaces for each editor. Emit reading candidates only where document-focus evidence has been validated; report unsupported reading coverage elsewhere. File revisions and available project/agent context remain usable. | Allows partial reading coverage in the MVP; workflow findings have less context for Zed/Orca until their focus adapters exist. | Analysis ignores the gaps or treats absence of reading evidence as absence of documentation work. |
| 2. Require document-focus coverage in every named editor before release | Make a validated focus adapter for Zed, VSCode, and Orca a release prerequisite. Prototype missing routes and bring any extra instrumentation or application changes back for an architecture decision. | Can delay the MVP and add maintenance or upstream dependencies. No specific missing-focus mechanism has been selected or proven. | A supported build cannot expose sufficient focus evidence without changes the author is unwilling to maintain. |

An external AT-SPI observer is selected for investigation in stock Zed. Window-title parsing, internal database scraping, application patches, and custom editors are not selected substitutes. The observer must validate selected-document file identity and foreground-window timing. A file-open event alone is insufficient; document-pane keyboard focus is not required by the revised capture rule.

## Validation needed before claiming support

For each supported build, exercise document switches, two visible documents, terminal/sidebar focus, preview tabs, saves/autosave, lock/idle/suspend, and adapter interruption. Check that recorded paths resolve within the permitted project boundary before retaining file identity/activity metadata. Full file bodies and revision histories are not captured by the file observer; semantic summaries use other retained workflow evidence. For agent sessions, test prompt/response capture through each actual launch route and deduplicate native history against live events. Keep source timestamps, import provenance, and unavailable coverage visible.

See the [MVP design](../../specs/002-workflow-tracker-mvp.md), [agent/Git research](./agent-and-git-activity.md), and [Firefox research](./browser-state-feega.md).
