# Local commands. The checks in CI stay in .github/workflows/pr.yml.
# `just` with no arguments runs `build-pi`. `just --list` lists every recipe.

# Cross-compile a static Linux ARMv6 binary for the original Pi Zero and Zero W.
[default]
build-pi:
	mkdir -p bin
	CGO_ENABLED=0 GOOS=linux GOARCH=arm GOARM=6 go build -o bin/flight-tracker-linux-armv6 ./cmd/flight-tracker

# Cross-compile a static linux/arm64 binary for a Pi Zero 2 W on a 64-bit OS. A 32-bit OS on the Zero 2 W can use the ARMv6 binary, or an ARMv7 build (GOARM=7).
build-pi2:
	mkdir -p bin
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -o bin/flight-tracker-linux-arm64 ./cmd/flight-tracker

# Delete the binaries under bin/.
clean:
	rm -rf bin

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
