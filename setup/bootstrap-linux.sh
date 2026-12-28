#!/usr/bin/env bash

set -euo pipefail

if [ "$(uname -s)" != Linux ]; then
  printf '%s\n' 'This installer is for Linux.' >&2
  exit 1
fi

for tool in curl git; do
  if ! command -v "$tool" >/dev/null 2>&1; then
    printf 'Install %s with your distribution package manager first.\n' "$tool" >&2
    exit 1
  fi
done

mise_bin="$HOME/.local/bin/mise"
ghq_root="$HOME/Git/ghq"
repo_slug="github.com/zawa-kyo/dotfiles"
repo_dir="$ghq_root/$repo_slug"

if [ ! -x "$mise_bin" ]; then
  curl -fsSL https://mise.run | MISE_INSTALL_PATH="$mise_bin" sh
fi
export PATH="${mise_bin%/*}:$PATH"

"$mise_bin" -C "$HOME" exec ghq@latest -- env GHQ_ROOT="$ghq_root" ghq get "https://$repo_slug"
cd "$repo_dir"

if ! repo_prefix="$(git rev-parse --show-prefix)" || [ -n "$repo_prefix" ]; then
  printf 'Expected a Git checkout at %s.\n' "$repo_dir" >&2
  exit 1
fi

origin_url="$(git config --local --get remote.origin.url || true)"
case "${origin_url%.git}" in
"https://$repo_slug" | "git@${repo_slug%%/*}:${repo_slug#*/}" | "ssh://git@$repo_slug") ;;
*)
  printf 'Expected the origin of %s to point to https://%s. Check the checkout before retrying.\n' "$repo_dir" "$repo_slug" >&2
  exit 1
  ;;
esac

"$mise_bin" trust
"$mise_bin" bootstrap dotfiles apply --dry-run

printf '\nApply the dotfiles and install the shared tools? [y/N] '
if ! read -r answer || [[ "$answer" != [yY] && "$answer" != [yY][eE][sS] ]]; then
  printf '%s\n' 'Stopped after the preview.'
  exit 0
fi

"$mise_bin" bootstrap --yes
printf '%s\n' 'Dotfiles setup complete.'
