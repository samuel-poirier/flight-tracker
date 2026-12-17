#!/usr/bin/env bash
# Local markdown lint, spell check, and link check.
# CI pins the same jobs in .github/workflows/pr.yml.
set -euo pipefail

cd "$(dirname "$0")/.."

if ! command -v npx >/dev/null 2>&1; then
  echo "npx is required to run markdownlint-cli2." >&2
  exit 1
fi

npx --yes markdownlint-cli2

if ! command -v typos >/dev/null 2>&1; then
  echo "typos is required. https://github.com/crate-ci/typos" >&2
  exit 1
fi
typos

if ! command -v lychee >/dev/null 2>&1; then
  echo "lychee is required. https://github.com/lycheeverse/lychee" >&2
  exit 1
fi
lychee "**/*.md"

if ! command -v shellcheck >/dev/null 2>&1; then
  echo "shellcheck is required. https://github.com/koalaman/shellcheck" >&2
  exit 1
fi
shellcheck -x -P SCRIPTDIR scripts/pi/*.sh
