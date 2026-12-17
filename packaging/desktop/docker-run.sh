#!/usr/bin/env bash
# Usage: docker-run.sh armhf|arm64 build-in-container.sh|launch-desktop.sh
# A normal docker build cannot mount /proc, which debootstrap and apt need.
# The privileged run is the build. The image only holds debootstrap and qemu.
set -euo pipefail

if [[ $# -ne 2 ]]; then
  echo "usage: docker-run.sh armhf|arm64 build-in-container.sh|launch-desktop.sh" >&2
  exit 2
fi

target=$1
action=$2
case "${target}" in
  armhf)
    root=${FT_DESKTOP_ROOTFS_ARMHF:-/var/tmp/flight-tracker-desktop-armhf}
    binary=flight-tracker-desktop-linux-armv6
    ;;
  arm64)
    root=${FT_DESKTOP_ROOTFS_ARM64:-/var/tmp/flight-tracker-desktop-arm64}
    binary=flight-tracker-desktop-linux-arm64
    ;;
  *)
    echo "target must be armhf or arm64" >&2
    exit 2
    ;;
esac

repo=$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)
mkdir -p "${root}" "${repo}/bin"

docker build -t flight-tracker-desktop-builder -f "${repo}/packaging/desktop/Dockerfile" "${repo}"
docker run --privileged --rm \
  -v "${repo}:/src:ro" \
  -v "${root}:/rootfs" \
  -e TARGET="${target}" \
  -e ROOTFS=/rootfs \
  flight-tracker-desktop-builder \
  bash "/src/packaging/desktop/${action}"

if [[ "${action}" == "build-in-container.sh" ]]; then
  cp "${root}/out/${binary}" "${repo}/bin/${binary}"
  bash "${repo}/scripts/check_desktop_binary.sh" "${repo}/bin/${binary}" "${target}"
fi
