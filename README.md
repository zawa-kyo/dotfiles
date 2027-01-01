# dotfiles

Configuration files, CLI utilities, and setup definitions for editors, terminals, and local development tools.

- [日本語版 README](./README-ja.md)
- [Documentation index](./docs/README.md) (architecture, bootstrap design, operations)
- [Agent guide](./AGENTS.md) (rules and reference map for coding agents)

## Supported Platforms

| Area                 | macOS (arm64)                                | Linux (x64)                                                             |
| -------------------- | -------------------------------------------- | ----------------------------------------------------------------------- |
| Shell and CLI        | Zsh, mise, common CLI tools                  | Bash over SSH, optional Zsh, mise, common CLI tools                     |
| Editors and terminal | Neovim, VS Code, Zellij, desktop terminals   | Neovim, Zellij                                                          |
| AI and local tooling | APM, Bun, and fnox setup                     | Shared config files only; standard bootstrap skips runtime provisioning |
| Desktop tools        | Karabiner-Elements, Homebrew, and macOS apps | Not supported                                                           |

Ubuntu 24.04 x64 is the Linux reference environment. The lockfile includes Linux arm64 entries, though this repository does not verify runtime behavior on that architecture. See [the platform contract](./docs/architecture.md#対応範囲).

## Setup

### macOS

Clone the repository and install the standalone `mise` binary to `~/.local/bin/mise`:

```sh
git clone https://github.com/zawa-kyo/dotfiles.git
cd dotfiles
curl -fsSL https://mise.run | sh
```

If you have `mise` installed via Homebrew, restart your login shell so the session stops pointing at `/opt/homebrew/bin/mise`:

```sh
exec zsh -l
mise --version
```

Trust the repository, preview the dotfile changes, and run bootstrap:

```sh
~/.local/bin/mise trust
~/.local/bin/mise bootstrap dotfiles apply --dry-run
~/.local/bin/mise bootstrap --yes
```

On both macOS and Linux, `mise bootstrap` deploys the declared symlinks and managed copies, installs shared mise tools, and enables the Git hook configuration (`hk` requires Git 2.54 or newer and exits without running anything in repositories without `hk.pkl`). On macOS, bootstrap also installs local development and check tools, initializes fnox and its age key, installs APM skills, and sets up Bun global packages.

`mise run install` remains as an alias for `mise bootstrap`. Neither command installs Homebrew packages; run `mise run install-brew` to install missing Brewfile entries or `mise run upgrade-brew` to upgrade installed Homebrew packages. Neither task edits `setup/homebrew/Brewfile`.

### Linux over SSH

Install `git`, `bash`, `curl`, a C compiler, and `make` from your distribution's package manager. Download, inspect, and run the Linux bootstrap script:

```sh
curl -fsSLo bootstrap-linux.sh https://raw.githubusercontent.com/zawa-kyo/dotfiles/HEAD/setup/bootstrap-linux.sh
less bootstrap-linux.sh
bash bootstrap-linux.sh
```

The script installs standalone `mise` at `~/.local/bin/mise` if missing, clones this repository with `ghq get` into `~/Git/ghq/github.com/zawa-kyo/dotfiles`, previews the deployment, and asks before running `mise bootstrap`.

- **Conflicts:** If the preview finds an existing file or directory such as `~/.bashrc`, `~/.gitconfig` or `~/.config/nvim`, the script stops before applying changes. Stop there to keep your existing files, or back up the conflicting paths and rerun the script to adopt this setup. Check symlink updates in the preview as well, as deployment can retarget existing links.
- **Reruns:** On later runs, the script checks `origin` and reuses the existing checkout. Inspect `git status` and update the repository yourself before rerunning to apply newer commits.
- **Scope:** Linux bootstrap installs the shared shell and editor tools. Neovim installs language servers and formatters on demand, and yanks over SSH stay in Neovim registers. Zsh is optional (install Zsh and run `zsh -l` to use the deployed Zsh setup); your login shell stays unchanged.

#### Use mise in a new Bash session

On Linux, bootstrap links `~/.bashrc` to the [repository's Bash configuration](./dotfiles/shell/terminal/bashrc.bash). If you already have a regular `~/.bashrc`, inspect it and move it to an unused backup path before applying. Don't add a `source` line to the old file: the repository manages the entire file. On macOS, `~/.bashrc` is not managed.

In an interactive Bash session, the configuration adds `~/.local/bin` to `PATH`, activates mise (including `ghq` and shared environment variables), then initializes Starship if installed. It does nothing in non-interactive shells.

Interactive non-login Bash reads `~/.bashrc`. Login Bash reads only the first readable file among `~/.bash_profile`, `~/.bash_login`, and `~/.profile`. If your login profile does not source `~/.bashrc`, add this block to that existing file instead of creating a new `~/.bash_profile` that shadows `~/.profile`:

```sh
case $- in
  *i*) [ -n "${BASH_VERSION:-}" ] && [ -r "$HOME/.bashrc" ] && . "$HOME/.bashrc" ;;
esac
```

Open a new interactive Bash session and verify `ghq --version`, `command -v nvim`, and `printf '%s\n' "$DIR_TODO_NOTES"`. For non-interactive SSH commands, invoke mise instead of relying on rc files, for example `ssh host '~/.local/bin/mise exec -- nvim --version'`.

### Verify Setup

Open a new shell and run `~/.local/bin/mise bootstrap dotfiles status --missing` inside the repository. If it reports missing files or mismatches, or if `apply` fails after a clean preview, check [the deployment and recovery guide](./docs/operations.md#配備状態の確認) before retrying.

### Migration and Removal

- **From Homebrew `mise` (macOS):** After setting up standalone `mise` and confirming it works, remove the Homebrew formula with `brew uninstall mise`.
- **From older Linux installers (`~/git/ghq`):** On case-sensitive filesystems, the previous checkout remains at `~/git/ghq`. Check it for uncommitted changes before switching to `~/Git/ghq`.
- **Removing standalone `mise`:** Preview targets before removing the binary and mise-managed data. `~/.config/mise` remains intact unless you pass `--config`:

  ```sh
  mise implode --dry-run
  mise implode
  ```

## Common Commands

| Command                                     | Purpose                                                                    |
| ------------------------------------------- | -------------------------------------------------------------------------- |
| `mise bootstrap`                            | Run the standard local setup                                               |
| `mise bootstrap dotfiles status`            | Inspect declared dotfile targets without modifying them                    |
| `mise bootstrap dotfiles apply --dry-run`   | Preview dotfile changes and conflicts                                      |
| `mise bootstrap dotfiles apply --yes`       | Apply declared links and managed copies                                    |
| `mise bootstrap dotfiles unapply --dry-run` | Preview removal of managed dotfiles                                        |
| `mise bootstrap dotfiles unapply --yes`     | Remove matching managed links and copies                                   |
| `mise self-update`                          | Update the standalone mise binary                                          |
| `MISE_ENV=ci mise run format`               | Format tracked files locally                                               |
| `MISE_ENV=ci mise run check`                | Run full static repository checks locally                                  |
| `mise run install-brew`                     | Install missing Brewfile dependencies on macOS                             |
| `MISE_ENV=ci mise run test-deployment`      | Test bootstrap and recovery in isolated home directories                   |
| `mise run --continue-on-error upgrade`      | Update mise-managed tools and Neovim, plus apm, Bun, and Homebrew on macOS |
| `mise tasks`                                | List available mise tasks                                                  |

- **Published CLI tools:** Setup links scripts from `bin/` into `~/.local/bin` for daily tasks such as Git operations and task search.
  `reveal-actions [DIR ...]` searches recursively for `todo.txt` under the current directory or the supplied directories. The search uses ripgrep (`rg`) and skips `.git` and paths excluded by `.gitignore`. The parent directory is highlighted. The preview uses the built-in Todo.txt syntax in bat and moves below the list on narrow terminals. Enter opens Neovim by default. Use `-t` or `--tuxedo` to default to Tuxedo. Ctrl-E opens Neovim, Ctrl-T opens Tuxedo, and Esc cancels. In Zsh, `ra` and `ran` expand to `reveal-actions-with-neovim`, `rat` to `reveal-actions-with-tuxedo`, and `st` to `search-task` (mise). On both platforms, bootstrap provisions Go to build the CLI; running it does not need Go. After changing Go sources, run `mise run build-cli` and `mise run test-cli`. For an end-to-end picker check, run `mise run smoke-cli` in a terminal.
- **Update checks:** The global mise configuration sets `auto_update = true`, which checks for new mise releases before eligible interactive commands. Set `MISE_AUTO_UPDATE=false` to suppress this check for a command.
- **CI vs. local checks:** GitHub Actions runs only lightweight static checks on Ubuntu (`mise run check-ci`); it skips deployment tests and macOS jobs. Use `MISE_ENV=ci` locally for full static checks and isolated deployment tests. See [the verification guide](./docs/operations.md#検証用ツールと-ci) for tool installation and Git hook requirements.

## Workflows

### Git Worktrees (Worktrunk)

Worktrunk manages worktrees for repositories cloned via `ghq`. New worktrees sit next to the primary repository, and removing a worktree keeps its branch.

| Command                | Purpose                                                 |
| ---------------------- | ------------------------------------------------------- |
| `wt switch --branches` | Select a worktree or local branch, then switch to it    |
| `wt switch --remotes`  | Include remote branches when selecting a worktree       |
| `wt list`              | Show worktrees and their status                         |
| `wt remove`            | Remove the current worktree while preserving its branch |

### APM Skills (macOS)

`mise run upgrade-apm` updates the deployed skills and captures the resulting lockfile. If only the capture step fails, note the revision printed after the update and run `mise run capture-apm-lock` to inspect the diff without running the update again.

A runtime lockfile that differs from the repository stops any `mise bootstrap dotfiles apply`, even when targeting an unrelated file. Do not discard the runtime lockfile to unblock setup; see the [APM recovery guide](./docs/ai-tools.md#更新の失敗と復旧).

### Bun Global Packages (macOS)

The repository tracks Bun's global `package.json`, `bun.lock`, and `bunfig.toml` under `setup/bun/`. `mise run install-bun` copies those files to `~/.bun/install/global` and installs dependencies there so `node_modules/` stays out of the repository. `mise run upgrade-bun` updates dependencies in `~/.bun/install/global` and copies the updated manifest and lockfile back to `setup/bun/`.

### Local Secrets with fnox (macOS)

macOS bootstrap creates `~/.config/fnox/config.toml` and a per-machine age key at `~/.config/fnox/age.txt`. The configuration defines a `local` age provider with `env = "exec"`, so `fnox` injects resolved secrets as environment variables only into commands launched via `fnox exec`.

The configuration directory resolves in this order: `FNOX_CONFIG_DIR`, `$XDG_CONFIG_HOME/fnox`, then `~/.config/fnox`. Re-running `mise run init-fnox` preserves existing keys and configuration files. If `config.toml` exists without `age.txt`, initialization halts so you can restore the original key or inspect the configuration.

Keep the key and config out of Git and back them up in a secure location (losing `age.txt` makes encrypted values unrecoverable; on work machines, use an employer-approved location). Register secrets per machine without sharing keys or secrets between personal and work machines.

```sh
# Enter a secret via hidden prompt so it stays out of shell history
fnox set GITHUB_TOKEN --global --provider local

# Run a command with resolved secrets in its environment
fnox exec -- gh auth status

# Remove a secret when no longer needed
fnox remove FNOX_DEMO --global
```

When migrating secrets from `~/.config/local`, register one secret at a time, switch its callers to `fnox exec`, and confirm the command succeeds before removing the plaintext entry.

## Repository Layout

| Path        | Role                                                 |
| ----------- | ---------------------------------------------------- |
| `dotfiles/` | Configuration deployed into the home directory       |
| `bin/`      | Standalone CLI commands published to `~/.local/bin`  |
| `libexec/`  | Private helpers used by published commands           |
| `setup/`    | Machine setup declarations, scripts, and migrations  |
| `tests/`    | Go integration tests using isolated home directories |
| `docs/`     | Repository-wide design and operational policies      |
