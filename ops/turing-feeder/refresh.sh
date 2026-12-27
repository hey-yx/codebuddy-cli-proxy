#!/bin/sh
set -eu

INTERVAL="${REFRESH_INTERVAL_SECONDS:-180}"
VENDOR_DIR="${VENDOR_DIR:-/opt/turing-vendor}"
OUTPUT_DIR="${OUTPUT_DIR:-/turing-token}"
OUTPUT_FILE="${OUTPUT_FILE:-$OUTPUT_DIR/device-token.txt}"
MAX_BYTES=1024
STOP=0

trap 'STOP=1' TERM INT

mkdir -p "$OUTPUT_DIR"

refresh_once() {
  if [ ! -f "$VENDOR_DIR/node.exe" ] || [ ! -d "$VENDOR_DIR/turing-sdk" ]; then
    echo "[turing-feeder] 缺少闭源依赖：$VENDOR_DIR/node.exe 或 $VENDOR_DIR/turing-sdk/（见 ops/turing-feeder/README.md）" >&2
    return 1
  fi

  out_file="$(mktemp)"
  err_file="$(mktemp)"
  tmp_target=""
  cleanup() {
    rm -f "$out_file" "$err_file"
    if [ -n "$tmp_target" ] && [ -f "$tmp_target" ]; then
      rm -f "$tmp_target"
    fi
  }

  # Redirect stdout/stderr to temp files so wineserver inheriting pipe FDs
  # can never block shell command substitution.
  if ! timeout 60 wine64 "$VENDOR_DIR/node.exe" /app/gen-token.cjs >"$out_file" 2>"$err_file" </dev/null; then
    echo "[turing-feeder] 生成失败：$(head -c 300 "$err_file" | tr '\r\n' ' ')" >&2
    cleanup
    return 1
  fi

  token="$(tr -d '\r' < "$out_file" | awk 'NF{line=$0} END{print line}' | sed 's/^[[:space:]]*//;s/[[:space:]]*$//')"
  if [ -z "$token" ]; then
    echo "[turing-feeder] 输出为空：$(head -c 300 "$err_file" | tr '\r\n' ' ')" >&2
    cleanup
    return 1
  fi

  byte_len="$(printf '%s' "$token" | wc -c | tr -d ' ')"
  if [ "$byte_len" -gt "$MAX_BYTES" ]; then
    echo "[turing-feeder] 输出超过 ${MAX_BYTES} 字节上限 (${byte_len}B)，已丢弃" >&2
    cleanup
    return 1
  fi

  tmp_target="$(mktemp "$OUTPUT_DIR/.device-token.XXXXXX")"
  printf '%s\n' "$token" > "$tmp_target"
  chmod 0644 "$tmp_target"
  mv -f "$tmp_target" "$OUTPUT_FILE"
  tmp_target=""

  echo "[turing-feeder] 已刷新 $OUTPUT_FILE (${byte_len}B)"
  cleanup
  return 0
}

echo "[turing-feeder] 启动，刷新间隔 ${INTERVAL}s，输出目标 $OUTPUT_FILE"
while [ "$STOP" -eq 0 ]; do
  refresh_once || true
  slept=0
  while [ "$STOP" -eq 0 ] && [ "$slept" -lt "$INTERVAL" ]; do
    sleep 1
    slept=$((slept + 1))
  done
done
echo "[turing-feeder] 收到退出信号，已停止"
