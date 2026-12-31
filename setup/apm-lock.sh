#!/usr/bin/env bash
set -euo pipefail

repo="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"
cd "$repo"
source "$repo/libexec/log.sh"
lock_path=dotfiles/ai/apm/apm.lock.yaml
source_dir="$repo/${lock_path%/*}"
source_lock="$repo/$lock_path"
runtime_dir="$HOME/.apm"
runtime_lock="$runtime_dir/apm.lock.yaml"

# An older symlink to this exact lock may safely be converted to a copy by mise.
guard_apply() {
  [[ ! -L "$runtime_dir" ]] || fail "Expected a real APM directory after migration: $runtime_dir"
  [[ -e "$runtime_lock" || -L "$runtime_lock" ]] || return 0
  if [[ -L "$runtime_lock" && "$runtime_lock" -ef "$source_lock" ]]; then
    return 0
  fi
  if [[ ! -f "$runtime_lock" || -L "$runtime_lock" ]] || ! cmp -s "$source_lock" "$runtime_lock"; then
    fail "Refusing to apply: inspect $runtime_lock and $source_lock; preserve the runtime copy first."
  fi
}

# Compare the index and worktree to the revision where the update started.
check_checkout() {
  [[ "$(git rev-parse HEAD)" == "$revision" ]] || fail "Checkout changed since the APM update ($revision)."
  [[ "$(cd "$source_dir" && pwd -P)" == "$source_dir" ]] || fail "Unexpected source directory: $source_dir"
  [[ -f "$source_lock" && ! -L "$source_lock" ]] || fail "Expected a regular source lock: $source_lock"
  git diff --quiet --cached "$revision" -- "$lock_path" || fail "Staged change to $source_lock; not capturing."
  git diff --quiet -- "$lock_path" || fail "Changed source lock: $source_lock; not capturing."
  [[ "$(git hash-object --no-filters "$source_lock")" == "$(git rev-parse "$revision:$lock_path")" ]] ||
    fail "Changed source lock: $source_lock; not capturing."
}

# A home-level mise config may override the calling shell, even between stages.
in_apm_environment() {
  mise -C "$HOME" exec -- sh -c '
    if [ "$HOME/.apm" != "$1" ] || [ "${APM_HOME-"$HOME/.apm"}" != "$1" ]; then
      echo "APM_HOME must be $1 in the mise execution environment" >&2
      exit 1
    fi
    shift
    exec "$@"
  ' sh "$runtime_dir" "$@"
}

check_deployment() {
  local name
  [[ "${APM_HOME-"$runtime_dir"}" == "$runtime_dir" ]] || fail "APM_HOME must be $runtime_dir"
  # Refuse an overridden mise copy destination, even if the old links still look correct.
  mise bootstrap dotfiles status --json "$runtime_lock" |
    jq -e --arg src "$source_lock" '[.files[] | select(.target == "~/.apm/apm.lock.yaml")] |
      length == 1 and .[0].mode == "copy" and .[0].origin.source == $src' >/dev/null ||
    fail "Expected mise to copy $source_lock to $runtime_lock"
  [[ -d "$runtime_dir" && ! -L "$runtime_dir" ]] || fail "Expected a deployed APM directory: $runtime_dir"
  for name in apm.yml config.json; do
    [[ -f "$source_dir/$name" && ! -L "$source_dir/$name" && -L "$runtime_dir/$name" &&
      "$runtime_dir/$name" -ef "$source_dir/$name" ]] || fail "Expected $runtime_dir/$name to link to $source_dir/$name"
  done
  [[ -f "$runtime_lock" && -s "$runtime_lock" && ! -L "$runtime_lock" && ! "$runtime_lock" -ef "$source_lock" ]] ||
    fail "Expected a nonempty, separate runtime lock file: $runtime_lock"
}

# Keep the first tool error and its exit status, including inside --continue-on-error.
stage() {
  local label="$1" status
  shift
  "$@" || {
    status=$?
    printf 'APM %s failed (exit %s).\n' "$label" "$status" >&2
    exit "$status"
  }
}

capture() {
  check_deployment
  check_checkout
  if [[ -n "${1:-}" ]]; then
    [[ "$(git hash-object --no-filters "$runtime_lock")" == "$1" ]] || fail "Runtime lock changed during review."
  fi
  stage capture mise bootstrap dotfiles add --yes "$runtime_lock"
  cmp -s "$runtime_lock" "$source_lock" || fail "Capture did not synchronize $source_lock and $runtime_lock"
}

case "${1:-}" in
guard-apply)
  guard_apply
  ;;
upgrade)
  revision="$(git rev-parse HEAD)"
  MISE_AUTO_INSTALL=false in_apm_environment true
  check_checkout
  check_deployment
  cmp -s "$runtime_lock" "$source_lock" || fail "Before updating, inspect $runtime_lock and $source_lock: they differ."
  stage 'CLI preparation' mise -C "$HOME" install apm
  stage update in_apm_environment apm update -g --yes
  printf 'APM update succeeded at %s. If capture fails, run: mise run capture-apm-lock\n' "$revision"
  capture
  ;;
capture)
  MISE_AUTO_INSTALL=false in_apm_environment true
  check_deployment
  printf 'Enter the full Git revision printed by the successful APM update (empty cancels): ' >&2
  IFS= read -r revision && [[ -n "$revision" ]] || fail "Capture cancelled."
  check_checkout
  if cmp -s "$source_lock" "$runtime_lock"; then
    echo "The runtime and repository locks already match."
    exit 0
  fi
  reviewed="$(git hash-object --no-filters "$runtime_lock")"
  diff -u "$source_lock" "$runtime_lock" || [[ $? == 1 ]]
  printf 'Capture this successfully updated lock without running APM again? [y/N] ' >&2
  IFS= read -r answer && [[ "$answer" == y ]] || fail "Capture cancelled."
  capture "$reviewed"
  ;;
*) fail "Usage: bash setup/apm-lock.sh {guard-apply|upgrade|capture}" ;;
esac
