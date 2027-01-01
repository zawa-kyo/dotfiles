# 運用と確認

## 目的

変更内容や影響範囲に応じた適切な動作確認・検証手順をまとめます。

## 基本方針

- 影響範囲が局所的な変更では、対象に近い最小限の検証を行う
- セットアップ処理や PATH、配備宣言に関わる変更では、全体の静的検査と対象 OS での配備テストを実行する
- 実際のホームディレクトリへ反映する前に、状態確認 (status) または dry-run による事前検証を行う
- ドキュメントのみの修正では書式とリンクを確認し、配備テストは実行しない

## 検証用ツールと CI

ローカルの全体検査と配備テストには、リポジトリのルートで検証用 profile を有効にします。必要なツールは [`.mise/config.ci.toml`](../.mise/config.ci.toml) と [`.mise/mise.ci.lock`](../.mise/mise.ci.lock) で管理します。標準の Linux bootstrap やグローバル設定に検証用ツールを加える必要はありません。 `test-cli` に必要な `rg` は共通ツールです。検証用 profile には含まれないため、以下を実行する前に `rg --version` で使えることを確認してください。

```sh
MISE_ENV=ci mise install --locked
MISE_ENV=ci mise run check
MISE_ENV=ci mise run test-cli
MISE_ENV=ci mise run test-deployment
```

検証用ツールの取得に失敗した場合は、エラーの原因を解消してから、失敗したツールだけを再試行できます（例: `MISE_ENV=ci mise install --locked neovim`）。実際の端末への bootstrap は不要です。

| 確認                       | 対象                                                                                                                          | 実行環境                                     |
| -------------------------- | ----------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------- |
| `mise run check-ci`        | 軽量な静的検査。ShellCheck、Bash/Zsh の書式・構文、TOML・Lua の書式、追跡ファイルの空白・競合マーカー・端末固有パス、Gitleaks | GitHub Actions の Ubuntu 24.04 x64           |
| `mise run check`           | 全体の静的検査。軽量検査に加え Prettier、gofmt、go vet                                                                        | Linux / macOS のローカル検証環境             |
| `mise run test-deployment` | 配備、移行、再実行、復旧の動作                                                                                                | Linux / macOS のローカル検証環境 (一時 HOME) |

GitHub Actions は利用枠を抑えるため、Go・Node の導入や配備テスト、macOS ジョブを行いません。Bash のみの Linux では Zsh は必須でなく、利用可能な環境で Zsh の実構文検査も実行します。CI の成功は配備後の動作や macOS の実行時互換性を保証しません。変更に関連する各 OS のローカル検証結果を区別して記録します。

Linux でこのリポジトリにコミットするとき、hk の pre-commit hook にも検証用ツールが必要です。標準の Linux 環境へ追加する代わりに、検証 profile のツールを有効にした環境（`MISE_ENV=ci mise exec -- git commit ...`）でコミットします。

## 変更種別ごとの確認

### ドキュメントのみ

- 対象ファイルの書式と変更したリンクを確認する（Markdown の場合、たとえば `MISE_ENV=ci mise exec -- prettier --check README.md`）

### Go 製の CLI

`mise run test-cli` は `cmd/` と `internal/` のテストを実行します。`reveal-actions` の探索テストには共通ツールの `rg` が必要です。fzf との接続を変更したら、端末で `mise run smoke-cli` も実行します。実物の fzf が空白を含むパスを自動選択し、代替エディタがそのパスを一つの引数として受け取ることを確認します。

### Neovim 設定

- Lua やフォーマッタ対象ファイルを変更した場合は `MISE_ENV=ci mise run format` を実行する
- プラグイン、provider、runtime 設定を変更した場合は適切な検証環境の `nvim` 内で `:checkhealth` を実行する

`mise run upgrade-nvim-plugins` は、シェルの `NVIM_APPNAME` にかかわらず、このリポジトリの `nvim` 構成だけを更新します。プラグインのビルドに失敗したら、原因を解消し、同じ `nvim` 構成で `:Lazy build <plugin>` を実行して結果を確認してください。同じコミットでは、更新タスクを再実行してもビルドが再試行されないことがあります。また、固定版の lazy.nvim がエラーとして記録しない無出力のビルド失敗は、このタスクの終了コードには反映されません。

### シェルスクリプト、タスク、端末設定

- `MISE_ENV=ci mise run check` を実行する。シェルだけを確認する場合は `MISE_ENV=ci mise run check-shell` も利用できる
- セットアップ、移行、シェル起動、PATH、公開コマンド、配備宣言に関わる場合は `MISE_ENV=ci mise run test-deployment` も実行する

### Bun (macOS)

- ラッパーの移行や既存リンクの保護は隔離環境の配備テストで確認する
- 実際の導入を確認する場合に限り、検証用の端末で `mise run install-bun` を実行し、`bunx --version`、リポジトリ内に `setup/bun/node_modules/` が生成されていないことを確認する

### APM (macOS)

- 移行や lock 取り込みの安全性は隔離環境の配備テストで確認する
- 実際の更新と復旧は [AI ツールと apm](./ai-tools.md#更新の失敗と復旧) の手順に従う

### mise

- グローバル設定の `auto_update = true` により standalone 版を定期的に自動更新する
- standalone 版を手動で更新する場合は `mise self-update` を使う
- 削除前には `mise implode --dry-run` で対象を確認する

> [!NOTE]
> 対話 Zsh では、プロンプトを表示するたびに `mise hook-env` が実行されないよう、mise が登録する `precmd` フックを解除しています。`chpwd` フックは維持されるため、ディレクトリを移動した際は移動先の設定が反映されます。同一ディレクトリ内で `mise.toml` などを編集した場合は自動反映されないため、`cd .` を実行するか、`eval "$(mise hook-env --force -s zsh)"` で手動更新してください。

### Homebrew

`setup/homebrew/Brewfile` は端末のインストール履歴ではなく、複数の Mac で共有したいパッケージの宣言です。

- **導入**: `mise run install-brew` は `brew bundle install --no-upgrade` で不足分を導入します。`--no-upgrade` は既存パッケージの一括更新を避ける指定で、依存関係のバージョン固定ではありません。bootstrap からは実行しません。
- **更新**: `mise run upgrade-brew` は通常の `brew upgrade` と同じ範囲を更新します。Brewfile にないパッケージも更新対象になり得ますが、Brewfile には追加しません。
- **確認**: 宣言した依存が揃っているかは `brew bundle check --file=setup/homebrew/Brewfile` で確認します。

端末側の変更を取り込みたいときだけ、リポジトリのルートで次の差分を手元で確認します。差分がある場合、`diff` の終了コードは 1 です。

```sh
brew bundle dump --file=- | diff -u setup/homebrew/Brewfile -
```

共有したい項目だけを Brewfile に手で追記します。端末専用のパッケージや非公開 tap が含まれることがあるため、出力全体をコミットしたり PR に貼り付けたりしません。

## 配備状態の確認

実際のホームディレクトリを変更することなく、現在の配備状態を事前に確認できます。

```sh
mise bootstrap dotfiles status
mise bootstrap dotfiles status --missing
mise bootstrap dotfiles apply --dry-run
```

`status` は各配備先の状態を表示します。`status --missing` は不足や不一致がある場合にエラー終了します。`apply --dry-run` は、適用時に行われる変更内容や競合を確認するために使用します。

確認後に宣言されたリンクとコピーを反映します。

```sh
mise bootstrap dotfiles apply --yes
```

競合発生時の挙動については、[mise bootstrap 設計](./bootstrap-design.md#競合の扱い) を参照してください。競合を一括上書きする `--force` オプションは、通常の運用では使用しません。

実際の apply では配備前の移行・保護処理も動きます。dry-run はこの hook を実行しません。実行時の `~/.apm/apm.lock.yaml` に管理元との差分があると、別の配備先を指定した apply でも停止します。差分を確認して[復旧手順](./ai-tools.md#更新の失敗と復旧)に従い、取り込みまたは退避によって解消した後で再実行してください。

## 配備処理のテスト

`MISE_ENV=ci mise run test-deployment` は Go による結合テストを毎回実行します（キャッシュを利用したスキップは行いません）。一時的な `HOME` ディレクトリと専用の状態ディレクトリを使用し、実際の mise コマンドによるリンクとコピーの配備、競合処理、再実行時の冪等性、OS 別宣言の分岐、APM および Bun のデータ移行を検証します。テストは Homebrew や APM の実更新、外部プラグインの一括導入を行わず、利用者の実環境を変更しません。

配備や移行に関わる Go のコードを変更した場合は、データ競合や静的解析のチェックも実行します。

```sh
MISE_ENV=ci mise exec -- go test -race ./tests
MISE_ENV=ci mise exec -- go vet ./...
```

## dotfiles の配備を解除する場合

解除対象を dry-run で事前に確認してから実行します。

```sh
mise bootstrap dotfiles unapply --dry-run
mise bootstrap dotfiles unapply --yes
```

`unapply` は、現在の `[dotfiles]` 宣言とファイルシステムの状態に基づき、mise が管理中と判定できる対象のみを削除します。`symlink-each` の配備先にある管理外のファイルはそのまま残ります。配備後に内容が編集された `copy` ファイルが存在する場合、ユーザーの変更を保護するために操作全体が中断されます。差分を確認し、必要な変更を配備元に反映するか、安全な場所へ退避してから一致するコピーに戻します。APM の lock については[復旧手順](./ai-tools.md#更新の失敗と復旧)に従い、更新の成功が確認できた場合だけ取り込んでください。変更済みのファイルまで強制削除する `--force` は、通常の初期化には使用しません。

この操作は管理元と一致するリンク・コピーを解除するもので、bootstrap 全体のロールバックではありません。導入されたツール本体・パッケージ・生成データ・ユーザーの秘密鍵は保持されます。なお、hk によるグローバルな Git hook 設定は `.gitconfig` の配備に含まれているため、`.gitconfig` を解除すると hook も自動的に無効化されます。dotfiles を再配備する場合は `mise bootstrap dotfiles apply --yes`、セットアップ全体を再実行する場合は `mise bootstrap --yes` を実行します。

`[dotfiles]` から特定の項目を削除する場合は、宣言を削除する前に対象パスを指定して配備を解除します。

```sh
mise bootstrap dotfiles unapply --dry-run ~/.zshrc
mise bootstrap dotfiles unapply --yes ~/.zshrc
```

生成データの移行を伴う変更では、単純な `unapply` だけでは対応できません。データを適切に退避し、本リポジトリが作成したファイルのみを安全に変更する migration スクリプトを用意します。

## フォーマットと全体確認

```sh
MISE_ENV=ci mise run format
MISE_ENV=ci mise run check
```

`mise run format` は Go、Lua、Shell、JSON、JSONC、Markdown、YAML、TOML を対象に自動整形を行います。`mise run check` は hk を起点として各フォーマッタ、`go vet`、ShellCheck、Gitleaks、Git の差分などを網羅的に検査します。Git pre-commit hook ではステージ済みのファイルを対象とし、手動実行時は追跡対象ファイル全体を検査します。生成される Tinycast 設定と lockfile は Prettier による自動整形・書式検査の両方から除外します。

## ドキュメント更新の判断基準

- セットアップや利用手順が変わる場合:
  - `README.md` と `README-ja.md`
- リポジトリ全体の設計原則が変わる場合:
  - `docs/`
- サブシステム固有の詳細規約が変わる場合:
  - 実装に近いポリシーファイル
- エージェントの参照先が変わる場合:
  - `AGENTS.md` と `AGENTS-ja.md`
