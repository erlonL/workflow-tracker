# Test quality review (2026-12-08)

Scope: every `_test.go` file at commit `5e1510d`, read against `specs/002-workflow-tracker-mvp.md` (the spec) and `docs/research/mvp-verification.md` (Step 0). No source or test file was changed.

`go test -count=1 -cover ./...` was run with `HOME`, `XDG_DATA_HOME` and `XDG_CONFIG_HOME` set to a `mktemp -d` folder and `GIT_TRACE2_EVENT=0`. All packages pass.

| Package | Coverage | Verdict |
| --- | --- | --- |
| internal/redact | 100.0% | Checks spec rules, but only the forms the component table names |
| internal/transcripts | 88.7% | Checks spec rules on the V4 samples; strong |
| internal/analyze | 84.6% | Checks spec rules for the ok path and one partial path; failure statuses untested |
| internal/sync | 83.4% | Checks spec rules for the steady state; crash and long-command paths untested |
| internal/config | 86.8% | Adequate for its small surface |
| internal/store | 81.3% | Checks behaviour (round trip, ranges, rollback) |
| cmd/workflow-tracker | 0.0% | No tests |

Line coverage is not the problem here. The gaps below are in paths that the code reaches but no test makes an assertion about.

## Per-package assessment

### internal/config

- `TestDefaults` (config_test.go:18), `TestEnvOverrides` (:45), `TestMissingConfigFile` (:63), `TestCodeRootTildeExpansion` (:75) and `TestInvalidConfigFile` (:87) check the spec's Files entry: XDG paths, the single `code_root` key with its `~/Documents/Code` default, and errors on bad JSON.
- `TestEnsureDataDirs` (:95) checks the spec's `0700` rule on every data directory. This is a Privacy requirement, so the check matters.
- Verdict: these tests check behaviour. Untested: a relative or empty `code_root`. Low risk.

### internal/store

- `TestSchemaAndPragmas` (store_test.go:26) checks WAL mode, `user_version = 1`, the four tables, and DB file mode `0600`. All four are spec requirements.
- `TestReadOnlyRejectsWrites` (:77) checks that `analyze` cannot write through a read-only store. `TestOpenReadOnlyMissingFile` (:96) checks that it does not create one.
- `TestFocusEventsRoundTripAndRange` (:106) and `TestGitCommandsRoundTripAndRange` (:135) pin the half-open `[since, until)` range, nanosecond UTC storage, and nullable `ended_at`/`exit_code`. Analysis windows depend on these.
- `TestBatchInserts` (:220) checks that a bad row rolls back the whole batch. Sync's delete-after-insert relies on this.
- Verdict: these tests check behaviour. Untested: the "unsupported schema version" rejection (store.go:101, :132). Low risk.

### internal/redact

- `TestArgv` (redact_test.go:8) is a table of 25 cases covering every form in the spec's `internal/redact` entry: URL userinfo (positional, inside `-c` values, several per argument), `-c key=value` and `-ckey=value`, `--config-env` in both forms, case-insensitive keys, and near-misses that must stay unchanged (`myhttp.`, scp URLs, `@` in a query). The case at :139 is the spec's own example.
- `TestArgvDoesNotModifyInput` (:155) checks that the input slice is not aliased.
- The redaction is also checked end to end through Trace2 ingest: the `X-cred` command in `trace2Extra` (sync_test.go:189) is checked at sync_test.go:229-237.
- Verdict: these tests check behaviour, and they are the strongest suite in the project. They stop where the component table stops. See gap 3.

### internal/transcripts

- `TestParseFileSamples` (claude_test.go:20) runs on the four V4 samples. Each case has a comment naming which V4 filter rule excludes which line, and the test checks the exact ID, first cwd, min/max timestamps, and prompt count. This is the Phase 1 checkpoint ("parser tests pass on the V4 samples").
- `TestParseFileIDFromFilename` (:57) and `TestParseFileTruncatedLastLine` (:76) check the V4 ID rule and tolerance of a mid-append final line.
- `TestParseFileErrors` (:95) and `TestIndex` (:128) check the spec's rule that unparseable files are listed, not dropped. `TestIndex` also checks that subagent, `.meta.json`, `.superseded-*` and `.orphaned-*` files are skipped, and that project assignment works.
- `TestProject` (:183) covers realpath on both sides, the root itself, and the sibling-prefix trap (`real-other`).
- `TestFirstCWD` (:216) covers metadata-first files and partial files.
- Verdict: these tests check behaviour. Gap: the V4 prefix rules that are not in any sample have no case: `<bash-input>`, `<bash-stdout>`, `<bash-stderr>`, `<task-notification>`, a non-`isMeta` `<system-reminder>`, and leading whitespace. See gap 10.

### internal/sync

- `TestRotationThenIngestNextRun` (sync_test.go:102) checks the spec's core sync contract: run N renames the live files, and only run N+1 ingests and deletes them. It also checks the rotated-name format and that no files are left over.
- `TestFocusIngest` (:147) checks the focus line format: null `app_id`, fractional seconds, unknown kinds, a bad timestamp, and a partial final line skipped.
- `TestTrace2Ingest` (:209) runs on the V3 sample. It checks top-level sids only, `def_repo` under the root, the exit codes 0/1/128 that V3 observed, last-`cmd_name`-wins for aliases, and argv redaction. `TestTrace2IngestNoMatch` (:260) checks the spec's "outside the root leaves no row" rule, including a worktree equal to the root. Together they are the Phase 2 checkpoint.
- `TestCopyTranscripts` (:281) checks in-root copy, out-of-root skip, subagent copy, unchanged-file skip, re-copy on growth, archive kept after the source disappears, `source_missing_since` set once, and `0600`/`0700` modes.
- `TestSyncRunRecorded` (:389) checks that a failed step is recorded and its file is kept for retry. `TestLockHeld` (:415) checks that a locked-out run touches nothing.
- Weaknesses:
  - `trace2Extra` includes an `exit` without a `start` (`X-nostart`, :195-196). The test checks, through the count of 11 alone, that this command is silently dropped. That is the signature of a command split across files (gap 1), so the test pins the data loss rather than flagging it.
  - The superseded-file assertion (:344) only checks that the set-aside file is not archived. It does not model a replacement (gap 6).
- Verdict: these tests check behaviour for the steady state. No test covers an interrupted run or a long-running git command.

### internal/analyze

- `TestRunnerFailures` (analyze_test.go:194) checks the exact V2 flag list, the working directory, stdin from `/dev/null`, and the three runner failure modes the spec lists (non-zero exit, empty output, timeout). The flag check compares against a copy of the production list (`wantArgs`, :135). That makes it a change detector, but it does pin the V2-verified safety set.
- `TestWindow` (:231) checks the spec's window rule: the default of 7 days, `since` = the previous ok run's `until`, a newer `failed` run skipped in favour of an older `partial` one, and an explicit `--since`.
- `TestEmptyWindow` (:273) checks "a one-line report and no CLI".
- `TestRetroSelection` (:300) checks four retro rules: 3 or fewer messages, changed within 2 hours (listed in gaps.md and kept out of sessions.md), a retro already present for this size, and a new retro when the size changed. The last case also checks the retro file is `0600`.
- `TestGoldenBundle` (:443) checks the bundle layout, record IDs, the commit window, focus gaps (including the stop/start pair the lock screen produces), unparsed files, the stale-sync warning, the call order, `--add-dir` per sub-run, and that no transcript text reaches the bundle (:481). Most of these checks sit in `testdata/bundle.golden`. Anyone who regenerates the file with `-update` must review that diff by hand.
- `TestFailedSubrunPartial` (:529) checks the Verification Plan item "make one sub-run fail: the report lists it and `run.json` shows `partial`".
- `TestCitationCheck` (:550) checks that unknown `g-` and `s-claude-` IDs are listed and that `debug-3` is not matched.
- Verdict: these tests check behaviour for `ok` and one `partial` path. No test covers the `failed` status or a failed retro (gap 4).

### cmd/workflow-tracker

- No tests, 0% coverage. `parseDate` (main.go:69) decides whether `--since 2026-12-08` means local midnight or UTC, and the spec's Verification Plan depends on that flag. `status`, `install` and `uninstall` are not implemented yet (Phase 5), so there is nothing else to test.

## Untested paths, ranked by risk

Each entry gives what could break, where in the code, and the smallest test that would cover it. No entry needs a new production mechanism. Some of the tests would fail today, and that failure is the finding.

### 1. Git command that outlives a rotation loses its exit code (high)

- **Code:** `parseTrace2` (sync.go:211) joins events within one file only. `ingestFile` (sync.go:140) deletes the file after ingest.
- **What breaks:** As far as I know, git opens the Trace2 target once per process and keeps the descriptor. In that case every event of one command lands in the same inode, even after the rename. Common commands stay open longer than one sync interval: `git log` in a pager, `git commit` with the editor open, `git rebase -i`, a push waiting on a credential prompt. For these, the next sync ingests and deletes the rotated file while git is still running. The row is stored with `ended_at`/`exit_code` NULL, and the later `exit` event goes to an unlinked file.
- **If git reopened the file per event instead:** the `exit` would land in a newer file with no `start`, and parseTrace2 drops it (sync.go:256). The test already checks this drop through `X-nostart`.
- **Either way:** the exit code is lost. Goal 1 asks for git commands "with exit codes", and the spec's Verification Plan step "commit ... `git_commands` has each with its exit code" can fail whenever an editor is open.
- **Smallest test:** put `start`+`def_repo`+`cmd_name` for sid S in `events-A.jsonl` and `exit` for S in `events-B.jsonl`, run sync twice, and check that S's row has exit code and `ended_at`, or at least that the loss is visible.

### 2. Sync interrupted between DB insert and file delete duplicates rows (high)

- **Code:** `ingestFile` (sync.go:140-151) commits the insert transaction, then calls `os.Remove`. `git_commands` and `focus_events` have no uniqueness on `sid` or `(observed_at, kind, app_id)` (schema.sql:3-20).
- **What breaks:** If the process is killed after the commit (a timer stop at shutdown or suspend, OOM, power loss), or `os.Remove` fails, the next run ingests the same file again. That inserts every command and focus line a second time under new IDs. The duplicates are permanent and silent. Analysis then sees doubled git commands, which feed straight into "repeated manual steps" suggestions. The citations still match, so the citation check does not catch it.
- **Smallest test:** run sync on a rotated Trace2 file, then write the same file back under the same name and run sync again, and check that the row count is unchanged.

### 3. Secrets in `git config <key> <value>` are not redacted (high impact, medium likelihood)

- **Code:** `redact.Argv` (redact.go:26) only treats `-c` and `--config-env` values as config. `git config --global http.https://host/.extraheader "AUTHORIZATION: basic <token>"` and `git config credential.helper 'store --file …'` pass through with only URL userinfo stripped.
- **What breaks:** The spec's Privacy section says git arguments are stored "with ... `http.*`/`credential.*` config values removed". It does not limit this to `-c`. The component table does say `-c`/`--config-env`, so the spec is ambiguous here. The token then goes to `argv_redacted`, into the bundle's `git.md` (bundle.go:82), and to the model provider.
- **Smallest test:** `Argv([git config --global http.https://h/.extraheader "AUTHORIZATION: basic xyz"])` must not contain `xyz`. If the narrower reading is intended, record that decision in the spec instead.
- **Transcripts:** The spec does not ask for transcripts to be redacted. They are stored verbatim and owner-only. The code matches: there is no transcript redaction, and the modes are checked in `TestCopyTranscripts` (sync_test.go:329-336). The only test-worthy privacy property here is "no transcript text in the bundle", and it is covered (analyze_test.go:481).

### 4. `run.json` `failed` status and retro failures are untested (medium-high)

- **Code:** The paths are analyze.go:261-262 (every sub-run fails), 266-268 and 291-292 (merge fails), 123-127 (`do()` error), and 337-340 with bundle.go:100-102 (a failed retro).
- **What breaks:** The window rule (analyze.go:148) reads `status`. If a failed merge were written as `ok` or `partial`, the next weekly run would start after this window and the window would never get a report. Under the spec, a failed retro must make the run `partial`, appear under "Failed retros" in gaps.md, keep the session out of the sub-runs, and be retried next run. None of these is checked.
- **Smallest tests:**
  - With `FAKE_FAIL` matching the merge prompt, check `status: failed`, an error entry for step `merge`, and the fallback report text.
  - With `FAKE_FAIL` matching every bundle folder, check `status: failed` and "every sub-run failed".
  - With `FAKE_FAIL=/retro`, check `partial`, the session listed under "Failed retros", absent from `sessions.md`, and a second run calls `/retro` again.

### 5. Focus gaps are missed at window edges and when no focus data exists (medium-high)

- **Code:** The gap loop (bundle.go:127-136) only compares consecutive events.
- **What breaks:** A week where the extension never ran or never got enabled gives "Focus gaps: none". The same happens to silence before the first event and after the last one in the window. Goal 1 says "times when a source was not recording show up as gaps, not as inactivity". This is the case the merge prompt is told to trust (merge.md item 3).
- **Smallest test:** seed git commands but no focus events, run analyze, and check that the Focus gaps section of gaps.md is not "- none".

### 6. A transcript replaced as `.superseded-*` loses its old content (medium, rare)

- **Code:** The copier (sync.go:286-343) skips `*.superseded-*`, so the set-aside file is never archived. The new, often smaller, file at the same path is re-copied over the archive copy.
- **What breaks:** Once Claude Code prunes the superseded file, the old session content is gone from the tracker. That conflicts with Goal 1 ("a transcript that its tool later prunes stays in the tracker"). V4 named this exact case and asked for it to be handled explicitly. The spec's "the copy overwrites the previous one" accepts it only implicitly.
- **Smallest test:** sync a file, rename it to `<name>.superseded-1`, write a shorter file at the same path, and sync again. Check what the archive holds. Today it holds only the new content, and the test would make that decision explicit.

### 7. Citation check covers too few ID forms (medium-low)

- **Code:** `citationRe` (analyze.go:57) and `unmatched` (analyze.go:386).
- **What breaks:** `TestCitationCheck` only uses `g-`, `f-` and `s-claude-` IDs. Nothing checks these:
  - A `c-<hash>` citation, valid or not. The abbreviation length of `%h` can differ from what the model writes.
  - IDs wrapped in Markdown (`` `g-1` ``, `[g-1]`, `**g-999**`).
  - An ID glued to a following word character (`g-12a`), which escapes matching through `\b`.
  An unmatched ID that escapes the regex is reported as nothing.
- **Smallest test:** a fake merge output with `` `c-0000000` ``, `[g-999]` and a valid `c-<hash>` from the golden repo. Check that exactly the two bad IDs are listed.

### 8. No test checks that analyze writes only where the spec allows (medium-low)

- **Code:** analyze.go:86-121.
- **What breaks:** The spec says analyze "writes only under `reports/<run-id>/` and `retros/`". The code also creates `analyze.lock` in the data folder (analyze.go:88). That is harmless, but it is already outside the stated boundary, and a regression such as opening the store read-write would go unnoticed.
- **Smallest test:** snapshot the data folder (paths, sizes, mtimes) outside `reports/` and `retros/` before and after `Run`, and check that they are equal apart from `analyze.lock`.

### 9. Analyze lock held (low)

- **Code:** `acquireLock` (analyze.go:398) is at 44% coverage.
- **What breaks:** A manual run during the weekly run could interleave retro writes.
- **Smallest test:** flock `analyze.lock`, call `Run`, and check for the error and that no new `reports/` folder was created (mirrors `TestLockHeld`).

### 10. User-prompt prefixes not in the samples (low-medium)

- **Code:** `nonPromptPrefixes` (claude.go:36).
- **What breaks:** A miscount moves a session across the "more than 3 user messages" retro threshold. No test covers the exact boundary of 3 either, since the samples have 2 and 4.
- **Smallest test:** a table test of `isUserPrompt`, one synthetic line per V4 rule 5 prefix, plus a leading-whitespace case and an image-only block.

### 11. CLI date parsing (low-medium)

- **Code:** `parseDate` (main.go:69).
- **What breaks:** `YYYY-MM-DD` is local midnight. Under a -03:00 zone it is 03:00Z. An off-by-zone change would shift every manual window.
- **Smallest test:** `parseDate("2026-12-08")` equals `time.Date(2026,12,8,0,0,0,0,time.Local)`, and a bad string returns an error.

### 12. Store schema version mismatch (low)

- **Code:** store.go:101 and :132.
- **Smallest test:** set `PRAGMA user_version=2` and check that both open functions fail.

## Notes on test hygiene

- Sync tests set `HOME` and the XDG variables to `t.TempDir()` (sync_test.go:34-37). Analyze tests build their config in a temp folder and set `GIT_CONFIG_GLOBAL=/dev/null` (analyze_test.go:80). No test touches the real data, config, or `~/.claude` folders.
- The fake `claude` script (analyze_test.go:32) records argv, cwd and stdin. That makes the runner contract testable without the real CLI. It is the right shape for the tests proposed in gaps 4 and 7.
- `analyze.nowFunc` and `runTimeout` are package globals that tests replace. This is fine while tests are serial. It would break under `t.Parallel()`.
