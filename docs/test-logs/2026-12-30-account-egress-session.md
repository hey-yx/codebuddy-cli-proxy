> 原件：`turing-device-factory/docs/account-egress-session.md`（本文件是副本，后续更新只写在 test-logs/ 这份）

# 账号设备、出口与会话绑定方案

## 结论

WorkBuddy 的稳定性不能只靠一个 `v3:` token。需要同时固定四件事：

1. 账号 UID 与一份稳定的设备画像一一对应；
2. 官方 SDK 实际采集到的设备字段来自这份画像；
3. 该账号的登录和后续调用始终走同一条固定出口；
4. 登录产生的 cookie、OAuth session、refresh token 与上述环境一起保存和
   续期。

本地 collector 已解决第 1、2 层中当前实测到的采集路径。第 3、4 层必须
接入真实的住宅或移动出口及独立登录环境，代码本身不能生成真实运营商 IP。

## 已接通的取票链

`turing-device-factory` 控制面为每个账号保存一个活跃 machine，并通过
`/api/dt/token?uid=<UID>` 返回该账号经 collector 验证的票据。CodeBuddy
CLI Proxy 的 `turing-device-factory` feeder 已绑定目标账号 UID；代理现有的
精确 UID 绑定优先于默认 feeder，且绑定 feeder 不可用时不会漂移到其他节点。

当前验证结果为 1162–1174 B 的真实 `v3:` 票据，每次均命中 hostname、
SMBIOS、WMI、网卡 MAC、SetupDi、DXGI 与 TPM 共 8 个必需采集点。共享
Windows VM 只负责串行执行 SDK，空闲时保持 paused。

## 切换设备后的登录态

设备身份变化后，旧 refresh token 可能被上游直接拒绝。本机实测在切换到
新的 collector 身份后出现：

```text
HTTP 401: 12153 invalid_grant refresh token revoked
dt=feeder:turing-device-factory
```

因此不能把已有账号的 feeder 改绑后直接继续出售或调用。正确顺序是：

1. 先绑定账号唯一 machine 和固定出口；
2. 在该账号的隔离登录环境中重新完成授权；
3. 把新 session 保存回同一账号；
4. 再启用代理调用并做一次真实请求验收。

## 网络出口

CodeBuddy CLI Proxy 已支持 `proxySlots`，账号通过 `proxySlot` 绑定槽位。
管理页的“代理槽”和账号编辑入口可以完成配置；每个槽位填写供应商提供的
HTTP/SOCKS 地址和认证信息。RegisterHub 的登录任务也支持传入单独的 proxy，
必须传入与该账号相同的出口，而不是使用共享的本机代理。

本地 `127.0.0.1:7897` 是所有任务共用的单一出口，只能用于连通性测试，
不能作为多账号隔离方案。

可选的现实出口来源：

| 方案 | 适用场景 | 代价与限制 |
| --- | --- | --- |
| 固定住宅代理或粘性移动代理 | 大批量账号 | 需要供应商账号和凭据；必须一账号一固定出口，不能轮换 IP |
| 朋友家中的固定宽带 | 少量高价值账号 | 真实性较高；需要部署轻量中继，断网和换 IP 需要运维 |
| 大区共享住宅出口 | 只做测试或低风险账号 | 同 IP 会形成强关联，不能宣称设备独立 |

选择出口时应让国家、城市、时区和账号资料保持一致；香港号码、内地号码与
海外出口混用会引入额外的服务端策略风险。

## 登录环境与会话

浏览器登录由页面中的 TDID SDK 采集浏览器环境，它和 Windows CLI collector
不是同一执行进程。只更换 CLI token 而继续在共享 Playwright/Chrome 中登录，
仍可能被浏览器指纹、cookie 和出口关联。因此登录环境必须按账号隔离：

- 每个账号一个持久化浏览器 profile，固定 UA、语言、时区、屏幕、Canvas/
  WebGL 与出口，不与任何其他账号共用；
- 朋友授权时让其在分配给该账号的隔离环境中完成登录；一次性远程桌面只用于
  首次人工操作，session 不导出到共享浏览器；
- RegisterHub 保存该 profile 的 cookie 和任务结果；CodeBuddy CLI Proxy 只
  使用对应账号的 OAuth session，不共享浏览器 cookie jar；
- 若产品只接受 Windows 桌面客户端，才需要 Windows 设备胶囊。胶囊按需启动、
  完成后挂起或销毁，只对正在登录或刷新 session 的少量账号运行，不能按几千
  个账号常驻。

## 验收标准

在把账号交给使用者前至少检查：

1. 同一账号连续取票始终对应同一 machineId 和 profileId；
2. 不同账号的强设备标识不重复；
3. 登录任务、CLI 调用和续期使用同一个 `proxySlot`，出口 IP 与 ASN 不变；
4. 重新授权后的 refresh token 能在同一设备、同一出口下持续续期；
5. 两个账号之间不共用 cookie、浏览器 profile、代理槽或推送 token；
6. 真实业务请求不出现 `12153 invalid_grant`、`rce_interception` 或异常风控。

上述验收需要真实供应商出口和真实账号重新授权。没有这些输入时，只能确认
本地设备采集和代理取票链，不能承诺腾讯服务端不会关联账号。
