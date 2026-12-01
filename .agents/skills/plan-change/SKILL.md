---
name: plan-change
description: Write an issue with acceptance criteria and test seams before coding. Use when starting a feature, bugfix, or agent task, or when the work has no spec.
---

# Plan a change

Read `docs/adr/` and `AGENTS.md` before you decide. Use the vocabulary already in the issue.

1. State the problem in one paragraph, from the requester's side.
2. Write acceptance criteria as checkable statements. Each one is true or false when the work is done.
3. Name what is out of scope.
4. Name the public seam for each behavior you will test. Prefer a seam that already exists. Record the seam in the issue. A path belongs in the issue only when the path is the decision.
5. Publish it with the matching template in `.github/ISSUE_TEMPLATE/` (feature, bug, or agent task).

A decision that is hard to reverse, surprising without context, and a real trade-off goes through the `write-adr` skill in the same change.

Done when an implementer can execute the issue without guessing, and every behavior has a named seam.
