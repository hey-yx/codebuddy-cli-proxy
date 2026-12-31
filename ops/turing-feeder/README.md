# Turing Feeder（每 3 分钟刷新 `X-Device-Token` · CN CLI `109137`）

`codebuddy-cli-proxy` 镜像本身**不包含**官方闭源 `turing-sdk`、`node.exe` 或 Wine，也不会伪造假 token。
这个可选 sidecar 容器用于每 **300 秒**调用官方 Windows 版 CodeBuddy CLI `vendor/turing/win32-x64/` 生成真实 `v3:...` 令牌（`channelId=109137`，上限 **128 KiB**），并**原子写入**挂载目录里的 `device-token.txt`（网关进程内 TTL 为 **5 秒**，自动热读）。

## 1. 准备闭源依赖

把以下文件放到 `ops/turing-feeder/vendor/`（已加入 `.gitignore`，不要提交到仓库）：

- `ops/turing-feeder/vendor/node.exe`：Windows x64 版 Node.js `v22.21.1`
- `ops/turing-feeder/vendor/turing-sdk/`：官方 `@tencent-ai/codebuddy-code` 中的 `vendor/turing/win32-x64/` 目录（含 `turing_sdk.node` 与 `TuringShieldSDK.dll`）

## 2. 启动主服务 + 刷新容器

```bash
mkdir -p ./turing-token ./ops/turing-feeder/vendor
docker compose --profile turing up -d --build
docker logs -f codebuddy-turing-feeder
```

说明：
- 默认 `docker compose up -d` **不会**启动 `turing-feeder`，未准备依赖时不影响主网关运行。
- `docker-compose.yml` 挂载的是**目录**（`./turing-token:/turing-token:ro`）而不是单文件，避免 `mv -f` 原子替换后容器内 inode 脱钩。
- 也可在外部 Mac / Windows 机器运行 `scripts/device-token/generate.cjs --push http://<host>:20600 --api-key <key>` 远程推送。
- 没有现成服务器？也可以用 [Sealos 云平台](https://sealos.cn/invite/9MQB9GEW) 部署（通过邀请链接注册可领 10 元奖励金，适合直接运行取票容器）。

## 3. 在控制台启用

1. 打开控制台 **配置与接入 → 网关策略 → 设备 Token 文件 (X-Device-Token)**。
2. 填入容器内路径：`/turing-token/device-token.txt`（或使用环境变量 `CCP_DEVICE_TOKEN_FILE=/turing-token/device-token.txt`）。
3. 「国际版也启用」默认保持关闭。
4. 点击 **保存策略** → **重新加载**，确认状态行显示脱敏预览（如 `v3:xxx…xxxx`）与字节长度。

## 4. 风险提醒

- 已经因无 token 或风控被 `12153` 吊销的旧账号，仅补填 token 文件不会恢复，需要带真实 `X-Device-Token` 重新执行一次 OAuth 登录。
- 同一台机器跑同一 SDK 生成的仍是同一底层设备画像，大规模多号建议按组部署多台 feeder 并使用按号推送 / 按号目录隔离。
