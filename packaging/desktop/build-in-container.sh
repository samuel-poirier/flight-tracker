#!/usr/bin/env bash
# Runs inside the privileged builder container. The repo is mounted at /src
# and the rootfs volume at ROOTFS.
set -euo pipefail

if [[ ! -d /src/desktop ]]; then
  echo "mount the repository at /src" >&2
  exit 1
fi

script_dir=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
bash "${script_dir}/enable-binfmt.sh"
bash "${script_dir}/create-rootfs.sh"

mkdir -p "${ROOTFS}/src"
tar -C /src -cf - --exclude=./bin --exclude=./.git . | tar -C "${ROOTFS}/src" -xf -
bash "${script_dir}/compile.sh"
