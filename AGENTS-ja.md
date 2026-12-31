# エージェント向けガイド

`AGENTS-ja.md` は、コーディングエージェントを適切なドキュメントへ案内し、リポジトリ全体で守るべき規約をまとめた入口である。詳細な手順や背景説明はこのファイルに書かず、利用者向けの手順は [README-ja.md](./README-ja.md)（英語版は [README.md](./README.md)）、リポジトリ全体の設計は [docs/](./docs/README.md)、サブシステム固有の規約は実装の近くに配置する。

## ドキュメント案内

- [README.md](./README.md)（[日本語版](./README-ja.md)）：セットアップ、日常的な運用、よく使うコマンド、リポジトリ構成
- [docs/README.md](./docs/README.md)：リポジトリ全体およびツール別の設計ドキュメント目次

### 変更対象ごとの参照先

| 変更対象                                                | 最初に参照する資料                                                                                                                                                 |
| ------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `mise.toml`、`.mise/`、`setup/`、`dotfiles/tools/mise/` | [アーキテクチャ](./docs/architecture.md)、[bootstrap 設計](./docs/bootstrap-design.md)、[運用と確認](./docs/operations.md)                                         |
| `bin/`、`libexec/`、`dotfiles/shell/`                   | [コマンドモデル](./docs/command-model.md)、省略入力は[省略入力の命名ポリシー](./docs/abbreviation.md)、シェル変更は[シェルガイド](./dotfiles/shell/docs/README.md) |
| `setup/homebrew/`、`setup/bun/`                         | [運用と確認](./docs/operations.md) と [README-ja.md](./README-ja.md) の該当箇所                                                                                    |
| `dotfiles/ai/`、APM の移行または更新タスク              | [AI ツールと apm](./docs/ai-tools.md)                                                                                                                              |
| `dotfiles/editors/nvim/`                                | [Neovim ドキュメント目次](./dotfiles/editors/nvim/docs/README.md)                                                                                                  |

## 編集ルール

- インデントは 2 スペースを基本とし、Lua コードは `.stylua.toml` に従う。JSON、JSONC、TOML、Markdown は既存の書式に合わせる。
- シェルスクリプトは既存のスタイルに合わせ、実用上無理のない範囲で POSIX 準拠を保つ。
- 文字列検索には `rg`、構文構造に基づく検索や置換には `ast-grep` を使う。
- `fzf` を使うスクリプトは [コマンドモデル](./docs/command-model.md) の共通化方針に従う。
- 新しい関数の目的や制約がコードから読み取りにくい場合は、簡潔な英語コメントを付ける。
- マシン固有の値や機密情報はコミットしない。
- AI スキル本体は原則として外部の apm パッケージリポジトリで管理し、このリポジトリには `dotfiles/ai/apm/apm.yml` と `dotfiles/ai/apm/apm.lock.yaml` のみを置く。
- 対話型 CLI の利用を提案する場合は、まず `tmux` 内での起動を推奨する。

## 検証ルール

必要なツールや手順の詳細は [検証用ツールと CI](./docs/operations.md#検証用ツールと-ci) を参照する。

- **ドキュメントのみ：** 書式と変更したリンクを確認する。配備テストは不要。
- **コードまたは設定：** `MISE_ENV=ci mise run check` を実行する。整形が必要な場合は `MISE_ENV=ci mise run format` を使う。
- **セットアップ、移行、シェル起動、PATH、公開コマンド：** 対象 OS で `MISE_ENV=ci mise run test-deployment` も実行する。自動検証には実環境ではなく隔離環境のテストを使う。
- **Neovim のプラグイン、provider、runtime 設定：** 適切な検証環境で `:checkhealth` を実行する。

CI は Ubuntu 上で `mise run check-ci` のみを実行し、全体の静的検査、配備テスト、macOS のジョブは実行しない。macOS 固有の手動確認や Bun と APM の操作は運用手順に従い、検証のためだけに利用者の実環境を変更しない。

## ドキュメントの更新ルール

`AGENTS-ja.md`（および `AGENTS.md`）は簡潔な入口として保ち、`README.md` や `docs/` の内容を重複させない。

### 更新先の対応

- 利用者向けのセットアップや利用手順：`README.md` と `README-ja.md`
- リポジトリ全体の設計原則：`docs/`
- Neovim の規約：`dotfiles/editors/nvim/docs/` とその目次
- エージェント向けの参照先やリポジトリ全体の規約：`AGENTS.md` と `AGENTS-ja.md`

### 言語と同期

- `README.md` と `AGENTS.md` は英語で書き、`README-ja.md`、`AGENTS-ja.md`、および `docs/` 配下は原則として日本語で書く。
- 英語の Markdown ファイルと同じディレクトリに `*-ja.md` がある場合は、同じ変更の中で双方を更新して整合を保つ（特に `README.md` と `README-ja.md`、`AGENTS.md` と `AGENTS-ja.md`）。
- 両言語版で意味を一致させつつ、機械的な逐語訳は避けてそれぞれの言語として自然な表現にする。
