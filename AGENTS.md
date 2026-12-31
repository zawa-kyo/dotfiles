# Agent Guide

## Purpose

- `AGENTS.md` directs agents to the appropriate repository guidance.
- Keep detailed procedures and lengthy background explanations out of this file.
- Place user-facing usage in `README.md`, repository-wide design decisions in `docs/`, and subsystem-specific rules near their relevant implementations.

## References

- `README.md`
  - User-facing entry point (English).
  - Setup instructions, daily usage, major commands, and repository overview.
- `README-ja.md`
  - Japanese counterpart of `README.md`.
- `docs/README.md`
  - Design document index.
  - Follow its table of contents to repository-wide and tool-specific documents.

## References by Change Area

| Change area                                             | Read first                                                                                                                                                          |
| ------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `mise.toml`, `.mise/`, `setup/`, `dotfiles/tools/mise/` | [Platform contract](docs/architecture.md), [bootstrap design](docs/bootstrap-design.md), [operations](docs/operations.md)                                           |
| `bin/`, `libexec/`, `dotfiles/shell/`                   | [Command model](docs/command-model.md); [abbreviations](docs/abbreviation.md) for abbreviated input; [shell guide](dotfiles/shell/docs/README.md) for shell changes |
| `setup/homebrew/`, `setup/bun/`                         | [Operations](docs/operations.md) and the relevant user-facing README sections                                                                                       |
| `dotfiles/ai/`, APM migration or update tasks           | [AI tools and APM](docs/ai-tools.md)                                                                                                                                |
| `dotfiles/editors/nvim/`                                | [Neovim documentation index](dotfiles/editors/nvim/docs/README.md)                                                                                                  |

Follow the command model's shared `fzf` policy for scripts using `fzf`.

## Editing Rules

- Do not duplicate the contents of `README.md` or `docs/` in `AGENTS.md`.
- Keep user-facing instructions in `README.md`.
- Keep repository-wide principles in `docs/`.
- Keep subsystem-specific rules close to their implementations.
- Use 2 spaces as the default indentation.
- Follow `.stylua.toml` for Lua code.
- Match existing shell script styles and maintain POSIX compatibility where practical.
- Use `rg` for text searches. Use `ast-grep` when a search or rewrite depends on syntactic code structure rather than exact text.
- Add a concise English comment for a new function when its purpose or constraints are not evident from the code.
- Match existing formatting conventions for JSON, JSONC, TOML, and Markdown.
- Do not commit machine-specific values or secrets.
- Maintain AI skill definitions in external apm package repositories by default. In this repository, keep only `dotfiles/ai/apm/apm.yml` dependencies and `dotfiles/ai/apm/apm.lock.yaml`.
- When suggesting an interactive CLI, recommend launching it inside `tmux` first.

## Verification Rules

Use the [verification guide](docs/operations.md#検証用ツールと-ci) for the required tools and change-specific checks.

- Documentation only: check formatting and affected links; deployment tests are unnecessary.
- Code or configuration changes: use `MISE_ENV=ci mise run check` for full static checks. Run `MISE_ENV=ci mise run format` when formatting is needed.
- Setup, migrations, shell startup, PATH, or published commands: also run `MISE_ENV=ci mise run test-deployment` in the affected target OS. Use the isolated tests, not a real installation, for automated verification.
- Plugin, provider, and runtime configuration in Neovim: run `:checkhealth` in an appropriate test environment.

CI runs `mise run check-ci` on Ubuntu only. It does not run the full checks, deployment tests, or macOS jobs. For macOS-specific manual verification and Bun/APM operations, follow the relevant runbook; do not modify the user's environment just to test a change.

## Documentation Rules

- When adding new setup instructions, update both `README.md` and `README-ja.md`.
- When adding new repository-wide design principles, update `docs/`.
- When adding new Neovim rules, update `dotfiles/editors/nvim/docs/` and its index.
- When agent-facing reference paths change, update both `AGENTS.md` and `AGENTS-ja.md`.

## Language Versions

When generating or editing prose in this repository, check whether an English Markdown file and a corresponding Japanese `*-ja.md` file cover the same content. When a counterpart exists, update both files in the same change to keep them aligned.

The Japanese counterpart of an English Markdown file is the `*-ja.md` file in the same directory.

Keep both versions equivalent in meaning, but ensure each reads naturally in its own language. The Japanese file does not need to be a mechanical line-by-line translation as long as it preserves the original intent.

This applies especially to:

- `README.md` and `README-ja.md`
- `AGENTS.md` and `AGENTS-ja.md`

## Notes

- `README.md` and `AGENTS.md` are written in English.
- `README-ja.md`, `AGENTS-ja.md`, and documents under `docs/` directories are written in Japanese by default.
- Keep `AGENTS.md` concise as a lightweight entry point, avoiding unnecessary bloat.
