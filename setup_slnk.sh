#!/usr/bin/env bash
set -euo pipefail

# 配置先の既定値は ~/bin。例: bash setup_slnk.sh "$HOME/tools/bin" 0.1.0

install_dir="${1:-$HOME/bin}"
version="${2:-latest}"
repository="${3:-AkitoYamashita/slnk}"
[[ $# -le 3 ]] || { echo 'Usage: setup_slnk.sh [directory] [version|latest] [owner/repository]' >&2; exit 1; }
destination="$install_dir/slnk"
if [[ -e "$destination" || -L "$destination" ]]; then
    printf '[SKIP] already exists: %s\n' "$destination"
    exit 0
fi
if command -v slnk >/dev/null 2>&1; then
    printf '[SKIP] already on PATH: %s\n' "$(command -v slnk)"
    exit 0
fi
[[ "$repository" =~ ^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$ ]] || { echo 'Invalid repository' >&2; exit 1; }
case "$(uname -s)/$(uname -m)" in
    Linux/x86_64) target=x86_64-unknown-linux-gnu ;;
    Darwin/x86_64) target=x86_64-apple-darwin ;;
    Darwin/arm64) target=aarch64-apple-darwin ;;
    *) echo 'No release for this OS/architecture. On Windows use setup_slnk.ps1.' >&2; exit 1 ;;
esac
command -v curl >/dev/null || { echo 'curl is required' >&2; exit 1; }
# 最新版のタグはGitHubのリダイレクトから取得し、jq等は不要にする。
if [[ "$version" == latest ]]; then
    resolved=$(curl -fsSL --proto '=https' --proto-redir '=https' -o /dev/null -w '%{url_effective}' "https://github.com/$repository/releases/latest")
    version="${resolved##*/}"
fi
version="${version#v}"
[[ "$version" =~ ^[0-9]+\.[0-9]+\.[0-9]+(-[A-Za-z0-9.-]+)?(\+[A-Za-z0-9.-]+)?$ ]] || { echo 'Invalid release version' >&2; exit 1; }
name="slnk-$version-$target"
archive="$name.tar.gz"
url="https://github.com/$repository/releases/download/v$version/$archive"
tmp=$(mktemp -d)
trap 'rm -rf -- "$tmp"' EXIT
curl -fsSL --proto '=https' --proto-redir '=https' "$url" -o "$tmp/$archive"
curl -fsSL --proto '=https' --proto-redir '=https' "$url.sha256" -o "$tmp/checksum"
read -r expected filename < "$tmp/checksum"
[[ "$expected" =~ ^[0-9a-fA-F]{64}$ && "${filename#\*}" == "$archive" ]] || { echo 'Invalid checksum file' >&2; exit 1; }
if command -v sha256sum >/dev/null 2>&1; then
    actual=$(sha256sum "$tmp/$archive")
else
    actual=$(shasum -a 256 "$tmp/$archive")
fi
[[ "${actual%% *}" == "$expected" ]] || { echo 'SHA-256 mismatch' >&2; exit 1; }
tar -xzf "$tmp/$archive" -C "$tmp"
bundle="$tmp/$name"
[[ -f "$bundle/slnk" && ! -L "$bundle/slnk" ]] || { echo 'Release binary is missing' >&2; exit 1; }
mkdir -p -- "$install_dir"
if [[ -e "$destination" || -L "$destination" ]]; then
    printf '[SKIP] already exists: %s\n' "$destination"
    exit 0
fi
notices="$install_dir/slnk-notices/$name"
mkdir -p -- "$notices"
for file in LICENSE THIRD_PARTY_LICENSES.txt RUST_COPYRIGHT.html rust-licenses; do
    cp -R "$bundle/$file" "$notices/"
done
# noclobberで配置先を排他的に作り、途中で現れた既存ファイルも上書きしない。
(set -o noclobber; cat "$bundle/slnk" > "$destination")
chmod 755 "$destination"
printf '[ok] installed: %s\n' "$destination"
echo '[info] Add the installation directory to PATH if needed; PATH was not modified.'
