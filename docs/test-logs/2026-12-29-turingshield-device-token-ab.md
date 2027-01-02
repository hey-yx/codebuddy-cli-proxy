> 原件：`account-oauth-hub/docs/turingshield-ab-test-2026-12.md`（本文件是副本，后续更新只写在 test-logs/ 这份）

# TuringShield（`X-Device-Token`）A/B 实测记录与后续测试计划（2026-12）

> 对应实现见 [core/device_token.py](../core/device_token.py)、[core/oauth_service.py](../core/oauth_service.py) 与 [scripts/device-token/generate.cjs](../scripts/device-token/generate.cjs)；协议规范见 [docs/workbuddy-protocol.md](workbuddy-protocol.md)。

## 1. 官方源码核实结论（`@tencent-ai/codebuddy-code@2.192.0`）

1. **Linux 下官方 CLI 不发 `X-Device-Token` 与 `X-Device-Token-Error`**：
   - `vendor/turing/` 仅内置 `darwin-arm64`、`darwin-x64`、`win32-x64`，无 Linux 二进制。
   - `dist/codebuddy.js` 检测到 `unsupported-platform` 时直接 `capture skipped`，不设置 `this.failure`（不会产生 `-100005`），`buildDeviceRiskHeaders` 返回 `{}`。
2. **官方票据刷新周期为 5 分钟（300s）**：
   - `dist/turing-device-token-worker.js` 中 `DEFAULT_REFRESH_INTERVAL_MS = 5 * 60 * 1e3`。
   - `v3:` 令牌为密文，客户端未写死服务端硬 TTL；`codebuddy-cli-proxy` 侧保守新鲜度阈值为 `240s`。
3. **计费/签到接口不属于官方 CLI 源码**：
   - `dist/codebuddy.js` 中 `get-user-resource-summary`、`get-user-resource-free-packages`、`daily-checkin`、`billing/meter` 均为 **0 hits**。
   - 反代/中转端请勿定时轮询余额，运行时依赖 `402/14018` 被动切号。

## 2. 线上与本地实测架构

- **线上多节点 × 五路并发 Profile 架构（30 通道）**：当前线上 `account-oauth-hub`（`huadong-aliyun`）已从早期单节点 2 路升级为 **6 节点 × 每节点 5 路独立 Wine Profile = 30 通道**跨宿主机交错轮询：
  - 阿里云杭州：`hz1..hz5`
  - 腾讯云上海：`sh1..sh5`
  - Sealos 北京：`bja1`（`sealos-1..5`）、`bja2`（`bja2a..bja2e`）各 5 路
  - Sealos 广州：`gzg1`（`gzg1a..gzg1e`）、`gzg2`（`gzg2a..gzg2e`）各 5 路（新节点已配置桌面式 `ComputerName`）
  - 授权登录/换票/刷新全程携带实时 `X-Device-Token` 并对齐 `windows` 硬件画像；`core/device_token.py` 的 `pick_channel_token` 按宿主机 `origin` 交错分发并持久化轮询游标，**禁止将连续新号堆在同一宿主机或同一通道**。
- **本地 `codebuddy-cli-proxy`（`http://127.0.0.1:8790`）**：使用原生 `deviceTokenFeeders` 直连 Sealos 接口（`sealos-1` 默认 / `sealos-2` 备用），按账号 `uids` 固定绑定，避免跨 Profile 漂移；当前调度模式为 `single_active`（单号独占）。

### 早期单容器 2 路基线画像（历史对照）

| 维度 | `sealos-1`（`/wine-profiles/1`） | `sealos-2`（`/wine-profiles/2`） | 是否相同 |
|---|---|---|---|
| **主机名 (`hostname`)** | `turing-feeder-test-amzzffog-feeder-0` | `turing-feeder-test-amzzffog-feeder-0` | 相同 |
| **Windows `ComputerName`** | `TURING-FEEDER-T` | `TURING-FEEDER-T` | 相同 |
| **CPU** | 32 核 `INTEL(R) XEON(R) PLATINUM 8582C` | 32 核 `INTEL(R) XEON(R) PLATINUM 8582C` | 相同 |
| **内存 (`MemTotal`)** | `259590756 kB`（~248 GB） | `259590756 kB`（~248 GB） | 相同 |
| **`/etc/machine-id`** | 不存在 | 不存在 | 相同 |
| **Wine `MachineGuid`** | `dce3edc7-9e75-45bb-b5d5-17839d572478` | `6017b303-038c-47e7-b5f8-5fc76f7e9ff2` | **不同（各自独立）** |

> 历史结论：同一容器内多路 `WINE_PROFILES` 可隔离 `MachineGuid`，但仍共享宿主机特征与出口 IP；现线上已扩展为多节点 × 5 路并发跨宿主机交错轮询，并给新节点配置了桌面式 `ComputerName`。

## 3. A/B 存活与长上下文实测结果

| 组别 | 账号 / 批次 | 登录时是否带 `X-Device-Token` | 聊天时 `X-Device-Token` | 第 1 轮 | 第 2 轮 | 结果 |
|---|---|---|---|---|---|---|
| 老号基线 | `6145bab6-0db0-42d9-bbf6-27ccac7608e9` | 否（高权重老号） | `sealos-1`（`windows`） | `HTTP 200`（0.90s） | 61s 后 `HTTP 200`（1.89s） | 存活 |
| **对照组（无票据新号）** | `63792c1f-f73e-4630-b148-17ceb576f131`（`cli-clean-v4`） | **否**（`linux`） | `sealos-1`（`windows`） | `HTTP 200`（6.12s） | **62s 后 `HTTP 401`**（`12153 refresh token revoked`） | ❌ 秒死 |
| **实验组（带票据新号）** | `ab429c2b-75cd-41c1-b9e2-b24009278cb8`（`cli-clean-v4`） | **是**（`sealos-1` / `windows` / `DESKTOP-9055E4E`） | `sealos-1`（`windows`） | `HTTP 200`（1.87s） | **171s 后 `HTTP 200`**（1.39s） | ✅ 存活 |
| **跨宿主机组（A 路登录 / B 路调用）** | `2bcc79e1-ca0f-45f9-bc0d-700a3cee3414`（`cli-clean-v4`，`西海往事`） | **是**（`hz1` / 阿里云杭州 / `windows` / `DESKTOP-EC09F6E`） | **`hzh2a`**（杭州 Sealos，不同宿主机/IP） | `HTTP 200`（1.80s，`14:24:54`） | **88s 后 `HTTP 401`**（`14:26:22`，`12153 refresh token revoked`） | ❌ 秒死 |
| **同机不同路组（同容器换 Profile）** | `917ad2fe-041f-4e49-a882-906ee0f8bdac`（`cli-clean-v4`） | **是**（`sealos-5` / 北京 Sealos / `windows` / `DESKTOP-E7AE5EB`） | **`sealos-1`**（同容器不同 Wine Profile / 不同 `MachineGuid`） | `HTTP 200`（1.16s，`14:37:53`） | **92s 后 `HTTP 401`**（`14:39:25`，`12153 refresh token revoked`） | ❌ 秒死 |
| **异地新号 + 固定原通道（22 轮压测）** | `0dc2a5bb-0403-4fc9-8786-4dc6517e89cf`（`cli-clean-v4`，`180****0672`） | **是**（`sealos-3` / 北京 Sealos，异地扫码） | **`sealos-3`**（严格绑死原通道） | `HTTP 200`（2.25s，`15:01:40`） | **5min 后 `HTTP 200`** + **7.5min 内 22 轮真实问答 22/22 `HTTP 200`** | ✅ 稳健存活 |

### 异地新号 `0dc2a5bb` 高频真实问答实测（`2026-12-29 15:10:02–15:17:30`）

- 通过 `POST /v1/chat/completions`（`deepseek-v4.1-flash`）连续模拟 **22 轮**真实编程问答与多轮追问（每轮随机间隔 15–25s，总耗时 `7m29s`）。
- **结果：22/22 全部 `HTTP 200`**（第 20/21/22 轮均正常返回），零 `401`、零 `12153`、零 `11140`、零 `429`。
- 加上此前 2 轮探活，该号累计 **24/24 全部成功**，测试后状态仍为 `ready`（`enabled=true`、`refreshRevoked=false`、`lastError=null`）。
- 与 `ab429c2b`（同容器 `sealos-1`）同时存活，验证了**同一台机器多个独立“系统”各自绑死各自账号不会互相连坐**；也验证了“1 小时内调用过 20 次必掉”并非普遍硬上限。

### 实验组追加测试（`ab429c2b-75cd-41c1-b9e2-b24009278cb8`）

- **跨多轮换票（第 3 轮，距首轮 >13 分钟）**：票据已轮换为 `v3:AAA…OTmr`（1006 B）→ **`HTTP 200`（1.00s）**。
- **6,050 字长系统提示词 · 连续 3 轮 Prompt Cache 对话**：
  - Turn 1：`HTTP 200`（1.09s），`prompt_tokens=3095`
  - Turn 2：`HTTP 200`（1.40s），`prompt_tokens=3229`，`cached_tokens=3072`（**95.1%**）
  - Turn 3：`HTTP 200`（0.94s），`prompt_tokens=3364`，`cached_tokens=3200`（**95.1%**）
- **过夜长周期复测（`2026-12-29 13:23:21`，距首轮 ~15.9h / 距上次调用 ~13.0h 过夜静置）**：
  - 通过本地 `codebuddy-cli-proxy` 定向探测接口（`POST /api/admin/accounts/ab429c2b-.../test`）发起短对话 → **`HTTP 200`（1829ms）**，`prompt_tokens=5`，`completion_tokens=16`，账号状态健康（`enabled=true`、`banned=false`、`refreshRevoked=false`、`lastError=""`）。
  - 注：同批尝试的 2 轮 `/v1/chat/completions` 长上下文因本地代理进程运行于 `single_active` 模式且锁定 `6145bab6`，实际命中了 `6145bab6`（均 `HTTP 200`，第 2 轮缓存命中 `3328/3578`）；未强行切换或修改 `6145bab6`。待满 **24h**（`2026-12-29 21:30` 后）可再对 `ab429c2b` 补一轮短/长对话收口。
- 截至当前累计 **7/7 全部 `HTTP 200`**，零 `401`、零 `12153`、零 `11140`。

> **核心结论**：CN 新会话从**登录创建（`/auth/state` → `/auth/token`）到后续聊天与刷新**，必须**自始至终严格绑死完全同一路 `X-Device-Token`（同一个 Profile / `MachineGuid`）**并对齐 `windows`/`macos` 画像。
> - 换宿主机（`hz1` → `hzh2a`）：**88s 后 `12153` 秒死**。
> - 同一台机器换路（`sealos-5` → `sealos-1`）：**92s 后 `12153` 秒死**。
> - 事后补推也无法挽救创建时无票据的新会话。
> - 注：`2bcc79e1` 与 `917ad2fe` 均为异地扫码登录（请求 IP 不同），交付时同时强调固定原通道与同城代理。
> - 两端已改造为“显式绑定通道不可用时直接报错，严禁漂移到其他通道/默认通道”。

## 4. 后续测试与运行规范

> [!CAUTION]
> **运行红线：严禁同票据 / 同通道短时间内多号连续授权。**
> 已彻底废除原“第 3 轮 · 同票据多号连续授权”压测，禁止任何人为将多个新号集中打到同一 `X-Device-Token` 通道或同一宿主机节点的行为，防止触发批量 `12153` / `11140` 连坐。

| 项目 | 当前状态 | 说明 / 观察点 |
|---|---|---|
| **跨城市单号基线** | 保留 | 异地 IP 扫码登录 + 本地调用，确认首句、60s、15min 及长上下文均正常。 |
| **同票据 2 号串行** | 已取消人工单测 | 线上已全面切为多节点 30 路跨宿主机交错轮询，不再人为锁单通道串行测试，改为生产流长期观察。 |
| **同票据多号连续授权** | **已废除 · 严禁执行** | 列为运行红线，严禁在同一通道连续授权多号摸阈值。 |
| **多节点 × 五路并发隔离观察**（替代原“双 Profile 隔离对照”） | 线上运行中 | 6 节点 × 每节点 5 路独立 Profile + `origin` 交错轮询 + 持久化游标；定期通过 `/report` 检查宿主机指纹碰撞与长期存活率。 |
| **24h 长周期过夜稳定性** | 进行中（已过夜） | `ab429c2b` 已确认过夜（~15.9h / 静置 ~13.0h）短对话 `HTTP 200` 存活；满 24h（`2026-12-29 21:30` 后）可再补 1 轮短/长对话收口。 |

## 5. 其他运维备注

- **已售/已导出账号二登策略**：`core/oauth_service.py` 已按当前自测需求放开二次授权入库（仍保留 `record_sold_reauth_alert` 告警记录）。
- **国际版（`intl`）隔离**：`DeviceTokenManager` 对 `intl` 默认禁用共享 CN 票据；若单独启用，须使用海外渠道号（`400101` / `400111`）。
- **安全提醒**：不要在仓库、日志或响应中打印 `FEEDER_API_KEY`、`WB_DEVICE_TOKEN_PUSH_KEY` 或 `device-token` 原文。
