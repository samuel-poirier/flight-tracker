# Local commands. The checks in CI stay in .github/workflows/pr.yml.
# `just` with no arguments runs `build-pi`. `just --list` lists every recipe.

# Original Raspberry Pi Zero and Zero W (ARMv6, 32-bit). Also for armv7l, a 32-bit OS on a Zero 2 W.
[default]
build-pi:
	mkdir -p bin
	CGO_ENABLED=0 GOOS=linux GOARCH=arm GOARM=6 go build -o bin/flight-tracker-linux-armv6 ./cmd/flight-tracker

# Raspberry Pi Zero 2 W on a 64-bit OS (linux/arm64).
build-pi2:
	mkdir -p bin
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -o bin/flight-tracker-linux-arm64 ./cmd/flight-tracker

# Original Zero / Zero W and Zero 2 W (64-bit): build both binaries.
build-pi-all: build-pi build-pi2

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

# Copy both Pi binaries and scripts/pi to {{host}}.
# install=1 runs the installer there with sudo.
# Example: just deploy-pi host=pi@raspberrypi.local
# Example: just deploy-pi host=pi@raspberrypi.local install=1
deploy-pi host install='0': build-pi-all
	#!/usr/bin/env bash
	set -euo pipefail
	host="{{host}}"
	do_install="{{install}}"
	if [ -z "$host" ]; then
		printf 'pass host=user@host\n' >&2
		exit 1
	fi
	ssh "$host" 'mkdir -p ~/flight-tracker-deploy/bin ~/flight-tracker-deploy/scripts'
	scp bin/flight-tracker-linux-armv6 bin/flight-tracker-linux-arm64 "$host:flight-tracker-deploy/bin/"
	scp -r scripts/pi "$host:flight-tracker-deploy/scripts/"
	if [ "$do_install" = "1" ]; then
		ssh -t "$host" 'sudo bash ~/flight-tracker-deploy/scripts/pi/install.sh'
	fi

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
