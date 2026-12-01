---
name: bootstrap-stack
description: Add a language or framework to this starter and replace the placeholder test job. Use when the human names the stack for a new repository.
---

# Bootstrap a stack

The human names the stack. Do not pick one on your own. Keep the hygiene jobs in `.github/workflows/pr.yml`.

1. Add the stack's manifest and the source layout it expects.
2. Extend `.gitignore` with that stack's build output.
3. Add the stack's package ecosystem to `.github/dependabot.yml` when one exists.
4. Replace the steps of the job named `test` with the real build, lint, and test commands. Keep the job name `test` so the ruleset in `docs/branch-protection.md` still matches. If you must rename a check, update that doc in the same pull request.
5. Fill the Stack line in `AGENTS.md` and the stack mention in `README.md`. Follow `update-docs`.
6. Run the new commands. Follow `prove-work` and paste the output.
7. This repository already has an MIT `LICENSE`. Leave it in place unless the human chooses a different license.

Done when the `test` job runs the stack's real commands, the hygiene jobs still pass, and the docs name the stack.
