> 原件：`turing-device-factory/docs/turing-shield-v3.md`（本文件是副本，后续更新只写在 test-logs/ 这份）

# WorkBuddy 图灵盾 `v3:` token 算法

## 结论

2026-12-30 对 WorkBuddy 5.8.2（macOS arm64）自带的
`turing_sdk.node` 做了动态捕获、反汇编和双样本回归。`v3:` 不是单一密文，
而是两个独立加密段：

```text
v3:<base64(P)>#0#<base64(B)>
```

- `P` 是带时间戳的风险消息，使用固定内置密钥和每张票的时间戳派生 XXTEA
  密钥。
- `B` 是设备信息，使用当次 `signKey` 派生 AES-256 密钥。
- `#0#` 是原生代码拼接的固定分隔符，不是版本号字段。

仓库中的可执行实现位于 `src/turing_device_factory/turing_v3.py`，测试位于
`tests/test_turing_v3.py`。实现只使用 Python 标准库。

## 1. 第一段 P

Base64 解码后的结构是：

```text
00 || timestamp_ms(8 字节大端) || XXTEA_ciphertext
```

首字节是 `0x00`。时间戳从偏移 1 开始，因此不能用“四字节魔数 + 时间戳”
理解前 9 字节。当前毫秒时间戳的高位恰好使开头看起来像 `00 00 00 01`。

### 密钥派生

内置 16 字节密钥位于二进制 `0x73517`：

```text
48744973216f4d2a3464347a6344665e
```

派生公式：

```text
key = MD5(内置密钥 || timestamp_ms.to_bytes(8, "big"))
```

时间戳同时出现在第一段头和内层明文里。两者不相等时应拒绝该 token。

### 加密包装

`P` 的明文不是直接的内层消息，而是：

```text
zlib_deflate(inner)
+ 0x00 padding（补齐到 4 字节）
+ u32_le(len(zlib_deflate(inner)))
```

随后对完整结果执行 XXTEA。也就是说，长度字段写在末尾，压缩长度本身不包含
末尾的 4 字节长度字段。XXTEA 没有额外填充，因为它按 32 位字处理，包装层
已经保证长度为 4 的倍数。

### XXTEA

这是标准 XXTEA，不是自定义流密码：

- `DELTA = 0x9E3779B9`
- 轮数 `6 + 52 / n`，其中 `n` 是 32 位字数量
- 32 位字和 16 字节密钥均按小端解释
- 不产生长度扩展，密文长度等于包装后明文长度

原生符号：

| 地址 | 作用 |
| --- | --- |
| `0x198fc` | 密钥编排；长度不小于 17 时取 MD5，否则复制并补零到 16 字节 |
| `0x1994c` | XXTEA 加密 |
| `0x19c30` | XXTEA 解密 |
| `0x19f14` | 补零、写末尾长度并调用 XXTEA |
| `0x1a4e0` | zlib deflate |

一个独立于业务样本的原生 XXTEA 测试向量：

```text
key        = 000102030405060708090a0b0c0d0e0f
plaintext  = 00070e151c232a31383f464d545b626970777e858c939aa1a8afb6bdc4cbd2d9
ciphertext = ead2631ce6ce38ef2c4d6d381cf70fd86f177cc4516cb5d6ad1dc2b50d459594
```

## 2. 内层风险消息

zlib 解压后得到两段长度不同的真实样本：

- 旧样本：484 字节，`v2:` 字段 375 字节
- 新样本：492 字节，`v2:` 字段 383 字节

观测到的结构如下。数值长度字段均为大端：

```text
0a 08
00 04                          # 4 个条目
  00 01 16 <len8> <utf8>       # 1 = platform
  00 02 16 <len8> <utf8>       # 2 = arch
  00 03 16 <len8> <utf8>       # 3 = channel
  00 04 16 <len8> <utf8>       # 4 = bundle id
13 <u64_be timestamp_ms>
20 <u8 flag>
37 <u32_be length> <utf8>      # 以 v2: 开头
<固定尾块>
```

样本中的条目：

```text
1 = apple
2 = arm64
3 = 109144
4 = com.tencent.workbuddy.mac
```

早期两个样本的 `flag` 都是 `1`；后续抓包显示使用缓存路径
（`usingCachedMessage=true`）生成的 token 没有该字段，详见第 4 节。
`v2:` 字符串本身来自图灵风险消息的获取或缓存流程，原生 v3 构造器只是把
它放进内层消息；它不是由账号 UID 计算出来的。

两个样本的末尾 32 字节完全一致，且与时间戳、`v2:` 内容无关：

```text
4a0c1a0c1600260036004c0b280c3a060016000b8a060026003c460056000b0b
```

当前没有证据把这 32 字节解释为签名。它没有随消息内容变化，也不具备消息
认证码所需的位置依赖关系；更像是该 SDK 版本序列化出的固定默认字段。
解析器应保留原始尾块，生成器在相同 SDK 版本上可复用该值。

### `v2:` 字段的结构边界

`v2:` 字符串来自上游风险消息服务，不是 `v3:` 容器自身计算出的字段。
对两个真实缓存样本做 Base64 解码后，长度分别是 279 和 283 字节，且开头
3 字节相同：

```text
58 aa 01  ->  u24_le = 109144（WorkBuddy channelId）
```

因此可以确定的前缀是：

```text
v2_raw = u24_le(channel_id) || payload
```

- 283 字节样本的 `payload` 为 280 字节；279 字节样本为 276 字节。
- `payload` 高熵（约 7.3 bit/byte）、几乎无重复片段，长度随样本变化。
- 已试过 AES/ECB/CBC/CTR/CFB/OFB、zlib、gzip，都没有还原出可读结构。
- 现有证据把它归为服务端签发的不透明数据；尚不能从账号、设备画像或
  通道号在客户端生成一条新的 `v2:`。

`mint_cached_token()` 只透传该字符串；`parse_risk_v2_message()` 提供上述
前缀的只读解析。

### `/tmf` 响应协议

2026-12-31 已把 `/tmf` 响应从 HTTP 密文还原到
`SCRiskFeature`。响应外层是 JCE 文档：

```text
field 0  struct   响应头
field 1  bytes    53 字节传输标识（不是 signKey）
field 2  bytes    440–452 字节，长度为 4 的倍数
```

`field 2` 是 SDK 同款 XXTEA 包装的 zlib 流，并非直接 zlib：

```text
session_key(12 字节)
  -> 客户端用请求流程提供的 RSA 公钥加密后放入 /tmf 请求
  -> 服务端用同一密钥加密 field 2
  -> XXTEA 解密
  -> 去掉末尾 u32_le 明文长度之外的零填充
  -> zlib inflate
  -> 内层 JCE
```

12 字节会话密钥由 SDK 随机生成，本轮同一进程的 10 次调用复用它；它由
`SecKeyCreateEncryptedData` 加密 12 字节、输出 256 字节，所以不是由 `v2`
或 `signKey` 派生。响应解压后的内层 JCE 中，`field 2` 是只含一个 struct
的 list，该 struct 的 `field 5` 才是序列化的 `SCRiskFeature`。

`SCRiskFeature` 的已经命名标签如下：

| 标签 | 类型 | 含义 |
| --- | --- | --- |
| 0 | 整数 | `errorCode`，样本为 0 |
| 1 | 长字符串 | `message`，即 `v2:` 载荷 |
| 2 | 短字符串 | 辅助消息，样本为空串 |
| 3 | 16 位整数 | `timeout`，样本为 600 |
| 4 | 整数 | `condition`，样本为 0 |
| 5 | 短字符串 | 32 字符 `signKey` |
| 6 | 64 位整数 | `signKeySequence`，13 位毫秒时间戳 |

原生函数 `0x17b44` 只负责把 `field 5` 反序列化成内部结构，随后
`setMessage`、`setTimeout`、`setSignKey`、`setSignKeySequence` 将它交给
`TuringRiskTokenBASE`。这一步没有对 `v2` 做签名验证，也没有在客户端生成
`signKey`。仓库中的纯 Python 解码器位于
`src/turing_device_factory/turing_tmf.py`，输入原始 HTTP 响应体和上述 12
字节会话密钥。

因此，TMF 响应层已经闭合，但 `v2` 的服务端编码仍不透明。`/tmf` 能解释为
什么会下发一对随时间变化的 `v2`/`signKey`，不能据此在客户端自行签发新的
可接受种子。

## 3. 第二段 B

Base64 解码后的结构：

```text
iv(16 字节) || AES-256-CBC_ciphertext
```

派生和解密：

```text
key = SHA256(signKey 的 32 个 ASCII 字节)
plaintext = AES-256-CBC_decrypt(key, iv, ciphertext)
json_bytes = zlib_inflate(plaintext)
```

AES 使用 PKCS#7 填充，IV 随每次生成随机化并直接放在密文之前。
`signKey` 是图灵 SDK 当次拿到的 32 字符 ASCII 字符串；它不写进 token。

解出的 JSON 是一个对象，顶层键为数字字符串。真实捕获中有 19 个键：

```text
1..18, 20
```

字段值包括平台、架构、版本、语言、网络和更长的设备信息字符串。原始 JSON
包含主机信息，不能提交到仓库或打印到日志。

原生生成入口是 `0x50980` 的
`turing_hi_kRcNr_DpUdDkXjN_h9jcTH_GSce`：它先做 SHA-256，再以随机 16 字节
IV 调用 CommonCrypto 的 AES-256-CBC/PKCS7。`v3:` 总装入口位于
`0x2b110`，拼接 `v3:`、`#0#` 并分别做 Base64。

## 4. 缓存种子与本地出票

WorkBuddy 把当前风险种子缓存在 macOS 偏好：

```text
~/Library/Preferences/com.tencent.workbuddy.mac.plist
key: 0.com.tencent.TuringShield.settings.riskmessage.v2
```

值是 `NSKeyedArchiver` 归档，解出 `TuringRiskTokenBASE`：

```text
message     -> v2:...
signKey     -> 32 字符 ASCII
outdateDate -> NSDate（观测为写入时间 + 600 秒）
condition   -> 整型字段（与 TMF 响应对象相关，样本为 253）
```

SDK 的 TMF 响应处理链（`turing_sdk.node` 的 `block_invoke_6`）从响应中取出
`signKey`、`signKeySequence`、`message`、`timeout`，随后：

```text
outdateDate = dateWithTimeIntervalSinceNow(timeout)
TuringRiskTokenBASE = initWithMessage:expiredDate:signKey:
```

这条路径中没有看到客户端对 `v2` 做 RSA/HMAC 验签，说明 `v2` 与 `signKey`
是服务端下发、客户端原样保存的。

拿到缓存种子后，`mint_cached_token()` 可以在不访问网络的情况下，把同一个
`v2` 与 `signKey` 装进新时间戳的 `v3:`：

- 风险段内层 `flag` 字段：抓包显示 fresh TMF 获取
  （`usingCachedMessage=false`）的 token 带 `20 01`，直接使用缓存
  （`usingCachedMessage=true`）的 token 没有该字段；本地出票默认省略，
  与缓存路径一致。
- 设备段每次都用同一个 `signKey` 重新加密，并生成新的随机 IV。
- 观测到的缓存有效窗口约 600 秒（10 分钟）。超过 `outdateDate` 后，官方
  SDK 会走 `/tmf` 刷新。反汇编 `innerFetchRiskMessageWithExtractAPIChecking`
  显示：`usingCachedMessage=YES` 时先调用
  `getRiskMessageOfflineWithPostRule:includesOutdatedData:`；该参数为
  `NO` 且已过期时返回 nil 并走网络，为 `YES` 时跳过 `outdateDate` 检查，
  直接返回缓存。本项目的 `--allow-expired` 对应这一
  `includesOutdatedMessage` 路径。2026-12-31 的业务接口实测没有同步拒绝
  过期约 10.2 小时的 `v2` 种子，但没有证据表明后台风控认可该票。

## 5. 能复现什么，不能复现什么

已能离线完成：

- 解码 `v3:` 两段、内层风险消息和设备 JSON；
- 已知 `v2` 与 `signKey` 时按原算法重建 `v3:`（对两个真实捕获的第一段
  做过逐字节重建，第一段密文与原样本完全相同）；
- 从 macOS 缓存读取种子并在有效期内重新出票（`mint_cached_token()` 与
  CLI `mint-v3`），不需要联网，也不需要再次调用官方 SDK。

仍未解决：

1. `v2:` 的载荷本身仍是上游下发的黑盒，尚无可本地生成新 `v2` 的算法。
2. 已还原 `/tmf` 响应层，但还没有自定义的 `/tmf` 请求构造和种子刷新实现；
   缓存过期后仍需官方 SDK 刷新 `v2`/`signKey`。
3. 2026-12-31 已用真实登录账号测试自行 mint 的 token：服务端没有对
   缺失、畸形、过期种子、同种子换设备信息或重复原票做同步硬拒绝。
   `X-Device-Token` 更像可静默丢弃的风控遥测，而不是业务请求的强制门禁；
   后台评分与长期封禁影响仍不可观测。
4. 多个本地 token 复用同一条 `v2` 时未观察到同步重放或次数限制，但不能
   据此排除服务端异步统计。

因此当前可承诺的是：**缓存有效期内可以完全本地出票，且业务网关不会同步
拒绝本地重出、复用或过期票据**；要长期脱离服务端并保持不可见的风控等价，
仍取决于 `v2`/`signKey` 的刷新方案和服务端后台策略。

### 完全离线的本地产票

`offline-v3` 不读取 plist、不加载 SDK、不访问网络，也不要求已有 `/tmf`
种子。它每次执行都会创建：

- 32 位大写十六进制 `signKey`，字符集与 17 个实包一致；
- `u24_le(channel_id)` 前缀和 276/280 字节随机载荷组成的 `v2:` 消息；
- 新的 16 字节随机 AES IV、当前时间戳和设备段。

因此它能生成结构、长度、熵和可解密行为都符合当前 `v3:` 容器的完整 token，
并允许完全自定义设备 JSON。17 个抓包证明官方客户端不解密或验证 `v2`，只在
`v3:` 第一段原样透传；所以新增的本地 `v2` 可以通过 SDK 和业务网关的容器
解析。`origin=offline-synthetic` 会写入可选种子文件，CLI 输出
`serverAuthenticated=false`，不会把它伪装成真实 TMF 种子。

控制台已把这条能力注册为独立可选路线。新建实例时选择“
本地离线 · macOS arm64”或“本地离线 · Windows x64”，实例会固化自己的
`profile.json`，之后换票继续使用同一画像。离线取票在进入代理池之前分流，
因此不分配出口、不调用 SDK 或 VM，也不请求 `/tmf`。离线实例不受官方硬件
节点独占约束，可创建多台；默认选择仍是官方节点，自动补建也不会改为离线。

设备 JSON 从该实例画像的 hostname、平台、系统版本、CPU、内存、磁盘和网卡
等字段生成，不读取宿主机当前公网 IP，并省略包含 IPv4 的字段 `12`。这里的
“离线”只描述取票过程：OAuth 登录和之后的账号业务请求仍需访问腾讯，网络
连接会自然暴露当时出口的公网 IP。

边界必须明确：`v2` 中 276/280 字节载荷仍是服务端黑盒，没有发现可由
`signKey`、通道号、时间戳或二进制内置常量重新生成的算法。`offline-v3`
伪造的是当前客户端可见的容器，不是腾讯服务端的私有签名。现有业务接口
测试没有同步硬拒绝这类缺失/畸形票据，但后台风控是否认可无法从客户端
观测。需要“密码学来源仍是官方种子”时继续使用 `mint-v3`。

2026-12-31 检查了不登录的 `POST /v2/plugin/auth/state?platform=CLI`：
不带 `X-Device-Token`、携带畸形值、携带官方 fresh token 都返回
`code=0`。该接口只创建登录 state，不是图灵票据验收点；不能拿它证明 token
被业务服务端接受。

随后在已登录会话中测试真实业务接口。签到状态、资源摘要和会话报告对缺失、
畸形、官方 fresh token 均无差异；`/v2/chat/completions` 在缺失票据、非法
Base64、`X-Device-Token-Error: -100005` 和官方 fresh 票据五种条件下都能
返回 `200` 流式生成。再用空 `messages` 触发提供方参数校验，对官方 fresh
原票重复两次、同一种子按原设备信息重出两次（仅时间字段 17 随出票刷新）、
同一种子额外修改设备字段 20、过期约 10.2 小时的种子配当前时间戳、以及约
10.4 小时前的官方旧票原样重放，结果全部为
`400 / code=11133` 且带 `requestId`。因此当前能确认的是服务端没有同步
硬拒绝，不能确认后台风控评分是否仍读取并惩罚这些票据。

## 6. 使用

```python
from turing_device_factory.turing_v3 import decode_token

decoded = decode_token(token, sign_key)
print(decoded.timestamp_ms)
print(decoded.risk_message.platform, decoded.risk_message.arch)
print(decoded.device_info.keys())
```

只处理第一段：

```python
from turing_device_factory.turing_v3 import (
    build_risk_message,
    decrypt_risk_payload,
    encrypt_risk_payload,
    parse_risk_message,
)

timestamp_ms, inner = decrypt_risk_payload(risk_payload)
message = parse_risk_message(inner)
```

命令行：

```bash
# 导出当前缓存种子，文件权限 0600，不打印 message/signKey
turing-device-factory export-v3-seed --out seed.json

# 用种子和设备 JSON 离线出票，文件权限 0600，默认不打印 token
turing-device-factory mint-v3 \
  --seed-file seed.json \
  --device-info device.json \
  --out token.txt

# 完全离线生成新种子并出票，不读取缓存、不调用 SDK、不联网
turing-device-factory offline-v3 \
  --device-info device.json \
  --out token.txt \
  --seed-out local-seed.json
```

种子过期时 `mint-v3` 默认拒绝；确需按官方 SDK 的过期缓存路径测试时加
`--allow-expired`。`--seed-plist` 可显式指定偏好文件，便于用快照复现。

## 7. 证据边界

- 样本来自 macOS arm64 WorkBuddy 5.8.2 的正式安装包，动态调用官方
  `fetchDeviceToken` 后捕获。
- XXTEA 使用原生导出函数做了已知明密文对照；捕获样本走通解密、解压和
  重新加密。
- AES-256 使用 NIST 单块向量测试；B 段使用真实 `signKey` 解开，并用同一
  IV 和压缩数据重加密得到原密文。
- `v2` 的 `u24_le(channel_id)` 前缀由两个真实样本（279/283 字节）确认；
  更长的字节段尚未还原。缓存 TTL、TMF 响应字段和 `block_invoke_6` 调用链
  来自本机 WorkBuddy 5.8.2 抓包与反汇编。
- Windows 版本是否保持相同的 32 字节尾块、序列化标签或附加完整性校验，
  仍需用 Windows 原生样本单独验证。
- 两种密码都是无认证模式。不要仅凭能够解密就推断 token 具有抗篡改性。
- `/tmf` 响应使用随机 12 字节会话密钥做 XXTEA，解密后再做 zlib 和 JCE
  解析；10 个 fresh 响应均还原出 `timeout=600`、32 字符 `signKey` 和
  `v2:` 消息。测试使用合成响应，不包含真实设备数据。
