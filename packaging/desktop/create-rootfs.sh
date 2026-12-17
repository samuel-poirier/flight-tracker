#!/usr/bin/env bash
# Build a foreign rootfs and install the Wails v2 Linux toolchain.
# TARGET=armhf is Raspbian trixie (ARMv6, Pi Zero / Zero W).
# TARGET=arm64 is Debian trixie (Pi Zero 2 W, 64-bit).
set -euo pipefail

TARGET="${TARGET:-armhf}"
ROOTFS="${ROOTFS:-/rootfs}"

case "${ROOTFS}" in
  /rootfs | /rootfs/* | /var/tmp/* | /tmp/*) ;;
  *)
    echo "refusing ROOTFS=${ROOTFS}" >&2
    exit 1
    ;;
esac

case "${TARGET}" in
  armhf)
    DEB_ARCH=armhf
    QEMU_BIN=qemu-arm-static
    MIRROR=http://archive.raspbian.org/raspbian
    SUITE=trixie
    GO_TARBALL=go1.27.5.linux-armv6l.tar.gz
    GO_SHA=405cb7f96e3be002c3751cff0ee4ac18a64358e3bb7c4a33321e91efbaca8b66
    ;;
  arm64)
    DEB_ARCH=arm64
    QEMU_BIN=qemu-aarch64-static
    MIRROR=http://deb.debian.org/debian
    SUITE=trixie
    GO_TARBALL=go1.27.5.linux-arm64.tar.gz
    GO_SHA=6646f0fca41f88090aef3ebbfc2b93a80b33c329f16f8a140302809eea0ebbdb
    ;;
  *)
    echo "TARGET must be armhf or arm64" >&2
    exit 1
    ;;
esac

if [[ ! -x "/usr/bin/${QEMU_BIN}" ]]; then
  echo "missing /usr/bin/${QEMU_BIN}" >&2
  exit 1
fi

SCRIPT_DIR=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
# shellcheck disable=SC1091
source "${SCRIPT_DIR}/rootfs-mount.sh"

write_sources() {
  if [[ "${TARGET}" == armhf ]]; then
    # Raspbian, not Debian armhf. Debian armhf is ARMv7 and will not run on a Pi Zero.
    printf 'deb %s %s main\n' "${MIRROR}" "${SUITE}" >"${ROOTFS}/etc/apt/sources.list"
    return
  fi
  cat >"${ROOTFS}/etc/apt/sources.list" <<EOF
deb ${MIRROR} ${SUITE} main
deb ${MIRROR} ${SUITE}-updates main
deb http://deb.debian.org/debian-security ${SUITE}-security main
EOF
}

echo "creating ${TARGET} rootfs at ${ROOTFS}"
if [[ -d "${ROOTFS}" ]]; then
  umount_rootfs || true
fi
# /rootfs may be a volume mount. Empty it instead of removing the mount point.
if mountpoint -q "${ROOTFS}"; then
  find "${ROOTFS}" -mindepth 1 -delete
else
  rm -rf "${ROOTFS}"
  mkdir -p "${ROOTFS}"
fi

debootstrap \
  --arch="${DEB_ARCH}" \
  --foreign \
  --variant=minbase \
  --no-check-gpg \
  "${SUITE}" \
  "${ROOTFS}" \
  "${MIRROR}"

cp -L "/usr/bin/${QEMU_BIN}" "${ROOTFS}/usr/bin/${QEMU_BIN}"
chmod 0755 "${ROOTFS}/usr/bin/${QEMU_BIN}"
cp /etc/resolv.conf "${ROOTFS}/etc/resolv.conf"
mkdir -p "${ROOTFS}/etc/apt" "${ROOTFS}/out" "${ROOTFS}/src" "${ROOTFS}/tmp"
write_sources

if [[ ! -e "${ROOTFS}/bin/sh" ]]; then
  echo "foreign debootstrap did not unpack /bin/sh" >&2
  exit 1
fi

mount_rootfs
trap umount_rootfs EXIT

if ! chroot "${ROOTFS}" /bin/sh /debootstrap/debootstrap --second-stage; then
  echo "debootstrap second stage failed" >&2
  tail -n 80 "${ROOTFS}/debootstrap/debootstrap.log" >&2 || true
  exit 1
fi

write_sources
chroot "${ROOTFS}" /usr/bin/apt-get update
chroot "${ROOTFS}" /usr/bin/apt-get install -y --no-install-recommends \
  bash \
  gcc \
  libc6-dev \
  pkg-config \
  libgtk-3-dev \
  libwebkit2gtk-4.1-dev \
  file \
  binutils \
  ca-certificates \
  curl \
  xz-utils \
  xvfb \
  xauth \
  dbus-x11 \
  procps \
  iproute2 \
  git

tmp_tar=$(mktemp)
curl -fsSL "https://go.dev/dl/${GO_TARBALL}" -o "${tmp_tar}"
echo "${GO_SHA}  ${tmp_tar}" | sha256sum -c -
rm -rf "${ROOTFS}/usr/local/go"
tar -C "${ROOTFS}/usr/local" -xzf "${tmp_tar}"
rm -f "${tmp_tar}"

printf '%s\n' "${TARGET}" >"${ROOTFS}/etc/ft-target"
echo "rootfs ready (${TARGET})"
