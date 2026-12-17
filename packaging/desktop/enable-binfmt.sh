#!/usr/bin/env bash
# Register qemu so a chroot can exec arm and arm64 binaries.
# Calling qemu-user-static by hand does not run the programs debootstrap
# execs: those fail with "Exec format error". The kernel binfmt handler does.
set -euo pipefail

if [[ ! -e /proc/sys/fs/binfmt_misc/register ]]; then
  mkdir -p /proc/sys/fs/binfmt_misc
  mount -t binfmt_misc binfmt_misc /proc/sys/fs/binfmt_misc
fi
echo 1 >/proc/sys/fs/binfmt_misc/status

register_one() {
  local name=$1
  local conf=$2
  if [[ -e "/proc/sys/fs/binfmt_misc/${name}" ]]; then
    return 0
  fi
  if [[ ! -f "${conf}" ]]; then
    echo "missing ${conf}" >&2
    exit 1
  fi
  # A parallel build may register the same name between the check and the write.
  if ! cat "${conf}" >/proc/sys/fs/binfmt_misc/register; then
    if [[ -e "/proc/sys/fs/binfmt_misc/${name}" ]]; then
      return 0
    fi
    echo "failed to register ${name}" >&2
    exit 1
  fi
}

register_one qemu-arm /usr/lib/binfmt.d/qemu-arm.conf
register_one qemu-aarch64 /usr/lib/binfmt.d/qemu-aarch64.conf
