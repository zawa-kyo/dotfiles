# ログイン時に読み込まれるファイル
# インタラクティブシェルやシェルスクリプトでは読み込まれないことに注意

# ===========================
# Homebrew
# ===========================

if [[ "$OSTYPE" == darwin* ]]; then
  if [[ -x /opt/homebrew/bin/brew ]]; then
    eval "$(/opt/homebrew/bin/brew shellenv zsh)"
  elif [[ -x /usr/local/bin/brew ]]; then
    eval "$(/usr/local/bin/brew shellenv zsh)"
  fi

  # Keep user commands ahead of Homebrew and the system paths.
  path=("$HOME/.local/bin"(N-/) $path)
fi

# ===========================
# Comments
# ===========================

sourced ".zprofile"
