#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."

if ! command -v go >/dev/null 2>&1; then
  echo "error: go is required for local development" >&2
  exit 1
fi

AIR_BIN=""
if command -v air >/dev/null 2>&1; then
  AIR_BIN="$(command -v air)"
else
  GOPATH_BIN="$(go env GOBIN)"
  if [ -z "$GOPATH_BIN" ]; then
    GOPATH_BIN="$(go env GOPATH)/bin"
  fi
  if [ -x "$GOPATH_BIN/air" ]; then
    AIR_BIN="$GOPATH_BIN/air"
  else
    echo "air not found, installing github.com/air-verse/air@latest ..."
    go install github.com/air-verse/air@latest
    AIR_BIN="$GOPATH_BIN/air"
  fi
fi

if [ ! -x "$AIR_BIN" ]; then
  echo "error: failed to locate or install air" >&2
  exit 1
fi

# 支持通过环境变量覆盖监听地址或数据目录（默认读取 .air.toml）
DEV_ADDR="${DEV_ADDR:-127.0.0.1:8790}"
DEV_DATA_DIR="${DEV_DATA_DIR:-./data}"

echo "Starting codebuddy-cli-proxy in hot-reload mode:"
echo "  air      : $AIR_BIN"
echo "  addr     : http://$DEV_ADDR/"
echo "  data dir : $DEV_DATA_DIR"
echo "  web dir  : ./web (live from disk, refresh browser to apply)"

exec "$AIR_BIN" -c .air.toml -- --addr "$DEV_ADDR" --data-dir "$DEV_DATA_DIR" --web-dir ./web
