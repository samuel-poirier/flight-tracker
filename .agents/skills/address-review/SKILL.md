---
name: address-review
description: Respond to pull request review comments with a code change and updated proof. Use when a reviewer requests changes or asks a question on the diff.
---

# Address review

1. Read each comment. Restate the requested change in one sentence before you edit.
2. For a behavior change, follow the `tdd` skill. For a doc or wording change, edit the source of truth and follow `update-docs`.
3. Reply on the thread with what changed, or why the code stays as it is. Point at the new commit.
4. Update the Proof section if the commands, output, or risk changed. Follow `prove-work`.
5. Push new commits to the same branch. Do not force-push. Do not dismiss the review. A ruleset that dismisses stale approvals will do that when the diff changes.

Done when every comment has a change or a reply, the latest checks are green, and the proof matches the latest commit.
