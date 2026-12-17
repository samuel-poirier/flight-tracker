#!/usr/bin/env bash
# Compile the desktop binary inside ROOTFS. The repo is at ROOTFS/src.
set -euo pipefail

TARGET="${TARGET:-armhf}"
ROOTFS="${ROOTFS:-/rootfs}"

case "${TARGET}" in
  armhf | arm64) ;;
  *)
    echo "TARGET must be armhf or arm64" >&2
    exit 1
    ;;
esac

if [[ ! -f "${ROOTFS}/src/desktop/go.mod" ]]; then
  echo "missing ${ROOTFS}/src/desktop/go.mod" >&2
  exit 1
fi

SCRIPT_DIR=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
# shellcheck disable=SC1091
source "${SCRIPT_DIR}/rootfs-mount.sh"

cp /etc/resolv.conf "${ROOTFS}/etc/resolv.conf"
cp "${SCRIPT_DIR}/compile-inside.sh" "${ROOTFS}/tmp/compile-inside.sh"
chmod 0755 "${ROOTFS}/tmp/compile-inside.sh"
printf '%s\n' "${TARGET}" >"${ROOTFS}/etc/ft-target"

mount_rootfs
trap umount_rootfs EXIT

chroot "${ROOTFS}" /bin/bash /tmp/compile-inside.sh
