# Workflow tracker

When the author accepts a report suggestion ("accept 7"):

1. Run `workflow-tracker accept 7`. It writes the entry to `site/decisions/decisions.json` and measures it.
2. Show the author the entry. They approve it before it is committed or pushed, because `site/` is public.
3. Make the change the suggestion proposes, showing any edit outside this repo first.

When a recorded decision changes, add a dated item to its `updates` in `site/decisions/decisions.json`.
