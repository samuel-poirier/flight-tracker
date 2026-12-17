# Agent contract

This file is the only agent contract for the repository. `CLAUDE.md`, `GEMINI.md`, `.github/copilot-instructions.md`, and `.cursor/rules/agents.mdc` point here. Procedures live in `.agents/skills/`. Do not copy those procedures into this file.

## Project

- Name: flight-tracker
- Purpose: show the next two flights from a shared Google Calendar.
- Stack: Go 1.27. The headless server uses the standard library only. The desktop window is a separate module and uses Wails v2. See [docs/raspberry-pi-desktop.md](docs/raspberry-pi-desktop.md).
- Human owner: [@samuel-poirier](https://github.com/samuel-poirier). The owner reviews proof and merges.

## Workflow

1. Start from an issue with acceptance criteria. Use `.github/ISSUE_TEMPLATE/`. If the work has no issue, open one with the `plan-change` skill before editing code.
2. Branch from the default branch: `type/short-description`, lowercase, hyphenated. `type` is a Conventional Commit type. Example: `feat/invite-link`.
3. Commit in small steps. Each commit message is a Conventional Commit. The subject is imperative and has no trailing period.
4. Open a pull request with `.github/pull_request_template.md`. The title is a Conventional Commit. Fill the Proof section.
5. Stop. Leave the pull request open. A human reviews the proof and merges.

## Definition of done

- Every acceptance criterion in the issue is true.
- Each behavior change has a test that failed before the code that makes it pass.
- The Proof section is filled in, and `python3 scripts/check_proof.py` accepts the body.
- The checks in `.github/workflows/pr.yml` are green on the latest run.
- Docs that this change would make false are updated in the same pull request.
- The pull request is open and unmerged.

## Coding standards

- Match the style of the file you are editing.
- Change only what the issue needs. A drive-by cleanup goes in its own issue.
- Test behavior at the public seam named in the issue, not private helpers.
- Prefer names from the issue. When a term keeps getting re-explained, add `GLOSSARY.md` and point to it from this file.
- A comment records a constraint the code cannot show.

## Checks

CI is `.github/workflows/pr.yml`. It runs on pull requests.

From the repository root:

```bash
bash scripts/check.sh
python3 scripts/check_proof.py path/to/pr-body.md
```

`scripts/check.sh` is the local markdown lint, spell check, and link check. CI pins the GitHub Actions that run those jobs. The `test` job runs `go build ./...`, `go vet ./...`, and `go test -race ./...`. `just verify` is the local bundle: the `gofmt` check, `go vet`, `go test -race`, and `scripts/check.sh`. The pull request title and the Proof section are checked in CI.

## Skills

Reach for a skill when the task matches. Each skill is `.agents/skills/<name>/SKILL.md`.

- `plan-change`: write the issue, the acceptance criteria, and the test seams before editing.
- `tdd`: red, green, refactor for a behavior change.
- `prove-work`: fill the Proof section with commands, output, and risk.
- `open-pr`: open the pull request with the template and stop before a merge.
- `address-review`: answer review comments with code and updated proof.
- `debug-ci`: get the failing check red locally, then make it green.
- `write-adr`: record a hard-to-reverse decision in `docs/adr/`.
- `update-docs`: update docs the change would otherwise make false.
- `update-dependencies`: review a dependency bump and prove it.
- `bootstrap-stack`: add a stack and replace the placeholder `test` job.

## Commits and branches

[Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/): `type: subject` or `type(scope): subject`.

Types: `feat`, `fix`, `docs`, `style`, `refactor`, `perf`, `test`, `build`, `ci`, `chore`, `revert`.

Examples:

```text
feat: add invite links
fix: reject an empty cart
docs: describe the ruleset
```

## Safety

- Push the feature branch and open a pull request. A human merges.
- Do not merge. Do not force-push. Do not rewrite published history.
- Keep secrets out of files, commits, logs, and proof. Paste `<REDACTED>` instead. `.gitignore` ignores `.env`.
- Workflow permissions stay `contents: read` unless a job cannot work without more. The title check is the one job that also reads pull requests.
