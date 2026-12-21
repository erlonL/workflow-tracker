# Browser State Capture: Feega Research

- **Author:** erlonL, with Codex
- **Date:** 2026-12-07
- **Status:** Research for the Workflow Tracker design; Firefox, semantic state, native messaging, a bridge-to-collector Unix domain socket, and automatic local development-app discovery selected by the author.
- **Related design:** [MVP design](../../specs/002-workflow-tracker-mvp.md)

## Research Question

Which parts of Feega's browser inspection approach can help a local extension record development activity as YAML, without capturing unrelated tabs or turning the tracker into a visual editor?

## What the Available Evidence Establishes

Feega is a visual editor for a running application. Its documented flow connects selecting an element to a source change. It is available through an editor extension, a browser-based launcher, and a desktop application. This establishes a useful reference for connecting UI interactions to development context, rather than evidence of an existing workflow recorder. [Project overview](https://github.com/andreabuttarelli/feega)

The inspection guide describes separate navigation and design modes, element selection, and revealing the selected element's source in an editor. Its agent-context export contains source location, selector, component, page, viewport width, breakpoint, theme, and state. This is useful evidence for a record that combines an interaction target with its surrounding UI and source context. It does not establish that an ordinary click can always be mapped to a source line. [Inspection guide](https://raw.githubusercontent.com/andreabuttarelli/feega/main/inspect/README.md)

The build configuration points to a source-map package, builds browser capture code, and copies a set of bridge files into the launcher. The bridge-file list includes runtime, tracking, focus, capture, and snapshot-related modules. This supports the existence of distinct browser-side responsibilities; filenames alone do not establish their behavior or data contracts. [Build configuration](https://raw.githubusercontent.com/andreabuttarelli/feega/main/inspect/build.mjs), [bridge-file list](https://raw.githubusercontent.com/andreabuttarelli/feega/main/inspect/src/host/bridge-files.json)

The extension manifest exposes a development-server command setting and a source-selection synchronization setting. These reinforce that Feega operates with project and editor context. They do not demonstrate a general-purpose browser-extension recorder. [Extension manifest](https://raw.githubusercontent.com/andreabuttarelli/feega/main/inspect/package.json)

## What Was Not Verified

- No fetched material demonstrated YAML snapshot serialization, continuous workflow recording, or a reusable public capture API. This is a limit of the inspected evidence, not a claim that no such code exists.
- The actual bridge, capture, tracking, and source-mapping implementations could not be retrieved. Their event ordering, snapshot format, cross-frame behavior, and overhead remain unverified.
- The docs site was inaccessible through the research tool. Context7 returned an unrelated clinic-management product for “Feega,” so it was not used as a source for Feega.
- The GitHub connector returned an authentication error. Public web reads supplied the files linked above; a shell-network fallback failed DNS resolution. No authenticated project access was needed or obtained.
- Sources were read from a moving `main` branch and public web results, without a pinned commit. No Feega executable was installed or run. Any later code reuse requires a pinned source audit and checking the license for the exact files.

## Implications for Workflow Tracker

The useful idea is an evidence record that links an interaction target to the state around it. The tracker needs to observe ordinary development use without requiring Feega's explicit design-selection mode. Reusing its source-writing pipeline would add a different responsibility from recording workflow evidence.

A browser extension can inspect shared page DOM from a content script, but its isolated execution environment does not automatically expose application JavaScript state. DOM inspection and framework/source inspection therefore require different capabilities. The latter must not be promised merely because a local extension exists. [Chrome content-script documentation](https://developer.chrome.com/docs/extensions/develop/concepts/content-scripts)

The author subsequently selected Firefox as the MVP browser. Chrome references below are retained as research history; Firefox behavior must follow the Mozilla documentation recorded in the Firefox section. The minimum Firefox version and installation package remain unresolved.

## Browser-State Decision

The author selected **semantic state** from the three options below, native messaging for the local connection, and Firefox as the browser. The exact schema and capture timing remain open. No further rejection rationale was supplied for the other state options. An accessibility-oriented DOM summary below means an application-owned representation; it must not be advertised as the browser's exact accessibility tree.

| Option | Mechanism | Trade-off | Conditions under which it fails |
| --- | --- | --- | --- |
| Semantic state | Record a YAML summary of relevant labels, text, controls, and states, together with navigation and click targets. | Smaller records intended for workflow analysis; omits much visual and structural detail. | Important meaning depends on layout, canvas rendering, hidden state, or content that the serializer cannot represent. |
| DOM and layout state | Record selected DOM structure, visible text, element identities, and viewport/layout context, connected to each interaction. | More evidence for UI investigation; larger history and more unstable details to compare. | DOM churn prevents useful comparison, record size becomes excessive, or the chosen visibility rule misrepresents what was available onscreen. |
| Semantic state with optional source context | Keep semantic YAML and enrich local application events with component/source context when a verified integration supplies it. | Closer to Feega's element-to-code context; adds compatibility work and possibly project instrumentation. | A framework is unsupported, the running app lacks source metadata, or source mappings become stale. External development sites still lack that project instrumentation. |

Potential shared fields for evaluation are capture reason, page/document identity, project association evidence, viewport, clicked target, represented content/state, prior-state reference, source capability, and omitted/truncated regions. These are candidates, not an approved schema.

Capture timing also remains open: navigation and clicks provide different evidence from periodic samples or state changes. The design must decide which state is associated with a click and distinguish observations made before and after the resulting page change.

## Applying the Author's Capture Boundary

The author includes all projects under `~/Documents/Code/`, browser use of local development apps, and development-related sites such as GitHub. Unrelated tabs receive only the category `other`.

The following are boundary requirements for the technical design, rather than an approved classification mechanism:

- Decide inclusion before serializing page content. An excluded tab must not yield retained title, URL, text, screenshots, YAML, click targets, or form content.
- Keep an `other` activity interval sufficient to show a context switch without describing the excluded page.
- Establish which local origins belong to development apps in included projects. Port number or `localhost` by itself is insufficient evidence.
- Define approved external development hosts and any path restrictions. A page that merely looks development-related is not an enforceable rule.
- Recheck inclusion on navigation, redirects, and document replacement. A page moving outside the boundary must stop content capture, including queued or delayed work from the old document.
- Define whether background tabs are observed. “All history” is a retention choice, not permission to capture every hidden page.
- Treat embedded frames and unavailable content explicitly; top-level approval must not silently authorize capturing an unrelated embedded page.

Chrome documents host permission checks for programmatic injection and dynamic registration for content scripts. These are candidate enforcement tools, with an additional application-level inclusion check still needed wherever permission scope is broader than the product boundary. [Content-script documentation](https://developer.chrome.com/docs/extensions/develop/concepts/content-scripts), [permissions documentation](https://developer.chrome.com/docs/extensions/develop/concepts/declare-permissions)

## Extension-to-Go Connection Decision

The author selected **native messaging** from the two options below. The original Chrome feasibility research documents a background-context-to-native-host connection and length-prefixed JSON over standard input/output. YAML state could be a payload within a transport envelope; YAML need not be the wire protocol. Chrome-specific host authorization and background behavior must not be copied into the Firefox design; Firefox requirements follow below. [Original Chrome native-messaging reference](https://developer.chrome.com/docs/extensions/develop/concepts/native-messaging)

A loopback HTTP endpoint is another candidate. Chrome documents cross-origin requests from extension contexts with host permissions, while content-script requests remain subject to the page's origin restrictions. In this candidate, the extension background context sends to a fixed local service endpoint; page scripts do not receive credentials or choose arbitrary destinations. This establishes a mechanism to investigate, not tested compatibility with every browser and local-network policy. [Extension network requests](https://developer.chrome.com/docs/extensions/develop/concepts/network-requests)

Native messaging is selected; local HTTP was not selected, and no further rejection rationale was supplied. The author selected best-effort delivery: the collector acknowledges only after SQLite commit; producers keep a bounded in-memory retry buffer and emit explicit gap records on outage. No durable producer event spool is required. Exact framing, acknowledgment messages, and gap schema remain later decisions.

| Option | Proposed mechanism | Trade-off | Conditions under which it fails |
| --- | --- | --- | --- |
| Native messaging | The extension background context connects to a browser-launched Go bridge, which forwards records to the background collector. The bridge-to-collector connection is now selected as a Unix domain socket. | No browser-facing listening network port; installation must register the native host for the selected browser and extension identity. | Missing or stale host registration, a changed extension ID, or a crashed bridge prevents delivery until repaired or reconnected. |
| Local HTTP | The extension background context sends authenticated event batches to a fixed loopback endpoint exposed by the Go service. Credentials stay outside page content. | Ordinary HTTP requests can also serve other local adapters; requires pairing/credential handling, strict request validation, and a listening service. | Service downtime, port conflicts, incompatible browser permissions, or broken pairing prevents delivery; loose authentication or request validation permits unwanted submissions. |

## Firefox Requirements Verified Through Mozilla Documentation

The following requirements were checked through Context7 against MDN WebExtensions documentation on 2026-12-07. They describe platform requirements and do not select a manifest version, minimum browser version, or packaging method. The author subsequently selected a Unix domain socket for bridge-to-collector delivery.

- A native-messaging extension needs the `nativeMessaging` permission and an explicit add-on identity. Its native host manifest authorizes that identity through `allowed_extensions`, rather than Chrome's `allowed_origins`. The add-on ID and host name must remain consistent across installation and development. [Native messaging](https://developer.mozilla.org/en-US/docs/Mozilla/Add-ons/WebExtensions/Native_messaging), [native manifests](https://developer.mozilla.org/en-US/docs/Mozilla/Add-ons/WebExtensions/Native_manifests)
- The host manifest names an executable with an absolute path on Linux and a `stdio` connection. MDN lists `~/.mozilla/native-messaging-hosts/<name>.json` for per-user native-host registration. The native application and its manifest require a separate installation step; the browser does not install or manage them. The actual Firefox package must be tested before promising that this standard path alone is sufficient. [Native manifests](https://developer.mozilla.org/en-US/docs/Mozilla/Add-ons/WebExtensions/Native_manifests)
- Messages use UTF-8 JSON with a native-endian unsigned 32-bit byte-length prefix. MDN documents a 1 MB limit for a message sent from the native application to Firefox. YAML snapshots can remain payloads within JSON envelopes; application-level size limits and batching remain to be decided. Diagnostic output must not corrupt the framed standard-output stream. [Native messaging](https://developer.mozilla.org/en-US/docs/Mozilla/Add-ons/WebExtensions/Native_messaging)
- Firefox uses background scripts/pages rather than Chrome's extension service workers. In Manifest V3, Firefox background pages are non-persistent, so capture and delivery cannot depend solely on in-memory state. Manifest V2 also permits background pages; the manifest version is still an author decision. [Background manifest key](https://developer.mozilla.org/en-US/docs/Mozilla/Add-ons/WebExtensions/manifest.json/background), [background scripts](https://developer.mozilla.org/en-US/docs/Mozilla/Add-ons/WebExtensions/Background_scripts)

The Context7 lookup did not establish Snap/Flatpak-specific native-host behavior. The package type, native-host launch permissions, extension signing/distribution, restart recovery, and actual message limits must be verified with the selected Firefox installation. No local Firefox installation was inspected or changed.

## Bridge-to-Collector Decision

The author selected a **Unix domain socket** from the three options below. The selected path is Firefox content capture to the extension background context, native messaging to the Go bridge, a per-user Unix domain socket to the background collector, and local SQLite persistence. Session D-Bus and a file inbox were not selected as the primary bridge transport; no further rejection rationale was supplied. The later delivery decision allows only a bounded in-memory retry buffer; no durable producer spool is selected. A transport selection does not by itself establish durable delivery. The selected contract is best-effort with post-commit acknowledgments and explicit gaps; exact framing, retry identity, capacity, and recovery behavior remain to be specified.

| Option | Proposed mechanism | Trade-off | Conditions under which it fails |
| --- | --- | --- | --- |
| Unix domain socket | The Go bridge exchanges framed records and acknowledgments with the collector through a per-user local socket. | Direct delivery without a TCP port; requires a socket protocol, reconnect handling, and an agreed outage queue. | Collector downtime or an inaccessible socket interrupts delivery; retries without stable identities can duplicate events. |
| Session D-Bus | The bridge submits batches through a named service on the user's session bus. | Could share a desktop-oriented interface with a GNOME integration if both used D-Bus; adds a bus contract and Go D-Bus dependency. The GNOME extension later selected the Unix socket instead. | An unavailable session bus, lost service ownership, or an incompatible interface interrupts delivery. Bus delivery alone is not persistence. |
| Durable file inbox | The bridge writes completed event batches into a per-user inbox for the collector to import and acknowledge. | Can decouple production from collector availability; adds file lifecycle, import/deduplication, and disk-capacity handling. | Disk exhaustion, partial writes, or incorrect completion/import bookkeeping can lose records or import them twice. |

## Development-Tab Inclusion Decision

The author selected **automatic local discovery** from the options below, with an explicit allowlist for external development sites including GitHub. Local origins must map to development apps in projects under `~/Documents/Code/`. Excluded or uncertain tabs remain content-free `other` activity. Explicit per-project origin configuration was not selected as the primary mechanism; no further rejection rationale was supplied.

| Option | Mechanism | Trade-offs | Conditions under which it fails |
| --- | --- | --- | --- |
| Explicit project origins | Configuration maps approved local app origins to included projects. An explicit external development-site allowlist includes GitHub and any later selected sites. | Inspectable origin-to-project mapping without process/port discovery; changing dev-server addresses requires updating configuration. | Stale origin entries miss moved servers or associate a reused port with the wrong app unless the design validates current ownership. |
| Automatic local discovery | The collector discovers running development processes for included projects and associates their listening origins with project identities. External development sites still use an explicit allowlist. | Less manual maintenance as projects or ports change; adds process ancestry, port ownership, and lifecycle reconciliation. | Containers, proxies, wrappers, process exits, or insufficient observation permissions prevent a reliable mapping. An uncertain mapping must not authorize page-content capture. |

Choosing automatic discovery does not prove that every localhost application is development-related. Choosing explicit configuration does not make stale mappings trustworthy. Both need navigation-time inclusion checks and a defined response to ambiguous or expired project mappings. No actual processes, listening ports, or browser tabs were inspected for these options.

## Foreground Snapshot Trigger Decision

The author selected **navigation and interaction snapshots**: navigation, tab activation, and clicks trigger semantic YAML snapshots for eligible foreground tabs. Scrolling, asynchronous page changes alone, and periodic sampling are not independent triggers. The other policies below were not selected; no further rejection rationale was supplied. The author subsequently selected foreground-only capture, excluding background-page content and activity. A click observation and a later resulting page state are distinct evidence; neither proves what the user read.

| Option | Mechanism | Trade-offs | Conditions under which it fails |
| --- | --- | --- | --- |
| Navigation and interaction snapshots | Capture on navigation, activation of an eligible foreground tab, and clicks, linking targets to available page state. | Fewer trigger types and snapshots; does not track every content change while a tab stays open. | Scrolling reveals new content or asynchronous page updates change meaning without navigation or a click. |
| Interactions plus visible changes | Include navigation, activation, clicks, settled scrolling, and meaningful changes to visible semantic content, with debounce/coalescing rules. | More context about what was available during actual browser use; requires visibility and change filtering. | Dynamic pages generate excessive updates, coalescing misses short-lived states, or the visibility approximation includes content the user could not see. |
| Visible changes plus periodic samples | Include the previous triggers and periodic snapshots while the eligible tab is foreground. | Adds regular observations during long dwell periods; increases repeated capture and retained volume. | Sampling still misses short-lived states, redundant samples dominate history, or samples are mistaken for proof of attention. |

Minimum intervals, final-state ordering, maximum pending work, and snapshot-size handling depend on the selected policy and require explicit definitions before implementation.

## Background-Tab Capture Decision

The author selected **foreground only** from the options below. Background metadata and background YAML snapshots were not selected; no further rejection rationale was supplied. Keep only transient bookkeeping needed to recognize later foreground eligibility. The external-site allowlist, local project-origin verification, and content-free handling of excluded `other` tabs remain in force.

| Option | Mechanism | Trade-offs | Conditions under which it fails |
| --- | --- | --- | --- |
| Foreground only | Capture eligible browser-page activity only while its tab is in a focused browser window. Keep only the bookkeeping needed to recognize later foreground activity. | Keeps page history tied to foreground use; omits background page loading and agent-opened tabs until foregrounded. | Work that happens entirely in background tabs is absent from browser history, even if it matters to the development process. |
| Background metadata only | Add navigation/open/close metadata for eligible background tabs, without serializing their page content or YAML. | Shows background browser activity while avoiding hidden page snapshots; requires strict classification before metadata persistence. | Metadata is mistaken for a visited/read page or cannot explain an important hidden-page result. |
| Background navigation snapshots | Also capture YAML after eligible background-page navigation, marked explicitly as background rather than viewed. No periodic or arbitrary page-change trigger is introduced. | Preserves context for agent-opened or background-loaded pages; increases retained volume and includes content the user did not view. | Hidden documents render differently, snapshots misrepresent available UI, or analysis incorrectly treats background content as evidence of user attention. |

The selected design must recheck the current origin, project mapping, window focus, and tab identity when a tab becomes foreground. It must not import a background navigation/content history at that point. The foreground snapshot represents the page observed then, not what happened while it was hidden.

## Firefox Navigation and Focus Evidence

MDN documents tab activation separately from browser-window focus. A tab can be active in an unfocused window; tab activation alone is insufficient evidence for foreground use. The activation event can also arrive before a URL is available, which requires rechecking rather than capturing a page under stale identity. [Tab activation](https://developer.mozilla.org/en-US/docs/Mozilla/Add-ons/WebExtensions/API/tabs/onActivated), [window focus](https://developer.mozilla.org/en-US/docs/Mozilla/Add-ons/WebExtensions/API/windows/onFocusChanged)

MDN provides navigation-commit, history-state update, and fragment-update events. They are candidate inputs for distinguishing document navigation from single-page route changes. A committed navigation is not a claim that a final rendered snapshot is ready. Fields and behavior must be verified for the selected Firefox version before relying on them; a cross-browser reference page is not proof that every listed field is available in Firefox. [Committed navigation](https://developer.mozilla.org/en-US/docs/Mozilla/Add-ons/WebExtensions/API/webNavigation/onCommitted), [history-state updates](https://developer.mozilla.org/en-US/docs/Mozilla/Add-ons/WebExtensions/API/webNavigation/onHistoryStateUpdated), [fragment updates](https://developer.mozilla.org/en-US/docs/Mozilla/Add-ons/WebExtensions/API/webNavigation/onReferenceFragmentUpdated)

## Validation Needed Before an Implementation Plan

Use controlled local pages and development accounts to establish actual capture behavior. The validation cases must include navigation, ordinary clicks, single-page route changes, DOM changes, large pages, browser/service restart, and multiple local projects using changing ports.

Boundary tests must place recognizable test content in excluded tabs and frames and confirm that it never reaches outgoing messages, queued records, SQLite, or analysis input. They must also cover an included page navigating to an excluded page while capture work is pending.

Source-context experiments must verify the selected framework and versions and retain an unknown mapping when evidence is unavailable. A missing mapping is preferable to assigning the wrong project or file.

Compare the browser-state options on retained bytes, analysis usefulness, runtime overhead, and the ability to explain representative workflows. Full MVP retention makes size and duplicate suppression material design concerns. No data-size estimate or performance result is claimed by this research.
