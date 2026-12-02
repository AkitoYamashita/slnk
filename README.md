# slnk

YAMLに書いた設定から、ファイル・ディレクトリのシンボリックリンクを管理するCLIです。
Windows、macOS、Linuxに対応し、Bash・Python・jq・yqを実行時に必要としません。


## 導入

このリポジトリのReleasesに公開された、自分のOS・CPU向けアーカイブを展開してください。
初回リリース前、または配布対象以外の環境ではソースからビルドします。

```sh
cargo build --locked --release
```

ビルドにはRust 1.85以上と、そのターゲットに対応するリンカーが必要です。
Windowsの通常のRust MSVC環境ではVisual Studio Build ToolsのC++ビルドツールを使用します。
生成物はWindowsで`target/release/slnk.exe`、macOS/Linuxで`target/release/slnk`です。
完成したバイナリの実行にはRustのインストールは不要です。

バイナリは任意のディレクトリに置けます。PATH登録は任意で、自動変更はしません。
既に同名のコマンドがある場合はフルパスで呼び分けてください。

```powershell
# PowerShell: バイナリのあるディレクトリから呼ぶ例
.\slnk.exe --help
```

```sh
# macOS / Linux / WindowsのGit Bash
./slnk --help
# Git BashではWindows版を ./slnk.exe としても呼べる
```

Windowsではまずシンボリックリンクを試し、権限不足（エラー1314）の場合だけ、ディレクトリはジャンクション、ファイルはハードリンクへ自動で切り替えます。
slnkは自動昇格やレジストリ変更を行いません。WSLではLinux版を使用します。


### セットアップスクリプト

公開済みReleaseからバイナリを取得します。配置先の既定値は`~/bin`です。
既存の配置先またはPATH上に`slnk`があれば、バージョン確認や上書きをせずSKIPします。
別製品の同名コマンドもSKIP対象になります。PATH変更・権限昇格・開発者モード変更はしません。

クローンや手元のスクリプトは不要です。mainブランチのセットアップスクリプトを取得・実行し、最新の公開Releaseのバイナリを配置します。

Windows（PowerShell）:

```powershell
& ([scriptblock]::Create((Invoke-RestMethod 'https://raw.githubusercontent.com/AkitoYamashita/slnk/main/setup_slnk.ps1')))
# 配置先・バージョンを明示する場合
& ([scriptblock]::Create((Invoke-RestMethod 'https://raw.githubusercontent.com/AkitoYamashita/slnk/main/setup_slnk.ps1'))) -InstallDir "$HOME\tools\bin" -Version 0.2.0
```

Linux / macOS / WindowsのGit Bash:

```sh
bash -c 'set -e; script=$(curl -fsSL https://raw.githubusercontent.com/AkitoYamashita/slnk/main/setup_slnk.sh); bash -c "$script" -- "$@"' --
# 配置先・バージョンを明示する場合
bash -c 'set -e; script=$(curl -fsSL https://raw.githubusercontent.com/AkitoYamashita/slnk/main/setup_slnk.sh); bash -c "$script" -- "$@"' -- "$HOME/tools/bin" 0.2.0
```

取得に失敗した場合はスクリプトを実行しません。URLの`main`はスクリプトの取得元で、バイナリはReleaseから取得します。
ローカルに保存したスクリプトも、従来通り `.\setup_slnk.ps1` / `bash setup_slnk.sh` で実行できます。

ダウンロード元を変更する場合はPowerShellの`-Repository owner/repository`、shの第3引数で指定します。
初回Releaseが未公開、または対応するアーカイブがない場合は失敗し、ソースビルドには切り替えません。
対応はWindows x64、Linux x64（glibc）、macOS Intel/Apple Siliconです。
Unix版はBash・curl・tarと、sha256sumまたはshasumを使用します。
WindowsのGit Bashからも`bash setup_slnk.sh`で実行できます。配置先をWindows形式へ変換してPowerShell版へ渡し、Windows用の`slnk.exe`だけを配置します。

アーカイブとSHA-256ファイルは同じGitHub Releaseから取得して照合します。
配置先にはバイナリだけを置きます。ライセンス文書は配布アーカイブに同梱されています。

### Windowsの代替リンクの制約

- シンボリックリンクが作成できれば従来通り使用します。権限不足以外のエラーはそのまま報告します。
- ジャンクションはローカルのディレクトリ用です。ネットワーク共有や非対応ファイルシステムでは失敗することがあります。
- ハードリンクは同じボリューム内のファイルに限ります。通常の内容変更は共有されますが、エディタ・Gitなどが元ファイルを削除・再作成する保存では追従しません。その場合statusは不一致を報告し、installは既存ファイルを上書きしません。
- コピーへの自動切り替えは行いません。status・installのSKIP・uninstallは代替リンクにも対応します。
- ハードリンクはファイルIDで一致を判断します。元ファイルがなくなった、または置き換わった場合、通常のuninstallは残ったファイルを削除しません。
- 同じファイルIDを持つ既存ハードリンクも管理対象と判断します。作成履歴を保存する方式ではありません。

## 設定と使い方

[examples/slnk.yaml](examples/slnk.yaml)を参考に、自分のパスを書いた設定を作成してください。
設定ファイルの既定位置は、実行時のカレントディレクトリにある`slnk.yaml`です。ソースリポジトリやバイナリを
その場所に置く必要はなく、`--config`で任意の設定ファイルを指定できます。
サンプルは架空のパスを使っているため、そのままではリンクを作成できません。

```yaml
dotfiles:
  - src: ~/dotfiles/gitconfig
    dest: ~/.gitconfig
```

以下はslnkをPATHから呼べる場合の例です。PowerShellでは必要に応じて`slnk`を`.\slnk.exe`に置き換えてください。

```sh
slnk --config ./my-slnk.yaml status
slnk --config ./my-slnk.yaml install dotfiles
slnk --config ./my-slnk.yaml uninstall dotfiles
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

パスには`~/`または絶対パスを推奨します。相対パスの存在確認・配置は実行時の作業ディレクトリ基準ですが、
シンボリックリンク内の相対ターゲットはOSによってリンクの親ディレクトリから解決されます。
ネストした配置で意図せずリンク切れになるのを避けるため、相対ターゲットは使わない方が簡単です。

終了コードは成功が0、エラーやstatusの不一致が1です。
installの既存パス競合は保持して通知するため、それだけでは失敗扱いになりません。
複数リンクの処理はトランザクションではなく、途中で失敗しても先行処理を元に戻しません。

維持する仕様として、既存の実体・リンクは上書きせず、通常のuninstallは設定と一致するリンクだけを削除します。
ソースが消えていてもuninstallは実行できます。`-f`でもホーム・作業ディレクトリ・ルート・
処理対象のソースを含む実体の削除は拒否します。不明なグループ、不正な設定型・空パスはエラーです。
パス中の環境変数やコマンド置換は展開しません。WindowsではホームにUSERPROFILEを優先し、
設定の`/c/...`形式をネイティブパスへ変換します。

バージョンは`slnk version`、`slnk --version`、`slnk -V`で確認できます。設定ファイルは不要です。
状態表示はグループ・`dest -> via -> src`の順で、ホーム配下は`~/`に短縮します。
端末ではグループをグレー、destをシアン、viaをマゼンタ、srcを赤で表示し、リダイレクト時は無色です。
全件正常なstatusでだけ`SLNK OK`のASCIIアートを表示します。

## 開発と配布

```sh
cargo test --locked --all-targets
cargo fmt --all -- --check
cargo clippy --locked --all-targets -- -D warnings
```

テストは一時ディレクトリだけを操作します。Windowsではリンク作成権限が必要で、権限不足をスキップしません。
CIの`Test & build`は各OSのテストと配布バイナリ作成を行います。
`Test — Rust minimum version`はソースからビルドする利用者のためにRust 1.85.0での互換性を確認し、配布物は作りません。
完成したバイナリの利用にはRustは不要です。

| Job | Release Asset（v0.1.0の例） |
| --- | --- |
| Test & build — Windows x64 | `slnk-v0.1.0-windows-x64.zip` |
| Test & build — Linux x64 | `slnk-v0.1.0-linux-x64.tar.gz` |
| Test & build — Mac Intel | `slnk-v0.1.0-mac-intel.tar.gz` |
| Test & build — Mac Apple Silicon | `slnk-v0.1.0-mac-apple-silicon.tar.gz` |

各Assetに`.sha256`を付けたチェックサムを添付します。中の実行ファイル名は`slnk.exe`または`slnk`です。
各OSの実行結果はActionsで確認してください。ローカルで行った他OS向けの型検査は、実機テストとは区別します。

### リリース手順

このディレクトリを独立したリポジトリのルートとして扱います。
`.tools/`、`target/`、`dist/`、個人用`slnk.yaml`は公開対象外です。

1. Cargo.tomlのversionとCargo.lockを更新・コミットし、各OSのCI成功を確認する。
2. そのコミットにversionと一致するタグ（例: `v0.1.0`）を付けてpushする。
3. `Release`が全OSのテスト・ビルドに成功したら、アーカイブ・チェックサム付きのReleaseを自動公開する。

タグはCargo.tomlのversionと一致する必要があり、不一致やCI失敗時は公開しません。
この変更は変更後のワークフローを含むコミットに付けた新しいタグから適用されます。
既存の下書きは自動公開せず、既存Releaseも自動上書きしません。crates.ioには公開せず、`publish = false`を維持します。
配布対象はWindows x64/MSVC、Linux x64/glibc、macOS Intel/Apple Siliconです。
Linux版はAlpine向けではなく、Windows/Linux ARM64は配布対象外です。
macOSのデプロイメントターゲットは11.0ですが、最古のOSでの動作検証を保証するものではありません。
コード署名・Apple公証は未設定です。

手元で配布物を作る場合（Windows MSVCの例）:

```powershell
cargo +stable build --locked --release --target x86_64-pc-windows-msvc
./ci/package.ps1 -Target x86_64-pc-windows-msvc -Tag v0.1.0
```

パッケージングにはPowerShellと、Unixではtarが必要です。`dist/`にアーカイブとSHA-256ファイルを生成します。
依存クレート・Rust標準ライブラリの通知を同梱し、不足するライセンス文書があれば失敗させます。
依存やリンカーを変更したときは、必要な配布通知も確認してください。

このバージョンの対象はリンク管理です。パッケージのダウンロード・インストール機能は含みません。

## ライセンス

slnkは[MIT License](LICENSE)で公開します。依存クレートにはそれぞれのライセンスが適用されます。
配布アーカイブには依存クレートのライセンス文書を`THIRD_PARTY_LICENSES.txt`として同梱します。
