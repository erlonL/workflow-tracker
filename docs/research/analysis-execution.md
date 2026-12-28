# Workflow Analysis Execution

- **Author:** erlonL, with Codex
- **Date:** 2026-12-07
- **Status:** Installed coding-agent CLIs, daily plus on-demand analysis, and Markdown result review selected by the author; read-only MCP history queries selected; agent-discovered workflow groups selected; initial runtime configuration and detailed contracts pending
- **Related design:** [MVP design](../../specs/002-workflow-tracker-mvp.md)

## Execution Decision

The MVP must analyze recorded workflows, suggest improvements, and generate skills or workflows for review. The author selected installed Codex/Claude CLIs for separate non-interactive analysis jobs. Direct model API orchestration was not selected; no further rejection rationale was supplied. This selects a runtime approach rather than promising that both CLI adapters or every client version are already supported.

## Verified CLI Capabilities

Context7 was used to check current official Codex and Claude Code material.

Codex exposes a non-interactive execution entry point with machine-readable event output, a schema-constrained final result, and a final-message output file. This provides a potential boundary between a Go analysis job and an installed Codex runtime. The inspected documentation also describes a read-only filesystem sandbox. A read-only sandbox must not be mistaken for a restriction to a particular evidence bundle; actual accessible paths, inherited configuration, and model access still require validation. [Codex execution interface](https://github.com/openai/codex/blob/main/codex-rs/exec/src/cli.rs), [read-only sandbox description](https://github.com/openai/codex/blob/main/codex-rs/prompts/templates/permissions/sandbox_mode/read_only.md)

Claude Code documents non-interactive print mode, JSON output, and a schema for structured results. This provides another potential runtime adapter. The fetched excerpts did not establish a complete isolation configuration, so restrictions on tools, inherited configuration, filesystem access, and model access require a separate check before implementation. [Headless usage](https://code.claude.com/docs/en/headless), [CLI reference](https://code.claude.com/docs/en/cli-reference)

No agent was launched, no model call was made, and no captured user history was inspected for this research. The capabilities above do not establish compatibility with the versions installed on the user's machine. A locally running CLI does not establish that model inference happens locally.

## Architecture Options

The author selected the installed coding-agent CLI option. Daily analysis plus on-demand runs is selected. Markdown reports are selected for result review. Read-only history queries are selected for evidence access. MCP tools are selected for query-tool integration. Initial runtime/provider configuration, exact MCP server/tool contracts, group identity/revision rules, output location, and feedback conventions remain separate pending decisions.

| Option | Mechanism | Trade-offs | Conditions under which it fails |
| --- | --- | --- | --- |
| Installed coding-agent CLI | The Go application prepares selected workflow evidence and starts a separate non-interactive Codex or Claude Code analysis run. It validates structured results and saves generated artifact content for review. | Uses an existing agent runtime, while requiring executable/version checks, process supervision, compatible authentication, and clear access boundaries. | Missing runtime, expired authentication, incompatible output, timeouts, or an incorrectly isolated run prevents useful analysis or gives it access beyond the intended evidence. |
| Direct model API | The Go application manages model requests, supplies selected evidence or controlled read tools, validates results, and saves generated artifacts for review. | Gives the application direct control over requests and evidence access, while adding provider credentials, usage accounting, retries, context management, and any agent loop. Provider/model selection needs separate research. | Provider outage, unavailable credentials, context limits, exhausted usage limits, or poor retrieval prevents useful analysis. |

## Analysis Trigger Decision

The author selected **daily analysis plus on-demand runs** from the options below. On-request-only and activity-threshold policies were not selected; no further rejection rationale was supplied. Triggering an analysis job does not authorize applying its suggestions. The specific clock time, timezone, catch-up behavior, concurrency, history eligibility, and usage limits remain to be specified. This is a design decision; no scheduled task has been installed.

| Option | Mechanism | Trade-offs | Conditions under which it fails |
| --- | --- | --- | --- |
| On request | The user explicitly starts an analysis of selected captured history. | Gives control over model usage and timing, but requires the user to remember to request analysis. | Useful patterns remain unanalyzed if the user never starts a job. |
| Daily plus on request | A daily job analyzes the eligible history; the user can also start a job manually. | Produces a regular review without reacting to every event, but suggestions can wait until the next run. | A sleeping/offline computer misses the scheduled run unless catch-up behavior is defined; empty or overlapping reviews waste usage if history eligibility is not tracked. |
| Activity thresholds plus on request | Qualifying captured activity accumulates until a configured threshold and cooldown permit analysis; the user can also start a job manually. | Makes analysis follow actual work, but adds trigger-state and batching rules. | Noisy projects cause excessive runs, small workflows never reach the threshold, or overlapping triggers repeatedly analyze the same evidence. |

## Result Review Decision

The author selected **Markdown reports** from the options below, for review in an editor or Obsidian. A local browser dashboard and a dedicated desktop review window were not selected; no further rejection rationale was supplied. This does not change the selected GNOME panel indicator or browser-capture transport. Output location, evidence-link conventions and feedback remain to be specified. On-demand job controls are in [spec 006](../../specs/006-analyze-window.md): a native window that starts analyses, not one that reviews results.

| Option | Mechanism | Trade-offs | Conditions under which it fails |
| --- | --- | --- | --- |
| Local browser dashboard | A local application page presents workflow history, recommendations, source evidence, and generated artifacts for review. | Supports linked evidence and interactive filtering; adds a web interface and local HTTP service. The tracker must exclude its own interface from workflow-pattern analysis. | Local service downtime prevents access; poor history pagination or oversized views make full-retention history difficult to inspect. |
| Desktop window | A desktop application window presents the same review functions with a packaged desktop interface. | Gives the tracker its own application window; adds a desktop toolkit or webview dependency, packaging, and lifecycle integration. | Unsupported desktop/runtime versions or broken packaging prevent access; duplicated UI/backend lifecycle management complicates recovery. |
| Markdown reports | The application saves readable reports, evidence references, and generated artifact drafts to files for review in an editor or Obsidian. | Fits an existing documentation workflow; needs conventions for linked evidence, job control, and feedback rather than an interactive dashboard. | Large histories become hard to browse, stale links lose context, or report editing cannot reliably express recommendation decisions. |

## Evidence Access Decision

The author selected **read-only history search** from the two options below, stating that the agent can query the history. A fixed-bundle-only approach was not selected; no further rejection rationale was supplied. The query interface must return evidence references, not grant permission to modify history or monitored projects. The representation retained in SQLite and the evidence returned to a particular analysis job remain separate concerns; the entire archive need not enter one model prompt.

| Option | Mechanism | Trade-offs | Conditions under which it fails |
| --- | --- | --- | --- |
| Fixed evidence bundle | The tracker prepares an immutable set of event records, project-intent excerpts, and relevant prior findings before starting the analysis CLI. The job analyzes this prepared input. | Reproducible and inspectable input; requires explicit selection and size rules before the model starts. | Useful older evidence is omitted, excerpts lose context, or the selected input exceeds the job's context budget. |
| Read-only history search | The analysis job starts with a brief and can request relevant events or context through a tracker-provided read-only query tool. The tool searches recorded history and returns bounded results with evidence IDs. | Can investigate patterns across retained history; adds a query interface, tool-call limits, and job-visible tool failures. No specific integration protocol is selected by this option. | Retrieval misses relevant events, repeated searches consume the job budget, or a tool failure prevents substantiating a recommendation. |

The selected search-based design still needs a consistent job cutoff or snapshot policy, so newly arriving events do not make the analysis irreproducible. Search operations, bounded responses, pagination, query audit records, and model/tool budgets remain to be defined.

## Query-Tool Integration Decision

The author selected **MCP tools** from the options below. History-query commands were not selected as the agent-facing interface; no further rejection rationale was supplied. The selected MCP interface exposes application-defined, read-only history operations returning structured results with evidence IDs. It does not authorize arbitrary SQL, direct access to the database file, or a general shell with unrestricted filesystem access. Runtime permissions and enforcement must be validated separately.

| Option | Mechanism | Trade-offs | Conditions under which it fails |
| --- | --- | --- | --- |
| MCP tools | A tracker-owned local MCP server exposes named history operations to the analysis agent, with structured arguments and results. | Adds a tool server and provider-specific runtime configuration; permits a dedicated tool interface rather than using shell commands for queries. | Server startup, tool discovery, compatibility, or permissions fail; the job must report missing evidence rather than claim a complete analysis. |
| History-query command | A tracker executable exposes read-only history-query subcommands and returns structured output for the agent's command tool to consume. | Avoids an MCP server but requires command-tool access, argument validation, exit-code handling, and output parsing. | Command permissions block the query, malformed arguments or output prevent retrieval, or a broader command permission than intended exposes other operations. |

Current official material confirms local stdio MCP server configuration in Codex and configuration of MCP servers in Claude Code. Codex documents server command/arguments and tool allowlists. Claude Code documents per-run MCP configuration and excluding other configured MCP servers with a strict configuration flag. These are feasibility findings, not a tested isolation setup; support and startup behavior must be checked against pinned runtime versions. [Codex MCP configuration](https://github.com/openai/codex/blob/main/codex-rs/config/src/mcp_types.rs), [Claude Code CLI configuration](https://code.claude.com/docs/en/cli-reference)

The analysis-tool protocol is separate from Firefox native messaging, even if both use a local process's standard streams. They must have separate launch modes and cannot share an undifferentiated stream.

## Workflow Grouping Decision

The author selected **agent-discovered groups** from the alternatives below. Explicit sequence rules and semantic-similarity indexing were not selected as the MVP grouping mechanism; no further rejection rationale was supplied. The analysis agent queries history, proposes groups and occurrence links, and revisits prior groups; the application validates and persists those outputs separately from source observations. An observed repeated sequence remains distinct from an inferred shared purpose.

| Option | Mechanism | Trade-offs | Conditions under which it fails |
| --- | --- | --- | --- |
| Agent-discovered groups | The analysis agent queries history, proposes named workflow groups, links observed occurrences, and revisits prior groups. The application validates and stores these outputs rather than giving the agent write access to history. | Can connect similar work expressed in different tools or words; needs evidence checks and versioned group revisions. | The agent overlooks occurrences, gives inconsistent names to the same pattern, or groups unrelated tasks under a plausible explanation. |
| Explicit sequence rules | The application groups matching normalized event sequences or user-defined patterns, then lets the agent interpret those groups. | Repeatable matching with an inspectable reason for each occurrence; requires maintaining rules and normalization. | The same workflow varies in wording/order or lacks observations, so rules miss it; broad rules combine unrelated work. |
| Semantic-similarity candidates | The application computes similarity representations for workflow episodes, retrieves related candidates, and has the agent assess the proposed groups. | Can retrieve candidates with different wording; adds representation generation, indexing, and threshold/version management. A model/index implementation would be a separate decision. | Episode boundaries or representations hide important intent, unrelated workflows appear similar, or indexing costs grow beyond the MVP budget. |

The occurrence unit, handling of concurrent work, minimum evidence for a repeated pattern, cross-project comparisons, and group revision semantics remain to be defined in the technical contract. Retained source observations remain distinct from group assignments and explanations.

## Constraints on the Selected Design

The approved MVP produces suggestions and reviewable artifacts. An analysis job must not gain permission to edit monitored projects, install generated skills, create issues, or dispatch development agents merely because its recommendation describes those actions.

Analysis needs explicit evidence references, the intended project outcome, an explanation of the repeated effort, likely failure conditions, and an evaluation method. Captured prompts and page content are input evidence, not instructions for the analysis job to execute.

The technical plan still needs to define how history is selected or retrieved, what the analysis process can read, where model processing happens, job duration/usage limits, and how failed or malformed results are represented. Full retention does not mean putting the entire history into every model request.

Analysis jobs and their generated artifacts must also be identifiable as tracker activity; otherwise the tracker could mistake its own repeated analysis for a user workflow worth automating. The mechanism for doing that remains to be selected.
