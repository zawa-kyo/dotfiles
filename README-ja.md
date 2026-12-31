# 🚀 dotfiles

エディタ、ターミナル、CLI ツール、ローカルツールチェーンを管理する dotfiles リポジトリです。

この README では、初回セットアップと日常的によく使うコマンドをまとめています。
設計方針や運用の詳細は[ドキュメント目次](docs/README.md)、エージェント向けの案内は[AGENTS-ja.md](AGENTS-ja.md)を確認してください。

## 管理対象

| 領域               | macOS (arm64)                                        | Linux (x64)                                                         |
| ------------------ | ---------------------------------------------------- | ------------------------------------------------------------------- |
| シェル・CLI        | Zsh、mise、共通 CLI                                  | SSH 接続での Bash、任意の Zsh、mise、共通 CLI                       |
| エディタ・端末     | Neovim、VS Code、Zellij、デスクトップ端末アプリ      | Neovim、Zellij                                                      |
| AI・ローカルツール | APM、Bun、fnox のセットアップ                        | 共通の設定のみ配備。APM、Bun、fnox の導入は標準セットアップの対象外 |
| デスクトップ機能   | Karabiner-Elements、Homebrew などの macOS 固有ツール | 対象外                                                              |

Linux は Ubuntu 24.04 x64 を基準とします。Linux arm64 の lock が存在することと、実機での動作確認は区別します。詳細は[OS 別の対応範囲](docs/architecture.md#対応範囲)を参照してください。

## クイックスタート

### macOS

リポジトリをクローンして作業ディレクトリへ移動します。

```sh
git clone https://github.com/zawa-kyo/dotfiles.git
cd dotfiles
```

公式インストーラを使って standalone 版 `mise` の最新バイナリを導入します。バイナリは `~/.local/bin/mise` に配置されます。

```sh
curl -fsSL https://mise.run | sh
```

Homebrew 版から移行する場合は、standalone 版を導入したあとにシェルを再起動します。現在のシェル環境に `/opt/homebrew/bin/mise` を参照する設定が残っている場合があるためです。

```sh
exec zsh -l
mise --version
```

リポジトリを信頼済みにし、配備のプレビューで競合がないことを確認した上でセットアップを実行します。

```sh
~/.local/bin/mise trust
~/.local/bin/mise bootstrap dotfiles apply --dry-run
```

プレビューを確認し、問題がなければ適用して宣言されたツールを導入します。

```sh
~/.local/bin/mise bootstrap --yes
```

両 OS とも宣言された dotfiles（リンクと管理コピー）を配備し、共通の mise 管理ツールを導入して Git hook の設定を反映します。macOS ではさらに開発用・検証用ツール、fnox と age 鍵、APM 管理スキル、Bun グローバル環境を準備します。

hk の hook は Git の設定ベースの hook 機能を利用するため、Git 2.54 以降が必要です。`hk.pkl` が存在しないリポジトリでは何も実行されずに終了します。

`mise run install` は `mise bootstrap` の互換エイリアスとして残されています。
どちらのコマンドも Homebrew パッケージ自体のインストールは行いません。macOS では、Brewfile の不足分を導入するには `mise run install-brew`、インストール済みのパッケージを更新するには `mise run upgrade-brew` を使います。どちらのタスクも共有の Brewfile は書き換えません。

以前の環境で Homebrew 経由で mise をインストールしていた場合は、standalone 版の導入後に Homebrew 版をアンインストールします。

```sh
brew uninstall mise
```

standalone 版のバイナリや mise が管理するデータを削除する場合は、対象を確認した上で `mise implode` を実行します。`--config` を指定しない限り、`~/.config/mise` は保持されます。

```sh
mise implode --dry-run
mise implode
```

### Linux で SSH 接続して使う場合

先にディストリビューションのパッケージマネージャーで Git、Bash、curl、C コンパイラ、make を用意します。初回用スクリプトを取得し、内容を確認してから実行します。

```sh
curl -fsSLo bootstrap-linux.sh https://raw.githubusercontent.com/zawa-kyo/dotfiles/HEAD/setup/bootstrap-linux.sh
less bootstrap-linux.sh
bash bootstrap-linux.sh
```

スクリプトは `~/.local/bin/mise` に standalone 版 mise がなければ導入します。`ghq get` で `~/Git/ghq/github.com/zawa-kyo/dotfiles` にクローンし、配備のプレビューを表示してから `mise bootstrap` を実行するか確認します。

プレビューで `~/.gitconfig` や `~/.config/nvim` など、既存のファイルやディレクトリとの競合が報告されると、dotfiles の適用前に停止します。現在の設定を使い続ける場合は、そのまま終了してください。このリポジトリの設定を使う場合は、競合したパスを別の場所に退避し、スクリプトを再実行してプレビューを確認してください。既存のシンボリックリンクはリンク先が変わる場合があるため、あわせて確認してください。

Zsh の導入は任意です。配備された Zsh 設定を使う場合は、Zsh をインストールして `zsh -l` を実行してください。

以前のスクリプトは `~/git/ghq` を使っていました。大文字と小文字を区別するファイルシステムでは、以前のクローンはその場所に残ります。`~/Git/ghq` 側へ切り替える前に、以前のクローンにローカルの変更がないか確認してください。

再実行時は、`origin` を確認してから既存のクローンを使います。新しい版を適用する場合は、`git status` でローカルの変更を確認し、クローンを更新してからスクリプトを再実行してください。

Linux の bootstrap では共通のシェルとエディタに必要なツールを導入します。Neovim の言語サーバーやフォーマッタは必要なものを個別に導入します。SSH 接続中のヤンクは通常の Neovim レジスタを使います。既定のログインシェルは端末側で設定します。

#### 新しい Bash セッションで mise を使う

インストーラはログインシェルも Bash の設定ファイルも変更しません。Bash を使う場合、`~/.local/bin` を PATH に加えると `mise` 本体を呼べますが、管理ツールや `DIR_TODO_NOTES` などの環境変数はそれだけでは有効になりません。対話シェルで使いたい場合は、次を既存の `~/.bashrc` の対話用の部分に **一度だけ** 追加してください。

```bash
case ":$PATH:" in
  *":$HOME/.local/bin:"*) ;;
  *) export PATH="$HOME/.local/bin:$PATH" ;;
esac
eval "$(~/.local/bin/mise activate bash)"
```

非ログインの対話 Bash は `~/.bashrc` を読みます。ログイン時は `~/.bash_profile`、`~/.bash_login`、`~/.profile` の順で最初に見つかった読み取り可能なファイルだけを読みます。そこから `~/.bashrc` をまだ読んでいない場合は、既存のファイルに次を追加してください。新しく `~/.bash_profile` を作ると、それまで使われていた `~/.profile` が読まれなくなるので注意してください。

```sh
case $- in
  *i*) [ -n "${BASH_VERSION:-}" ] && [ -r "$HOME/.bashrc" ] && . "$HOME/.bashrc" ;;
esac
```

新しい対話 Bash で `command -v mise` に加えて `command -v nvim` と `printf '%s\n' "$DIR_TODO_NOTES"` を確認します。非対話 SSH ではシェル初期化を前提とせず、たとえば `ssh host '~/.local/bin/mise exec -- nvim --version'` と明示します。macOS の Zsh は従来の配備済み設定を使用します。

### セットアップ後の確認

新しいシェルを開き、リポジトリ内で `~/.local/bin/mise bootstrap dotfiles status --missing` を実行します。不足や不一致が表示された場合、またはプレビューに問題がなくても実際の適用が失敗した場合は、再実行する前に[配備・復旧手順](docs/operations.md#配備状態の確認)を確認してください。

## よく使うコマンド

| コマンド                                    | 用途                                                                          |
| ------------------------------------------- | ----------------------------------------------------------------------------- |
| `mise bootstrap`                            | 標準のローカルセットアップを実行する                                          |
| `mise bootstrap dotfiles status`            | ファイルを変更せずに、宣言された配備先の状態を確認する                        |
| `mise bootstrap dotfiles apply --dry-run`   | dotfiles の変更内容と競合を事前に確認する                                     |
| `mise bootstrap dotfiles apply --yes`       | 宣言されたリンクと管理コピーを反映する                                        |
| `mise bootstrap dotfiles unapply --dry-run` | dotfiles の配備解除を事前に確認する                                           |
| `mise bootstrap dotfiles unapply --yes`     | 管理元と一致するリンク・コピーの配備を解除する                                |
| `mise self-update`                          | standalone 版の mise を最新版に更新する                                       |
| `MISE_ENV=ci mise run format`               | Git の追跡対象ファイルをローカルで整形する                                    |
| `MISE_ENV=ci mise run check`                | リポジトリ全体の静的検査をローカルで実行する                                  |
| `mise run install-brew`                     | macOS で Brewfile の不足分をインストールする                                  |
| `MISE_ENV=ci mise run test-deployment`      | 一時的なホームディレクトリで bootstrap と復旧を検証する                       |
| `mise run --continue-on-error upgrade`      | mise 管理ツールと Neovim を更新する。macOS では apm、Bun、Homebrew も更新する |
| `mise tasks`                                | 利用可能な mise タスクを一覧表示する                                          |

`bin/` 配下のコマンドは、セットアップ時にグローバルへリンクされます。
ここには、Git 操作やタスク検索など、日常の作業で直接使う軽量な CLI ツールを配置しています。

配備されるグローバル mise 設定では、自動更新が有効になっています。mise は、通信を伴う対話的なコマンドの実行前に、新しいリリースがないか定期的に確認します。この確認を一時的に無効化したい場合は `MISE_AUTO_UPDATE=false` を指定します。

CI は Ubuntu 上で軽量な静的検査（`mise run check-ci`）だけを実行します。Linux と macOS の全体の静的検査と隔離環境での配備テストには、ローカルで検証用 profile を有効にします。CI では配備テストも macOS ジョブも自動実行しません。検証用ツールの導入と Git hook の前提条件は[検証手順](docs/operations.md#検証用ツールと-ci)を参照してください。

### APM の更新 (macOS)

`mise run upgrade-apm` はスキルを更新し、生成された lock をリポジトリに取り込みます。取り込みだけに失敗したら、更新成功時に表示された revision を控え、`mise run capture-apm-lock` で差分を確認します。依存の再更新は不要です。実行側の lock に差分がある間は、無関係なファイルを指定しても dotfiles の適用は停止します。差分を消さずに[復旧手順](docs/ai-tools.md#更新の失敗と復旧)を確認してください。

### Bun グローバルパッケージ (macOS)

Bun のグローバル環境で使う `package.json`、`bun.lock`、`bunfig.toml` は `setup/bun/` で管理します。
`mise run install-bun` はこれらのファイルを `~/.bun/install/global` へコピーした上で依存関係をインストールするため、生成される `node_modules/` がリポジトリ内に混入することはありません。
`mise run upgrade-bun` は実行用ディレクトリで依存関係を更新し、更新されたパッケージ定義と lock ファイルを `setup/bun/` へ書き戻します。

### fnox によるローカルシークレットの管理 (macOS)

macOS の bootstrap は、端末ごとに `~/.config/fnox/config.toml` と固有の age 鍵 `~/.config/fnox/age.txt` を初期化します。
設定ファイルでは age プロバイダーとして `local` を定義し、`env = "exec"` によって fnox 経由で起動したコマンドにのみ秘密情報を環境変数として渡します。
設定ディレクトリは `FNOX_CONFIG_DIR`、`$XDG_CONFIG_HOME/fnox` の順に優先し、どちらも未指定の場合は `~/.config/fnox` を使用します。
既存の鍵や設定ファイルは上書きされず保持されます。なお、設定ファイルが存在するにもかかわらず `age.txt` が見つからない場合は安全のため処理を中断します。その際は元の鍵を復元するか、設定内容を確認してください。

鍵や設定ファイルは Git 管理に含めず、安全な保存先にバックアップしてください（鍵を紛失すると暗号化した値を復号できなくなります）。仕事用 PC では勤務先が認めた保存先を使用します。
私用 PC と仕事用 PC で鍵や秘密情報は共有せず、bootstrap 完了後に各端末で必要な値を登録してください。

```sh
# 値をシェル履歴に残さないよう、非表示プロンプトから登録する
fnox set GITHUB_TOKEN --global --provider local

# 復号した秘密情報を環境変数に渡してコマンドを実行する
fnox exec -- gh auth status

# 不要になった秘密情報を削除する（例: テスト用シークレット）
fnox remove FNOX_DEMO --global
```

`~/.config/local` から秘密情報を移行する際は、値を 1 件ずつ登録し、呼び出し側を `fnox exec` 経由に変更して動作を確認した上で、元の平文定義を削除してください。
初期化処理のみを単体で再実行する場合は、このリポジトリで `mise run init-fnox` を実行します。

### Git worktree

ghq で取得したリポジトリの worktree は Worktrunk で管理します。新しい worktree は元のリポジトリと同じ階層に作成され、worktree を削除してもブランチ自体は保持されます。

| コマンド               | 用途                                                 |
| ---------------------- | ---------------------------------------------------- |
| `wt switch --branches` | worktree またはローカルブランチを選択して切り替える  |
| `wt switch --remotes`  | リモートブランチも含めて worktree の移動先を選択する |
| `wt list`              | worktree とその状態を一覧表示する                    |
| `wt remove`            | ブランチを残したまま現在の worktree を削除する       |

## リポジトリ構成

| パス        | 役割                                             |
| ----------- | ------------------------------------------------ |
| `dotfiles/` | ホームディレクトリへ配備する設定                 |
| `bin/`      | `~/.local/bin` へ公開する単独実行 CLI コマンド   |
| `libexec/`  | 公開コマンドから使う非公開の補助処理             |
| `setup/`    | 環境構築用の宣言、スクリプト、migration          |
| `tests/`    | 一時的なホームディレクトリを使う Go の結合テスト |
| `docs/`     | リポジトリ全体の設計と運用ポリシー               |

## 詳細ドキュメント

この README では概要のみを記載しています。設計思想や運用手順などの詳細なドキュメントは、[docs/README.md](./docs/README.md) を目次として参照してください。
