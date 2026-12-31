# 🚀 dotfiles

Dotfiles repository for managing editors, terminals, CLI tools, and the local development toolchain.

This README covers initial setup and common commands.
For design principles and operational details, refer to `docs/`. For coding agent guidance, see `AGENTS.md`.

## Managed Areas

- Editor configuration for Neovim and VS Code
- Terminal-related configuration for Zsh, Starship, Ghostty, WezTerm, and Zellij
- macOS keyboard configuration for Karabiner-Elements
- Local tool configuration for Homebrew, Bun, mise, procs, and related utilities
- Standalone workflow CLI commands in `bin/`
- AI tool configuration for Codex, Claude Code, and related tools
- Sample test files for editor and LSP verification

## Quick Start

Clone the repository and enter the working directory:

```sh
git clone [repository_url]
cd [cloned_repository_path]
```

Install the latest standalone `mise` binary using the official installer, which places it at `~/.local/bin/mise`:

```sh
curl -fsSL https://mise.run | sh
```

If you are migrating from the Homebrew version, restart your shell after installing the standalone binary. The active shell environment may still contain an activation hook pointing to `/opt/homebrew/bin/mise`.

```sh
exec zsh -l
mise --version
```

Trust the repository, then run the standard bootstrap setup:

```sh
~/.local/bin/mise trust
~/.local/bin/mise bootstrap --yes
```

This command executes the following steps:

- applies dotfile declarations in `mise.toml` and platform-specific configurations
- installs mise-managed tools
- initializes a machine-specific fnox configuration and age key
- applies apm-managed skills
- prepares the Bun global environment
- deploys the global Git pre-commit hook configuration for hk

The hk hook relies on Git's config-based hook mechanism and requires Git 2.54 or newer. It exits gracefully without performing any action in repositories that do not contain `hk.pkl`.

`mise run install` remains available as a backward-compatible alias for `mise bootstrap`.
Neither command automatically installs Homebrew packages. On macOS, use `mise run install-brew` to install missing Brewfile dependencies or `mise run upgrade-brew` to upgrade installed packages. Neither task rewrites the shared Brewfile.

If mise was previously installed via Homebrew, uninstall that formula after setting up the standalone binary:

```sh
brew uninstall mise
```

To remove the standalone binary and data managed by mise, review the targets before running `mise implode`. The command preserves `~/.config/mise` unless you explicitly pass `--config`:

```sh
mise implode --dry-run
mise implode
```

### Linux over SSH

Install Git, Bash, curl, a C compiler, and make using your distribution's package manager. Download the installer and inspect it before running it:

```sh
curl -fsSLo bootstrap-linux.sh https://raw.githubusercontent.com/zawa-kyo/dotfiles/HEAD/setup/bootstrap-linux.sh
less bootstrap-linux.sh
bash bootstrap-linux.sh
```

The installer uses standalone mise at `~/.local/bin/mise`, installing it if needed. It clones the repository with `ghq get` into `~/Git/ghq/github.com/zawa-kyo/dotfiles` and previews the deployment before asking whether to run `mise bootstrap`.

If the preview reports a conflict with an existing file or directory such as `~/.gitconfig` or `~/.config/nvim`, the installer stops before applying the dotfiles. To keep your current configuration, leave the conflicting paths in place and stop there. To adopt this repository's configuration, move the conflicting paths to a backup location, rerun the installer, and review the new preview. Review changes to existing symbolic links as well, since deployment can retarget them.

Zsh is optional. To use the deployed Zsh configuration, install Zsh and run `zsh -l`.

Earlier installers used `~/git/ghq`. On a case-sensitive filesystem, the old checkout remains at that path. Check it for local changes before switching to the checkout under `~/Git/ghq`.

On a rerun, the installer reuses the existing checkout after checking its `origin`. To apply a newer revision, review your local changes with `git status`, update the checkout yourself, then rerun the installer.

Linux bootstrap installs the shared shell and editor tools. Language servers and formatter packages are installed on demand in Neovim. Over SSH, ordinary yanks use Neovim registers. The login shell remains a machine-level choice.

#### Use mise in a new Bash session

The installer does not change the login shell or edit Bash startup files. Adding `~/.local/bin` to PATH makes the **mise CLI** available; it does not activate managed tools or variables such as `DIR_TODO_NOTES`. If you want these in interactive Bash, add the following **once** in the interactive section of your existing `~/.bashrc`:

```bash
case ":$PATH:" in
  *":$HOME/.local/bin:"*) ;;
  *) export PATH="$HOME/.local/bin:$PATH" ;;
esac
eval "$(~/.local/bin/mise activate bash)"
```

Interactive non-login Bash reads `~/.bashrc`. A login Bash reads only the first readable file among `~/.bash_profile`, `~/.bash_login`, and `~/.profile`. If that file does not already load `~/.bashrc`, add this to it instead of creating a new profile that shadows your current one:

```sh
case $- in
  *i*) [ -n "${BASH_VERSION:-}" ] && [ -r "$HOME/.bashrc" ] && . "$HOME/.bashrc" ;;
esac
```

Open a new interactive Bash and check `command -v mise`, `command -v nvim`, and `printf '%s\n' "$DIR_TODO_NOTES"`. For non-interactive SSH, do not depend on rc files: use, for example, `ssh host '~/.local/bin/mise exec -- nvim --version'`. macOS Zsh continues to use the deployed Zsh configuration.

## Common Commands

| Command                                     | Purpose                                                                    |
| ------------------------------------------- | -------------------------------------------------------------------------- |
| `mise bootstrap`                            | Run the standard local setup                                               |
| `mise bootstrap dotfiles status`            | Inspect declared dotfile targets without modifying them                    |
| `mise bootstrap dotfiles apply --dry-run`   | Preview dotfile changes and conflicts                                      |
| `mise bootstrap dotfiles apply --yes`       | Apply declared dotfile symlinks                                            |
| `mise bootstrap dotfiles unapply --dry-run` | Preview removal of managed dotfiles                                        |
| `mise bootstrap dotfiles unapply --yes`     | Remove managed dotfiles that remain unchanged                              |
| `mise self-update`                          | Update the standalone mise binary immediately                              |
| `mise run format`                           | Format tracked files                                                       |
| `mise run check`                            | Run all repository checks                                                  |
| `mise run install-brew`                     | Install missing Brewfile dependencies on macOS                             |
| `mise run test-deployment`                  | Test bootstrap behavior in isolated home directories                       |
| `mise run --continue-on-error upgrade`      | Update mise-managed tools and Neovim, plus apm, Bun, and Homebrew on macOS |
| `mise tasks`                                | List available mise tasks                                                  |

CI runs only lightweight static checks on Ubuntu (`mise run check-ci`). For the full checks and deployment tests, opt in locally on Linux or macOS with `MISE_ENV=ci mise run check` and `MISE_ENV=ci mise run test-deployment`. These deployment tests use temporary homes; they are not run automatically in CI. See [the verification guide](docs/operations.md).

The setup links commands from `bin/` globally.
That directory contains small CLI tools for daily workflows, such as Git operations and task searches.

The deployed global mise configuration enables automatic updates. mise periodically checks for new releases before running eligible interactive commands. Set `MISE_AUTO_UPDATE=false` temporarily if you wish to suppress this behavior.

### APM updates

`mise run upgrade-apm` updates the deployed skills, then captures the generated lock. If only capture failed, keep the revision printed after the successful update and run `mise run capture-apm-lock` to review the diff without updating again. A different runtime lock also blocks a real dotfiles apply, even when targeting an unrelated file. Do not discard it to make setup pass. See the [APM recovery guide](docs/ai-tools.md#更新の失敗と復旧).

### Bun Global Packages

The repository tracks Bun's global `package.json`, `bun.lock`, and `bunfig.toml` under `setup/bun/`.
`mise run install-bun` copies these files to `~/.bun/install/global` and installs dependencies there, ensuring generated `node_modules/` artifacts remain outside the repository.
`mise run upgrade-bun` updates dependencies in the runtime directory and copies the updated manifest and lock file back to `setup/bun/`.

### Local Secrets with fnox

Bootstrap initializes `~/.config/fnox/config.toml` and a dedicated age key at `~/.config/fnox/age.txt` on each machine.
The configuration defines a `local` age provider and sets `env = "exec"`, passing resolved secrets as environment variables only to commands launched through fnox.
The configuration directory follows `FNOX_CONFIG_DIR`, then `$XDG_CONFIG_HOME/fnox`, and defaults to `~/.config/fnox`.
Existing keys and configuration files are preserved without being overwritten. If a configuration file exists without `age.txt`, setup halts as a safety measure so you can restore the original key or review the configuration.

Keep the key and configuration files outside Git and back them up to a secure location (losing the key makes encrypted values unrecoverable). On work machines, use an employer-approved storage location.
Do not share keys or secrets between personal and work machines; register the required values on each machine after bootstrapping.

```sh
# Enter the secret via a hidden prompt to keep it out of shell history
fnox set GITHUB_TOKEN --global --provider local

# Run a command with resolved secrets injected into its environment
fnox exec -- gh auth status

# Remove a secret when no longer needed (e.g., a test secret)
fnox remove FNOX_DEMO --global
```

When migrating secrets from `~/.config/local`, register one value at a time, update its callers to use `fnox exec`, and verify that the command succeeds before removing the original plaintext definition.
To rerun only the fnox initialization step from this repository, run `mise run init-fnox`.

### Git Worktrees

Worktrunk manages worktrees for repositories cloned via ghq. New worktrees are created alongside the primary repository, and removing a worktree preserves its branch.

| Command                | Purpose                                                 |
| ---------------------- | ------------------------------------------------------- |
| `wt switch --branches` | Select a worktree or local branch, then switch to it    |
| `wt switch --remotes`  | Include remote branches when selecting a worktree       |
| `wt list`              | Show worktrees and their status                         |
| `wt remove`            | Remove the current worktree while preserving its branch |

## Repository Layout

| Path        | Role                                                 |
| ----------- | ---------------------------------------------------- |
| `dotfiles/` | Configuration symlinked into the home directory      |
| `bin/`      | Standalone CLI commands published to `~/.local/bin`  |
| `libexec/`  | Private helpers used by published commands           |
| `setup/`    | Machine setup declarations, scripts, and migrations  |
| `tests/`    | Go integration tests using isolated home directories |
| `docs/`     | Repository-wide design and operational policies      |

## Documentation

This README provides a high-level overview. Refer to [docs/README.md](./docs/README.md) as the index for detailed design decisions and operational procedures.
