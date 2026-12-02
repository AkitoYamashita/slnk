#!/usr/bin/env bash
set -euo pipefail
# 通信を模擬し、一時ディレクトリだけで検証する。
root=$(cd "$(dirname "$0")/.." && pwd)
# テストの版はVERSIONに追従し、公開Releaseとは独立した模擬データを使う。
export FIXTURE_VERSION="$(tr -d '\r\n' < "$root/VERSION")"
tmp=$(mktemp -d)
trap 'rm -rf -- "$tmp"' EXIT
export FIXTURE="$tmp" BAD_HASH=0 SETUP_SOURCE="$root/setup_slnk.sh"
mkdir -p "$tmp/mock" "$tmp/source/slnk-v${FIXTURE_VERSION}-linux-x64/extra-docs"
bundle="$tmp/source/slnk-v${FIXTURE_VERSION}-linux-x64"
for file in slnk LICENSE THIRD_PARTY_LICENSES.txt README.md extra-docs/MIT; do
    echo fixture > "$bundle/$file"
done
printf '#!/bin/sh\necho fixture\n' > "$bundle/slnk"
tar -czf "$tmp/source.tar.gz" -C "$tmp/source" "slnk-v${FIXTURE_VERSION}-linux-x64"
cat > "$tmp/mock/uname" <<'MOCK'
#!/usr/bin/env bash
case "$1" in -s) echo Linux;; -m) echo x86_64;; esac
MOCK
cat > "$tmp/mock/curl" <<'MOCK'
#!/usr/bin/env bash
set -eu
out=''; url=''
while [[ $# -gt 0 ]]; do
    case "$1" in
        -o) out="$2"; shift 2;;
        https:*) url="$1"; shift;;
        *) shift;;
    esac
done
if [[ "$url" == https://raw.githubusercontent.com/AkitoYamashita/slnk/main/setup_slnk.sh ]]; then
    cat "$SETUP_SOURCE"
    exit 0
fi
echo download >> "$FIXTURE/calls"
case "$url" in
    */latest) printf '%s' "https://github.com/AkitoYamashita/slnk/releases/tag/v${FIXTURE_VERSION}";;
    *.sha256)
        if [[ "$BAD_HASH" == 1 ]]; then hash=$(printf '%064d' 0)
        elif command -v sha256sum >/dev/null; then hash=$(sha256sum "$FIXTURE/source.tar.gz"); hash=${hash%% *}
        else hash=$(shasum -a 256 "$FIXTURE/source.tar.gz"); hash=${hash%% *}; fi
        printf '%s  %s\n' "$hash" "slnk-v${FIXTURE_VERSION}-linux-x64.tar.gz" > "$out";;
    *) cp "$FIXTURE/source.tar.gz" "$out";;
esac
MOCK
chmod +x "$tmp/mock/"*
export PATH="$tmp/mock:/usr/bin:/bin"
bash -c 'set -e; script=$(curl -fsSL https://raw.githubusercontent.com/AkitoYamashita/slnk/main/setup_slnk.sh); bash -c "$script" -- "$@"' -- "$tmp/output"
cmp "$bundle/slnk" "$tmp/output/slnk"
[[ -x "$tmp/output/slnk" ]]
[[ $(find "$tmp/output" -mindepth 1 -maxdepth 1 | wc -l) -eq 1 ]]
bash "$root/setup_slnk.sh" "$tmp/output"
[[ $(wc -l < "$tmp/calls") -eq 3 ]]
printf '#!/usr/bin/env bash\nexit 0\n' > "$tmp/mock/slnk"
chmod +x "$tmp/mock/slnk"
bash "$root/setup_slnk.sh" "$tmp/path-skip"
[[ $(wc -l < "$tmp/calls") -eq 3 ]]
rm "$tmp/mock/slnk"
export BAD_HASH=1
if bash "$root/setup_slnk.sh" "$tmp/bad" "$FIXTURE_VERSION"; then echo 'Bad checksum accepted' >&2; exit 1; fi
[[ ! -e "$tmp/bad/slnk" ]]
echo '[ok] Bash installer tests'

# Windows分岐はPowerShell呼び出しを模擬し、ネットワークや実インストールを避ける。
cat > "$tmp/mock/uname" <<'MOCK'
#!/usr/bin/env bash
case "$1" in -s) echo MINGW64_NT;; -m) echo x86_64;; esac
MOCK
cat > "$tmp/mock/curl" <<'MOCK'
#!/usr/bin/env bash
set -eu
out=''; url=''
while [[ $# -gt 0 ]]; do
    case "$1" in -o) out="$2"; shift 2;; https:*) url="$1"; shift;; *) shift;; esac
done
[[ "$url" == https://raw.githubusercontent.com/AkitoYamashita/slnk/main/setup_slnk.ps1 ]]
echo fixture > "$out"
echo download >> "$FIXTURE/windows-calls"
MOCK
# Linux/macOSのCIでもWindowsへの引数受け渡しを検査する。
cygpath() { printf 'C:/converted%s\n' "$2"; }
powershell.exe() {
    printf '%s\n' "$@" > "$FIXTURE/powershell-args"
    return "${PS_TEST_EXIT:-0}"
}
export -f cygpath powershell.exe
bash "$root/setup_slnk.sh" "$tmp/windows bin" "$FIXTURE_VERSION"
[[ $(sed -n '4p' "$tmp/powershell-args") == '-File' ]]
[[ $(sed -n '7p' "$tmp/powershell-args") == "C:/converted$tmp/windows bin" ]]
[[ $(sed -n '9p' "$tmp/powershell-args") == "$FIXTURE_VERSION" ]]
[[ $(sed -n '11p' "$tmp/powershell-args") == 'AkitoYamashita/slnk' ]]
export PS_TEST_EXIT=23
if bash "$root/setup_slnk.sh" "$tmp/windows fail"; then
    echo 'PowerShell failure was ignored' >&2; exit 1
else
    [[ $? -eq 23 ]]
fi
export PS_TEST_EXIT=0
mkdir -p "$tmp/windows bin"
echo existing > "$tmp/windows bin/slnk.exe"
bash "$root/setup_slnk.sh" "$tmp/windows bin"
[[ $(wc -l < "$tmp/windows-calls") -eq 3 ]]
[[ $(cat "$tmp/windows bin/slnk.exe") == existing ]]
echo '[ok] Git Bash delegation tests'