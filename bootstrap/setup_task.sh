#!/usr/bin/env bash
# 個別実行: bash ./setup_task.sh "$HOME/bin"
# 配置先・PATHに既存コマンドがあればSKIP。PATHは変更しない。
set -euo pipefail
[[ $# -le 1 ]] || { echo 'Too many arguments' >&2; exit 2; }
install_dir=${1:-"$HOME/bin"}
tool=task
# スクリプトの親ディレクトリに配置したslnkを使う。PATHは検索しない。
script_dir=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)
slnk="$script_dir/../slnk"
case "$(uname -s)" in MINGW*|MSYS*|CYGWIN*) slnk="$script_dir/../slnk.exe";; esac
[[ -x "$slnk" ]] || { printf 'slnk not found: %s\n' "$slnk" >&2; exit 1; }
case "$(uname -s)/$(uname -m)" in
    Linux/x86_64) os=linux; arch=amd64; rust=x86_64-unknown-linux-musl; py=x86_64-unknown-linux-gnu ;;
    Linux/aarch64|Linux/arm64) os=linux; arch=arm64; rust=aarch64-unknown-linux-musl; py=aarch64-unknown-linux-gnu ;;
    Linux/armv6l|Linux/armv7l) os=linux; arch=arm; rust=arm-unknown-linux-musleabihf; py=armv7-unknown-linux-gnueabihf ;;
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
    if [[ -n "$found" ]]; then printf '[SKIP] already on PATH: %s\n' "$found"; return 0; fi
    return 1
}
place() {
    local src=$1 dest=$2
    mkdir -p -- "$(dirname -- "$dest")"
    (set -o noclobber; cat -- "$src" > "$dest")
    chmod 755 "$dest"
    printf '[OK] installed: %s\n' "$dest"
}
if ! present task "$install_dir/task$ext"; then
    run_slnk download "https://github.com/go-task/task/releases/latest/download/task_${os}_${arch}.$suffix" --output "$work/task.$suffix"
    run_slnk extract "$work/task.$suffix" --dest "$work/task"
    place "$work/task/task$ext" "$install_dir/task$ext"
fi
