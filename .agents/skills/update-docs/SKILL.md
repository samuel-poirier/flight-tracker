---
name: update-docs
description: Update docs the change would make false. Use when behavior, commands, workflow, or repository structure change.
---

# Update the docs

One fact has one home. Point at that home from the other files.

1. List the sentences a reader would now get wrong. Check `README.md`, `AGENTS.md`, `docs/`, and the skill that describes the workflow you touched.
2. Edit the source of truth. For check commands, that source is `.github/workflows/pr.yml` and `scripts/check.sh`. Update both when the command changes, and point other docs at them.
3. Fix relative links you moved.
4. Run `bash scripts/check.sh` so markdown, links, and spelling stay green.

A change that does not affect docs needs no doc edit. Say that in the Proof section.

Done when a reader of `README.md` and `AGENTS.md` is not misled by the diff.
