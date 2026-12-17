#!/usr/bin/env bash
# Install the flight tracker board and the Chromium kiosk on Raspberry Pi OS.
# Safe to re-run. --dry-run prints every action and changes nothing.
#
# Binary choice matches docs/raspberry-pi.md:
#   Zero / Zero W (not Zero 2) -> armv6
#   dpkg architecture arm64     -> arm64
#   dpkg architecture armhf     -> armv6 (32-bit userland, even if uname -m is aarch64)
#   uname -m aarch64            -> arm64
#   uname -m armv6l or armv7l   -> armv6
#
# Overrides for a machine that is not the Pi:
#   --model / FLIGHT_TRACKER_PI_MODEL
#   --arch  / FLIGHT_TRACKER_PI_ARCH   (skips the host dpkg architecture)
#   FLIGHT_TRACKER_PI_DEB_ARCH         (armhf or arm64, still wins over --arch)
#   --sysroot DIR                      (write under DIR instead of /)
set -euo pipefail

SCRIPT_DIR=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
# shellcheck source=lib.sh
. "$SCRIPT_DIR/lib.sh"

usage() {
  cat <<'EOF'
usage: install.sh [--dry-run] [--sysroot DIR] [--binary-dir DIR]
                  [--user NAME] [--model TEXT] [--arch TEXT] [--skip-packages]

Installs the matching Pi binary under /opt/flight-tracker, a systemd service,
and a Chromium kiosk autostart entry. Re-running leaves an existing
/etc/flight-tracker.env in place.
EOF
}

BINARY_DIR=
DESKTOP_USER_FLAG=
MODEL_FLAG=
ARCH_FLAG=
SKIP_PACKAGES=0
BINARY_CHANGED=0

while [ $# -gt 0 ]; do
  case "$1" in
    --dry-run) DRY_RUN=1 ;;
    --skip-packages) SKIP_PACKAGES=1 ;;
    --sysroot)
      [ $# -ge 2 ] || die "--sysroot needs a directory"
      ROOT=$2
      shift
      ;;
    --binary-dir)
      [ $# -ge 2 ] || die "--binary-dir needs a directory"
      BINARY_DIR=$2
      shift
      ;;
    --user)
      [ $# -ge 2 ] || die "--user needs an account name"
      DESKTOP_USER_FLAG=$2
      shift
      ;;
    --model)
      [ $# -ge 2 ] || die "--model needs the device-tree model string"
      MODEL_FLAG=$2
      shift
      ;;
    --arch)
      [ $# -ge 2 ] || die "--arch needs a machine name such as armv6l or aarch64"
      ARCH_FLAG=$2
      shift
      ;;
    -h | --help)
      usage
      exit 0
      ;;
    *)
      die "unknown argument: $1"
      ;;
  esac
  shift
done

apply_sysroot

if [ -z "$BINARY_DIR" ]; then
  BINARY_DIR=$(cd "$SCRIPT_DIR/../.." && pwd)/bin
fi

detect_board() {
  local reason=""
  if [ -n "$MODEL_FLAG" ]; then
    MODEL=$MODEL_FLAG
  elif [ -n "${FLIGHT_TRACKER_PI_MODEL+x}" ]; then
    MODEL=$FLIGHT_TRACKER_PI_MODEL
  elif [ -r /proc/device-tree/model ]; then
    MODEL=$(tr -d '\000' </proc/device-tree/model)
  else
    MODEL=
  fi

  if [ -n "$ARCH_FLAG" ]; then
    ARCH=$ARCH_FLAG
    ARCH_EXPLICIT=1
  elif [ -n "${FLIGHT_TRACKER_PI_ARCH+x}" ]; then
    ARCH=$FLIGHT_TRACKER_PI_ARCH
    ARCH_EXPLICIT=1
  else
    ARCH=$(uname -m)
    ARCH_EXPLICIT=0
  fi

  # An explicit arch is how a non-Pi simulates a board. Host dpkg would say
  # amd64 and hide that choice. FLIGHT_TRACKER_PI_DEB_ARCH still applies, so
  # a 64-bit kernel with a 32-bit userland can be simulated too.
  if [ -n "${FLIGHT_TRACKER_PI_DEB_ARCH+x}" ]; then
    DEB_ARCH=$FLIGHT_TRACKER_PI_DEB_ARCH
  elif [ "$ARCH_EXPLICIT" = 1 ]; then
    DEB_ARCH=
  elif command -v dpkg >/dev/null 2>&1; then
    DEB_ARCH=$(dpkg --print-architecture)
  else
    DEB_ARCH=
  fi

  VARIANT=
  case "$MODEL" in
    *"Zero 2"* | *"zero 2"*) ;;
    *"Zero"* | *"zero"*)
      VARIANT=armv6
      reason="model is Zero or Zero W"
      ;;
  esac
  if [ -z "$VARIANT" ]; then
    case "$DEB_ARCH" in
      arm64)
        VARIANT=arm64
        reason="dpkg architecture arm64"
        ;;
      armhf)
        VARIANT=armv6
        reason="dpkg architecture armhf"
        ;;
    esac
  fi
  if [ -z "$VARIANT" ]; then
    case "$ARCH" in
      aarch64 | arm64)
        VARIANT=arm64
        reason="uname -m $ARCH"
        ;;
      armv6l | armv7l | armv6 | armv7)
        VARIANT=armv6
        reason="uname -m $ARCH"
        ;;
      *)
        die "Cannot choose a binary. model \"${MODEL:-unknown}\" arch \"${ARCH:-unknown}\" deb \"${DEB_ARCH:-unknown}\". Expected a Raspberry Pi Zero, Zero W, or Zero 2 W. Override with --model and --arch."
        ;;
    esac
  fi
  info "board: model \"${MODEL:-unknown}\" arch \"${ARCH:-unknown}\" deb \"${DEB_ARCH:-unknown}\" -> $VARIANT ($reason)"
}

resolve_desktop_user() {
  local passwd
  if [ -n "$DESKTOP_USER_FLAG" ]; then
    DESKTOP_USER=$DESKTOP_USER_FLAG
  elif [ -n "${SUDO_USER:-}" ] && [ "$SUDO_USER" != root ]; then
    DESKTOP_USER=$SUDO_USER
  else
    passwd=$(root_path /etc/passwd)
    if [ -f "$passwd" ]; then
      DESKTOP_USER=$(awk -F: '$3 == 1000 { print $1; exit }' "$passwd")
    fi
  fi
  case "${DESKTOP_USER:-}" in
    "" | *[!A-Za-z0-9._-]*)
      die "could not choose the desktop user. Re-run with --user NAME (the account that logs in to the desktop)."
      ;;
  esac
}

create_service_user() {
  local passwd group shadow uid gid
  if user_exists; then
    noop "user flight-tracker already exists"
    return 0
  fi
  say "create system user flight-tracker"
  if [ "$ROOT" = / ]; then
    say "useradd --system --user-group --home-dir /opt/flight-tracker --shell /usr/sbin/nologin --no-create-home flight-tracker"
  fi
  if [ "$DRY_RUN" = 1 ]; then
    USER_CREATED=1
    return 0
  fi
  if [ "$ROOT" = / ]; then
    useradd --system --user-group --home-dir /opt/flight-tracker --shell /usr/sbin/nologin --no-create-home flight-tracker
    USER_CREATED=1
    return 0
  fi
  mkdir -p "$(root_path /etc)"
  passwd=$(root_path /etc/passwd)
  group=$(root_path /etc/group)
  shadow=$(root_path /etc/shadow)
  [ -f "$passwd" ] || printf '%s\n' 'root:x:0:0:root:/root:/bin/bash' >"$passwd"
  [ -f "$group" ] || printf '%s\n' 'root:x:0:' >"$group"
  [ -f "$shadow" ] || printf '%s\n' 'root:*:19000:0:99999:7:::' >"$shadow"
  uid=980
  while grep -q ":${uid}:" "$passwd"; do
    uid=$((uid + 1))
  done
  gid=$uid
  printf '%s\n' "flight-tracker:x:${uid}:${gid}:flight tracker service:/opt/flight-tracker:/usr/sbin/nologin" >>"$passwd"
  printf '%s\n' "flight-tracker:x:${gid}:" >>"$group"
  printf '%s\n' 'flight-tracker:!:19000:0:99999:7:::' >>"$shadow"
  USER_CREATED=1
}

install_binary() {
  local src dest just_cmd
  case "$VARIANT" in
    armv6)
      src=$BINARY_DIR/flight-tracker-linux-armv6
      just_cmd="just build-pi"
      ;;
    arm64)
      src=$BINARY_DIR/flight-tracker-linux-arm64
      just_cmd="just build-pi2"
      ;;
    *)
      die "internal: unknown variant $VARIANT"
      ;;
  esac
  if [ ! -f "$src" ]; then
    die "No ${VARIANT} binary for this Raspberry Pi (model \"${MODEL:-unknown}\", arch \"${ARCH:-unknown}\", deb \"${DEB_ARCH:-unknown}\"). Looked for ${src}. Build it with: ${just_cmd}"
  fi
  dest=$(root_path /opt/flight-tracker/flight-tracker)
  if [ -f "$dest" ] && cmp -s "$src" "$dest"; then
    local current
    current=$(stat -c '%a' "$dest")
    if [ "$current" = "755" ]; then
      noop "$dest"
      BINARY_CHANGED=0
      return 0
    fi
  fi
  say "install $dest from $src"
  BINARY_CHANGED=1
  if [ "$DRY_RUN" = 1 ]; then
    return 0
  fi
  mkdir -p "$(dirname "$dest")"
  install -m 755 "$src" "$dest"
}

install_env_files() {
  local env_file kiosk_file
  env_file=$(root_path /etc/flight-tracker.env)
  kiosk_file=$(root_path /etc/flight-tracker-kiosk.env)
  if copy_if_absent "$SCRIPT_DIR/flight-tracker.env.example" "$env_file" 640; then
    ENV_CREATED=1
    if [ "$DRY_RUN" != 1 ] && [ "$ROOT" = / ]; then
      chown root:flight-tracker "$env_file"
    fi
  fi
  if copy_if_absent "$SCRIPT_DIR/flight-tracker-kiosk.env.example" "$kiosk_file" 644; then
    KIOSK_ENV_CREATED=1
  fi
}

install_cursor_theme() {
  local theme dest tmp name
  theme=$(root_path /usr/share/icons/flight-tracker-blank)
  dest=$theme/cursors/left_ptr
  tmp=$(mktemp)
  base64 -d "$SCRIPT_DIR/flight-tracker-blank.b64" >"$tmp"
  if [ -f "$dest" ] && cmp -s "$tmp" "$dest" && [ -f "$theme/index.theme" ]; then
    rm -f "$tmp"
    noop "blank cursor theme already installed"
    return 0
  fi
  say "install blank cursor theme $theme"
  if [ "$DRY_RUN" = 1 ]; then
    rm -f "$tmp"
    return 0
  fi
  mkdir -p "$theme/cursors"
  install -m 644 "$tmp" "$dest"
  rm -f "$tmp"
  install -m 644 "$SCRIPT_DIR/cursor-index.theme" "$theme/index.theme"
  for name in arrow default xterm text hand hand1 hand2 pointer watch wait progress crosshair move \
    n-resize s-resize e-resize w-resize ne-resize nw-resize se-resize sw-resize \
    col-resize row-resize grabbing grab not-allowed help copy alias no-drop vertical-text context-menu; do
    ln -sfn left_ptr "$theme/cursors/$name"
  done
}

install_labwc_cursor() {
  local system_env dropin home home_path user_env
  system_env=$(root_path /etc/xdg/labwc/environment)
  if [ -f "$system_env" ]; then
    # Pi OS sets XCURSOR_THEME=PiXtrix here. labwc reads this file and
    # overwrites the session environment, so /etc/environment is not enough.
    set_cursor_in_file "$system_env"
  else
    dropin=$(root_path /etc/xdg/labwc/environment.d/flight-tracker-kiosk.env)
    install_file "$SCRIPT_DIR/labwc-kiosk.env" "$dropin" 644
  fi
  home=$(desktop_home || true)
  if [ -z "$home" ]; then
    noop "no home directory for ${DESKTOP_USER}; skipped per-user labwc environment"
    return 0
  fi
  home_path=$(root_path "$home")
  user_env=$home_path/.config/labwc/environment
  if [ -f "$user_env" ]; then
    # A user environment file replaces the system one for labwc.
    set_cursor_in_file "$user_env"
  else
    noop "no per-user labwc environment at $user_env"
  fi
}

configure_user_autostart() {
  local home home_path labwc wayfire block
  home=$(desktop_home || true)
  if [ -z "$home" ]; then
    noop "no home directory for ${DESKTOP_USER}; skipped per-user autostart"
    return 0
  fi
  home_path=$(root_path "$home")
  if [ ! -d "$home_path" ]; then
    noop "no home directory $home_path; skipped per-user autostart"
    return 0
  fi
  labwc=$home_path/.config/labwc/autostart
  if [ -f "$labwc" ]; then
    if grep -q 'flight-tracker-kiosk' "$labwc"; then
      noop "kiosk already referenced in $labwc"
    elif grep -q 'lxsession-xdg-autostart' "$labwc"; then
      # Creating this file replaces /etc/xdg/labwc/autostart. When it still
      # runs lxsession-xdg-autostart, the XDG desktop entry is enough.
      noop "labwc autostart runs XDG autostart ($labwc)"
    else
      say "append kiosk command to $labwc"
      if [ "$DRY_RUN" != 1 ]; then
        cat >>"$labwc" <<'EOF'

# flight-tracker-kiosk:begin
/usr/local/bin/flight-tracker-kiosk &
# flight-tracker-kiosk:end
EOF
      fi
    fi
  else
    noop "no per-user labwc autostart at $labwc"
  fi

  wayfire=$home_path/.config/wayfire.ini
  if [ ! -f "$wayfire" ]; then
    noop "no per-user wayfire.ini at $wayfire"
    return 0
  fi
  if grep -q 'flight-tracker-kiosk' "$wayfire"; then
    noop "kiosk already referenced in $wayfire"
    return 0
  fi
  say "add kiosk autostart to $wayfire"
  if [ "$DRY_RUN" = 1 ]; then
    return 0
  fi
  block=$(
    cat <<'EOF'
# flight-tracker-kiosk:begin
flight-tracker-kiosk = /usr/local/bin/flight-tracker-kiosk
# flight-tracker-kiosk:end
EOF
  )
  if grep -q '^\[autostart\]' "$wayfire"; then
    local tmp
    tmp=$(mktemp)
    awk -v block="$block" '
      { print }
      /^\[autostart\]$/ && !done { print block; done = 1 }
    ' "$wayfire" >"$tmp"
    mv "$tmp" "$wayfire"
  else
    printf '\n%s\n%s\n' '# flight-tracker-kiosk:begin' '[autostart]' >>"$wayfire"
    printf '%s\n%s\n' 'flight-tracker-kiosk = /usr/local/bin/flight-tracker-kiosk' '# flight-tracker-kiosk:end' >>"$wayfire"
  fi
}

install_packages() {
  local missing=() pkg
  if [ "$SKIP_PACKAGES" = 1 ]; then
    info "package install skipped (--skip-packages): chromium unclutter"
    return 0
  fi
  if [ "$ROOT" != / ]; then
    info "package install skipped under --sysroot: chromium unclutter"
    return 0
  fi
  for pkg in chromium unclutter; do
    if dpkg -s "$pkg" >/dev/null 2>&1; then
      noop "package $pkg already installed"
    else
      missing+=("$pkg")
    fi
  done
  if [ "${#missing[@]}" -eq 0 ]; then
    return 0
  fi
  say "apt-get update"
  say "apt-get install -y ${missing[*]}"
  if [ "$DRY_RUN" = 1 ]; then
    return 0
  fi
  export DEBIAN_FRONTEND=noninteractive
  apt-get update
  apt-get install -y "${missing[@]}"
}

apply_blanking_fallback() {
  local dest issue
  dest=$(root_path /etc/X11/xorg.conf.d/10-blanking.conf)
  if [ -f "$dest" ] && cmp -s "$SCRIPT_DIR/10-blanking.conf" "$dest"; then
    noop "screen blanking already disabled (X11 blanking file)"
  else
    say "install $dest"
    if [ "$DRY_RUN" != 1 ]; then
      mkdir -p "$(dirname "$dest")"
      install -m 644 "$SCRIPT_DIR/10-blanking.conf" "$dest"
      BLANKING_FALLBACK=1
    fi
  fi
  # raspi-config writes ESC[9;0 into /etc/issue to disable console blanking.
  # Console blanking off is the CSI sequence ESC [ 9 ; 0 ] (man console_codes).
  # grep -F: the brackets are literal bytes, not a character class.
  issue=$(root_path /etc/issue)
  if [ -f "$issue" ] && grep -F -q $'\033[9;0]' "$issue"; then
    noop "console blanking already disabled in $issue"
    return 0
  fi
  say "append console blanking escape to $issue"
  if [ "$DRY_RUN" = 1 ]; then
    return 0
  fi
  mkdir -p "$(dirname "$issue")"
  touch "$issue"
  printf '\033[9;0]' >>"$issue"
  ISSUE_ESCAPE_ADDED=1
}

boot_code() {
  local cli=$1 auto=$2
  if [ "$cli" = 1 ] && [ "$auto" = 0 ]; then
    printf 'B4'
  elif [ "$cli" = 1 ]; then
    printf 'B3'
  elif [ "$auto" = 0 ]; then
    printf 'B2'
  else
    printf 'B1'
  fi
}

configure_desktop() {
  local current cli auto lightdm user_ok
  if [ "$ROOT" != / ]; then
    info "raspi-config skipped under --sysroot"
    apply_blanking_fallback
    info "desktop autologin unchanged (raspi-config is not installed under --sysroot; on the Pi: raspi-config nonint do_boot_behaviour B4)"
    return 0
  fi
  if ! command -v raspi-config >/dev/null 2>&1; then
    info "raspi-config is not installed; skipped: raspi-config nonint do_blanking 1"
    apply_blanking_fallback
    info "desktop autologin unchanged (raspi-config is not installed; on the Pi: raspi-config nonint do_boot_behaviour B4)"
    return 0
  fi

  # raspi-config nonint do_blanking: 0 enables blanking, 1 disables it.
  # get_blanking prints 1 when blanking is already disabled.
  current=$(raspi-config nonint get_blanking 2>/dev/null || true)
  if [ "$current" = 1 ]; then
    noop "screen blanking already disabled"
  else
    say "disable screen blanking (raspi-config nonint do_blanking 1)"
    if [ "$DRY_RUN" != 1 ]; then
      raspi-config nonint do_blanking 1
      BLANKING_CHANGED=1
    fi
  fi

  cli=$(raspi-config nonint get_boot_cli 2>/dev/null || true)
  auto=$(raspi-config nonint get_autologin 2>/dev/null || true)
  lightdm=/etc/lightdm/lightdm.conf
  user_ok=1
  if [ -f "$lightdm" ] && ! grep -q "^autologin-user=${DESKTOP_USER}$" "$lightdm"; then
    user_ok=0
  fi
  if [ "$cli" = 1 ] && [ "$auto" = 0 ] && [ "$user_ok" = 1 ]; then
    noop "desktop autologin already set for $DESKTOP_USER"
    return 0
  fi
  if [ "${BOOT_CHANGED:-0}" != 1 ]; then
    BOOT_RESTORE=$(boot_code "$cli" "$auto")
  fi
  say "desktop autologin for $DESKTOP_USER (raspi-config nonint do_boot_behaviour B4)"
  if [ "$DRY_RUN" != 1 ]; then
    # raspi-config reads the desktop account from SUDO_USER at startup.
    env SUDO_USER="$DESKTOP_USER" raspi-config nonint do_boot_behaviour B4
    BOOT_CHANGED=1
  fi
}

enable_service() {
  local wants target
  wants=$(root_path /etc/systemd/system/multi-user.target.wants/flight-tracker.service)
  if [ -L "$wants" ]; then
    target=$(readlink "$wants")
    case "$target" in
      *flight-tracker.service)
        if [ "$BINARY_CHANGED" = 1 ] && [ "$ROOT" = / ] && systemd_booted; then
          say "restart flight-tracker.service"
          if [ "$DRY_RUN" != 1 ]; then
            systemctl daemon-reload
            systemctl restart flight-tracker.service
          fi
        else
          noop "flight-tracker.service already enabled"
        fi
        return 0
        ;;
    esac
  fi
  say "enable flight-tracker.service"
  if [ "$DRY_RUN" = 1 ]; then
    if [ "$ROOT" = / ] && systemd_booted; then
      say "systemctl daemon-reload"
      say "systemctl enable flight-tracker.service"
      say "systemctl restart flight-tracker.service"
    else
      say "link $wants -> /etc/systemd/system/flight-tracker.service"
    fi
    return 0
  fi
  if [ "$ROOT" = / ] && systemd_booted && command -v systemctl >/dev/null 2>&1; then
    systemctl daemon-reload
    systemctl enable flight-tracker.service
    systemctl restart flight-tracker.service
    return 0
  fi
  mkdir -p "$(dirname "$wants")"
  if [ "$ROOT" != / ] && command -v systemctl >/dev/null 2>&1; then
    if systemctl enable --root="$ROOT" flight-tracker.service >/dev/null 2>&1; then
      info "enabled with systemctl --root"
      return 0
    fi
    info "systemctl --root failed; linking the unit directly"
  fi
  if [ -L "$wants" ]; then
    noop "flight-tracker.service already enabled"
    return 0
  fi
  ln -s /etc/systemd/system/flight-tracker.service "$wants"
  if [ "$ROOT" = / ]; then
    info "systemd is not running; flight-tracker.service will start on boot"
  fi
}

detect_board
resolve_desktop_user

src_check=$BINARY_DIR/flight-tracker-linux-$VARIANT
if [ ! -f "$src_check" ]; then
  case "$VARIANT" in
    armv6) just_hint="just build-pi" ;;
    arm64) just_hint="just build-pi2" ;;
  esac
  die "No ${VARIANT} binary for this Raspberry Pi (model \"${MODEL:-unknown}\", arch \"${ARCH:-unknown}\", deb \"${DEB_ARCH:-unknown}\"). Looked for ${src_check}. Build it with: ${just_hint}"
fi

require_root
if [ "$ROOT" = / ] && [ "$DRY_RUN" != 1 ]; then
  if ! id "$DESKTOP_USER" >/dev/null 2>&1; then
    die "desktop user ${DESKTOP_USER} does not exist. Pass --user with the account that logs in to the desktop."
  fi
fi

load_state
# A flag or SUDO_USER on this run wins over the saved name.
if [ -n "$DESKTOP_USER_FLAG" ] || { [ -n "${SUDO_USER:-}" ] && [ "$SUDO_USER" != root ]; }; then
  :
else
  if [ -n "$SAVED_DESKTOP_USER" ]; then
    DESKTOP_USER=$SAVED_DESKTOP_USER
  fi
fi

create_service_user
install_binary
install_env_files
install_file "$SCRIPT_DIR/kiosk.sh" "$(root_path /usr/local/bin/flight-tracker-kiosk)" 755
install_file "$SCRIPT_DIR/flight-tracker.service" "$(root_path /etc/systemd/system/flight-tracker.service)" 644
install_file "$SCRIPT_DIR/flight-tracker-kiosk.desktop" "$(root_path /etc/xdg/autostart/flight-tracker-kiosk.desktop)" 644
install_cursor_theme
ensure_env_cursor
install_labwc_cursor
configure_user_autostart
install_packages
configure_desktop
enable_service
save_state
info "install complete"
