# Branch protection

Apply this on the default branch after the first pull request has run, so the check names exist. GitHub calls the current control a [ruleset](https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/managing-rulesets/creating-rulesets-for-a-repository). The rule list is [available rules for rulesets](https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/managing-rulesets/available-rules-for-rulesets). This file is guidance. Creating the ruleset is a human step in the repository settings.

Target the default branch.

- **Require a pull request before merging.** Set required approvals to 1.
- **Require review from Code Owners.** The owners are in `.github/CODEOWNERS` (`@samuel-poirier` in this starter). On a new repository, change the handle to someone with write access. See [about code owners](https://docs.github.com/en/repositories/managing-your-repositorys-settings-and-features/customizing-your-repository/about-code-owners).
- **Dismiss stale pull request approvals when new commits are pushed.**
- **Require status checks to pass.** Add the checks from `.github/workflows/pr.yml`:
  - `markdown-lint`
  - `link-check`
  - `spell-check`
  - `proof`
  - `conventional-commit`
  - `test`
  The picker sometimes shows them as `PR hygiene / <job>`. Use the string the picker shows.
- **Block force pushes.** Leave this on. It is the default for a ruleset.
- **Require linear history.** Allow squash merges or rebase merges in the repository settings, and turn merge commits off. Linear history rejects merge commits, and GitHub requires squash or rebase to be allowed before the rule can be satisfied.

Do not put a coding agent on the bypass list. A human reviews the proof and merges.

If you squash, set the squash commit message to the pull request title so the history stays a Conventional Commit. That setting is [configuring commit squashing](https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/configuring-pull-request-merges/configuring-commit-squashing-for-pull-requests).

When `bootstrap-stack` renames a check, update the required list in the same change.
