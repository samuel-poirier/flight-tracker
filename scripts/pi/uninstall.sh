#!/usr/bin/env bash
# Remove the flight tracker service, kiosk, and files created by install.sh.
# --dry-run prints every action and changes nothing.
# An /etc/flight-tracker.env that this installer created is deleted, including
# a calendar URL stored in it. A file that was already there is left in place.
set -euo pipefail

SCRIPT_DIR=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
# shellcheck source=lib.sh
. "$SCRIPT_DIR/lib.sh"

usage() {
  cat <<'EOF'
usage: uninstall.sh [--dry-run] [--sysroot DIR]

Rolls back scripts/pi/install.sh: the systemd unit, the kiosk autostart,
the blank cursor, the service user, and env files this installer created.
EOF
}

while [ $# -gt 0 ]; do
  case "$1" in
    --dry-run) DRY_RUN=1 ;;
    --sysroot)
      [ $# -ge 2 ] || die "--sysroot needs a directory"
      ROOT=$2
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
require_root
load_state
DESKTOP_USER=${SAVED_DESKTOP_USER:-}

stop_service() {
  local wants
  wants=$(root_path /etc/systemd/system/multi-user.target.wants/flight-tracker.service)
  if [ "$ROOT" = / ] && systemd_booted && command -v systemctl >/dev/null 2>&1; then
    if systemctl is-enabled flight-tracker.service >/dev/null 2>&1 \
      || systemctl is-active flight-tracker.service >/dev/null 2>&1; then
      say "systemctl disable --now flight-tracker.service"
      if [ "$DRY_RUN" != 1 ]; then
        systemctl disable --now flight-tracker.service || true
      fi
    else
      noop "flight-tracker.service already disabled"
    fi
  fi
  remove_path "$wants"
  remove_path "$(root_path /etc/systemd/system/flight-tracker.service)"
  if [ "$ROOT" = / ] && systemd_booted && [ "$DRY_RUN" != 1 ] && command -v systemctl >/dev/null 2>&1; then
    systemctl daemon-reload || true
  fi
}

restore_raspi() {
  local target
  if [ "$ROOT" != / ] || ! command -v raspi-config >/dev/null 2>&1; then
    info "raspi-config restore skipped"
    return 0
  fi
  if [ "$BOOT_CHANGED" = 1 ]; then
    target=${BOOT_RESTORE:-B1}
    say "restore boot (raspi-config nonint do_boot_behaviour $target)"
    if [ "$DRY_RUN" != 1 ]; then
      if [ -n "$DESKTOP_USER" ]; then
        env SUDO_USER="$DESKTOP_USER" raspi-config nonint do_boot_behaviour "$target"
      else
        raspi-config nonint do_boot_behaviour "$target"
      fi
    fi
  else
    noop "boot behaviour was not changed by the installer"
  fi
  if [ "$BLANKING_CHANGED" = 1 ]; then
    # 0 is raspi-config's non-interactive "yes" to enabling screen blanking.
    say "restore screen blanking (raspi-config nonint do_blanking 0)"
    if [ "$DRY_RUN" != 1 ]; then
      raspi-config nonint do_blanking 0
    fi
  else
    noop "screen blanking was not changed through raspi-config"
  fi
}

restore_blanking_fallback() {
  local issue
  if [ "$BLANKING_FALLBACK" = 1 ]; then
    remove_path "$(root_path /etc/X11/xorg.conf.d/10-blanking.conf)"
  else
    noop "X11 blanking file was not installed by this installer"
  fi
  if [ "$ISSUE_ESCAPE_ADDED" != 1 ]; then
    noop "console blanking escape was not added by this installer"
    return 0
  fi
  issue=$(root_path /etc/issue)
  if [ ! -f "$issue" ]; then
    noop "already absent $issue"
    return 0
  fi
  say "remove console blanking escape from $issue"
  if [ "$DRY_RUN" = 1 ]; then
    return 0
  fi
  sed -i 's/\x1b\[9;0\]//g' "$issue"
}

restore_session_files() {
  local home home_path
  restore_cursor_in_file "$(root_path /etc/environment)"
  restore_cursor_in_file "$(root_path /etc/xdg/labwc/environment)"
  remove_path "$(root_path /etc/xdg/labwc/environment.d/flight-tracker-kiosk.env)"
  if [ -z "${DESKTOP_USER:-}" ]; then
    noop "no desktop user recorded; skipped per-user session files"
    return 0
  fi
  home=$(desktop_home || true)
  if [ -z "$home" ]; then
    noop "no home directory for ${DESKTOP_USER}; skipped per-user session files"
    return 0
  fi
  home_path=$(root_path "$home")
  restore_cursor_in_file "$home_path/.config/labwc/environment"
  strip_marker_block "$home_path/.config/labwc/autostart"
  strip_marker_block "$home_path/.config/wayfire.ini"
}

remove_env_files() {
  local env_file kiosk_file
  env_file=$(root_path /etc/flight-tracker.env)
  kiosk_file=$(root_path /etc/flight-tracker-kiosk.env)
  if [ "$ENV_CREATED" = 1 ] || { [ ! -f "$(state_file)" ] && [ -f "$env_file" ] && grep -q 'flight-tracker-kiosk:managed' "$env_file"; }; then
    remove_path "$env_file"
  elif [ -f "$env_file" ]; then
    noop "$env_file was not created by this installer"
  else
    noop "already absent $env_file"
  fi
  if [ "$KIOSK_ENV_CREATED" = 1 ] || { [ ! -f "$(state_file)" ] && [ -f "$kiosk_file" ] && grep -q 'flight-tracker-kiosk:managed' "$kiosk_file"; }; then
    remove_path "$kiosk_file"
  elif [ -f "$kiosk_file" ]; then
    noop "$kiosk_file was not created by this installer"
  else
    noop "already absent $kiosk_file"
  fi
}

remove_service_user() {
  local passwd group shadow tmp
  if [ "$USER_CREATED" != 1 ]; then
    noop "user flight-tracker was not created by this installer"
    return 0
  fi
  if ! user_exists; then
    noop "user flight-tracker already absent"
    return 0
  fi
  say "remove user flight-tracker"
  if [ "$DRY_RUN" = 1 ]; then
    return 0
  fi
  if [ "$ROOT" = / ]; then
    userdel flight-tracker || true
    # userdel already drops a private group when it is unused.
    if getent group flight-tracker >/dev/null 2>&1; then
      groupdel flight-tracker || true
    fi
    return 0
  fi
  passwd=$(root_path /etc/passwd)
  group=$(root_path /etc/group)
  shadow=$(root_path /etc/shadow)
  for tmp in "$passwd" "$group" "$shadow"; do
    [ -f "$tmp" ] || continue
    grep -v '^flight-tracker:' "$tmp" >"$tmp.new" || true
    mv "$tmp.new" "$tmp"
  done
}

stop_service
restore_raspi
restore_blanking_fallback
restore_session_files
remove_env_files
remove_path "$(root_path /opt/flight-tracker/flight-tracker)"
opt_dir=$(root_path /opt/flight-tracker)
if [ -d "$opt_dir" ]; then
  say "remove empty $opt_dir"
  if [ "$DRY_RUN" != 1 ]; then
    rmdir "$opt_dir" 2>/dev/null || true
  fi
fi
remove_path "$(root_path /usr/local/bin/flight-tracker-kiosk)"
remove_path "$(root_path /etc/xdg/autostart/flight-tracker-kiosk.desktop)"
remove_path "$(root_path /usr/share/icons/flight-tracker-blank)"
remove_path "$(root_path /etc/flight-tracker-kiosk.disabled)"
remove_service_user
remove_path "$(state_file)"
if [ "$DRY_RUN" != 1 ]; then
  rmdir "$(root_path /var/lib/flight-tracker)" 2>/dev/null || true
fi
info "uninstall complete"
