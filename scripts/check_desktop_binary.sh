#!/usr/bin/env bash
# Print file, readelf, and go version -m, then assert the Pi desktop binary.
# Usage: check_desktop_binary.sh PATH armhf|arm64
set -euo pipefail

if [[ $# -ne 2 ]]; then
  echo "usage: check_desktop_binary.sh PATH armhf|arm64" >&2
  exit 2
fi

bin=$1
kind=$2

for cmd in file readelf go sha256sum; do
  if ! command -v "${cmd}" >/dev/null 2>&1; then
    echo "missing ${cmd}" >&2
    exit 1
  fi
done

echo "===== sha256 ====="
sha256sum "${bin}"
echo "===== file ====="
file "${bin}"
echo "===== readelf -d ====="
readelf -d "${bin}"
echo "===== readelf -l (interpreter) ====="
readelf -l "${bin}"
echo "===== readelf -A ====="
readelf -A "${bin}" || true
echo "===== go version -m ====="
go version -m "${bin}"

file_out=$(file "${bin}")
needed=$(readelf -d "${bin}")
interp=$(readelf -l "${bin}")
info=$(go version -m "${bin}")

case "${kind}" in
  armhf)
    grep -q 'ld-linux-armhf.so.3' <<<"${file_out}${interp}"
    grep -q 'ARM' <<<"${file_out}"
    arch=$(readelf -A "${bin}")
    grep -q 'Tag_CPU_arch: v6' <<<"${arch}"
    grep -q 'GOARM=6' <<<"${info}"
    ;;
  arm64)
    grep -q 'ld-linux-aarch64.so.1' <<<"${file_out}${interp}"
    grep -q 'aarch64' <<<"${file_out}"
    grep -q 'GOARCH=arm64' <<<"${info}"
    ;;
  *)
    echo "kind must be armhf or arm64" >&2
    exit 2
    ;;
esac

grep -q 'libwebkit2gtk-4.1.so.0' <<<"${needed}"
grep -q 'libgtk-3.so.0' <<<"${needed}"
grep -q 'webkit2_41' <<<"${info}"
grep -q 'desktop' <<<"${info}"
grep -q 'production' <<<"${info}"
echo "binary checks passed (${kind})"
