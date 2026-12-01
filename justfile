# Local commands. The checks in CI stay in .github/workflows/pr.yml.

# List the commands.
default:
	@just --list

# Serve the board with the built-in example flights.
dev:
	go run ./cmd/flight-tracker --demo

# Apply gofmt, Markdown fixes, and spelling fixes.
fix:
	gofmt -w .
	npx --yes markdownlint-cli2 --fix
	typos --write-changes

# Fail if gofmt would change a file, then vet, test, and run scripts/check.sh.
verify:
	#!/usr/bin/env bash
	set -euo pipefail
	dirty="$(gofmt -l .)"
	if [ -n "$dirty" ]; then
		printf '%s\n' "$dirty"
		exit 1
	fi
	go vet ./...
	go test -race ./...
	bash scripts/check.sh
