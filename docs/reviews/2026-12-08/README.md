# Review 2026-12-08: Phases 1-4

Reviewed: commits f382a79..5e1510d, judged against `specs/002-workflow-tracker-mvp.md` and `docs/research/mvp-verification.md`.

| File | Content |
|---|---|
| [git-coverage.md](git-coverage.md) | What sync and analyze record for real git activity (scratch repos, cases a-h) |
| [capture.md](capture.md) | Spec conformance: config, store, redact, sync, CLI, extension |
| [analysis.md](analysis.md) | Spec conformance: analyze, prompts, transcripts, V2 flags |
| [tests.md](tests.md) | Test quality and untested paths |
| [mechanical.md](mechanical.md) | build, lint, test, race, vet, extension syntax, privacy grep |
| [live-data.md](live-data.md) | Read-only counts from the live `tracker.db` |

**Overall.** Build, lint, tests, race, vet and the extension syntax check all pass. The `claude` runner flags match V2 exactly. Commits, branches, pushes (including the exit code of a rejected push), fetches and pulls in repos directly under the root are captured. Worktrees under `<repo>/.claude/worktrees` are captured too. Scratch git activity in `/tmp` and analyze's own `git log` are excluded. The findings below are ranked. **Blocks P5** marks a finding that the Phase 5 timers would make worse automatically, or that Phase 5 code touches directly.

## Fix status (updated after the fixes, uncommitted)

Fixed and tested: #1, #2, #3, #4, #5, #6, #7, #8, #9, #10, #11, #13, #14, #18. #20 is fixed except `docs/archive/002-workflow-tracker-mvp-pre-cut.md:410` (a private project name in an example line; the edit was blocked by the permission check and is left for the author).

Not fixed (not chosen): #12 (spec note), #15, #16, #17 (done in Phase 5), #19, #21, and the test gaps listed below.

One regression found and fixed while combining the fixes: a window whose only activity was omitted read-only git commands ended as `failed`; it now ends `ok` (`TestNoRecordsNotFailed`).

Checks after the fixes: `make build lint test`, `go test -race -count=1 ./...` and `gofmt -l .` are clean.

## Ranked findings (as reviewed, before the fixes)

| # | Type | Finding | Source | Smallest fix | Blocks P5 |
|---|---|---|---|---|---|
| 1 | bug | **Pending and failed retros are never retried.** Sessions are selected by `End >= since`. A session still pending at run time (changed within 2 h of `until`), or whose retro failed, falls before the next run's `since` and is never summarized or analyzed. Spec line 98 says failed retros are retried. With a weekly timer, every session that ends in the last 2 h before the run is lost. | analysis.md N1; `internal/analyze/analyze.go:195` | Also select sessions with >3 user messages, no retro for their current size, and `End` within 7 days before `since`. | **yes** |
| 2 | spec gap | **Claude Code's and the editor's own git calls swamp real activity.** In the live Trace2 file, one 20-minute window held about 700 top-level commands in this repo: `remote` ×333, `rev-parse` ×191, `config` ×182 from Claude Code, and `diff`/`status` ×100 from the editor, against a handful of real actions. All of them pass the root filter and land in `git_commands` and the bundle. Hundreds of plumbing lines per active hour make it hard for the sub-run to see the real commits, pushes and branch work. | orchestrator check of `trace2/events.jsonl` (command names only); git-coverage.md (h) note | Keep capture as is (the spec says every command). In the bundle export, leave out read-only plumbing (`rev-parse`, `remote` without args, `config` reads, `status`, `diff`, `ls-files`, `cat-file`, `for-each-ref`) and add a line count of what was left out. Alternative: a prompt note only, which does not reduce the volume. | **yes** (the weekly bundle is the first consumer) |
| 3 | bug | **`analyze` exits 1 on `partial`,** so the systemd unit is marked failed on a normal partial run. | analysis.md K2; `analyze.go:140-142` | Return nil for `partial`; keep the non-zero exit for `failed`. | **yes** |
| 4 | spec gap | **Credentials in `git config <http.*/credential.*> <value>` and `--config[=]http.*=…` are stored unredacted.** Spec line 112 promises those values are removed; the component list (line 194) only names `-c`/`--config-env`. | capture.md G1; `internal/redact/redact.go:31-49` | Treat `--config` like `-c`. When the subcommand is `config`, redact the argument after a sensitive key. Add two test cases. | **yes** (unredacted data piles up once the timer runs) |
| 5 | bug | **Nested repos lose their commits.** `commits()` only scans direct children of the root, but the spec says "every repository under the root". Their commands are also filed under the top folder's name. | git-coverage.md (g); `analyze.go:353-368` | `filepath.WalkDir` the root and stop descending at each `.git` directory. | no |
| 6 | bug | **A linked worktree placed directly in the root doubles its repo's commits.** A `.git` file is accepted as a repo, and `--all` then lists the same commits again. | git-coverage.md (c); `analyze.go:365` | Require `.git` to be a directory. | no |
| 7 | spec gap | **`git log --all` brings in other authors' remote-tracking commits and stash internals.** Commit lines have no author, so these read as the user's own work. | git-coverage.md (f); `bundle.go:209-210` | Use `--branches` instead of `--all` and add `%an` to the format. Trade-off: commits on a detached HEAD are missed. | no |
| 8 | bug | **No focus gap is reported when a window has no focus data, or at the window edges.** A week without focus data says "Focus gaps: none". | analysis.md N2; `bundle.go:126-136` | Treat `since`/`until` as boundary points; report the whole window as a gap when there are no events. | no |
| 9 | bug | **The sessions.md "no retro" wording led the merge model to call a 2-prompt session a gap.** | analysis.md K1; `bundle.go:105`, `prompts/subrun.md:5` | Write "no retro (3 or fewer user messages)". A pending label is not needed, because pending sessions are left out. Update the golden file. | no |
| 10 | bug (low) | **A sync killed between commit and file delete re-inserts the same rows next run.** There is no unique key. | capture.md B1, tests.md #2; `internal/sync/sync.go:139-151` | `UNIQUE(sid)` on `git_commands` and `INSERT OR IGNORE`. Cheapest before real data accumulates. Focus duplicates can stay (rare, harmless). | no (cheaper now) |
| 11 | spec gap | **Failed sub-runs are missing from `gaps.md`,** although the Failure Behavior table says they are listed there. | analysis.md N4 | Append a gaps.md line per failed sub-run. | no |
| 12 | spec gap | **A linked worktree outside the root loses its commands.** Trace2's `def_repo` only has the worktree path. Its commits still appear through the main repo. This matches the spec as written. | git-coverage.md (c); `sync.go:239-259` | Doc only: add a sentence to spec Sync step 2. | no |
| 13 | nit | **The empty `unassigned/` folder still gets a paid sub-run.** | analysis.md N3 | Skip folders with no records. | no |
| 14 | nit | **`defaultSince` takes the newest run by ID,** so after a backfill (`--until` in the past) the next window rewinds. | analysis.md N5; `analyze.go:148-165` | Use the maximum `until` of ok/partial runs. | no |
| 15 | nit | **A transcript deleted during the walk (Claude Code's 30-day cleanup) fails the whole sync run.** | capture.md N5 | Ignore `fs.ErrNotExist` for that file. | no |
| 16 | nit | **The store is opened and the schema created before the sync lock is taken.** Two first runs at once can fail. | capture.md N3; `cmd/workflow-tracker/main.go` | Take the lock first. | no |
| 17 | nit | **`focus.jsonl`/`events.jsonl` names are hard-coded in sync.** install and status need the same paths. | capture.md N6 | `Config.Trace2File()`/`FocusFile()`, used in Phase 5. | done in P5 |
| 18 | nit | **The prompts say "one week"/"weekly"** although the window varies. | analysis.md K4; `prompts/subrun.md:1`, `prompts/merge.md` | Say "the analysis window". | no |
| 19 | nit | **A read-only DB open still creates `-wal`/`-shm` (0600).** | analysis.md K3; `store.go:123` | Reword the spec; keep the code. | no |
| 20 | nit | **Privacy in docs:** a private project name appears in 4 lines of `docs/archive/review-run1/`; `/home/<user>` paths appear at `docs/research/editor-activity.md:31` and `docs/research/zed-focus-capture.md:17`. | mechanical.md; orchestrator grep | Replace them with generic names or `~`. | no |
| 21 | nit | **Other capture nits:** git creates the Trace2 file 0644 (the 0700 directory protects it); an existing `tracker.db` is not chmodded to 0600; two `analyze` runs in the same second fail with "file exists". | capture.md N1, N4; analysis.md N7 | Leave as is, or a one-line chmod on open. | no |

## Accepted or matching the spec (no change)

- **A command that outlives the gap between two syncs loses its exit code** (`exit_code` NULL). The spec makes it nullable (capture.md N2, tests.md #1).
- **When a transcript is replaced through `.superseded-*`, the archive copy is overwritten.** The spec says "the copy overwrites the previous one". This has not been seen locally (V4).
- **If Claude Code renames `cwd`, transcripts silently stop being copied** (capture.md G2). A fallback would be a new mechanism; `status` in Phase 5 can show the last copy time instead.
- **Git calls made by tools inside a project (e.g. `go build` VCS stamping) count as activity.** This is "every git command" by design; finding 2 covers the volume.

## Tests (tests.md)

The redact, transcripts, store, sync and analyze tests assert spec behaviour. `cmd/workflow-tracker` has no tests. Each fix above should come with its own test. Gaps that are not covered by a finding: a run ending `failed`, a failed retro → partial plus gaps.md entry, and citation IDs wrapped in Markdown.

## Live data (live-data.md)

`tracker.db` has 0 `git_commands`, 1 focus event, 43 transcripts and 4 clean sync runs. The current `trace2/events.jsonl` (2.4 MB) was started after the last sync. It contains this review session's activity: Claude Code and editor plumbing in this repo, which the next sync will ingest as real activity, plus about 24 commands from a review subagent's scratch setup in `/tmp`, which the root filter drops.
