#!/usr/bin/env bash
set -euo pipefail
# READMEの1行を使用し、通信・インストール・Windows設定変更はしない。
root=$(cd "$(dirname "$0")/.." && pwd)
line=$(sed -n '/^<!-- install-command -->$/,/^<!-- \/install-command -->$/p' "$root/README.md" | sed -n '3p')
[[ "$line" == 'echo '* ]] || { echo 'Shared install command not found' >&2; exit 1; }
tmp=$(mktemp -d)
trap 'rm -rf -- "$tmp"' EXIT
cat > "$tmp/curl" <<'MOCK'
#!/usr/bin/env bash
[[ "$*" == '-fsSL https://raw.githubusercontent.com/AkitoYamashita/slnk/main/setup_slnk.sh' ]] || exit 90
case "$BOOTSTRAP_TEST_MODE" in
    ok) printf '%s\n' 'printf "BOOTSTRAP_OK\n"';;
    download-fail) printf '%s\n' 'echo MUST_NOT_EXECUTE'; exit 22;;
    setup-fail) printf '%s\n' 'exit 23';;
esac
MOCK
chmod +x "$tmp/curl"
export PATH="$tmp:$PATH"
for shell in bash zsh; do
    if ! command -v "$shell" >/dev/null; then
        if [[ "$shell" == zsh && "${1:-}" == --require-zsh ]]; then echo 'zsh required' >&2; exit 1; fi
        continue
    fi
    options=(-f)
    if [[ "$shell" == bash ]]; then options=(--noprofile --norc); fi
    for flags in -c -ic; do
        for mode in ok download-fail setup-fail; do
            export BOOTSTRAP_TEST_MODE="$mode"
            code=0
            # zshの対話コメント無効の既定状態も検証する。
            if output=$("$shell" "${options[@]}" "$flags" "$line" 2>"$tmp/stderr"); then code=0; else code=$?; fi
            case "$mode" in
                ok) [[ "$code" -eq 0 && "$output" == BOOTSTRAP_OK ]];;
                download-fail) [[ "$code" -eq 22 && -z "$output" ]];;
                setup-fail) [[ "$code" -eq 23 && -z "$output" ]];;
            esac || { printf 'Failed: %s %s %s (exit %s)\n%s\n' "$shell" "$flags" "$mode" "$code" "$output" >&2; cat "$tmp/stderr" >&2; exit 1; }
        done
    done
    printf '[ok] shared bootstrap: %s\n' "$shell"
done
