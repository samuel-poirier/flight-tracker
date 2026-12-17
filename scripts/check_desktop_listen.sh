#!/usr/bin/env bash
# Start a desktop binary under Xvfb and fail if it exits or listens on TCP.
# Usage: check_desktop_listen.sh PATH
set -euo pipefail

if [[ $# -ne 1 ]]; then
  echo "usage: check_desktop_listen.sh PATH" >&2
  exit 2
fi

bin=$1
if [[ ! -x "${bin}" ]]; then
  echo "not executable: ${bin}" >&2
  exit 1
fi

for cmd in dbus-run-session xvfb-run ss; do
  if ! command -v "${cmd}" >/dev/null 2>&1; then
    echo "missing ${cmd}" >&2
    exit 1
  fi
done

log=$(mktemp)
ports=$(mktemp)
runtime_dir=$(mktemp -d)
cleanup() {
  if [[ -n "${pid:-}" ]]; then
    kill "${pid}" 2>/dev/null || true
    wait "${pid}" 2>/dev/null || true
  fi
  rm -rf "${runtime_dir}"
  rm -f "${log}" "${ports}"
}
trap cleanup EXIT

export GDK_BACKEND=x11
export HOME="${HOME:-/tmp}"
export XDG_RUNTIME_DIR="${runtime_dir}"
chmod 700 "${XDG_RUNTIME_DIR}"

dbus-run-session -- xvfb-run -a -s '-screen 0 1280x720x24' "${bin}" --demo >"${log}" 2>&1 &
pid=$!

wait_seconds="${DESKTOP_WAIT_SECONDS:-45}"
ready=0
page=0
for _ in $(seq 1 "${wait_seconds}"); do
  if ! kill -0 "${pid}" 2>/dev/null; then
    echo "desktop process exited" >&2
    cat "${log}" >&2
    exit 1
  fi
  if grep -q 'desktop ready' "${log}"; then
    ready=1
  fi
  if grep -Eq 'path=/($|[[:space:]])' "${log}"; then
    page=1
  fi
  if [[ "${ready}" == 1 && "${page}" == 1 ]]; then
    break
  fi
  sleep 1
done

if ! kill -0 "${pid}" 2>/dev/null; then
  echo "desktop process is not running" >&2
  cat "${log}" >&2
  exit 1
fi

echo "----- desktop log -----"
cat "${log}"
echo "----- listening TCP -----"
ss -ltnp >"${ports}" 2>/dev/null || ss -ltn >"${ports}"
cat "${ports}"

# Other services may already be listening in this network namespace.
# Fail only when this process, or one of its children, owns a TCP listener.
descendants() {
  local parent=$1
  local child
  printf '%s\n' "${parent}"
  for child in $(ps -o pid= --ppid "${parent}" 2>/dev/null); do
    descendants "${child}"
  done
}
owned=0
while IFS= read -r child; do
  [[ -z "${child}" ]] && continue
  if grep -q "pid=${child}," "${ports}"; then
    echo "pid ${child} is listening" >&2
    owned=1
  fi
done < <(descendants "${pid}")
if grep -E 'flight-tracker-desktop|WebKitWebProcess|WebKitNetworkProcess|WebKitGPUProcess' "${ports}" >/dev/null; then
  echo "a desktop or WebKit process is listening" >&2
  owned=1
fi
if [[ "${owned}" -ne 0 ]]; then
  exit 1
fi

if [[ "${ready}" != 1 ]]; then
  echo "desktop ready was not logged" >&2
  exit 1
fi
if [[ "${page}" != 1 ]]; then
  echo "the board page was not requested" >&2
  exit 1
fi

echo "desktop stayed up, served /, and has no listening TCP port"
