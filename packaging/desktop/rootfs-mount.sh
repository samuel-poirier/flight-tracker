#!/usr/bin/env bash
# Mount the kernel filesystems a chroot needs. ROOTFS is set by the caller.
mount_rootfs() {
  mkdir -p "${ROOTFS}/proc" "${ROOTFS}/sys" "${ROOTFS}/dev/pts" "${ROOTFS}/tmp"
  if ! mountpoint -q "${ROOTFS}/proc"; then
    mount -t proc proc "${ROOTFS}/proc"
  fi
  if ! mountpoint -q "${ROOTFS}/sys"; then
    mount -t sysfs sysfs "${ROOTFS}/sys"
  fi
  if ! mountpoint -q "${ROOTFS}/dev"; then
    mount --bind /dev "${ROOTFS}/dev"
  fi
  if ! mountpoint -q "${ROOTFS}/dev/pts"; then
    mount -t devpts devpts "${ROOTFS}/dev/pts" || true
  fi
  # WebKit wants a shared-memory mount. A bind of /dev does not include it.
  mkdir -p "${ROOTFS}/dev/shm" "${ROOTFS}/run"
  if ! mountpoint -q "${ROOTFS}/dev/shm"; then
    mount -t tmpfs tmpfs "${ROOTFS}/dev/shm" || true
  fi
  if ! mountpoint -q "${ROOTFS}/run"; then
    mount -t tmpfs tmpfs "${ROOTFS}/run" || true
  fi
  chmod 1777 "${ROOTFS}/tmp"
}

umount_rootfs() {
  umount "${ROOTFS}/dev/shm" 2>/dev/null || true
  umount "${ROOTFS}/run" 2>/dev/null || true
  umount "${ROOTFS}/dev/pts" 2>/dev/null || true
  umount "${ROOTFS}/dev" 2>/dev/null || true
  umount "${ROOTFS}/sys" 2>/dev/null || true
  umount "${ROOTFS}/proc" 2>/dev/null || true
}
