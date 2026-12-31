# Agent Guide

`AGENTS.md` routes coding agents to the right documentation and defines repository-wide rules. Keep detailed procedures and design rationale out of this file; put user-facing instructions in [README.md](./README.md), repository-wide design in [docs/](./docs/README.md), and subsystem rules near their implementation.

## Documentation Map

- [README.md](./README.md) ([日本語版](./README-ja.md)): Setup, daily workflows, common commands, and repository layout
- [docs/README.md](./docs/README.md): Index of repository-wide and tool-specific design documents

### References by Change Area

| Change area                                             | Read first                                                                                                                                                                |
| ------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `mise.toml`, `.mise/`, `setup/`, `dotfiles/tools/mise/` | [Platform contract](./docs/architecture.md), [bootstrap design](./docs/bootstrap-design.md), [operations](./docs/operations.md)                                           |
| `bin/`, `libexec/`, `dotfiles/shell/`                   | [Command model](./docs/command-model.md); [abbreviations](./docs/abbreviation.md) for abbreviated input; [shell guide](./dotfiles/shell/docs/README.md) for shell changes |
| `setup/homebrew/`, `setup/bun/`                         | [Operations](./docs/operations.md) and the matching sections in [README.md](./README.md)                                                                                  |
| `dotfiles/ai/`, APM migration or update tasks           | [AI tools and APM](./docs/ai-tools.md)                                                                                                                                    |
| `dotfiles/editors/nvim/`                                | [Neovim documentation index](./dotfiles/editors/nvim/docs/README.md)                                                                                                      |

## Editing Rules

- Indent with 2 spaces by default, format Lua per `.stylua.toml`, and match existing conventions for JSON, JSONC, TOML, and Markdown.
- Match existing shell script style and keep POSIX compatibility where practical.
- Use `rg` for text search and `ast-grep` for structural search or rewrite.
- Follow the shared `fzf` policy in [the command model](./docs/command-model.md) for scripts that use `fzf`.
- Add a concise English comment to new functions whose purpose or constraints are not evident from the code.
- Do not commit machine-specific values or secrets.
- Maintain AI skill definitions in external apm package repositories by default; keep only `dotfiles/ai/apm/apm.yml` and `dotfiles/ai/apm/apm.lock.yaml` in this repository.
- Recommend running interactive CLIs inside `tmux` first.

## Verification Rules

See [the verification guide](./docs/operations.md#検証用ツールと-ci) for required tools and details.

- **Documentation only:** Check formatting and modified links; skip deployment tests.
- **Code or configuration:** Run `MISE_ENV=ci mise run check`, and `MISE_ENV=ci mise run format` when formatting is needed.
- **Setup, migrations, shell startup, PATH, or published commands:** Also run `MISE_ENV=ci mise run test-deployment` on the target OS. Use these isolated tests instead of modifying a real environment.
- **Neovim plugins, providers, or runtime config:** Run `:checkhealth` in an appropriate test environment.

CI runs `mise run check-ci` on Ubuntu only; it skips full checks, deployment tests, and macOS jobs. Follow the runbook for macOS manual verification and Bun/APM operations without altering the user's environment to test a change.

## Documentation Rules

Keep `AGENTS.md` concise as a lightweight entry point without duplicating `README.md` or `docs/`.

### Where to Update

- User-facing setup or usage: `README.md` and `README-ja.md`
- Repository-wide design principles: `docs/`
- Neovim rules: `dotfiles/editors/nvim/docs/` and its index
- Agent reference paths or repo-wide agent rules: `AGENTS.md` and `AGENTS-ja.md`

### Language and Sync

- Write `README.md` and `AGENTS.md` in English; write `README-ja.md`, `AGENTS-ja.md`, and `docs/` files in Japanese by default.
- Whenever you create or edit an English Markdown file that has a `*-ja.md` counterpart in the same directory (such as `README.md`/`README-ja.md` and `AGENTS.md`/`AGENTS-ja.md`), update both files in the same change.
- Keep both versions equivalent in meaning while letting each read naturally in its own language instead of translating line by line.
