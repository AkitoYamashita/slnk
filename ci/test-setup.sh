#!/usr/bin/env bash
set -euo pipefail
# 通信を模擬し、一時ディレクトリだけで検証する。
root=$(cd "$(dirname "$0")/.." && pwd)
tmp=$(mktemp -d)
trap 'rm -rf -- "$tmp"' EXIT
export FIXTURE="$tmp" BAD_HASH=0
mkdir -p "$tmp/mock" "$tmp/source/slnk-0.1.0-x86_64-unknown-linux-gnu/rust-licenses"
bundle="$tmp/source/slnk-0.1.0-x86_64-unknown-linux-gnu"
for file in slnk LICENSE THIRD_PARTY_LICENSES.txt RUST_COPYRIGHT.html rust-licenses/MIT; do
    echo fixture > "$bundle/$file"
done
printf '#!/bin/sh\necho fixture\n' > "$bundle/slnk"
tar -czf "$tmp/source.tar.gz" -C "$tmp/source" slnk-0.1.0-x86_64-unknown-linux-gnu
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
echo download >> "$FIXTURE/calls"
case "$url" in
    */latest) printf 'https://github.com/AkitoYamashita/slnk/releases/tag/v0.1.0';;
    *.sha256)
        if [[ "$BAD_HASH" == 1 ]]; then hash=$(printf '%064d' 0)
        elif command -v sha256sum >/dev/null; then hash=$(sha256sum "$FIXTURE/source.tar.gz"); hash=${hash%% *}
        else hash=$(shasum -a 256 "$FIXTURE/source.tar.gz"); hash=${hash%% *}; fi
        printf '%s  slnk-0.1.0-x86_64-unknown-linux-gnu.tar.gz\n' "$hash" > "$out";;
    *) cp "$FIXTURE/source.tar.gz" "$out";;
esac
MOCK
chmod +x "$tmp/mock/"*
export PATH="$tmp/mock:/usr/bin:/bin"
bash "$root/setup_slnk.sh" "$tmp/output"
cmp "$bundle/slnk" "$tmp/output/slnk"
[[ -x "$tmp/output/slnk" ]]
[[ -f "$tmp/output/slnk-notices/slnk-0.1.0-x86_64-unknown-linux-gnu/LICENSE" ]]
bash "$root/setup_slnk.sh" "$tmp/output"
[[ $(wc -l < "$tmp/calls") -eq 3 ]]
printf '#!/usr/bin/env bash\nexit 0\n' > "$tmp/mock/slnk"
chmod +x "$tmp/mock/slnk"
bash "$root/setup_slnk.sh" "$tmp/path-skip"
[[ $(wc -l < "$tmp/calls") -eq 3 ]]
rm "$tmp/mock/slnk"
export BAD_HASH=1
if bash "$root/setup_slnk.sh" "$tmp/bad" 0.1.0; then echo 'Bad checksum accepted' >&2; exit 1; fi
[[ ! -e "$tmp/bad/slnk" ]]
echo '[ok] Bash installer tests'
