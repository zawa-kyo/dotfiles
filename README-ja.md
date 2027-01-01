# dotfiles

エディタ、ターミナル、CLI ツール、ローカルの開発ツールチェーンを管理する dotfiles リポジトリです。

- [English README](./README.md)
- [ドキュメント目次](./docs/README.md)（設計方針や運用手順）
- [エージェント向けガイド](./AGENTS-ja.md)（コーディングエージェント向けの規約と参照先）

## 対応環境

| 領域                 | macOS (arm64)                                   | Linux (x64)                                              |
| -------------------- | ----------------------------------------------- | -------------------------------------------------------- |
| シェルと CLI         | Zsh、mise、共通 CLI ツール                      | SSH 接続の Bash、任意の Zsh、mise、共通 CLI ツール       |
| エディタとターミナル | Neovim、VS Code、Zellij、デスクトップ端末アプリ | Neovim、Zellij                                           |
| AI とローカルツール  | APM、Bun、fnox のセットアップ                   | 共通設定の配備のみ（ランタイムや依存の導入は標準対象外） |
| デスクトップツール   | Karabiner-Elements、Homebrew、macOS 固有ツール  | 対象外                                                   |

Linux の基準環境は Ubuntu 24.04 x64 です。lock ファイルには Linux arm64 のエントリも含まれますが、実機での動作は検証していません。詳細は[対応範囲](./docs/architecture.md#対応範囲)を参照してください。

## セットアップ

### macOS

リポジトリをクローンし、standalone 版の `mise` を `~/.local/bin/mise` に導入します。

```sh
git clone https://github.com/zawa-kyo/dotfiles.git
cd dotfiles
curl -fsSL https://mise.run | sh
```

Homebrew で導入した `mise` から移行する場合は、ログインシェルを再起動し、`/opt/homebrew/bin/mise` が使われなくなったことを確認します。

```sh
exec zsh -l
mise --version
```

リポジトリを信頼済みにし、配備内容をプレビューした上でセットアップを実行します。

```sh
~/.local/bin/mise trust
~/.local/bin/mise bootstrap dotfiles apply --dry-run
~/.local/bin/mise bootstrap --yes
```

`mise bootstrap` は、両 OS 共通で宣言済みのシンボリックリンクと管理コピーを配備し、共通の mise 管理ツールを導入して Git hook の設定を反映します（`hk` は Git 2.54 以降が必要で、`hk.pkl` のないリポジトリでは何もせず終了します）。macOS ではこれらに加え、ローカル開発ツールと検証用ツール、fnox と age 鍵、APM 管理スキル、Bun グローバル環境も導入します。

`mise run install` は `mise bootstrap` の互換エイリアスです。どちらのコマンドも Homebrew パッケージは導入しないため、macOS で Brewfile の不足分を入れるには `mise run install-brew`、導入済みパッケージを更新するには `mise run upgrade-brew` を実行してください。どちらのタスクも共有の `setup/homebrew/Brewfile` は変更しません。

### Linux (SSH 接続)

ディストリビューションのパッケージマネージャーで `git`、`bash`、`curl`、C コンパイラ、`make` を導入してから、セットアップスクリプトを取得して内容を確認した上で実行します。

```sh
curl -fsSLo bootstrap-linux.sh https://raw.githubusercontent.com/zawa-kyo/dotfiles/HEAD/setup/bootstrap-linux.sh
less bootstrap-linux.sh
bash bootstrap-linux.sh
```

このスクリプトは、`~/.local/bin/mise` がなければ standalone 版の `mise` を導入し、`ghq get` で `~/Git/ghq/github.com/zawa-kyo/dotfiles` にクローンします。配備内容をプレビューしたあと、`mise bootstrap` を実行するか確認します。

- **競合が起きた場合：** プレビューで `~/.bashrc`、`~/.gitconfig`、`~/.config/nvim` など既存のファイルやディレクトリとの競合が見つかると、適用前に停止します。現在の設定を残す場合はそのまま終了してください。このリポジトリの設定を使う場合は、競合するパスを退避してからスクリプトを再実行してください。既存のシンボリックリンクもリンク先が変わる場合があるため、プレビューで確認してください。
- **再実行する場合：** 2 回目以降は `origin` を確認した上で既存のクローンを再利用します。新しいコミットを反映したい場合は、`git status` で変更を確認して自分で更新してからスクリプトを再実行してください。
- **Linux 版の範囲：** 共通のシェルとエディタのツールのみを導入します。Neovim の言語サーバーやフォーマッタは必要なときに自動で入り、SSH 接続時のヤンクは Neovim レジスタに保存されます。Zsh の導入は任意です（配備済みの設定を使う場合は Zsh を入れて `zsh -l` を実行します）。ログインシェルは変更しません。

#### 新しい Bash セッションで mise を使う

Linux では、bootstrap が `~/.bashrc` を[リポジトリの Bash 設定](./dotfiles/shell/terminal/bashrc.bash)にリンクします。既存の `~/.bashrc` が通常ファイルなら、内容を確認し、未使用の名前に退避してから適用してください。ファイル全体を管理するため、古いファイルへの `source` の追記は不要です。macOS の `~/.bashrc` は管理しません。

対話 Bash では `~/.local/bin` を `PATH` に追加し、mise を有効にして `ghq` などの管理ツールと共通環境変数を読み込んでから、インストール済みの Starship を初期化します。非対話シェルでは何もしません。

非ログインの対話 Bash は `~/.bashrc` を読み込みます。ログイン Bash は `~/.bash_profile`、`~/.bash_login`、`~/.profile` の順で最初に見つかった読み取り可能なファイルだけを読み込みます。そのファイルから `~/.bashrc` をまだ読み込んでいない場合は、既存のファイルに次を追記してください。新しく `~/.bash_profile` を作ると、それまで読まれていた `~/.profile` が無視されるため注意してください。

```sh
case $- in
  *i*) [ -n "${BASH_VERSION:-}" ] && [ -r "$HOME/.bashrc" ] && . "$HOME/.bashrc" ;;
esac
```

新しい対話 Bash を開き、`ghq --version`、`command -v nvim`、`printf '%s\n' "$DIR_TODO_NOTES"` を確認します。非対話の SSH では rc ファイルの読み込みに頼らず、`ssh host '~/.local/bin/mise exec -- nvim --version'` のように呼び出してください。

### セットアップ後の確認

新しいシェルを開き、リポジトリ内で `~/.local/bin/mise bootstrap dotfiles status --missing` を実行します。不足や不一致が表示された場合や、プレビューが通ったのに適用が失敗した場合は、再試行する前に[配備状態の確認](./docs/operations.md#配備状態の確認)を確認してください。

### 移行と削除

- **Homebrew 版 `mise` からの移行 (macOS)：** standalone 版の動作確認が終わったら、`brew uninstall mise` で Homebrew 版を削除します。
- **旧 Linux スクリプト (`~/git/ghq`) からの移行：** 大文字と小文字を区別するファイルシステムでは旧クローンが `~/git/ghq` に残ります。`~/Git/ghq` へ切り替える前に、ローカルの変更が残っていないか確認してください。
- **standalone 版 `mise` の削除：** 削除対象をプレビューしてから `mise implode` を実行します。`--config` を付けない限り `~/.config/mise` は残ります。

  ```sh
  mise implode --dry-run
  mise implode
  ```

## よく使うコマンド

| コマンド                                    | 用途                                                                        |
| ------------------------------------------- | --------------------------------------------------------------------------- |
| `mise bootstrap`                            | 標準のローカルセットアップを実行する                                        |
| `mise bootstrap dotfiles status`            | ファイルを変更せずに配備先の状態を確認する                                  |
| `mise bootstrap dotfiles apply --dry-run`   | dotfiles の変更内容と競合をプレビューする                                   |
| `mise bootstrap dotfiles apply --yes`       | 宣言されたリンクと管理コピーを適用する                                      |
| `mise bootstrap dotfiles unapply --dry-run` | 管理対象の dotfiles の解除内容をプレビューする                              |
| `mise bootstrap dotfiles unapply --yes`     | 管理元と一致するリンクとコピーの配備を解除する                              |
| `mise self-update`                          | standalone 版の mise を最新版に更新する                                     |
| `MISE_ENV=ci mise run format`               | 追跡対象ファイルをローカルで整形する                                        |
| `MISE_ENV=ci mise run check`                | リポジトリ全体の静的検査をローカルで実行する                                |
| `mise run install-brew`                     | macOS で Brewfile の不足分を導入する                                        |
| `MISE_ENV=ci mise run test-deployment`      | 一時的なホームディレクトリで bootstrap と復旧をテストする                   |
| `mise run --continue-on-error upgrade`      | mise 管理ツールと Neovim を更新する（macOS では apm、Bun、Homebrew も更新） |
| `mise tasks`                                | 利用可能な mise タスクを一覧表示する                                        |

- **公開 CLI コマンド：** セットアップ時に `bin/` 配下のスクリプトを `~/.local/bin` へリンクします。Git 操作やタスク検索など、日常作業向けの小さな CLI ツールが入っています。
  `reveal-actions [DIR ...]` は、カレントディレクトリまたは指定したディレクトリ配下の `todo.txt` を再帰検索し、親ディレクトリ名を強調します。プレビューには bat 内蔵の Todo.txt 構文定義を使い、画面が狭い場合は一覧の下に表示します。検索には ripgrep（`rg`）を使い、`.git` と `.gitignore` に一致するパスを除外します。Enter で Neovim を開きます。`-t` または `--tuxedo` を付けると Enter で Tuxedo を開きます。Ctrl-E は常に Neovim、Ctrl-T は常に Tuxedo、Esc はキャンセルです。Zsh では `ra` と `ran` が `reveal-actions-with-neovim`、`rat` が `reveal-actions-with-tuxedo`、`st` が mise 用の `search-task` に展開されます。両 OS とも bootstrap が Go を用意してビルドします。ビルド済み CLI の起動には Go は不要です。Go のソース変更後は `mise run build-cli` と `mise run test-cli` を実行してください。一覧選択からエディタ起動まで確かめるには、端末で `mise run smoke-cli` を実行します。
- **自動更新の抑制：** グローバルな mise 設定では `auto_update = true` を有効にしており、該当する対話コマンドの実行前に新しいリリースを確認します。一時的に止めたい場合は `MISE_AUTO_UPDATE=false` を指定してください。
- **CI とローカル検査の違い：** GitHub Actions は Ubuntu 上で軽量な静的検査（`mise run check-ci`）だけを実行し、配備テストや macOS ジョブは実行しません。全体の静的検査と隔離環境での配備テストには、ローカルで `MISE_ENV=ci` を使います。ツールの導入と Git hook の前提条件は[検証用ツールと CI](./docs/operations.md#検証用ツールと-ci)を参照してください。

## 運用ワークフロー

### Git worktree (Worktrunk)

`ghq` でクローンしたリポジトリの worktree は Worktrunk で管理します。新しい worktree は元のリポジトリと同じ階層に作られ、worktree を削除してもブランチは残ります。

| コマンド               | 用途                                              |
| ---------------------- | ------------------------------------------------- |
| `wt switch --branches` | worktree またはローカルブランチを選んで切り替える |
| `wt switch --remotes`  | リモートブランチも含めて切り替え先を選ぶ          |
| `wt list`              | worktree とその状態を一覧表示する                 |
| `wt remove`            | ブランチを残したまま現在の worktree を削除する    |

### APM スキル (macOS)

`mise run upgrade-apm` は配備済みスキルを更新し、生成された lock ファイルをリポジトリに取り込みます。取り込みだけに失敗した場合は、更新成功時に表示されたリビジョンを控え、`mise run capture-apm-lock` を実行してください。再更新せずに差分だけを確認できます。

実行環境の lock ファイルとリポジトリ側の lock ファイルに差分があると、無関係なファイルを対象にしていても `mise bootstrap dotfiles apply` は停止します。差分を破棄して進めず、[更新の失敗と復旧](./docs/ai-tools.md#更新の失敗と復旧)を確認してください。

### Bun グローバルパッケージ (macOS)

Bun のグローバル環境で使う `package.json`、`bun.lock`、`bunfig.toml` は `setup/bun/` で管理しています。`mise run install-bun` はこれらを `~/.bun/install/global` へコピーしてから依存を導入するため、`node_modules/` がリポジトリに入りません。`mise run upgrade-bun` は `~/.bun/install/global` で依存を更新し、更新後のマニフェストと lock ファイルを `setup/bun/` へ書き戻します。

### fnox によるローカルシークレット管理 (macOS)

macOS の bootstrap は、端末ごとに `~/.config/fnox/config.toml` と age 鍵 `~/.config/fnox/age.txt` を作成します。設定では `local` age プロバイダーと `env = "exec"` を定義しており、`fnox exec` 経由で起動したコマンドにだけ復号した秘密情報を環境変数として渡します。

設定ディレクトリは `FNOX_CONFIG_DIR`、`$XDG_CONFIG_HOME/fnox`、`~/.config/fnox` の順で解決します。`mise run init-fnox` を再実行しても、既存の鍵や設定ファイルは上書きされません。ただし、`config.toml` があるのに `age.txt` が見つからない場合は、元の鍵の復元や設定の確認ができるよう処理を中断します。

鍵と設定ファイルは Git に含めず、安全な場所にバックアップしてください（`age.txt` を失うと暗号化した値を復号できなくなります。仕事用端末では勤務先が認めた保存先を使ってください）。私用端末と仕事用端末で鍵や秘密情報を共有せず、各端末の bootstrap 後に必要な値を登録してください。

```sh
# シェル履歴に残らないよう、非表示プロンプトから秘密情報を登録する
fnox set GITHUB_TOKEN --global --provider local

# 復号した秘密情報を環境変数に渡してコマンドを実行する
fnox exec -- gh auth status

# 不要になった秘密情報を削除する
fnox remove FNOX_DEMO --global
```

`~/.config/local` から移行するときは、値を 1 件ずつ登録し、呼び出し元を `fnox exec` 経由に切り替えて動作を確認してから平文の定義を削除してください。

## リポジトリ構成

| パス        | 役割                                             |
| ----------- | ------------------------------------------------ |
| `dotfiles/` | ホームディレクトリへ配備する設定                 |
| `bin/`      | `~/.local/bin` へ公開する単独実行 CLI コマンド   |
| `libexec/`  | 公開コマンドが使う内部の補助スクリプト           |
| `setup/`    | 環境構築用の定義、スクリプト、マイグレーション   |
| `tests/`    | 一時的なホームディレクトリを使う Go の結合テスト |
| `docs/`     | リポジトリ全体の設計と運用ポリシー               |
