# slnk

YAMLに書いた設定から、ファイル・ディレクトリのシンボリックリンクを管理するCLIです。
Windows、macOS、Linuxに対応し、Bash・Python・jq・yqを実行時に必要としません。

## インストールコマンド

Windows PowerShell / PowerShell 7 / Git Bash / macOSのzsh / Linux・WSL

<!-- install-command -->
```text
echo "\" <# " >/dev/null; bash -c 'set -e; script=$(curl -fsSL https://raw.githubusercontent.com/AkitoYamashita/slnk/main/setup_slnk.sh); bash -c "$script"'; slnk_setup_status=$?; : ' #> > $null; & ([scriptblock]::Create((Invoke-RestMethod "https://raw.githubusercontent.com/AkitoYamashita/slnk/main/setup_slnk.ps1" -ErrorAction Stop).TrimStart([char]0xFEFF))) # '; (exit "$slnk_setup_status")
```
<!-- /install-command -->

## 導入

配置したいディレクトリに移動してインストールコマンドを実行してください。最新の公開Releaseから、カレントディレクトリへバイナリだけを配置します。
同じ場所に`slnk.exe`（Windows）または`slnk`（macOS/Linux）があれば、上書きせずSKIPします。
PATHの変更・権限昇格・開発者モード変更はしません。別の場所のバイナリは判定対象にしません。

導入後はPowerShellで `.\slnk.exe`、Bash/zshで `./slnk` を実行します。

同じディレクトリに自分の`slnk.yaml`を用意してください。実行時もカレントディレクトリの設定を読み込みます。
Git BashではWindows版の`slnk.exe`を使います（`./slnk.exe`でも実行できます）。

クローンや手元のスクリプトは不要です。mainブランチのスクリプトを取得し、バイナリは公開済みReleaseから取得します。
ローカルのスクリプトも `.\setup_slnk.ps1` / `bash setup_slnk.sh` で実行できます。配置先はスクリプトの所在地ではなく、呼び出したカレントディレクトリです。
バージョン指定はPowerShellの`-Version`、shの第1引数で行います（省略時は`latest`）。
取得元の指定はPowerShellの`-Repository owner/repository`、shの第2引数です。

対応はWindows x64、Linux x64、macOS Intel/Apple Siliconです。Releaseや対応アーカイブがない場合は失敗します。
Unix版はBash・curl・tarと、sha256sumまたはshasumを使用します。
Git BashではPowerShell版に処理を渡します。
アーカイブとSHA-256ファイルを同じReleaseから取得して照合します。ライセンス文書はアーカイブに同梱されています。

## 手動ビルドと実行

このリポジトリのReleasesに公開された、自分のOS・CPU向けアーカイブを展開してください。
初回リリース前、または配布対象以外の環境ではソースからビルドします。

```sh
go build .
```

ビルドにはGo 1.25.6以上が必要です。CコンパイラやRustは不要です。
生成物はWindowsで`slnk.exe`、macOS/Linuxで`slnk`です。
完成したバイナリの実行にはGoのインストールは不要です。

バイナリを配置したディレクトリで実行します。PATH登録は不要です。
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
通常のinstall/statusとダウンロードスクリプトは開発者モードを変更しません。WSLではLinux版を使用します。

Windowsでシンボリックリンク作成権限がない場合、install/statusに有効化コマンドを案内します。

```powershell
.\slnk.exe windows-devmode enable
```

このコマンドを明示的に実行した場合のみ、必要に応じてUACの承認を求め、開発者モードを有効にします。
有効済みならSKIPします。キャンセルや組織の制限で有効化できなくても、通常のinstallは代替リンクを使用できます。
設定方法は[Microsoftの開発者モード設定](https://learn.microsoft.com/en-us/windows/advanced-settings/developer-mode)に従います。
既存リンクは変更しません。シンボリックリンクに作り直す場合は、同じ設定で以下を実行します。

```powershell
.\slnk.exe uninstall
.\slnk.exe install
```

`uninstall`には`-f`を付けません。設定と一致するリンクだけを解除し、元データは保持します。
対象を絞る場合は両コマンドに同じグループ名を指定してください。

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

Go 1.25.6以上でビルド・テストできます。アプリのバージョンは[`VERSION`](VERSION)だけで管理します。通常のリリース更新で変更するファイルはこれだけです。
Goのバージョン制約と依存は`go.mod`、依存の検証値は`go.sum`で管理します。

```sh
go test -mod=readonly ./...
go vet -mod=readonly ./...
gofmt -w *.go ci/package/*.go
```

テストは一時ディレクトリだけを操作します。Windowsのネイティブシンボリックリンクテストにはリンク作成権限が必要で、権限不足をスキップしません。
それとは別に、権限不足エラーを与えてジャンクション・ハードリンクへの切り替えを検証します。開発者モードやレジストリは変更しません。

CIの`Test & build`は最新安定版Goで各OSのテストと配布バイナリ作成を行います。
`Test — Minimum Go version`は`go.mod`に記載したGoでWindows/Linuxの互換性を確認し、配布物は作りません。
配布ビルドは`CGO_ENABLED=0`で、Cコンパイラや外部のCランタイムに依存しません。

| Job | Release Asset（`<version>`は`VERSION`の値） |
| --- | --- |
| Test & build — Windows x64 | `slnk-v<version>-windows-x64.zip` |
| Test & build — Linux x64 | `slnk-v<version>-linux-x64.tar.gz` |
| Test & build — Mac Intel | `slnk-v<version>-mac-intel.tar.gz` |
| Test & build — Mac Apple Silicon | `slnk-v<version>-mac-apple-silicon.tar.gz` |

各Assetに`.sha256`を付けたチェックサムを添付します。中の実行ファイル名は`slnk.exe`または`slnk`です。
各OSの実行結果はActionsで確認してください。他OS向けのクロスビルド成功は、そのOS上での実行テストとは区別します。

### リリース手順

このディレクトリを独立したリポジトリのルートとして扱います。
`.tools/`、`dist/`、ビルドしたバイナリ、個人用`slnk.yaml`は公開対象外です。

1. `VERSION`を更新する。依存を変更した場合は`go.mod`・`go.sum`も更新し、コミットしてCIを確認する。
2. そのコミットに`VERSION`から作ったタグを付けてpushする。
3. `Release`が全OSのテスト・ビルドに成功したら、アーカイブ・チェックサム付きのReleaseを自動公開する。

コミット済みの`VERSION`からタグを作る例:

```powershell
$tag = 'v' + (Get-Content -Raw VERSION).Trim()
git tag $tag
git push origin $tag
```

```sh
tag="v$(tr -d '\r\n' < VERSION)"
git tag "$tag"
git push origin "$tag"
```

本体のバージョン表示・配布名・テスト用バージョンは`VERSION`を参照します。
セットアップは`VERSION`を参照せず、GitHubの最新公開Releaseを取得します。未公開の版へ先に更新しても導入先は変わりません。
特定の公開版を選ぶ場合だけ、PowerShellの`-Version`またはshの第2引数で指定します。
既存バイナリがあれば従来通りSKIPし、自動更新や上書きはしません。

タグが`VERSION`と不一致、またはCI失敗の場合は公開しません。
既存のReleaseは自動上書きしません。配布対象はWindows x64、Linux x64、macOS Intel/Apple Siliconです。
Windows/Linux ARM64は配布対象外です。実行可能な最小OSバージョンは配布に使用するGoにも依存します。
コード署名・Apple公証は未設定です。

手元で配布物を作る場合（リポジトリルートで実行）:

```sh
go run -mod=readonly ./ci/package -os windows -arch amd64
go run -mod=readonly ./ci/package -os linux -arch amd64
go run -mod=readonly ./ci/package -os darwin -arch amd64
go run -mod=readonly ./ci/package -os darwin -arch arm64
```

`-tag`を省略すると`VERSION`の値で作成します。CIではpushされたタグを渡して一致を検証します。
ビルドからZIP/tar.gz・SHA-256の生成までGoだけで行い、`dist/`に保存します。
配布対象の依存モジュールとGo標準ライブラリのライセンス・通知を同梱し、必要な文書がなければ失敗させます。
セットアップはそのアーカイブからバイナリだけを配置します。

このバージョンの本体機能はリンク管理です。任意のパッケージをダウンロード・インストールする機能は含みません。

## ライセンス

slnkは[MIT License](LICENSE)で公開します。依存モジュールにはそれぞれのライセンスが適用されます。
配布アーカイブには依存モジュール・Goのライセンス文書を`THIRD_PARTY_LICENSES.txt`として同梱します。
