#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."

ADDR="${WBP_LISTEN_ADDR:-${CCP_LISTEN_ADDR:-127.0.0.1:8790}}"
DATA_DIR="${WBP_DATA_DIR:-${CCP_DATA_DIR:-./data}}"
BIN="./bin/workbuddy2api-pure"
PORT="${ADDR##*:}"

if command -v lsof >/dev/null 2>&1 && lsof -iTCP:"$PORT" -sTCP:LISTEN -t >/dev/null 2>&1; then
  echo "workbuddy2api-pure 已在端口 $PORT 运行中 (http://$ADDR/)"
  exit 1
fi

if [ ! -x "$BIN" ] || [ "${REBUILD:-0}" = "1" ]; then
  if ! command -v go >/dev/null 2>&1; then
    echo "error: 未找到 $BIN 且未安装 go，无法编译" >&2
    exit 1
  fi
  echo "正在编译 $BIN ..."
  mkdir -p ./bin
  go build -o "$BIN" .
fi

echo "==========================================================="
echo "  workbuddy2api-pure"
echo
echo "  控制台   : http://$ADDR/"
echo "  OpenAI   : http://$ADDR/v1"
echo "  数据目录 : $DATA_DIR"
echo
echo "  保持此窗口打开，按 Ctrl+C 停止服务。"
echo "==========================================================="
echo

exec "$BIN" --addr "$ADDR" --data-dir "$DATA_DIR"
