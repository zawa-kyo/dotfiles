#!/usr/bin/env bash

set -euo pipefail

script_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
dotfiles_dir="$(cd "$script_dir/../.." && printf '%s.' "$PWD")"
dotfiles_dir="${1:-${dotfiles_dir%.}}"
source "$script_dir/../../libexec/log.sh"
source "$script_dir/path.sh"

# Remove links and placeholders owned by superseded layouts.
cleanup_obsolete_links() {
  local old_starship_config="$HOME/.config/starship.toml"

  if symlink_points_within_dir "$old_starship_config" "$dotfiles_dir/starship"; then
    rm -f "$old_starship_config"
    info "Removed obsolete symlink: $old_starship_config"
  fi
}

# A missing legacy directory is valid, but none of its path components may
# be a symlink, non-directory, or inaccessible directory.
is_legacy_apm_root() {
  local dir="$1" repo_root="$2"
  while [ "$dir" != "$repo_root" ]; do
    [ ! -L "$dir" ] || return 1
    if [ -e "$dir" ] && { [ ! -d "$dir" ] || [ ! -x "$dir" ]; }; then
      return 1
    fi
    dir="${dir%/*}"
  done
}

# Discover old data independently of the root link: a previous run may already
# have replaced the link before its move failed.
migrate_apm_config_dir() {
  local target_dir="$HOME/.apm"
  local destination="$target_dir/apm_modules"
  local source="" link_target="" managed_link=false
  local layout dir candidate repo_root
  repo_root="$(cd -P "$dotfiles_dir" && printf '%s.' "$PWD")"
  repo_root="${repo_root%.}"

  if [ -L "$target_dir" ]; then
    # Preserve the exact target name, including any trailing newlines.
    link_target="$(readlink -n "$target_dir" && printf .)"
    link_target="${link_target%.}"
    [[ "$link_target" = /* ]] || link_target="$HOME/$link_target"
  elif [ -e "$target_dir" ] && { [ ! -d "$target_dir" ] || [ ! -x "$target_dir" ]; }; then
    fail "Inspect $target_dir: expected an accessible APM directory."
  fi

  for layout in dotfiles/ai/apm config/ai/apm packages/apm; do
    dir="$dotfiles_dir/$layout"
    candidate="$dir/apm_modules"
    if ! is_legacy_apm_root "$repo_root/$layout" "$repo_root"; then
      fail "Inspect $dir (APM root $target_dir): expected an accessible legacy directory without symlinks; nothing moved."
    fi
    if [ -n "$link_target" ] && { [ "$link_target" = "$dir" ] || [ "$link_target" = "$repo_root/$layout" ] || [ "$target_dir" -ef "$dir" ]; }; then
      managed_link=true
    fi
    [ -e "$candidate" ] || [ -L "$candidate" ] || continue
    if [ -L "$candidate" ] || [ ! -d "$candidate" ] || [ ! -x "$candidate" ]; then
      fail "Inspect $candidate: expected an accessible real directory in the legacy layout; nothing moved."
    fi
    if [ -n "$source" ]; then
      fail "Inspect both legacy module directories before retrying: $source and $candidate."
    fi
    source="$candidate"
  done

  if [ -n "$link_target" ]; then
    [ "$managed_link" = true ] || fail "Inspect unmanaged APM link $target_dir -> $link_target; refusing to replace it."
    # Under a known root link, destination is an alias of a source, not a second module tree.
    rm "$target_dir" || fail "Failed to remove the legacy APM symlink: $target_dir"
  elif [ -e "$destination" ] || [ -L "$destination" ]; then
    if [ -L "$destination" ] || [ ! -d "$destination" ] || [ ! -x "$destination" ]; then
      fail "Inspect $destination: expected an accessible real modules directory; nothing moved."
    fi
    [ -z "$source" ] || fail "Inspect both $source and $destination before retrying; refusing to merge them."
  fi

  if [ ! -d "$target_dir" ]; then
    mkdir -p "$target_dir" || fail "Failed to create APM directory: $target_dir"
    info "Created directory: $target_dir"
  fi
  if [ -n "$source" ]; then
    mv "$source" "$destination" || fail "Failed to move $source to $destination. Inspect both paths, then retry."
    info "Migrated APM modules: $destination"
  fi
}

# Remove stale skill links published by layouts that predate APM ownership.
cleanup_legacy_skill_links() {
  local dir_skills="${DIR_SKILLS:-$dotfiles_dir/dotfiles/ai/skills}"
  local legacy_dir_skills="$dotfiles_dir/ai/skills"
  local dir_apm_modules="${DIR_APM_MODULES:-$dotfiles_dir/dotfiles/ai/apm/apm_modules}"
  local skill_root
  local skill_path

  for skill_root in \
    "${DIR_CLAUDE_CODE_SKILLS:-$HOME/.claude/skills}" \
    "${DIR_CODEX_SKILLS:-$HOME/.codex/skills}" \
    "${DIR_COPILOT_SKILLS:-$HOME/.copilot/skills}" \
    "${DIR_GEMINI_CLI_SKILLS:-$HOME/.gemini/skills}"; do
    [ -d "$skill_root" ] || continue

    for skill_path in "$skill_root"/*; do
      [ -L "$skill_path" ] || continue
      if ! symlink_points_within_dir "$skill_path" "$dir_skills" &&
        ! symlink_points_within_dir "$skill_path" "$legacy_dir_skills"; then
        continue
      fi

      if [ ! -e "$skill_path" ] ||
        { [ ! -d "$dir_skills/${skill_path##*/}" ] && [ ! -d "$legacy_dir_skills/${skill_path##*/}" ]; }; then
        rm -f "$skill_path"
        info "Removed stale skill symlink: $skill_path"
      fi
    done
  done

  skill_root="${DIR_CODEX_SKILLS:-$HOME/.codex/skills}"
  [ -d "$skill_root" ] || return 0
  for skill_path in "$skill_root"/*; do
    [ -L "$skill_path" ] || continue
    symlink_points_within_dir "$skill_path" "$dir_apm_modules" || continue
    [ -e "$skill_path" ] && continue
    rm -f "$skill_path"
    info "Removed stale skill symlink: $skill_path"
  done
}

# Remove only task wrappers generated by superseded command publication flows.
cleanup_legacy_command_wrappers() {
  local tasks_dir="${DIR_MISE_TASKS:-$HOME/.config/mise/tasks}"
  local legacy_tasks_dir="$dotfiles_dir/.cache/mise/tasks"
  local generated_marker="# Generated by tasks/sync-global-commands.sh. Do not edit."
  local legacy_generated_marker="# Generated by scripts/local/sync-global-commands.sh. Do not edit."
  local file
  local link_target

  if [ -d "$tasks_dir" ]; then
    for file in "$tasks_dir"/*; do
      [ -e "$file" ] || [ -L "$file" ] || continue

      if { [ -f "$file" ] && grep -Fqx "$generated_marker" "$file"; } ||
        { [ -f "$file" ] && grep -Fqx "$legacy_generated_marker" "$file"; }; then
        rm -f "$file"
        info "Removed generated mise wrapper: $file"
        continue
      fi

      [ -L "$file" ] || continue
      link_target="$(readlink -n "$file" && printf .)"
      link_target="${link_target%.}"
      case "$link_target" in
      "$legacy_tasks_dir"/*)
        rm -f "$file"
        info "Removed legacy mise task link: $file"
        ;;
      esac
    done
  fi

  [ -d "$legacy_tasks_dir" ] || return 0
  for file in "$legacy_tasks_dir"/*; do
    [ -f "$file" ] || continue
    if grep -Fqx "$generated_marker" "$file" || grep -Fqx "$legacy_generated_marker" "$file"; then
      rm -f "$file"
      info "Removed legacy generated wrapper: $file"
    fi
  done
}

# Remove only pre-commit hooks generated by superseded repository tooling.
cleanup_legacy_git_hook() {
  local hook_path="${DIR_GIT_PRE_COMMIT_HOOK:-}"

  if [ -z "$hook_path" ]; then
    hook_path="$(git -C "$dotfiles_dir" rev-parse --git-path hooks/pre-commit 2>/dev/null || true)"
    [ -n "$hook_path" ] || return 0
    case "$hook_path" in
    /*) ;;
    *) hook_path="$dotfiles_dir/$hook_path" ;;
    esac
  fi

  [ -f "$hook_path" ] || return 0
  if { grep -Fq 'call_lefthook run "pre-commit"' "$hook_path" &&
    grep -Fq 'LEFTHOOK_VERBOSE' "$hook_path"; } ||
    { grep -Fq 'MISE_PRE_COMMIT=1' "$hook_path" &&
      grep -Fq 'exec mise run pre-commit' "$hook_path"; }; then
    rm "$hook_path" || fail "Failed to remove the legacy Git hook: $hook_path"
    info "Removed legacy Git hook: $hook_path"
  fi
}

migrate_apm_config_dir
cleanup_obsolete_links
cleanup_legacy_skill_links
cleanup_legacy_command_wrappers
cleanup_legacy_git_hook
