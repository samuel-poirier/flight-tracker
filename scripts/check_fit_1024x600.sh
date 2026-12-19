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
find "${out}" -maxdepth 1 -name '*.png' -delete
work=$(mktemp -d)
cleanup() {
  if [[ -f "${work}/pids" ]]; then
    mapfile -t fit_pids <"${work}/pids"
    if [[ ${#fit_pids[@]} -gt 0 ]]; then
      kill "${fit_pids[@]}" 2>/dev/null || true
    fi
  fi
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
  echo $! >>"${work}/pids"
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

for port in 18080 18081 18082 18083; do
  if (echo >/dev/tcp/127.0.0.1/"${port}") >/dev/null 2>&1; then
    echo "port ${port} is already in use; the fit check would measure a stale server" >&2
    exit 1
  fi
done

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
  {"name":"web-timeline-worst.png","url":"${worst}/timeline"},
  {"name":"web-settings.png","url":"${demo}/settings"},
  {"name":"web-settings-worst.png","url":"${worst}/settings"}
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
    FLIGHT_TRACKER_FIT_PROBE=1 \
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
  for _ in $(seq 1 40); do
    if grep -q "fit-probe " "${log}"; then
      break
    fi
    sleep 0.25
  done
  if ! grep -q "fit-probe " "${log}"; then
    echo "wails ${name} did not report a webview measurement" >&2
    cat "${log}" >&2
    exit 1
  fi
  # Screenshot the top before the probe scrolls to the bottom.
  sleep 0.3
  xwd -display "${display}" -root -silent | convert xwd:- "${out}/${name}"
  local size
  size=$(identify -format "%wx%h" "${out}/${name}")
  if [[ "${size}" != "1024x600" ]]; then
    echo "${name} is ${size}, want 1024x600" >&2
    exit 1
  fi
  local need
  need=$(python3 - "${log}" top "${name}" <<'PY'
import json, pathlib, sys
log, tag, name = sys.argv[1:]
text = pathlib.Path(log).read_text(errors="replace")
report = None
for line in text.splitlines():
    if "fit-probe " not in line:
        continue
    raw = line.split("fit-probe ", 1)[1].strip()
    try:
        item = json.loads(raw)
    except json.JSONDecodeError:
        continue
    if item.get("tag", "top") == tag:
        report = item
if report is None:
    print(f"{name} webview sent no {tag} measurement", file=sys.stderr)
    sys.exit(1)
bad = report.get("bad") or []
width = report.get("scrollWidth", 0)
if bad or width > 1024:
    print(f"{name} webview fails {width}x{report.get('scrollHeight')}", file=sys.stderr)
    for problem in bad[:12]:
        print(" ", json.dumps(problem, separators=(",", ":")), file=sys.stderr)
    sys.exit(1)
print(f"{name} webview readable {width}x{report.get('scrollHeight')}", file=sys.stderr)
client = report.get("clientHeight") or 600
if tag == "top" and report.get("scrollHeight", 0) > client + 1:
    print("bottom")
else:
    print("done")
PY
)
  if [[ "${need}" == "bottom" && ( "${open}" == "/timeline" || "${open}" == /timeline\?* ) ]]; then
    for _ in $(seq 1 40); do
      if grep -q '"tag":"down"' "${log}"; then
        break
      fi
      sleep 0.25
    done
    if ! grep -q '"tag":"down"' "${log}"; then
      echo "${name} webview did not report the Down-button scroll" >&2
      exit 1
    fi
    if grep -q '"tag":"down"' "${log}"; then
      local down="${name%.png}-scroll-down.png"
      xwd -display "${display}" -root -silent | convert xwd:- "${out}/${down}"
      size=$(identify -format "%wx%h" "${out}/${down}")
      if [[ "${size}" != "1024x600" ]]; then
        echo "${down} is ${size}, want 1024x600" >&2
        exit 1
      fi
      python3 - "${log}" down "${down}" <<'PY'
import json, pathlib, sys
log, tag, name = sys.argv[1:]
text = pathlib.Path(log).read_text(errors="replace")
report = None
for line in text.splitlines():
    if "fit-probe " not in line:
        continue
    raw = line.split("fit-probe ", 1)[1].strip()
    try:
        item = json.loads(raw)
    except json.JSONDecodeError:
        continue
    if item.get("tag") == tag:
        report = item
if report is None:
    print(f"{name} webview sent no {tag} measurement", file=sys.stderr)
    sys.exit(1)
bad = report.get("bad") or []
width = report.get("scrollWidth", 0)
if bad or width > 1024:
    print(f"{name} webview fails {width}x{report.get('scrollHeight')}", file=sys.stderr)
    for problem in bad[:12]:
        print(" ", json.dumps(problem, separators=(",", ":")), file=sys.stderr)
    sys.exit(1)
print(f"{name} webview readable {width}x{report.get('scrollHeight')}", file=sys.stderr)
PY
    fi
  fi
  if [[ "${need}" == "bottom" ]]; then
    for _ in $(seq 1 40); do
      if grep -q '"tag":"bottom"' "${log}"; then
        break
      fi
      sleep 0.25
    done
    if ! grep -q '"tag":"bottom"' "${log}"; then
      echo "${name} webview did not report the scrolled page" >&2
      exit 1
    fi
    local bottom="${name%.png}-bottom.png"
    xwd -display "${display}" -root -silent | convert xwd:- "${out}/${bottom}"
    size=$(identify -format "%wx%h" "${out}/${bottom}")
    if [[ "${size}" != "1024x600" ]]; then
      echo "${bottom} is ${size}, want 1024x600" >&2
      exit 1
    fi
    python3 - "${log}" bottom "${bottom}" <<'PY'
import json, pathlib, sys
log, tag, name = sys.argv[1:]
text = pathlib.Path(log).read_text(errors="replace")
report = None
for line in text.splitlines():
    if "fit-probe " not in line:
        continue
    raw = line.split("fit-probe ", 1)[1].strip()
    try:
        item = json.loads(raw)
    except json.JSONDecodeError:
        continue
    if item.get("tag") == tag:
        report = item
if report is None:
    print(f"{name} webview sent no {tag} measurement", file=sys.stderr)
    sys.exit(1)
bad = report.get("bad") or []
width = report.get("scrollWidth", 0)
if bad or width > 1024:
    print(f"{name} webview fails {width}x{report.get('scrollHeight')}", file=sys.stderr)
    for problem in bad[:12]:
        print(" ", json.dumps(problem, separators=(",", ":")), file=sys.stderr)
    sys.exit(1)
print(f"{name} webview readable {width}x{report.get('scrollHeight')}")
PY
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
capture_wails wails-settings.png "/settings" --demo
capture_wails wails-settings-confirm.png "/settings?confirm=exit" --name "Long Range Desk" --demo

mapfile -t wails_frames < <(find "${out}" -name 'wails-*.png' ! -name 'wails-contact.png' | sort)
if [[ ${#wails_frames[@]} -gt 0 ]]; then
  montage -background '#10151c' -fill '#f4f1ea' -font DejaVu-Sans -pointsize 14 -label '%t' \
    "${wails_frames[@]}" -tile 4x -geometry 256x150+8+28 "${out}/wails-contact.png"
fi

echo "1024x600 fit check passed"
