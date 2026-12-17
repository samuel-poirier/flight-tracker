#!/usr/bin/env bash
# Exercise scripts/pi/install.sh and uninstall.sh without a Raspberry Pi.
# Uses --sysroot so the host system is not modified.
set -euo pipefail

ROOT=$(cd "$(dirname "$0")/../.." && pwd)
PI=$ROOT/scripts/pi
cd "$ROOT"

fail() {
  printf 'FAIL: %s\n' "$*" >&2
  exit 1
}

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

unset FLIGHT_TRACKER_PI_MODEL FLIGHT_TRACKER_PI_ARCH FLIGHT_TRACKER_PI_DEB_ARCH || true

make_bins() {
  local dir=$1
  mkdir -p "$dir"
  printf 'ARMV6\n' >"$dir/flight-tracker-linux-armv6"
  printf 'ARM64\n' >"$dir/flight-tracker-linux-arm64"
  chmod 755 "$dir/flight-tracker-linux-armv6" "$dir/flight-tracker-linux-arm64"
}

snapshot() {
  local root=$1
  (
    cd "$root" || exit 0
    find . -print | sort | while IFS= read -r p; do
      if [ -L "$p" ]; then
        printf 'link %s -> %s\n' "$p" "$(readlink "$p")"
      elif [ -f "$p" ]; then
        printf 'file %s %s %s\n' "$p" "$(stat -c '%a' "$p")" "$(sha256sum "$p" | awk '{ print $1 }')"
      elif [ -d "$p" ]; then
        printf 'dir %s\n' "$p"
      fi
    done
  )
}

run_capture() {
  set +e
  LAST_OUT=$("$@" 2>&1)
  LAST_CODE=$?
  set -e
  printf '%s\n' "$LAST_OUT" >"$tmp/last.out"
}

expect_fail() {
  local name=$1
  shift
  run_capture "$@"
  if [ "$LAST_CODE" -eq 0 ]; then
    printf '%s\n' "$LAST_OUT" >&2
    fail "$name expected a non-zero exit"
  fi
}

expect_ok() {
  local name=$1
  shift
  run_capture "$@"
  if [ "$LAST_CODE" -ne 0 ]; then
    printf '%s\n' "$LAST_OUT" >&2
    fail "$name exited $LAST_CODE"
  fi
}

assert_grep() {
  local pattern=$1
  if ! printf '%s\n' "$LAST_OUT" | grep -E -q "$pattern"; then
    printf '%s\n' "$LAST_OUT" >&2
    fail "output missing /$pattern/"
  fi
}

refute_actions() {
  if printf '%s\n' "$LAST_OUT" | grep -E -q '^(install |create |enable |write |set |link |append |restart |apt-get |remove |disable screen|desktop autologin for)'; then
    printf '%s\n' "$LAST_OUT" >&2
    fail "second install still performed an action"
  fi
}

make_bins "$tmp/bins"

printf '== missing armv6 binary ==\n'
expect_fail "missing armv6" \
  env -u FLIGHT_TRACKER_PI_DEB_ARCH \
  bash "$PI/install.sh" --sysroot "$tmp/miss-v6" --binary-dir "$tmp/empty" --user pi \
  --model "Raspberry Pi Zero W Rev 1.1" --arch armv6l
mkdir -p "$tmp/empty"
expect_fail "missing armv6 file" \
  env -u FLIGHT_TRACKER_PI_DEB_ARCH \
  bash "$PI/install.sh" --sysroot "$tmp/miss-v6" --binary-dir "$tmp/empty" --user pi \
  --model "Raspberry Pi Zero W Rev 1.1" --arch armv6l
assert_grep 'flight-tracker-linux-armv6'
assert_grep 'just build-pi([^0-9A-Za-z-]|$)'
if [ -d "$tmp/miss-v6" ] && find "$tmp/miss-v6" -type f | grep -q .; then
  fail "failed install wrote files"
fi

printf '== missing arm64 binary ==\n'
expect_fail "missing arm64" \
  env -u FLIGHT_TRACKER_PI_DEB_ARCH \
  bash "$PI/install.sh" --sysroot "$tmp/miss-v8" --binary-dir "$tmp/empty" --user pi \
  --model "Raspberry Pi Zero 2 W Rev 1.0" --arch aarch64
assert_grep 'flight-tracker-linux-arm64'
assert_grep 'just build-pi2'

printf '== unknown board ==\n'
expect_fail "unknown board" \
  env -u FLIGHT_TRACKER_PI_DEB_ARCH \
  bash "$PI/install.sh" --sysroot "$tmp/bad" --binary-dir "$tmp/bins" --user pi \
  --model "Raspberry Pi 4 Model B" --arch x86_64
assert_grep 'Cannot choose a binary'

printf '== dry-run writes nothing ==\n'
issue_before=$(stat -c '%Y' /etc/issue 2>/dev/null || printf 'missing')
expect_ok "dry-run sysroot" \
  env -u FLIGHT_TRACKER_PI_DEB_ARCH \
  bash "$PI/install.sh" --dry-run --sysroot "$tmp/dry" --binary-dir "$tmp/bins" --user pi \
  --model "Raspberry Pi Zero W Rev 1.1" --arch armv6l
assert_grep '^dry-run: '
assert_grep 'create system user flight-tracker'
if [ -d "$tmp/dry" ] && find "$tmp/dry" \( -type f -o -type l \) | grep -q .; then
  find "$tmp/dry" \( -type f -o -type l \) >&2
  fail "dry-run wrote a sysroot"
fi
expect_ok "dry-run host" \
  env -u FLIGHT_TRACKER_PI_DEB_ARCH \
  bash "$PI/install.sh" --dry-run --skip-packages --binary-dir "$tmp/bins" --user pi \
  --model "Raspberry Pi Zero W Rev 1.1" --arch armv6l
assert_grep 'raspi-config nonint do_blanking 1'
assert_grep 'raspi-config nonint do_boot_behaviour B4'
issue_after=$(stat -c '%Y' /etc/issue 2>/dev/null || printf 'missing')
if [ "$issue_before" != "$issue_after" ]; then
  fail "dry-run changed /etc/issue"
fi
if [ -e /opt/flight-tracker/flight-tracker ] || [ -e /etc/systemd/system/flight-tracker.service ]; then
  fail "dry-run wrote a host install path"
fi

cycle() {
  local name=$1 model=$2 arch=$3 variant=$4
  local deb=${5:-}
  local root=$tmp/root-$name
  local snap1 snap2
  rm -rf "$root"
  printf '== %s first install ==\n' "$name"
  expect_ok "$name first" \
    env FLIGHT_TRACKER_PI_DEB_ARCH="$deb" \
    bash "$PI/install.sh" --sysroot "$root" --binary-dir "$tmp/bins" --user pi \
    --model "$model" --arch "$arch"
  printf '%s\n' "$LAST_OUT"
  grep -q "$variant" "$root/opt/flight-tracker/flight-tracker" || fail "$name installed the wrong binary"
  cmp "$PI/flight-tracker.service" "$root/etc/systemd/system/flight-tracker.service"
  cmp "$PI/kiosk.sh" "$root/usr/local/bin/flight-tracker-kiosk"
  cmp "$PI/flight-tracker-kiosk.desktop" "$root/etc/xdg/autostart/flight-tracker-kiosk.desktop"
  grep -q 'Restart=on-failure' "$root/etc/systemd/system/flight-tracker.service"
  grep -q 'After=network-online.target' "$root/etc/systemd/system/flight-tracker.service"
  grep -q 'Wants=network-online.target' "$root/etc/systemd/system/flight-tracker.service"
  grep -q 'User=flight-tracker' "$root/etc/systemd/system/flight-tracker.service"
  grep -q 'FLIGHT_TRACKER_DEMO=1' "$root/etc/flight-tracker.env"
  grep -q 'FLIGHT_TRACKER_KIOSK_URL=http://127.0.0.1:8080' "$root/etc/flight-tracker-kiosk.env"
  grep -q 'XCURSOR_THEME=flight-tracker-blank' "$root/etc/environment"
  grep -q 'XCURSOR_THEME=flight-tracker-blank' "$root/etc/xdg/labwc/environment.d/flight-tracker-kiosk.env"
  cmp "$PI/10-blanking.conf" "$root/etc/X11/xorg.conf.d/10-blanking.conf"
  local magic
  magic=$(head -c 4 "$root/usr/share/icons/flight-tracker-blank/cursors/left_ptr")
  [ "$magic" = "Xcur" ] || fail "$name cursor theme is not an Xcursor file"
  [ -L "$root/etc/systemd/system/multi-user.target.wants/flight-tracker.service" ] || fail "$name service is not enabled"
  grep -q '^flight-tracker:' "$root/etc/passwd"
  assert_grep 'create system user flight-tracker'
  assert_grep 'enable flight-tracker.service|enabled with systemctl'

  snap1=$(snapshot "$root")
  printf '== %s second install ==\n' "$name"
  expect_ok "$name second" \
    env FLIGHT_TRACKER_PI_DEB_ARCH="$deb" \
    bash "$PI/install.sh" --sysroot "$root" --binary-dir "$tmp/bins" --user pi \
    --model "$model" --arch "$arch"
  printf '%s\n' "$LAST_OUT"
  refute_actions
  snap2=$(snapshot "$root")
  if [ "$snap1" != "$snap2" ]; then
    diff -u <(printf '%s\n' "$snap1") <(printf '%s\n' "$snap2") >&2 || true
    fail "$name second install changed files"
  fi

  printf '== %s uninstall ==\n' "$name"
  expect_ok "$name uninstall" bash "$PI/uninstall.sh" --sysroot "$root"
  printf '%s\n' "$LAST_OUT"
  [ ! -e "$root/opt/flight-tracker/flight-tracker" ] || fail "$name binary remains"
  [ ! -e "$root/etc/systemd/system/flight-tracker.service" ] || fail "$name unit remains"
  [ ! -e "$root/usr/local/bin/flight-tracker-kiosk" ] || fail "$name kiosk remains"
  [ ! -e "$root/etc/xdg/autostart/flight-tracker-kiosk.desktop" ] || fail "$name autostart remains"
  [ ! -e "$root/usr/share/icons/flight-tracker-blank" ] || fail "$name cursor theme remains"
  if [ -f "$root/etc/passwd" ] && grep -q '^flight-tracker:' "$root/etc/passwd"; then
    fail "$name user remains"
  fi
  expect_ok "$name uninstall again" bash "$PI/uninstall.sh" --sysroot "$root"
  assert_grep 'already absent'
}

cycle "zero-w" "Raspberry Pi Zero W Rev 1.1" armv6l ARMV6
cycle "zero-w-aarch64-model" "Raspberry Pi Zero W Rev 1.1" aarch64 ARMV6
cycle "zero-2-armv7" "Raspberry Pi Zero 2 W Rev 1.0" armv7l ARMV6
cycle "zero-2-arm64" "Raspberry Pi Zero 2 W Rev 1.0" aarch64 ARM64
cycle "zero-2-armhf-userland" "Raspberry Pi Zero 2 W Rev 1.0" aarch64 ARMV6 armhf

if [ -e /etc/systemd/system/flight-tracker.service ] || [ -e /opt/flight-tracker/flight-tracker ]; then
  fail "sysroot test wrote a host install path"
fi

printf '== kiosk launch ==\n'
fake=$tmp/fakebin
mkdir -p "$fake"
cat >"$fake/chromium" <<'EOF'
#!/bin/sh
printf '%s\n' "$@" >"${CHROMIUM_ARGS_FILE:?}"
exit 0
EOF
chmod 755 "$fake/chromium"

tools=$tmp/tools
mkdir -p "$tools"
for cmd in bash timeout sed date mkdir grep tee sleep dirname; do
  ln -s "$(command -v "$cmd")" "$tools/$cmd"
done

start_listener() {
  local portfile=$1
  python3 - "$portfile" <<'PY' &
import socket, sys
path = sys.argv[1]
server = socket.socket()
server.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
server.bind(("127.0.0.1", 0))
server.listen(1)
with open(path, "w", encoding="utf-8") as handle:
    handle.write(str(server.getsockname()[1]))
    handle.flush()
server.accept()
PY
  LISTENER_PID=$!
}

wait_port() {
  local portfile=$1 i=0
  while [ "$i" -lt 50 ]; do
    if [ -s "$portfile" ]; then
      cat "$portfile"
      return 0
    fi
    i=$((i + 1))
    sleep 0.1
  done
  fail "listener did not publish a port"
}

home=$tmp/kiosk-home
mkdir -p "$home/.config/flight-tracker-kiosk/Default"
printf '%s\n' '{"profile":{"exit_type":"Crashed","exited_cleanly":false}}' \
  >"$home/.config/flight-tracker-kiosk/Default/Preferences"
portfile=$tmp/port1
start_listener "$portfile"
port=$(wait_port "$portfile")
args=$tmp/chromium.args
rm -f "$args"
env -u DISPLAY \
  WAYLAND_DISPLAY=wayland-0 \
  HOME="$home" \
  PATH="$fake:$tools" \
  CHROMIUM_ARGS_FILE="$args" \
  FLIGHT_TRACKER_KIOSK_URL="http://127.0.0.1:$port" \
  FLIGHT_TRACKER_KIOSK_WAIT_SECONDS=5 \
  FLIGHT_TRACKER_KIOSK_DISPLAY_WAIT=1 \
  bash "$PI/kiosk.sh"
grep -F -x -- '--kiosk' "$args" >/dev/null || fail "kiosk missing --kiosk"
grep -F -x -- '--noerrdialogs' "$args" >/dev/null || fail "kiosk missing --noerrdialogs"
grep -F -x -- '--disable-infobars' "$args" >/dev/null || fail "kiosk missing --disable-infobars"
grep -F -x -- '--disable-session-crashed-bubble' "$args" >/dev/null || fail "kiosk missing crash bubble flag"
grep -F -x -- '--ozone-platform=wayland' "$args" >/dev/null || fail "kiosk did not select wayland"
grep -F -x -- "http://127.0.0.1:$port" "$args" >/dev/null || fail "kiosk URL was not passed through"
grep -q '"exited_cleanly":true' "$home/.config/flight-tracker-kiosk/Default/Preferences"
grep -q '"exit_type":"Normal"' "$home/.config/flight-tracker-kiosk/Default/Preferences"
wait "$LISTENER_PID" || true

home2=$tmp/kiosk-home-x11
rm -f "$args"
portfile=$tmp/port2
start_listener "$portfile"
port=$(wait_port "$portfile")
env -u WAYLAND_DISPLAY \
  DISPLAY=:0 \
  HOME="$home2" \
  PATH="$fake:$tools" \
  CHROMIUM_ARGS_FILE="$args" \
  FLIGHT_TRACKER_KIOSK_URL="http://127.0.0.1:$port/" \
  FLIGHT_TRACKER_KIOSK_WAIT_SECONDS=5 \
  bash "$PI/kiosk.sh"
grep -F -x -- '--ozone-platform=x11' "$args" >/dev/null || fail "kiosk did not select x11"
grep -q '"exited_cleanly":true' "$home2/.config/flight-tracker-kiosk/Default/Preferences"
wait "$LISTENER_PID" || true

disabled=$tmp/kiosk.disabled
touch "$disabled"
rm -f "$args"
env \
  HOME="$tmp/kiosk-disabled" \
  PATH="$fake:$tools" \
  CHROMIUM_ARGS_FILE="$args" \
  FLIGHT_TRACKER_KIOSK_DISABLE_FILE="$disabled" \
  WAYLAND_DISPLAY=wayland-0 \
  bash "$PI/kiosk.sh"
if [ -e "$args" ]; then
  fail "disabled kiosk still started Chromium"
fi

expect_fail "missing chromium" \
  env -u DISPLAY \
  WAYLAND_DISPLAY=wayland-0 \
  HOME="$tmp/no-browser" \
  PATH="$tools" \
  FLIGHT_TRACKER_KIOSK_URL=http://127.0.0.1:9 \
  FLIGHT_TRACKER_KIOSK_DISPLAY_WAIT=1 \
  bash "$PI/kiosk.sh"
assert_grep 'chromium is not installed'

printf 'self-test passed\n'
