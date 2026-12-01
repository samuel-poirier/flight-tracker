# Use this template

This file describes the starter this repository was created from. The application is flight tracker. The stack is Go, and the way to run it is in the [README](../README.md).

## Create the new repository

Turn on **Template repository** in this repository's settings first. The path is Settings, General, Template repository. The control is documented in [creating a template repository](https://docs.github.com/en/repositories/creating-and-managing-repositories/creating-a-template-repository). Then use **Use this template** so the new repository starts without this history.

To keep the history instead, clone this repository and push it to a new remote.

## Rename

- Repository name, and the title in `README.md`.
- The Name and Purpose lines in `AGENTS.md`.
- `.github/CODEOWNERS`, if the human owner is not `@samuel-poirier`.

## Add a stack

The Go stack is already in place. `go.mod` is the manifest, `.gitignore` ignores build output, Dependabot watches the `gomod` ecosystem, and the `test` job runs `go build`, `go vet`, and `go test -race`. The procedure that was used is `.agents/skills/bootstrap-stack/SKILL.md`.

## Adapt CI

`.github/workflows/pr.yml` is the source of truth for checks. The hygiene jobs stay (`markdown-lint`, `link-check`, `spell-check`, `proof`, `conventional-commit`). The `test` job builds, vets, and tests the Go module.

Local equivalents:

```bash
just verify
bash scripts/check.sh
python3 scripts/check_proof.py path/to/pr-body.md
```

`scripts/check.sh` needs Node (`npx`), [typos](https://github.com/crate-ci/typos), and [lychee](https://github.com/lycheeverse/lychee). CI installs those tools itself.

## Protect the default branch

Follow `docs/branch-protection.md` and create the ruleset. Until that ruleset exists, the contract in `AGENTS.md` is the only thing stopping a push to the default branch.

## Choose a license

This starter includes the MIT License in `LICENSE`. A repository created from the template inherits that file. Replace it before you publish if you need a different license. That choice belongs to the human owner.
