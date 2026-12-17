#!/usr/bin/env bash
# Open the flight tracker in Chromium after the board port accepts a connection.
#
# Raspberry Pi OS Bookworm's default desktop compositor is labwc (Wayland).
# Older Bookworm images use wayfire. X11 is selected in raspi-config.
# WAYLAND_DISPLAY selects --ozone-platform=wayland (labwc and wayfire).
# DISPLAY without WAYLAND_DISPLAY selects --ozone-platform=x11.
#
# install.sh points the session at the flight-tracker-blank cursor theme.
# On X11 this script also starts unclutter. Labwc draws the pointer itself,
# so the theme has to be set before labwc starts; a client cannot hide it later.
#
# Create /etc/flight-tracker-kiosk.disabled to leave the board running and
# skip Chromium on the next login. FLIGHT_TRACKER_KIOSK_DISABLE_FILE overrides
# that path.

set -euo pipefail

LOG=${HOME:+$HOME/.local/state/flight-tracker-kiosk.log}
LOG=${LOG:-/tmp/flight-tracker-kiosk.log}

log() {
  mkdir -p "$(dirname "$LOG")"
  printf '%s %s\n' "$(date -Is)" "$*" | tee -a "$LOG" >&2
}

disable_file=${FLIGHT_TRACKER_KIOSK_DISABLE_FILE:-/etc/flight-tracker-kiosk.disabled}
if [ -f "$disable_file" ]; then
  log "kiosk disabled ($disable_file)"
  exit 0
fi

wait_for_display() {
  local i=0
  local max=${FLIGHT_TRACKER_KIOSK_DISPLAY_WAIT:-30}
  while [ "$i" -lt "$max" ]; do
    if [ -n "${WAYLAND_DISPLAY:-}" ] || [ -n "${DISPLAY:-}" ]; then
      return 0
    fi
    i=$((i + 1))
    sleep 1
  done
  return 1
}

if ! wait_for_display; then
  log "no WAYLAND_DISPLAY or DISPLAY; start this from the desktop session"
  exit 1
fi

if [ -n "${WAYLAND_DISPLAY:-}" ]; then
  ozone=wayland
else
  ozone=x11
fi
log "compositor ozone=$ozone"

# Read KEY from a systemd-style env file. Do not source it.
config_value() {
  local file=$1 key=$2 line
  [ -f "$file" ] || return 0
  line=$(grep -E "^${key}=" "$file" | tail -n 1 || true)
  [ -n "$line" ] || return 0
  line=${line#*=}
  case "$line" in
    "'"*"'")
      line=${line#"'"}
      line=${line%"'"}
      ;;
    '"'*'"')
      line=${line#'"'}
      line=${line%'"'}
      ;;
  esac
  printf '%s' "$line"
}

env_file=${FLIGHT_TRACKER_KIOSK_ENV_FILE:-/etc/flight-tracker-kiosk.env}
file_url=$(config_value "$env_file" FLIGHT_TRACKER_KIOSK_URL || true)
url=${FLIGHT_TRACKER_KIOSK_URL:-${file_url:-http://127.0.0.1:8080}}

rest=$url
case "$url" in
  http://*) rest=${url#http://} ;;
  https://*) rest=${url#https://} ;;
  *)
    log "kiosk URL must start with http:// or https:// ($url)"
    exit 1
    ;;
esac
hostport=${rest%%/*}
hostport=${hostport%%\?*}
if [ "${hostport##*:}" != "$hostport" ]; then
  kiosk_port=${hostport##*:}
  kiosk_host=${hostport%:*}
elif [ "${url#https://}" != "$url" ]; then
  kiosk_host=$hostport
  kiosk_port=443
else
  kiosk_host=$hostport
  kiosk_port=80
fi

case "$kiosk_host" in
  "" | *[!A-Za-z0-9._-]*)
    log "refusing kiosk host: $kiosk_host"
    exit 1
    ;;
esac
case "$kiosk_port" in
  [0-9] | [0-9][0-9] | [0-9][0-9][0-9] | [0-9][0-9][0-9][0-9] | [0-9][0-9][0-9][0-9][0-9]) ;;
  *)
    log "refusing kiosk port: $kiosk_port"
    exit 1
    ;;
esac

if command -v chromium >/dev/null 2>&1; then
  browser=$(command -v chromium)
elif command -v chromium-browser >/dev/null 2>&1; then
  browser=$(command -v chromium-browser)
else
  log "chromium is not installed"
  exit 1
fi

profile=${HOME:+$HOME/.config/flight-tracker-kiosk}
profile=${profile:-/tmp/flight-tracker-kiosk}
prefs=$profile/Default/Preferences
mkdir -p "$(dirname "$prefs")"
if [ ! -f "$prefs" ]; then
  printf '%s\n' '{"profile":{"exit_type":"Normal","exited_cleanly":true}}' >"$prefs"
else
  # Clear the restore-pages prompt. Chromium treats a crashed exit as a reason
  # to offer the last session, which covers the board.
  sed -i \
    -e 's/"exited_cleanly"[[:space:]]*:[[:space:]]*false/"exited_cleanly":true/g' \
    -e 's/"exit_type"[[:space:]]*:[[:space:]]*"Crashed"/"exit_type":"Normal"/g' \
    -e 's/"exit_type"[[:space:]]*:[[:space:]]*"SessionEnded"/"exit_type":"Normal"/g' \
    "$prefs"
fi

wait_for_port() {
  local host=$1 port=$2
  local i=0
  local max=${FLIGHT_TRACKER_KIOSK_WAIT_SECONDS:-120}
  while [ "$i" -lt "$max" ]; do
    if timeout 1 bash -c 'echo >/dev/tcp/'"$host"'/'"$port" 2>/dev/null; then
      log "port ${host}:${port} is open"
      return 0
    fi
    i=$((i + 1))
    log "waiting for ${host}:${port} (${i}/${max})"
    sleep 1
  done
  log "timed out waiting for ${host}:${port}"
  return 1
}

if ! wait_for_port "$kiosk_host" "$kiosk_port"; then
  exit 1
fi

export XCURSOR_THEME=flight-tracker-blank
export XCURSOR_SIZE=24

if [ "$ozone" = x11 ]; then
  if command -v unclutter >/dev/null 2>&1; then
    # -idle 0.5 hides the pointer without a tight loop. -root covers the desktop.
    unclutter -idle 0.5 -root >/dev/null 2>&1 &
    log "unclutter started"
  fi
  if command -v xset >/dev/null 2>&1; then
    xset s off || true
    xset -dpms || true
    xset s noblank || true
    log "xset screen blanking disabled"
  fi
fi

log "starting $browser $url"
# --no-first-run and --disable-translate suppress extra dialogs that --kiosk
# still lets through on Raspberry Pi OS Chromium.
exec "$browser" \
  --kiosk \
  --noerrdialogs \
  --disable-infobars \
  --disable-session-crashed-bubble \
  --no-first-run \
  --disable-translate \
  --disable-features=TranslateUI \
  --overscroll-history-navigation=0 \
  --check-for-update-interval=31536000 \
  --user-data-dir="$profile" \
  --ozone-platform="$ozone" \
  "$url"
