#!/usr/bin/env bash
set -euo pipefail
install_dir=${1:-"$HOME/bin"}
mkdir -p -- "$install_dir"
found=$(command -v "herdr" || true)
if [[ -e "$install_dir/herdr" || -L "$install_dir/herdr" || -n "$found" ]]; then
    echo '[SKIP] herdr already exists'
    exit 0
fi
mise_bin=${2:-"$install_dir/mise"}
if [[ $# -lt 2 && ! -x "$mise_bin" ]]; then mise_bin=$(command -v mise || true); fi
if [[ ! -f "$mise_bin" || ! -x "$mise_bin" ]]; then
    printf 'mise executable not found: %s\n' "$mise_bin" >&2
    exit 1
fi
work=$(mktemp -d "$install_dir/.herdr-XXXXXXXX")
trap 'rm -rf -- "$work"' EXIT
"$mise_bin" install-into herdr@latest "$work/package"
binary=$(find "$work/package" -type f -name herdr -print -quit)
[[ -n "$binary" && -x "$binary" ]] || { echo 'Missing herdr executable' >&2; exit 1; }
ln "$binary" "$install_dir/herdr"
echo "[OK] installed: $install_dir/herdr"
