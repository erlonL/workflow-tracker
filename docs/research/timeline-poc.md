# Timeline proof of concept

- **Date:** 2026-12-14
- **Spec:** [004 Clustered Workflow Timeline](../../specs/004-timeline.md)
- **Status:** Proof of concept. Implemented and run on live data. The spec is updated with the findings, problems 1 to 3 are fixed and the tests of the verification plan are written (see "Done since the first run"). Problems 4 to 6, the shared `git log` helper and the caveats remain.

## What was built

`workflow-tracker timeline [--since DATE] [--until DATE] [--gap DURATION] [--out FILE]` writes one self-contained HTML file. It reads the database read-only, the transcript archive and `git log --branches` for each repository under the code root. It makes no model call and no network request.

| Part | Where |
|---|---|
| Loading, clustering | `internal/timeline/timeline.go` |
| SVG and HTML renderer | `internal/timeline/render.go` |
| Tests (gap rule, split sessions, render) | `internal/timeline/timeline_test.go` |
| Subcommand | `cmd/workflow-tracker/timeline.go`, one case and one usage line in `main.go` |

The page has:

- **Graph view.** One lane per project on a shared time axis. A session is a branch that leaves the lane and rejoins it, with activity drawn solid and idle time dashed. A commit is a circle, a successful git write a grey tick, a failed git command a red cross. Overlapping sessions of one project stack in parallel tracks.
- **Clusters view.** The same blocks reduced to one bar per block.
- **Blocks table.** One row per block with project, span, length, session, commit and failed-command counts, and the record IDs. Clicking a row or a block highlights the other.
- **Block-count row.** The number of blocks at gaps of 10m, 20m, 30m, 45m, 1h and 2h for the window, so the gap can be chosen from the page.
- **Focus strip.** Focus intervals by app, in a separate row because focus has no project yet.
- **Gaps panel.** Repositories that could not be read, unparsed transcripts, and the focus limitation.
- Idle spans over 4 hours fold into a fixed-width hatched break. Every element carries its record ID in a `data-id` attribute and a tooltip.

## Run on live data

Window 2026-12-07 01:20 to 2026-12-14 01:20, default gap 20 minutes.

| Measure | Value |
|---|---|
| Events drawn | 394 in 5 lanes |
| Sessions, commits, failed git commands | 64, 66, 13 |
| Blocks at gap 10m / 20m / 30m / 45m / 1h / 2h | 49 / 31 / 24 / 23 / 22 / 20 |
| Page width | 5,818 px |
| File size | 435 KB |
| Script errors, network requests (headless Chrome) | 0, 0 |

## Findings that change the spec

1. **Clustering by session span does not work.** The spec counts a session's start and end as its events. On live data that gave 13 blocks at every gap from 10m to 2h, with blocks of 16h15m and 24h15m, because sessions stay open overnight. The POC clusters a session by the times of its own records instead: a session is split into runs separated by more than the gap, and each run belongs to the block it falls in. With that rule the gap changes the result (49 down to 20 blocks) and the page narrowed from 9,303 px to 5,818 px.
2. **Read-only git commands must be left out.** Drawing failed read-only commands produced 1,703 failure marks, almost all editor tooling (`git config --get` on an unset key exits 1). Skipping everything `gitfilter.ReadOnly` accepts, as the analysis bundle does, leaves 13 real failures (for example `git pull` exit 128, `git commit` exit 1). The spec's data table should state the filter.
3. **A longer default gap fits better.** With finding 1 applied, the block count falls from 49 to 31 to 24 between 10m, 20m and 30m, and only from 24 to 20 between 30m and 2h. 30 minutes looks like a better default than 20; one week of one author's data is not enough to settle it.
4. **The lane form works.** The lanes-with-branches reading of "Git flow" (decision 1 of the spec) is readable on a week of real data in both views. The alternative, a vertical `git log --graph` list per day, was not built.

## Problems found

| # | Problem | Effect | State |
|---|---|---|---|
| 1 | The label-fit check counted bytes (the `·` is two) at 5.6 px per character, and had no shorter form | Wide blocks showed only a duration instead of "project, length, sessions, commits" | Fixed: counts characters at 5.5 px plus 10 px, measured against 5.0 to 5.6 px in Chrome, and falls back to "project · length", then the length |
| 2 | A session split across blocks counted once in each block | The table's session column added up to more than the 64 sessions in the header | Fixed: a session counts where it starts and as "continued" in later blocks |
| 3 | A fold label at the window edge overlapped an hour tick label | Cosmetic, seen as `8h38m07h` | Fixed: fold labels have their own row |
| 4 | Block labels of adjacent short blocks can touch | Cosmetic; hidden when the block is too narrow, but not checked against neighbours | Open |
| 5 | Focus is drawn as one rectangle per interval, 1,543 in this window | Works at this size; the DOM grows with the window, and nothing was measured on a month | Open |
| 6 | Focus is not clustered and has no project | Expected until issue #2 (Zed workspace) lands; the gaps panel says so | Open |

## Caveats

- **Activity means any main-transcript record.** The run times use every record of the session, so a long tool run or a model reply counts as activity, not only the author's prompts. Whether prompts alone give a better picture was not tried.
- **Commits are not filtered by author.** `git log --branches` lists commits on every local branch with the committer date, so a rebase moves a commit in time.
- **Each transcript in the window is read a second time** for its record times. Load time was not measured.
- **The default output path is unchecked in a sandboxed browser.** The snap build of Firefox cannot open files under `/tmp`. The default output is `<data dir>/timelines/`; whether the snap can read it was not tested.
- **`gitLog` is a copy** of the helper in `internal/analyze/bundle.go`, with one field fewer. It should be shared.
- **The 4-hour fold, the 15-minute padding and the layout sizes are constants,** not flags.
- **Judged by screenshots only.** Hover, click-to-scroll and the view toggle ran without script errors, but nobody exercised them by hand in a full browser during the POC.

## Done since the first run

- **Spec 004 updated** with the clustering rule (finding 1), the git filter (finding 2), the default gap of 30 minutes (finding 3) and the graph form as a decision (finding 4). The command default is 30 minutes.
- **Problems 1 to 3** fixed, as in the table above.
- **Golden file** for the fixture: `internal/timeline/testdata/fixture.html`, rewritten with `go test ./internal/timeline -update`. The test pins the local zone to UTC.
- **Citation check**, as a test on the fixture. On live data it found one of 55 IDs of the report of 2026-12-14 missing for the window 2026-12-09 to 2026-12-14: `f-1809`, a focus record in the middle of an interval, because only the first and last were written. Each focus interval now carries all of its record IDs in `data-ids`, and all 55 appear.
- **Redaction test** through `Load`, on a real temporary repository whose commit subject and recorded command hold an AWS key. It fails when `redact.Text` is removed from the commit label. The same test covers a broken repository: it becomes a gap and an empty lane, and `Load` does not fail.
- **Command tests:** an empty window, a zero gap and a bad date are errors that say so; a missing database is an error that names the step ("open database"); the file is written with mode 0600 and the default path is under the data directory.
- **README** command row.

## Not done

- The `gitLog` helper is still a copy of the one in `internal/analyze/bundle.go`.
- Problems 4 to 6 and the caveats above.
- Hover, click-to-scroll and the view toggle have not been exercised by hand in a full browser.
- The tests do not run the binary, so the non-zero process exit comes from `main`, shared with the other commands, and is not tested for `timeline`.

## Suggested next steps

1. Share the `git log` helper with `analyze`.
2. Decide whether prompts alone should define a session's activity (spec open question 2).
3. Revisit the focus strip after issue #2.

## Reproducing

```
go run ./cmd/workflow-tracker timeline --out ~/Downloads/timeline.html
```

The file holds commit subjects, command lines and session IDs. It is written with mode 0600 and is not part of `site/`.
