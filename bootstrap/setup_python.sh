#!/usr/bin/env bash
# 個別実行: bash ./setup_python.sh "$HOME/bin"
# 配置先・PATHに既存コマンドがあればSKIP。PATHは変更しない。
set -euo pipefail
[[ $# -le 3 ]] || { echo 'Too many arguments' >&2; exit 2; }
install_dir=${1:-"$HOME/bin"}
tool=python
# 第2引数はPython系列、第3引数はjqのパス。ランタイムは配置先/pythonへ置く。
PYTHON_SERIES=${2:-3.13}
jq_bin=${3:-"$HOME/bin/jq"}
# スクリプトの親ディレクトリに配置したslnkを使う。PATHは検索しない。
script_dir=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)
slnk="$script_dir/../slnk"
case "$(uname -s)" in MINGW*|MSYS*|CYGWIN*) slnk="$script_dir/../slnk.exe";; esac
[[ -x "$slnk" ]] || { printf 'slnk not found: %s\n' "$slnk" >&2; exit 1; }
case "$(uname -s)/$(uname -m)" in
    Linux/x86_64) os=linux; arch=amd64; rust=x86_64-unknown-linux-musl; py=x86_64-unknown-linux-gnu ;;
    Darwin/x86_64) os=darwin; arch=amd64; rust=x86_64-apple-darwin; py=x86_64-apple-darwin ;;
    Darwin/arm64) os=darwin; arch=arm64; rust=aarch64-apple-darwin; py=aarch64-apple-darwin ;;
    MINGW*/x86_64|MSYS*/x86_64|CYGWIN*/x86_64) os=windows; arch=amd64; rust=x86_64-pc-windows-msvc; py=x86_64-pc-windows-msvc ;;
    *) echo 'Unsupported OS/architecture' >&2; exit 1 ;;
esac
# Windowsでも対応PS1を必要とせず、このファイルだけで処理する。
ext=''; suffix=tar.gz
if [[ "$os" == windows ]]; then ext=.exe; suffix=zip; fi
run_slnk() {
    local args=("$@") i
    if [[ "$os" == windows ]]; then
        if [[ "${args[0]}" == extract ]]; then args[1]=$(cygpath -aw "${args[1]}"); fi
        for ((i=0; i<${#args[@]}; i++)); do
            if [[ "${args[i]}" == --output || "${args[i]}" == --dest ]]; then
                i=$((i+1)); args[i]=$(cygpath -aw "${args[i]}")
            fi
        done
    fi
    "$slnk" "${args[@]}"
}
work=$(mktemp -d "$script_dir/.download-XXXXXX")
trap 'rm -rf -- "$work"' EXIT
present() {
    local name=$1 dest=$2 found
    if [[ -e "$dest" || -L "$dest" ]]; then printf '[SKIP] already exists: %s\n' "$dest"; return 0; fi
    found=$(command -v "$name" || true)
    if [[ "$name" == python && "$found" == *WindowsApps* ]]; then found=''; fi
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
release_asset() {
    local repo=$1 pattern=$2 meta=$3
    if [[ ! -x "$jq_bin" && -x "$jq_bin.exe" ]]; then jq_bin="$jq_bin.exe"; fi
    if [[ ! -x "$jq_bin" ]]; then jq_bin=$(command -v jq || true); fi
    [[ -n "$jq_bin" && -x "$jq_bin" ]] || { echo 'jq is required: run setup_jq.sh first, or pass its path.' >&2; return 1; }
    run_slnk download "https://api.github.com/repos/$repo/releases/latest" --output "$meta" >&2
    [[ "$os" != windows ]] || meta=$(cygpath -aw "$meta")
    "$jq_bin" -er --arg pattern "$pattern" '[.assets[] | select(.name | test($pattern)) | .browser_download_url] | if length == 1 then .[0] else error("expected one matching release asset") end' "$meta"
}
PYTHON_INSTALL_DIR="$install_dir/python"
python_command=python3; python_binary=bin/python3
if [[ "$os" == windows ]]; then python_command=python; python_binary=python.exe; fi
if ! present "$python_command" "$PYTHON_INSTALL_DIR"; then
    series=${PYTHON_SERIES//./\\.}
    url=$(release_asset astral-sh/python-build-standalone "^cpython-$series\\.[0-9]+\\+[^-]+-$py-install_only\\.tar\\.gz$" "$work/python.json")
    run_slnk download "$url" --output "$work/python.tar.gz"
    run_slnk extract "$work/python.tar.gz" --dest "$work/python"
    [[ -f "$work/python/python/$python_binary" ]] || { echo 'Python runtime missing' >&2; exit 1; }
    mkdir -p -- "$(dirname -- "$PYTHON_INSTALL_DIR")"
    # mkdirで既存ディレクトリへの上書きを防ぐ。
    mkdir -- "$PYTHON_INSTALL_DIR"
    if ! cp -R "$work/python/python/." "$PYTHON_INSTALL_DIR/"; then
        echo "Incomplete Python installation: $PYTHON_INSTALL_DIR" >&2; exit 1
    fi
    printf '[ok] installed: %s\n' "$PYTHON_INSTALL_DIR"
fi
