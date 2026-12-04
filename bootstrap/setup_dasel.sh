#!/usr/bin/env bash
set -euo pipefail
install_dir=${1:-"$HOME/bin"}
mkdir -p -- "$install_dir"
found=$(command -v "dasel" || true)
if [[ -e "$install_dir/dasel" || -L "$install_dir/dasel" || -n "$found" ]]; then
    echo '[SKIP] dasel already exists'
    exit 0
fi
mise_bin=${2:-"$install_dir/mise"}
if [[ $# -lt 2 && ! -x "$mise_bin" ]]; then mise_bin=$(command -v mise || true); fi
if [[ ! -f "$mise_bin" || ! -x "$mise_bin" ]]; then
    printf 'mise executable not found: %s\n' "$mise_bin" >&2
    exit 1
fi
work=$(mktemp -d "$install_dir/.dasel-XXXXXXXX")
trap 'rm -rf -- "$work"' EXIT
"$mise_bin" install-into dasel@latest "$work/package"
binary=$(find "$work/package" -type f -name dasel -print -quit)
[[ -n "$binary" && -x "$binary" ]] || { echo 'Missing dasel executable' >&2; exit 1; }
ln "$binary" "$install_dir/dasel"
echo "[OK] installed: $install_dir/dasel"
