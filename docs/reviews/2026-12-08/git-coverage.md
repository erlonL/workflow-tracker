# Git coverage review: is git activity in real projects captured?

Date: 2026-12-08. Reviewed at commit `5e1510d`. Git 2.43.0.

Question: does the tracker record git activity in the author's real projects
(commits, branches, linked worktrees, pushes and fetches)? Scratch and test
activity counts as noise.

## Method

Everything ran in a `mktemp -d` folder, written below as `$T`. No global git
config was changed. No real data, config, or `~/.claude` directories were touched.

- Built the binary with `GIT_TRACE2_EVENT=0 go build -buildvcs=false -o $T/bin/workflow-tracker ./cmd/workflow-tracker`.
- Environment: `HOME=$T/home XDG_DATA_HOME=$T/data XDG_CONFIG_HOME=$T/config GIT_CONFIG_NOSYSTEM=1`, and `$T/config/workflow-tracker/config.json` = `{"code_root":"$T/code"}`.
- A fake `claude` (prints `fake output`) was first in `PATH`, so `analyze` ran end to end without the real CLI.
- Setup git commands ran with `GIT_TRACE2_EVENT=0`. Commands under test ran with `GIT_TRACE2_EVENT=$T/data/workflow-tracker/trace2/events.jsonl`, the file `install` would set as `trace2.eventTarget`. All commits used `-c user.name=t -c user.email=t@example.invalid`.
- Layout:
  - `$T/code/proj`: main repo with `origin` = `$T/outside/remote.git` (bare).
  - `$T/outside/other`: a second clone committing as author `Other`.
  - `$T/code/group/nested`: a repo two levels below the root.
  - `$T/outside/scratch`: a scratch repo outside the root.
- Ran the scenarios, then `workflow-tracker sync` twice. Read `git_commands` read-only with Python `sqlite3` (`mode=ro`). Then ran `workflow-tracker analyze --since <today>` and read `reports/<id>/bundle/*/{git,commits}.md`.

Rows observed in `git_commands` (repo_path / cmd_name / exit_code, argv omitted):

```
1-2   $T/code/proj                       add, commit            0   (a)
3-6   $T/code/proj                       switch -c feature, add, commit, switch main  0   (b)
7     $T/code/proj                       worktree add .claude/worktrees/wt1           0
8-9   $T/code/proj/.claude/worktrees/wt1 add, commit            0   (g)
10    $T/code/proj                       worktree add $T/outside/wt-out               0
      -- nothing for add/commit/status run inside $T/outside/wt-out --              (c)
11    $T/code/proj                       worktree add $T/code/proj-sib                0
12-13 $T/code/proj-sib                   add, commit            0
14,17,20,29 $T/code/proj                 push                   0   (d)
26    $T/code/proj                       push                   1   (d, rejected: fetch first)
18,27,30 $T/code/proj                    fetch                  0   (e)
19,28 $T/code/proj                       pull                   0   (e)
21    $T/code/proj                       stash                  0
22-23 $T/code/group/nested               add, commit            0   (g)
      -- nothing for $T/outside/scratch, `git status` in /tmp, or `git status` in $T/code itself --  (h)
```

## (a) Commits on the main worktree: captured

- Evidence: rows 1-2 and 24-25 (`commit`, exit 0, `repo_path=$T/code/proj`). `bundle/proj/commits.md` lists `c-9a891f2 ... A main commit` and `c-07aa0c1 ... D2 local commit`.
- Code: `internal/sync/sync.go:211-265` (`parseTrace2`), `internal/analyze/analyze.go:351-382` (`commits`), `internal/analyze/bundle.go:208-226` (`gitLog`).
- Fix: none needed.

## (b) Commits on other branches: captured

- Evidence: rows 3-6 (`switch -c feature`, `commit`, `switch main`, all exit 0). `commits.md` lists `c-141eb18 ... B feature commit`, which exists only on `feature`. `git log --all` reaches it.
- Fix: none needed.

## (c) Linked worktrees: inside the root captured, outside the root partial

**Worktree inside the root** (as a direct child, `$T/code/proj-sib`): commands captured (rows 12-13). They are filed under a separate project, `proj-sib`, not `proj`, because `transcripts.Project` (`internal/transcripts/claude.go:218-227`) uses the first path component below the root.

Analyze also treats the worktree as its own repository. `commits()` accepts any child that has a `.git` entry, and a linked worktree's `.git` is a file (`internal/analyze/analyze.go:365`). The result: `bundle/proj-sib/commits.md` is a full copy of `bundle/proj/commits.md`. The same 15 `c-<hash>` IDs appear in two folders, so two sub-runs report the same history.

**Worktree outside the root** (`$T/outside/wt-out`): sync drops its git commands.

- Only the `worktree add` (row 10) is kept, because it ran in `proj`. The `add`, `commit`, and `status` run inside `wt-out` have no row.
- Cause: the probe shows `{"event":"def_repo",...,"repo":1,"worktree":"$T/outside/wt-out"}`. `repo` is a numeric repository ID, not the common git directory, so Trace2 gives no link back to `proj`. `parseTrace2` keeps only `def_repo.worktree` (`sync.go:239-242`) and filters it with `transcripts.Project` (`sync.go:259`).
- Commits are still captured: `C outside worktree commit` is in `bundle/proj/commits.md` because its branch `out` lives in `proj`'s refs. A commit on a detached HEAD in that worktree also showed up in `git log --all` (git 2.43 includes other worktrees' HEADs).

This drop follows the spec as written. Goal 2 says commands belong to a project "when they carry a path under `~/Documents/Code/`", and Sync step 2 keeps "commands whose repository worktree (`def_repo`) is under the root". The cost is that work on a real project goes unrecorded whenever a tool places worktrees outside the root. Claude Code's `<repo>/.claude/worktrees` is inside the root and is fine (see g).

Smallest fixes:
1. In-root sibling worktree duplicating commits: in `commits()`, require `.git` to be a directory (`fi.IsDir()` at `analyze.go:365`). The worktree's commits already come from the main repo's `--all`.
2. Outside worktrees: if worktrees outside the root are not expected, add one sentence to spec Sync step 2 saying that commands in linked worktrees outside the root are dropped, and that their commits still appear through the main repository's `git log`. If they are expected, the smallest code change is in `parseTrace2`: when `worktree` is outside the root and `<worktree>/.git` is a file, read its `gitdir:` line and use the main worktree it points to. This only works while the worktree still exists at ingest time, up to about 30 minutes later.

## (d) Pushes: captured, including the rejected one with its exit code

- Evidence: successful pushes are rows 14, 17, 20, 29 (exit 0). The non-fast-forward rejection (`! [rejected] main -> main (fetch first)`, shell `$?`=1) is row 26 with `exit_code=1`. `bundle/proj/git.md` shows `g-26 ... exit=1 push [...]`.
- The local `receive-pack` child gets a child sid (`<parent>/<child>`) and is dropped as intended (`sync.go:217`), so each push is one row.
- Code: `sync.go:245-247` (exit code taken from the `exit` event).
- Fix: none needed.

## (e) Fetch and pull: captured

- Evidence: `fetch` rows 18, 27, 30 and `pull` rows 19, 28, all exit 0. `pull`'s internal `fetch` and `merge` children are dropped by the top-level-only rule, so a pull is one row. The merge commits it created (`Merge branch 'main' of ...`) are in `commits.md`.
- Fix: none needed.

## (f) `git log --all` in analyze: partial. It pulls in commits that are not the author's

Evidence from `bundle/proj/commits.md`. Commit lines carry no author.

- `c-790a6ce OTHER unmerged branch commit`: authored by `Other`, reachable only from `refs/remotes/origin/other-feature`, brought in by a plain `git fetch`.
- `c-699a3a8 OTHER author commit 2` and `c-bca7ee4 OTHER author commit`: authored by `Other`, merged into `main` by `pull`.
- `c-39e3591 WIP on main: ...` and `c-2cd4c77 index on main: ...`: the internal commits of `git stash` (`refs/stash`), not real commits.

Code: `internal/analyze/bundle.go:209-210` (`"log", "--all"`, format `%h%x09%cI%x09%s`).

Judged against the spec:
- The spec says "Commits are read with `git log`" and lists "commits from `git log` for every repository under the root". It does not ask for `--all`.
- The goal is the author's workflow. Because the bundle line has no author, the sub-run reads teammates' remote branches and stash internals as the author's own commits in the window. On a shared repository after a fetch, these can outnumber the author's commits.
- `--all` is still useful for local branches that were never merged and for worktree HEADs.

Smallest fix: in `gitLog`, replace `--all` with `--branches` and add the author to the format (`%h%x09%cI%x09%an%x09%s`, plus the parse at `analyze.go:373`). In the scratch repo, `--branches` returned 12 commits against 16 for `--all`. It removed the remote-only branch commit, both stash commits, and the detached-HEAD commit. Commits by others that were merged into a local branch remain, now labeled by author.

Trade-off: commits made on a detached HEAD in a worktree are lost. Keep `--all` and only add `%an` if that matters more than stash noise.

## (g) Nested repositories and `.claude/worktrees`

**`<repo>/.claude/worktrees/<name>`: captured.**
- Commands: rows 8-9, `repo_path=$T/code/proj/.claude/worktrees/wt1`, project `proj`. They appear in `bundle/proj/git.md`.
- Commits: `G claude worktree commit` is in `proj/commits.md` because its branch `wt1` is in `proj`'s refs.
- Fix: none needed.

**Repository two levels down (`$T/code/group/nested`): partial.**
- Commands are captured (rows 22-23) but filed under project `group` (`bundle/group/git.md`), because `Project` uses the first path component.
- Commits are missed: there is no `bundle/group/commits.md`, and `G nested commit` appears nowhere. `commits()` reads only direct children of the root that contain `.git` (`analyze.go:353-368`).
- This misses the spec's own requirement: "commits from `git log` for every repository under the root".

Smallest fix: in `commits()`, walk the root with `filepath.WalkDir` instead of `os.ReadDir`. When a directory contains a `.git` directory, run `gitLog` on it, file the result under `transcripts.Project(repo, root)`, and return `fs.SkipDir`, which avoids walking into repository contents such as `node_modules`. Commits then land in the same folder as the commands (`group`). If several nested repos share one top-level folder, de-duplicate by hash.

## (h) Tracker and scratch activity: excluded, with one source of background noise

**Analyze's own `git log`: excluded.** With a scratch global config file (`GIT_CONFIG_GLOBAL=$T/scratch-global.gitconfig`, `trace2.eventTarget=$T/global-target.json`):
- A sanity `git rev-parse` wrote 7 lines.
- A full `workflow-tracker analyze` wrote nothing. The target file was never created.
- Same result with `GIT_TRACE2_EVENT=<file>` exported in analyze's environment. Go's `exec` keeps the last duplicate, so the appended `GIT_TRACE2_EVENT=0` (`bundle.go:211`) wins.

**Scratch activity outside the root: excluded.**
- `status`, `add`, and `commit` in `$T/outside/scratch`, and `git status` in `/tmp` (not a repo), produced no rows.
- `git status` in the root itself (not a repo, exit 128) has no `def_repo` and is dropped (`sync.go:256`).
- The tracker's own tests create repos under `t.TempDir()` (`internal/analyze/analyze_test.go:179-189, 394`), so their Trace2 lines reach the real file and are filtered out the same way.

**Noise inside the root: captured, as the spec intends.** Any git process that runs in a project counts as the author's activity, including git calls made by tools rather than by the author.
- Verified example: `go build` in a scratch Go repo under the root ran 7 git commands for VCS stamping: `status --porcelain`, `log -1 --format=%H:%ct`, `config extensions.objectformat`, two `log -n1`, `for-each-ref --merged`, and `cat-file`.
- Not tested: git calls made by editors or by coding agents themselves. They reach the tracker the same way.

This matches spec Goal 1 ("every git command run in those projects"), so no change is required. If it buries signal in the report, a one-line instruction in `prompts/subrun.md` to ignore read-only plumbing commands is enough. Scratch repos that an agent creates under a project folder would likewise be filed under that project.

## Summary

| Case | Result | Responsible code | Smallest fix |
|---|---|---|---|
| (a) main-worktree commits | Captured (commands + `git log`) | `sync.go:211-265`, `bundle.go:208` | none |
| (b) other-branch commits | Captured | same | none |
| (c) worktree inside root | Partial: captured, but filed as a separate project and its commits duplicated | `claude.go:218-227`, `analyze.go:365` | require `.git` to be a directory in `commits()` |
| (c) worktree outside root | Partial: commands dropped, commits kept through the main repo's `--all` | `sync.go:239-242, 259` | say so in spec Sync step 2, or resolve `<wt>/.git` `gitdir:` in `parseTrace2` |
| (d) push ok / rejected | Captured, exit 0 / exit 1 | `sync.go:245-247` | none |
| (e) fetch / pull | Captured, one row each (children dropped) | `sync.go:217` | none |
| (f) `git log --all` | Partial: includes other authors' remote-only commits and stash internals, with no author shown | `bundle.go:209-210` | `--branches` instead of `--all`, and add `%an` to the format |
| (g) `.claude/worktrees` | Captured | `claude.go:218-227` | none |
| (g) repo nested two or more levels deep | Partial: commands filed under the top folder, commits missed (spec requires every repo) | `analyze.go:353-368` | `WalkDir` the root, stopping at each `.git` directory |
| (h) tracker's own `git log` | Excluded | `bundle.go:211` | none |
| (h) scratch outside root | Excluded | `sync.go:256-260` | none |
| (h) tool git calls inside projects (e.g. `go build`) | Captured as activity (by design) | `sync.go:211-265` | optional prompt note |
