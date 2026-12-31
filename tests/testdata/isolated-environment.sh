#!/usr/bin/env bash

set -euo pipefail

[ "$XDG_CONFIG_HOME" = "$HOME/.config" ]
[ "$GIT_CONFIG_GLOBAL" = "$HOME/test.gitconfig" ]
[ -z "${MISE_CONFIG_DIR:-}" ]
[ -z "${DIR_BUN_GLOBAL:-}" ]
[ -z "${FNOX_CONFIG_DIR:-}" ]
[ -z "${GITHUB_TOKEN:-}" ]
[ -z "${BASH_ENV:-}" ]
printf 'isolated\n'
