# Saved revision storage — superseded

Design record: 2026-12-07. Historical exploration only; this is not an implementation requirement.

The author initially selected saved-file revisions and then baseline snapshots with lossless changes and checkpoints. Before implementation, the author replaced that scope with high-level file activity only and explained that most low-level code edits are performed by agents.

The active design therefore does not retain a full file-body revision archive, whether as full snapshots, deltas, or checkpoints. There is no active delta-format or checkpoint-frequency decision to resolve. Local SQLite remains selected for the captured high-level workflow evidence.

File capture retains permitted paths, change types, and summaries linked to evidence. Project-level accounts use captured instructions, agent responses, commit descriptions, CI results, milestones, and other in-scope evidence, with claims and inferences distinguished from confirmed outcomes. The separate browser YAML and prompt/response sources remain in scope.

See the [MVP design](../../specs/002-workflow-tracker-mvp.md) and [Zed/file activity research](./zed-focus-capture.md).
