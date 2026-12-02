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

## ライセンス

[MIT License](LICENSE)  
依存モジュールにはそれぞれのライセンスが適用されます。  
配布アーカイブには依存しているライセンス文書を`THIRD_PARTY_LICENSES.txt`として同梱します。

## ダウンロード・展開・初期ツール

```bash
slnk download https://example.com/tool.zip --output ./tool.zip
slnk download https://example.com/tool.zip --output ./tool.zip --sha256 <64桁のSHA-256>
slnk extract ./tool.zip --dest ./tool
slnk bootstrap
slnk bootstrap --run
```

`slnk download`コマンドはHTTP/HTTPSに対応し、既存ファイルを上書きしません。
`slnk extract`コマンドはZIP・tar・tar.gz・tgzに対応します。外部のcurl・unzip・tarは不要です。
`slnk bootstrap`コマンドはバイナリに同梱した`bootstrap/`配下の内容を、カレントディレクトリの`bootstrap/`へ復元します。
既存ファイルはSKIPして編集内容を保持します。`--run`オプションは復元後のスクリプト（保持した編集内容を含む）を実行します。

既定の一括導入はtask・makers・yqです。Bash側ではRelease情報の解析用にjqも導入します。`bootstrap --run`およびbootstrapスクリプトを展開そのまま実行が可能です。Pythonは必要な場合だけ、下記の個別setup例で導入します。
Pythonにはpython-build-standaloneの配布物を使用します。配置先やPATHに既存ツールがあればSKIPし、自動更新しません。

導入物は`bootstrap/`外に配置されるため、完了後にこのディレクトリを削除できます。
実際に使う設定は`slnk-example.yaml`を外へコピーして編集してください。
必要になったら再度`bootstrap`で生成できますが、削除したスクリプトの独自編集は復元されません。

### 個別セットアップ

`bootstrap.sh` / `bootstrap.ps1`は導入先の設定・ディレクトリ作成と、各`setup_*`の呼び出しだけを担当します。
各setupへ配置先`~/bin`を明示的に渡します。Pythonのランタイム一式は指定先の`python/`に配置します。
取得と展開は個別setupから、スクリプトの親ディレクトリにある`slnk` / `slnk.exe`を使います。
各`setup_*`は共通スクリプトを読み込まず、単独のファイルで動作します（親ディレクトリのslnkは必要）。bootstrapはそれらを呼ぶプリセットです。

```bash
bash ./bootstrap/setup_task.sh "$HOME/bin"
bash ./bootstrap/setup_jq.sh "$HOME/bin"
bash ./bootstrap/setup_makers.sh "$HOME/bin" "$HOME/bin/jq"
bash ./bootstrap/setup_yq.sh "$HOME/bin"
# 任意：Pythonが必要な場合のみ（ランタイムは~/bin/pythonへ配置）
bash ./bootstrap/setup_python.sh "$HOME/bin" 3.13 "$HOME/bin/jq"
```

```powershell
.\bootstrap\setup_task.ps1 -InstallDir "$HOME/bin"
.\bootstrap\setup_makers.ps1 -InstallDir "$HOME/bin"
.\bootstrap\setup_yq.ps1 -InstallDir "$HOME/bin"
# 任意：Pythonが必要な場合のみ（ランタイムは~/bin/pythonへ配置）
.\bootstrap\setup_python.ps1 -InstallDir "$HOME/bin" -PythonSeries 3.13
```

個別setupは確認プロンプトを出さず、指定ツールだけを処理します。既存のファイルやコマンドはSKIPし、PATHを変更しません。
Unixのmakers/Python用setupはRelease検索にjqを使います。個別実行時は先にsetup_jqを実行してください。
Bashの一括bootstrapではjqを先に呼び出し、そのパスを渡します。Windowsのプリセットにjq導入は含みません。
Git Bash/Cygwinの個別setup.shも、対応するPS1なしでWindows用ツールを配置できます。
`setup_make.*`は個別用として保持し、一括bootstrapからは呼び出しません。