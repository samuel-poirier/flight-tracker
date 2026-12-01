# Use this template

This repository is a starter for a new git repository that coding agents implement and a human merges. It does not contain an application stack.

## Create the new repository

Turn on **Template repository** in this repository's settings first. The path is Settings, General, Template repository. The control is documented in [creating a template repository](https://docs.github.com/en/repositories/creating-and-managing-repositories/creating-a-template-repository). Then use **Use this template** so the new repository starts without this history.

To keep the history instead, clone this repository and push it to a new remote.

## Rename

- Repository name, and the title in `README.md`.
- The Name and Purpose lines in `AGENTS.md`.
- `.github/CODEOWNERS`, if the human owner is not `@samuel-poirier`.

## Add a stack

Follow `.agents/skills/bootstrap-stack/SKILL.md`. The human names the stack. The skill adds the manifest, extends `.gitignore` and `.github/dependabot.yml`, and replaces the steps in the `test` job. The job name stays `test` unless `docs/branch-protection.md` is updated in the same pull request.

## Adapt CI

`.github/workflows/pr.yml` is the source of truth for checks. Keep the hygiene jobs (`markdown-lint`, `link-check`, `spell-check`, `proof`, `conventional-commit`). Replace the body of `test`.

Local equivalents:

```bash
bash scripts/check.sh
python3 scripts/check_proof.py path/to/pr-body.md
```

`scripts/check.sh` needs Node (`npx`), [typos](https://github.com/crate-ci/typos), and [lychee](https://github.com/lycheeverse/lychee). CI installs those tools itself.

## Protect the default branch

Follow `docs/branch-protection.md` and create the ruleset. Until that ruleset exists, the contract in `AGENTS.md` is the only thing stopping a push to the default branch.

## Choose a license

This starter includes the MIT License in `LICENSE`. A repository created from the template inherits that file. Replace it before you publish if you need a different license. That choice belongs to the human owner.
