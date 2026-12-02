#!/usr/bin/env bash
set -euo pipefail

# 導入先：必要に応じて変更。PATHは変更しない。
TASK_INSTALL_DIR="$HOME/bin"
MAKERS_INSTALL_DIR="$HOME/bin"
JQ_INSTALL_DIR="$HOME/bin"
YQ_INSTALL_DIR="$HOME/bin"
PYTHON_INSTALL_DIR="$HOME/bin/python"
# Pythonの系列。対応する最新版の配布物を選ぶ。
PYTHON_SERIES="3.13"

# スクリプトの親ディレクトリに配置したslnkを使う。PATHは検索しない。
script_dir=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)
slnk="$script_dir/../slnk"
case "$(uname -s)" in MINGW*|MSYS*|CYGWIN*) slnk="$script_dir/../slnk.exe";; esac
[[ -x "$slnk" ]] || { printf 'slnk not found: %s\n' "$slnk" >&2; exit 1; }
case "$(uname -s)/$(uname -m)" in
    Linux/x86_64) os=linux; arch=amd64; rust=x86_64-unknown-linux-musl; py=x86_64-unknown-linux-gnu ;;
    Darwin/x86_64) os=darwin; arch=amd64; rust=x86_64-apple-darwin; py=x86_64-apple-darwin ;;
    Darwin/arm64) os=darwin; arch=arm64; rust=aarch64-apple-darwin; py=aarch64-apple-darwin ;;
    MINGW*|MSYS*|CYGWIN*)
        # Windowsのexeを導入するのでPowerShell側へ渡す。
        exec powershell.exe -NoProfile -ExecutionPolicy Bypass -File "$(cygpath -aw "$script_dir/bootstrap.ps1")" ;;
    *) echo 'Unsupported OS/architecture' >&2; exit 1 ;;
esac
printf 'task: %s\nmakers: %s\njq: %s\nyq: %s\nPython: %s\n' "$TASK_INSTALL_DIR" "$MAKERS_INSTALL_DIR" "$JQ_INSTALL_DIR" "$YQ_INSTALL_DIR" "$PYTHON_INSTALL_DIR"
# 既存コマンド・配置済みファイルは上書きしない。空入力や非対話入力の終了はキャンセル。
printf 'Install missing tools? [y/N] '
answer=''; read -r answer || true
case "$answer" in y|Y|yes|YES) ;; *) echo '[SKIP] cancelled'; exit 0;; esac
work=$(mktemp -d "$script_dir/.download-XXXXXX")
trap 'rm -rf -- "$work"' EXIT

present() {
    local name=$1 dest=$2 found
    if [[ -e "$dest" || -L "$dest" ]]; then printf '[SKIP] already exists: %s\n' "$dest"; return 0; fi
    found=$(command -v "$name" || true)
    if [[ -n "$found" ]]; then printf '[SKIP] already on PATH: %s\n' "$found"; return 0; fi
    return 1
}
place() {
    local src=$1 dest=$2
    mkdir -p -- "$(dirname -- "$dest")"
    (set -o noclobber; cat -- "$src" > "$dest")
    chmod 755 "$dest"
    printf '[ok] installed: %s\n' "$dest"
}
# jq自体はJSON解析なしで取得する。以降のRelease検索に利用する。
if ! present jq "$JQ_INSTALL_DIR/jq"; then
    jq_os=$os; [[ "$os" != darwin ]] || jq_os=macos
    "$slnk" download "https://github.com/jqlang/jq/releases/latest/download/jq-$jq_os-$arch" --output "$work/jq"
    place "$work/jq" "$JQ_INSTALL_DIR/jq"
fi
jq_bin="$JQ_INSTALL_DIR/jq"
[[ -x "$jq_bin" ]] || jq_bin=$(command -v jq)
release_asset() {
    local repo=$1 pattern=$2 meta=$3
    "$slnk" download "https://api.github.com/repos/$repo/releases/latest" --output "$meta" >&2
    "$jq_bin" -er --arg pattern "$pattern" '[.assets[] | select(.name | test($pattern)) | .browser_download_url] | if length == 1 then .[0] else error("expected one matching release asset") end' "$meta"
}
if ! present task "$TASK_INSTALL_DIR/task"; then
    "$slnk" download "https://github.com/go-task/task/releases/latest/download/task_${os}_${arch}.tar.gz" --output "$work/task.tar.gz"
    "$slnk" extract "$work/task.tar.gz" --dest "$work/task"
    place "$work/task/task" "$TASK_INSTALL_DIR/task"
fi
if ! present makers "$MAKERS_INSTALL_DIR/makers"; then
    url=$(release_asset sagiegurari/cargo-make "^cargo-make-v.*-$rust\\.zip$" "$work/makers.json")
    "$slnk" download "$url" --output "$work/makers.zip"
    "$slnk" extract "$work/makers.zip" --dest "$work/makers"
    binary=$(find "$work/makers" -type f -name makers -print)
    [[ -n "$binary" && -f "$binary" ]] || { echo 'Expected one makers binary' >&2; exit 1; }
    place "$binary" "$MAKERS_INSTALL_DIR/makers"
fi
if ! present yq "$YQ_INSTALL_DIR/yq"; then
    "$slnk" download "https://github.com/mikefarah/yq/releases/latest/download/yq_${os}_${arch}" --output "$work/yq"
    place "$work/yq" "$YQ_INSTALL_DIR/yq"
fi
if ! present python3 "$PYTHON_INSTALL_DIR"; then
    series=${PYTHON_SERIES//./\\.}
    url=$(release_asset astral-sh/python-build-standalone "^cpython-$series\\.[0-9]+\\+[^-]+-$py-install_only\\.tar\\.gz$" "$work/python.json")
    "$slnk" download "$url" --output "$work/python.tar.gz"
    "$slnk" extract "$work/python.tar.gz" --dest "$work/python"
    [[ -f "$work/python/python/bin/python3" ]] || { echo 'Python runtime missing' >&2; exit 1; }
    mkdir -p -- "$(dirname -- "$PYTHON_INSTALL_DIR")"
    # mkdirで既存ディレクトリへの上書きを防ぐ。
    mkdir -- "$PYTHON_INSTALL_DIR"
    if ! cp -R "$work/python/python/." "$PYTHON_INSTALL_DIR/"; then
        echo "Incomplete Python installation: $PYTHON_INSTALL_DIR" >&2; exit 1
    fi
    printf '[ok] installed: %s\n' "$PYTHON_INSTALL_DIR"
fi
printf '[ok] complete; PATH unchanged. You may remove: %s\n' "$script_dir"