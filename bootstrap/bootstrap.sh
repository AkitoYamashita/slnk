#!/usr/bin/env bash
set -euo pipefail
# 導入先：各setupへ明示的に渡す。
TASK_INSTALL_DIR="$HOME/bin"
MAKERS_INSTALL_DIR="$HOME/bin"
JQ_INSTALL_DIR="$HOME/bin"
YQ_INSTALL_DIR="$HOME/bin"
MISE_INSTALL_DIR="$HOME/bin"
script_dir=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)
case "$(uname -s)" in
    MINGW*|MSYS*|CYGWIN*)
        exec powershell.exe -NoProfile -ExecutionPolicy Bypass -File "$(cygpath -aw "$script_dir/bootstrap.ps1")" ;;
esac
printf 'task: %s\nmakers: %s\njq: %s\nyq: %s\nmise: %s\n' "$TASK_INSTALL_DIR" "$MAKERS_INSTALL_DIR" "$JQ_INSTALL_DIR" "$YQ_INSTALL_DIR" "$MISE_INSTALL_DIR"
mkdir -p "$TASK_INSTALL_DIR" "$MAKERS_INSTALL_DIR" "$JQ_INSTALL_DIR" "$YQ_INSTALL_DIR" "$MISE_INSTALL_DIR"
# jqを先に用意し、必要なsetupへそのパスを渡す。
bash "$script_dir/setup_jq.sh" "$JQ_INSTALL_DIR"
bash "$script_dir/setup_task.sh" "$TASK_INSTALL_DIR"
bash "$script_dir/setup_makers.sh" "$MAKERS_INSTALL_DIR" "$JQ_INSTALL_DIR/jq"
bash "$script_dir/setup_yq.sh" "$YQ_INSTALL_DIR"
bash "$script_dir/setup_mise.sh" "$MISE_INSTALL_DIR" "$JQ_INSTALL_DIR/jq"
printf '[ok] complete; PATH unchanged. You may remove: %s\n' "$script_dir"