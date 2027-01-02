# 账号通道实测：CLI 身份 vs WorkBuddy 桌面身份（2027-01-01）

> 内部记录，不要进交付包。更早的设备票 A/B 见同目录 [2026-12-29-turingshield-device-token-ab.md](2026-12-29-turingshield-device-token-ab.md)。
> **一句话结论：新账号一律用 WorkBuddy 桌面身份（`www.workbuddy.cn`），不要再走 CodeBuddy CLI 身份。**

## 结论速览

| 场景 | 设备票 | 实测结果 |
|---|---|---|
| CLI 身份 · 普通号（`www.codebuddy.cn`） | 强制要票 | 首条 200，第 2 条起 `401 / 12153 refresh token revoked`；换票源、固定票、统一出口 IP 全试过，无效 |
| 桌面身份 · 干净号 `9951a18c…` | **不需要** | 聊天 7/7 成功 + 强制 refresh + 积分查询全过；登录与聊天跨 IP 也存活 |
| 桌面身份 · 被标记号 `c2ac5d93…` | 不需要 | 第 2 条 `403 / 11140 账号存在异常行为`——账号级封禁，换协议救不回 |
| CLI 身份 · 高权重号 `6145bab6…` | 要票 | **例外**：2120 条 200 从未掉。12153 规律只对普通号成立，高权重号不能当样本也不能当反例 |

## 现在该怎么做（操作指南）

1. **账号一律桌面身份**：Hub 导出带 `authChannel: WorkBuddy`、`protocolRev: workbuddy-desktop-v1`、`deviceId`、`machineId`，不带 `deviceTokenUrl`；买家的代理必须 ≥ `251e5f4`（含 desktop 分支），旧版会按 CLI 协议把号搞死。
2. **不需要图灵设备票**：桌面分支全程不发 `X-Device-Token`，工厂 / 取票源可以不用（本地工厂与 8790 代理已停）。
3. **单账号并发 ≤ 2**：实测 3 并发就掉线，1 最稳。已落地：服务端 `maxConcurrentPerAccount` 3 → 2；代码默认 `DefaultMaxConcurrentPerAcct = 2`（`internal/config/config.go:26`）。交付买家同样建议 ≤2。
4. **掉号别硬重试**：「refresh → 秒掉 → 再 refresh」循环本身就是风控信号，反复多次直接封号。代理现有护栏（401 自动 refresh 一次 + `refreshRevoked` 标记 + 300s 熔断，`internal/store/pool.go:1663`）方向正确，但连续 2～3 轮失败就应停手人工介入；`banned=true`（11140）目前无解。
5. **长时稳定性**：桌面身份 24h 探针在跑（见下），跑完前别急着下"彻底稳了"的结论。

## 24h 探针（进行中，01-01 17:47 起为不规则调度）

- **对象**：上海代理 `9951a18c…`（昵称略，桌面身份，余 976.7 积分；还原见 `local/sensitive-map.md`）。
- **位置**：`shanghai-tencent` systemd `ccp-desktop-probe.timer`（4 分钟一次 checker）+ `/opt/codebuddy-cli-proxy/probe/run.py`；日志 `/var/log/ccp-desktop-probe.jsonl`。
- **刻意不规则**：p≈0.28 才真发（实际间隔 5～70 分钟）＋发送前 15–260s 抖动；p≈0.2 偶发 25–120s 后连发第二条；超 55 分钟强制补发；14 条自然 prompt 随机轮换、`maxTokens` 16–500 随机。12h 时强制 refresh + 查积分，24h 自停。
- **通过标准**：全部 `ok=true` 且账号始终 `enabled / 无 banned / 无 refreshRevoked / lastError=null`，强制刷新后仍能聊。
- **手动触发**：`CCP_PROBE_FORCE=1 python3 /opt/codebuddy-cli-proxy/probe/run.py`。

## 关键证据

CLI 身份排障时逐项排除（每次都是"首条 200，随后 12153"）：

| 排除项 | 做法 | 结果 |
|---|---|---|
| 票源 | 阿里云离线合成票 → Mac Windows VM 官方票（`authenticated=1`） | 仍 12153 |
| 通道 | 109144 → 109137（CLI 真实通道） | 仍 12153 |
| 票据轮换 | OAuth 后不重签，两条请求票 sha 一致 | 仍 12153 |
| 双端刷新 | hub 与代理 token 哈希一致，无并发轮换 | 排除 |
| 出口 IP | 登录/取票/聊天统一上海出口 | 仍 12153 |
| 设备上报 | 清 `deviceReportedFp`、先 `sessions/report` | 短暂 3/3，随后仍吊销 |

同期多个外部开源项目报告同一现象（CN 个人号首条 200 后整条会话吊销），指向**上游对非官方客户端形态收紧**，不是票据问题。对照：`ab429c2b…` 在 CLI 代理里 `refreshRevoked=true`，同一账号在 magpie 桌面身份下一直活着。

桌面请求形态（参照 magpie 插件 0.1.8）：登录 `POST /v2/plugin/auth/state?platform=workbuddy`，聊天 `www.workbuddy.cn/v2/chat/completions`，UA `WorkBuddy/5.13.1 WorkBuddy/5.13.1 CLI/2.185.0`，`X-IDE-Type: WorkBuddy`，刷新带 `X-Refresh-Token`。Proxy `251e5f4`、Hub `349d54f` 两个提交已含全部支持。

## 附录

- **时间线**：12-28 设计取票容器方案（dsh）→ 12-30~31 工厂实现与离线票尝试（offline-v3 未验证成功）→ 01-01 上午 CLI 排障（上表）→ 01-01 下午切桌面身份并实测通过。
- **本机状态**：本地工厂（8796）与本地代理（8790）均已停用并禁自启；本地账号 `6145bab6…` 为高权重 CLI 号，勿当测试样本；服务端（阿里云 hub + 上海代理）不依赖本机。
- **服务端探针二进制**：为支持自定义 prompt 重建并热替换过容器二进制（`handleTestAccount` 新增可选 `{"prompt","maxTokens"}` body，panel 原行为不变），旧版备份在 `/opt/codebuddy-cli-proxy/bin/bak-*`。
