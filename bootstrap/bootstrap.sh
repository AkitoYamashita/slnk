#!/usr/bin/env bash
set -euo pipefail
install_dir="$HOME/bin"
if (( $# > 1 )); then echo 'Usage: bootstrap.sh [INSTALL_DIR]' >&2; exit 2; fi
install_dir=${1:-"$install_dir"}
script_dir=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)
case "$(uname -s)" in
    MINGW*|MSYS*|CYGWIN*)
        exec powershell.exe -NoProfile -ExecutionPolicy Bypass -File "$(cygpath -aw "$script_dir/bootstrap.ps1")" -InstallDir "$(cygpath -aw "$install_dir")" ;;
esac
mkdir -p -- "$install_dir"
install_dir=$(cd -- "$install_dir" && pwd -P)
printf 'Install directory: %s\n' "$install_dir"

ensure_path_entry() {
    local dir=$1 entry login_shell profile answer quoted line
    local -a entries
    IFS=: read -r -a entries <<< "$PATH"
    for entry in "${entries[@]}"; do
        if [[ $entry == "$dir" || "${entry:-.}" -ef "$dir" ]]; then return 0; fi
    done
    login_shell=${SHELL:-sh}
    case "${login_shell##*/}" in
        zsh) profile="${ZDOTDIR:-$HOME}/.zshrc" ;;
        bash) profile="$HOME/.bashrc" ;;
        *) profile="$HOME/.profile" ;;
    esac
    printf 'Add %s to PATH in %s? [y/N] ' "$dir" "$profile"
    if IFS= read -r answer && [[ "$answer" =~ ^([Yy]|[Yy][Ee][Ss])$ ]]; then
        quoted=$(printf '%s' "$dir" | sed "s/'/'\\\\''/g")
        line="export PATH=\$PATH:'$quoted'"
        if ! grep -Fqx -- "$line" "$profile" 2>/dev/null; then printf '\n%s\n' "$line" >> "$profile"; fi
        export PATH="$PATH:$dir"
    fi
}

home_bin="$HOME/bin"
local_bin="$HOME/.local/bin"
ensure_path_entry "$home_bin"
if [[ ! "$local_bin" -ef "$home_bin" ]]; then
    ensure_path_entry "$local_bin"
fi
if [[ ! "$install_dir" -ef "$home_bin" && ! "$install_dir" -ef "$local_bin" ]]; then
    ensure_path_entry "$install_dir"
fi
for tool in jq yq task; do bash "$script_dir/setup_$tool.sh" "$install_dir"; done
jq_bin="$install_dir/jq"
[[ -x "$jq_bin" ]] || jq_bin=$(command -v jq)
for tool in mise makers; do bash "$script_dir/setup_$tool.sh" "$install_dir" "$jq_bin"; done
mise_bin="$install_dir/mise"
[[ -x "$mise_bin" ]] || mise_bin=$(command -v mise || true)
if [[ -n "$mise_bin" && -x "$mise_bin" ]]; then
    for tool in dasel micro herdr; do bash "$script_dir/setup_$tool.sh" "$install_dir" "$mise_bin"; done
else
    echo '[SKIP] dasel/micro/herdr (mise not available)'
fi


# 取得したい公開リポジトリのZIP URLを追加する。不要なら配列を空にする。
repository_urls=(
    # 'https://github.com/AkitoYamashita/slnk/archive/refs/heads/main.zip'
    # 'https://[host]/[user]/[repository]/archive/refs/heads/[branch].zip'
)
# ZIPをtmp直下へ保存し、順番に同じtmpへ展開する。
mkdir -p -- "$script_dir/tmp"
for url in ${repository_urls[@]+"${repository_urls[@]}"}; do
    repository="${url%%/archive/*}"
    archive="$script_dir/tmp/${repository##*/}.zip"
    "$script_dir/../slnk" download "$url" --output "$archive"
    "$script_dir/../slnk" extract "$archive" --dest "$script_dir/tmp"
done

printf '[COMPLETE] You may remove: %s\n' "$script_dir"
