# How it works

```mermaid
flowchart TB
    subgraph rec["Record · all the time"]
        direction LR
        F["Window focus<br/>GNOME extension"]
        G["Git commands<br/>Trace2"]
        C["Agent sessions<br/>Claude Code transcripts"]
    end
    subgraph syn["Sync · every 15 minutes"]
        DB[("SQLite +<br/>transcript copies")]
    end
    subgraph ana["Analyze · weekly"]
        direction LR
        D[Digest] --> FL[Flag] --> O[Observe] --> R[Report]
    end
    rec --> syn --> ana --> M["report.md"] --> Y(["You decide"])
```

## Record

- Window focus, from a GNOME Shell extension (app IDs only)
- Git commands, through Git's Trace2 (`trace2.eventTarget`)
- Agent sessions, from Claude Code's own transcripts

## Sync, every 15 minutes

`workflow-tracker sync` loads the focus and Git events into SQLite and copies the transcripts before Claude Code deletes them.

## Analyze, once a week

`workflow-tracker analyze` works in four steps:

1. **Digest.** Each session becomes a timeline of what you and the agent did, with the focused app beside it: 13–22 KB instead of 2.2–6.6 MB.
2. **Flag.** The digest marks signs of friction: retries, corrections, rephrasings, loops, re-reads, interrupts, slow steps and long idle gaps.
3. **Observe.** An agent reads each digest and records pain points, each with a cause, an intent and evidence cited by row id. No advice yet.
4. **Report.** Pain points that recur across sessions become suggestions in `report.md`, each with its evidence and a way to tell whether the change helped.

Secrets and personal details are scrubbed from the digests. The agent can also read your project folders and search the raw transcripts, which are not scrubbed. It can read and search only: it cannot change files, run commands or reach the network through its tools. See the [digest and observe evaluation](evaluation/digest-observe.md).
