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

# Tags: desktop (Wails window), production (no dev HTTP server), webkit2_41 (WebKitGTK 4.1).
# Native x86_64 desktop window. Needs gcc, pkg-config, libgtk-3-dev, and libwebkit2gtk-4.1-dev.
build-desktop:
	#!/usr/bin/env bash
	set -euo pipefail
	mkdir -p bin
	(
		cd desktop
		CGO_ENABLED=1 go build -trimpath -tags "desktop,production,webkit2_41" -o ../bin/flight-tracker-desktop .
	)

# Open the native window with the built-in example flights.
dev-desktop: build-desktop
	./bin/flight-tracker-desktop --demo

# Prove the native window stays up and does not listen.
check-desktop: build-desktop
	bash scripts/check_desktop_listen.sh bin/flight-tracker-desktop

# Fail if any view overflows a 1024x600 panel. Needs Chrome, Xvfb, xwd, and ImageMagick.
check-fit:
	bash scripts/check_fit_1024x600.sh /tmp/fit-1024x600

# Pi Zero / Zero W desktop binary. A privileged container builds it in a Raspbian trixie armhf rootfs.
build-desktop-pi:
	bash packaging/desktop/docker-run.sh armhf build-in-container.sh

# Pi Zero 2 W desktop binary for a 64-bit OS. A privileged container builds it in Debian trixie arm64.
build-desktop-pi2:
	bash packaging/desktop/docker-run.sh arm64 build-in-container.sh

# Both Pi desktop binaries.
build-desktop-all: build-desktop-pi build-desktop-pi2

# Run the ARMv6 binary under QEMU_CPU=arm1176. Requires build-desktop-pi first.
check-desktop-pi:
	bash packaging/desktop/docker-run.sh armhf launch-desktop.sh

# Run the arm64 binary under QEMU_CPU=cortex-a53. Requires build-desktop-pi2 first.
check-desktop-pi2:
	bash packaging/desktop/docker-run.sh arm64 launch-desktop.sh

# Apply gofmt, Markdown fixes, and spelling fixes.
fix:
	gofmt -w .
	npx --yes markdownlint-cli2 --fix
	typos --write-changes

# Fail if gofmt would change a file, then vet, test the server and the desktop module, and run scripts/check.sh.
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
	(cd desktop && go test -race ./...)
	bash scripts/check.sh
