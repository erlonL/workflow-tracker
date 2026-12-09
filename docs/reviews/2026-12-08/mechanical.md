# Mechanical review, 2026-12-08

Repo: `~/Documents/Code/workflow-tracker` (branch `main`). No source files were modified. Every command ran with `GIT_TRACE2_EVENT=0`. Test-run commands also ran with `XDG_DATA_HOME` and `XDG_CONFIG_HOME` set to fresh `mktemp -d` directories.

Note: checks 2 and 3 were started in parallel, not one at a time as requested. Their outputs are independent, so the results are unaffected.

## 1. `make build lint test`

Command:

```
GIT_TRACE2_EVENT=0 XDG_DATA_HOME=$(mktemp -d) XDG_CONFIG_HOME=$(mktemp -d) make build lint test
```

Exit code: 0

Output:

```
go build ./...
go vet ./...
go test ./...
?   	github.com/erlonL/workflow-tracker/cmd/workflow-tracker	[no test files]
ok  	github.com/erlonL/workflow-tracker/internal/analyze	(cached)
ok  	github.com/erlonL/workflow-tracker/internal/config	0.004s
ok  	github.com/erlonL/workflow-tracker/internal/redact	(cached)
ok  	github.com/erlonL/workflow-tracker/internal/store	(cached)
ok  	github.com/erlonL/workflow-tracker/internal/sync	0.275s
ok  	github.com/erlonL/workflow-tracker/internal/transcripts	(cached)
```

Result: PASS

## 2. `go test -race -count=1 ./...`

Command:

```
GIT_TRACE2_EVENT=0 XDG_DATA_HOME=$(mktemp -d) XDG_CONFIG_HOME=$(mktemp -d) go test -race -count=1 ./...
```

Exit code: 0

Output:

```
?   	github.com/erlonL/workflow-tracker/cmd/workflow-tracker	[no test files]
ok  	github.com/erlonL/workflow-tracker/internal/analyze	2.352s
ok  	github.com/erlonL/workflow-tracker/internal/config	1.015s
ok  	github.com/erlonL/workflow-tracker/internal/redact	1.017s
ok  	github.com/erlonL/workflow-tracker/internal/store	1.717s
ok  	github.com/erlonL/workflow-tracker/internal/sync	1.779s
ok  	github.com/erlonL/workflow-tracker/internal/transcripts	1.050s
```

Result: PASS

## 3. `go vet ./...`

Command:

```
GIT_TRACE2_EVENT=0 XDG_DATA_HOME=$(mktemp -d) XDG_CONFIG_HOME=$(mktemp -d) go vet ./...
```

Exit code: 0

Output: (empty)

Result: PASS

## 4. `node --input-type=module --check < gnome-extension/workflow-tracker@erlonl/extension.js`

Command:

```
GIT_TRACE2_EVENT=0 XDG_DATA_HOME=$(mktemp -d) XDG_CONFIG_HOME=$(mktemp -d) node --input-type=module --check < gnome-extension/workflow-tracker@erlonl/extension.js
```

Exit code: 0

Output: (empty)

Result: PASS

## Grep section

Scope: `internal/*/testdata` and `docs/`, excluding `docs/reviews/`. Secret-like values are shown as their first 4 characters only.

### A. Username "erlo" (case-insensitive substring) and "erlonL" (case-insensitive)

Total lines containing `erlo`: 16. Total lines containing `erlonl`: 11. All 11 `erlonl` lines also match `erlo`, so the two categories overlap.

`erlonL` hits (11), all expected:
- Author lines (5): `docs/archive/002-workflow-tracker-mvp-pre-cut.md:3`, `docs/archive/002-workflow-tracker-mvp-pre-review.md:3`, `docs/archive/design_draft_broad_mvp.md:3`, `docs/research/browser-state-feega.md:3`, `docs/research/analysis-execution.md:3`. Flag: author attribution, not a secret.
- Go module path (4), module path, ok: `docs/archive/002-workflow-tracker-mvp-pre-cut.md:349`, `docs/archive/002-workflow-tracker-mvp-pre-cut.md:424`, `docs/archive/002-workflow-tracker-mvp-pre-review.md:259`, `docs/archive/002-workflow-tracker-mvp-pre-review.md:307`.
- Extension directory path (2), lowercase `erlonl`, ok: `docs/archive/002-workflow-tracker-mvp-pre-cut.md:623`, `docs/archive/002-workflow-tracker-mvp-pre-review.md:404`.

`erlo` hits that are not part of `erlonL` (5):
- Personal name, flag (1): `docs/research/agent-and-git-activity.md:3` ("Author: Erlo"). Matched value: `Erlo` (first 4 chars: `Erlo`).
- Home-directory path with the username, flag (2): `docs/research/editor-activity.md:31` (`~/.local/bin/orca-ide`), `docs/research/zed-focus-capture.md:17` (`~/.local/zed.app/libexec/zed-editor`). These leak the local username and should probably be redacted.
- Substring false positives (2): `docs/archive/review-run1/critic_report.md:78` ("overloaded"), `docs/research/analysis-execution.md:81` ("overlooks"). Not a username.

Category count: 16 lines matched `erlo`. 11 are `erlonL` (expected). 3 are a real username or name leak (flag). 2 are substring false positives.

### B. Email addresses

Regex: `[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}`

Hits: 1
- `docs/research/mvp-verification.md:89`, matched value `t@ex...` (placeholder address in a `git -c user.email=...` example, `.invalid` TLD). Expected, not a real address.

### C. Secret-like strings

- `sk-`: 3 lines matched.
  - `docs/research/mvp-verification.md:266`, matched value `sk-` (documentation table row with count 0, not a key).
  - `docs/research/mvp-verification.md:202`, matched value `task-` (substring in "task-notification").
  - `docs/research/browser-state-feega.md:100`, matched value `disk-` (substring in "disk-capacity").
- `ghp_`: 1 hit
  - `docs/research/mvp-verification.md:268`, matched value `ghp_` (documentation table row with count 0, not a token).
- `Bearer`: 1 hit
  - `docs/research/mvp-verification.md:267`, matched value `Bear` (documentation table row with count 0, not a token).

No real key-like or token-like values were found.

### D. Local project directory names

Directory list from `ls` of `~/Documents/Code`, excluding `workflow-tracker`. Matching was a case-sensitive fixed-string search for each name. Substring matches are not checked for meaning. The matching names are given here as project #1 to #6. The actual names are not written in this report.

| Ref | Matched lines | Notes |
|---|---|---|
| project #1 | 9 | This is the GitHub username directory, the same as the `erlonL` hits in section A. Not a separate project. |
| project #2 | 6 | 3-letter name. Likely substring match. |
| project #3 | 1 | 4-letter name. Single hit at `docs/research/mvp-verification.md:230`. |
| project #4 | 11 | 5-letter name. Likely generic. |
| project #5 | 47 | 4-letter name. Many hits. Likely generic word or substring. |
| project #6 | 1 | 8-letter name, `docs/research/agent-and-git-activity.md:312`. |

Project #2 file:line hits:
- `docs/archive/review-run1/goldfish_review_report.md:38`, `:208`
- `docs/archive/review-run1/consolidated_review_report.md:93`
- `docs/archive/review-run1/zoom_out_report.md:17`, `:31`
- `docs/archive/002-workflow-tracker-mvp-pre-cut.md:410`

Project #3 file:line hits:
- `docs/research/mvp-verification.md:230`

Project #4 file:line hits:
- `docs/archive/review-run1/zoom_out_report.md:17`
- `docs/archive/design_draft_broad_mvp.md:40`, `:279`, `:364`
- `docs/research/editor-activity.md:17`, `:21`, `:27`, `:31`
- `docs/research/zed-focus-capture.md:23`, `:36`
- `docs/research/mvp-verification.md:198`

Project #5 file:line hits (47 lines):
- `docs/archive/review-run1/critic_report.md:14`
- `docs/archive/review-run1/goldfish_review_report.md:58`, `:238`
- `docs/archive/review-run1/implementation_readiness_report.md:106`
- `docs/archive/review-run1/zoom_out_report.md:25`, `:37`, `:41`
- `docs/archive/review-run1/comprehension_report.md:42`
- `docs/archive/002-workflow-tracker-mvp-pre-cut.md:41`, `:199`, `:310`, `:506`, `:538`, `:541`, `:583`, `:611`, `:655`
- `docs/archive/002-workflow-tracker-mvp-pre-review.md:39`, `:88`, `:162`, `:222`, `:269`, `:352`, `:367`, `:391`, `:416`
- `docs/archive/design_draft_broad_mvp.md:38`, `:61`, `:155`, `:277`, `:364`
- `docs/research/agent-and-git-activity.md:27`, `:58`, `:115`, `:203`, `:209`, `:219`, `:312`, `:319`
- `docs/research/zed-focus-capture.md:51`, `:59`
- `docs/research/mvp-verification.md:4`, `:17`, `:19`, `:21`, `:88`
- `docs/research/analysis-execution.md:16`

Project #6 file:line hits:
- `docs/research/agent-and-git-activity.md:312`

## Summary of grep hits by category

| Category | Lines matched | Real leak or concern | Expected or false positive |
|---|---|---|---|
| Username `erlonL` | 11 | 5 author lines (attribution) | 4 module path, 2 extension path |
| Username `erlo` (standalone) | 3 | 1 author name, 2 `~` paths | none |
| `erlo` substring false positives | 2 | none | 2 |
| Email regex | 1 | none | 1 placeholder (`.invalid`) |
| `sk-` | 3 | none | 1 doc table, 2 substring |
| `ghp_` | 1 | none | 1 doc table |
| `Bearer` | 1 | none | 1 doc table |
| Local project dir names | 75 (6 names, one is the username dir) | none verified | not checked for meaning |

Overall: all four commands passed. The grep check found no real secrets or tokens. The items to review are the `~` paths at `docs/research/editor-activity.md:31` and `docs/research/zed-focus-capture.md:17`, and the author name at `docs/research/agent-and-git-activity.md:3`.

PASS/FAIL summary:
- make build lint test: PASS
- go test -race -count=1 ./...: PASS
- go vet ./...: PASS
- node --check extension.js: PASS
