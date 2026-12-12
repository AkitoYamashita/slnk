# リリースノート

v0.1.0以降はローカルのGitタグとタグ間の差分から整理した変更履歴です。v0.0.1はタグ作成前の開発履歴として記載しています。日付はタグが指すコミットの日時（日本時間）を使用しています。
各項目は、そのバージョンで追加・変更された内容を記載しています。

## v1.5.0 — 2026-12-12

- `slnk bootstrap` および個別導入スクリプト（`.bootstrap/setup_{jq,yq,task,mise}.{sh,ps1}`）の既定配置先を `~/bin` から `~/.local/bin` へ変更しました。
- `bootstrap` の PATH 追加確認順および `slnk preset` の `task` 探索・PATH 補完順を `~/.local/bin` → `~/bin` の順へ変更しました（`~/bin` の確認・探索も維持）。

## v1.4.2 — 2026-12-06

- `--config` オプションを削除し、カレントディレクトリの `slnk.yaml` を固定で読み込むよう簡素化しました。
- `README.md` のダウンロード・展開例を JDK 8 対応の Payara Server Community 5.2022.5 へ更新しました。

## v1.4.1 — 2026-12-06

- `slnk bootstrap`・`slnk preset` の展開先ディレクトリを `.bootstrap/`・`.preset/` に変更しました（リポジトリ内の同梱ディレクトリも `.bootstrap/` に統一）。

## v1.4.0 — 2026-12-06

- `slnk bootstrap` の導入対象を基本ツール4種（`jq`・`yq`・`task`・`mise`）に整理し、`makers`・`dasel`・`micro`・`herdr` を公開プリセット（`AkitoYamashita/slnk-preset`）へ移設しました。
- `README.md` の設定・使い方と初期ツールセットアップの説明を簡潔に整理しました。

## v1.3.0 — 2026-12-06

- `slnk preset`を追加。既定で`AkitoYamashita/slnk-preset`の`main`を取得し、`preset/`へ展開して`task default`を実行します。`--host`・`--repo`（`--repository`）・`--branch`・`--task`で変更できます。
- `slnk bootstrap`を、同梱ファイルで`bootstrap/`を作り直しOS別スクリプトを実行する動作へ変更しました。PATH追加の対話は維持します。
- bootstrap / preset に`--no-refresh`（既存内容を使用）・`--no-run`（実行しない）を追加。通常実行は展開先の独自編集を置き換えます。取得・展開失敗時は既存内容を保持します。
- 起動したスクリプト・Taskの終了コードを返し、presetではbootstrapの既定導入先からもTaskを探します。

## v1.2.6 — 2026-12-06

- `slnk update` が macOS（Intel / Apple Silicon）のリリース取得にも対応しました。
- `setup_slnk.ps1` の最新版タグ取得を GitHub API からリダイレクト解決方式へ変更し、API レート制限の影響を受けないようにしました。
- `slnk download` で一時ファイルから配置先への反映にハードリンク（`os.Link`）を優先し、不要な二重書き込みを削減しました（非対応ファイルシステムでは従来のコピーにフォールバックします）。
- `bootstrap/setup_*.sh` の未使用変数を整理し、`setup_micro.sh` に PATH 上の既存チェックを追加しました。

## v1.2.5 — 2026-12-06

- `slnk bootstrap` の `--run` オプションを廃止し、スクリプト展開専用に簡素化しました。
- `bootstrap/` で公式バイナリが存在しない Linux ARM ツール（Linux ARM の `makers`、`armv6l` の `mise` および依存ツール）をエラー終了せず `[SKIP]` して続行するようにしました。

## v1.2.4 — 2026-12-06

- Linux ARM64（`aarch64` / `arm64` → `linux-arm64`）および 32bit Linux ARM（`armv6l` / `armv7l` → `linux-arm`、`GOARM=6`）向けの配布ビルド・導入スクリプト（`setup_slnk.sh`）・自己更新（`slnk update`）に対応しました。
- `bootstrap/` の `setup_jq.sh`・`setup_yq.sh`・`setup_task.sh`・`setup_mise.sh` に Linux ARM 向けのアーキテクチャ分岐を追加しました（公式バイナリが存在する対象のみ）。

## v1.2.3 — 2026-12-06

- 初期ツールの一括セットアップに `herdr`（`setup_herdr.sh` / `setup_herdr.ps1`）を追加しました。`mise` 経由で取得し、配置先または PATH 上に存在する場合はスキップします。
- README の導入手順と `bootstrap_test.go` の模擬導入テストに `herdr` を追加しました。

## v1.2.2 — 2026-12-05

- `bootstrap.sh` / `bootstrap.ps1` で既定の配置先（`~/bin`）をスクリプト冒頭で変更しやすい形に整理しました。
- PATH の確認対象を `~/bin`・`~/.local/bin`・配置先の順へ拡張し、未登録のディレクトリを重複なく順番に追加確認するようにしました。

## v1.2.1 — 2026-12-05

- Bash・PowerShellのbootstrapに、公開リポジトリのZIP URLを配列で指定して取得・展開する処理を追加しました。既定の配列は空で、必要なURLを追加した場合だけ取得します。
- ZIPは`bootstrap/tmp/リポジトリ名.zip`へ保存し、1件ずつダウンロード・展開を行います。展開先は共通の`bootstrap/tmp/`で、アーカイブ内のディレクトリ構造を保持します。取得したスクリプトは自動実行しません。
- 参照・個別利用用に、テキストファイル一式を自己展開用のシェルスクリプトへまとめる`bootstrap/script/package.sh`を同梱しました。一括bootstrapからは呼び出しません。
- セットアップ・取得・展開などの成功表示を`[OK]`に統一し、一括bootstrapの完了表示を`[COMPLETE]`へ変更しました。
- bootstrapのテストを調整し、既定ではリポジトリを取得しないこと、URLを2件指定するとダウンロード・展開を順番に行い、ZIPと展開内容をtmp直下へ配置することを模擬実行で検証します。

## v1.2.0 — 2026-12-04

- `slnk version`、`slnk --version`、`slnk -V` の端末表示に既存のバナーを追加しました。1行目は従来どおりのバージョン、2行目からはバナーを表示します。
- バナーは標準エラー出力に表示するため、標準出力を読むスクリプトや旧版の自己更新は従来どおりバージョンだけを取得できます。

## v1.1.1 — 2026-12-04

- 一括bootstrapの配置先を1つの引数で指定できるようにしました（既定は `~/bin`）。配置先がPATHにない場合だけ追加を確認し、辞退しても導入を続けます。
- BashとPowerShellの導入順を `jq → yq → task → mise → makers → dasel → micro` に統一しました。miseで取得したmicroの実行ファイルを指定のbinに配置し、配置済みならスキップします。
- Bash版のmise・makersは、第2引数でjqを指定できます。省略時は指定の配置先、次にPATHの順で探します。dasel・microも同じ順でmiseを探し、Bashの第2引数またはPowerShellの `-MisePath` で明示できます。
- READMEにdasel・microの個別導入例を追加し、`slnk download` と `slnk extract` の例をPayara Serverの取得・展開・ローカルでのバージョン確認に変更しました。
- 一括bootstrapでmise経由のdasel自動導入に対応。既存のdaselはスキップします。

## v1.1.0 — 2026-12-04

- Windows x64・Linux x64に自己更新コマンド `slnk update` を追加。パスを指定せず、起動した実行ファイルを同じ場所・同じ名前のままGitHub Releasesの最新版に更新できます。
- 最新版との差があれば現在版と更新先を表示し、承認された場合だけ配布物を取得します。更新前に配布物のSHA-256と実行ファイルのバージョンを検証します。現在のバージョンが最新版と一致する場合は、更新せずに終了します。

## v1.0.3 — 2026-12-04

初期ツールの一括セットアップにmiseを追加し、ビルド成果物を削除するタスクを用意しました。

- `setup_mise.sh` / `setup_mise.ps1`を追加。一括bootstrapの導入対象をtask・makers・jq・yq・miseに拡張。
- miseは公式の最新Releaseから単体バイナリを取得し、既定では`~/bin`へ配置。Windows x64・Linux x64・macOS Intel / Apple Siliconに対応し、Linuxでは静的リンクのmusl版を使用。
- miseの配置先はスクリプト先頭の変数や個別setupの引数で変更可能。配置先やPATHに既存のmiseがあればSKIPし、PATH・シェル設定は変更しない。
- miseの個別導入例をREADMEに追加し、模擬導入・再実行時のSKIPを既存テストへ追加。
- `task clean`を追加。Windows・macOS・Linuxでリポジトリ直下の`dist`を削除し、存在しない場合は何もしない。
- 過去のバージョンとBash版の開発履歴をまとめた`CHANGELOG.md`を追加。

## v1.0.2 — 2026-12-03

Windowsの一括セットアップにjqを追加し、PythonはREADMEの取得・展開例へ整理しました。

- Windows用の`setup_jq.ps1`を追加し、`bootstrap.ps1`からも呼び出すように変更。一括導入の対象をtask・makers・jq・yqに統一。
- `setup_python.sh` / `setup_python.ps1`を削除。Pythonは専用setupではなく、`slnk download`と`extract`で取得・展開する具体例をREADMEに記載。
- 初期ツールの一括導入・個別導入と、ファイルのダウンロード・展開の説明を整理。
- 設定例に`ln -s`と`src` / `dest`の対応説明、および`bin`グループの例を追加。

[変更差分](https://github.com/AkitoYamashita/slnk/compare/v1.0.1...v1.0.2)

## v1.0.1 — 2026-12-03

リンク管理に加え、ファイルの取得・展開と初期ツールのセットアップを追加しました。

- `slnk download URL --output FILE`を追加。HTTP/HTTPSで取得し、`--sha256`によるハッシュ照合に対応。既存ファイルは上書きせず、失敗したダウンロードを保存先に残さない処理を実装。
- `slnk extract ARCHIVE --dest DIRECTORY`を追加。ZIP・tar・tar.gz・tgzを外部コマンドなしで展開。既存ファイルの上書きと、展開先の外への書き込みを防止。
- `slnk bootstrap`を追加。同梱スクリプトと設定例をカレントディレクトリの`bootstrap/`へ展開し、既存ファイルは保持。
- `bootstrap --run`を追加。展開後にOSに対応するbootstrapスクリプトを実行。
- ツールごとの`setup_*`を個別実行可能なファイルに分割。bootstrapは配置先を渡して呼び出すプリセットとし、既定の配置先を`~/bin`に設定。y/n確認とPATHの自動変更は行わない。
- この版の既定対象はBash側がtask・makers・jq・yq、Windows側がtask・makers・yq。Pythonは個別setupとして同梱。
- 設定例を`examples/slnk.yaml`から`bootstrap/slnk-example.yaml`へ移動。
- ローカルHTTP、ダミー配布物、一時ディレクトリを使う取得・展開・セットアップのテストを追加。

Windowsのjq導入とPython用setupの扱いは、v1.0.2で変更しています。

[変更差分](https://github.com/AkitoYamashita/slnk/compare/v1.0.0...v1.0.1)

## v1.0.0 — 2026-12-02

v0.3.2からREADMEを調整し、バージョンを1.0.0に更新しました。

- このタグ間では、アプリ本体の機能変更はありません。

[変更差分](https://github.com/AkitoYamashita/slnk/compare/v0.3.2...v1.0.0)

## v0.3.2 — 2026-12-02

Windowsの開発者モードを明示的に有効化するコマンドと、シェル共通の導入ワンライナーを追加しました。

- `slnk windows-devmode enable`を追加。必要な場合にUACで昇格し、開発者モードを有効化。通常のリンク操作や導入時には自動変更しない。
- シンボリックリンク作成権限がない場合の案内に、Junction / HardLinkで利用できることと、有効化コマンドを表示。
- Windows PowerShell・PowerShell 7・Git Bash・macOSのzsh・Linux/WSLのbash向けに、同じ導入ワンライナーをREADMEへ追加。
- 開発者モード操作のテストと、共通ワンライナーのシェル別テストを追加。

[変更差分](https://github.com/AkitoYamashita/slnk/compare/v0.3.1...v0.3.2)

## v0.3.1 — 2026-12-02

同じタグで再リリースしたとき、既存Releaseが下書きのまま残るケースを修正しました。

- 既存Releaseへのアセットアップロード成功後、`--draft=false`で公開状態にする処理を追加。
- アプリ本体の機能変更はありません。

[変更差分](https://github.com/AkitoYamashita/slnk/compare/v0.3.0...v0.3.1)

## v0.3.0 — 2026-12-02

実装をRustからGoへ移行し、Windowsでシンボリックリンクの作成権限がない環境にも対応しました。

移行理由は、GoのツールチェーンをZIPなどの配布アーカイブから展開して配置でき、管理者権限やシステムへのインストールに頼らず開発環境を揃えやすいためです。

- Go 1.25.6以上を対象に再実装。アプリのバージョン管理を`VERSION`へ集約し、配布アーカイブ・チェックサム・ライセンス通知の生成もGoへ移行。
- Windowsでシンボリックリンク作成が権限不足になった場合、ディレクトリはジャンクション、ファイルはハードリンクへ切り替える処理を追加。ハードリンクは同じボリューム内に限定。
- status・install・uninstallを代替リンクへ対応させ、リンク先が消えたジャンクションの削除処理を修正。
- statusのパス表示にリンク種別のアイコンを追加。install / statusでシンボリックリンク作成権限がない場合の案内を追加。
- slnk導入先をカレントディレクトリへ固定。配置先指定やPATH追加を外し、同じ場所にある既存バイナリだけをSKIP対象に変更。
- Git Bash / MSYS / CygwinからWindows用セットアップへ引き継ぐ処理を追加。
- Taskfileに開発・配布用タスクと、`release` / `unrelease`を追加。`unrelease`はGitタグを削除する処理で、GitHub Release自体は削除しない。
- 同じタグの再リリースで、既存Releaseの同名アセットを更新する処理を追加。

[変更差分](https://github.com/AkitoYamashita/slnk/compare/v0.2.0...v0.3.0)

## v0.2.0 — 2026-12-02

コマンドの表示と配布形式を整理しました。

- `slnk version` / `--version` / `-V`を追加。設定ファイルなしでバージョン確認が可能。
- status・install・uninstallの表示を整理。リンクの経路、ホームディレクトリの`~/`表記、端末での色分け、全件正常時のバナーを追加。
- statusでリンク先の不一致、リンクではない既存パス、中継リンクの不整合などを区別して表示。
- 配布物の名前を`slnk-v<version>-windows-x64`など、OS・CPUが分かる形式へ変更し、導入スクリプトも追従。
- 導入スクリプトはバイナリだけを配置するように変更。配置先への`slnk-notices/`作成を廃止し、ライセンス通知は配布アーカイブに同梱。
- バージョンタグのpushから、テスト・ビルド後にReleaseを自動公開するワークフローへ変更。
- Cargo.lockのバージョンを更新し、`--locked`でのビルドに対応。

[変更差分](https://github.com/AkitoYamashita/slnk/compare/v0.1.0...v0.2.0)

## v0.1.0 — 2026-12-02

Rust実装による初回バージョンです。

- YAML設定に基づく`status` / `install` / `uninstall`を実装。
- グループ指定、`--config`、`via`による二段リンク、フィールド単位のOS別設定に対応。
- 既存パスを保持するinstallと、設定に一致するリンクのみを解除するuninstallを実装。明示的な`uninstall -f`には重要ディレクトリの削除保護を実装。
- Windows x64・Linux x64・macOS Intel / Apple Silicon向けのCIと配布処理を追加。
- PowerShell / Bashの導入スクリプトと、配布アーカイブのSHA-256照合を追加。当時の既定導入先は`~/bin`。
- MITライセンス、設定例、利用・開発ドキュメントを整備。

[タグ時点のソース](https://github.com/AkitoYamashita/slnk/tree/v0.1.0)

## v0.0.1 — 2022-06-05

Bashスクリプトでリンク管理ツールの原型を作成しました。現在のリンク管理の基本となる設定形式と操作は、この段階から備えています。

- YAML設定を読み込み、`status`で状態確認、`install`でリンク作成、`uninstall`でリンク解除を実行。コマンド省略時はstatus、グループ省略時は全グループを処理。
- `src` / `dest`による直接リンクと、`via`を挟む二段リンク（`dest -> via -> src`）に対応。
- `src@windows` / `via@mac` / `dest@linux`など、フィールド単位のOS別設定と`~/`の展開に対応。
- installは親ディレクトリを作成し、既存のリンクや実体を上書きせずSKIP・競合を表示。通常のuninstallは設定に一致するリンクのみ解除。
- `uninstall -f`で配置先・中継パスを強制削除する操作を用意。当時は`rm -rf`による削除で、後のバイナリ版で追加した重要ディレクトリの削除保護は未実装。
- statusに`OK` / `NG` / `MISSING`とリンク経路を表示。端末での色分け、ホーム配下の`~/`表記、全件正常時のバナーに対応。不一致があれば終了コード1を返す。
- macOS・Linuxと、WindowsのBash環境を判別。Windowsでは実シンボリックリンクを作成し、ディレクトリには`mklink /D`を使用。

実行にはBash・jq・yqなどの外部コマンドが必要でした。設定ファイルの場所はスクリプト内で固定しており、ジャンクション／ハードリンクへの自動切り替えや、download・extract・bootstrapは後のバージョンで追加しています。
