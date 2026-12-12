#!/usr/bin/env bash
# 個別実行: bash ./setup_mise.sh "$HOME/.local/bin"
# 配置先・PATHに既存コマンドがあればSKIP。PATHは変更しない。
set -euo pipefail
[[ $# -le 2 ]] || { echo 'Too many arguments' >&2; exit 2; }
install_dir=${1:-"$HOME/.local/bin"}
# 第2引数はjqのパス（省略時は配置先のjqまたはPATH）。
jq_bin=${2:-"$install_dir/jq"}
# スクリプトの親ディレクトリに配置したslnkを使う。PATHは検索しない。
script_dir=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)
slnk="$script_dir/../slnk"
case "$(uname -s)" in MINGW*|MSYS*|CYGWIN*) slnk="$script_dir/../slnk.exe";; esac
[[ -x "$slnk" ]] || { printf 'slnk not found: %s\n' "$slnk" >&2; exit 1; }
case "$(uname -s)/$(uname -m)" in
    Linux/x86_64) os=linux; platform=linux-x64-musl ;;
    Linux/aarch64|Linux/arm64) os=linux; platform=linux-arm64-musl ;;
    Linux/armv7l) os=linux; platform=linux-armv7-musl ;;
    Linux/armv6l)
        printf '[SKIP] mise has no official release for %s/%s\n' "$(uname -s)" "$(uname -m)"
        exit 0
        ;;
    Darwin/x86_64) os=darwin; platform=macos-x64 ;;
    Darwin/arm64) os=darwin; platform=macos-arm64 ;;
    MINGW*/x86_64|MSYS*/x86_64|CYGWIN*/x86_64) os=windows; platform=windows-x64 ;;
    *) echo 'Unsupported OS/architecture' >&2; exit 1 ;;
esac
# Windowsでも対応PS1を必要とせず、このファイルだけで処理する。
ext=''
if [[ "$os" == windows ]]; then ext=.exe; fi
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
release_asset() {
    local repo=$1 pattern=$2 meta=$3
    if [[ ! -x "$jq_bin" && -x "$jq_bin.exe" ]]; then jq_bin="$jq_bin.exe"; fi
    if [[ ! -x "$jq_bin" ]]; then jq_bin=$(command -v jq || true); fi
    [[ -n "$jq_bin" && -x "$jq_bin" ]] || { echo 'jq is required: run setup_jq.sh first, or pass its path.' >&2; return 1; }
    run_slnk download "https://api.github.com/repos/$repo/releases/latest" --output "$meta" >&2
    [[ "$os" != windows ]] || meta=$(cygpath -aw "$meta")
    "$jq_bin" -er --arg pattern "$pattern" '[.assets[] | select(.name | test($pattern)) | .browser_download_url] | if length == 1 then .[0] else error("expected one matching release asset") end' "$meta"
}
if ! present mise "$install_dir/mise$ext"; then
    # 公式Releaseの単体バイナリを取得する（Linuxは静的リンク版）。
    pattern="^mise-v.*-${platform}$"
    if [[ "$os" == windows ]]; then pattern="^mise-v.*-${platform}\\.exe$"; fi
    url=$(release_asset jdx/mise "$pattern" "$work/mise.json")
    run_slnk download "$url" --output "$work/mise$ext"
    place "$work/mise$ext" "$install_dir/mise$ext"
fi
