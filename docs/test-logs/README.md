# test-logs — 账号 / 反代实测记录

所有跑账号、测反代、测设备票的实测记录统一放这里，文件名 `YYYY-MM-DD-<主题>.md`，一天多篇加后缀区分。
原始数据（jsonl / 日志抓取）同目录放同名 `.jsonl` / `.txt`。

| 日期 | 主题 | 对象 | 结论 |
|---|---|---|---|
| 2026-12-29 | [TuringShield 设备票 A/B](2026-12-29-turingshield-device-token-ab.md) | 官方 CLI 2.192.0 设备票行为 | 官方 5 min 刷新；Linux 不发票；proxy 新鲜度 240s |
| 2026-12-30 | [账号出口与会话](2026-12-30-account-egress-session.md) | 登录 IP / 使用 IP 关系 | — |
| 2026-12-31 | [工厂取证](2026-12-31-factory-evidence.md) · [TuringShield v3](2026-12-31-turing-shield-v3.md) · [CLI 实测笔记](2026-12-31-turingshield-cli-notes.md) | 设备票工厂 / 票格式 | — |
| 2027-01-01 | [CLI 身份 vs 桌面身份](2027-01-01-account-channel-cli-vs-desktop.md) | 12153 / 11140 排障，切 WorkBuddy 桌面身份 | CLI 身份必掉；桌面身份干净号存活 |
| 2027-01-01 | [跨 IP 授权链路](2027-01-01-cross-ip-authorization.md) | 授权发起 IP vs 使用 IP | 已测均为同出口 IP（上海）；跨 IP 授权待测（app 授权登录方案已列） |
| 2027-01-02 | 桌面身份 24h 探针（进行中） | `9951a18c…`，上海代理 systemd timer | 结果出来后补 `2027-01-02-desktop-identity-24h-probe.md` + `.jsonl` |

带「原件：」头的文件是从 `account-oauth-hub` / `turing-feeder` / `turing-device-factory` 的 `docs/` 复制过来的副本；原仓库那份保留以维持相对链接，**后续更新只改这里**。
