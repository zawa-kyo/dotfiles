#!/usr/bin/env bash

set -euo pipefail

# Keep the utility terminator separate from any newlines in directory names.
script_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd && printf .)"
script_dir="${script_dir%$'\n.'}"
dotfiles_dir="$(cd "$script_dir/.." && pwd && printf .)"
dotfiles_dir="${dotfiles_dir%$'\n.'}"
bun_dir="${DIR_BUN_SOURCE:-$dotfiles_dir/setup/bun}"
previous_bun_dir="${DIR_BUN_PREVIOUS_SOURCE:-$dotfiles_dir/config/tools/bun}"
legacy_bun_dir="${DIR_BUN_LEGACY_SOURCE:-$dotfiles_dir/packages/bun}"
global_dir="${DIR_BUN_GLOBAL:-$HOME/.bun/install/global}"
global_parent_dir="$(dirname "$global_dir" && printf .)"
global_parent_dir="${global_parent_dir%$'\n.'}"
global_bin_dir="${DIR_BUN_BIN:-$HOME/.bun/bin}"

source "$script_dir/../libexec/log.sh"

# Ensure the repo-managed Bun declarations exist.
ensure_bun_dir() {
  [ -d "$bun_dir" ] || fail "Bun directory not found in dotfiles: $bun_dir"
  [ -f "$bun_dir/package.json" ] || fail "Bun package manifest not found: $bun_dir/package.json"
  [ -f "$bun_dir/bun.lock" ] || fail "Bun lock file not found: $bun_dir/bun.lock"
  [ -f "$bun_dir/bunfig.toml" ] || fail "Bun config not found: $bun_dir/bunfig.toml"
}

# Replace the legacy source link with a real Bun runtime directory.
prepare_global_dir() {
  local link_target
  local modules_dir="$bun_dir/node_modules"
  local migrate_modules=false

  mkdir -p "$global_parent_dir" "$global_bin_dir"

  if [ -L "$global_dir" ]; then
    link_target="$(readlink -n "$global_dir" && printf .)"
    link_target="${link_target%.}"
    if [[ "$link_target" != /* ]]; then
      link_target="$global_parent_dir/$link_target"
    fi
    if [ ! "$global_dir" -ef "$bun_dir" ] &&
      [ "$link_target" != "$previous_bun_dir" ] &&
      [ "$link_target" != "$legacy_bun_dir" ]; then
      fail "Refusing to replace an unmanaged Bun symlink: $global_dir"
    fi

    rm "$global_dir"
    info "Removed legacy Bun directory symlink: $global_dir"
  elif [ -e "$global_dir" ]; then
    [ -d "$global_dir" ] || fail "Bun global path exists and is not a directory: $global_dir"
  fi

  if [ ! -d "$global_dir" ]; then
    mkdir -p "$global_dir"
    info "Created directory: $global_dir"
  fi

  if [ ! -e "$modules_dir" ]; then
    if [ -d "$previous_bun_dir/node_modules" ]; then
      modules_dir="$previous_bun_dir/node_modules"
    elif [ -d "$legacy_bun_dir/node_modules" ]; then
      modules_dir="$legacy_bun_dir/node_modules"
    fi
  fi

  if [ -L "$modules_dir" ] && [ "$modules_dir" -ef "$global_dir/node_modules" ]; then
    migrate_modules=false
  elif [ -d "$modules_dir" ]; then
    migrate_modules=true
  fi

  if [ "$migrate_modules" = true ]; then
    if [ -e "$global_dir/node_modules" ]; then
      fail "Refusing to replace existing Bun modules: $global_dir/node_modules"
    fi
    mv "$modules_dir" "$global_dir/node_modules"
    info "Migrated Bun modules: $global_dir/node_modules"
  fi
}

# Copy tracked declarations into the Bun runtime directory.
sync_declarations_to_runtime() {
  cp "$bun_dir/package.json" "$global_dir/package.json"
  cp "$bun_dir/bun.lock" "$global_dir/bun.lock"
  cp "$bun_dir/bunfig.toml" "$global_dir/bunfig.toml"
}

# Install dependencies from the tracked declarations.
install_dependencies() {
  bun install --cwd "$global_dir" --frozen-lockfile
  info "Bun dependencies installed successfully."
}

# Update dependencies and copy the changed declarations back to the repo.
upgrade_dependencies() {
  bun update --cwd "$global_dir" --latest
  cp "$global_dir/package.json" "$bun_dir/package.json"
  cp "$global_dir/bun.lock" "$bun_dir/bun.lock"
  info "Bun dependencies updated successfully."
}

# Compare direct targets, not the executables they may ultimately resolve to.
points_to_any() {
  local link="$1" target candidate
  shift
  [ -L "$link" ] || return 1
  # The marker keeps command substitution from stripping newlines in a filename.
  target="$(readlink -n "$link" && printf .)" || return 1
  for candidate in "$@"; do
    [ "$target" != "$candidate." ] || return 0
  done
  return 1
}

# Match only the absolute, same-name paths written by this and two former installers.
is_managed_bin_link() {
  local link="$1" managed_bin_dir="$2" repo_root="$3" name="${1##*/}"
  points_to_any "$link" "$managed_bin_dir/$name" \
    "$repo_root/config/tools/bun/node_modules/.bin/$name" \
    "$repo_root/bun/node_modules/.bin/$name"
}

sync_global_bins() {
  local managed_bin_dir repo_root source_bin target_bin existing_link
  managed_bin_dir="$(realpath "$global_dir" && printf .)"
  managed_bin_dir="${managed_bin_dir%$'\n.'}/node_modules/.bin"
  repo_root="$(cd "$dotfiles_dir" && pwd -P && printf .)"
  repo_root="${repo_root%$'\n.'}"
  [ -d "$managed_bin_dir" ] || fail "Managed Bun bin directory not found: $managed_bin_dir"

  # Check every required name before pruning or publishing any link.
  for source_bin in "$managed_bin_dir"/*; do
    [ -e "$source_bin" ] || continue
    target_bin="$global_bin_dir/${source_bin##*/}"
    if [ -e "$target_bin" ] || [ -L "$target_bin" ]; then
      is_managed_bin_link "$target_bin" "$managed_bin_dir" "$repo_root" || fail "Unmanaged Bun bin collision: $target_bin"
    fi
  done

  # Keep correct links as-is, even on a second install. Prune only our own links.
  for existing_link in "$global_bin_dir"/*; do
    is_managed_bin_link "$existing_link" "$managed_bin_dir" "$repo_root" || continue
    source_bin="$managed_bin_dir/${existing_link##*/}"
    if [ -e "$source_bin" ] && points_to_any "$existing_link" "$source_bin"; then
      continue
    fi
    rm "$existing_link"
  done

  for source_bin in "$managed_bin_dir"/*; do
    [ -e "$source_bin" ] || continue
    target_bin="$global_bin_dir/${source_bin##*/}"
    [ -L "$target_bin" ] || ln -s "$source_bin" "$target_bin"
  done

  info "Bun global binaries linked successfully."
}

# Run the requested Bun global setup flow.
main() {
  local mode="${1:-install}"

  ensure_bun_dir
  prepare_global_dir
  sync_declarations_to_runtime

  case "$mode" in
  install) install_dependencies ;;
  upgrade) upgrade_dependencies ;;
  *) fail "Unknown Bun setup mode: $mode" ;;
  esac

  sync_global_bins
}

main "$@"
