# シェル環境設計・運用ガイド

## 目的

Zsh の起動順序と、Zsh・Bash で共有する環境設定の役割をまとめます。macOS は Zsh、Linux の SSH 利用は Bash を基準とします。

## 主要構成

| ディレクトリ / ファイル    | 役割                            |
| -------------------------- | ------------------------------- |
| `dotfiles/shell/terminal/` | Bash・Zsh の起動設定            |
| `dotfiles/shell/sheldon/`  | Sheldon の設定 (`plugins.toml`) |
| `dotfiles/shell/starship/` | Starship の設定およびテーマ定義 |

## 共通の環境設定

`DIR_*`、`EDITOR`、`GHQ_ROOT` などのシェルに依存しない変数は [グローバル mise の env.toml](../../tools/mise/conf.d/env.toml) で管理します。`~/.local/bin` を PATH に加えるだけではこれらの変数や mise 管理ツールは有効になりません。対話 Bash での有効化とログイン Bash の読み込み方法は [README の Linux 手順](../../../README-ja.md#新しい-bash-セッションで-mise-を使う) を参照してください。非対話 SSH では `~/.local/bin/mise exec -- ...` を利用します。Linux の `~/.bashrc` は dotfiles で管理し、ログインプロファイルは管理しません。

## Zsh の起動順序

Zsh の設定ファイルは次の順序で読み込まれます。

1. `.zshenv`: すべての Zsh セッションで読み込み。`LANG`、`TZ`、`~/.local/bin` の PATH、共通ログ関数を設定
2. `.zprofile`: ログインシェルで読み込み。macOS の場合のみ Homebrew の環境を設定
3. `.zshrc`: 対話シェルで読み込み。standalone mise を有効化した後、Sheldon、Starship、補完などの対話設定を反映
4. `.zlogin`: ログイン完了時に読み込み。現在はログ出力のみ

## VS Code から Tuxedo を開く

macOS では、[キーバインド](../../editors/vscode/keybindings.jsonc) と [ユーザータスク](../../editors/vscode/tasks.jsonc) を一緒に配備します。`todo.txt` の編集中に `Cmd+Shift+T` を押すと、`Open in Tuxedo` が現在のファイルを開きます。各プロジェクトにタスクを定義する必要はありません。

`process` タスクは Zsh を起動しないため、mise の shim を `${userHome}/.local/share/mise/shims/tuxedo` で直接指定します。これにより、ほかのタスクや統合ターミナルの PATH を変更せずに済みます。mise の shims の保存先を変更した場合は、ユーザータスクの `command` も合わせて変更してください。

## パフォーマンスと最適化

- 対話 Zsh では mise が既定で登録する `precmd` フックを解除し、ディレクトリ移動時 (`chpwd`) に環境を更新します。同一ディレクトリ内で mise 設定を変更した場合の手動更新は [運用手順](../../../docs/operations.md#mise) を参照してください。
- Bash はこの Zsh 固有の処理や Sheldon のプラグインを前提としません。
