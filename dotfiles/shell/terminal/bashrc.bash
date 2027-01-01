# shellcheck shell=bash
# Only install hooks once per interactive shell.
[[ $- == *i* && -z ${_dotfiles_bashrc_loaded:-} ]] || return 0
_dotfiles_bashrc_loaded=1

if [[ ":${PATH:-}:" != *":$HOME/.local/bin:"* ]]; then
  export PATH="$HOME/.local/bin${PATH:+:$PATH}"
fi

if [[ -x "$HOME/.local/bin/mise" ]]; then
  eval "$("$HOME/.local/bin/mise" activate bash)"
fi

# Starship is managed by mise; look it up after activation.
if command -v starship >/dev/null; then
  eval "$(starship init bash)"
fi
