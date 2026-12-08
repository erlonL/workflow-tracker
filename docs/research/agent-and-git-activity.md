# Agent Sessions, Messages, and Git Activity

- **Author:** Erlo, with Codex
- **Status:** Research; combined local Git tracing/hooks/reconciliation, GitHub API polling, and agent hooks plus history reconciliation selected; exact agent surfaces/readers pending
- **Date:** 2026-12-07

## Overview

Extend the proposed collector with independent adapters for Claude Code, Codex, and Git. Correlate each observation with its working directory, repository, and worktree to explain which projects are active.

The author selected lifecycle hooks for timely agent observations plus read-only stored-history reconciliation. Exact reader implementations, supported clients, versions, and import boundaries remain unresolved. The author subsequently selected Git Trace2, composed repository hooks, and repository/worktree reconciliation together for local Git capture in the [main design](../../design_draft.md).

This uses the EGM document structure only; no EGM workflow was invoked. The accepted desktop-capture decision is in [D001](../../specs/001-gnome-activity-capture.md).

## The Problem

Desktop focus establishes which window is focused. It does not establish which project an agent is modifying, which terminal tab owns a conversation, or whether a Git push changed a remote. Sessions can run concurrently and agents can continue working while the person focuses another application.

The collector needs distinct records for observations, operation outcomes, and inferred project associations.

## Goals

- Associate agent sessions, prompts, assistant messages, and Git operations with projects and worktrees.
- Capture activity from ordinary local tool use without requiring a custom agent UI.
- Preserve native IDs, source versions, collection gaps, and the evidence for each association.
- Allow supported history APIs to reconcile missed message events without running another model turn.
- Distinguish command attempts, command completion, and verified state changes.

## Non-Goals

- Install hooks, change global Git configuration, read personal transcripts, or implement collectors in this change.
- Infer a person's attention directly from agent execution or Git activity.
- Promise coverage of cloud-only conversations, every desktop client, or Git-library operations from local CLI integrations.
- Treat private transcript formats as the application's public data contract.

## Open Questions

- Does “Claude” mean Claude Code only, or also Claude web/desktop conversations? This research covers Claude Code.
- Which Codex surfaces need coverage: CLI, editor extension, desktop app, or remote/cloud runs?
- Are prompts and final assistant messages sufficient, or are intermediate messages, tool calls, and subagents also required?
- Should message bodies be retained, or only metadata and references? What retention and deletion controls are needed?
- Will hooks be installed at user scope or only in selected projects?
- How should multiple repository clones and non-Git folders map to a named project?
- Which installed tool versions and event fields will the first release support?
- How much Git integration is acceptable: Trace2 only, repository hook composition, a launcher, or optional hosting-provider events?

## Critical User Journeys (CUJs)

### CUJ 1: Work on a project with an agent

- **Given:** A supported local agent runs in a recognized worktree.
- **When:** A session starts or resumes, a user submits a prompt, and the agent responds.
- **Then:** The timeline records the session and available messages with project/worktree context. An end-of-response observation does not imply the conversation ended.

### CUJ 2: Commit and push changes

- **Given:** Git collection is active for a repository.
- **When:** A commit is created and a push is attempted.
- **Then:** The collector distinguishes commit creation, push command completion, and any confirmed remote ref updates, including rejection, partial success, dry-run, and no-op cases.

### CUJ 3: Parallel worktrees

- **Given:** Two sessions work in different linked worktrees of one repository.
- **When:** One creates a commit while the other receives a prompt.
- **Then:** Both observations belong to the same repository/project but retain separate worktree, branch, and agent-session identities.

### CUJ 4: Recover after collection stops

- **Given:** Live events were missed.
- **When:** The collector reads available stored history and repository state.
- **Then:** It imports recoverable facts with provenance, retains gaps, and does not invent precise historical operation times.

## Technical Plan (Architecture)

```text
GNOME extension -----------------------> desktop observations
Claude Code hooks + session history ---> agent observations
Codex hooks + session history ---------> agent observations
Git Trace2 + state reconciliation -----> Git observations
                                                 |
                                      normalize and persist
                                                 |
                             project / repository / worktree resolver
                                                 |
                               timeline with explicit association evidence
```

### 1. Claude Code: hooks for live capture

The [Claude Code hooks reference](https://code.claude.com/docs/en/hooks) documents:

| Hook | Useful observation |
| --- | --- |
| `SessionStart` | Startup, resume, or another session-start source |
| `UserPromptSubmit` | Submitted `prompt` |
| `Stop` | End-of-response observation and `last_assistant_message` |
| `SessionEnd` | Session-end observation and reason |
| `PostToolUse` | Optional tool activity |
| `SubagentStart` / `SubagentStop` | Optional child-agent lifecycle |

Common fields include `session_id`, `cwd`, and `transcript_path`. User-wide hooks can be configured in `~/.claude/settings.json`. Transcript writes are asynchronous and can lag hook invocation; the documentation recommends the Stop payload for current final response text. Local settings do not automatically instrument cloud sessions.

**Proposed adapter:** enqueue a small record at hook invocation, keeping raw source fields and source version. Treat start source, conversation identity, activation period, response stop, and session end as separate concepts. A resumed conversation should retain its native session identity. An abnormal termination can leave an activation without an observed end.

### 2. Claude Code: supported message-history reads

The [session APIs](https://code.claude.com/docs/en/agent-sdk/sessions) expose `listSessions()` / `getSessionMessages()` in TypeScript and `list_sessions()` / `get_session_messages()` in Python. The official [session-browser cookbook](https://platform.claude.com/cookbook/claude-agent-sdk-05-building-a-session-browser) demonstrates reading stored Claude Code/SDK sessions and reconstructing user and assistant messages without starting the agent or making an API call for those reads.

**Proposed adapter:** use these read APIs for initial import and reconciliation after live hooks. This avoids writing our own transcript parser as the default. Check returned message types, IDs, timestamps, pagination, and subagent coverage against the pinned SDK. Hooks alone should not be advertised as a complete capture of intermediate assistant messages.

### 3. Codex: hooks for live capture

The current [Codex hooks documentation](https://learn.chatgpt.com/docs/hooks) documents `SessionStart`, `UserPromptSubmit`, `Stop`, `SessionEnd`, tool hooks, and subagent hooks. Inputs include `session_id`, `cwd`, and nullable `transcript_path`; prompt/Stop events include `turn_id`, and Stop includes nullable `last_assistant_message`. User hooks live in `$CODEX_HOME/hooks.json`, normally `~/.codex/hooks.json`. Non-managed hooks require review/trust in Codex. Transcript format is explicitly not a stable hook interface. `SessionEnd` can be delayed after clients leave a thread; it is not a focus-loss event.

**Proposed adapter:** use a provider-specific hook mapping into the same agent event vocabulary as Claude Code. Keep missing fields nullable and record available capabilities by tool version. Never make collector output part of the agent's instructions or return blocking decisions. A logger should return promptly, with no stdout and a successful status after its bounded enqueue attempt.

### 4. Codex: message-history and optional streaming APIs

The [Codex app-server documentation](https://learn.chatgpt.com/docs/app-server) provides stored-thread reads with `thread/read` and paginated `thread/turns/list`. It also documents thread, turn, and item notifications, including `item/agentMessage/delta` and `item/completed`, for connected clients observing the relevant server threads. A read does not require resuming the thread.

**Proposed adapter:** investigate read-only history reconciliation for locally persisted Codex sessions. If we later own the client/server connection, stream structured item events directly. Do not assume starting a second app-server process subscribes to all independent Codex instances. Validate shared-history visibility and concurrent-read behavior for each supported surface.

**Fallback:** a versioned rollout-file adapter could ingest local JSONL where an API is insufficient. Because Codex explicitly disclaims transcript stability, isolate this behind fixtures, version checks, and unknown-record preservation. Do not make its raw format the canonical event schema.

### 5. Git: Trace2 for command lifecycle

[Git Trace2](https://git-scm.com/docs/api-trace2) has a JSON event target configured through `GIT_TRACE2_EVENT` or system/global `trace2.eventTarget`. Targets include append-only files, per-process files in a directory, and supported Unix sockets. Useful events include `start` (arguments), `cmd_name`, `def_repo` (worktree), and `exit` (status). Process/session identifiers and hierarchy help distinguish top-level commands from child Git processes.

**Proposed adapter:** use Trace2 for instrumented Git CLI commands, retaining command lifecycle separately from semantic state changes. Prefer a durable, bounded spool for the prototype; evaluate rotation, retention, and overhead before enabling continuous capture. A socket-only feed needs explicit loss handling while the collector is unavailable.

Trace2 coverage must be tested for the supported Git clients. An application using an embedded Git implementation is outside this CLI integration unless it separately emits compatible observations. Exclude the collector's own Git inspections to avoid recursive noise. Do not assume every command emits enough repository context to resolve its project.

### 6. Git: hooks and reconciliation for semantic details

The [Git hook reference](https://git-scm.com/docs/githooks) documents:

| Hook | Useful evidence and limit |
| --- | --- |
| `post-commit` | A commit was made; collect its OID and worktree context |
| `reference-transaction` | Reference changes in the committed phase; not proof of new commit creation |
| `pre-push` | Intended refs and remote before the push; not a result |
| `post-checkout` | Checkout details; also runs for `worktree add` unless `--no-checkout` is used |

The documented client hooks have no general `post-push` result hook. Existing repository hooks must be composed, not overwritten.

**Proposed commit model:** record observed commit creation separately from a commit discovered by reconciliation. Author/committer dates describe the commit object, not necessarily when this machine performed an operation. A fetched commit must not become “the user committed.”

**Proposed push model:** emit `git.push.command_completed` with exit status and dry-run context from observed command execution. Keep remote ref outcome unknown unless supported evidence establishes it. [Push porcelain output](https://git-scm.com/docs/git-push) provides per-ref status, including success, rejection, and already-up-to-date. A controlled launcher can capture it; optional hosting events can supplement it later. A successful dry-run or no-op is not a remote update, and a failed multi-ref push may still have updated some refs.

**Proposed worktree model:** combine command observations with inventory reconciliation using [`git worktree list --porcelain -z`](https://git-scm.com/docs/git-worktree). Snapshot differences recover discovered/removed registrations, including cases missed by checkout hooks. A snapshot alone gives a discovery time or interval, not the exact creation time. Missing directories, prunable registrations, moves, and removed registrations need separate states.

### 7. Resolve projects from paths and repository identity

Git's [`rev-parse`](https://git-scm.com/docs/git-rev-parse) exposes `--show-toplevel` for the working-tree root and `--git-common-dir`, with `--path-format=absolute`, for the shared repository directory.

**Proposed resolution flow:**

1. Take explicit context from the event: working directory, affected path, or reported worktree.
2. Resolve that context to its worktree and common repository directory where possible.
3. Map the physical repository to an internal repository UUID and the worktree to a separate UUID.
4. Map repositories and non-Git folders to a user-facing project UUID. Linked worktrees normally share a project; separate clones remain distinct until mapped intentionally.
5. Preserve branch and HEAD as time-dependent observations, not identities.
6. Keep associations per event. A session can touch several repositories; its starting directory does not establish the target of every later tool operation.

Paths and remote URLs are aliases/metadata. They are not permanent IDs: repositories can move and remotes can change. Record path history and allow explicit project grouping.

### 8. Proposed stable data model

The application owns its normalized contract; adapters absorb external changes. Storage technology remains undecided.

| Entity | Core fields |
| --- | --- |
| Project | Internal ID, display name, repository/folder mappings |
| Repository | Internal ID, common-directory aliases, optional normalized remote metadata |
| Worktree | Internal ID, repository ID, path history, observed branch/HEAD |
| Agent session | Provider, native session ID, optional parent session ID, activation periods |
| Agent turn | Native turn/prompt ID when available, internal ID otherwise |
| Message | Native message ID when available, session/turn, role, structured content or optional content reference |
| Git operation | Invocation ID, command kind, repository/worktree context, exit status and per-ref outcomes when known |
| Event | Versioned envelope, typed payload, source/native IDs, timestamps, context, provenance |
| Association | Event-to-project/worktree link, method, evidence, certainty |

Extend the GNOME event-envelope proposal with nullable `project_id`, `repository_id`, `worktree_id`, `agent_session_id`, `agent_turn_id`, and `operation_id`. Keep the desktop session identity separate from an agent conversation identity.

Suggested event vocabulary includes `agent.session.started`, `agent.session.resumed`, `agent.session.ended`, `agent.user_prompt.observed`, `agent.assistant_message.observed`, `agent.response.stopped`, `git.commit.created`, `git.commit.discovered`, `git.push.command_completed`, `git.push.ref_updated`, `git.worktree.created`, `git.worktree.discovered`, and `tracking.gap`.

Use `occurred_at` only with a declared time basis, and retain `observed_at` and `ingested_at`. Imported records may have unknown original times. Source epoch and sequence order a source stream; they do not establish a perfect global order across adapters.

Persist an invocation ID before hook retries. Reconcile message observations to native message/turn identities when available; do not deduplicate solely by message text, because repeated identical prompts are valid. Keep unrecognized source records available for a later adapter revision under the selected retention policy.

### 9. Explain project activity without overstating attention

Store three distinct forms of evidence:

- **Desktop focus:** GNOME reports a focused window/application.
- **Project activity:** An agent message or Git operation has explicit repository/worktree context.
- **Attention association:** A separately evidenced mapping connects the focused window to that project/session.

A generic focused terminal is insufficient to select among its tabs, panes, or concurrent agents. Until a terminal/editor integration supplies that mapping, show “terminal focused” alongside project activity and leave the attention association unknown. Similarly, leave Git actor attribution unknown unless process/session evidence supports human or agent attribution.

## MVP Git Capture Decision

The author selected **Trace2 and hooks plus reconciliation** from the options below. Trace2-only and hooks-only variants with reconciliation were not selected; rejection rationale for these new alternatives still needs author confirmation. Exact configuration scope, hook selection/composition, and correlation remain unresolved. The general delivery contract is best-effort with post-commit acknowledgments and explicit gaps; adapter-specific outage behavior still needs definition. The design preserves distinctions between command attempts, command completion, discovered repository state, and confirmed remote outcomes.

Current Context7 results reconfirm that Trace2 offers JSON startup/exit observations with command and repository context, while Git hooks provide semantic integration points such as post-commit and pre-push. A pre-push hook describes intent and may be bypassed; it is not a push-completion observation. Trace2 command success also does not establish which remote references changed. [Trace2 event format](https://git-scm.com/docs/api-trace2), [Git hooks](https://git-scm.com/docs/githooks)

| Option | Mechanism | Trade-offs | Conditions under which it fails |
| --- | --- | --- | --- |
| Trace2 plus reconciliation | Observe instrumented Git command lifecycles and reconcile repository/worktree state into high-level records. | Captures command attempts and completion without installing repository hooks; still requires tracing configuration, context resolution, and semantic state checks. | Uninstrumented processes or embedded Git implementations provide no Trace2 feed; a state snapshot cannot reconstruct every missed operation or exact occurrence time. |
| Hooks plus reconciliation | Compose selected repository hooks for commit/ref/checkout and pre-push observations, then reconcile repository/worktree state. | Provides semantic evidence at hook points; requires coexistence with existing hooks and lacks a general client-side push-completion hook. | Hook bypass, unsupported clients, or broken composition misses events; push outcome stays unknown unless another source confirms it. |
| Trace2 and hooks plus reconciliation | Combine command lifecycle observations, selected semantic hooks, and repository/worktree reconciliation. | Provides both types of evidence; requires more configuration, hook composition, and correlation/deduplication rules. | Either integration can miss events, clients may use embedded Git, and incorrect correlation can duplicate or misattribute operations. |

All options require explicit inclusion filtering for projects under `~/Documents/Code/`, exclusion or marking of the collector's own repository inspections, bounded collection work, and a content policy for command arguments/remote URLs. None permits overwriting existing hooks. Configuration scope and remote outcome evidence remain separate decisions. The general delivery contract is best-effort with explicit gaps; any source-native durable log or history reconciliation is separate from that guarantee. No Git configuration or hook was changed for this research.

## GitHub Delivery Decision

The author selected **API polling** from the options below for GitHub Actions and milestone progress. Webhooks with API reconciliation were not selected; rejection rationale for this new alternative still needs author confirmation. The local Git adapter does not itself observe all hosting-provider activity. This choice permits read-only collection in the design, not changes to GitHub content.

Context7 confirmed read APIs for repository workflow runs and milestones. Workflow-run records include identifiers, status/conclusion, commit context, and run-attempt information; milestone records expose state and progress counts. Those records can support activity and outcome evidence, but do not by themselves define what the user considers an achieved milestone. [Workflow runs](https://docs.github.com/en/rest/actions/workflow-runs), [milestones](https://docs.github.com/en/rest/issues/milestones)

GitHub's REST guidance describes efficient polling using authenticated conditional requests and respecting polling/rate-limit guidance. A poll is a state observation, not evidence of every transition that happened while the collector was offline. [REST best practices](https://docs.github.com/en/rest/using-the-rest-api/best-practices-for-using-the-rest-api)

| Option | Mechanism | Trade-offs | Conditions under which it fails |
| --- | --- | --- | --- |
| API polling | The collector periodically makes read requests for selected repository resources, retains observed state changes, and reconciles after downtime. | Uses outbound requests without a webhook listener; adds pagination, conditional-request caching, rate-limit backoff, and delayed visibility. | Credentials/rate limits/offline periods prevent reads; intermediate states can occur between polls or disappear before reconciliation. |
| Webhooks plus API reconciliation | A reachable receiver or relay delivers configured repository events to the collector, with read APIs used for recovery and current-state checks. | Provides event-driven delivery; adds receiver/relay setup, authentication/signature validation, duplicate handling, and recovery work. | Receiver downtime, failed delivery, duplicate/out-of-order events, or missing webhook permissions cause gaps unless reconciliation can recover the relevant facts. |

Authentication method, repository scope, selected Actions/milestone/other event types, payload retention, poll cadence or receiver deployment, and recovery watermarks remain separate decisions. No GitHub credential, webhook, remote repository, or Actions workflow was inspected or changed for this research.

## Agent Capture Decision

The author selected **live hooks plus history reconciliation** from the two options below. Live-hooks-only capture was not selected; rejection rationale for this new alternative still needs author confirmation. The MVP focuses on user prompts, agent responses, and project/session context. This collection decision is separate from using Codex/Claude CLIs to run the tracker's analysis jobs. Exact supported surfaces and reader implementations remain unresolved.

Current documentation confirms prompt and Stop observations in Codex hooks; Stop may provide a nullable final assistant message. Claude Code documents a final-message field on Stop and cautions that transcript writes can lag that callback. Missing fields must remain missing rather than trigger fabricated text or an analysis model call to reconstruct it. [Codex hooks](https://learn.chatgpt.com/docs/hooks), [Claude Code hooks](https://code.claude.com/docs/en/hooks)

Read-only stored-history reconciliation is a separate capability. Codex documents stored-thread reads through its app-server interface; visible history and concurrent access must be tested for each supported local client. Claude SDK documentation exposes session enumeration and message-reading helpers. Reader runtime dependencies and pinned versions must be selected before writing the file-by-file plan. Reading stored history must not resume sessions, submit prompts, or start model inference. [Codex app-server interface](https://github.com/openai/codex/blob/main/codex-rs/app-server/README.md), [Claude session readers](https://code.claude.com/docs/en/agent-sdk/sessions)

| Option | Mechanism | Trade-offs | Conditions under which it fails |
| --- | --- | --- | --- |
| Live hooks only | Capture supported session lifecycle events, user prompts, and final-response observations as callbacks occur. | Timely records with no separate history-reader integration; requires hook coexistence and a short, non-interfering logging path. | Disabled hooks, unsupported clients, abrupt termination, or unavailable output fields leave permanent collection gaps unless the live delivery buffer retained the observation. |
| Live hooks plus history reconciliation | Use the live callbacks and provider-specific read-only history readers to import available missed prompt/response records and reconcile them with native identities. | Can recover persisted records after outages; adds reader dependencies, import/cutoff policy, and deduplication/correlation. | History is unavailable, delayed, truncated, outside the reader's visibility, or incompatible with the selected runtime; reconciliation remains incomplete and must retain gaps. |

Neither option promises support for every desktop, editor, web, or cloud client. Hook installation scope, which local surfaces are required, reader implementations, content boundaries, and history import start time remain to be decided. A direct private-transcript parser is not silently selected as a fallback. No hook, session, transcript, or agent configuration was installed, read, or changed in this research.

## Alternatives Considered

### Parse terminal output or window titles

- **Pros:** Easy to prototype.
- **Cons:** Missing stable session/message IDs, formatting changes, and weak pane/project attribution.
- **Disposition:** Not recommended as the primary event source.

### Parse every private transcript directly

- **Pros:** Can recover locally persisted history.
- **Cons:** Couples the tracker to tool internals and requires provider/version-specific parsing.
- **Disposition:** Prefer supported read APIs; reserve direct parsing for an isolated compatibility adapter.

### Git hooks alone

- **Pros:** Useful semantic integration points.
- **Cons:** Incomplete operation-result coverage and coexistence requirements with existing hooks.
- **Disposition:** Supplement Trace2 and reconciliation rather than assume complete coverage.

## Non-Functional Requirements

- The logger must not block or alter agent/Git operations when the collector is unavailable.
- Use a bounded enqueue/spool mechanism, explicit loss counters, and gaps rather than claiming lossless capture.
- Avoid storing credentials from remote URLs, command arguments, and tool results. Content retention needs an explicit product decision because prompts/messages can contain source code and secrets.
- Preserve distinctions among live capture, history import, state discovery, and inferred associations.
- Pin adapter compatibility and test representative source fixtures before promising field coverage.

### Additional Resources

All sources were checked on 2026-12-07 using Context7 and official documentation. Current live docs can exceed installed-version capabilities.

- [Claude Code hooks](https://code.claude.com/docs/en/hooks)
- [Claude session APIs](https://code.claude.com/docs/en/agent-sdk/sessions)
- [Claude session-browser cookbook](https://platform.claude.com/cookbook/claude-agent-sdk-05-building-a-session-browser)
- [Codex hooks](https://learn.chatgpt.com/docs/hooks)
- [Codex app server](https://learn.chatgpt.com/docs/app-server)
- [Git Trace2](https://git-scm.com/docs/api-trace2)
- [Git hooks](https://git-scm.com/docs/githooks)
- [Git push](https://git-scm.com/docs/git-push)
- [Git worktree](https://git-scm.com/docs/git-worktree)
- [Git rev-parse](https://git-scm.com/docs/git-rev-parse)

Read-only local version checks reported Git **2.43.0**, Codex CLI **0.167.0**, and Claude Code **2.1.77**. No sessions, message bodies, or user configuration were inspected. Version output alone does not establish compatibility with every field in the current docs; capture support remains untested.

### Future Improvements

- Optional provider events for confirmed remote repository updates.
- Terminal/editor integrations for explicit window-to-worktree/session mappings.
- User-controlled project grouping across repositories and non-Git folders.

## Detailed Implementation Plan

This revision contains research only. Proposed next work is a small capability-validation prototype, before committing to an implementation stack.

### Target Files to Create/Modify

1. `docs/research/agent-and-git-activity.md` — current findings, proposed model, limits, and verification cases.
2. `specs/001-gnome-activity-capture.md` — link this investigation while preserving D001 as the only accepted technology decision.
3. `README.md` — index both documents.

### Verification Plan

- **Documentation:** Check local links and accepted/proposed decision boundaries.
- **Agent compatibility prototype:** On selected tool versions, exercise new session, resume, prompt, final response, intermediate output, subagent, interruption, normal exit, abnormal exit, and disabled hooks. Verify actual fields and preserve missing-field behavior.
- **History prototype:** Read stored sessions without resuming or invoking a model. Exercise pagination, missing transcripts, delayed writes, forks, and reconciliation with live records.
- **Git prototype:** In disposable repositories, cover commit, amend, failed commit, successful/failed/no-op/dry-run/partially successful pushes to local test remotes, worktree add with and without checkout, move/remove/prune, detached HEAD, and a bare repository.
- **Attribution:** Run concurrent sessions/worktrees and verify that context is not assigned solely by temporal proximity or a terminal title.
- **Recovery:** Stop the collector, exercise available sources, restart, reconcile, and confirm visible gaps rather than fabricated precise events.

No collector code, hook installation, network push, or tool-configuration change was performed for this research.

---

*Structured using the EGM design-document template; EGM workflow not invoked.*
