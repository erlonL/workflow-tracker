# Analysis-side spec conformance (2026-12-08)

Scope: `internal/analyze` (with `prompts/`), `internal/transcripts`, the `analyze` wiring in `cmd/workflow-tracker`. Judged against `specs/002-workflow-tracker-mvp.md` and V2 in `docs/research/mvp-verification.md`. `analyze` was run only in a temporary sandbox with a fake `claude`.

(The reviewing subagent could not write this file, so the orchestrator saved its findings here. N1, K2 and the runner flags were re-checked against the code.)

## Runner flags vs V2

They match V2 exactly and in order (`runner.go:18-29`):

| V2 | Code |
|---|---|
| `-p` | `-p` |
| `--tools Read,Grep,Glob` | same |
| `--disallowedTools Bash Edit Write NotebookEdit WebFetch WebSearch` | same |
| `--strict-mcp-config --mcp-config {"mcpServers":{}}` | same |
| `--add-dir <dir>` (repeated) | same |
| `--permission-mode dontAsk` | same |
| `--no-session-persistence` | same |
| `--output-format text` | same |
| `--` then the prompt | same |

The CLI runs in `reports/<run-id>`, with stdin from `/dev/null` and a 20-minute timeout. The fake CLI received exactly this argv. The safety boundary conforms to the spec.

## Bugs

- **N1: pending and failed retros are never retried** (`analyze.go:195`). Spec line 98 says failed retros are retried in the next run. Sessions are kept only if `End >= since`. A session whose retro failed, or was still pending (changed less than 2 h before `until`), ends before the next run's `since`, so it drops out of every later run. It never gets a retro and never reaches a sub-run. Reproduced: the second run reported "No activity". **Fix:** also keep sessions with more than 3 user messages, no retro for their current size, and an `End` within 7 days before `since`.
- **N2: no focus gap without focus data or at the window edges** (`bundle.go:126-136`). Reproduced: a week with no focus events gave "Focus gaps: none". **Fix:** treat `since` and `until` as boundary points, and report the whole window as a gap when there are no events.
- **K1 (known): sessions.md "no retro" wording** (`bundle.go:105`, `prompts/subrun.md:5`). Confirmed. Pending sessions are never written to sessions.md, so a "retro pending" label is not needed. **Fix:** write "no retro (3 or fewer user messages)" and update the golden file.

## Spec gaps

- **N4:** failed sub-runs appear in the report but not in `gaps.md`, while the spec's Failure Behavior table says "Listed in the report and `gaps.md`". **Fix:** add a gaps.md line for each failed sub-run (or change the spec wording).
- **N5: `defaultSince` uses the newest run by run-id** (`analyze.go:148-165`). After a manual backfill (`--until` in the past), the next default run starts at that older `until` and re-analyzes an overlapping window. **Fix:** take the maximum `until` across ok/partial runs.

## Nits

- **K2 (known): exit 1 on `partial`** (`analyze.go:140-142`). The systemd unit will be marked failed on a partial run. **Fix:** return nil for `partial`; keep a non-zero exit for `failed`.
- **K3 (known): a read-only open creates `-wal`/`-shm`** (`store.go:123`). The files are 0600 and harmless; `immutable=1` would be unsafe while sync writes. **Fix:** reword the spec ("opens SQLite read-only; WAL side files may appear"), not the code.
- **K4 (known): prompts say "one week"/"weekly"** (`prompts/subrun.md:1`, `prompts/merge.md`). **Fix:** say "the analysis window".
- **N3:** an empty `unassigned/` folder still gets a sub-run, which costs quota. **Fix:** skip folders with no records.
- **N6:** symlinked project folders and nested repositories are skipped by the commit scan (see also git-coverage.md (g)).
- **N7:** two runs started in the same second fail with "file exists" (run-id resolution). Low impact because of the lock.
