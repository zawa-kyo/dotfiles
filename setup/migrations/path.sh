#!/usr/bin/env bash

# Return success when the path resolves inside the directory.
is_within_dir() {
  local candidate="$1"
  local dir="$2"
  local parent name dir_real

  # Keep path bytes intact: remove only the output delimiter and marker.
  parent="$(dirname "$candidate" && printf .)" || return 1
  parent="$(cd -P "${parent%$'\n.'}" 2>/dev/null && printf '%s.' "$PWD")" || return 1
  name="$(basename "$candidate" && printf .)" || return 1
  dir_real="$(cd -P "$dir" 2>/dev/null && printf '%s.' "$PWD")" || return 1
  is_lexically_within_dir "${parent%.}/${name%$'\n.'}" "${dir_real%.}"
}

# Return success when the absolute path is lexically inside the directory.
is_lexically_within_dir() {
  local candidate="${1%/}"
  local dir="${2%/}"

  case "$candidate" in
  "$dir" | "$dir"/*) return 0 ;;
  *) return 1 ;;
  esac
}

# Return success when the symlink target is inside the directory.
symlink_points_within_dir() {
  local candidate="$1"
  local dir="$2"
  local target

  [ -L "$candidate" ] || return 1
  target="$(readlink -n "$candidate" && printf .)" || return 1
  target="${target%.}"
  case "$target" in
  /*)
    case "$target" in
    */../* | */./*) is_within_dir "$target" "$dir" ;;
    *) is_lexically_within_dir "$target" "$dir" ;;
    esac
    return
    ;;
  *) target="${candidate%/*}/$target" ;;
  esac
  is_within_dir "$target" "$dir"
}
