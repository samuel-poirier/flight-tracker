---
name: write-adr
description: Record an architecture decision in docs/adr. Use when a choice is hard to reverse, surprising without context, and the result of a real trade-off.
---

# Write an ADR

Write an ADR only when all three are true: changing your mind later is expensive, a future reader would wonder why, and a real alternative was rejected. Skip the ADR when the choice is obvious or easy to undo.

1. Copy `docs/adr/template.md` to `docs/adr/NNNN-short-title.md`. `NNNN` is one higher than the highest file already there.
2. Write the context, the decision, and why in one to three sentences. The code stays the source of what the system does.
3. Add Considered options or Consequences only when they earn the space. Delete them when they do not.
4. When a decision changes, write a new ADR that names the old approach under Considered options, then delete the old file. Git keeps it.

Done when the new file is in the same pull request as the code that depends on the decision.
