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

[bootstrap/slnk-example.yaml](bootstrap/slnk-example.yaml)を参考に、自分のパスを書いた設定を作成してください。
設定ファイルの既定位置は、実行時のカレントディレクトリにある`slnk.yaml`です。  
ソースリポジトリやバイナリをその場所に置く必要はなく、`--config`で任意の設定ファイルを指定できます。  
サンプルは架空のパスを使っているため、そのままではリンクを作成できません。

```yaml
dotfiles:
  - src: ~/dotfiles/gitconfig
    dest: ~/.gitconfig
```

以下はバイナリのあるディレクトリから呼ぶ例です。PowerShellでは`./slnk`を`.\slnk.exe`に置き換えてください。

```sh
./slnk --config ./my-slnk.yaml status
./slnk --config ./my-slnk.yaml install dotfiles
./slnk --config ./my-slnk.yaml uninstall dotfiles
```

| コマンド | 動作 |
| --- | --- |
| `slnk` / `slnk status` | 設定されたリンクの状態を確認 |
| `slnk install [group]` | 存在しないリンクを作成 |
| `slnk uninstall [group]` | 設定とリンク先が一致するリンクだけを削除 |
| `slnk uninstall -f [group]` | 既存の実ファイル・ディレクトリも削除 |

グループ省略時は全グループを設定順に処理します。`-f`は実データを削除するため、
通常のリンク解除には不要です。`install`は既存ファイルや別のリンクを上書きせず通知します。
更新・置換が必要な場合は、競合したパスを確認して明示的に解決してください。

`src`はリンク元、`dest`は作成するリンクです。`via`を指定すると`dest -> via -> src`の二段リンクになります。
`src@windows`、`via@mac`、`dest@linux`のようにフィールド単位でOS別指定ができます。
該当OSの指定がない場合、またはnull/falseの場合は共通値を使い、解決後に`src`または`dest`がなければそのエントリを対象外とします。

既存の実体・リンクは上書きせず、通常のuninstallは設定と一致するリンクだけを削除します。
不明なグループ、不正な設定型・空パスはエラーになります。
パス中の環境変数やコマンド置換は展開しません。WindowsではホームにUSERPROFILEを優先し、
設定の`/c/...`形式をネイティブパスへ変換します。

状態表示はグループ・`dest -> via -> src`の順で、ホーム配下は`~/`に短縮します。

## 初期ツールのセットアップ

`slnk bootstrap`は、jq・yq・task・makers・mise・dasel・micro・herdrを導入する同梱スクリプトと設定例を、カレントディレクトリの`bootstrap/`へ再展開し、OSに合うスクリプトを実行します。WindowsはPowerShell、Linux/macOSはBashを使います。

```bash
slnk bootstrap
```

PowerShellでカレントディレクトリの実行ファイルを使う場合は、`slnk`を`.\slnk.exe`に置き換えてください。
セットアップスクリプトは自身の親ディレクトリにある`slnk` / `slnk.exe`を使うため、その実行ファイルがある場所でbootstrapを展開します。

`bootstrap.sh` / `bootstrap.ps1`は、導入先のディレクトリを作成し、各`setup_*`へ配置先を渡して呼び出すプリセットです。
全ツールの配置先は既定で `~/bin` です。既定値は起動するスクリプトの冒頭で変更できます。実行時だけ変更するには `bash ./bootstrap/bootstrap.sh /path/to/bin` または `.\bootstrap\bootstrap.ps1 -InstallDir D:\tools\bin` のように指定します。`~/bin`、`~/.local/bin`、配置先の順に PATH を確認し、含まれていないディレクトリはそれぞれ追加するか尋ねます。同じディレクトリは一度だけ確認します。承認すると Windows ではユーザー PATH、Bash / Zsh ではシェルの初期化ファイルに保存します。Enter または n でもセットアップは続行します。

```bash
bash ./bootstrap/bootstrap.sh
```

```powershell
.\bootstrap\bootstrap.ps1
```

**従来の展開専用から動作が変わりました。通常実行は`bootstrap/`全体を入れ替えてセットアップも実行します。** PATH追加の確認は引き続き表示します。`--yes`はありません。

| オプション | bootstrap / preset 共通の動作 |
| --- | --- |
| 指定なし | 新しい内容へ入れ替えて実行 |
| `--no-refresh` | 既存ディレクトリをそのまま実行。存在しない場合はエラー |
| `--no-run` | 新しい内容へ入れ替えるだけ |
| `--no-refresh --no-run` | 既存ディレクトリの存在・種類を確認するだけ |

bootstrapの再展開元は、インストール済みslnkに同梱された内容です。新しいリリースの内容にする場合は、先に`slnk update`を実行してください。
展開後にスクリプトを編集して使う場合は、`slnk bootstrap --no-run`で展開し、編集後は`slnk bootstrap --no-refresh`またはスクリプトを直接実行します。
導入物は`bootstrap/`の外へ配置されるため、完了後はこのディレクトリを削除できます。
利用する設定例`bootstrap/slnk-example.yaml`や残したい編集内容は、再展開・削除前に外へ保存してください。
必要になれば再生成できますが、削除した独自編集は復元されません。

## 公開プリセットのセットアップ

`slnk preset`はGitを使わず公開リポジトリのZIPを取得し、カレントディレクトリの`preset/`へ展開して、その中で`task default`を実行します。`slnk`の配置ディレクトリで呼べば、`bootstrap/`と`preset/`が並びます。

```sh
slnk bootstrap
slnk preset
# プリセットの最新版を取得して、updateタスクを実行
slnk preset --task update
# 取得済みの定義を実行するだけ
slnk preset --no-refresh
# 実行せずに取得・展開するだけ
slnk preset --no-run
```

PowerShellでカレントディレクトリの実行ファイルを使う場合は、`slnk`を`.\slnk.exe`に置き換えてください。失敗時は次のコマンドへ進めず、表示されたエラーを解消してください。

省略値は次のとおりです。指定した取得元は保存せず、その呼び出し限りで使用します。

```sh
slnk preset --host github.com --repo AkitoYamashita/slnk-preset --branch main --task default
```

- `--repo`（別名`--repository`）は`owner/name`。`--branch`は取得ブランチ、`--task`は実行するタスク名です。
- `--host`はスキームなしのHTTPSホスト名です。`/owner/repo/archive/refs/heads/branch.zip`形式に対応するGitHub互換ホストのみが対象です。GitLab等の異なる取得形式や、非公開リポジトリの認証には対応しません。
- ZIPの最上位ディレクトリを1段取り除いて配置します。リポジトリ直下に`Taskfile.yml`などGo Taskが認識するTaskfileが必要です。
- 通常実行では毎回取得します。取得・展開・Taskfileの存在確認が成功してから既存ディレクトリを入れ替えるので、それ以前の失敗では手元の内容を保持します。入れ替え後のタスク失敗では新しい定義を残し、子プロセスの終了コードを返します。
- **再取得で`preset/`内の独自編集・追加ファイルは消えます。** 永続設定・認証情報・導入物は外へ置いてください。リポジトリのタスクはローカルで実行されるため、自分が実行してよい取得元を指定してください。
- TaskはPATHから探し、見つからなければ`~/bin`、`~/.local/bin`も探します。presetの子プロセスにはこの2か所とslnkの実行ファイルディレクトリもPATHへ追加します。親シェルや永続PATHは変更しません。独自の導入先を使う場合は呼び出すシェルのPATHへ追加してください。
- 展開済みの`preset/`へ移動して`task`や`task update`を直接実行することもできます。導入・更新内容はプリセット側で定義し、slnkはツール一覧を持ちません。

最小の`Taskfile.yml`例:

```yaml
version: '3'

tasks:
  default:
    cmds:
      - echo "slnk-preset default task executed"
```

## ツールを個別に導入する

各`setup_*`は個別に実行できます。dasel・micro・herdrの取得にはmiseを、それ以外のツールの取得には親ディレクトリのslnkを使います。

```bash
bash ./bootstrap/setup_jq.sh "$HOME/bin"
bash ./bootstrap/setup_yq.sh "$HOME/bin"
bash ./bootstrap/setup_task.sh "$HOME/bin"
bash ./bootstrap/setup_makers.sh "$HOME/bin" "$HOME/bin/jq"
bash ./bootstrap/setup_mise.sh "$HOME/bin" "$HOME/bin/jq"
bash ./bootstrap/setup_dasel.sh "$HOME/bin" "$HOME/bin/mise"
bash ./bootstrap/setup_micro.sh "$HOME/bin" "$HOME/bin/mise"
bash ./bootstrap/setup_herdr.sh "$HOME/bin" "$HOME/bin/mise"
```

```powershell
.\bootstrap\setup_jq.ps1 -InstallDir "$HOME/bin"
.\bootstrap\setup_yq.ps1 -InstallDir "$HOME/bin"
.\bootstrap\setup_task.ps1 -InstallDir "$HOME/bin"
.\bootstrap\setup_makers.ps1 -InstallDir "$HOME/bin"
.\bootstrap\setup_mise.ps1 -InstallDir "$HOME/bin"
.\bootstrap\setup_dasel.ps1 -InstallDir "$HOME/bin" -MisePath "$HOME/bin/mise.exe"
.\bootstrap\setup_micro.ps1 -InstallDir "$HOME/bin" -MisePath "$HOME/bin/mise.exe"
.\bootstrap\setup_herdr.ps1 -InstallDir "$HOME/bin" -MisePath "$HOME/bin/mise.exe"
```

Bash版の一括bootstrapは配置先、次にPATHの順でjqを探し、見つけた実行ファイルをmakersとmiseのsetupに渡します。個別実行でも第2引数でjqを指定できます。PowerShell版は標準の `ConvertFrom-Json` を使います。dasel・micro・herdrはBashの第2引数、PowerShellの `-MisePath` でmiseの実行ファイルを指定できます。省略時は配置先のmise、次にPATH上のmiseを探します。
Windowsでdasel・micro・herdrを個別に配置する場合は、上記のPowerShell版を使います。

dasel・micro・herdrは `mise install-into` で一時ディレクトリに取得し、実行ファイルを指定のbinへ配置します。配置先がPATHにあれば `micro notes.txt` で起動できます。miseのグローバル設定やシェルの有効化は不要です。

## ファイルのダウンロードと展開

`download`はHTTP/HTTPSでファイルを取得し、`extract`はZIP・tar・tar.gz・tgzを展開します。
外部のcurl・unzip・tarは不要です。既存ファイルは上書きしないため、再取得・再展開には別の保存先を指定してください。

Payara Server Community 6.2025.1 の ZIP を作業ディレクトリに取得して展開する例です。Windows と Linux は同じ配布物を使います。最後のバージョン確認には JDK 17 を用意してください。[配布元（Maven Central）](https://repo.maven.apache.org/maven2/fish/payara/distributions/payara/6.2025.1/)

PowerShell:

```powershell
.\slnk.exe download 'https://repo.maven.apache.org/maven2/fish/payara/distributions/payara/6.2025.1/payara-6.2025.1.zip' --output ./payara.zip
.\slnk.exe extract ./payara.zip --dest ./tools
.\tools\payara6\bin\asadmin.bat version --local=true
```

Bash:

```bash
./slnk download 'https://repo.maven.apache.org/maven2/fish/payara/distributions/payara/6.2025.1/payara-6.2025.1.zip' --output ./payara.zip
./slnk extract ./payara.zip --dest ./tools
bash ./tools/payara6/bin/asadmin version --local=true
```

`version --local=true` は展開した Payara Server のバージョンを表示します。ドメインの起動は不要です。
