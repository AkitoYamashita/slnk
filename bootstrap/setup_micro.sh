#!/usr/bin/env bash
set -euo pipefail
install_dir=${1:-"$HOME/bin"}
mkdir -p -- "$install_dir"
found=$(command -v "micro" || true)
if [[ -e "$install_dir/micro" || -L "$install_dir/micro" || -n "$found" ]]; then
    echo '[SKIP] micro already exists'
    exit 0
fi
mise_bin=${2:-"$install_dir/mise"}
if [[ $# -lt 2 && ! -x "$mise_bin" ]]; then mise_bin=$(command -v mise || true); fi
if [[ ! -f "$mise_bin" || ! -x "$mise_bin" ]]; then
    printf 'mise executable not found: %s\n' "$mise_bin" >&2
    exit 1
fi
work=$(mktemp -d "$install_dir/.micro-XXXXXXXX")
trap 'rm -rf -- "$work"' EXIT
"$mise_bin" install-into micro@latest "$work/package"
binary=$(find "$work/package" -type f -name micro -print -quit)
[[ -n "$binary" && -x "$binary" ]] || { echo 'Missing micro executable' >&2; exit 1; }
ln "$binary" "$install_dir/micro"
echo "[OK] installed: $install_dir/micro"
