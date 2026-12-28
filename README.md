# codebuddy-cli-proxy

零第三方依赖、纯 Go 单二进制的 **CodeBuddy CLI `2.192.0` 纯净反代网关**，内置轻量 Web 控制台（支持账号额度进度条、组件化自定义下拉框与亮/暗双色主题）。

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
  - 单号默认并发上限 `1`，遇 `403 / 11140` 立即持久禁用并暂停同区域派发防连坐。
  - 运行时 `0` 自动查积分（遇 `402 / 14018` 自动冷却切号）；控制台已移除批量查余额，单号手动查询非 CLI 计费接口强制二次确认（`confirmNonCLI: true`）并启用 `10 分钟`单号冷却。
  - 无损导入 `account-oauth-hub` 导出的 `clean`、`86json`、`workbuddy-accounts` JSON。
- **零外部依赖**：仅依赖 Go 1.22 标准库，编译即单二进制，前端静态资源通过 `embed.FS` 内嵌。

## 快速开始

```bash
go test ./...
go build -o codebuddy-cli-proxy .
./codebuddy-cli-proxy --addr 127.0.0.1:8790 --data-dir ./data
```

- 控制台：`http://127.0.0.1:8790/`（首次默认密码 `admin`，启动日志打印自动生成的初始 API Key）
- OpenAI API：`http://127.0.0.1:8790/v1`（支持 `GET /v1/models`、`POST /v1/chat/completions` 流式/非流式 + Tool Call + 推理内容）
- 健康检查：`GET /health`

## 环境变量

| 变量 | 说明 | 默认值 |
| --- | --- | --- |
| `PORT` / `CCP_LISTEN_ADDR` | 监听地址 | `127.0.0.1:8790` |
| `CCP_DATA_DIR` | 持久化目录（`config.json` + `accounts/`） | `./data` |
| `CCP_PANEL_PASSWORD` | 覆盖控制台登录密码 | 首次 `admin` |
| `CCP_CN_CHAT_UPSTREAM` | 覆盖国内版上游 base | `https://copilot.tencent.com` |

## 参考与致谢

- **UI 参考**：WorkBuddy Manager
- **内核反代运行参考**：WorkBuddy2 API-Hub（在此基础上完成了纯 CLI `2.192.0` 协议锁死、去桌面包袱与多号隔离等定制化开发）
