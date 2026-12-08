# Workflow Tracker

- **Author:** erlonL
- **Status:** Draft — Overview & Goals, high-level Technical Plan, and Alternatives Considered approved; Detailed Implementation decisions in progress
- **Date:** 2026-12-07
- **Input:** User notes and scope confirmation in this conversation; existing project decision and research linked below.

## Overview

Workflow Tracker is a personal application for understanding how development work happens across the desktop, browser, coding agents, editors, repositories, and documentation. It will retain workflow evidence so an agent can analyze recurring patterns and suggest ways to reduce repeated manual work while keeping projects aligned with the user's intended direction.

The first release includes browser usage and browser states represented in YAML. Browser capture is part of the MVP alongside Git/GitHub, Codex/Claude, Zed/Orca/VSCode, project documentation, and Obsidian. Capture covers all projects under `~/Documents/Code/`. The author reconfirmed Codex/Claude, Zed/VSCode/Orca, and Firefox as the required toolset. The supported versions and client routes within these families still need to be verified; Obsidian remains in the previously agreed scope.

The author has selected Go for the background service, a local Firefox extension for browser integration, local SQLite storage, semantic YAML for browser state, and native messaging for the extension's local connection. The existing GNOME capture extension also hosts a RunCat-like indicator in the top panel, with continuous animation while capture is healthy and a distinct interruption warning. The Go native-messaging bridge forwards events to the background collector through a Unix domain socket. Workflow analysis runs through installed Codex/Claude CLIs in separate non-interactive analysis jobs. Analysis runs daily and on request. Results are reviewed as Markdown reports and generated artifact drafts opened in an editor or Obsidian. The agent queries retained history through read-only MCP tools provided by the tracker. The agent discovers workflow groups from queried history, links their observed occurrences, and revisits previous group assignments. The daily clock time, initial runtime/provider configuration, report location, and remaining controls remain undecided.

The intended improvement loop is: observe work, connect observations to project context and stated intent, find repeated effort, propose a reusable skill or workflow, and assess whether an adopted change helps. The long-term outcome is that projects can make progress with less manual prompting and supervision.

## The Problem

Development context is spread across tools. A browser search may explain a design change, a note may explain a prompt, and a review comment may explain a revised implementation. Git history alone cannot reconstruct this process. Desktop focus alone cannot explain which project a background agent is changing.

Repeated work is also difficult to recognize across sessions: finding the same reference, explaining the same project rules, recreating agent instructions, manually handing work between tools, or repeating a review and correction cycle. Without retained evidence, an improvement agent must depend on incomplete recollection or generic advice.

Collecting more activity does not solve this by itself. A focused window does not establish attention; a visible page does not establish that the user read it; a document change does not establish its purpose. Concurrent projects and agents make associations uncertain. The tracker must preserve the distinction between what a source reports, what the user explains, and what analysis infers.

Automation can also reproduce an inefficient habit or accelerate work in the wrong direction. A proposed improvement must therefore explain the repeated effort it addresses, the evidence behind it, the intended project outcome, and how the user can judge whether it helped.

## Goals

### 1. Capture the MVP workflow across tools

The MVP must cover the following sources. Inclusion here establishes product scope; it does not promise every version, client, or event type before compatibility has been verified.

| Source | Workflow evidence needed |
| --- | --- |
| GNOME/Ubuntu desktop | Application/window presence and focus observations that provide desktop context. |
| Browser | Navigation, clicked targets, and semantic YAML describing relevant text, labels, controls, and states for local development applications and development-related sites such as GitHub. Other tabs are annotated only as `other`, without content capture. Capture is foreground-only, triggered by navigation, tab activation, and clicks. Detailed site rules remain to be defined. |
| Git and GitHub | High-level commits, pushes, GitHub Actions, and milestone progress, with attempts distinguished from confirmed outcomes. The precise event set and collection method remain to be defined. |
| Codex and Claude | User prompts, agent responses, and available project/session context. Capture emphasizes these high-level interactions rather than an exhaustive stream of intermediate tool execution. The included clients remain to be defined. |
| Zed, Orca, and VSCode | Editor/workspace context needed to connect editing activity to the relevant project and surrounding workflow. The observable detail for each editor remains to be verified. |
| Project files, documentation, and Obsidian | New files and documentation updates, including changes in `docs/`, `specs/`, `references/`, and `design/`. Retain high-level file activity: paths, change types, and evidence-linked summaries. Full saved-file bodies, diffs, revision chains, and unsaved buffers are outside this file-capture scope. Record active-document duration; defer reading and other activity classifications to later analysis. Obsidian remains in scope; vault locations must be reconciled with the project-root boundary. |

The system must expose missing coverage rather than present an incomplete timeline as complete. Record raw duration for the selected in-scope document while its editor window is foreground. Other open tabs do not accumulate time. Capture does not classify an interval as reading, editing, or productive work and applies no minimum reading duration; analysis can interpret the evidence later. Desktop application focus alone cannot identify the selected document.

For excluded browser tabs, `other` means an activity category, not a retained copy of the title, URL, page text, YAML, screenshots, or clicked targets. Classification must happen before content capture. Exact rules for approved development sites and local applications remain a technical-design decision; a localhost address alone does not establish that a page belongs to an included project.

### 2. Preserve evidence for later grouping and analysis

Retain all captured, in-scope history locally in SQLite for the MVP, without automatic age-based expiry. Preserve source identity, available timing, project context, and the distinction between captured facts and inferred relationships. Full retention applies to observations that pass the capture boundary; excluded tab content must never enter history.

Clustering means grouping similar workflows for later analysis. It does not introduce a compute-cluster requirement. Agent-discovered workflow groups are selected. Group proposals and occurrence evidence are produced during analysis and validated and stored by the application; the agent does not rewrite source observations. Installed Codex/Claude CLIs are selected for analysis execution; the initial runtime/provider configuration is still open. Retaining all history does not imply capturing every low-level event: source collection remains focused on the high-level MVP activity listed above.

### 3. Connect activity to project direction and intent

Relate activity to projects and to available goal references, specifications, decisions, documentation activity, and user explanations. Retain high-level file activity and connect it with captured prompts, agent responses, commits, and project outcomes. The file observer does not retain full document/code bodies or edit histories. Explanations of intent rely on available explicit statements or remain labeled inferences.

Treat “why” as explicit when supported by a user statement or recorded rationale. Otherwise present the explanation as an inference with its supporting evidence and uncertainty. Do not invent an explanation when the available sources cannot establish one.

### 4. Produce specific automation opportunities

Analysis should identify repeated prompting, repeated research, manual handoffs, recurring corrections, and other repeated effort that could become reusable skills, workflows, or changes to the development process. Reports provide a project-level account of what was attempted, reported, verified, and completed. The author's workflow is expressed through direction, delegation, decisions, and review; agent-generated low-level edits are not treated as the author's manual activity.

Each proposed improvement should point to the observations that motivated it, explain the expected benefit and likely failure conditions, and describe how to assess an adopted change. The MVP generates reviewable skills and workflows as concrete artifacts. It does not automatically install them, change projects, or execute their proposed actions.

One author-provided example is replacing repeated direct agent prompts with a GitHub issue workflow in which parallel agents investigate assigned work and return a response. This is a candidate recommendation to evaluate against captured evidence, not a rule that issue-based work is always better. Coordination overhead, conflicting changes, and unnecessary task splitting can make it worse for small or tightly coupled work. The tracker may generate this workflow for review; it does not itself create issues or launch agents in the MVP.

### 5. Evaluate reduced effort without losing direction

Treat “10x developer” as an aspiration rather than a promised multiplier. The author's selected outcome indicators are more commits and milestones achieved. Show those indicators per project and comparison period, alongside the manual prompting and intervention needed to produce that progress.

Baseline periods, comparison methods, and the definition of an achieved milestone must be chosen before claiming measured gains. Commit counts are sensitive to commit splitting, amendment, and squash practices; additional commits alone cannot establish improvement. Milestone evidence and whether work meets the project's acceptance criteria are needed to interpret the count. Keep rework and deviation from project goals visible so an increase in activity does not conceal a worse outcome.

## Non-Goals

These MVP boundaries were approved with Overview & Goals.

- Prove a person's attention, comprehension, motivation, or productivity from activity records alone.
- Guarantee a tenfold improvement or claim that observed correlations establish the cause of an outcome.
- Capture every application, browser, editor version, remote agent environment, or desktop platform in the first release. The accepted initial desktop target is GNOME/Ubuntu.
- Build a general employee-monitoring or team-ranking product; the stated use is improving the user's own development workflow.
- Rebuild an editor, browser, coding agent, Git host, or note application. The tracker connects evidence from the tools used for development.
- Capture the content of browser tabs outside the approved development scope; these are represented only as `other`.
- Automatically install or execute generated skills/workflows, create issues, or dispatch agents as part of the MVP.
- Require remote storage or a compute cluster to group similar workflows.

Browser/YAML capture, documentation/Obsidian activity, and analysis for automation opportunities are explicitly within MVP scope.

## Open Questions

These unresolved decisions remain for later discussion. User-selected decisions are recorded separately below.

- **Browser capture:** Firefox, semantic YAML, and foreground snapshots on navigation, tab activation, and clicks are selected. Which schema, visibility rules, and size limits are required? Which minimum Firefox version, manifest version, installation package, and distribution method should be supported? Full DOM/layout recording and component/source enrichment are not selected for the MVP. See the [browser research](./docs/research/browser-state-feega.md).
- **Development-site rules:** Automatic discovery of running development applications is selected, with origins linked to projects under `~/Documents/Code/`. External development sites use an explicit allowlist including GitHub. Uncertain or excluded tabs remain `other` without content capture. Define discovery capabilities, mapping expiry, container/proxy behavior, additional external sites, and redirect/frame rules. Background-page content and activity are not captured before the tab becomes foreground. See the [inclusion decision](./docs/research/browser-state-feega.md#development-tab-inclusion-decision).
- **Browser snapshot contract:** For eligible foreground tabs, navigation, tab activation, and clicks trigger snapshots. Scrolling, page changes alone, and periodic sampling are not snapshot triggers. Capture ordering, settling/debounce, visibility, and size limits remain to be defined. Background tabs are not captured until they become foreground.
- **Content handling:** Which sensitive fields within approved pages and project files are excluded? Which retained content may an analysis agent access, and where does that analysis run?
- **Project roots and Obsidian:** How are symlinks, linked worktrees outside the root, nested repositories, and Obsidian vaults outside `~/Documents/Code/` handled?
- **Git collection contract:** Combined Trace2 command tracing, composed repository hooks, and repository reconciliation are selected. Define configuration scope, exact hooks, coexistence, correlation/deduplication, argument handling, and outage recovery. See the [Git capture decision](./docs/research/agent-and-git-activity.md#mvp-git-capture-decision).
- **GitHub polling contract:** Read-only API polling is selected. Define authentication, repository selection, resources/fields, poll cadence, conditional requests, pagination, rate-limit backoff, recovery watermarks, and milestone meaning. Missed periods and unknown intermediate states remain explicit; no webhook receiver or relay is required for this integration.
- **Agent capture contract:** Live hooks plus read-only stored-history reconciliation are selected. Define supported Codex/Claude surfaces, hook coexistence/scope, history-reader implementations and dependencies, import start point, available fields, and native-identity reconciliation. Unrecoverable records remain explicit gaps.
- **Integration coverage:** Codex/Claude, Zed/VSCode/Orca, and Firefox are required. Verified active-document identity and foreground timing in Zed are required before MVP release. VSCode and Orca document timing is outside the MVP scope; their available activity signals may still be captured. Stock Zed will be investigated through native libatspi and a Go/C binding inside the Go service process, external to Zed itself. Which supported versions, event/identity contracts, and remaining client routes can meet the remaining requirements? Which GitHub Actions and milestone events must be retained?
- **Document timing and writing:** Raw timing for the selected document in foreground Zed is selected, with classification deferred to analysis and no minimum reading duration. Separate time-since-input observations are selected without trimming document time or classifying activity. Measure inactivity only on selected-document, foreground-window, and supported lifecycle events, plus source-connection reconciliation. No periodic sampling or idle/resume watches are selected. Define the source, availability, and timing, plus lock/suspend, split-editor, interruption, and edit-attribution contracts. High-level file activity is selected; define path/change metadata, event coalescing, summary provenance, correlation, and recovery. No file-body snapshot/delta representation is required.
- **Project intent:** Which artifacts express the intended direction, and how can the user correct inferred associations or explanations?
- **Evaluation:** What counts as an achieved milestone: a GitHub milestone, a specification checkpoint, or a user-defined outcome? Which periods and baseline workflows should be compared?
- **Remaining architecture:** Native messaging is selected for the browser-to-Go bridge, a Unix domain socket for bridge-to-collector delivery, and installed coding-agent CLIs for analysis execution. The GNOME extension uses the same per-user socket for observations and health. Markdown reports are selected for result review. Agent-discovered workflow groups are selected. Which SQLite driver, editor/agent adapters, and report/control conventions should be used? The delivery contract is best-effort with post-commit acknowledgments and explicit gaps; socket framing, acknowledgment messages, retry identity, gap schema, and watermark handling still require definition.
- **Capture indicator:** The existing GNOME capture extension will render the indicator in the top panel. Continuous animation while capture is healthy is selected, with a distinct interruption warning. Animation represents health, not event frequency; reading without new events must not look like an interruption. The extension receives health updates over the same per-user Unix socket used for its observations; a dropped connection is an interruption. Exact appearance, panel position, health fields, freshness rules, reconnect behavior, and partial-source-failure presentation remain to be defined. Disabling the extension removes both GNOME capture and the indicator; a separate tray component was not selected.
- **Markdown review:** Markdown reports opened in an editor or Obsidian are selected. Where should reports, source evidence, and generated artifact drafts live, and how should user feedback and manual job requests be recorded? See the [review-interface decision](./docs/research/analysis-execution.md#result-review-decision).
- **History-query contract:** Read-only MCP tools are selected. Tool operations, the MCP server implementation/transport, job cutoff, pagination, response-size limits, query budgets, and actual runtime isolation remain to be specified. Queries must return stable evidence references; an unavailable query must be reported rather than treated as empty history.
- **Workflow-group contract:** Agent-discovered groups are selected. Define group identity, linked occurrence evidence, handling of parallel work, revision/merge/split rules, and the evidence needed before calling a workflow recurring. See the [grouping decision](./docs/research/analysis-execution.md#workflow-grouping-decision).
- **Analysis configuration:** Installed Codex/Claude CLIs are selected. Which initial runtime, evidence-selection/access boundary, job limits, and output validation contract should be used? The application will collect structured results and save generated content for review. See the [analysis execution research](./docs/research/analysis-execution.md).
- **Analysis scheduling:** Daily analysis plus on-demand runs is selected. The daily clock time, timezone, downtime/catch-up behavior, overlapping-run handling, and eligibility of already-analyzed or empty periods remain to be defined.
- **Operating constraints:** Which Ubuntu/GNOME versions and resource budget must the design meet? How should full-retention collection report and handle a full disk without silently losing history or blocking development tools?

## Author-Selected Decisions

These choices came directly from the author. Overview & Goals and the high-level Technical Plan are approved. The unresolved contracts remain open before detailed implementation planning.

| Decision | Selected requirement |
| --- | --- |
| Background service | Go. |
| Browser integration | Local Firefox extension. |
| Browser state | Semantic YAML: relevant text, labels, controls, states, and clicked targets. No full DOM/layout recording or source-mapping integration in the MVP. |
| Foreground browser snapshots | Navigation, tab activation, and clicks. No standalone scroll/change triggers or periodic sampling. |
| Background browser tabs | No activity/content capture until foregrounded; only transient bookkeeping required to recognize foreground eligibility. |
| Browser connection | Native messaging to a browser-launched Go bridge, then a per-user Unix domain socket to the background collector. |
| Visible capture status | Inside the existing GNOME capture extension, in the top panel: continuous animation while capture is healthy and a distinct interruption warning. Exact panel position, health rules, and visual assets remain open. |
| Storage | SQLite locally. |
| Delivery contract | Best-effort live delivery from external sources. The collector acknowledges only after SQLite commit; producers keep a bounded in-memory retry buffer and only a small last-acknowledged watermark. An outage produces an explicit tracking gap. No durable producer event spool. |
| GNOME connection | Per-user Unix domain socket shared with the event intake path. The extension sends window/focus observations and receives health updates on the same persistent connection. No D-Bus or HTTP interface for this path. Exact framing, handshake, and health fields remain open. |
| Local Git collection | Trace2 command tracing, composed repository hooks, and repository/worktree reconciliation. Correlation and configuration details remain open. |
| GitHub collection | Read-only API polling for selected repository activity; authentication, cadence, fields, and recovery rules remain open. |
| Agent capture | Live lifecycle/prompt/final-response hooks plus read-only stored-history reconciliation for supported Codex/Claude clients. Exact clients, readers, and configuration remain open. |
| Analysis runtime | Installed Codex/Claude CLIs, invoked as separate non-interactive analysis jobs. Initial runtime/provider configuration remains open. |
| Analysis evidence access | Read-only MCP tools let the agent query retained history and cite returned evidence IDs. Exact tools and server implementation remain open. |
| Analysis timing | Daily automatic analysis plus on-demand runs. Exact schedule and recovery behavior remain open. |
| Result review | Markdown reports, evidence references, and generated skill/workflow drafts opened in an editor or Obsidian. No browser dashboard or dedicated desktop review window in the MVP. |
| Project boundary | All projects under `~/Documents/Code/`. |
| Browser boundary | Automatically discover local development apps belonging to projects under `~/Documents/Code/`; external development sites use an explicit allowlist including GitHub. Uncertain or excluded tabs remain `other` without content capture. |
| Clustering | Agent-discovered groups of similar workflows, with linked occurrence evidence and revisions over time. The application stores validated group outputs separately from source observations. |
| Capture detail | High-level commits, pushes, Actions, prompts, responses, new files, and documentation changes. |
| Required toolset | Codex/Claude, Zed/VSCode/Orca, and Firefox; supported versions/client routes remain to be verified. Obsidian remains in scope. Document timing is required only for Zed. |
| Zed integration route | Native libatspi through a Go/C binding inside the Go service, external to stock Zed, combined with GNOME window focus. No separate observer helper or observer-to-collector IPC. Native dependencies and lifecycle work are accepted; Zed capability validation remains required. |
| File capture granularity | High-level file activity: paths, change types, and summaries linked to evidence. No full saved-file bodies, file diffs, revision chains, or unsaved buffers. Most low-level code edits are agent work; reports focus on the user’s direction, delegation, decisions, and review alongside project progress. |
| Inactivity context | Retain observed time since last input separately from document timing, without changing the timer or classifying the user as away. No key contents or pointer coordinates for this signal. Read only on document/window and supported lifecycle events, plus source-connection reconciliation. No periodic sampling or idle/resume watches. Source compatibility and timing contract remain open. |
| Active-document timing | Record duration for the selected document while its editor window is foreground; exclude other open tabs. No minimum reading duration or capture-time reading classification. Verified identity/timing support is required for Zed before release. VSCode and Orca document timing is outside the MVP scope. |
| Improvement output | Suggestions and reviewable skills/workflows. |
| Outcome indicators | More commits and milestones achieved. |
| Retention | All captured, in-scope history for the MVP; no age-based expiry. |

## Critical User Journeys

### CUJ 1: Work across a project and its tools

- **Given:** Collection is enabled for projects under `~/Documents/Code/`, and the relevant source adapters are available.
- **When:** The user prompts an agent, creates files, updates documentation, commits, pushes, and checks development progress.
- **Then:** Retained observations can be queried with their source and available project/worktree/session context. Command attempts, confirmed outcomes, inferred associations, and missing coverage remain distinguishable. Parallel agents do not become evidence that the user was attending to those projects.

### CUJ 2: Use a local development application in Firefox

- **Given:** A running development application has a verified origin-to-project association and its Firefox tab is foreground.
- **When:** The user activates the tab, navigates, or clicks a control.
- **Then:** The extension records the supported interaction and semantic YAML state with capture timing and page identity. The collector retains the record through the selected native-messaging and Unix-socket path. Scrolling and asynchronous content changes alone do not create snapshots.

### CUJ 3: Switch to an excluded or background page

- **Given:** Firefox capture is running.
- **When:** The user focuses an excluded page, or an eligible development tab becomes background.
- **Then:** The excluded foreground activity is represented as `other` without its title, URL, content, or clicked targets. Background activity/content is not captured. Bringing a tab forward causes current eligibility to be checked; it does not import the tab's hidden history.

### CUJ 4: View or revise a document

- **Given:** An editor integration identifies the selected document and it is within the agreed capture boundary.
- **When:** The editor window is foreground with that document selected, or a permitted text-file change is observed on disk.
- **Then:** The tracker records raw active-document duration or high-level file activity, including uncommitted file changes. File bodies, diffs, revision chains, and unsaved editor buffers are not retained by file capture. It does not classify the interval as reading or apply a minimum reading duration. Other open tabs do not accumulate time. Verified active-document identity and foreground timing in Zed is a release prerequisite. VSCode and Orca document timing is outside the MVP scope. Runtime capture interruptions remain explicit coverage gaps. Later explanations of what changed or why cite their supporting sources and distinguish claims, confirmed outcomes, and inferences.

### CUJ 5: Receive a daily workflow review

- **Given:** Eligible history exists and the configured analysis CLI is available.
- **When:** The daily analysis policy or an on-demand request starts a job.
- **Then:** A separate analysis run queries history through read-only MCP tools, proposes evidence-linked workflow groups and improvements, and returns draft skill/workflow content. The application validates the result and writes a Markdown review package. No suggested automation is installed or executed.

### CUJ 6: Recognize interrupted capture

- **Given:** The GNOME capture extension and panel indicator are enabled.
- **When:** Capture is healthy, or the collector/source/persistence path becomes unavailable under the eventual health contract.
- **Then:** The panel animates continuously for healthy capture and shows a distinct interruption warning. A quiet interval while reading is not itself a fault. Disabling the GNOME extension removes both its desktop observations and its indicator.

## Technical Plan (Architecture)

### Scope and Decision Boundary

This section connects the author's selected components into one application. It specifies responsibilities and the observable behavior each connection must support. It does not silently choose the remaining adapter mechanisms, event framing, database driver/schema layout, MCP transport/SDK, runtime isolation setup, or configuration values. Those unresolved contracts remain listed above and must be settled before the Detailed Implementation Plan is implementation-ready.

The initial desktop platform is GNOME/Ubuntu. The collector runs in Go and retains captured history locally in SQLite. There is no remote storage or compute-cluster requirement. The analysis CLI can still use a remote model; local capture and storage do not establish where model processing occurs.

### Selected Data Flow

```mermaid
flowchart TD
    subgraph SERVICE[Go service process]
        ZEDOBS[Zed observer: libatspi via Go/C] -->|internal observations| COLLECTOR[Go background collector]
    end
    ZED[Stock Zed accessibility] -->|capability validation pending| ZEDOBS
    GNOME[GNOME capture extension] -->|window/focus observations over Unix socket| COLLECTOR
    DISCOVERY[Local development-app discovery] -->|verified project and origin mappings| FIREFOX[Firefox extension]
    FIREFOX -->|native messaging| BRIDGE[Go native-messaging bridge]
    BRIDGE -->|Unix domain socket| COLLECTOR
    SOURCES[Git / GitHub / agents / editors / documentation adapters] -->|integration contracts pending| COLLECTOR
    COLLECTOR --> HISTORY[(Local SQLite history)]
    HEALTH[Capture health status] -->|health updates; same Unix socket| INDICATOR[Indicator inside GNOME capture extension]
    COLLECTOR --> HEALTH
    SCHEDULE[Daily or on-demand analysis] --> RUNNER[Analysis job runner]
    RUNNER --> AGENT[Installed Codex or Claude CLI]
    AGENT -->|read-only queries| MCP[Tracker MCP interface]
    HISTORY -->|logical read access; implementation pending| MCP
    MCP -->|bounded evidence results| AGENT
    AGENT -->|structured findings and artifact drafts| RESULTS[Result validation and persistence]
    RESULTS --> HISTORY
    RESULTS --> REPORTS[Markdown reports and reviewable skills/workflows]
```

Arrows labeled pending describe required connections, not selected protocols. The MCP-to-history arrow is a logical read boundary; it does not decide whether the MCP process opens SQLite or asks the collector. The browser's native-messaging stream and the agent's MCP connection are separate interfaces.

### Delivery and Gap Contract

External producers use best-effort live delivery to the collector. The collector validates each record, deduplicates by source identity and event ID, writes it to SQLite in a transaction, and acknowledges only after the commit succeeds. A producer keeps a bounded in-memory retry buffer while its process is alive and may persist only a small last-acknowledged watermark. It does not persist event payloads for later replay.

When delivery is interrupted, the producer drops unacknowledged events and emits a `tracking.gap` record on reconnect. The gap identifies the source, the unknown interval, and the reason when known. The collector must not infer activity inside the gap or treat it as evidence that nothing happened. A source that can reconcile native history, such as an agent session reader, may recover stored records separately; recovered records retain their import provenance and do not close the live gap retroactively.

The Firefox extension's non-persistent background page, a short-lived hook process, a GNOME Shell extension reload, and a collector restart can all produce gaps under this contract. The design accepts that loss. Full MVP retention applies to records that reach SQLite; it does not promise recovery of records dropped before delivery. Exact socket framing, acknowledgment messages, retry identity, gap schema, and watermark handling remain implementation decisions.

### Component Responsibilities

| Component | Responsibility | Decision still needed |
| --- | --- | --- |
| Go collector | Receive source observations, check capture boundaries and context, persist history, and expose capture health. | Process lifecycle, intake contracts for adapters that do not use the shared socket, concurrency, and exact gap/watermark handling. |
| Project and origin discovery | Identify included projects and associate running local development apps with their origins. | Discovery algorithm, worktree/symlink/container/proxy handling, permissions, and mapping expiry. |
| GNOME extension | Observe desktop window/focus activity, send observations over the shared Unix socket, and render the selected continuously animated health indicator from socket updates. | Supported Shell versions, observation semantics, socket client/reconnect behavior, health presentation, and visual assets. |
| Firefox extension | Enforce browser inclusion/foreground rules, observe selected interactions, and create semantic YAML. | Manifest/minimum version, exact schema, host permissions, visibility and capture-ordering rules. |
| Go native bridge | Receive Firefox native messages and forward records through the per-user Unix domain socket. | Framing beyond the Firefox platform contract, validation, exact acknowledgment message, bounded in-memory retry, and reconnect/gap behavior. |
| Zed observer | Use native libatspi through a Go/C binding inside the service to investigate selected-document identity and forward source observations internally. | Desktop capability validation, binding/glue implementation, native dependency versions, callback/lifecycle contract, resource bounds, and exact event/identity contracts. |
| Source adapters | Supply high-level Git/GitHub, agent, other-editor, file, and documentation evidence. | Mechanisms, supported clients/versions, event coverage, gap reporting, and reconciliation behavior. |
| SQLite persistence | Retain captured observations, analysis provenance, workflow-group revisions, and review outputs. | Physical schema, driver, transaction policy, indexing, migration, backup, and capacity behavior. |
| Analysis runner | Start daily/on-demand CLI jobs and collect their structured results. | Initial runtime/provider, schedule, limits, access isolation, cancellation, and retry policy. |
| Read-only MCP interface | Let analysis jobs find history, retrieve evidence and project context, and inspect prior workflow findings. | Tool schemas, server implementation/transport, cutoff semantics, pagination, and limits. |
| Result/report handling | Validate evidence references and generated content, retain findings, and emit Markdown review artifacts. | Artifact paths, feedback conventions, format details, and safe publication/overwrite behavior. |

These are logical responsibilities, not a decision to create one process or package for every row.

### Browser Capture Path

The discovery component must establish that a local application belongs to an included project before its origin authorizes content capture. A localhost name or familiar development port alone is insufficient. A process exit, origin change, or ambiguous ownership must invalidate or suspend an unsupported association; the exact expiry/reconciliation policy remains open.

External development sites use an explicit allowlist that includes GitHub. Additional hosts and any path restrictions remain to be selected. The extension checks current page eligibility before extracting content and before forwarding a delayed capture. The collector must also reject records that fall outside the declared boundary. The mechanism for sharing and validating mapping/policy state remains part of the intake contract.

Only foreground browser activity is captured. The active tab in an unfocused browser window is not foreground. When an eligible page becomes foreground, capture represents its current observed state; it must not reconstruct unobserved background activity. Excluded foreground pages yield only `other` activity. Browser titles or URLs from those pages must not leak into retained GNOME/window metadata, diagnostics, pending records, or analysis input.

Navigation, activation, and clicks are snapshot triggers. Navigation includes a document change or supported single-page route transition. A return to an existing eligible tab/window must be reconciled with its current foreground state. The exact event mapping and initial-activation behavior still need definition against the selected Firefox version.

A snapshot describes semantic content such as relevant text, labels, controls, and states. A click record retains its target and observation context where available. A later page state is separate evidence, with its own observation time; it must not be represented as what existed before the click. Capture settling, coalescing, payload size, and unavailable-content behavior remain unresolved. No periodic, scroll-only, or content-change-only snapshot loop is selected. This deliberately leaves gaps in what the browser history can explain between the selected triggers.

Firefox native messaging requires an explicit add-on identity, native-host authorization, and a separately installed host manifest/executable. The selected Linux Firefox package must be validated; generic manifest paths alone do not establish compatibility with every installation. The bridge forwards through the selected local socket. Arrival at the bridge or socket is not proof of SQLite persistence; the collector acknowledges after the database transaction commits. The bridge keeps only a bounded in-memory retry buffer and emits a gap record when delivery is interrupted; it does not persist event payloads for replay. See the [Firefox research](./docs/research/browser-state-feega.md#firefox-requirements-verified-through-mozilla-documentation).

### GNOME Capture and Health Path

The GNOME extension connects to the collector over the same per-user Unix domain socket used by the browser bridge. It sends window/focus observations as records on that connection and receives collector health updates on the same connection. It does not open a D-Bus service interface or an HTTP endpoint for this path.

The extension keeps the connection asynchronous and performs bounded work in GNOME Shell signal handlers. It does not write SQLite or wait for disk inside a Shell callback. The collector validates the record, applies the capture boundary, persists it, and acknowledges after the transaction commits. If the connection drops, the extension reconnects, emits a `tracking.gap` for the unknown interval, and receives the current health state before resuming observation delivery. The indicator treats a missing connection as an interruption, not as a healthy quiet period.

If the extension has no prior acknowledged state, it starts a new source epoch rather than claiming coverage for the time before it started. Re-enabling the extension creates a new epoch; the disabled interval remains a gap. The shared socket does not make GNOME and Firefox records interchangeable: each record retains its source identity and schema version.

The socket is created under the per-user runtime directory with owner-only permissions. The exact frame format, handshake, maximum record size, health fields, freshness thresholds, and reconnect limits remain technical contracts to define in the implementation plan.

### Development and Documentation Evidence

The MVP needs high-level commits, pushes, Actions, user prompts, agent responses, new files, and documentation updates. The existing [agent and Git research](./docs/research/agent-and-git-activity.md) describes source capabilities and limits. The author has now selected Trace2, composed hooks, and repository/worktree reconciliation together for local Git. GitHub activity will use read-only API polling. Agent capture will combine live hooks with read-only stored-history reconciliation; exact readers, supported clients, and compatibility contracts remain unresolved.

Each adapter must declare its available evidence and unsupported coverage. A discovered commit differs from an observed commit operation; a push attempt differs from a confirmed remote update. Imported history retains its provenance and any uncertainty in occurrence time. A tool cannot be described as covered solely because the collector can see its process or window.

The author reconfirmed Codex/Claude, Zed/VSCode/Orca, and Firefox as the required toolset. The [editor integration research](./docs/research/editor-activity.md) distinguishes available source signals from unverified active-document timing coverage. VSCode exposes active-editor events; Zed has demonstrated file activity through language-server integration; Orca exposes workspace/agent context and explicit-save hooks. The author requires verified active-document timing support only in Zed before MVP release, accepting possible delay. VSCode and Orca document timing is outside the MVP scope; their available activity signals may still be captured. Zed is the integration to design and validate. Its [focused-document research](./docs/research/zed-focus-capture.md) records the installed version, internal focus signals, and the selected investigation of a read-only AT-SPI observer for stock Zed using native libatspi through a Go/C binding inside the Go service process. The observer remains external to Zed, with no separate helper process. This route combines selected-document identity with GNOME window focus if the capability test succeeds; document-pane keyboard focus is not required by the revised rule. A session-bus probe from this environment failed with `Operation not permitted` before any editor inspection. Zed support therefore remains unverified; the capability test must run in the desktop session before the integration can satisfy the release requirement. A failed test returns to an author decision rather than introducing window-title guesses or a custom editor build.

The author revised document timing to retain raw active-document intervals and classify activity only in later analysis. The selected document in foreground Zed accumulates time; background/restored tabs do not. There is no 15-second reading threshold. Selecting a terminal or sidebar does not by itself end the interval if the selected document and foreground Zed window remain unchanged. Separate time-since-input observations are selected as analysis context; they do not stop, shorten, or classify the raw document interval. No key contents or pointer coordinates are collected for this signal. The author selected event-driven inactivity capture, without a periodic sampling loop. Inactivity reads occur only on selected-document, foreground-window, and supported lifecycle events, plus source-connection reconciliation. No idle/resume watches are selected. Source availability, lock/suspend boundaries, multi-pane selection, timing precision, and interruption handling still need explicit contracts. File change observation can establish activity at a path; it cannot by itself establish semantic changes, who performed them, or why. Obsidian vault boundaries, including vaults outside the selected code root, remain unresolved.

Project, repository, worktree, and agent-session associations must remain distinguishable. Concurrent sessions can modify projects while the user focuses another application. Temporal proximity alone must not turn background project activity into an assertion of user attention or authorship.

### Zed Observer Inside the Go Service

The Zed accessibility observer runs inside the Go service process. It is external to the stock Zed application, but it is not a separate helper executable. It owns the investigated accessibility source connection and forwards source observations internally to the collector for capture-boundary validation, context association, persistence, and health reporting. No observer-to-collector IPC protocol is required.

This placement reduces deployment components but shares the collector's process failure boundary. Source operations must not block collector ingestion or persistence indefinitely. Native libatspi through a Go/C binding is selected. Resource bounds, operation timeouts, callback/thread ownership, concurrency, and reconnect behavior require an explicit implementation contract; no specific wrapper package or parameter values are selected here.

A missing accessibility source, insufficient document identity, and a lost connection must remain distinguishable from a healthy source with no new events. Interruption produces explicit coverage gaps; reconnection requires current-state reconciliation rather than invented history. A quiet document interval is not itself an observer failure.

The process decision does not prove the source capability. The first validation still has to establish selected-document identity, project-boundary checks, event coverage, and foreground-window correlation in the actual desktop session. It does not require a Zed modification or permit a fallback to unverified file identity. GNOME desktop/inactivity observations and filesystem metadata remain separately sourced evidence.

### Native Accessibility Dependency and Lifecycle

The observer uses GNOME's native libatspi client through a Go/C binding. This reuses its accessibility-object and event-listener abstractions rather than implementing a complete accessibility client directly on D-Bus. Maintenance effort and broad Linux-app compatibility were the author's selection criteria. Both routes still depend on each application exposing the required AT-SPI data; native libatspi does not prove Zed document identity or expand the capture scope.

The implementation needs native build/runtime dependency requirements and a defined binding boundary. The published libatspi metadata identifies `atspi/atspi.h` and the `atspi-2` pkg-config package; no package version, supported distro matrix, or existing Go wrapper is selected yet. See the [verified native API research](./docs/research/zed-focus-capture.md#verified-dependency-surfaces).

The binding must define object ownership, callback-data lifetimes, event-loop/thread ownership, initialization/shutdown, and subscription cleanup. Only approved metadata should cross into collector observations. Callback work must remain bounded and persistence/analysis must not run within native event callbacks. Availability failures and callback/connection interruptions remain explicit source gaps, followed by current-state reconciliation on recovery. Exact timeout, buffering, and recovery policies remain implementation decisions.

This choice adds native code to the collector's existing shared process boundary. It does not add a separate helper process, a Zed patch, periodic inactivity sampling, or file-body capture. The desktop capability test remains a prerequisite to claiming support.

### Active-Document and Inactivity Observations

The selected observation rules are:

- Retain duration for the selected in-scope document while its editor window is foreground. Other open tabs and background windows do not accumulate document time.
- Preserve short and long observed intervals without a reading threshold. Capture does not classify them as reading, editing, being away, or productive work; later analysis can interpret them with evidence references.
- Retain time since last input as a separate point observation only when a selected-document, foreground-window, or supported lifecycle event arrives, or when reconciling a source connection. No periodic inactivity sampler or idle/resume watch is selected.
- Keep each inactivity measurement associated with its actual observation time and source. An unavailable value is unknown, not zero. Do not fill the interval between two measurements with an invented inactivity or input history.
- Retain explicit source gaps. The rule does not authorize timing through an unknown interval after observation fails. Exact interruption, lock/suspend, and restart boundaries still require an implementation contract.

For example, if document A becomes selected in foreground Zed at 09:00 and is replaced by B at 09:10, with uninterrupted source coverage, A has a ten-minute observed active-document interval. Inactivity measurements taken at the two transitions are separate evidence. They do not establish every input or inactivity transition during those ten minutes. A quiet interval generates no additional inactivity observations solely because time passes.

These rules are selected behavior, not completed support. The stock-Zed accessibility route must still demonstrate unambiguous selected-document identity and reliable foreground correlation on a supported desktop build.

### High-Level File and Workflow Evidence

The author selected high-level file activity instead of retaining full saved-file revisions. The file observer retains permitted paths, observed change types, and available project/source/timing context, including uncommitted file activity. Full file bodies, file diffs, baseline/delta/checkpoint chains, and unsaved editor buffers are outside this file-capture scope. The author explained that most low-level code changes are performed by agents and do not need granular reconstruction for the intended workflow view.

Reports explain what was done at the project/workflow level. They connect the user's instructions, delegation, corrections, decisions, and review with agent responses, changed paths, commits, pushes, Actions results, and milestone evidence. For example, supported evidence might yield: “Requested sign-in support; the agent reported implementation; related paths changed; a commit was created; CI passed.” An agent completion claim and a passing CI run are distinct observations; neither alone proves that the feature meets its requirements.

File-change metadata alone supports statements such as “this path changed,” not “authentication was implemented.” Semantic summaries must cite captured prompts/responses, commit descriptions, or other retained evidence, or be labeled as inferences. Activity classification and summaries are derived during later analysis and remain separate from raw observations. A background agent modifying code does not establish that the user was editing or attending to that project.

This is a capture/storage boundary, not only a display preference: full file edits are not archived privately for later agent inspection. The separately selected prompt/response and eligible browser YAML sources remain in scope; this file-observer decision does not add a file-body extraction channel through them. Documentation updates are represented as file activity and linked to available intent/rationale evidence; the tracker cannot promise verbatim reconstruction of a document's history under this scope.

Event coalescing, exact metadata, source correlation, semantic-summary validation, and recovery still need implementation contracts. Missing transient changes and collection outages remain explicit gaps; full retention applies to the high-level observations actually captured, not to an exhaustive history of edits.

### Retained Evidence and Derived Findings

SQLite is the retained local history. The following information must be representable, without selecting tables, IDs, or serialization layouts in this section:

- Source observations with stable references, source/native identity where available, available observation/occurrence timing, and capture/import provenance.
- Project/worktree/session context and the evidence behind an association, including unknown or uncertain associations.
- High-level file activity with paths, change types, available timing/context, and summary evidence links; no full file-body or diff archive. Browser semantic snapshots remain retained under their separate selected content boundary.
- Capture gaps, source capabilities, and incomplete records sufficient to avoid presenting missing history as complete.
- Analysis runs with the runtime/configuration used, queried evidence, outcome, and generated artifact references.
- Workflow groups, linked occurrences, and revisions to group assignments; recommendations with evidence and intended project outcomes.

Full MVP retention means no automatic age-based deletion of captured, in-scope history. It does not make unobserved events recoverable, restore records dropped before delivery, or guarantee operation on a full disk. Capacity handling must preserve truthful health reporting and explicit gaps; its concrete policy is a remaining decision. The query/index strategy must support growing history without placing the whole archive into every analysis request.

### Analysis, Grouping, and Improvement Output

Daily and on-demand jobs invoke installed Codex/Claude CLIs in separate analysis runs. The chosen runtime approach is not a promise of simultaneous dual-agent analysis or automatic fallback between providers. Initial adapter support and runtime/model configuration remain to be selected and verified.

The agent queries history through tracker-provided read-only MCP tools. Required read capabilities include finding observations, retrieving cited evidence, obtaining recorded project-intent context, and inspecting earlier workflow groups and recommendations. Tool names, arguments, transport, pagination, cutoff/snapshot behavior, budgets, and access enforcement remain unresolved. Missing tool results must be surfaced as missing evidence rather than interpreted as an absence of activity.

The agent proposes workflow groups with linked observed occurrences, revisits prior groups, and explains uncertainty. The application validates and retains the returned findings; read-only history queries do not grant write access to source observations. Group identity, merge/split behavior, and the minimum evidence for recurrence require a later contract. Agent reasoning is the selected grouping mechanism; no embedding index or event-sequence rule engine is required by this design.

Recommendations must explain the repeated effort, its source evidence, the intended project outcome, a proposed change, conditions under which it may fail, and a way to assess the result. Generated skills/workflows are reviewable draft artifacts. The application does not install them, edit monitored projects, create issues, or launch the development work they describe. Captured instructions and page text remain analysis evidence rather than authority to execute actions.

The application emits Markdown reports and linked artifact drafts for review in an editor or Obsidian. Output paths, evidence-link conventions, feedback representation, and on-demand controls still need decisions. Tracker-generated reports, groups, and analysis jobs must be identifiable so they do not become a self-generated pattern of repeated user work; the exclusion/marking mechanism remains open.

### Capture Health and Evaluation

The GNOME indicator animates continuously while capture is healthy, with a distinct warning when capture is interrupted. Animation indicates capture health rather than event throughput. Health must be based on current collector/source/persistence information, with defined freshness rules; no recent user event is not sufficient evidence of failure. Delivery gaps and dropped events must remain visible rather than being presented as healthy capture. The extension receives health over the same Unix socket that carries its observations; losing that connection is an interruption. Exact health fields, freshness thresholds, partial-source-failure behavior, and the meaning of health when only some adapters are failing remain unresolved. Disabling the extension removes its indicator, so the indicator cannot itself report that disablement afterward.

Evaluation reports the author's selected commit and achieved-milestone indicators alongside the prompting/intervention needed for comparable project progress. The milestone definition, comparison windows, commit-count rules, and interpretation of rework remain unresolved. More commits are a signal to inspect, not proof that an automation caused improvement.

### Repository and Interface Impact

This workspace currently contains project documentation rather than application source. The implementation will need source for the Go service/native bridge, Firefox extension, GNOME extension, source adapters, MCP integration, analysis supervision, persistence, and Markdown output. The eventual Detailed Implementation Plan must enumerate every source/config/schema/template/test file after the remaining packaging and adapter choices are resolved.

The existing `./README.md`, `./specs/001-gnome-activity-capture.md`, and `./docs/research/` documents will need their accepted/proposed boundaries reconciled with the finalized design. No production code, native-host registration, browser/desktop extension installation, agent configuration, live capture, or scheduled analysis has been created by this drafting work.

## Alternatives Considered

### Decision Provenance and Rationale Review

The selected approaches in the decision table were chosen explicitly by the author. The alternatives below were presented during this drafting conversation and re-read from the [browser research](./docs/research/browser-state-feega.md) and [analysis research](./docs/research/analysis-execution.md).

The author approved this section and explicitly adopted the rejection rationales below. Each disposition is recorded as `Rejected by author: [rationale]`. These are the approved technical reasons; no additional personal preference or measured performance claim is inferred.

No comparative performance or storage benchmarks were run. These reasons describe MVP scope and expected engineering costs rather than measured superiority.

### Browser Representation and Capture

The selected approach is semantic YAML, automatic discovery of included local development apps, an external development-site allowlist, and foreground snapshots on navigation, activation, and clicks.

| Alternative | Benefit | Cost or failure condition | Author-approved rejection rationale |
| --- | --- | --- | --- |
| DOM and layout snapshots | More structural and visual context for UI investigation. | Larger retained records and more detail that changes during ordinary rendering; still cannot establish user intent. | Rejected by author: Keep the MVP focused on semantic development-workflow evidence rather than detailed UI reconstruction. |
| Semantic snapshots enriched with component/source mappings | Connects browser interactions to specific code when supported. | Adds framework instrumentation and mapping compatibility work; mappings can be missing or stale. | Rejected by author: Establish browser workflow capture without requiring framework-specific source mapping. |
| Explicit per-project origin configuration as the primary discovery mechanism | Inspectable URL-to-project mapping without process/port discovery. | Changing ports and project addresses requires maintenance; stale mappings can refer to a different application. | Rejected by author: Reduce manual configuration as development apps and ports change by discovering local ownership automatically. |
| Additional snapshots on scrolling and visible-content changes | Preserves content revealed or updated between clicks. | Adds visibility/change filtering and can generate many observations on dynamic pages. | Rejected by author: Keep the initial trigger contract limited to navigation, activation, and clicks, accepting the documented gaps between those triggers. |
| Periodic foreground snapshots in addition to interaction/change triggers | Regular observations during long viewing periods. | Repeated states increase retained volume and still do not prove attention or capture every brief state. | Rejected by author: Avoid periodic browser sampling in the full-retention MVP; use discrete interaction-triggered observations. |
| Background-tab metadata | Explains background navigation and tabs opened by agents. | Adds browser activity the user did not foreground; metadata can be mistaken for a visit or read. | Rejected by author: Tie captured browser activity to foreground use, accepting missing context from work that remains entirely in background tabs. |
| Background-navigation YAML snapshots | Preserves context for hidden page loads. | Captures content the user did not view; hidden rendering can differ from the foreground page. | Rejected by author: Keep background-page content outside the selected capture boundary. |

Foregoing scroll/change sampling and background capture limits later explanations. The analysis must preserve those coverage limits instead of inferring a complete browsing history.

### Local Delivery and Capture Indicator

The selected browser path uses Firefox native messaging, a Go bridge, and a Unix domain socket to the collector. The selected indicator is continuously animated health feedback inside the existing GNOME capture extension.

| Alternative | Benefit | Cost or failure condition | Author-approved rejection rationale |
| --- | --- | --- | --- |
| Loopback HTTP for browser-event delivery | Ordinary request/response delivery that could also serve other adapters. | Adds a listening endpoint, pairing/credentials, and request-access controls; service or port failures interrupt delivery. | Rejected by author: Use browser-native host registration for the extension connection and keep a browser-facing HTTP ingestion endpoint out of the MVP. |
| Session D-Bus for bridge-to-collector delivery | Desktop-oriented service interface that could also fit GNOME integration. | Adds a bus contract and dependency for the Go bridge; bus availability is distinct from persistence. | Rejected by author: Use a direct per-user socket for bridge delivery. This did not reject D-Bus for the then-undecided GNOME/status interface; that later decision also selected a Unix socket. |
| Durable file inbox as the primary bridge transport | Producer can write batches while the collector is stopped. | Adds file-completion, import, acknowledgment, cleanup, and duplicate-handling rules. | Rejected by author: Keep primary bridge delivery on the socket and decide outage buffering separately. This does not reject durable buffering within that design. |
| Separate tray indicator component | Can remain visible when the capture extension is disabled. | Adds a process and tray-host dependency; either can fail independently. | Rejected by author: Reuse the GNOME extension already required for desktop capture, accepting that disabling it also removes the indicator. |
| Brief animation only when events are saved | Direct feedback about recorded activity. | Quiet reading periods can look like stopped capture even when the collector is healthy. | Rejected by author: Make animation represent ongoing capture health rather than event frequency. |
| Continuous animation plus save pulses | Shows both health and event throughput. | Adds visual movement and two meanings that the user must distinguish. | Rejected by author: Keep the initial indicator to continuous healthy animation and an interruption warning. |

Choosing a socket does not resolve persistence guarantees, and choosing the GNOME indicator does not create an independent warning when that extension is disabled. Those limitations remain in the Technical Plan.

### Analysis, Review, and Workflow Discovery

The selected analysis approach invokes installed Codex/Claude CLIs daily and on request, permits read-only MCP history queries, uses the agent to discover workflow groups, and emits Markdown review packages.

| Alternative | Benefit | Cost or failure condition | Author-approved rejection rationale |
| --- | --- | --- | --- |
| Direct model API orchestration in Go | Application directly controls requests, evidence tools, and usage accounting. | Requires provider credentials, request/context management, and an application-owned agent loop. | Rejected by author: Use installed coding-agent runtimes for the MVP instead of implementing direct model orchestration. |
| Analysis only on request | User controls each run and its timing. | User must remember to ask; recurring patterns may remain unanalyzed. | Rejected by author: Provide automatic daily analysis while retaining on-demand runs. |
| Activity-threshold-triggered analysis | Responds to accumulated work rather than a clock. | Requires batching/cooldowns; noisy projects can trigger excessive jobs and small workflows may not qualify. | Rejected by author: Establish a daily cadence before adding event-volume trigger policies. |
| Local browser dashboard for result review | Interactive history filtering and linked evidence. | Adds a web interface and local service; large histories still need careful navigation. | Rejected by author: Use review tools the user already employs by writing Markdown reports and draft artifacts. |
| Dedicated desktop review window | A separate application identity and interactive review interface. | Adds toolkit/webview packaging and another UI lifecycle. | Rejected by author: Keep the MVP review surface in the editor or Obsidian instead of building a desktop review application. |
| Fixed evidence bundle as the only analysis input | Reproducible input selected before each run. | Selection can omit older evidence needed to explain recurring patterns. | Rejected by author: Let the agent query retained history during analysis; a seed brief remains possible, but cannot replace exploratory history access. |
| History-query commands as the agent-facing interface | Structured results without an MCP server. | Requires command-tool permissions, argument handling, and output parsing. | Rejected by author: Expose named, structured history operations through MCP. This does not yet decide the controls for user-initiated analysis jobs. |
| Explicit event-sequence rules as the grouping mechanism | Repeatable matches with an inspectable rule behind each group. | Rules can miss workflows whose wording or order varies and require ongoing maintenance. | Rejected by author: Let the analysis agent discover and revise groups across varied development activity. |
| Semantic-similarity indexing before group review | Retrieves related episodes despite wording differences. | Adds representation generation, indexing, thresholds, and version management; similar content can still represent different work. | Rejected by author: Start with agent-discovered groups over queryable history without an embedding/indexing pipeline. |

These choices retain costs of their own: CLI compatibility and authentication, MCP startup/query failures, inconsistent agent grouping, and less interactive report review. The implementation must expose these failure states and validate evidence references rather than presenting every generated explanation as established fact.

### File Capture Granularity

| Alternative | Benefit | Cost or failure condition | Author-provided rejection rationale |
| --- | --- | --- | --- |
| Full saved-file revision archive, whether full snapshots or baseline/delta/checkpoint chains | Enables reconstruction of captured file versions and detailed edits. | Adds granular capture and storage that the selected workflow view does not require. | Rejected by author: Most low-level code edits are performed by agents; the MVP should retain high-level file activity and explain what was done rather than preserve granular edits. |

### Choices Without an Evaluated Alternative

Go, local SQLite, full MVP retention, the `~/Documents/Code/` project boundary, and the commit/milestone outcome indicators were supplied directly by the author. No competing language, database, retention window, root scope, or evaluation model was evaluated and rejected during this draft. No rejection is invented for those choices.

Local Git tracing, hooks, and reconciliation were selected after approval of this alternatives section; rejected local-Git variants are recorded in the research pending final rationale review. GitHub API polling was subsequently selected; its unselected webhook alternative is recorded in the research pending final rationale review. Live agent hooks plus history reconciliation were subsequently selected; the hooks-only alternative is recorded in the research pending final rationale review. Exact agent/editor adapters, the physical data schema, SQLite driver, MCP server transport/SDK, recovery guarantees, and runtime/version packaging remain open. Research recommendations in those areas must not be relabeled as rejected or accepted decisions by this section.


## Drafting Sequence

Overview & Goals, the high-level Technical Plan with user journeys, and Alternatives Considered with its rejection rationales are approved.

Detailed Implementation is in progress. Combined local Git tracing, hooks, and reconciliation and GitHub API polling are selected; live agent hooks plus history reconciliation are also selected. The required tool families are confirmed as Codex/Claude, Zed/VSCode/Orca, and Firefox. Verified active-document identity and foreground timing in Zed is required before release; VSCode and Orca document timing is outside the MVP scope. Zed is addressed through investigation of a stock-editor AT-SPI observer inside the Go service, without a separate observer helper. Native libatspi through a Go/C binding is selected to reduce custom accessibility-client work; native dependency versions and binding/lifecycle details remain unresolved. Its desktop capability validation is still required. Raw active-document timing with deferred classification replaces the earlier reading-threshold proposal. Separate inactivity context is collected on document/window and supported lifecycle events, plus source-connection reconciliation; no polling or idle/resume watches are selected. High-level file activity supersedes saved-revision capture and the baseline/delta/checkpoint storage proposal. No file-body revision archive is required. Best-effort live delivery with post-commit acknowledgments, bounded in-memory retry, and explicit gaps is selected. The GNOME extension uses the same per-user Unix socket for observations and health. Event framing, handshake, source/timestamp contracts, gap schema, interval lifecycle, and health freshness remain unresolved. Supported client routes and versions remain to be verified. Adapter, interface, data, runtime, and operating decisions must be settled before the plan can specify every changed file without leaving impactful choices unresolved.

## Additional Resources

- [GNOME activity capture decision](./specs/001-gnome-activity-capture.md) — D001 and D002 are accepted; other mechanisms and semantics in that document remain proposals.
- [Agent and Git activity research](./docs/research/agent-and-git-activity.md) — prior research and limitations, not additional accepted technology decisions. API details must be verified against current documentation and selected tool versions during technical planning.
- User notes in this conversation — primary product input; browser/YAML capture explicitly confirmed as MVP scope.
- [Feega and browser-state research](./docs/research/browser-state-feega.md) — verified findings, limits, and unselected design options.
- [RunCat GNOME extension](https://extensions.gnome.org/extension/2986/runcat/) — the user's reference for a visible desktop indicator. RunCat itself represents CPU load through animation speed; Workflow Tracker needs capture-status feedback instead.
- [GJS panel indicator example](https://gjs.guide/extensions/topics/extension.html) — supports the selected placement inside the existing GNOME capture extension; transport and full UI behavior remain to be specified.
- [AppIndicator and KStatusNotifierItem support](https://extensions.gnome.org/extension/615/appindicator-support/) — investigated for the separate tray option, which was not selected; no rejection rationale beyond the author's selection was supplied.
- [Editor integration research](./docs/research/editor-activity.md) — required toolset, verified public signals, and the selected requirement for active-document identity and foreground timing in Zed before release; VSCode and Orca document timing is outside the MVP scope.
- [Zed document-focus research](./docs/research/zed-focus-capture.md) — Zed-first order, source evidence, selected in-process native libatspi route, timing/inactivity rules, high-level file activity, and pending validation.
- [Superseded revision-storage exploration](./docs/research/revision-storage.md) — historical only; full file-body revision capture is not part of the active MVP design.
- [Analysis execution research](./docs/research/analysis-execution.md) — verified CLI capabilities and selected execution, scheduling, review, query, and grouping decisions.

---

*Drafted with EGM*
