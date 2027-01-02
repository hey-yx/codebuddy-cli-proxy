# workbuddy2api-pure

**简体中文** | [English](README.en.md) | [Русский](README.ru.md)

> 原名 `codebuddy-cli-proxy`（GitHub 仓库已自动重定向至本仓，旧环境变量 `CCP_*` 仍保持双读兼容）。

零第三方依赖、纯 Go 单二进制的 **WorkBuddy 桌面 / CodeBuddy CLI `2.192.0` 纯净反代网关**，内置轻量 Web 控制台（支持账号额度进度条、组件化自定义下拉框与亮/暗双色主题）。

## 界面预览

> 以下截图使用本地模拟数据生成，不含真实账号或凭证信息。

### 账号队列
![账号队列](docs/screenshots/accounts.png)

### 实时请求
![实时请求](docs/screenshots/requests.png)

## 核心特点

- **彻底告别 Desktop / VSCode 历史包袱**：全仓无桌面签到、无成长任务、无猫猫旅行、无网页打卡、无远程 `/v3/config` 桌面目录拉取；内置精简静态模型目录。
- **逐头对齐 `@tencent-ai/codebuddy-code@2.192.0`**：
  - 全局一方请求统一发 `X-Client-Version: 2.192.0`、`X-Client-Platform: linux|windows|macos`（刷新接口不再填 `cli`）、`X-Client-Product: CodeBuddy`。
  - 对话请求补齐 `X-Feature-Module: cli_local`、`X-Agent-Core: agent-cli`、OpenAI Node SDK `7.39.0`（wire 小写 `x-stainless-*`）、紧凑 JSON + `gzip`、`cache_retention: "long"` 与 `extra_vars.harnessMetadata`。
  - **图灵盾防封策略**：默认 **Linux 画像**（官方 `vendor/turing/` 无 Linux 二进制，天然不发 `X-Device-Token` 与 `X-Device-Token-Error`，杜绝多号共用宿主机图灵 Token 关联封号）；Win/Mac 画像无账号自有 token 时补 `X-Device-Token-Error: -100005`。
  - **`rW` 白名单**：`X-Device-Id` / `X-Channel-Device-Id` / `X-Device-Name` 绝不出现在对话、刷新、计费接口上。
- **强隔离与防连坐**：
  - 每个账号独立 `*http.Transport`（禁止跨号复用 TCP/TLS 连接），支持 HTTP/HTTPS 与内置 RFC 1928/1929 SOCKS5/SOCKS5h 代理槽（支持 `{uid}` 粘性占位符）。
  - 单号默认并发上限 `2`（实测 3 并发触发上游掉线），遇 `403 / 11140` 立即持久禁用并暂停同区域派发防连坐。
  - 运行时 `0` 自动查积分（遇 `402 / 14018` 自动冷却切号）；控制台已移除批量查余额，单号手动查询非 CLI 计费接口强制二次确认（`confirmNonCLI: true`）并启用 `10 分钟`单号冷却。
  - 无损导入 `account-oauth-hub` 导出的 `clean`、`86json`、`workbuddy-accounts` JSON。
- **零外部依赖**：仅依赖 Go 1.22 标准库，编译即单二进制，前端静态资源通过 `embed.FS` 内嵌。

## 账号通道与防封经验（实测）

> 详细数据与排障过程见 [docs/test-logs/2027-01-01-account-channel-cli-vs-desktop.md](docs/test-logs/2027-01-01-account-channel-cli-vs-desktop.md)，目录 [docs/test-logs/](docs/test-logs/README.md) 汇总了历次实测记录。

- **账号通道**：优先使用 WorkBuddy 桌面身份（`workbuddy-desktop-v1`），登录/聊天/刷新**不需要图灵设备票**；CodeBuddy CLI 身份近年被上游收紧，普通号会出现"首条 200、第二条 `12153` 吊销"。
- **版本要求**：导入桌面账号需代理 ≥ `251e5f4`（含桌面协议分支），旧版按 CLI 协议发请求会损坏账号。
- **并发**：单账号并发 ≤ `2`（实测 3 并发掉线，1 最稳）。
- **掉号处理**：refresh 后秒掉就停手，连续失败 2～3 次人工介入，反复自动重试登录会触发封号；`403 / 11140` 为账号级封禁，无解。

## 快速开始

```bash
go test ./...
go build -o workbuddy2api-pure .
./workbuddy2api-pure --addr 127.0.0.1:8790 --data-dir ./data
```

### 一键启动

```bash
./scripts/start.sh
```

- 首次运行（或传入 `REBUILD=1`）时会自动编译 `./bin/workbuddy2api-pure`，随后在前台启动服务（按 `Ctrl+C` 停止）。
- 若目标端口已被占用，会直接提示并退出，避免重复启动。
- 支持通过 `WBP_LISTEN_ADDR`、`WBP_DATA_DIR`（兼容旧名 `CCP_LISTEN_ADDR`、`CCP_DATA_DIR`）覆盖监听地址与数据目录（默认 `127.0.0.1:8790` / `./data`）。

- 控制台：`http://127.0.0.1:8790/`（首次默认密码 `admin`，启动日志打印自动生成的初始 API Key）
- OpenAI API：`http://127.0.0.1:8790/v1`（支持 `GET /v1/models`、`POST /v1/chat/completions` 流式/非流式 + Tool Call + 推理内容）
- 健康检查：`GET /health`

## 环境变量

| 变量 | 说明 | 默认值 |
| --- | --- | --- |
| `PORT` / `WBP_LISTEN_ADDR` | 监听地址（兼容 `CCP_LISTEN_ADDR`） | `127.0.0.1:8790` |
| `WBP_DATA_DIR` | 持久化目录（`config.json` + `accounts/`，兼容 `CCP_DATA_DIR`） | `./data` |
| `WBP_PANEL_PASSWORD` | 覆盖控制台登录密码（兼容 `CCP_PANEL_PASSWORD`） | 首次 `admin` |
| `WBP_CN_CHAT_UPSTREAM` | 覆盖国内版上游 base（兼容 `CCP_CN_CHAT_UPSTREAM`） | `https://copilot.tencent.com` |
| `WBP_UPDATE_REPO` | 覆盖检查更新的 GitHub 仓库（`owner/repo`，兼容 `CCP_UPDATE_REPO`） | `hey-yx/workbuddy2api-pure` |
| `WBP_DISABLE_SELF_UPDATE` | 设为 `1` 时禁用原地一键更新（兼容 `CCP_DISABLE_SELF_UPDATE`） | `0` |
| `GITHUB_TOKEN` | 可选，用于提高 GitHub Releases API 速率限制 | 空 |

## 版本检查、更新与发版

- 查看当前构建版本：`./workbuddy2api-pure --version`（或 `-v`）。
- 控制台「配置与接入 → 关于」支持手动检查更新、可选每日自动检查（默认关闭）、选择更新网络代理（直连 / 系统代理 / 已有代理槽），也支持填入只读 **GitHub Token（Personal Access Token）**（用于共享 IP 触发匿名 API 60 次/小时限流时改用个人 5000 次/小时额度，无需勾选任何权限），并展示更新日志。
- **单二进制部署**：发现新版本后可直接点击「立即更新」，自动完成 `SHA256SUMS.txt` 校验、安全解包、`--version` 预检、原子备份替换并原地重启。
- **Docker / 只读目录部署**：会自动识别环境并禁用原地替换，改为展示 `docker compose pull && docker compose up -d` 升级命令。
- **发布新版本**：推送形如 `v0.2.0` 的 Git 标签即可触发 GitHub Actions（`.github/workflows/release.yml`），自动测试、编译 6 平台二进制、生成 `SHA256SUMS.txt` 并发布 Release。

## 参考与致谢

- **UI 参考**：WorkBuddy Manager
- **内核反代运行参考**：WorkBuddy2 API-Hub（在此基础上完成了纯 CLI `2.192.0` 协议锁死、去桌面包袱与多号隔离等定制化开发）
