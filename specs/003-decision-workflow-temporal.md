# 003 Decision Lifecycle and Temporal Workflow

- **Author:** erlonL
- **Status:** Layer 1 (Step 1) is implemented and is the part of this spec that is in use. Step 0 (the Temporal spike) ran on 2026-12-14; its results are in this file under "Step 0 results". **Layer 2 (Temporal) and Step 3 are roadmap: not started, and deferred by decision of 2026-12-14 in favour of improving the product first. Do not implement them unless the author asks.** The reboot case of H1 is open. Claims about Temporal that are not in Step 0 results come from Temporal's documentation and general knowledge, and are marked *(verify)*.
- **Input:** Decision of 2026-12-13: give each accepted decision an explicit lifecycle and make it measurable, and use Temporal to structure and document the human-approval flow. Temporal is a product feature, opt-in. Out of scope: moving `sync` or `analyze`, and making Temporal mandatory.
- **Depends on:** [002 MVP](./002-workflow-tracker-mvp.md) and `internal/decisions`.

## Overview

A decision is an entry in `site/decisions/decisions.json`, which is published. `workflow-tracker accept N` has an agent write the entry and appends it at once. A daily timer (`decisions`, 21:00) re-measures every entry. That the author approves an entry before it is committed is a rule in `CLAUDE.md`, enforced by nothing.

This spec makes the lifecycle explicit and the approval enforceable, in two layers:

1. **Lifecycle without a server.** Drafts are staged outside `site/`, only an interactive `approve` publishes them, an append-only state log records each change, and a `verify` check refuses to publish an entry that has no approval record. This layer needs no new service and is the default.
2. **Temporal Workflow (roadmap, not started).** An opt-in Workflow per decision drafts the entry, waits for approval with reminders, publishes, then measures on a fixed schedule until a defined end. It adds durable waiting, scheduling with an end condition, recorded failures and an inspectable Event History.

## Problem Statement

1. **No lifecycle.** Whether a decision is awaiting approval, being measured or finished is implicit. The file holds only the current text and `updates`.
2. **Approval is a convention.** `site/` is public and `pages.yml` deploys on push. Today `accept` writes into the public file directly, and `CLAUDE.md` tells the agent to edit `decisions.json` for updates. Nothing stops an unapproved entry from being committed.
3. **Measurement has no end and no memory.** The daily job recomputes every entry forever. `Run` stops at the first failing entry (`internal/decisions/decisions.go:146`), and a failure leaves nothing but stderr in the journal.
4. **A pending approval is invisible and can be forgotten.** No command lists decisions awaiting the author.

## Goals

1. Each decision has one state from a fixed set, with the time and reason of every change, readable without a running server.
2. Neither `accept` nor the Workflow publishes an entry without an approval given at a terminal, and `verify` detects an entry in `decisions.json` that has no approval record. This protects against accidental publication (see Threat model).
3. Measurement of a decision runs on a fixed schedule, ends on a defined condition, and records failures.
4. `decisions` and the daily timer keep working as today. `accept` changes: it stages a draft instead of writing `decisions.json`. The Temporal path is opt-in and its absence breaks nothing.

## Non-Goals

- Moving `sync`, `analyze` or capture onto Temporal.
- Temporal Cloud or any network-reachable service.
- Changing the format of `decisions.json` or `metrics.json`, or the public page.
- Preventing a deliberate forgery by a process running as the author (see Threat model).

## Proposed Architecture

### Terms

- **Source:** the suggestion a decision comes from, `<report>#<n>`. It is the stable key before the agent has chosen an ID (`accept.go:46-51`).
- **Draft:** an entry the agent wrote that is not yet published. It lives in `<data>/decisions/pending/<source>.json`.
- **Entry hash:** SHA-256 of the entry's JSON as encoded by one shared function, with the `accepted` field excluded (it is set at approval) and `updates` included. A golden-hash test fixes the encoding.
- **State log:** `<data>/decisions/state.jsonl`, append-only, one line per change: `source`, `id` (once known), `state`, `reason`, `at`.
- **Approvals file:** `site/decisions/approvals.json`, append-only list of `{id, hash, at}`. It holds hashes and times only, so it is safe to publish.
- **Workflow, Activity, Signal, Worker, Timer:** as defined in the Temporal documentation.

### States

| State | Meaning | Next |
| --- | --- | --- |
| `drafting` | The agent is writing the entry. | `awaiting-approval`, `closed(draft-failed)` |
| `awaiting-approval` | A draft exists and waits for the author. | `measuring`, `closed(rejected)` |
| `measuring` | Published and measured on a schedule. | `closed(window-ended)`, `closed(not-measurable)`, `closed(by-author)` |
| `closed` | Finished; `reason` says why. | none |

`measure-failed` is a log event inside `measuring`, not a state. The state log is the single owner of lifecycle truth. The Workflow writes to it through an Activity and does not hold a second copy.

### Layer 1: lifecycle without a server

Commands (`internal/decisions`, `cmd/workflow-tracker`):

- `accept N` drafts the entry, stages it in `pending/`, logs `awaiting-approval`, and prints it. It no longer writes to `site/`.
- `decisions show <source>` prints a draft and its hash.
- `decisions approve <source>` shows the draft and hash, asks for confirmation on the terminal, then publishes: validates with `check`, appends to `decisions.json` and `approvals.json`, sets `accepted` to the approval time, logs `measuring`, and measures once. **It refuses when standard input is not a terminal**, and when the state is not `awaiting-approval` (a repeat after publication is a no-op). `--hash` is optional and must match the staged draft when given.
- `decisions reject <source> [--reason]`, `decisions note <id> <text>` (adds an item to `updates` after `redact` and `check`, and records a new approval hash after confirmation at a terminal), `decisions close <id> [--reason]`.
- `decisions remeasure <file>` replaces the metric of published decisions, by id, and can add a dated note to each. It requires a terminal, refuses an entry whose current text has no approval, shows every change, asks once and records the new approval hashes.
- `decisions list` shows each decision's state and the time of the last change.
- `decisions verify` fails if an entry in `decisions.json` has no `approvals.json` record with its current hash. `.github/workflows/pages.yml` runs it before building, and it can run as a pre-push hook.
- `decisions backfill` records existing entries as `measuring`, reason `pre-existing`, with approval records. It requires a terminal and refuses when `approvals.json` already has records.
- `decisions approve-existing <id>` does the same for one entry, for when approvals already exist (entries approved through `approve` before `backfill` ran). It requires a terminal, shows the entry and hash, and refuses an entry that has any approval record or any state-log history, so an entry edited after its approval is not blessed again.

Measurement stays on the existing daily timer. `Run` reads the state log: it measures decisions in state `measuring` whose owner is `timer`, skips `closed` and Workflow-owned decisions, and closes a decision with reason `window-ended` once `measure_days` (default 30) have passed since approval. Each measurement writes a `measured` event to the state log. Each state log line carries `owner` (`timer` or `workflow`).

### Layer 2: Temporal Workflow

> **Roadmap, not started.** This section is a design for later. Layer 1 stands on its own, and nothing in the product depends on this layer. See "Where Temporal fits in the product" before building any of it.

Components:

- **Temporal dev server**, as a systemd user unit, bound to `127.0.0.1`, with a SQLite file under the data directory *(verify flags)*.
- **`workflow-tracker worker`**, a subcommand of the existing binary, hosting the Workflow and Activities and calling the same `internal/decisions` functions as Layer 1.
- **Workflow ID:** `decision-<sanitised source>`. Starting a second Workflow for a Source is rejected by the ID conflict policy *(verify)*.

Workflow:

```
Start(source)
  Activity Draft(source)        -> stages the draft; returns id, hash. No entry text in history.
  state awaiting-approval
  loop until published | rejected:
    wait Signal published(hash) | rejected(reason), or reminder Timer (3 days)
    reminder -> Activity Remind (desktop notification)
  reject  -> state closed(rejected)
  published -> (the CLI already published at the terminal; the Workflow receives published(hash, approvedAt) and sets owner = workflow)
  state measuring; deadline = next 21:00 local; end = approvedAt + measure_days (default 30)
  if metric kind is none -> closed(not-measurable)
  loop until end:
    Activity Measure(id) at deadline; on exhausted retries log measure-failed
    deadline += 1 day (fixed deadline, no drift); if deadline already past, skip to the next future one after one Measure
    Selector also handles Signals note(text) and close(reason)
  state closed(window-ended | by-author)
```

Signals and commands are the Layer 1 commands, routed to the Workflow when one exists for the Source. The CLI performs the terminal confirmation and the publication itself, then sends `published(hash, approvedAt)`. The Workflow never publishes on a Signal. It ignores a `published` whose hash differs from the staged draft or that arrives before `awaiting-approval`. Legal transitions follow the States table; any other signal is logged and ignored.

`status` and `decisions list` read the state log, so they work with the server stopped. A Query is not used.

### Activities

| Activity | Does | Timeout | Retries | Non-retryable |
| --- | --- | --- | --- | --- |
| `Draft` | Runs the accept agent, which retries once internally and is the only retry. Each run is capped at 20 minutes. | 45 min | 1 attempt | any failure |
| `Measure` | Measures one decision, merges its result into `metrics.json` under the lock. | 10 min | 3 | none |
| `Remind` | Desktop notification. | 30 s | 3 | none |
| `AppendState` | Appends to the state log. | 10 s | 5 | none |

`metrics.json`, `decisions.json`, `approvals.json` and the state log each have one writer function, in a shared package, that takes an exclusive `flock` on `<file>.lock` (waiting up to 30 s, then failing) and writes through a uniquely named temporary file and rename. Publication writes `decisions.json` first, then `approvals.json`, then the state log; `approve` is safe to repeat after a crash between writes. A decision has exactly one measurer, set by `owner`, so the daily timer and `Measure` never both measure it.

### Threat model

The gate stops accidental publication: an agent that runs `accept`, edits `decisions.json` or commits without approval. It does not stop a process running as the author that deliberately forges `approvals.json` or allocates a pseudo-terminal, because same-user processes are trusted (spec 002). `approve` refuses a non-terminal standard input, and `verify` in CI blocks the deploy of an unapproved entry. A stronger gate, a required reviewer on the `github-pages` environment, is listed under Alternatives.

### Data boundary

Workflow history is plaintext SQLite. Only the Source, decision ID, entry hash, reasons from a fixed set and timestamps cross the Temporal boundary. Draft text stays in `pending/`. Activities return fixed-category, non-retryable errors and log detail locally only (existing messages embed private text: `decisions.go:213`, `accept.go:169`, `analyze/runner.go:65`). `note` text passes `redact` and `check` before it is sent. The Worker sets `redact.SetLiterals` as `main.go` does.

## Hypotheses

Each can fail. Step numbers refer to the plan.

| # | Hypothesis | Pass criterion | Step |
| --- | --- | --- | --- |
| H1 | A Workflow waiting on a Signal survives a hard stop of server and Worker (`SIGKILL`) and a real reboot, using the SQLite file. | After each, the Signal is delivered and the entry is published exactly once. | 0 |
| H2 | The dev server is sufficient as the self-hosted server for one user. | Over 14 days under systemd: no unexplained restarts in `journalctl`, database growth at most 1 MB per day with the real number of open Workflows plus 10, a CLI upgrade on day 7 leaves an open Workflow able to receive its Signal, and a restore from a copy of the file works. | 3 |
| H3 | The fixed-deadline loop measures once per day without drift and recovers from suspend. | With the machine suspended across 21:00, exactly one catch-up `measured` event for the decision, counted in the state log, appears within 10 minutes of resume, the next deadline is the next 21:00, and the loop ends at `end`. | 2 |
| H4 | Splitting `Accept` into `Draft` and `Publish`, and exporting a single-decision measure, changes only the intended behaviour. | Existing `internal/decisions` tests pass except `TestAccept`, rewritten to expect a staged draft and an unchanged `decisions.json`. `metrics.json` produced from fixed fixtures is identical before and after, ignoring its `measured` date. | 1 |
| H5 | No private data reaches Workflow history. | For each Activity forced to fail with a seeded secret, a git email, the user name and the home path in its inputs, a search of the SQLite file and its WAL finds none of them in Workflow content (inputs, results, errors). The server's own metadata is excluded: it stores the database file's path and each Worker's `<pid>@<hostname>` (Step 0). A positive control, a deliberately leaking test Workflow, is found. | 2 |
| H6 | Layer 1 leaves a gap that the Workflow closes. | Measured from the state log while only Layer 1 is in use, over 3 new decisions or 8 weeks, whichever is later: at least one draft waited more than 3 days for approval, or one `measure-failed` event stayed unresolved for more than 2 days. Step 2 starts only when this holds; otherwise Layer 2 is not built and the spec is closed as Layer 1 only. | 1 |
| H7 | Workflow code can change without breaking open Workflows. | A recorded history replays against changed code using Temporal's versioning mechanism *(verify which)*. | 2 |
| H8 | The gate holds. | `approve` fails from a non-terminal; `verify` fails on an entry added by hand, on an entry edited after approval, and passes after approval; `accept` leaves `decisions.json` unchanged. | 1 |
| H9 | Concurrent writers do not corrupt shared files. | Five parallel `approve`, `note`, `close` and `Run` processes, each on a pseudo-terminal where one is required, leave `decisions.json`, `approvals.json`, `metrics.json` and the state log valid and complete. | 1 |
| H10 | The dependency cost is acceptable. | Adding the Temporal Go SDK keeps `make build lint test` under twice its current time and the binary under 3 times its current size, and the SDK's minimum Go version is at most the declared `go 1.27`. | 0 |

### Status of the hypotheses

Updated 2026-12-14. Evidence for H1, H5 and H10 is under "Step 0 results" below.

| # | Status | Note |
|---|---|---|
| H1 | Partly passed | A hard stop (`SIGKILL`) of server and Worker passed: the Signal was delivered and the entry published once. The reboot case is open. |
| H2 | Not run | Needs the units of Step 3 and 14 days. |
| H3 | Not run | The spike's loop stayed on its grid and made one catch-up measurement after a 16 s outage. This does not cover a machine suspend. |
| H4 | Not recorded | Layer 1 is built and its tests pass; the before and after comparison is not written down. |
| H5 | Passed for Workflow content | Fixed-category errors left no seeded secret, git email or user name in the database or WAL; two leak controls were found. The server's own metadata (database path, Worker `<pid>@<hostname>`) is outside the criterion. |
| H6 | Collecting | The first four drafts waited about 20 hours for approval, under the 3-day threshold. All were approved on 2026-12-14, so the 3-decision or 8-week count has not started. |
| H7 | Not run | Narrower if Workflows are short-lived (see Where Temporal fits). |
| H8 | Not recorded | Tests for the gate pass; the case "`accept` leaves `decisions.json` unchanged" is not confirmed as covered. |
| H9 | Not recorded | `TestConcurrentWriters` passes. |
| H10 | Passed | Cold build 1.47 times, binary 2.63 times (limit 3), SDK minimum Go 1.26. The project would go from 1 to 2 direct dependencies and from 26 to 98 modules. |

**Exit action for H2 after Step 3:** finish or reject the open Workflows (`decisions list`), disable and delete the two units, and remove `internal/decisionflow` and the SDK dependency in one commit. Layer 1 stays.

## Step 0 results

Run on 2026-12-14 with Temporal CLI 1.10.1 (server 1.32.2), Go SDK v1.53.0 and Go 1.27.4 on linux/amd64. The spike program is `docs/research/temporal-spike.go` (build tag `ignore`; it is not part of the module). It ran in a scratch directory and never touched `site/` or the decisions files.

Server: `temporal server start-dev --ip 127.0.0.1 --port 7233 --headless --db-filename <file>` works. State is a SQLite file plus a WAL; a nearly empty database is about 0.7 MB.

### H1: survives a hard stop (hard stop passed; reboot open)

A Workflow waiting for a `published` Signal, with a reminder Timer, was stopped with `kill -9` on the server and the Worker, then both restarted on the same file.

- After the Signal, `Draft` had run once and `Publish` once.
- With a 4 s reminder, an overdue Timer fired once after the restart and then every 4 s; it did not fire once for each missed interval.
- Reboot: **inconclusive.** A waiting Workflow, its database and the spike binary are saved in `~/.cache/spike-reboot/`. After a reboot, run `~/.cache/spike-reboot/up.sh`, then `SPIKE_OUT=~/.cache/spike-reboot/out ~/.cache/spike-reboot/spike signal reboot-1 published hash-reboot-1`. Expect one line in `out/publish.log` and one in `out/draft.log`. Delete the directory afterwards.
- Not tested: a hard stop in the middle of an Activity.

### H5: no private data in history (passed for Workflow content)

Four runs, each on a new database, searched with `grep -a -o -F` on the database and WAL before and after a graceful stop. The strings came from the environment and were not printed.

| Case | secret | email | name | home path |
|---|---|---|---|---|
| Activity holds all four, returns a fixed-category non-retryable error (also built with `-trimpath`) | 0 | 0 | 0 | 0 |
| Same, with the database file under the home directory | 0 | 0 | 0 | 1 |
| Control: `fmt.Errorf` with the four strings, as `decisions.go:213` and `accept.go:169` do | 4 | 4 | 4 | 4 |
| Control: the four strings as an Activity input | 1 | 1 | 1 | 1 |

The failure was recorded in the database (`DraftFailed` found), so zero is not an empty result, and both controls were found. Findings: the rule "fixed-category errors, detail logged locally" is required, since the naive pattern leaks everything; the single home-path match is the server storing its own database path, so the criterion covers Workflow content only; each Worker stores `<pid>@<hostname>` (the hostname appeared 47 times), which a fixed Worker `Identity` may avoid (not tested); no stack trace or source path was recorded for an `ApplicationError`. A panic in an Activity was not tested.

### H10: dependency cost (passed)

The repository was copied, a file importing the SDK's `client`, `worker` and `workflow` packages was added, and `make build lint test` and the binary were measured.

| Measure | Before | After | Ratio | Limit |
|---|---|---|---|---|
| `make build lint test`, cold cache | 44.7 s | 65.6 s | 1.47 | under 2 |
| `make build lint test`, warm cache | 2.1 s | 3.4 s | 1.6 | under 2 |
| Binary size | 12,814,719 bytes | 33,720,902 bytes | 2.63 | under 3 |
| SDK minimum Go version | | 1.26.0 | | at most 1.27 |
| Modules | 26 | 98 | 3.8 | none |

The binary margin is narrow, and only the three packages a Worker needs were linked; replay test packages and real Activities add some. The one-dependency statement in spec 002 would no longer hold.

### Comparison of three shapes

All three ran on one server with a 16 s outage (`kill -9` of server and Worker) and a 5 s interval.

| | Short Workflow | In-Workflow loop | Schedule |
|---|---|---|---|
| Job | Wait for approval, remind, publish, end | Measure until the end; handle `note` and `close` | Measure on an interval until the end |
| Workflow code | 30 lines | 38 lines | 3 lines plus the create call |
| Drift | Not applicable | None; stayed on the original grid | None; runs started within about 0.1 s |
| After the outage | The overdue reminder fired once | One catch-up measurement, then back on the grid (as specified) | One catch-up run, then the grid; 2 runs counted as skipped. The default catch-up window is 365 days. |
| End condition | The Signal | `n` measurements, or `close` | A count (`RemainingActions`, tested at 8) or a time (`--end-time`, tested: 4 runs in 11 s, then stopped) |
| `note` and `close` | Not needed | Handled by a Selector (`note` tested) | Not available; end early by pausing or deleting |

### Not tested

H2, H4 to H9; the Workflow ID conflict policy; Continue-As-New and history retention of the dev server; a real machine suspend (the outage was a process stop); a crash in the middle of an Activity; the Worker `Identity` option.

## Risks & Mitigations

| Risk | Effect | Mitigation |
| --- | --- | --- |
| Server or Worker down | Approvals, reminders and measurements wait. | Layer 1 commands and the daily timer keep working. `status` reports both units. |
| State log and `decisions.json` disagree | Wrong state shown. | `status` runs a read-only drift check: entries without a state, states without an entry. |
| Non-deterministic Workflow code | Replay fails. | All I/O, time and randomness in Activities. Replay test on recorded histories. |
| Binary upgrade with open Workflows | Replay breaks. | `install` restarts the Worker; replay test runs in `make test`. |
| Unbounded history | Large histories. | End condition caps the loop at about 30 iterations; Continue-As-New not needed *(verify)*. |
| Complexity | More units to install and operate. | H6 gates Layer 2, opt-in, one flow only. |

## Alternatives Considered

- **Layer 1 only.** It meets Goals 1, 2 and 4 and part of 3. It cannot remind or schedule per decision, and it records a failed measurement only in the state log. H6 decides from its use whether more is needed.
- **A `state` or `approved` field in `decisions.json`.** Rejected: a flag in the public file is not a gate, and the format stays fixed.
- **Temporal Schedules instead of an in-Workflow loop.** Tested in Step 0 on 2026-12-14. A Schedule measured on its interval without drift, made one catch-up run after a 16 s outage, and ended after a set number of actions or at a set time. It cannot take `note` or `close` Signals; ending early means pausing or deleting it. The loop keeps those and the end condition in one place, at about 38 lines of Workflow code against 3. Open, see Open Questions.
- **A short-lived Workflow for approval only.** Tested in Step 0. Draft, wait for a `published` Signal with a reminder Timer, publish, end: 30 lines, no drift or replay concern beyond them. Measurement stays on the daily timer or moves to a Schedule. It gives the durable waiting and the reminder that Layer 1 lacks with the fewest moving parts.
- **A reminder without Temporal.** A daily timer that notifies for drafts that waited more than 3 days is about 30 lines and needs no server. Temporal does not earn its place on this feature alone.

### Where Temporal fits in the product

Temporal fits a process with several steps that waits for something slow and must survive a crash in the middle. Its strengths here are durable waiting on a human (confirmed in Step 0), retries and time limits on slow or unreliable calls, and an inspectable Event History. It adds little to work that is short, local, safe to restart and already handled by `systemd`.

| Place | What it is today | Does Temporal add something? |
|---|---|---|
| Capture (focus, Trace2, `sync`) | A systemd timer copies and ingests files. | No. It runs often, is trivial, and a rerun is harmless. Out of scope (Non-Goals). |
| Timeline (spec 004) | A pure function from the database to HTML. | No. It has no waiting and no failure state. |
| Site publishing | CI runs `decisions verify`, then deploys. | No. GitHub Actions already does this. |
| Analysis (`analyze`) | A systemd timer runs the digest, then agent runs through `claude` (20-minute limit per run). It records `partial` and `failed` statuses and has retry tests. | Possibly, and the closest fit. It has several steps, slow, paid and unreliable calls, and partial failure that is tracked by hand. Retries, per-step time limits and an Event History would replace that bookkeeping. Out of scope for this spec (Non-Goals); a separate spec if pursued. |
| Decision approval | The state log, `approve` and `verify` (Layer 1). | Marginally. Durable waiting with reminders fits well, but the volume is a handful of decisions (H6). |
| Decision measurement | A daily timer that recomputes every entry. | A little: an end date and a recorded failure. A Schedule does this with almost no code (Step 0). |
| A product for several users | Not planned in this spec. | Yes, if it happens: many users, remote runs and per-user pipelines are what Temporal is built for. Not assessed here. |

The approval Workflow is the smallest and lowest-risk first use of Temporal in the product. It demonstrates the install, Worker and test setup, and it is not by itself the case for adopting Temporal. The analysis pipeline is the strongest candidate for a later use.
- **Required reviewer on the `github-pages` environment.** A control the agent cannot write. Deferred: it needs a second reviewer and moves approval off the machine. Revisit if accidental publication recurs.
- **Temporal Cloud.** Rejected: data leaves the machine.
- **Moving `analyze` first.** Rejected: already implemented.

## Detailed Implementation Plan

Each step ends with `make lint test` passing. A failed hypothesis stops the steps it blocks.

0. **Spike** in a scratch directory outside the repo, with no access to `site/`: a minimal Workflow with a Signal wait and a timer, run against the dev server. Settles H1, H10, the server flags, ID conflict policy, Schedules versus loop, Continue-As-New. **Done 2026-12-14** for H1, H5, H10 and the loop-versus-Schedule comparison; results under "Step 0 results", with the spike's source in `docs/research/temporal-spike.go`.
1. **Layer 1.** Refactor `Accept` into `Draft` and `Publish`; export a single-decision measure that returns in memory; one locked atomic writer for `metrics.json` (`writeAtomic` exists at `internal/install/install.go:185`); `Run` continues past a failing decision and reads the state log. Add staging, state log, `approve`, `reject`, `note`, `close`, `list`, `verify`, `backfill`, the `pages.yml` step (a Go setup step, then `go run ./cmd/workflow-tracker decisions verify --dir site/decisions`) and the `CLAUDE.md` update. Move the immediate measurement from `accept` (`main.go:156`) to `approve`. H4, H6, H8, H9. Use Layer 1 for H6.
2. **Workflow and Worker** (roadmap; only if H6 holds and the author asks) in `internal/decisionflow`, `worker` subcommand, routing of the Layer 1 commands to a Workflow when one exists, `--workflow` on `accept`, replay tests with recorded histories. H3, H5, H7.
3. **Install** (roadmap). `install --temporal` writes and enables the server and Worker units; the plain `install` does not: the Temporal units live in `assets/systemd-temporal/`, outside the directory `install` copies. Units set `Restart=on-failure` and `Environment=PATH` so `claude` is found. The Temporal CLI is not downloaded: its path and pinned version are the `temporal_bin` setting, and `install` checks them. `uninstall` stops and disables both units by name, and `install --temporal` restarts the Worker after a binary upgrade. `status` lists unit state. H2 runs for 14 days on these units.

### Files

| Path | Change |
| --- | --- |
| `internal/decisions/accept.go`, `decisions.go` and tests | Modify: split, export, single writer, continue on failure. |
| `internal/decisions/state.go`, `approve.go`, `verify.go` and tests | Create: state log, staging, approval, verification. |
| `internal/decisionflow/` | Create: Workflow, Activities, types, replay tests with `testdata/` histories. |
| `cmd/workflow-tracker/main.go` | Modify: `decisions` subcommands, `worker`, `--workflow`. |
| `internal/install/install.go`, `status.go` and tests | Modify: `--temporal`, enabled-unit list, uninstall order, status output. |
| `internal/config/config.go` | Modify: `temporal_bin`, `measure_days`. |
| `assets/systemd-temporal/` | Create: `workflow-tracker-temporal.service`, `workflow-tracker-worker.service`. |
| `site/decisions/approvals.json` | Create: approval records. |
| `.github/workflows/pages.yml` | Modify: run `decisions verify` before the build. |
| `internal/decisions/accept.md`, `README.md` | Modify: describe staging and approval. |
| `CLAUDE.md` | Modify: the accept flow becomes accept, show, approve in a terminal; agents do not edit `decisions.json`. |
| `specs/002-workflow-tracker-mvp.md` | Modify: the one-dependency statement (line 150) once H10 passes. |
| `go.mod`, `go.sum` | Modify: Temporal Go SDK. |
| `docs/research/temporal-spike.go` | Create: the Step 0 spike program (excluded from the build). Its results are in this file. |

## Verification Plan

1. Hypotheses H1-H10 recorded as passed or failed with the evidence.
2. With the server stopped and no Worker, `accept`, `decisions approve`, `decisions list` and the daily timer behave as in Layer 1.
3. `accept N` leaves `decisions.json` unchanged and prints the draft. `approve` from a pipe fails. `approve` from a terminal publishes once, and a second `approve` for the same Source is a no-op.
4. `backfill` on a terminal, then `verify` passes; `verify` fails after hand-adding an entry or editing an approved one; the CI step fails the deploy. `backfill` and `note` from a pipe fail. With approvals already present, `backfill` refuses and `approve-existing <id>` approves a pre-existing entry once, and refuses an entry that was edited after its approval.
5. With `accept N --workflow` (Step 2): reboot while `awaiting-approval`, then `approve`: the entry appears once and the Workflow reaches `measuring`. A reminder fires after 3 days (shortened by an environment variable for the test).
6. A forced `Measure` failure writes `measure-failed` to the state log and the next day's run still happens.
7. `reject` leaves `decisions.json` unchanged and the same Source cannot be drafted again without `--force`.
8. `uninstall` removes both units, and unsets nothing it did not set.

## Open Questions

- Should the measurement window end earlier when the metric stays at its target for a set number of days?
- Should the GNOME panel icon open `decisions list`? Approval stays terminal-only.
- Is Layer 2 the short approval Workflow with measurement left to the daily timer or a Schedule, or the in-Workflow loop? Step 0 supports the short Workflow as the smaller change (see Alternatives Considered).
- One binary or two? With the SDK linked, the binary goes from 12.8 MB to 33.7 MB. If the CLI starts and signals Workflows through the `temporal` CLI, only a separate worker binary imports the SDK and the main binary keeps its single dependency.
- Reminder channel: a desktop notification (`notify-send`) is assumed.
- Should the first Temporal use be the approval Workflow or the analysis pipeline (see Where Temporal fits)?
