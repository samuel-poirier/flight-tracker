---
name: update-dependencies
description: Review and prove a dependency update. Use when Dependabot opens a bump, or when you upgrade a library or GitHub Action.
---

# Update dependencies

`.github/dependabot.yml` schedules the `github-actions` ecosystem. Add another ecosystem in that file when a stack has one. Keep a dependency bump in its own pull request.

1. Read the changelog or release notes for the version range in the diff. Note breaking changes.
2. Read the lockfile and manifest diff. Confirm the bump is the one you intend.
3. Run the checks that cover the dependency. Until a stack exists, that is `bash scripts/check.sh` and the pull request CI. After a stack exists, run the `test` job's commands.
4. Follow `prove-work`. Name the old version, the new version, and why the bump is safe to merge. Call out a breaking change you had to code for.

Do not mix a feature into a dependency pull request.

Done when the manifests match the lockfile, the relevant checks are green, and the proof names the version change.
