# Digest + observe pipeline: evaluation

Compares the per-session retro before (raw transcript, `/retro`) and after
(transcript digest, `observe.md`). Run on 2026-12-10 against the 10 largest
sessions in the author's archive, Sonnet at medium effort.

## Success criteria

| Criterion | Target | Result |
|---|---|---|
| Unmatched citations in new output | 0 | 0 of 10 sessions (after the bare-handle fix) |
| Digest vs raw transcript size | under 1% | 13–22 KB vs 2.2–6.6 MB |
| Cost per session vs old | lower | about $0.61 vs $0.95 total for 10 |
| Recommendations in observations | 0 | 0 (one false positive on "suggest") |
| Secrets and personal details in outputs | 0 after `redact.Text` | none changed in new outputs |
| Observation precision and recall | judged by the author | open: compare `<id>.old.md` and `<id>.new.md` by hand |

## Mechanical checks

- `make lint` and `go test -race -count=1 ./...` pass.
- Smoke run over 44 real sessions: 55.5 MB raw to a 1.11 MB event log, all
  digests within the 24 KiB budget, handles stable across runs, signals on
  about 2% of events.
- Prompt injection: session text cannot close the `<untrusted-session-data>`
  wrapper (`TestRenderInjection`), and tool-result bodies are not in the digest.

## Re-running

1. Pick the largest sessions: `find ~/.claude/projects -name '*.jsonl' -not -path '*/subagents/*' -printf '%s %p\n' | sort -rn | head -10`.
2. Smoke: `WT_SMOKE_DIR=<dir> WT_SMOKE_SIGNALS=1 go test ./internal/transcripts -run Smoke -v`.
3. Compare old and new retros by hand and record true and false observations.

## Known gaps

- Names and street addresses are not detected, except the git `user.name`.
- A bare AWS secret key (40 characters with `/`) is not redacted.
- A git alias for a read-only command is recorded as `_run_shell_alias_`.
