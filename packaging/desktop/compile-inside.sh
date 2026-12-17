#!/usr/bin/env bash
# Runs inside the target rootfs, under qemu. TARGET and the source tree are
# already in place. GOARM=6 alone is not enough for a Pi Zero: the C toolchain
# must emit ARMv6, or the binary dies with SIGILL on ARM1176.
set -euo pipefail

TARGET=$(cat /etc/ft-target)
export PATH="/usr/local/go/bin:${PATH}"
export CGO_ENABLED=1
export GOOS=linux
export GOTOOLCHAIN=local
export GOPROXY="${GOPROXY:-https://proxy.golang.org,direct}"
export GOSUMDB="${GOSUMDB:-sum.golang.org}"

case "${TARGET}" in
  armhf)
    export GOARCH=arm
    export GOARM=6
    export CGO_CFLAGS="-march=armv6zk -mcpu=arm1176jzf-s -mfpu=vfp -mfloat-abi=hard -marm"
    export CGO_LDFLAGS="${CGO_CFLAGS}"
    out=flight-tracker-desktop-linux-armv6
    ;;
  arm64)
    export GOARCH=arm64
    unset GOARM || true
    out=flight-tracker-desktop-linux-arm64
    ;;
  *)
    echo "bad TARGET=${TARGET}" >&2
    exit 1
    ;;
esac

cd /src/desktop
go build -mod=readonly -trimpath -tags "desktop,production,webkit2_41" -o "/out/${out}" .
echo "built /out/${out}"
