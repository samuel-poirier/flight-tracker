# software-factory-repo-bootstrap

A stack-agnostic starter for a git repository that coding agents implement and a human merges. Agents open pull requests and attach proof. Humans review that proof and are the only ones who merge.

There is no application stack yet. That choice belongs to the human owner. This repository is under the MIT License in `LICENSE`. See [docs/using-this-template.md](docs/using-this-template.md).

## Quick start

1. Turn on **Template repository** (Settings, General), then create a repository with **Use this template**. Or clone this repository.
2. Rename the project in this file and in `AGENTS.md`. Point `.github/CODEOWNERS` at the human who merges.
3. Create the ruleset in [docs/branch-protection.md](docs/branch-protection.md).
4. Add a stack with `.agents/skills/bootstrap-stack/SKILL.md`, and replace the placeholder `test` job.
5. Confirm the license. This starter ships the MIT License in `LICENSE`. Replace that file if the new repository needs a different license.

Agents read [AGENTS.md](AGENTS.md) before they edit. Skills are in `.agents/skills/`.

## Human review

An agent starts from an issue, branches, commits, and opens a pull request. The pull request body has a Proof section: what ran, the output, a CI link, UI evidence when the change is visible, and how to roll back. CI rejects a body that is still the empty template. The agent stops there. A human reads the proof, approves as code owner, and merges. Agents do not merge and do not force-push.

## Structure

```text
.
├── LICENSE                   # MIT License
├── AGENTS.md                 # agent contract (source of truth)
├── CLAUDE.md                 # pointer to AGENTS.md
├── GEMINI.md                 # pointer to AGENTS.md
├── README.md
├── .editorconfig
├── .gitignore
├── .markdownlint-cli2.jsonc
├── lychee.toml
├── typos.toml
├── .agents/skills/           # SKILL.md files
├── .claude/skills            # symlink to .agents/skills
├── .cursor/rules/agents.mdc  # pointer to AGENTS.md
├── .cursor/skills            # symlink to .agents/skills
├── .github/
│   ├── CODEOWNERS
│   ├── copilot-instructions.md
│   ├── dependabot.yml
│   ├── pull_request_template.md
│   ├── ISSUE_TEMPLATE/
│   └── workflows/pr.yml
├── docs/
│   ├── branch-protection.md
│   ├── using-this-template.md
│   └── adr/
│       ├── 0001-record-architecture-decisions.md
│       └── template.md
└── scripts/
    ├── check.sh
    └── check_proof.py
```

## Checks

Pull requests run `.github/workflows/pr.yml`: markdown lint, link check, spell check, a filled Proof section, a Conventional Commit title, and a placeholder `test` job. Locally:

```bash
bash scripts/check.sh
python3 scripts/check_proof.py path/to/pr-body.md
```

## Lineage

Skill layout, pointer-style agent docs, and the red-green loop follow [Matt Pocock's skills repository](https://github.com/mattpocock/skills). The practice list, with links, is in [.agents/skills/README.md](.agents/skills/README.md).
