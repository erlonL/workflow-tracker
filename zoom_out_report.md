# Stage 5: Initial Zoom Out Review

- **Target:** `specs/002-workflow-tracker-mvp.md` (full file, lines 1-712)
- **Date:** 2026-12-08 (review run 2; run 1 reports archived in `docs/archive/review-run1/`)
- **Reviewers:** `egm-zoom-out` (standard `zoom-out-standard`), `egm-inventive-catalyst` (Mode: REVIEW)
- **Context:** `specs/001-gnome-activity-capture.md`, `docs/research/*.md` (6 files), `docs/archive/design_draft_broad_mvp.md`, `docs/archive/002-workflow-tracker-mvp-pre-review.md`

---

## Part A: Zoom Out (simplicity and scope)

**Verdict:** The objective and motivation are clear (lines 10-30), so the context-sufficiency check passes. The design fails the simplicity and anti-weeds checks. The core loop (record activity, analyze weekly) sits under a collector daemon, a custom socket protocol, per-repository git hooks, a transcript versioning copier, and a multi-run analysis pipeline. Several of these pieces are justified only by problems the document itself says the simpler option does not solve.

**Reuse search:** The repository contains no code, so no in-repo utility can be reused. The Alternatives section (lines 279-345) never mentions evaluating an existing tool for focus capture, transcript retention, or agent-log archiving. The reviewer did not read the project-root README, so the project-alignment check is incomplete.

### Findings

1. **Blocker: per-repository git hooks layer** (lines 190-197, 526-543, 611-613, 655). The hooks exist to add what Trace2 misses: rewritten commits, the refs a push attempted, and commit identity. Line 199 admits that hooks cannot report which refs the remote accepted, so push success is still inferred from the push command's exit code. Commit details are read from `git log` anyway (lines 199, 245). Trace2 already records every command, its exit code, and its repository. Simpler design: Trace2 only, plus `git log` at analysis time. This removes five hook scripts, the chaining and rename logic, the `core.hooksPath` refusal, `register`/`unregister`, the 500 ms hook client, and the approximate hook-to-Trace2 join (lines 359, 570). It also removes the open problem of hook records with a null sid.
2. **Major: custom focus transport** (lines 139, 176, 391-406, 630-636). A seq-numbered NDJSON protocol with per-message acks, a 5 s ack timeout, 10 s reconnects, an epoch table, and gap bookkeeping (lines 381-382, 404-405) serves a goal of focus intervals. Simpler: the extension appends timestamped JSON lines to a file and analysis reads them; gaps are inferred from missing ranges or start/stop markers. This would require revisiting spec 001 decision D002 (line 90).
3. **Major: long-running collector daemon** (lines 96, 172-183, 474-479). Three loops, a writer goroutine with a request channel (line 476), flock locking, panic recovery with a 5 s restart, and a SIGTERM path. Channel serialization duplicates what SQLite transactions and WAL already provide. Simpler: one short-lived CLI run by a systemd timer every 15 minutes. The rejection of a separate copy timer (line 317) rested on needing two writers, which one short-lived process avoids. Caveat: Trace2 needs a listening socket (line 177), which needs a daemon; if the Trace2 socket path is dropped, the daemon may no longer be needed.
4. **Major: transcript copier versioning** (lines 178-181, 501-516). The decision table covers shrink, same-size mtime changes, and byte-prefix comparison, writing `.v<N>` files, a `source_missing_since` column, and a `transcript_files` table. Transcripts are normally append-only; the spec does not show rewrites happen. Simpler: keep the latest copy and recopy when the source is newer. Also check whether Claude Code's `cleanupPeriodDays` setting can extend retention and remove the copier entirely (not verified by the reviewer; the Alternatives section does not mention it).
5. **Major: analysis pipeline size** (lines 100, 205-238, 339, 556-560, 578, 583-595). Retros via an external skill (lines 111, 345), retro selection and retry (218-222), per-project sub-runs (227-230), a merge run (231-233), a citation checker (234, 559), flock locking (556), process-group timeouts (578), and runner prompt variants (583). The only stated reason for split runs is cost (line 100). Ask for a reason beyond cost, or cut sub-runs until a real report overflows the context window. The claim that retros are needed because whole-transcript reads are unaffordable should be measured first.
6. **Major: two runners and runner variants** (lines 102, 343, 358, 417, 576-577, 583). Both CLIs need deny-flag verification (V2), sandboxing, output capture, and their own prompt variants. Ship one runner; add Codex when a need appears. Analyzing sessions from both tools (line 102) does not require two runners.
7. **Major: store and data model** (lines 376-389, 459-460). Six tables, a schema version with newer-version refusal, WAL and busy-timeout settings, read-only analyze opens, a typed `Insert(tx, row any)` switch, and separate `collector_runs` and `source_epochs` tables. Much of this serves the daemon and socket protocol. If findings 1-3 are accepted, the store shrinks to a few append-only tables or JSONL files. The rejection of flat files (line 292) rests on time-range queries, which weakens if sources are read in one pass at analysis time.
8. **Major: speculative fallbacks and tuning** (lines 359, 393, 496, 498, 530, 532, 570, 578). The 64 KiB line limit, 16 KiB truncation, a 5-minute stale-Trace2 sweep (498), the atexit fallback (496), the 5 s approximate join (570, which exists only if V3 fails), and the 500 ms hook deadline each handle an unobserved case. Remove them or move them to a "decide if it happens" list.
9. **Major: altitude drops in the implementation plan** (lines 347-683). About half the document is file-by-file detail: Go signatures (459), channel types (476), shell template steps (539-543), systemd settings (619-621), JSON message fields (402-406), and a test list (640-657). Cut to the components that remain after simplification.
10. **Major: configuration surface** (lines 444, 450-452). Seven settings plus an unknown-key error, none requested by the author. Hardcode defaults; keep a setting only for a concrete need.
11. **Nit: status and gap surfaces** (lines 201, 413, 444). `status` has six kinds of output and `gaps.md` seven sections. One gaps section with time ranges and a reason string covers them.
12. **Nit: capture indicator** (lines 98, 327-328, 630). A two-state panel icon is extra UI; `status` already reports connection state. Keep only if the author still wants it.
13. **Nit: redaction rule 2** (lines 203, 521-524). Redacting `-c http.*` and `credential.*` values is a niche case given owner-only local storage (line 254).
14. **Nit: missing reuse check** (lines 279-345). Record whether an existing activity watcher, GNOME focus tool, or transcript-archiving tool was evaluated.

**What holds up:** The scope cut (lines 285-287), rejection of browser and editor capture, keeping all history (line 92), and the Step 0 checks (lines 351-361).

**Suggested simplification order:** (1) drop per-repo hooks, rely on Trace2 plus `git log`; (2) replace the focus socket protocol with an append-only file; (3) replace the daemon with a timer-run command if the Trace2 socket is dropped; (4) one analysis run, one runner; (5) remove copier versioning and the config surface.

---

## Part B: Inventive Catalyst (REVIEW mode)

**Verdict:** False compromises detected.

### Finding B1 (Major): hook latency vs. durability
- **Scope:** Git Capture (lines 189-199), Failure Behavior (264), Verification Plan (695).
- **False compromise:** Hook records go over the socket with a 500 ms deadline (lines 197, 532) and are dropped when the collector is down (264), to keep commits under 1 s (695). Latency and durability are treated as a forced choice.
- **Resolution (Extraction + Preliminary Action):** The hook appends one line to a per-user spool file (O_APPEND, 0600, unique hook ID) and returns. The collector drains the spool on start and on a timer, deduplicating on the ID via the existing unique constraints (382).
- **Secondary liabilities:** Spool growth needs rotation and a lock; two intake paths to reconcile; crash-between-drain-and-delete needs an idempotency rule; a second store with its own failure modes.

### Finding B2 (Major): focus data lost on every reconnect
- **Scope:** Socket protocol and acks (lines 266, 382, 404, 405, 636).
- **False compromise:** Messages since the last ack are lost on close (266) and not replayed (636), even though the `(epoch_id, seq)` unique constraint (382) and the seq gap rule (405) make replay safe. The 10 s reconnect policy (636) makes the loss recurring.
- **Resolution (Beforehand Cushioning):** A bounded in-memory replay buffer in the extension; on reconnect, a resume hello naming the existing epoch and last acked seq, then replay. Duplicates are discarded by the constraint. Epochs then mean only true restarts.
- **Secondary liabilities:** Collector must accept resume for an existing epoch; buffer overflow must record a gap; epoch semantics (110, 404) need updating.

### Finding B3 (Major): transcript freshness tied to collector uptime
- **Scope:** Transcript copy (lines 46, 178, 183, 264, 270, 511-516); Analysis snapshot (214, 216).
- **False compromise:** Pruning protection exists only while the collector runs (46, 270), and the copy decision depends on SQLite rows (511). Analysis runs without the collector (214) but may read a stale archive (216).
- **Resolution (Segmentation + Intermediary):** Make copying a file-only, idempotent function decided from the archive files, guarded by a file lock. Run it from the collector timer and as the first step of every analyze run. SQLite stays an index.
- **Secondary liabilities:** Lock must cover two writers; more file reads; analyze gains an archive write path, which conflicts with "analyze writes files only" (214).

### Finding B4 (Major): hooks rebuilt by approximate joins
- **Scope:** Git Capture (lines 189-195, 199, 313, 570); Trace2 loop (177, 497).
- **False compromise:** Five per-repo hooks with rename-and-chain logic and a `core.hooksPath` refusal (195) exist mainly to link commands to sids and record hashes and push refs (199, 570), which the design then rebuilds through approximate joins (570) and `git log` (199). The spec never checks whether Trace2 child-process events already name hook runs with the parent sid.
- **Resolution (Extraction):** Add a Step 0 check (under V4): do Trace2 child events name hook runs and carry the parent sid and arguments? If yes, drop hooks and read new commits from the reflog at each kept command's exit. If no, keep hooks as the only tracker-owned write in the repository. Either way, state that commit hashes come from the reflog.
- **Secondary liabilities:** Push ref intent (199) is lost without pre-push; reflog reads add per-command cost; coverage depends on git 2.43 (349).

### Finding B5 (Major): split analysis runs even for small weeks
- **Scope:** Analysis Run (lines 100, 227-236, 277, 339).
- **False compromise:** Line 100 admits the per-project split costs more runs than a single pass even for small weeks, and keeps it as the default.
- **Resolution (Dynamics / adaptive batching):** Estimate bundle size; one pass under budget; otherwise group small projects and split only oversized ones; merge only when there is more than one sub-run.
- **Secondary liabilities:** Less predictable output at the boundary; token budget needs tuning; two bundle modes; golden-file tests (653) double.

### Finding B6 (Nit): Trace2 commands spanning a restart vanish without a gap marker
- **Scope:** Trace2 loop (line 498).
- **False compromise:** In-memory Trace2 state is lost on restart; line 498 assumes this falls inside the collector-down gap, which holds only for commands that ended during downtime.
- **Resolution (Self-Service):** Persist open sids through the writer; on startup mark them unknown-end in `git_commands`.
- **Secondary liabilities:** A write per start and exit; reconciliation must handle sids that never end.

### Finding B7 (Nit): unredacted transcripts sent to analysis
- **Scope:** Transcript retention and analysis input (lines 40, 229, 254, 257).
- **False compromise:** Tool output is copied verbatim (40) and quoted in analysis (229); redaction applies to Git arguments (521) but not transcripts; exposure is accepted as matching existing CLI use (257).
- **Resolution (Extraction):** Keep the verbatim 0600 copy as evidence; derive a scrubbed copy for analysis, retros, and quotes.
- **Secondary liabilities:** Scrubbing is imperfect; citations must map back to the verbatim copy.

---

## Cross-reviewer notes (orchestrator)

- Both reviewers independently target the per-repository hooks (A1, B4). A1 proposes dropping them outright; B4 proposes a Step 0 check first. B4 is the lower-risk path because it does not assume Trace2 coverage.
- A2 (drop the socket protocol) and B2 (add replay to it) pull in opposite directions. A2 removes the problem; B2 adds state to keep the current shape. A2 conflicts with spec 001 D002.
- A5 and B5 agree that unconditional split runs are unjustified; B5's adaptive batching keeps the split for large weeks.
- Several Part A findings (A1, A2, A5, A6) re-raise decisions the author already made after review run 1 (per-repo hooks, two runners, split sub-runs, keeping retros; see `docs/archive/review-run1/goldfish_review_report.md`). They are recorded here as reviewer output, not as new author decisions.
