# slnk

YAML設定から、ファイル・ディレクトリのシンボリックリンクを管理するCLIです。  
タスクランナーなどのパッケージ導入用の機能も組み込まれています。

## インストールコマンド（Polyglot One-liner）

<!-- install-command -->
```text
echo "\" <# " >/dev/null; bash -c 'set -e; script=$(curl -fsSL https://raw.githubusercontent.com/AkitoYamashita/slnk/main/setup_slnk.sh); bash -c "$script"'; slnk_setup_status=$?; : ' #> > $null; & ([scriptblock]::Create((Invoke-RestMethod "https://raw.githubusercontent.com/AkitoYamashita/slnk/main/setup_slnk.ps1" -ErrorAction Stop).TrimStart([char]0xFEFF))) # '; (exit "$slnk_setup_status")
```
<!-- /install-command -->

### サポート

OS: `Windows x64`、`Linux x64/arm64/arm`、`macOS Intel/Apple Silicon`  
環境: `Bash`、`Zsh`、`WSL`、`Git Bash`、`PowerShell`、`CommandPrompt`

## 導入

1. 配置したいディレクトリに移動し、インストールコマンドを実行してください。  
    - mainブランチのスクリプトからバイナリを公開済みReleaseから取得し、カレントディレクトリに配置します。
    - 手動でローカルスクリプト（ `.\setup_slnk.ps1` / `bash setup_slnk.sh`）を実行し、配置することも可能です。
    - Unix版はBash・curl・tarと、sha256sumまたはshasumを使用します。  
    - Git BashではPowerShell版に処理を渡します。  
2. 実行ファイルと同じディレクトリに設定ファイル(`slnk.yaml`)を準備します。  
実行時にカレントディレクトリの設定ファイルを読み込みます。
3. Bash/zshで `./slnk`、PowerShell・GitBashで `.\slnk.exe` を実行します。

### Windows向け仕様

[Microsoftの開発者モード設定](https://learn.microsoft.com/en-us/windows/advanced-settings/developer-mode)が有効でシンボリックリンク作成が行える場合はそのまま使用します。  
権限不足以外のエラーは注釈が表示され、install/statusに有効化コマンド(`.\slnk.exe windows-devmode enable`)を案内し、代わりにジャンクション・ハードリンクを利用します

## 設定と使い方

カレントディレクトリの `slnk.yaml` を読み込みます。記述例は [.bootstrap/slnk-example.yaml](.bootstrap/slnk-example.yaml) を参照してください。

```yaml
dotfiles:
  - src: ~/dotfiles/gitconfig
    dest: ~/.gitconfig
```

```sh
./slnk status                  # PowerShellでは .\slnk.exe
./slnk install [group]
./slnk uninstall [group]
```

| コマンド | 動作 |
| --- | --- |
| `slnk` / `slnk status` | リンク状態を確認 |
| `slnk install [group]` | 未作成のリンクを作成（既存ファイル・別リンクは上書きしない） |
| `slnk uninstall [group]` | 設定と一致するリンクのみ削除 |
| `slnk uninstall -f [group]` | 既存の実ファイル・ディレクトリも削除（通常不要） |

- グループ省略時は全グループを順に処理します。
- `via` を指定すると `dest -> via -> src` の二段リンクになります。
- `src@windows`・`via@mac`・`dest@linux` のように OS 別指定ができます。該当 OS の指定がない（または `null`/`false`）場合は共通値を使い、共通値もなければその OS ではスキップされます（例：`dest@windows` だけ書けば Windows 専用）。
- パス展開は先頭の `~/` のみです（`$HOME`・`%APPDATA%` などの環境変数やコマンド置換は非展開）。Windows では `~/` に `USERPROFILE` を優先し、`/c/...` 形式は自動で `c:/...` へ変換します。

## 初期ツールのセットアップ

`slnk bootstrap` で同梱スクリプトを `.bootstrap/` へ再展開し、`jq`・`yq`・`task`・`mise` を `~/.local/bin` へ導入します（Windows は PowerShell、Linux/macOS は Bash。未登録の PATH は追加を確認）。

```sh
slnk bootstrap
```

| オプション | bootstrap / preset 共通の動作 |
| --- | --- |
| 指定なし | 新しい内容へ入れ替えて実行 |
| `--no-refresh` | 既存ディレクトリをそのまま実行（未存在はエラー） |
| `--no-run` | 新しい内容へ入れ替えるだけ |

- 最新の同梱スクリプトを使う場合は先に `slnk update` を実行してください。
- 導入物は `.bootstrap/` の外へ配置されるため、完了後は `.bootstrap/` を削除できます（残したい編集や設定例は外へ退避してください）。

### 個別に導入する

`.bootstrap/setup_<tool>.{sh,ps1}` はツール単位で直接実行できます（親ディレクトリの `slnk` を使用）。

```sh
bash ./.bootstrap/setup_jq.sh "$HOME/.local/bin"          # Bash
.\.bootstrap\setup_jq.ps1 -InstallDir "$HOME/.local/bin"  # PowerShell
```

## 公開プリセットのセットアップ

`slnk preset` で公開プリセットを `.preset/` へ取得・再展開し、`task default` を実行できます。

```sh
slnk preset
```

既定のプリセットとカスタマイズ方法は [AkitoYamashita/slnk-preset](https://github.com/AkitoYamashita/slnk-preset) を参考にしてください。
取得元や実行タスクの変更は `slnk preset --help` で確認できます（`--no-refresh`・`--no-run` 対応）。

## ファイルのダウンロードと展開

`download`はHTTP/HTTPSでファイルを取得し、`extract`はZIP・tar・tar.gz・tgzを展開します。
外部のcurl・unzip・tarは不要です。既存ファイルは上書きしないため、再取得・再展開には別の保存先を指定してください。

Payara Server Community 5.2022.5 の ZIP を作業ディレクトリに取得して展開する例です。Windows と Linux は同じ配布物を使います。最後のバージョン確認には JDK 8（以上）を用意してください。[配布元（Maven Central）](https://repo.maven.apache.org/maven2/fish/payara/distributions/payara/5.2022.5/)

```bash
./slnk download 'https://repo.maven.apache.org/maven2/fish/payara/distributions/payara/5.2022.5/payara-5.2022.5.zip' --output ./payara.zip
./slnk extract ./payara.zip --dest ./opt
bash ./opt/payara5/bin/asadmin version --local=true
```

