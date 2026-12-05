#!/usr/bin/env bash
set -euo pipefail

# 実行したカレントディレクトリに配置する。既存ファイルは上書きしない。
version="${1:-latest}"
repository="${2:-AkitoYamashita/slnk}"
[[ $# -le 2 ]] || { echo 'Usage: setup_slnk.sh [version|latest] [owner/repository]' >&2; exit 1; }
# Git Bash/MSYS/Cygwinではカレントディレクトリを引き継いでWindows版へ渡す。
case "$(uname -s)" in
    MINGW*|MSYS*|CYGWIN*)
        [[ "$repository" =~ ^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$ ]] || { echo 'Invalid repository' >&2; exit 1; }
        # 既存ファイルの判定もPowerShellに任せる。
        for tool in curl cygpath powershell.exe; do
            command -v "$tool" >/dev/null || { printf '%s is required\n' "$tool" >&2; exit 1; }
        done
        tmp=$(mktemp -d)
        trap 'rm -rf -- "$tmp"' EXIT
        curl -fsSL --proto '=https' --proto-redir '=https' \
            "https://raw.githubusercontent.com/$repository/main/setup_slnk.ps1" -o "$tmp/setup_slnk.ps1"
        MSYS2_ARG_CONV_EXCL='*' powershell.exe -NoProfile -ExecutionPolicy Bypass \
            -File "$(cygpath -aw "$tmp/setup_slnk.ps1")" \
            -Version "$version" -Repository "$repository"
        exit $?
        ;;
esac
destination="$PWD/slnk"
if [[ -e "$destination" || -L "$destination" ]]; then
    printf '[SKIP] already exists: %s\n' "$destination"
    exit 0
fi
[[ "$repository" =~ ^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$ ]] || { echo 'Invalid repository' >&2; exit 1; }
case "$(uname -s)/$(uname -m)" in
    Linux/x86_64) target=linux-x64 ;;
    Linux/aarch64|Linux/arm64) target=linux-arm64 ;;
    Linux/armv6l|Linux/armv7l) target=linux-arm ;;
    Darwin/x86_64) target=mac-intel ;;
    Darwin/arm64) target=mac-apple-silicon ;;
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
name="slnk-v$version-$target"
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
if [[ -e "$destination" || -L "$destination" ]]; then
    printf '[SKIP] already exists: %s\n' "$destination"
    exit 0
fi
# noclobberで配置先を排他的に作り、途中で現れた既存ファイルも上書きしない。
(set -o noclobber; cat "$bundle/slnk" > "$destination")
chmod 755 "$destination"
printf '[OK] installed: %s\n' "$destination"
