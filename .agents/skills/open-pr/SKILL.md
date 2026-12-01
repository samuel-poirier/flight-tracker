---
name: open-pr
description: Open a pull request with the repo template and a conventional title. Use when the change is ready for human review.
---

# Open a pull request

1. Update the default branch, then branch as `type/short-description` (see `AGENTS.md`).
2. Keep commits small and Conventional Commits. The pull request title is a Conventional Commit too. CI checks the title.
3. Push the feature branch. Do not force-push. Do not push the default branch.
4. Open the pull request against the default branch. Start from `.github/pull_request_template.md`.
5. Follow the `prove-work` skill so the Proof section is filled.
6. Wait until the checks in `.github/workflows/pr.yml` are green, or say which job is still running and why.

Leave the pull request open. A human reviews the proof and merges.

Done when the pull request is open, the title matches `type: subject`, the proof script would accept the body, and you have not merged.
