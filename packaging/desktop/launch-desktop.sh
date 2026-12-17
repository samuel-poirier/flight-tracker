#!/usr/bin/env bash
# Launch the desktop binary inside ROOTFS under qemu and prove it does not listen.
# armhf sets QEMU_CPU=arm1176 so the run matches a Pi Zero. Binfmt cannot put
# -cpu on the argv, and qemu reads QEMU_CPU as that flag.
set -euo pipefail

TARGET="${TARGET:-}"
ROOTFS="${ROOTFS:-/rootfs}"
if [[ -z "${TARGET}" && -f "${ROOTFS}/etc/ft-target" ]]; then
  TARGET=$(cat "${ROOTFS}/etc/ft-target")
fi

case "${TARGET}" in
  armhf)
    QEMU_CPU=arm1176
    BIN=/out/flight-tracker-desktop-linux-armv6
    ;;
  arm64)
    QEMU_CPU=cortex-a53
    BIN=/out/flight-tracker-desktop-linux-arm64
    ;;
  *)
    echo "TARGET must be armhf or arm64" >&2
    exit 1
    ;;
esac

if [[ ! -x "${ROOTFS}${BIN}" ]]; then
  echo "missing ${ROOTFS}${BIN}" >&2
  exit 1
fi

SCRIPT_DIR=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
# The listen check is copied in by the image. Fall back to the repo copy.
if [[ -f /usr/local/bin/check_desktop_listen.sh ]]; then
  check_src=/usr/local/bin/check_desktop_listen.sh
elif [[ -f "${SCRIPT_DIR}/../../scripts/check_desktop_listen.sh" ]]; then
  check_src="${SCRIPT_DIR}/../../scripts/check_desktop_listen.sh"
else
  echo "missing check_desktop_listen.sh" >&2
  exit 1
fi

# shellcheck disable=SC1091
source "${SCRIPT_DIR}/rootfs-mount.sh"

cp /etc/resolv.conf "${ROOTFS}/etc/resolv.conf" || true
cp "${check_src}" "${ROOTFS}/tmp/check_desktop_listen.sh"
chmod 0755 "${ROOTFS}/tmp/check_desktop_listen.sh"

mount_rootfs
trap umount_rootfs EXIT

# binfmt runs qemu. QEMU_CPU selects ARM1176 for the Zero, or Cortex-A53 for arm64.
export QEMU_CPU
export DESKTOP_WAIT_SECONDS="${DESKTOP_WAIT_SECONDS:-180}"
bash "${SCRIPT_DIR}/enable-binfmt.sh"
chroot "${ROOTFS}" /bin/bash /tmp/check_desktop_listen.sh "${BIN}"
