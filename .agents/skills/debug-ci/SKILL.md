---
name: debug-ci
description: Diagnose a failing pull request check and make it green. Use when CI fails, a required check is red, or a workflow log is the bug report.
---

# Debug a failing check

Start from the red signal. Do not guess a fix from a green log.

1. Open the failing job. Copy the first error line and the command that produced it.
2. Reproduce it locally with `bash scripts/check.sh`, `python3 scripts/check_proof.py`, or the stack command the `test` job runs. For a log you cannot rerun locally, use `gh run view <id> --log-failed`.
3. Change one thing. Re-run the same command. Repeat until that command is green.
4. Push to the pull request branch. Follow `prove-work` and include the red output and the green output.
5. Watch the new run until the job that failed is green. Follow this skill again if a different job fails.

Redact secrets in anything you paste.

Done when the previously failing job is green on the latest run and the proof cites that run.
