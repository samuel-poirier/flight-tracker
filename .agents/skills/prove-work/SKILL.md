---
name: prove-work
description: Fill the pull request Proof section with real commands, output, and risk. Use when opening a pull request or when a reviewer asks for evidence.
---

# Prove the work

The body shape is `.github/pull_request_template.md`. Replace every `FILL_ME`. Check every box. `python3 scripts/check_proof.py` must accept the body.

1. **What was tested.** Name the behaviors and the seams. Map them to the issue's acceptance criteria.
2. **Commands and output.** Paste the commands and the output in a fenced block. Include a failing run and the later passing run when a test was red first.
3. **CI run.** Link the GitHub Actions run, or the pull request checks page once the pull request number exists.
4. **UI evidence.** For a visible change, attach a screenshot or a short recording, before and after. For no UI, write `No UI in this change.`
5. **Risk and rollback.** Say whether the change is reversible by reverting the pull request, what else it can break, and how to undo it.

Redact secrets before they reach the body. Write `<REDACTED>` in their place.

Done when the proof script passes and a human can see what you ran without re-running it.
