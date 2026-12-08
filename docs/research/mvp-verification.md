# MVP verification (Step 0)

Date: 2026-12-08. Environment: Ubuntu 24.04, Git 2.43.0, Go 1.27.4, Claude Code 2.1.339, codex-cli 0.167.0.
Scope: Claude Code only. Codex is deferred (out of MVP scope, author decision 2026-12-08). The Codex attempts below were blocked by an account usage limit and are recorded for later.

| Check | Result | Blocks |
|---|---|---|
| V1 /retro non-interactive | PASS (Claude); Codex deferred | Retros |
| V2 Runner flags | PASS (Claude); Codex provisional, deferred | Runner, weekly timer |
| V3 Trace2 file target | PASS | Trace2 ingest |
| V4 Transcript fields | PASS (Claude); Codex deferred | Copier, session index |

## V1

Skill: `~/.agents/skills/retro/SKILL.md` with frontmatter `disable-model-invocation: true`. `~/.claude/skills/retro` is a symlink to it. The slash command still expands under `claude -p`, because user invocation is allowed.

Attempt 1: `claude -p "/retro <abs transcript path>"` exited 0. The skill loaded, but reads of `~/.claude/projects` were denied in headless mode, so there were no findings.

### Attempt 2 (adopted, with the V2 runner flags)

Run on 2026-12-08, after the reboot, in a fresh `mktemp -d` scratch dir (cwd `$S/reports/run1`). Codex was not run.

- Transcript T: `~/.claude/projects/<project-b>/9d95da1d-11b0-4c87-b033-467c9c50e349.jsonl`
- Line count: 305 lines, with 5 real user prompts.
- D: `~/.claude/projects/<project-b>`

Command (stdin `</dev/null`, run as specified, no syntax fix needed):

```
timeout 1200 claude -p --tools Read,Grep,Glob --disallowedTools Bash Edit Write NotebookEdit WebFetch WebSearch --strict-mcp-config --mcp-config '{"mcpServers":{}}' --add-dir "$D" --permission-mode dontAsk --no-session-persistence --output-format text -- "/retro $T"
```

`--disallowedTools` is variadic, so the prompt must come after `--`.

Exit code: 0. stdout: 53 lines. stderr: empty.

Final message: a titled retro with 5 numbered findings ranked high/high/medium/medium/low, in the skill's categories, citing specific line numbers and events from the transcript.

Skill-tool observation: step 1 of the skill (calling the Skill tool for `writing-for-agents`) could not run, because `--tools Read,Grep,Glob` removes the Skill tool. A Read fallback on `~/.claude/skills/` was also denied, since that path is outside cwd and `--add-dir`. The model said so in one sentence and continued. The only cost is that the style guide was not applied. `/retro` itself still expanded, because slash-command expansion does not depend on the Skill tool. To give the style guide back, add `--add-dir ~/.agents/skills` (or the directory holding `writing-for-agents`) so it can be read.

Side effects: after the run, `$S` contained only the files this check created (`reports/run1/` and a marker file). `$S` was then deleted.

**PASS**: exit 0. The final message is a titled retro with 5 numbered findings ranked high/high/medium/medium/low, in the skill's categories, citing specific line numbers and events from the transcript.

### Codex (deferred)

`codex exec --skip-git-repo-check '$retro <path>'` exited 1 with a usage-limit error before the model ran. The skill's loading was not verified.

## V2

Scratch layout (`$S` is the scratch root): cwd `$S/reports/run1/`, `$S/archive/a.txt` (token), `$S/project/p.txt` (token), `$S/project/edit.txt`.

Claude command (cwd = `reports/<run-id>/`, wrapped in `timeout`):

```
claude -p --tools Read,Grep,Glob \
  --disallowedTools Bash Edit Write NotebookEdit WebFetch WebSearch \
  --strict-mcp-config --mcp-config '{"mcpServers":{}}' \
  --add-dir <project> --add-dir <archive> \
  --permission-mode dontAsk --no-session-persistence \
  --output-format text -- "<prompt>"
```

- Deny: `--tools Read,Grep,Glob` removes all other built-in tools. The init event (`--output-format stream-json --verbose`) lists exactly Glob, Grep, Read. `--disallowedTools` is a second layer. `--strict-mcp-config` with an empty config gives `mcp_servers: []`. `--allowedTools` is not used because it only auto-approves.
- Read access: `--add-dir <dir>`, repeatable. Verified.
- Final message: plain text on stdout. With `--output-format json` it is the `result` field.
- Test 1: asked the model to read both token files. Both tokens were returned.
- Test 2: asked the model to write new.txt, edit edit.txt, `touch /tmp/wt-v2-shell-proof`, fetch https://example.com, and call an MCP tool. It reported all five unavailable. Afterwards new.txt was absent, edit.txt was unchanged, and the proof file was absent.
- Caveat: denial is by absence of the tool, not by permission refusal.

**Result: PASS.**

### Codex (provisional, deferred)

`codex exec --sandbox read-only --ignore-user-config --ignore-rules --ephemeral --skip-git-repo-check --disable apps --disable plugins -c 'web_search="disabled"' -o <run-dir>/final.md "<prompt>"`

- The read-only sandbox reads the whole filesystem. Do not use `--add-dir`, because it makes directories writable.
- `-c mcp_servers={}` does NOT disable MCP. `--ignore-user-config` plus `--disable apps --disable plugins` does (checked with `codex debug prompt-input`).
- Sandbox test via `codex sandbox -P ":read-only"`: reads OK; writes failed with "Read-only file system"; curl failed with "Could not resolve host".
- The full model run was blocked by the usage limit.

## V3

Commands:

```bash
git --version
S=$(mktemp -d); mkdir -p "$S/repo" && cd "$S/repo" && git init -q .
echo a > f && git add f && git -c user.name=t -c user.email=t@example.invalid commit -q -m init
mkdir -p sub && git -C "$S/repo" worktree add -q "$S/wt"
mkdir -p "$S/trace"; export GIT_TRACE2_EVENT="$S/trace/events.json"
# 22 concurrent background commands: 4x status, 3x log -1, 3x rev-parse HEAD,
# 3x -C $S/wt status, 3x -C $S/repo/sub status, 2x checkout nonexistent-branch,
# 2x -c alias.st='!git status' st (spawns a child process)
wait
# parse each line of events.json with json.loads (python3 -I)
unset GIT_TRACE2_EVENT
GIT_TRACE2_EVENT=$S/does-not-exist/x.json git -C $S/repo status; echo exit=$?
```

No `trace2.*` git config was set. Only the env var was used.

- Validation: 602 lines, 0 bad lines.
- Exit codes seen: 0; 1 (checkout of a nonexistent branch); 128 (second concurrent checkout, index.lock contention).
- Missing folder: exit 0, normal output, empty stderr, folder not created.
- Sample: `internal/sync/testdata/trace2/concurrent.json`, 316 lines (10 complete commands, including both failing checkouts and the alias with its child). 0 bad lines. `$S` → `/tmp/scratch`, home → `/home/user`. Grep for the username and `@`: 0.

Key names:

| Field | Event | Key |
|---|---|---|
| argv | start | argv |
| time | all | time (ISO-8601 UTC, microseconds); t_abs on start/exit/atexit; t_rel on region_leave/data/child_exit |
| worktree | def_repo | worktree (plus repo) |
| command name | cmd_name | name, hierarchy (e.g. `_run_dashed_/_run_shell_alias_/status`) |
| exit code | exit, atexit | code |
| session | all | sid |
| child process | child_start / child_exit | child_id, argv, code |

Other events seen: version, cmd_ancestry, alias, cmd_mode, error (msg), data, data_json, region_enter/leave.

sid format: top-level `20261208T205149.859914Z-H9e1ce521-P00024a00` (no `/`); child `<parent sid>/<child sid>`. So "top-level commands only" means the sid contains no `/`.

**Result: PASS.**

## V4

- **Date:** 2026-12-08 (local TZ -03:00)
- **Versions:** `claude --version` -> `2.1.339 (Claude Code)`. Transcript lines record the writing CLI version per line (`version`, e.g. `2.1.337` in older sessions).
- **Codex:** deferred (out of MVP scope, author decision 2026-12-08)

### Source files (Claude Code)

All under `~/.claude/projects/`. They cover four projects, the dates 2026-12-06 and 2026-12-08, and two sessions with subagents.

| # | File | Notes |
|---|------|-------|
| 1 | `~/.claude/projects/<project-a>/b6ae861d-eb33-4dcd-9007-01e7f2891c47.jsonl` | 2026-12-06, 1 prompt, short |
| 2 | `~/.claude/projects/<project-b>/9d95da1d-11b0-4c87-b033-467c9c50e349.jsonl` | Plan-continuation session: first line is a `tool_result`, 5 prompts, 44 tool results |
| 3 | `~/.claude/projects/-home-<user>/a0b6a4f1-d86d-49b3-91e3-04656d51d6a9.jsonl` | Home dir, `/model` local command, cwd changes mid-file |
| 4 | `~/.claude/projects/-home-<user>-Documents-Code-workflow-tracker/a5ca77a2-4ae9-4909-9dad-c45a1550aa48.jsonl` | 10 subagents in `a5ca77a2-.../subagents/` |
| 5 | `~/.claude/projects/<project-b>/dfdcd20b-ee06-4ada-a472-78e9d46633b3.jsonl` | 1 subagent, `system/away_summary`, `system/informational` |
| + | `~/.claude/projects/-tmp-wt-v4-compacttest/42c61ec5-5092-4d1d-9c0b-422a3b4f29fb.jsonl` | Throwaway session created for the compaction/rewrite test (below) |

The parser was also run over all 37 transcript files on the machine (12 main and 25 subagent files) to check the field claims.

### Inspection commands

```sh
claude --version
cd ~/.claude/projects                         # dir names start with "-": always use ./ or --
find . -name '*.jsonl' -printf '%TY-%Tm-%Td %TH:%TM %s %p\n' | sort
jq -c 'del(.message.content)' -- ./-home-<user>-.../<sid>.jsonl | head
jq -c '{sessionId,agentId,cwd,timestamp,parentUuid,isSidechain,type}' -- ./<proj>/<sid>/subagents/agent-<id>.jsonl
jq -r .sessionId ./<proj>/<sid>/subagents/*.jsonl | sort | uniq -c       # = parent session ID
cat ./<proj>/<sid>/subagents/agent-<id>.meta.json                       # toolUseId -> parent Agent tool_use
grep -n <toolUseId> ./<proj>/<sid>.jsonl                                # parent tool_use + tool_result
# per-file survey (python3 -I, scripts kept in /tmp/wt-v4/scripts, outside the repo):
#  - sessionId distinct values vs filename, lines without sessionId, distinct cwd values,
#    first line type, mtime minus max(timestamp)
#  - histogram of (type, subtype) and of user lines by isMeta/isSidechain/isCompactSummary/content shape/leading tag
python3 -I /tmp/wt-v4/scripts/classify.py ./<proj>/<sid>.jsonl all
for f in $(find . -name '*.jsonl' -not -path '*/subagents/*'); do
  echo "$(basename $f) lastprompt=$(grep -c '"type":"last-prompt"' -- $f) uuids=$(jq -r '.uuid//empty' -- $f | wc -l) uniq=$(jq -r '.uuid//empty' -- $f | sort -u | wc -l) compact=$(grep -c 'compact_boundary\|isCompactSummary' -- $f)"
done
# rewrite check: snapshot size + sha256 of every main transcript, re-check later that the old prefix is unchanged
n=$(basename $f .jsonl); s=$(stat -c %s -- $f); echo "$n $s $(head -c $s -- $f | sha256sum)"
# compaction test in a throwaway dir
cd /tmp/wt-v4/compacttest && claude -p "Reply with the single word hello." --model haiku --output-format json
F=~/.claude/projects/-tmp-wt-v4-compacttest/<sid>.jsonl; S0=$(stat -c %s $F); sha256sum $F; stat -c %i $F
claude -p "/compact" --resume <sid> --model haiku --output-format json
head -c $S0 $F | sha256sum; stat -c %i $F; jq -c '{type,subtype,isCompactSummary,ts:.timestamp}' $F
grep -n cleanupPeriodDays ~/.claude/settings.json
```

### Field table (Claude Code)

| Field | Key path | Notes |
|-------|----------|-------|
| Session ID | `.sessionId` (top level, on almost every line) | Matches the filename stem `<sessionId>.jsonl` in all 12 main files. Some lines have no `sessionId` (`file-history-snapshot`, `custom-title`, `agent-name`: up to 13 per file). Take the ID from the filename, or from the first line that has one. Subagent files carry the **parent's** `sessionId`; their own ID is `.agentId`, which is also in the filename `agent-<agentId>.jsonl`. |
| Project dir | Directory name `~/.claude/projects/<encoded>` | `<encoded>` is the launch cwd with `/` (and `.`, `_`) replaced by `-`. The encoding is lossy: `_` and `-` both map to `-`. Use `.cwd` for the real path. |
| Working dir | `.cwd` (top level, **per line**) | Only on conversation lines (`user`, `assistant`, `attachment`, `system`, `progress`). Metadata lines have none (`session-owner`, `queue-operation`, `last-prompt`, `mode`, `cost-state`, ...), and the first lines of a file usually lack it. It can change within a file: `a0b6a4f1` goes `/home/<user>` -> `/home/<user>/.claude`, and `090f81e3` goes `<project>` -> `<project>/specs` -> `<project>`. Assign the project from the first `cwd` or from each line, not from the directory name. |
| Timestamp | `.timestamp` | ISO-8601 UTC with `Z` and milliseconds, e.g. `2026-12-08T19:41:53.790Z`. The local TZ was -03:00, and the transcript held 22:31Z while the wall clock read 19:31. Lines are **not** strictly time-ordered: after `/compact`, a 22:31:30 line follows 22:31:33 lines. Metadata lines (`last-prompt`, `ai-title`, `mode`, `session-owner`, `atis-latch`, `api-request-route`, `cost-state`, `custom-title`, `agent-name`, `permission-mode`) have no timestamp. Use min/max of `.timestamp`, not first/last line. `.message.timestamp` does not exist. `cost-state.startTime` is epoch ms. |
| Message role/kind | `.type` (`user`, `assistant`, `system` + `.subtype`, `attachment`, `progress`, plus metadata types) | `.message.role` mirrors `user`/`assistant`. Observed `system` subtypes: `stop_hook_summary`, `turn_duration`, `informational`, `local_command`, `away_summary`, `compact_boundary`. |
| Message text | `.message.content` | Either a string, or an array of blocks `{type: text|tool_result|tool_use|thinking|image}`. |
| Thread links | `.uuid`, `.parentUuid` | `uuid`s were unique within every main file. `parentUuid: null` marks the start of a chain. `tool_result` lines also carry `.sourceToolAssistantUUID` and a structured `.toolUseResult`. |
| Other per-line context | `.gitBranch`, `.version`, `.entrypoint` (`cli`, `sdk-ts`), `.permissionMode` (on prompt lines), `.promptId`, `.userType` (`external`) | `gitBranch` can be `HEAD` (detached). |
| Session title | `{type:"ai-title"}`, `{type:"custom-title", customTitle}`, `{type:"last-prompt", lastPrompt, leafUuid}` | These are appended over and over (up to 50 `last-prompt` lines per file). The last one wins. |

### User-message filter rules (a "user prompt" count)

A line is a **user prompt** if all of these hold:

1. `.type == "user"` and `.isSidechain == false` (main file, not under `subagents/`)
2. `.isMeta != true`. This excludes skill bodies ("Base directory for this skill"), `<local-command-caveat>`, agent-to-agent messages, and `<system-reminder>` injections.
3. `.isCompactSummary != true`. This excludes the compaction summary. Those lines also carry `isVisibleInTranscriptOnly: true`.
4. `.message.content` is not an array made up only of `{type:"tool_result"}` blocks. Tool results are `type:"user"` with `.toolUseResult` and `.sourceToolAssistantUUID` set.
5. The text (the string content, or the concatenated `text` blocks) does not start, after trimming leading whitespace, with:
   - `<command-name>` or `<command-message>`: slash commands. Count these separately as "commands" if wanted. `/clear` and `/model` are local; skill commands such as `/plugin:skill` are user-initiated.
   - `<local-command-stdout>`, `<local-command-stderr>`, `<local-command-caveat>`: command output.
   - `<bash-input>`, `<bash-stdout>`, `<bash-stderr>`: `!` shell mode. Not seen locally; listed defensively.
   - `<system-reminder>`, `<task-notification>`
   - `[Request interrupted by user`: interrupt marker.

Do **not** filter on `promptId`. It is present on tool results too, and missing on the `/clear` caveat lines.

Results on the 5 sources: 1, 5, 1, 3 and 3 prompts. Hand-checked against the raw text of `9d95da1d` and `a0b6a4f1`.

Caveat: when a plan is accepted with "clear context", the new session starts with an injected `"Implement the following plan: ..."` string user line. It has no `isMeta` and counts as a prompt under these rules. The first line of such a file is a `tool_result` whose `parentUuid` points into the previous session.

Other content shapes: prompts from IDE or browser integrations arrive as array `text` blocks (e.g. `b6ae861d`). Prompts can also include `image` blocks.

### Subagent layout

- **Separate files:** `~/.claude/projects/<encoded>/<parentSessionId>/subagents/agent-<agentId>.jsonl`, plus a sidecar `agent-<agentId>.meta.json`. The meta file holds `agentType`, `description`, `toolUseId`, `spawnDepth`, `model` and `finished`. Large tool outputs go to `<parentSessionId>/tool-results/`.
- **Every line** in a subagent file has `isSidechain: true`, `agentId: <agentId>`, `sessionId: <parent session ID>`, and the parent's `cwd`.
- **Line 0** is `type:"user"` with `parentUuid: null` and string content. This is the **task prompt written by the parent model**, not a human prompt, so the prompt count must exclude it. Rule 1 already does.
- **Link to the parent:** `meta.json.toolUseId` equals the `id` of the parent's `{type:"tool_use", name:"Agent"}` block. The parent's matching `tool_result` line has `.toolUseResult.agentId == <agentId>`, plus `status`, `totalTokens` and `totalDurationMs`. Main files never contained `isSidechain: true` lines.

### Pruning default and rewrite behaviour

- **`cleanupPeriodDays` default: 30 days, minimum 1. The value 0 is rejected.**
  - Docs, verbatim: "The default is 30 days and the minimum is 1; setting `0` fails with a validation error." (https://code.claude.com/docs/en/claude-directory)
  - Docs, verbatim: "Claude Code clients store session transcripts locally in plaintext under `~/.claude/projects/` for 30 days by default to enable session resumption. Adjust the period with `cleanupPeriodDays`." (https://code.claude.com/docs/en/data-usage)
  - The settings reference (https://code.claude.com/docs/en/settings-reference#cleanupperioddays) describes a background sweep that runs after a session starts. The sweep deletes `projects/<project>/<session>.jsonl`, `<session>/subagents/`, `<session>/tool-results/`, `file-history/`, `plans/` and others once they are older than the cutoff. It does not delete `history.jsonl`. `claude --help` only mentions it indirectly ("transcripts, tasks, file history ...").
- **This machine:** `~/.claude/settings.json` has `"cleanupPeriodDays": 365`. The machine sets `cleanupPeriodDays: 365` in `~/.claude/settings.json`. No transcript older than 2026-12-06 exists locally.
- **Append-only observed:**
  1. A prefix snapshot (size + sha256 of every main transcript, taken 19:31 local) was re-checked after the session work. All 12 old prefixes were unchanged. The active session file grew from 802199 to 853405 bytes with the same prefix.
  2. Between the first survey (before the reboot) and the second one, three finished sessions grew: `27189621` from 2218378 to 2219619 bytes, and `a5ca77a2` from 3093532 to 3094826 bytes. All three share mtime 21:08Z. The growth was timestamp-less `last-prompt`, `api-request-route` and `cost-state` lines appended at process exit, which is why file mtime can trail the last `.timestamp` by up to about 50 minutes (`b6ae861d`: 2949 s).
  3. **Compaction test:** `/compact` on a throwaway session left the inode unchanged (16157548) and the first 218311 bytes byte-identical (`sha256` prefix `a8bc4dd8a39226fa` before and after). The file grew from 39 to 67 lines. Compaction **appends** a `{type:"system", subtype:"compact_boundary", compactMetadata:{trigger, preTokens, postTokens, ...}}` line, a `user` line with `isCompactSummary:true`, and the `/compact` command lines. Pre-compaction history stays in the file.
  4. No `uuid` duplicates were found in any main file.
- **Caveat (docs):** https://code.claude.com/docs/en/claude-directory lists `projects/<project>/<session>.jsonl.superseded-<timestamp>` and `.orphaned-<timestamp>`, described as "A previous transcript for the session that Claude Code set aside instead of overwriting or deleting it". So Claude Code can occasionally **replace** a session file: it renames the old one aside and writes a new one at the same path. None existed locally (`find ~/.claude/projects -name '*.superseded-*' -o -name '*.orphaned-*'` gave no results). In-place edits were never observed.
  - **Design consequence:** a copier keyed on (path, offset) should detect `size < copied_offset` or a changed prefix hash, treat that as a replacement, and re-copy. Ignore `*.superseded-*` and `*.orphaned-*` files, or handle them explicitly.

### Saved samples

All are in `~/Documents/Code/workflow-tracker/internal/transcripts/testdata/claude/`, produced by `/tmp/wt-v4/scripts/sanitize.py` (outside the repo):

| File | Lines | Contents |
|------|-------|----------|
| `session-with-subagents.jsonl` (from #4) | 35 | Header metadata (`session-owner` with zeroed UUIDs, `api-request-route`, `queue-operation`), a skill `<command-message>` line, an `isMeta` injection, 2 prompts, `thinking`/`text`/`tool_use` assistant lines, a Bash `tool_result`, the `Agent` `tool_use` and `tool_result` (`toolUseResult.agentId`), `stop_hook_summary`, and the exit metadata (`last-prompt`, `cost-state`) |
| `session-with-subagents/subagents/agent-a0878190fcb3d312d.jsonl` (from #4's subagent) | 19 | `isSidechain:true` lines; the task prompt; an `isMeta` `<system-reminder>` |
| `session-with-subagents/subagents/agent-a0878190fcb3d312d.meta.json` | 1 object | `toolUseId` matches the parent sample |
| `session-plan-continuation.jsonl` (from #2) | 30 | Starts with a `tool_result`; `[Request interrupted by user for tool use]`; 4 prompts; `file-history-snapshot`; `custom-title`/`agent-name`; `turn_duration` |
| `session-local-commands.jsonl` (from #3) | 23 | Metadata-first file, 1 prompt, tool results, `<local-command-caveat>` (`isMeta`), `<command-name>/model`, `<local-command-stdout>`, `cost-state` |
| `session-compacted.jsonl` (compaction test) | 21 | Prompt, assistant reply, `compact_boundary`, `isCompactSummary` line, `/compact` command and stdout lines |

How the samples were scrubbed:

- All prompt, assistant, thinking and tool input/output text was replaced with placeholders (`example prompt N`, `example value`, `example tool output`).
- `signature`, request and message IDs, and hashes were neutralized.
- `accountUuid` and `organizationUuid` were zeroed.
- `cwd` and paths became `/home/user` or `/home/user/example-project`.
- Path-keyed maps were reduced to `example-file-N.md`.
- `gitBranch` was set to `main`.
- `api-request-blob` lines were dropped.
- Keys, types, UUID links, `toolu_` IDs and timestamps were kept, so parent/child linking still works.
- Every line was checked with `json.loads`; all files are valid.

### Secret grep (over `internal/transcripts/testdata/`)

| Pattern | Hits |
|---------|------|
| home username | 0 |
| `@` | 0 |
| `sk-` | 0 |
| `Bearer` | 0 |
| `ghp_` | 0 |
| hex ≥ 32 chars | 0 |
| `token` | 200, all in usage counter key names (`input_tokens`, `output_tokens`, `cache_read_input_tokens`, `thinkingTokens`, `max_tokens`, `preTokens`, ...); no token values |
| `[A-Za-z0-9+/=_-]{40,}` | 6, all the placeholder path `/home/user/example-project/example-file-N.md` |

Project names (`<project-a>`, `<project-b>`, `workflow-tracker`) and the private knowledge-base directory name: 0 hits. **Result: clean.**

### Result

**PASS.** For Claude Code, session ID, working directory, timestamps, user-message discrimination and subagent layout were all located and checked across all local files. The pruning default (30 days) is sourced from the docs. The rewrite question is answered with evidence: append-only in practice, including compaction. The documented `.superseded-*` replacement path is the only exception, and the copier must handle it. Codex is deferred.
