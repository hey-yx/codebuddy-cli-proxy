# Turing Feeder（每 3 分钟刷新 `X-Device-Token`）

`codebuddy-cli-proxy` 镜像本身**不包含**官方闭源 `turing-sdk`、`node.exe` 或 Wine，也不会伪造假 token。
这个可选 sidecar 容器用于每 **180 秒**调用官方 Windows 版 `native/turing-sdk/` 生成真实 `v3:...` 令牌，并**原子写入**挂载目录里的 `device-token.txt`（网关进程内 TTL 为 **60 秒**，自动热读）。

## 1. 准备闭源依赖

把以下文件放到 `ops/turing-feeder/vendor/`（已加入 `.gitignore`，不要提交到仓库）：

- `ops/turing-feeder/vendor/node.exe`：Windows x64 版 Node.js `v22.21.1`
- `ops/turing-feeder/vendor/turing-sdk/`：官方 Windows 桌面端安装目录中的 `native/turing-sdk/` 完整目录

> 不同版本桌面端的 `native/turing-sdk/` 导出方法名可能略有不同；如日志提示 `No known token method found`，按实际导出名微调 `ops/turing-feeder/gen-token.cjs`。

## 2. 启动主服务 + 刷新容器

```bash
mkdir -p ./turing-token ./ops/turing-feeder/vendor
docker compose --profile turing up -d --build
docker logs -f codebuddy-turing-feeder
```

说明：
- 默认 `docker compose up -d` **不会**启动 `turing-feeder`，未准备依赖时不影响主网关运行。
- `docker-compose.yml` 挂载的是**目录**（`./turing-token:/turing-token:ro`）而不是单文件，避免 `mv -f` 原子替换后容器内 inode 脱钩。
- `refresh.sh` 已将 `wine64` 的 `stdout`/`stderr` 重定向到临时文件，防止 `wineserver` 继承管道句柄导致挂死。

## 3. 在控制台启用

1. 打开控制台 **配置与接入 → 网关策略 → 设备 Token 文件 (X-Device-Token)**。
2. 填入容器内路径：`/turing-token/device-token.txt`。
3. 「国际版也启用」默认保持关闭。
4. 点击 **保存策略** → **重新加载**，确认状态行显示脱敏预览（如 `v3:xxx…xxxx`）与字节长度。

## 4. 风险提醒

- 全局单文件会让所有启用的 CN 账号共用同一设备指纹，建议配合 **单号独占 (`single_active`)** 模式使用。
- 已经因无 token 或风控被 `12153` 吊销的旧账号，仅补填 token 文件不会恢复，需要重新执行 OAuth 登录。
