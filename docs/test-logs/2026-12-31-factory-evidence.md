> 原件：`turing-device-factory/docs/evidence.md`（本文件是副本，后续更新只写在 test-logs/ 这份）

# 实验证据与说法边界

本页区分可复验结果和待验证线索，避免把一次请求变化外推成完整结论。

## 已验证

1. 目标组件是随 codebuddy-code 2.192.0 分发的 Windows TuringShieldSDK
   2.82.1。
2. 官方 SDK 可以在现有 Wine feeder 中运行并返回 `v3:` token。
3. Wine 下的 SDK 会读取软件 Uninstall 清单，并把它们发送到设备数据请求。
4. 测试请求曾从约 1760 B 增至 3024 B（60 条）和 6412 B（300 条）。
5. 在上述实验中，token 仍约 950–970 B；软件清单增加没有同步带来 token
   长度增加。
6. 原生 macOS arm64 SDK 对照样本为 1110 B，说明平台差异存在，但这不证明
   token 长度与服务端接受度之间有何关系。
7. 批量注册表导入改动使一次 200 条软件的画像导入以
   `regFailed=0` 完成；新取 token 仍约 966 B。
8. 2026-12-30 已恢复本机 Parallels VM，并在原生 Windows 11 ARM64
   （build 22631.6199）中运行官方 Windows SDK 2.82.1。worker 报告
   `platform=win32`、`arch=x64`；这是 Windows API/内核执行，不是 Wine。
9. 同一 VM、channel 109144、WorkBuddy 5.13.2、开启设备信息：累计 12 次，
   9 次 1182 B、2 次 1178 B、1 次 1190 B。关闭设备信息：累计 4 次，分别为
   747 B、751 B、751 B、759 B。同参数开关的观测差约 419–443 B，但样本
   不是逐次配对，不能把差值当成固定字段大小。
10. 每次请求都生成新的 token 哈希；同一 VM 的票长可以小幅波动，因此
    “重复生成永远得到同一个长度”也不准确。
11. 脱敏基线显示该机为 `Parallels ARM Virtual Machine`、Apple Silicon、
    4 个逻辑处理器、约 6 GB 内存、1 个内存模块；服务 257 个、运行中约
    100 个、进程约 160 个、Uninstall 条目 24 个，系统证书存储有常见的
    Root/CA/AuthRoot 等条目。这些采集面确实有数据，但 token 仍只有约
    1.18 KB。
12. 2026-12-30 在保持 VM 暂停/恢复边界的同时，通过后台同一取票适配器完成
    账号画像绑定回归。绑定取票返回 `v3:` token，长度 1166 B，VM 取票后
    回到 paused。官方 SDK 实际命中的证据为 WMI、RSMB 固件表、
    `GetComputerNameExW`、`GetAdaptersAddresses`、SetupDi 磁盘实例、
    DXGI 适配器描述和 TPM `ReadPublic`，共 8 个 hook；缺少任一命中即不保存。
13. 随后用两个不同画像连续取票，两个 profileId 不同，均命中同一组 8 个
    hook，token 分别为 1166 B 与 1182 B，哈希不同；每次结束后 VM 均为
    `paused`。这只证明本地采集命中与凭据隔离，不证明腾讯服务端不会按 IP
    或行为关联。
14. 2026-12-30 完成 macOS arm64 WorkBuddy 5.8.2 `v3:` 容器逆向：第一段为
    时间戳派生 XXTEA + zlib 风险消息，第二段为 `signKey` 派生
    AES-256-CBC + zlib 设备 JSON。两个独立捕获的第一段均能逐字节
    重建，第二段可解出 19 个数字键字段；实现见
    `src/turing_device_factory/turing_v3.py`，完整边界见
    `docs/turing-shield-v3.md`。
15. 2026-12-30 解析 macOS `TuringRiskTokenBASE` 缓存（`message`、`signKey`、
    `outdateDate`、`condition`），实现有效期内离线重新出票；`v2:` 样本为
    `u24_le(channel_id) || payload`（279/283 字节，前缀 `58 aa 01` =
    通道 109144），`payload` 仍是高熵服务端下发数据。
16. 2026-12-31 还原 macOS 5.8.2 的 `/tmf` 响应层：客户端随机生成 12 字节
    会话密钥并用内置 RSA 公钥加密发送；响应 `field 2` 用同一密钥做 XXTEA，
    去掉末尾长度包装后 zlib 解压为 JCE，再取出 `SCRiskFeature`。10 个 fresh
    样本均成功还原，`timeout=600`、`signKey` 为 32 字符、消息以 `v2:` 开头；
    实现位于 `src/turing_device_factory/turing_tmf.py`。这证明 TMF 响应不是
    裸 zlib，也没有解除 `v2` 服务端签发的边界。
17. 同日验证不登录的 `POST /v2/plugin/auth/state?platform=CLI` 不能用于
    票据接受度测试：不携带、携带畸形值或携带官方 fresh `X-Device-Token`
    三次均返回 `code=0` 并创建 state。真正的业务验收必须在已登录会话中做。
18. 2026-12-31 使用本机已登录账号直接测试真实业务接口，未调用 refresh
    token。对已登录的签到状态、资源摘要和会话报告接口，缺失、畸形和官方
    fresh 票据都得到相同响应，均不是票据硬门禁。对
    `POST /v2/chat/completions` 的有效模型请求，缺失票据、非法 Base64、
    `X-Device-Token-Error: -100005` 和官方 fresh 票据五次均返回
    `200 text/event-stream` 并实际生成内容，证明服务端没有把
    `X-Device-Token` 当作同步登录或请求准入条件。
19. 同次使用“空 messages”触发模型提供方参数拒绝，避免再次生成内容，并做
    配对测试：官方 fresh 原票重复两次、同一种子配原设备信息重新出票两次
    （设备 JSON 仅时间字段 17 随出票刷新）、同一种子额外修改设备字段 20、
    已过期约 10.2 小时的 `v2` 种子配当前时间戳重新出票、以及约 10.4 小时前
    的官方旧票原样重放，九组（含
    缺失和畸形对照）都到达同一阶段并返回 `400 / code=11133`，耗时
    0.26–0.35 秒且带 `requestId`。本轮未观察到过期拒绝、重复使用拒绝或
    同种子换设备信息拒绝的同步响应；只能证明**业务网关没有硬拒绝**，
    不能证明后台风控评分、异步审计或长期可用性。

## 待验证

- 早先记录提到原生 Windows 远程桌面 token 为 28–38 KB，但目前项目没有保存
  可重新核验的原始 token 与完整采集条件。它只能算线索，不能当已复现基线。
- 本机样本是 Parallels 虚拟硬件。物理 Windows desktop 是否一定给出相同
  长度尚未测试；当前结果只否定“任意原生 Windows 都必然有 28–38 KB”。
- 没有证据证明该 SDK 生成的 token 与真正的 Windows desktop token 在服务端
  行为上等价。
- 没有完成修改 Wine 的 WMI、SMBIOS 或设备枚举后重新取票的实验。
- 已验证真实账号业务接口不会同步拒绝缺失、畸形、过期或复用票据，但
  `X-Device-Token` 是否参与不可见的后台风控评分及其长期影响尚未验证。
- `v3:` 外层容器已经解密，且能用缓存种子在有效期内离线 mint，但 `v2:`
  风险消息自身仍是上游下发的黑盒载荷；缓存过期后的种子刷新和自定义
  `/tmf` 请求构造尚未实现。实测过期 `v2` 没有被业务接口硬拒绝，但这不等于
  后台风控认可其密码学有效性。

## 对旧结论的修正

“只能上真 Windows 才能得到桌面级 token”说得过满。已经证明的是：

- 未修改的 Wine 默认采集面与原生 Windows 不同；
- 只塞注册表软件清单不足以改变 token 长度或补齐采集面。

还没有证明的是修改 Wine 的系统接口后仍无法接近原生采集结果。后者需要实际
原型和对照实验。相应地，当前也不应承诺修补 Wine 一定有效或成本一定低。

“真机采集面多，所以 token 一定很长”也需要修正。本机 Windows VM 已有
CPU、内存、显示器、磁盘、网络、服务、进程和系统证书等数据，但
`includesDeviceInfo=true` 的实测 token 仍是 1178–1190 B。原始请求体或采集
面的大小，不能直接当成最终 token 的长度。macOS 样本已经证实设备 JSON 会
先做 zlib 压缩再做 AES-CBC，所以采集面大小不会被线性带入 token；Windows
路径是否逐字段一致仍需单独验证。

## 原生 VM 样本范围

- Windows 11 ARM64，`10.0.22631.6199`，Parallels Desktop 27.0.1-58670。
- SDK：随 codebuddy-code 2.192.0 分发的 Windows x64 TuringShieldSDK 2.82.1。
- 调用：`includesOutdatedMessage=false`；默认每次绕过 token cache。
- 原始 token 仅保存在 Windows guest 的 `C:\tdf\tokens*` 和 `C:\tdf\runs`。
- 宿主机只保存长度、时间、平台、架构、前缀 `v3:` 与 SHA-256。
- 基线中的 UUID、BIOS/主板/磁盘/网卡标识是 SHA-256 摘要；它们仍是设备
  指纹，不应公开发布或提交到仓库。

