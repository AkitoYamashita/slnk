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

OS: `Windows x64`、`Linux x64`、`macOS Intel/Apple Silicon`  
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

`slnk bootstrap`は、task・makers・jq・yq・miseを導入するスクリプトと設定例を、カレントディレクトリの`bootstrap/`へ展開します。

```bash
slnk bootstrap        # 展開のみ。スクリプトを編集してから実行する場合
slnk bootstrap --run  # 展開後、そのままセットアップを実行
```

PowerShellでカレントディレクトリの実行ファイルを使う場合は、`slnk`を`.\slnk.exe`に置き換えてください。
セットアップスクリプトは自身の親ディレクトリにある`slnk` / `slnk.exe`を使うため、その実行ファイルがある場所でbootstrapを展開します。

`bootstrap.sh` / `bootstrap.ps1`は、導入先のディレクトリを作成し、各`setup_*`へ配置先を渡して呼び出すプリセットです。
既定の配置先は`~/bin`で、スクリプト先頭の変数を編集して変更できます。実行時のy/n確認やPATHの変更は行いません。
配置先のファイルやPATH上のコマンドがすでに存在する場合はSKIPし、自動更新しません。

展開後のスクリプトは直接実行することもできます。

```bash
bash ./bootstrap/bootstrap.sh
```

```powershell
.\bootstrap\bootstrap.ps1
```

`bootstrap`を再実行しても既存ファイルは保持され、`--run`では編集済みのスクリプトが実行されます。
導入物は`bootstrap/`の外へ配置されるため、完了後はこのディレクトリを削除できます。
利用する設定例`bootstrap/slnk-example.yaml`や残したい編集内容は、削除前に外へ保存してください。
必要になれば再生成できますが、削除した独自編集は復元されません。

### ツールを個別に導入する

各`setup_*`は個別に実行できます。取得・展開には親ディレクトリのslnkを使います。

```bash
bash ./bootstrap/setup_task.sh "$HOME/bin"
bash ./bootstrap/setup_jq.sh "$HOME/bin"
bash ./bootstrap/setup_makers.sh "$HOME/bin" "$HOME/bin/jq"
bash ./bootstrap/setup_yq.sh "$HOME/bin"
bash ./bootstrap/setup_mise.sh "$HOME/bin" "$HOME/bin/jq"
```

```powershell
.\bootstrap\setup_task.ps1 -InstallDir "$HOME/bin"
.\bootstrap\setup_jq.ps1 -InstallDir "$HOME/bin"
.\bootstrap\setup_makers.ps1 -InstallDir "$HOME/bin"
.\bootstrap\setup_yq.ps1 -InstallDir "$HOME/bin"
.\bootstrap\setup_mise.ps1 -InstallDir "$HOME/bin"
```

Bashのmakers・mise用setupはRelease情報の取得にjqを使うため、先にjqを導入します。一括bootstrapではこの順序で呼び出します。
Git Bash/Cygwinの個別setup.shも、対応するPS1なしでWindows用ツールを配置できます。

miseは公式Releaseの単体バイナリを配置します。シェルへの有効化設定や、mise経由の言語・ツール導入は行いません。

## ファイルのダウンロードと展開

`download`はHTTP/HTTPSでファイルを取得し、`extract`はZIP・tar・tar.gz・tgzを展開します。
外部のcurl・unzip・tarは不要です。既存ファイルは上書きしないため、再取得・再展開には別の保存先を指定してください。

例えば、Windows x64用のPythonランタイムを取得・展開して、そのまま実行できます。
以下は[python-build-standaloneのPython 3.13.18（20261201）](https://github.com/astral-sh/python-build-standalone/releases/tag/20261201)を使う固定版の例です。
`slnk.exe`のあるディレクトリでPowerShellを開いて実行します。

```powershell
.\slnk.exe download 'https://github.com/astral-sh/python-build-standalone/releases/download/20261201/cpython-3.13.18%2B20261201-x86_64-pc-windows-msvc-install_only.tar.gz' --output ./python.tar.gz
.\slnk.exe extract ./python.tar.gz --dest ./python-runtime
```

ランタイムは`./python-runtime/python/`に展開されます。PATHを変更せず、その場所から実行できます。

```powershell
.\python-runtime\python\python.exe --version
.\python-runtime\python\python.exe -m pip --version
```

macOS/Linuxでは対応OS・CPUの`install_only.tar.gz`を選び、同じdownload・extractで展開が可能です。

## ライセンス

[MIT License](LICENSE)  
依存モジュールにはそれぞれのライセンスが適用されます。  
配布アーカイブには依存しているライセンス文書を`THIRD_PARTY_LICENSES.txt`として同梱します。
