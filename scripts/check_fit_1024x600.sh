#!/usr/bin/env bash
# Render every board view at 1024x600 and fail if any of it falls outside.
# Usage: scripts/check_fit_1024x600.sh OUTPUT_DIR
set -euo pipefail

if [[ $# -ne 1 ]]; then
  echo "usage: scripts/check_fit_1024x600.sh OUTPUT_DIR" >&2
  exit 2
fi

out=$1
root=$(cd "$(dirname "$0")/.." && pwd)
mkdir -p "${out}"
work=$(mktemp -d)
cleanup() {
  if [[ -n "${pids:-}" ]]; then
    # shellcheck disable=SC2086
    kill ${pids} 2>/dev/null || true
  fi
  if [[ -n "${xvfb:-}" ]]; then
    kill "${xvfb}" 2>/dev/null || true
  fi
  rm -rf "${work}"
}
trap cleanup EXIT
pids=""

export PATH="/usr/local/go/bin:${PATH}"
cd "${root}"
CGO_ENABLED=0 go build -o "${work}/flight-tracker" ./cmd/flight-tracker
if [[ "${FIT_SKIP_WAILS:-}" != 1 ]]; then
  (
    cd desktop
    CGO_ENABLED=1 go build -trimpath -tags "desktop,production,webkit2_41" -o "${work}/flight-tracker-desktop" .
  )
fi

python3 "${root}/scripts/fit_month.py" worst >"${work}/worst.ics"
python3 "${root}/scripts/fit_month.py" empty >"${work}/empty.ics"

start_fixed() {
  local name=$1
  local port=$2
  shift 2
  local log="${work}/${name}.log"
  "${work}/flight-tracker" --addr "127.0.0.1:${port}" "$@" >"${log}" 2>&1 &
  pids="${pids} $!"
  for _ in $(seq 1 50); do
    if curl -fsS "http://127.0.0.1:${port}/healthz" >/dev/null 2>&1; then
      printf 'http://127.0.0.1:%s\n' "${port}"
      return
    fi
    sleep 0.1
  done
  echo "server ${name} did not become healthy" >&2
  cat "${log}" >&2
  exit 1
}

demo=$(start_fixed demo 18080 --demo)
worst=$(start_fixed worst 18081 --name "Long Range Desk" --ics-file "${work}/worst.ics")
empty=$(start_fixed empty 18082 --ics-file "${work}/empty.ics")
error=$(start_fixed error 18083 --ics-url "https://127.0.0.1:9/no-such-calendar.ics")

sheet=$(curl -fsS "${demo}/calendar" | python3 -c '
import sys,re
html=sys.stdin.read()
m=re.search(r"pairing=([^\"&]+)", html)
print(m.group(1) if m else "")
')
if [[ -z "${sheet}" ]]; then
  echo "demo calendar has no pairing link" >&2
  exit 1
fi

node "${root}/scripts/fit_measure.mjs" "${out}" "$(cat <<JSON
[
  {"name":"web-next.png","url":"${demo}/"},
  {"name":"web-next-worst.png","url":"${worst}/"},
  {"name":"web-next-empty.png","url":"${empty}/"},
  {"name":"web-next-error.png","url":"${error}/","waitMs":2000},
  {"name":"web-calendar.png","url":"${demo}/calendar"},
  {"name":"web-calendar-sheet.png","url":"${demo}/calendar?pairing=${sheet}"},
  {"name":"web-calendar-empty.png","url":"${demo}/calendar?month=2099-01"},
  {"name":"web-timeline.png","url":"${demo}/timeline"},
  {"name":"web-timeline-selected.png","url":"${demo}/timeline?pairing=${sheet}"},
  {"name":"web-timeline-empty.png","url":"${empty}/timeline"},
  {"name":"web-calendar-worst.png","url":"${worst}/calendar"},
  {"name":"web-calendar-worst-sheet.png","url":"${worst}/calendar?pairing=fit-three-a@example.com"},
  {"name":"web-timeline-worst.png","url":"${worst}/timeline"}
]
JSON
)"

if [[ "${FIT_SKIP_WAILS:-}" == 1 ]]; then
  echo "1024x600 web fit check passed"
  exit 0
fi

capture_wails() {
  local name=$1
  local open=$2
  shift 2
  local log="${work}/wails-${name}.log"
  local display=":95"
  Xvfb "${display}" -screen 0 1024x600x24 -ac >/dev/null 2>&1 &
  xvfb=$!
  sleep 0.4
  DISPLAY="${display}" GDK_SCALE=1 GDK_DPI_SCALE=1 \
    FLIGHT_TRACKER_DESKTOP_OPEN="${open}" \
    "${work}/flight-tracker-desktop" "$@" >"${log}" 2>&1 &
  local app=$!
  pids="${pids} ${app}"
  for _ in $(seq 1 40); do
    if grep -q "desktop ready" "${log}"; then
      break
    fi
    if ! kill -0 "${app}" 2>/dev/null; then
      echo "wails ${name} exited" >&2
      cat "${log}" >&2
      exit 1
    fi
    sleep 0.25
  done
  if ! grep -q "desktop ready" "${log}"; then
    echo "wails ${name} did not become ready" >&2
    cat "${log}" >&2
    exit 1
  fi
  # The error view waits on a refused connection. Other views paint immediately.
  if [[ "${name}" == "wails-next-error.png" ]]; then
    sleep 2
  else
    sleep 1
  fi
  xwd -display "${display}" -root -silent | convert xwd:- "${out}/${name}"
  local size
  size=$(identify -format "%wx%h" "${out}/${name}")
  if [[ "${size}" != "1024x600" ]]; then
    echo "${name} is ${size}, want 1024x600" >&2
    exit 1
  fi
  kill "${app}" 2>/dev/null || true
  wait "${app}" 2>/dev/null || true
  kill "${xvfb}" 2>/dev/null || true
  wait "${xvfb}" 2>/dev/null || true
  xvfb=""
  echo "${name} is 1024x600"
}

capture_wails wails-next.png "/" --demo
capture_wails wails-next-worst.png "/" --name "Long Range Desk" --ics-file "${work}/worst.ics"
capture_wails wails-next-empty.png "/" --ics-file "${work}/empty.ics"
capture_wails wails-next-error.png "/" --ics-url "https://127.0.0.1:9/no-such-calendar.ics"
capture_wails wails-calendar.png "/calendar" --demo
capture_wails "wails-calendar-sheet.png" "/calendar?pairing=${sheet}" --demo
capture_wails wails-calendar-empty.png "/calendar?month=2099-01" --demo
capture_wails wails-timeline.png "/timeline" --demo
capture_wails "wails-timeline-selected.png" "/timeline?pairing=${sheet}" --demo
capture_wails wails-timeline-empty.png "/timeline" --ics-file "${work}/empty.ics"
capture_wails wails-calendar-worst.png "/calendar" --name "Long Range Desk" --ics-file "${work}/worst.ics"
capture_wails wails-calendar-worst-sheet.png "/calendar?pairing=fit-three-a@example.com" --name "Long Range Desk" --ics-file "${work}/worst.ics"
capture_wails wails-timeline-worst.png "/timeline" --name "Long Range Desk" --ics-file "${work}/worst.ics"

echo "1024x600 fit check passed"
