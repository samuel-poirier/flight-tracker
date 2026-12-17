#!/usr/bin/env bash
# Shared helpers for scripts/pi/install.sh and scripts/pi/uninstall.sh.
if [ "${BASH_SOURCE[0]}" = "$0" ]; then
  printf 'source this file from install.sh or uninstall.sh\n' >&2
  exit 1
fi

DRY_RUN=${DRY_RUN:-0}
ROOT=${ROOT:-/}

say() {
  if [ "$DRY_RUN" = 1 ]; then
    printf 'dry-run: %s\n' "$*"
  else
    printf '%s\n' "$*"
  fi
}

info() {
  printf 'info: %s\n' "$*"
}

noop() {
  printf 'unchanged: %s\n' "$*"
}

die() {
  printf 'error: %s\n' "$*" >&2
  exit 1
}

root_path() {
  local rel=$1
  case "$rel" in
    /*) ;;
    *) die "internal path must be absolute: $rel" ;;
  esac
  if [ "$ROOT" = / ]; then
    printf '%s' "$rel"
  else
    printf '%s%s' "$ROOT" "$rel"
  fi
}

apply_sysroot() {
  if [ "$ROOT" = / ]; then
    return 0
  fi
  case "$ROOT" in
    /*) ;;
    *) ROOT="$PWD/$ROOT" ;;
  esac
  ROOT=${ROOT%/}
  if [ -z "$ROOT" ]; then
    die "--sysroot must not be empty"
  fi
}

require_root() {
  if [ "$DRY_RUN" = 1 ] || [ "$ROOT" != / ]; then
    return 0
  fi
  if [ "$(id -u)" -ne 0 ]; then
    die "run as root on the Pi: sudo bash scripts/pi/install.sh"
  fi
}

systemd_booted() {
  [ -d /run/systemd/system ]
}

state_file() {
  root_path /var/lib/flight-tracker/installer.state
}

state_get() {
  local key=$1 file line
  file=$(state_file)
  [ -f "$file" ] || return 0
  line=$(awk -F= -v k="$key" '$1 == k { print substr($0, length(k) + 2); exit }' "$file")
  printf '%s' "$line"
}

load_state() {
  USER_CREATED=$(state_get user_created)
  USER_CREATED=${USER_CREATED:-0}
  ENV_CREATED=$(state_get env_created)
  ENV_CREATED=${ENV_CREATED:-0}
  KIOSK_ENV_CREATED=$(state_get kiosk_env_created)
  KIOSK_ENV_CREATED=${KIOSK_ENV_CREATED:-0}
  BLANKING_FALLBACK=$(state_get blanking_fallback)
  BLANKING_FALLBACK=${BLANKING_FALLBACK:-0}
  BLANKING_CHANGED=$(state_get blanking_changed)
  BLANKING_CHANGED=${BLANKING_CHANGED:-0}
  BOOT_CHANGED=$(state_get boot_changed)
  BOOT_CHANGED=${BOOT_CHANGED:-0}
  BOOT_RESTORE=$(state_get boot_restore)
  BOOT_RESTORE=${BOOT_RESTORE:-}
  ISSUE_ESCAPE_ADDED=$(state_get issue_escape_added)
  ISSUE_ESCAPE_ADDED=${ISSUE_ESCAPE_ADDED:-0}
  SAVED_DESKTOP_USER=$(state_get desktop_user)
  SAVED_DESKTOP_USER=${SAVED_DESKTOP_USER:-}
}

save_state() {
  local file content
  file=$(state_file)
  content=$(
    printf '%s\n' \
      "user_created=${USER_CREATED:-0}" \
      "env_created=${ENV_CREATED:-0}" \
      "kiosk_env_created=${KIOSK_ENV_CREATED:-0}" \
      "blanking_fallback=${BLANKING_FALLBACK:-0}" \
      "blanking_changed=${BLANKING_CHANGED:-0}" \
      "boot_changed=${BOOT_CHANGED:-0}" \
      "boot_restore=${BOOT_RESTORE:-}" \
      "issue_escape_added=${ISSUE_ESCAPE_ADDED:-0}" \
      "desktop_user=${DESKTOP_USER:-}"
  )
  if [ -f "$file" ] && [ "$(cat "$file")" = "$content" ]; then
    noop "$file"
    return 0
  fi
  say "write $file"
  if [ "$DRY_RUN" = 1 ]; then
    return 0
  fi
  mkdir -p "$(dirname "$file")"
  printf '%s\n' "$content" >"$file"
  chmod 644 "$file"
}

install_file() {
  local src=$1 dest=$2 mode=$3 current
  if [ -f "$dest" ] && cmp -s "$src" "$dest"; then
    current=$(stat -c '%a' "$dest")
    if [ "$current" = "$mode" ]; then
      noop "$dest"
      return 0
    fi
  fi
  say "install $dest"
  if [ "$DRY_RUN" = 1 ]; then
    return 0
  fi
  mkdir -p "$(dirname "$dest")"
  install -m "$mode" "$src" "$dest"
}

copy_if_absent() {
  local src=$1 dest=$2 mode=$3
  if [ -e "$dest" ]; then
    noop "$dest already exists, not overwritten"
    return 1
  fi
  say "write $dest"
  if [ "$DRY_RUN" = 1 ]; then
    return 0
  fi
  mkdir -p "$(dirname "$dest")"
  install -m "$mode" "$src" "$dest"
  return 0
}

remove_path() {
  local path=$1
  if [ ! -e "$path" ] && [ ! -L "$path" ]; then
    noop "already absent $path"
    return 0
  fi
  say "remove $path"
  if [ "$DRY_RUN" = 1 ]; then
    return 0
  fi
  if [ -d "$path" ] && [ ! -L "$path" ]; then
    rm -rf "$path"
  else
    rm -f "$path"
  fi
}

strip_marker_block() {
  local file=$1 tmp
  [ -f "$file" ] || return 0
  if ! grep -q '# flight-tracker-kiosk:begin' "$file"; then
    return 0
  fi
  say "remove kiosk block from $file"
  if [ "$DRY_RUN" = 1 ]; then
    return 0
  fi
  tmp=$(mktemp)
  awk '
    $0 == "# flight-tracker-kiosk:begin" { skip = 1; next }
    $0 == "# flight-tracker-kiosk:end" { skip = 0; next }
    skip != 1 { print }
  ' "$file" >"$tmp"
  mv "$tmp" "$file"
}

user_exists() {
  local passwd
  if [ "$ROOT" = / ]; then
    id flight-tracker >/dev/null 2>&1
    return
  fi
  passwd=$(root_path /etc/passwd)
  [ -f "$passwd" ] && grep -q '^flight-tracker:' "$passwd"
}

desktop_home() {
  local home="" passwd
  if [ -z "${DESKTOP_USER:-}" ]; then
    printf ''
    return 0
  fi
  if [ "$ROOT" = / ]; then
    home=$(getent passwd "$DESKTOP_USER" | awk -F: '{ print $6; exit }')
  else
    passwd=$(root_path /etc/passwd)
    if [ -f "$passwd" ]; then
      home=$(awk -F: -v u="$DESKTOP_USER" '$1 == u { print $6; exit }' "$passwd")
    fi
  fi
  printf '%s' "$home"
}

# Comment the previous cursor lines once, then set the blank theme.
# A was-line with an empty value means the key was not in the file.
set_cursor_in_file() {
  local file=$1
  if [ ! -f "$file" ]; then
    return 1
  fi
  if grep -q '^XCURSOR_THEME=flight-tracker-blank$' "$file" \
    && grep -q '^XCURSOR_SIZE=24$' "$file" \
    && grep -q '^# flight-tracker-kiosk:was XCURSOR_THEME=' "$file" \
    && grep -q '^# flight-tracker-kiosk:was XCURSOR_SIZE=' "$file"; then
    noop "blank cursor already set in $file"
    return 0
  fi
  say "set blank cursor theme in $file"
  if [ "$DRY_RUN" = 1 ]; then
    return 0
  fi
  if ! grep -q '^# flight-tracker-kiosk:was XCURSOR_THEME=' "$file"; then
    if grep -q '^XCURSOR_THEME=' "$file"; then
      sed -i 's/^XCURSOR_THEME=/# flight-tracker-kiosk:was &/' "$file"
    else
      printf '%s\n' '# flight-tracker-kiosk:was XCURSOR_THEME=' >>"$file"
    fi
  fi
  if ! grep -q '^# flight-tracker-kiosk:was XCURSOR_SIZE=' "$file"; then
    if grep -q '^XCURSOR_SIZE=' "$file"; then
      sed -i 's/^XCURSOR_SIZE=/# flight-tracker-kiosk:was &/' "$file"
    else
      printf '%s\n' '# flight-tracker-kiosk:was XCURSOR_SIZE=' >>"$file"
    fi
  fi
  sed -i '/^XCURSOR_THEME=/d; /^XCURSOR_SIZE=/d' "$file"
  printf '%s\n' 'XCURSOR_THEME=flight-tracker-blank' 'XCURSOR_SIZE=24' >>"$file"
}

restore_cursor_in_file() {
  local file=$1 tmp
  [ -f "$file" ] || return 0
  if ! grep -q '^# flight-tracker-kiosk:was XCURSOR_THEME=' "$file"; then
    return 0
  fi
  say "restore cursor theme in $file"
  if [ "$DRY_RUN" = 1 ]; then
    return 0
  fi
  sed -i '/^XCURSOR_THEME=flight-tracker-blank$/d; /^XCURSOR_SIZE=24$/d' "$file"
  tmp=$(mktemp)
  awk '
    /^# flight-tracker-kiosk:was XCURSOR_THEME=$/ { next }
    /^# flight-tracker-kiosk:was XCURSOR_SIZE=$/ { next }
    /^# flight-tracker-kiosk:was / { sub(/^# flight-tracker-kiosk:was /, ""); print; next }
    { print }
  ' "$file" >"$tmp"
  mv "$tmp" "$file"
  if [ ! -s "$file" ]; then
    rm -f "$file"
  fi
}

ensure_env_cursor() {
  local file
  file=$(root_path /etc/environment)
  if [ -f "$file" ]; then
    set_cursor_in_file "$file"
    return 0
  fi
  say "write $file"
  if [ "$DRY_RUN" = 1 ]; then
    return 0
  fi
  mkdir -p "$(dirname "$file")"
  printf '%s\n' \
    '# flight-tracker-kiosk:was XCURSOR_THEME=' \
    '# flight-tracker-kiosk:was XCURSOR_SIZE=' \
    'XCURSOR_THEME=flight-tracker-blank' \
    'XCURSOR_SIZE=24' >"$file"
  chmod 644 "$file"
}
