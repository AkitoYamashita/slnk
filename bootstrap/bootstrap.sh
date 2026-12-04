#!/usr/bin/env bash
set -euo pipefail
if (( $# > 1 )); then echo 'Usage: bootstrap.sh [INSTALL_DIR]' >&2; exit 2; fi
install_dir=${1:-"$HOME/bin"}
script_dir=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)
case "$(uname -s)" in
    MINGW*|MSYS*|CYGWIN*)
        exec powershell.exe -NoProfile -ExecutionPolicy Bypass -File "$(cygpath -aw "$script_dir/bootstrap.ps1")" -InstallDir "$(cygpath -aw "$install_dir")" ;;
esac
mkdir -p -- "$install_dir"
install_dir=$(cd -- "$install_dir" && pwd -P)
printf 'Install directory: %s\n' "$install_dir"

on_path=false
IFS=: read -r -a entries <<< "$PATH"
for entry in "${entries[@]}"; do
    if [[ "${entry:-.}" -ef "$install_dir" ]]; then on_path=true; break; fi
done
if [[ $on_path == false ]]; then
    login_shell=${SHELL:-sh}
    case "${login_shell##*/}" in
        zsh) profile="${ZDOTDIR:-$HOME}/.zshrc" ;;
        bash) profile="$HOME/.bashrc" ;;
        *) profile="$HOME/.profile" ;;
    esac
    printf 'Add %s to PATH in %s? [y/N] ' "$install_dir" "$profile"
    if IFS= read -r answer && [[ "$answer" =~ ^([Yy]|[Yy][Ee][Ss])$ ]]; then
        quoted=$(printf '%s' "$install_dir" | sed "s/'/'\\\\''/g")
        line="export PATH=\$PATH:'$quoted'"
        if ! grep -Fqx -- "$line" "$profile" 2>/dev/null; then printf '\n%s\n' "$line" >> "$profile"; fi
        export PATH="$PATH:$install_dir"
    fi
fi
bash "$script_dir/setup_jq.sh" "$install_dir"
bash "$script_dir/setup_yq.sh" "$install_dir"
bash "$script_dir/setup_task.sh" "$install_dir"
jq_bin="$install_dir/jq"
[[ -x "$jq_bin" ]] || jq_bin=$(command -v jq)
bash "$script_dir/setup_mise.sh" "$install_dir" "$jq_bin"
bash "$script_dir/setup_makers.sh" "$install_dir" "$jq_bin"
mise_bin="$install_dir/mise"
[[ -x "$mise_bin" ]] || mise_bin=$(command -v mise)
bash "$script_dir/setup_dasel.sh" "$install_dir" "$mise_bin"
bash "$script_dir/setup_micro.sh" "$install_dir" "$mise_bin"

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
