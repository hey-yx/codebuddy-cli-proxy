(() => {
  const $ = (sel) => document.querySelector(sel);
  const $$ = (sel) => Array.from(document.querySelectorAll(sel));

  const I18N = {
    "zh-CN": {
      "login.sub": "纯 CLI 2.192.0 协议网关",
      "login.passwordLabel": "管理密码",
      "login.passwordPlaceholder": "首次启动默认 admin",
      "login.submit": "进入控制台",

      "top.statusTitle": "协议锁死状态",
      "top.statusLocked": "纯 CLI 锁定",
      "top.statusHold": "风控暂停中",
      "top.langAria": "切换语言",
      "top.themeAria": "切换亮暗主题",
      "theme.light": "亮色",
      "theme.dark": "暗色",

      "common.filter": "筛选",
      "common.refresh": "刷新",
      "common.save": "保存",
      "common.cancel": "取消",
      "common.confirm": "确认",
      "common.delete": "删除",
      "common.edit": "编辑",
      "common.test": "测活",
      "common.testing": "测试中…",
      "common.copied": "已复制",
      "common.confirmTitle": "确认操作",

      "status.all": "全部状态",
      "status.ready": "可用",
      "status.cooling": "冷却",
      "status.empty": "耗尽",
      "status.banned": "封禁",
      "status.revoked": "已吊销",
      "status.expired": "过期",
      "status.disabled": "停用",

      "turing.linux_none": "Linux 无图灵头",
      "turing.own_token": "自有 Token",
      "turing.file_token": "共享文件 Token",
      "turing.error_100005": "Win/Mac -100005",

      "nav.aria": "主导航",
      "nav.accounts": "账号队列",
      "nav.requests": "实时请求",
      "nav.access": "配置与接入",
      "nav.logout": "退出",
      "nav.logoutTitle": "退出登录",
      "nav.groupOverview": "总览与调度",
      "nav.groupSystem": "网关与安全",
      "nav.openMenuAria": "打开导航菜单",

      "accounts.title": "账号队列",
      "accounts.desc": "管理多账号调度、独立 TLS 代理出口与 CLI 2.192.0 画像",
      "accounts.importBtn": "导入账号",
      "accounts.clearHold": "解除暂停",
      "accounts.holdNotice": "命中 11140 风控，已暂停派发防连坐（{parts}）",
      "accounts.statAria": "实时摘要",
      "accounts.searchPlaceholder": "搜索昵称 / UID",
      "accounts.filterStatusAria": "筛选状态",
      "accounts.refreshAria": "刷新列表",
      "accounts.colAccount": "账号 / UID",
      "accounts.colStatus": "状态",
      "accounts.colActivity": "导入 / 活动",
      "accounts.colProfile": "画像",
      "accounts.colProxy": "出口代理",
      "accounts.colCredits": "剩余积分",
      "accounts.colEnabled": "启用",
      "accounts.importedPrefix": "导入",
      "accounts.reimportedPrefix": "重导",
      "accounts.revokedPrefix": "吊销",
      "accounts.bannedPrefix": "封禁",
      "accounts.lastCallPrefix": "成功",
      "accounts.lastErrPrefix": "报错",
      "accounts.expiresPrefix": "到期",
      "accounts.expiredShort": "已过期",
      "accounts.creditsUpdatedTip": "更新于 {time}",
      "accounts.creditsDetailTip": "已用 {used} / 总额 {size} · 更新于 {time}",
      "accounts.coolUntil": "至 {time}",
      "accounts.emptyNone": "暂无账号，点击「导入账号」粘贴 account-oauth-hub 导出的 JSON。",
      "accounts.emptyFiltered": "没有符合当前筛选条件的账号。",
      "accounts.direct": "直连",
      "accounts.copyUidTitle": "点击复制完整 UID",
      "accounts.toggleOn": "点击停用",
      "accounts.toggleOff": "点击启用",
      "accounts.toggleBanned": "账号已封禁，需先解除封禁",
      "accounts.toggleRevoked": "已吊销，需重新导入或刷新成功后再启用",
      "accounts.toggleAria": "切换 {name} 启用状态",
      "accounts.holdCleared": "已解除区域暂停",
      "accounts.cleanupBtn": "清理失效 ({n})",
      "accounts.cleanupTitle": "一键移除已吊销、已过期或已封禁账号",
      "accounts.cleanupConfirmTitle": "清理失效账号",
      "accounts.cleanupConfirmBody": "确定移除全部 {revoked} 个已吊销 + {expired} 个已过期 + {banned} 个封禁账号（共 {total} 个）？手动停用和正常账号将保留。",
      "accounts.cleanupNone": "当前没有已吊销、已过期或已封禁的账号",
      "accounts.cleanupDone": "已清理 {n} 个失效账号",

      "stat.ready": "可用账号",
      "stat.readyHint": "在线可派发账号",
      "stat.credits": "剩余总积分",
      "stat.creditsHint": "跨账号可用余量汇总",
      "stat.requests": "今日请求",
      "stat.requestsHint": "今日调用次数",
      "stat.requestsErr": "{n} 异常",
      "stat.risk": "异常 / 封禁",
      "stat.riskHint": "11140 封禁或吊销",

      "requests.title": "实时请求",
      "requests.desc": "查看近期路由调用、状态码、耗时与 Token 消耗",
      "requests.autoToggleTitle": "开关自动刷新",
      "requests.autoOn": "自动刷新",
      "requests.autoOff": "已暂停",
      "requests.intervalAria": "自动刷新间隔",
      "requests.filterAria": "筛选结果",
      "requests.filterAll": "全部",
      "requests.filterErr": "仅异常",
      "requests.refreshAria": "刷新日志",
      "requests.clearBtn": "清空",
      "requests.colTime": "时间",
      "requests.colModel": "模型",
      "requests.colAccount": "账号",
      "requests.colStatus": "状态",
      "requests.colLatency": "耗时",
      "requests.colCache": "缓存",
      "requests.colTokens": "Tokens",
      "requests.empty": "尚无请求记录。",

      "stats.rangeAria": "统计时间范围",
      "stats.rangeToday": "今日",
      "stats.range24h": "近 24h",
      "stats.range7d": "近 7d",
      "stats.rangeAll": "全部",
      "stats.retainedHint": "日志池保留 {n} 条",
      "stats.summaryAria": "用量统计摘要",
      "stats.requests": "请求总数",
      "stats.requestsHint": "成功率 {rate}%（{err} 异常）",
      "stats.tokens": "Token 消耗",
      "stats.tokensHint": "输入 {in} · 输出 {out}",
      "stats.tokensHintReasoning": "输入 {in} · 输出 {out} · 推理 {r}",
      "stats.cacheRate": "缓存命中率",
      "stats.cacheHint": "命中 {hit} / 创建 {create}",
      "stats.latency": "平均耗时",
      "stats.ttftHint": "平均首字 TTFT {ms}ms",
      "stats.ttftNone": "暂无流式首字样本",
      "stats.tabsAria": "日志与统计视图",
      "stats.tabLogs": "请求明细",
      "stats.tabModels": "按模型",
      "stats.tabAccounts": "按账号",
      "stats.tabTrend": "近 24h 趋势",
      "stats.colModel": "模型",
      "stats.colAccount": "账号",
      "stats.colReqs": "请求",
      "stats.colSuccess": "成功率",
      "stats.colTokens": "Tokens",
      "stats.colCacheRate": "缓存率",
      "stats.colLatency": "平均耗时 / TTFT",
      "stats.colAvgLatency": "平均耗时",
      "stats.trendTitle": "近 24 小时请求与缓存趋势",
      "stats.legendReq": "请求量",
      "stats.legendCache": "缓存命中率",
      "stats.emptyData": "当前时间范围内暂无统计数据。",
      "stats.trendTip": "{label} · {reqs} 次请求（{errs} 异常）· 缓存命中 {rate}%",
      "requests.lastUpdated": "上次更新：{time}",
      "requests.stateRunning": "每 {sec}s 自动刷新（后台暂停）",
      "requests.statePausedHidden": "页面在后台，已暂停轮询",
      "requests.statePaused": "自动刷新已关闭",
      "requests.stateError": "上次刷新失败：{msg}",
      "requests.clearTitle": "清空请求日志",
      "requests.clearConfirm": "仅清空内存中的近期请求流记录。",

      "refresh.off": "关闭",
      "refresh.2s": "每 2 秒",
      "refresh.5s": "每 5 秒",
      "refresh.10s": "每 10 秒",
      "refresh.30s": "每 30 秒",

      "access.title": "配置与接入",
      "access.desc": "界面偏好、调度策略、API Key 鉴权、独立代理池与可用模型",
      "access.tabsAria": "配置分区",

      "tab.general": "策略与偏好",
      "tab.access": "接入与密钥",
      "tab.proxies": "代理池",
      "tab.models": "模型目录",
      "tab.about": "关于",

      "about.projectTitle": "关于项目",
      "about.projectDesc": "零第三方依赖、纯 Go 单二进制的 CodeBuddy CLI 2.192.0 纯净反代网关。针对多账号隔离与防连坐场景做了定制化开发，移除桌面端与 VSCode 历史包袱。",
      "about.chipTls": "独立 TLS 代理槽",
      "about.chipLinux": "默认 Linux 画像",
      "about.repoLabel": "GitHub 仓库",
      "about.repoHint": "源码、说明与后续版本发布地址",
      "about.linkPending": "待补充地址",
      "about.refsTitle": "参考与致谢",
      "about.refsTag": "定制化开发",
      "about.refUiRole": "UI 参考",
      "about.refUiDesc": "参考其无侧栏居中工作台、顶部工具胶囊与底部 Floating Dock 导航布局，并在此基础上适配本项目的双语与亮/暗主题控制台。",
      "about.refCoreRole": "内核反代参考",
      "about.refCoreDesc": "参考其核心反代运行与调度思路，随后完成纯 CLI 2.192.0 协议锁死、去除桌面端任务/打卡、图灵盾 Linux 画像与防连坐急停等定制化开发。",
      "about.disclaimer": "本项目仅用于技术学习与个人代理网关场景，请合理使用并遵守上游服务条款。",

      "pref.title": "界面与刷新偏好",
      "pref.localTag": "本地保存",
      "pref.lang": "界面语言",
      "pref.langHint": "切换控制台全部文案与状态提示",
      "pref.theme": "外观主题",
      "pref.themeHint": "支持亮色与暗色低对比度配色",
      "pref.logRefresh": "调用日志自动刷新",
      "pref.logRefreshHint": "仅在「实时请求」页面可见时轮询",

      "policy.title": "网关策略",
      "policy.serverTag": "服务端",
      "policy.scheduleMode": "调度模式",
      "policy.roundRobin": "会话粘性轮询（有代理推荐）",
      "policy.singleActive": "单号独占（无代理直连推荐）",
      "policy.scheduleHint": "多代理下分散并发，直连建议单号独占",
      "policy.scheduleTip": "有独立代理选「会话粘性轮询」，均摊并发压力；没有买代理、全走本机直连 IP，强烈建议选「单号独占」——锁死 1 个号用到耗尽或异常再冷却切号，最像真人使用。",
      "policy.switchCool": "切号冷却 (秒)",
      "policy.switchCoolHint": "异常触发切号后旧号静默时间",
      "policy.switchCoolTip": "单号独占模式下切换账号前的静默等待时间。避免同一 IP 秒级换号触发风控，直连建议保留 60～300 秒；设 0 表示不等待。",
      "policy.conc": "单号并发",
      "policy.concHint": "范围 1..10，建议保持 1 降低风控",
      "policy.concTip": "同一账号允许同时进行中的最大请求数。官方 CLI 默认串行对话，保持 1 最安全；调高容易触发限流或异常风控。",
      "policy.hold": "连坐急停 (秒)",
      "policy.holdHint": "命中 11140 后全区域暂停派发",
      "policy.holdTip": "某个账号命中 11140 风控封禁后，立即禁用该号并暂停同区域（cn 或 intl）派发的时长。避免立刻换号硬撞引发连坐封号，建议 300 秒；设 0 则只禁用当前号不暂停整区。",
      "policy.deviceTokenFile": "设备 Token 文件 (X-Device-Token)",
      "policy.deviceTokenPlaceholder": "/turing-token/device-token.txt（留空关闭）",
      "policy.deviceTokenTip": "指向外部脚本每 3 分钟原子写入的单行纯文本文件（≤ 1KB，如 /turing-token/device-token.txt）。网关每 60 秒热读一次，仅对国内版 (CN) 生效，国际版默认关闭。多账号共享同一文件在上游视角等同同一设备，请配合「单号独占」使用；已触发 12153 的账号需重新登录。",
      "policy.deviceTokenReload": "重新加载",
      "policy.deviceTokenIntl": "国际版也启用（默认关闭）",
      "policy.deviceTokenUnconfigured": "未配置",
      "policy.deviceTokenLoaded": "已加载：{masked}（{len}B · TTL {ttl}s）",
      "policy.deviceTokenError": "未加载：{err}",
      "policy.deviceTokenReloaded": "已重新加载设备 Token 文件",
      "policy.password": "修改管理密码",
      "policy.passwordPlaceholder": "新管理密码（至少 8 位，留空不改）",
      "policy.saveHint": "保存后立即生效，修改密码会下线其它设备",
      "policy.saveBtn": "保存策略",
      "policy.saved": "已保存网关策略",

      "client.title": "客户端接入",
      "client.copyBaseAria": "复制 Base URL",
      "client.specLabel": "CLI 2.192.0 锁死规范",
      "client.specTls": "独立 TLS",
      "client.curlLabel": "快速验证命令",
      "client.copyCurlAria": "复制 cURL 命令",

      "keys.namePlaceholder": "名称，例如 Zcode / Hermes",
      "keys.createBtn": "创建密钥",
      "keys.empty": "暂无 API Key。",
      "keys.created": "已创建 API Key",
      "keys.copyAria": "复制密钥",
      "keys.toggleAria": "切换密钥状态",
      "keys.deleteTitle": "删除 API Key",
      "keys.deleteConfirm": "删除后使用该密钥的客户端将立即失效。",
      "keys.deleted": "已删除密钥",

      "proxies.title": "独立代理槽",
      "proxies.hintTag": "支持 {uid} 粘性占位符",
      "proxies.namePlaceholder": "备注名，如 广州家宽-1",
      "proxies.namePlaceholderShort": "如 广州家宽-1",
      "proxies.urlPlaceholder": "http://user:pass@host:port 或 socks5h://host:port",
      "proxies.addBtn": "添加代理",
      "proxies.empty": "暂无代理槽，当前默认直连。建议每号绑定独立出口。",
      "proxies.added": "已添加代理槽",
      "proxies.updated": "已更新代理槽",
      "proxies.enabled": "已启用代理槽",
      "proxies.disabled": "已停用代理槽",
      "proxies.testOk": "代理可用：{ip}",
      "proxies.probeOk": "出口 IP {ip} · {ms}ms",
      "proxies.probeErr": "测试失败：{msg}",
      "proxies.toggleAria": "切换代理槽 {name} 启用状态",
      "proxies.deleteTitle": "删除代理槽",
      "proxies.deleteConfirm": "已绑定该槽位的账号将回落为直连。",
      "proxies.deleted": "已删除代理槽",

      "models.title": "可用模型目录（国内 CN）",
      "models.searchPlaceholder": "搜索模型 ID 或名称",
      "models.freeOnly": "仅看免费",
      "models.colId": "模型 ID（点击复制）",
      "models.colName": "名称",
      "models.colCredits": "积分倍率",
      "models.colContext": "上下文",
      "models.colCaps": "能力",
      "models.empty": "暂无模型。",
      "models.emptyFiltered": "没有匹配的模型。",
      "models.freeBadge": "免费",
      "models.capReasoning": "推理",
      "models.capVision": "视觉",
      "models.copyTitle": "点击复制模型 ID",
      "models.note": "注：目录同步自官方国内版 /v3/config 快照，含免费（x0.00）与扣积分倍率模型；实际可用范围以上游账号套餐权限与余额为准。",

      "drawer.aria": "账号详情",
      "drawer.title": "账号详情",
      "drawer.closeAria": "关闭抽屉",
      "drawer.testBtn": "测试对话",
      "drawer.refreshTokenBtn": "刷新 Token",
      "drawer.creditsBtn": "查余额 (非CLI)",
      "drawer.creditsTitle": "官方 CLI 2.192.0 不含此接口，平时遇 402/14018 会自动切号，非必要不建议调用",
      "drawer.unbanBtn": "解除封禁",
      "drawer.proxySlot": "绑定代理槽",
      "drawer.proxySlotDirect": "直连（不使用代理槽）",
      "drawer.proxyUrl": "自定义单号代理 URL（可选，优先于代理槽）",
      "drawer.note": "备注",
      "drawer.notePlaceholder": "客户 / 批次备注",
      "drawer.headerPreview": "CLI 2.192.0 实际出站头预览",
      "drawer.lifecycleTitle": "生命周期与状态明细",
      "drawer.profileTitle": "凭证与设备画像",
      "drawer.alertBanned": "账号已被上游风控封禁 (11140)",
      "drawer.alertRevoked": "Refresh Token 已被上游吊销",
      "drawer.alertError": "最近运行报错",
      "drawer.kvAddedAt": "首次导入",
      "drawer.kvLastImportedAt": "最近重导",
      "drawer.kvUpdatedAt": "最近更新",
      "drawer.kvExpiresAt": "Token 到期",
      "drawer.kvLastRefreshedAt": "最近刷新",
      "drawer.kvRevokedAt": "吊销时间",
      "drawer.kvBannedAt": "封禁时间",
      "drawer.kvLastSuccessAt": "最近成功调用",
      "drawer.kvLastErrorAt": "最近报错",
      "drawer.kvCredits": "积分明细",
      "drawer.kvCreditsAt": "积分查询时间",
      "drawer.kvBalanceUntil": "耗尽冷却至",
      "drawer.kvCooldowns": "模型冷却",
      "drawer.kvInflight": "当前并发",
      "drawer.kvHasRefresh": "Refresh Token",
      "drawer.kvHasDevice": "Device Token",
      "drawer.kvClient": "客户端版本",
      "drawer.kvPlatform": "系统 / 架构",
      "drawer.kvDevice": "设备标识",
      "drawer.kvEnterprise": "企业 ID",
      "drawer.kvProtocolRev": "协议修订",
      "drawer.kvYes": "已配置",
      "drawer.kvNo": "缺失",
      "drawer.kvPaid": "付费",
      "drawer.kvFree": "免费",
      "drawer.relJustNow": "刚刚",
      "drawer.relMinAgo": "{n}分钟前",
      "drawer.relHourAgo": "{n}小时前",
      "drawer.relDayAgo": "{n}天前",
      "drawer.relMinLeft": "剩 {n}分钟",
      "drawer.relHourLeft": "剩 {n}小时",
      "drawer.relDayLeft": "剩 {n}天",
      "drawer.relExpiredAgo": "已过期 {s}",
      "drawer.saved": "已保存账号配置",
      "drawer.tokenRefreshed": "Token 刷新成功",
      "drawer.creditsConfirm": "官方 CodeBuddy CLI 2.192.0 不包含余额查询接口；平时聊天遇 402/14018 会自动冷却切号，频繁调用存在风控暴露风险。确认仅对该单号手动查询一次吗？",
      "drawer.creditsResult": "剩余积分 {n}",
      "drawer.probeOk": "测试通过 · {model} · {ms}ms · {reply}",
      "drawer.probeToast": "CLI 对话测试通过",
      "drawer.probeFail": "测试失败：{msg}",
      "drawer.unbanTitle": "解除封禁标记",
      "drawer.unbanConfirm": "确认该账号已官方解封后再恢复派发？",
      "drawer.unbanned": "已解除封禁",
      "drawer.deleteTitle": "删除账号",
      "drawer.deleteConfirm": "确定从本机移除 {uid}？",
      "drawer.deleted": "已删除账号",

      "import.title": "导入账号 JSON",
      "import.dropZone": "点击选择 JSON 文件，或直接拖拽到这里",
      "import.placeholder": "支持粘贴 account-oauth-hub 的 clean / 86json / workbuddy-accounts JSON",
      "import.submit": "开始导入",
      "import.emptyErr": "请先粘贴或选择 JSON 文件",
      "import.done": "导入完成：新增 {added}，更新 {updated}",

      "editProxy.title": "编辑代理槽",
      "editProxy.name": "备注名",
      "editProxy.url": "代理地址（支持 {uid} 粘性占位符）",
      "editProxy.save": "保存修改",
    },

    en: {
      "login.sub": "Pure CLI 2.192.0 Protocol Gateway",
      "login.passwordLabel": "Admin Password",
      "login.passwordPlaceholder": "Default is admin on first run",
      "login.submit": "Sign In",

      "top.statusTitle": "Protocol lock status",
      "top.statusLocked": "CLI Locked",
      "top.statusHold": "Risk Hold",
      "top.langAria": "Switch language",
      "top.themeAria": "Toggle light/dark theme",
      "theme.light": "Light",
      "theme.dark": "Dark",

      "common.filter": "Filter",
      "common.refresh": "Refresh",
      "common.save": "Save",
      "common.cancel": "Cancel",
      "common.confirm": "Confirm",
      "common.delete": "Delete",
      "common.edit": "Edit",
      "common.test": "Test",
      "common.testing": "Testing…",
      "common.copied": "Copied",
      "common.confirmTitle": "Confirm Action",

      "status.all": "All statuses",
      "status.ready": "Ready",
      "status.cooling": "Cooling",
      "status.empty": "Empty",
      "status.banned": "Banned",
      "status.revoked": "Revoked",
      "status.expired": "Expired",
      "status.disabled": "Disabled",

      "turing.linux_none": "Linux (no Turing header)",
      "turing.own_token": "Own Token",
      "turing.file_token": "Shared File Token",
      "turing.error_100005": "Win/Mac -100005",

      "nav.aria": "Primary navigation",
      "nav.accounts": "Accounts",
      "nav.requests": "Requests",
      "nav.access": "Settings",
      "nav.logout": "Logout",
      "nav.logoutTitle": "Sign out",
      "nav.groupOverview": "Overview & Dispatch",
      "nav.groupSystem": "Gateway & Security",
      "nav.openMenuAria": "Open navigation menu",

      "accounts.title": "Account Queue",
      "accounts.desc": "Manage multi-account scheduling, isolated TLS proxy egress, and CLI 2.192.0 profiles",
      "accounts.importBtn": "Import",
      "accounts.clearHold": "Resume",
      "accounts.holdNotice": "Hit 11140 risk control; dispatching paused ({parts})",
      "accounts.statAria": "Live summary",
      "accounts.searchPlaceholder": "Search nickname / UID",
      "accounts.filterStatusAria": "Filter by status",
      "accounts.refreshAria": "Refresh list",
      "accounts.cleanupBtn": "Clean up ({n})",
      "accounts.cleanupTitle": "Remove revoked, expired, or banned accounts",
      "accounts.cleanupConfirmTitle": "Clean Up Accounts",
      "accounts.cleanupConfirmBody": "Remove {revoked} revoked + {expired} expired + {banned} banned account(s) ({total} total)? Disabled and healthy accounts will be kept.",
      "accounts.cleanupNone": "No revoked, expired, or banned accounts to clean up",
      "accounts.cleanupDone": "Removed {n} account(s)",
      "accounts.colAccount": "Account / UID",
      "accounts.colStatus": "Status",
      "accounts.colActivity": "Imported / Activity",
      "accounts.colProfile": "Profile",
      "accounts.colProxy": "Proxy Egress",
      "accounts.colCredits": "Credits",
      "accounts.colEnabled": "Active",
      "accounts.importedPrefix": "Added",
      "accounts.reimportedPrefix": "Re-imp",
      "accounts.revokedPrefix": "Revoked",
      "accounts.bannedPrefix": "Banned",
      "accounts.lastCallPrefix": "OK",
      "accounts.lastErrPrefix": "Err",
      "accounts.expiresPrefix": "Exp",
      "accounts.expiredShort": "Expired",
      "accounts.creditsUpdatedTip": "Updated {time}",
      "accounts.creditsDetailTip": "Used {used} / Total {size} · Updated {time}",
      "accounts.coolUntil": "until {time}",
      "accounts.emptyNone": "No accounts yet. Click Import and paste JSON exported from account-oauth-hub.",
      "accounts.emptyFiltered": "No accounts match the current filters.",
      "accounts.direct": "Direct",
      "accounts.copyUidTitle": "Click to copy full UID",
      "accounts.toggleOn": "Click to disable",
      "accounts.toggleOff": "Click to enable",
      "accounts.toggleBanned": "Account is banned; clear ban first",
      "accounts.toggleRevoked": "Revoked; re-import or refresh successfully before enabling",
      "accounts.toggleAria": "Toggle {name}",
      "accounts.holdCleared": "Regional hold cleared",

      "stat.ready": "Ready Accounts",
      "stat.readyHint": "Available for dispatch",
      "stat.credits": "Total Credits",
      "stat.creditsHint": "Remaining balance across pool",
      "stat.requests": "Requests Today",
      "stat.requestsHint": "Calls made today",
      "stat.requestsErr": "{n} errors",
      "stat.risk": "Risk / Banned",
      "stat.riskHint": "11140 banned or revoked",

      "requests.title": "Live Requests",
      "requests.desc": "Inspect recent routed calls, status codes, latency, and token usage",
      "requests.autoToggleTitle": "Toggle auto-refresh",
      "requests.autoOn": "Live",
      "requests.autoOff": "Paused",
      "requests.intervalAria": "Auto-refresh interval",
      "requests.filterAria": "Filter results",
      "requests.filterAll": "All",
      "requests.filterErr": "Errors only",
      "requests.refreshAria": "Refresh logs",
      "requests.clearBtn": "Clear",
      "requests.colTime": "Time",
      "requests.colModel": "Model",
      "requests.colAccount": "Account",
      "requests.colStatus": "Status",
      "requests.colLatency": "Latency",
      "requests.colCache": "Cache",
      "requests.colTokens": "Tokens",
      "requests.empty": "No request logs yet.",

      "stats.rangeAria": "Stats time range",
      "stats.rangeToday": "Today",
      "stats.range24h": "24h",
      "stats.range7d": "7d",
      "stats.rangeAll": "All",
      "stats.retainedHint": "{n} logs retained",
      "stats.summaryAria": "Usage summary",
      "stats.requests": "Total Requests",
      "stats.requestsHint": "{rate}% success ({err} errors)",
      "stats.tokens": "Token Usage",
      "stats.tokensHint": "In {in} · Out {out}",
      "stats.tokensHintReasoning": "In {in} · Out {out} · Reasoning {r}",
      "stats.cacheRate": "Cache Hit Rate",
      "stats.cacheHint": "Hit {hit} / Write {create}",
      "stats.latency": "Avg Latency",
      "stats.ttftHint": "Avg TTFT {ms}ms",
      "stats.ttftNone": "No streaming TTFT samples yet",
      "stats.tabsAria": "Logs and usage views",
      "stats.tabLogs": "Requests",
      "stats.tabModels": "By Model",
      "stats.tabAccounts": "By Account",
      "stats.tabTrend": "24h Trend",
      "stats.colModel": "Model",
      "stats.colAccount": "Account",
      "stats.colReqs": "Calls",
      "stats.colSuccess": "Success",
      "stats.colTokens": "Tokens",
      "stats.colCacheRate": "Cache Rate",
      "stats.colLatency": "Latency / TTFT",
      "stats.colAvgLatency": "Avg Latency",
      "stats.trendTitle": "24-Hour Request & Cache Trend",
      "stats.legendReq": "Requests",
      "stats.legendCache": "Cache hit %",
      "stats.emptyData": "No usage data in this range.",
      "stats.trendTip": "{label} · {reqs} calls ({errs} err) · Cache {rate}%",
      "requests.lastUpdated": "Updated: {time}",
      "requests.stateRunning": "Auto-refresh every {sec}s",
      "requests.statePausedHidden": "Paused while tab is hidden",
      "requests.statePaused": "Auto-refresh is off",
      "requests.stateError": "Last refresh failed: {msg}",
      "requests.clearTitle": "Clear Request Logs",
      "requests.clearConfirm": "This clears recent in-memory request logs only.",

      "refresh.off": "Off",
      "refresh.2s": "Every 2s",
      "refresh.5s": "Every 5s",
      "refresh.10s": "Every 10s",
      "refresh.30s": "Every 30s",

      "access.title": "Settings & Access",
      "access.desc": "Preferences, dispatch policy, API keys, isolated proxy slots, and model catalog",
      "access.tabsAria": "Settings sections",

      "tab.general": "Policy & Prefs",
      "tab.access": "Access & Keys",
      "tab.proxies": "Proxies",
      "tab.models": "Models",
      "tab.about": "About",

      "about.projectTitle": "About Project",
      "about.projectDesc": "A zero-dependency, pure Go single-binary CodeBuddy CLI 2.192.0 reverse proxy gateway. Customized for multi-account isolation and anti-ban protection without desktop or VSCode baggage.",
      "about.chipTls": "Isolated TLS Slots",
      "about.chipLinux": "Linux Default Profile",
      "about.repoLabel": "GitHub Repository",
      "about.repoHint": "Source code, docs, and future releases",
      "about.linkPending": "URL not set yet",
      "about.refsTitle": "References & Credits",
      "about.refsTag": "Customized",
      "about.refUiRole": "UI Reference",
      "about.refUiDesc": "Inspired by its sidebar-free centered workspace, top utility pills, and floating bottom dock, adapted with bilingual i18n and light/dark themes.",
      "about.refCoreRole": "Core Proxy Reference",
      "about.refCoreDesc": "Informed by its core reverse-proxy runtime and scheduling approach, customized with strict CLI 2.192.0 headers, no desktop tasks/check-ins, Linux Turing profile, and anti-cascade holds.",
      "about.disclaimer": "For technical study and personal gateway use only. Please respect upstream terms of service.",

      "pref.title": "Interface & Refresh",
      "pref.localTag": "Local",
      "pref.lang": "Language",
      "pref.langHint": "Switch all labels, statuses, and alerts",
      "pref.theme": "Appearance",
      "pref.themeHint": "Light and dark neutral Zinc themes",
      "pref.logRefresh": "Log Auto-Refresh",
      "pref.logRefreshHint": "Polls only while Live Requests is visible",

      "policy.title": "Gateway Policy",
      "policy.serverTag": "Server",
      "policy.scheduleMode": "Scheduling Mode",
      "policy.roundRobin": "Sticky Round-Robin (with proxies)",
      "policy.singleActive": "Single Active (direct IP)",
      "policy.scheduleHint": "Spread load with proxies; isolate on direct IP",
      "policy.scheduleTip": "Use Sticky Round-Robin when each account has its own proxy IP. On a shared direct IP without proxies, strongly prefer Single Active—it stays on one account until exhausted or failed, then cools down before switching.",
      "policy.switchCool": "Switch Cooldown (s)",
      "policy.switchCoolHint": "Quiet window after failing over an account",
      "policy.switchCoolTip": "Quiet delay before switching accounts in Single Active mode. Prevents back-to-back account hopping from the same IP; 60–300s is recommended for direct connections.",
      "policy.conc": "Concurrency / Account",
      "policy.concHint": "Range 1..10; keep at 1 to lower risk",
      "policy.concTip": "Max concurrent in-flight requests per account. Official CLI runs serially, so keeping this at 1 is safest.",
      "policy.hold": "Risk Hold (s)",
      "policy.holdHint": "Global pause duration on 11140 hit",
      "policy.holdTip": "After an account hits 11140, disables that account and pauses dispatching for its realm (cn or intl) for this duration to prevent cascading bans. Set to 0 to only disable the offending account.",
      "policy.deviceTokenFile": "Device Token File (X-Device-Token)",
      "policy.deviceTokenPlaceholder": "/turing-token/device-token.txt (blank to disable)",
      "policy.deviceTokenTip": "Absolute path to a single-line plain-text token file (<= 1KB) atomically written every ~3 min by an external feeder. Hot-reloaded every 60s, enabled for CN by default and disabled for Intl. Sharing one token across accounts links them to one device—prefer Single Active mode and re-login revoked accounts.",
      "policy.deviceTokenReload": "Reload",
      "policy.deviceTokenIntl": "Enable for Intl too (off by default)",
      "policy.deviceTokenUnconfigured": "Not configured",
      "policy.deviceTokenLoaded": "Loaded: {masked} ({len}B · TTL {ttl}s)",
      "policy.deviceTokenError": "Not loaded: {err}",
      "policy.deviceTokenReloaded": "Reloaded device token file",
      "policy.password": "Change Admin Password",
      "policy.passwordPlaceholder": "New password (min 8 chars, blank to keep)",
      "policy.saveHint": "Applies immediately; password change logs out other sessions",
      "policy.saveBtn": "Save Policy",
      "policy.saved": "Gateway policy saved",

      "client.title": "Client Setup",
      "client.copyBaseAria": "Copy Base URL",
      "client.specLabel": "CLI 2.192.0 Lock Spec",
      "client.specTls": "Isolated TLS",
      "client.curlLabel": "Quick Verify Command",
      "client.copyCurlAria": "Copy cURL command",

      "keys.namePlaceholder": "Name, e.g. Zcode / Hermes",
      "keys.createBtn": "Create Key",
      "keys.empty": "No API keys yet.",
      "keys.created": "API key created",
      "keys.copyAria": "Copy API key",
      "keys.toggleAria": "Toggle API key",
      "keys.deleteTitle": "Delete API Key",
      "keys.deleteConfirm": "Clients using this key will lose access immediately.",
      "keys.deleted": "API key deleted",

      "proxies.title": "Proxy Slots",
      "proxies.hintTag": "Supports {uid} sticky token",
      "proxies.namePlaceholder": "Label, e.g. GZ-Home-1",
      "proxies.namePlaceholderShort": "e.g. GZ-Home-1",
      "proxies.urlPlaceholder": "http://user:pass@host:port or socks5h://host:port",
      "proxies.addBtn": "Add Proxy",
      "proxies.empty": "No proxy slots yet (direct egress). Bind isolated egress per account when possible.",
      "proxies.added": "Proxy slot added",
      "proxies.updated": "Proxy slot updated",
      "proxies.enabled": "Proxy slot enabled",
      "proxies.disabled": "Proxy slot disabled",
      "proxies.testOk": "Proxy OK: {ip}",
      "proxies.probeOk": "Egress IP {ip} · {ms}ms",
      "proxies.probeErr": "Probe failed: {msg}",
      "proxies.toggleAria": "Toggle proxy slot {name}",
      "proxies.deleteTitle": "Delete Proxy Slot",
      "proxies.deleteConfirm": "Accounts bound to this slot will fall back to direct egress.",
      "proxies.deleted": "Proxy slot deleted",

      "models.title": "Available Models (CN)",
      "models.searchPlaceholder": "Search model ID or name",
      "models.freeOnly": "Free only",
      "models.colId": "Model ID (click to copy)",
      "models.colName": "Name",
      "models.colCredits": "Multiplier",
      "models.colContext": "Context",
      "models.colCaps": "Capabilities",
      "models.empty": "No models available.",
      "models.emptyFiltered": "No matching models.",
      "models.freeBadge": "Free",
      "models.capReasoning": "Reasoning",
      "models.capVision": "Vision",
      "models.copyTitle": "Click to copy model ID",
      "models.note": "Synced from official CN /v3/config snapshot with free (x0.00) and paid multipliers. Actual availability depends on account plan and balance.",

      "drawer.aria": "Account Inspector",
      "drawer.title": "Account Inspector",
      "drawer.closeAria": "Close drawer",
      "drawer.testBtn": "Test Chat",
      "drawer.refreshTokenBtn": "Refresh Token",
      "drawer.creditsBtn": "Credits (non-CLI)",
      "drawer.creditsTitle": "Official CLI 2.192.0 does not expose this endpoint. Avoid frequent manual calls.",
      "drawer.unbanBtn": "Clear Ban",
      "drawer.proxySlot": "Assigned Proxy Slot",
      "drawer.proxySlotDirect": "Direct (no proxy slot)",
      "drawer.proxyUrl": "Custom Per-Account Proxy URL (overrides slot)",
      "drawer.note": "Note",
      "drawer.notePlaceholder": "Customer / batch note",
      "drawer.headerPreview": "CLI 2.192.0 Outbound Header Preview",
      "drawer.lifecycleTitle": "Lifecycle & Diagnostics",
      "drawer.profileTitle": "Credentials & Device Profile",
      "drawer.alertBanned": "Account banned by upstream risk control (11140)",
      "drawer.alertRevoked": "Refresh token revoked by upstream",
      "drawer.alertError": "Latest runtime error",
      "drawer.kvAddedAt": "First imported",
      "drawer.kvLastImportedAt": "Last re-imported",
      "drawer.kvUpdatedAt": "Last updated",
      "drawer.kvExpiresAt": "Token expires",
      "drawer.kvLastRefreshedAt": "Last refreshed",
      "drawer.kvRevokedAt": "Revoked at",
      "drawer.kvBannedAt": "Banned at",
      "drawer.kvLastSuccessAt": "Last success",
      "drawer.kvLastErrorAt": "Last error",
      "drawer.kvCredits": "Credits detail",
      "drawer.kvCreditsAt": "Credits updated",
      "drawer.kvBalanceUntil": "Balance hold until",
      "drawer.kvCooldowns": "Model cooldowns",
      "drawer.kvInflight": "In-flight",
      "drawer.kvHasRefresh": "Refresh Token",
      "drawer.kvHasDevice": "Device Token",
      "drawer.kvClient": "Client version",
      "drawer.kvPlatform": "OS / Arch",
      "drawer.kvDevice": "Device ID / Name",
      "drawer.kvEnterprise": "Enterprise ID",
      "drawer.kvProtocolRev": "Protocol rev",
      "drawer.kvYes": "Present",
      "drawer.kvNo": "Missing",
      "drawer.kvPaid": "Paid",
      "drawer.kvFree": "Free",
      "drawer.relJustNow": "just now",
      "drawer.relMinAgo": "{n}m ago",
      "drawer.relHourAgo": "{n}h ago",
      "drawer.relDayAgo": "{n}d ago",
      "drawer.relMinLeft": "{n}m left",
      "drawer.relHourLeft": "{n}h left",
      "drawer.relDayLeft": "{n}d left",
      "drawer.relExpiredAgo": "expired {s}",
      "drawer.saved": "Account settings saved",
      "drawer.tokenRefreshed": "Token refreshed",
      "drawer.creditsConfirm": "Official CodeBuddy CLI 2.192.0 does not include a credits endpoint. Frequent calls may increase risk. Query this account once?",
      "drawer.creditsResult": "Remaining credits: {n}",
      "drawer.probeOk": "Passed · {model} · {ms}ms · {reply}",
      "drawer.probeToast": "CLI chat test passed",
      "drawer.probeFail": "Test failed: {msg}",
      "drawer.unbanTitle": "Clear Ban Flag",
      "drawer.unbanConfirm": "Confirm this account has been unbanned upstream before resuming dispatch?",
      "drawer.unbanned": "Ban cleared",
      "drawer.deleteTitle": "Delete Account",
      "drawer.deleteConfirm": "Remove {uid} from this instance?",
      "drawer.deleted": "Account deleted",

      "import.title": "Import Accounts JSON",
      "import.dropZone": "Click to choose a JSON file, or drag & drop here",
      "import.placeholder": "Paste clean / 86json / workbuddy-accounts JSON from account-oauth-hub",
      "import.submit": "Import",
      "import.emptyErr": "Please paste or choose a JSON file first",
      "import.done": "Imported: {added} added, {updated} updated",

      "editProxy.title": "Edit Proxy Slot",
      "editProxy.name": "Label",
      "editProxy.url": "Proxy URL (supports {uid} sticky token)",
      "editProxy.save": "Save Changes",
    },
  };

  function detectDefaultLang() {
    const saved = localStorage.getItem("ccp_lang");
    if (saved === "zh-CN" || saved === "en") return saved;
    const nav = (navigator.language || "").toLowerCase();
    return nav.startsWith("zh") ? "zh-CN" : "zh-CN";
  }

  function loadRefreshSec() {
    const raw = localStorage.getItem("ccp_log_refresh");
    if (raw === null) return 5;
    const n = Number(raw);
    return [0, 2, 5, 10, 30].includes(n) ? n : 5;
  }

  const state = {
    lang: detectDefaultLang(),
    view: "accounts",
    accessTab: localStorage.getItem("ccp_access_tab") || "general",
    reqTab: localStorage.getItem("ccp_req_tab") || "logs",
    statsRange: localStorage.getItem("ccp_stats_range") || "24h",
    stats: null,
    accounts: [],
    requests: [],
    proxies: [],
    proxyProbes: {},
    editingProxyId: null,
    models: [],
    keys: [],
    overview: {},
    selectedUID: null,
    confirmResolve: null,
    logRefreshSec: loadRefreshSec(),
    logLastNonZeroSec: 5,
    logTimer: null,
    logInFlight: false,
    logLastUpdatedAt: 0,
    logLastError: "",
    overviewTimer: null,
    overviewInFlight: false,
  };
  if (state.logRefreshSec > 0) state.logLastNonZeroSec = state.logRefreshSec;

  const ICONS = {
    copy: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><rect x="9" y="9" width="13" height="13" rx="2"/><path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"/></svg>',
    check: '<svg class="icon-swap-in" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5"><path class="check-draw" d="M5 12.5 10 17.5 19 7"/></svg>',
    sun: '<svg class="theme-spin" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="12" cy="12" r="4"/><path d="M12 2v2m0 16v2M4.93 4.93l1.41 1.41m11.32 11.32 1.41 1.41M2 12h2m16 0h2M4.93 19.07l1.41-1.41m11.32-11.32 1.41-1.41"/></svg>',
    moon: '<svg class="theme-spin" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M12 3a6 6 0 0 0 9 9 9 9 0 1 1-9-9Z"/></svg>',
  };

  function t(key, vars = {}) {
    const dict = I18N[state.lang] || I18N["zh-CN"];
    let str = dict[key] ?? I18N["zh-CN"][key] ?? key;
    for (const [k, v] of Object.entries(vars)) {
      str = str.replaceAll(`{${k}}`, String(v));
    }
    return str;
  }

  function statusText(status) {
    return t(`status.${status}`) !== `status.${status}` ? t(`status.${status}`) : status;
  }

  function turingText(mode) {
    return t(`turing.${mode}`) !== `turing.${mode}` ? t(`turing.${mode}`) : mode;
  }

  function esc(str) {
    return String(str ?? "")
      .replace(/&/g, "&amp;")
      .replace(/</g, "&lt;")
      .replace(/>/g, "&gt;")
      .replace(/"/g, "&quot;");
  }

  function fmtTime(epoch) {
    if (!epoch) return "—";
    const d = new Date(epoch * 1000);
    const pad = (n) => String(n).padStart(2, "0");
    return `${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`;
  }

  function fmtDateTimeFull(epoch) {
    if (!epoch) return "—";
    const d = new Date(epoch * 1000);
    const pad = (n) => String(n).padStart(2, "0");
    return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`;
  }

  function fmtRelPast(epoch) {
    if (!epoch) return "";
    const diff = Math.max(0, Math.floor(Date.now() / 1000) - Number(epoch));
    if (diff < 60) return t("drawer.relJustNow");
    if (diff < 3600) return t("drawer.relMinAgo", { n: Math.floor(diff / 60) });
    if (diff < 86400) return t("drawer.relHourAgo", { n: Math.floor(diff / 3600) });
    return t("drawer.relDayAgo", { n: Math.floor(diff / 86400) });
  }

  function fmtRelFuture(epoch) {
    if (!epoch) return "";
    const diff = Number(epoch) - Math.floor(Date.now() / 1000);
    if (diff <= 0) {
      return t("drawer.relExpiredAgo", { s: fmtRelPast(epoch) });
    }
    if (diff < 3600) return t("drawer.relMinLeft", { n: Math.max(1, Math.floor(diff / 60)) });
    if (diff < 86400) return t("drawer.relHourLeft", { n: Math.floor(diff / 3600) });
    return t("drawer.relDayLeft", { n: Math.floor(diff / 86400) });
  }

  function fmtTimeWithRel(epoch, mode = "past") {
    if (!epoch) return "—";
    const rel = mode === "future" ? fmtRelFuture(epoch) : fmtRelPast(epoch);
    return rel ? `${fmtDateTimeFull(epoch)} (${rel})` : fmtDateTimeFull(epoch);
  }

  function fmtClock(ms) {
    if (!ms) return "—";
    const d = new Date(ms);
    const pad = (n) => String(n).padStart(2, "0");
    return `${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`;
  }

  function fmtNum(v) {
    const n = Number(v || 0);
    if (!Number.isFinite(n)) return "0";
    const loc = state.lang === "en" ? "en-US" : "zh-CN";
    return n % 1 === 0 ? n.toLocaleString(loc) : n.toFixed(1);
  }

  function showToast(message, isError = false, withCheck = false) {
    const stack = $("#toastStack");
    const el = document.createElement("div");
    el.className = "toast" + (isError ? " is-error" : "");
    el.innerHTML = (withCheck && !isError ? ICONS.check : "") + `<span>${esc(message)}</span>`;
    stack.appendChild(el);
    requestAnimationFrame(() => el.classList.add("is-open"));
    setTimeout(() => {
      el.classList.add("is-closing");
      el.classList.remove("is-open");
      setTimeout(() => el.remove(), 220);
    }, 2600);
  }

  function shake(el) {
    if (!el) return;
    el.classList.remove("is-shaking");
    void el.offsetWidth;
    el.classList.add("is-shaking");
  }

  async function copyText(text, btnEl) {
    try {
      await navigator.clipboard.writeText(text);
    } catch {
      const ta = document.createElement("textarea");
      ta.value = text;
      ta.style.position = "fixed";
      ta.style.opacity = "0";
      document.body.appendChild(ta);
      ta.select();
      document.execCommand("copy");
      ta.remove();
    }
    if (btnEl) {
      const iconTarget = btnEl.querySelector("svg") ? btnEl : null;
      if (iconTarget) {
        const old = iconTarget.innerHTML;
        if (btnEl.classList.contains("uid-cell")) {
          const ic = btnEl.querySelector(".copy-inline-icon");
          if (ic) {
            ic.outerHTML = `<span class="copy-inline-icon" style="color:var(--zen-success)">${ICONS.check}</span>`;
            setTimeout(() => {
              const cur = btnEl.querySelector(".copy-inline-icon");
              if (cur) cur.outerHTML = ICONS.copy.replace("<svg", '<svg class="copy-inline-icon"');
            }, 900);
          }
        } else {
          btnEl.innerHTML = ICONS.check;
          setTimeout(() => { btnEl.innerHTML = old; }, 900);
        }
      }
    }
    showToast(t("common.copied"), false, false);
  }

  async function api(url, opts = {}) {
    const res = await fetch(url, {
      credentials: "same-origin",
      headers: { "Content-Type": "application/json", ...(opts.headers || {}) },
      ...opts,
    });
    const text = await res.text();
    let data = {};
    try { data = text ? JSON.parse(text) : {}; } catch { data = {}; }
    if (!res.ok) {
      const errCode = data?.error?.code || data?.error?.type || "";
      if (res.status === 401 && url !== "/api/admin/login" && errCode === "unauthorized") {
        stopLogAutoRefresh();
        showLogin();
      }
      const msg = data?.error?.message || data?.message || `HTTP ${res.status}`;
      throw new Error(msg);
    }
    return data;
  }

  /* Language */
  function applyLang(lang) {
    state.lang = lang === "en" ? "en" : "zh-CN";
    localStorage.setItem("ccp_lang", state.lang);
    document.documentElement.lang = state.lang;

    $$("[data-i18n]").forEach((el) => {
      const k = el.getAttribute("data-i18n");
      if (k) el.textContent = t(k);
    });
    $$("[data-i18n-placeholder]").forEach((el) => {
      const k = el.getAttribute("data-i18n-placeholder");
      if (k) el.setAttribute("placeholder", t(k));
    });
    $$("[data-i18n-title]").forEach((el) => {
      const k = el.getAttribute("data-i18n-title");
      if (k) el.setAttribute("title", t(k));
    });
    $$("[data-i18n-aria]").forEach((el) => {
      const k = el.getAttribute("data-i18n-aria");
      if (k) el.setAttribute("aria-label", t(k));
    });

    const langLabel = $("#langLabel");
    if (langLabel) langLabel.textContent = state.lang === "en" ? "EN" : "中文";
    const loginLangLabel = $("#loginLangLabel");
    if (loginLangLabel) loginLangLabel.textContent = state.lang === "en" ? "中文" : "EN";

    $$("[data-set-lang]").forEach((btn) => {
      btn.classList.toggle("is-active", btn.dataset.setLang === state.lang);
    });

    // Update theme label in current language
    const curTheme = document.documentElement.getAttribute("data-theme") || "light";
    const themeLabel = $("#themeLabel");
    if (themeLabel) themeLabel.textContent = curTheme === "dark" ? t("theme.light") : t("theme.dark");

    renderOverview();
    renderAccounts();
    renderRequests();
    renderStats();
    renderKeys();
    renderProxies();
    renderModels();
    renderAboutLinks();
    renderLogRefreshUI();
    if (state.selectedUID && !$("#inspectorDrawer").hidden) {
      const acc = state.accounts.find((a) => a.uid === state.selectedUID);
      if (acc) {
        $("#drawerSub").textContent = `${acc.uid} · ${acc.realm.toUpperCase()} · ${statusText(acc.status)}`;
        $("#drawerTuringLabel").textContent = turingText(acc.turingMode);
      }
    }
    requestAnimationFrame(updateDockIndicator);
  }

  function toggleLang() {
    applyLang(state.lang === "en" ? "zh-CN" : "en");
  }

  /* Theme */
  function applyTheme(theme) {
    const tt = theme === "dark" ? "dark" : "light";
    document.documentElement.setAttribute("data-theme", tt);
    localStorage.setItem("ccp_theme", tt);
    const label = $("#themeLabel");
    const icon = $("#themeIcon");
    if (label) label.textContent = tt === "dark" ? t("theme.light") : t("theme.dark");
    if (icon) icon.outerHTML = (tt === "dark" ? ICONS.sun : ICONS.moon).replace("<svg", '<svg id="themeIcon"');
    $$("[data-set-theme]").forEach((btn) => {
      btn.classList.toggle("is-active", btn.dataset.setTheme === tt);
    });
  }

  function toggleTheme() {
    const cur = document.documentElement.getAttribute("data-theme") || "light";
    applyTheme(cur === "dark" ? "light" : "dark");
  }

  /* Floating Dock sliding pill indicator */
  function updateDockIndicator() {
    const dock = $("#floatingDock");
    const ind = $("#dockIndicator");
    if (!dock || !ind) return;
    const active = dock.querySelector(".dock-item.is-active");
    if (!active || active.offsetWidth === 0) {
      ind.style.opacity = "0";
      return;
    }
    ind.style.opacity = "1";
    ind.style.width = `${active.offsetWidth}px`;
    ind.style.transform = `translateX(${active.offsetLeft - 8}px)`;
  }

  function setMobileMenu(open) {
    const menu = $("#dockMobileMenu");
    const fab = $("#dockMobileFab");
    if (!menu || !fab) return;
    if (open) {
      menu.hidden = false;
      requestAnimationFrame(() => menu.classList.add("is-open"));
      fab.setAttribute("aria-expanded", "true");
    } else {
      menu.classList.remove("is-open");
      fab.setAttribute("aria-expanded", "false");
      setTimeout(() => { if (!menu.classList.contains("is-open")) menu.hidden = true; }, 190);
    }
  }

  /* Fill in real GitHub URLs here when published. Empty strings show a neutral placeholder. */
  const ABOUT_LINKS = {
    repo: "",
    workbuddyManager: "",
    workbuddy2ApiHub: "",
  };

  /* Access Sub-tabs */
  function renderAboutLinks() {
    const slots = [
      ["aboutRepoLink", ABOUT_LINKS.repo],
      ["aboutRefUiLink", ABOUT_LINKS.workbuddyManager],
      ["aboutRefCoreLink", ABOUT_LINKS.workbuddy2ApiHub],
    ];
    for (const [id, raw] of slots) {
      const el = document.getElementById(id);
      if (!el) continue;
      const url = String(raw || "").trim();
      el.innerHTML = "";
      if (url && /^https?:\/\//i.test(url)) {
        const a = document.createElement("a");
        a.href = url;
        a.target = "_blank";
        a.rel = "noopener noreferrer";
        a.className = "about-link mono";
        a.textContent = url.replace(/^https?:\/\//i, "");
        el.appendChild(a);
      } else {
        const span = document.createElement("span");
        span.className = "about-link-pending";
        span.textContent = t("about.linkPending");
        el.appendChild(span);
      }
    }
  }

  function setAccessTab(tab) {
    const valid = ["general", "access", "proxies", "models", "about"].includes(tab) ? tab : "general";
    state.accessTab = valid;
    localStorage.setItem("ccp_access_tab", valid);
    $$(".config-tab").forEach((b) => {
      const active = b.dataset.configTab === valid;
      b.classList.toggle("is-active", active);
      b.setAttribute("aria-selected", active ? "true" : "false");
    });
    $$(".config-pane").forEach((p) => {
      p.hidden = p.dataset.configPane !== valid;
    });
    if (valid === "about") renderAboutLinks();
  }

  /* Requests Sub-tabs */
  function setReqTab(tab) {
    const valid = ["logs", "models", "accounts", "trend"].includes(tab) ? tab : "logs";
    state.reqTab = valid;
    localStorage.setItem("ccp_req_tab", valid);
    $$(".req-tab").forEach((b) => {
      const active = b.dataset.reqTab === valid;
      b.classList.toggle("is-active", active);
      b.setAttribute("aria-selected", active ? "true" : "false");
    });
    $$(".req-pane").forEach((p) => {
      p.hidden = p.dataset.reqPane !== valid;
    });
  }

  /* Navigation */
  function setView(view) {
    const valid = ["accounts", "requests", "access"].includes(view) ? view : "accounts";
    state.view = valid;
    location.hash = valid;
    localStorage.setItem("ccp_view", valid);
    $$(".dock-item[data-view], .dock-menu-item[data-view]").forEach((b) => b.classList.toggle("is-active", b.dataset.view === valid));
    $("#viewAccounts").hidden = valid !== "accounts";
    $("#viewRequests").hidden = valid !== "requests";
    $("#viewAccess").hidden = valid !== "access";
    setMobileMenu(false);
    requestAnimationFrame(updateDockIndicator);
    if (valid === "requests") {
      setReqTab(state.reqTab);
      loadRequests({ silent: true });
      syncLogAutoRefresh();
    } else {
      stopLogAutoRefresh();
    }
    if (valid === "access") {
      setAccessTab(state.accessTab);
      loadAccess();
    }
  }

  /* Log Auto-Refresh Engine */
  function renderLogRefreshUI() {
    const sec = state.logRefreshSec;
    const isOn = sec > 0;
    const btn = $("#btnToggleAutoRefresh");
    const dot = $("#liveDot");
    const label = $("#liveLabel");
    const sel = $("#reqRefreshInterval");
    const prefSel = $("#prefLogRefresh");
    const updatedEl = $("#reqLastUpdated");
    const stateEl = $("#reqAutoState");

    if (btn) btn.setAttribute("aria-pressed", isOn ? "true" : "false");
    if (dot) {
      if (state.logLastError && isOn) dot.className = "live-dot is-error";
      else dot.className = isOn && !document.hidden ? "live-dot is-on" : "live-dot";
    }
    if (label) label.textContent = isOn ? t("requests.autoOn") : t("requests.autoOff");
    if (sel) sel.value = String(sec);
    if (prefSel) prefSel.value = String(sec);
    if (updatedEl) {
      updatedEl.textContent = state.logLastUpdatedAt
        ? t("requests.lastUpdated", { time: fmtClock(state.logLastUpdatedAt) })
        : "—";
    }
    if (stateEl) {
      if (state.logLastError) {
        stateEl.textContent = t("requests.stateError", { msg: state.logLastError });
        stateEl.style.color = "var(--zen-error-fg)";
      } else {
        stateEl.style.color = "";
        if (!isOn) stateEl.textContent = t("requests.statePaused");
        else if (document.hidden) stateEl.textContent = t("requests.statePausedHidden");
        else stateEl.textContent = t("requests.stateRunning", { sec });
      }
    }
  }

  function stopLogAutoRefresh() {
    if (state.logTimer) {
      clearInterval(state.logTimer);
      state.logTimer = null;
    }
  }

  function syncLogAutoRefresh() {
    stopLogAutoRefresh();
    const shouldRun =
      state.view === "requests" &&
      state.logRefreshSec > 0 &&
      !document.hidden &&
      !$("#appShell").hidden;
    if (shouldRun) {
      state.logTimer = setInterval(() => {
        if (state.view === "requests" && !document.hidden && !$("#appShell").hidden) {
          loadRequests({ silent: true });
        }
      }, state.logRefreshSec * 1000);
    }
    renderLogRefreshUI();
  }

  function setLogRefreshSec(sec) {
    const valid = [0, 2, 5, 10, 30].includes(Number(sec)) ? Number(sec) : 0;
    state.logRefreshSec = valid;
    if (valid > 0) state.logLastNonZeroSec = valid;
    localStorage.setItem("ccp_log_refresh", String(valid));
    syncLogAutoRefresh();
  }

  function stopOverviewAutoRefresh() {
    if (state.overviewTimer) {
      clearInterval(state.overviewTimer);
      state.overviewTimer = null;
    }
  }

  function syncOverviewAutoRefresh() {
    stopOverviewAutoRefresh();
    if (!document.hidden && !$("#appShell").hidden) {
      state.overviewTimer = setInterval(() => {
        if (!document.hidden && !$("#appShell").hidden) {
          loadOverviewAndAccounts();
        }
      }, 5000);
    }
  }

  async function loadOverviewAndAccounts() {
    if (state.overviewInFlight) return;
    state.overviewInFlight = true;
    try {
      const [ov, ac] = await Promise.all([
        api("/api/admin/overview"),
        api("/api/admin/accounts"),
      ]);
      state.overview = ov;
      state.accounts = ac.accounts || [];
      renderOverview();
      if (state.view === "accounts") {
        renderAccounts();
      }
    } catch (_) {
      // 静默轮询失败不弹干扰提示
    } finally {
      state.overviewInFlight = false;
    }
  }

  /* Login / Logout */
  function showLogin() {
    stopLogAutoRefresh();
    stopOverviewAutoRefresh();
    $("#appShell").hidden = true;
    $("#loginView").hidden = false;
    setTimeout(() => $("#loginPassword")?.focus(), 50);
  }

  function showApp() {
    $("#loginView").hidden = true;
    $("#appShell").hidden = false;
    const base = `${location.origin}/v1`;
    $("#accessBaseUrl").textContent = base;
    const curl = $("#accessCurlSnippet");
    if (curl) curl.textContent = `curl ${base}/models -H "Authorization: Bearer sk-ccp-..."`;
    syncOverviewAutoRefresh();
  }

  async function refreshAll() {
    try {
      const [ov, ac, pr, rq, st] = await Promise.all([
        api("/api/admin/overview"),
        api("/api/admin/accounts"),
        api("/api/admin/proxies"),
        api("/api/admin/requests"),
        api(`/api/admin/stats?range=${encodeURIComponent(state.statsRange)}`),
      ]);
      state.overview = ov;
      state.accounts = ac.accounts || [];
      state.proxies = pr.proxies || [];
      state.requests = rq.requests || [];
      state.stats = st;
      state.logLastUpdatedAt = Date.now();
      state.logLastError = "";
      renderOverview();
      renderAccounts();
      renderRequests();
      renderStats();
      renderProxies();
      renderLogRefreshUI();
    } catch (e) {
      showToast(e.message, true);
    }
  }

  async function loadRequests({ silent = false } = {}) {
    if (state.logInFlight) return;
    state.logInFlight = true;
    try {
      const [ov, rq, st] = await Promise.all([
        api("/api/admin/overview"),
        api("/api/admin/requests"),
        api(`/api/admin/stats?range=${encodeURIComponent(state.statsRange)}`),
      ]);
      state.overview = ov;
      state.requests = rq.requests || [];
      state.stats = st;
      state.logLastUpdatedAt = Date.now();
      state.logLastError = "";
      renderOverview();
      renderRequests();
      renderStats();
      renderLogRefreshUI();
    } catch (e) {
      state.logLastError = e.message || "error";
      renderLogRefreshUI();
      if (!silent) showToast(e.message, true);
    } finally {
      state.logInFlight = false;
    }
  }

  async function loadAccess() {
    try {
      const [ks, pr, ov, md] = await Promise.all([
        api("/api/admin/keys"),
        api("/api/admin/proxies"),
        api("/api/admin/overview"),
        api("/api/admin/models?realm=cn"),
      ]);
      state.keys = ks.keys || [];
      state.proxies = pr.proxies || [];
      state.overview = ov;
      state.models = md.models || [];
      renderKeys();
      renderProxies();
      renderSettings();
      renderModels();
    } catch (e) {
      showToast(e.message, true);
    }
  }

  /* Rendering */
  function renderOverview() {
    const ov = state.overview || {};
    $("#sidebarVer").textContent = `CLI ${ov.cliVersion || "2.192.0"}`;
    $("#metricReady").textContent = `${ov.accountsReady ?? 0} / ${ov.accountsTotal ?? 0}`;
    $("#metricCredits").textContent = fmtNum(ov.totalCredits || 0);
    $("#metricRequests").textContent = fmtNum(ov.requestsToday || 0);
    const errEl = $("#metricReqErr");
    errEl.textContent = ov.errorsToday ? t("stat.requestsErr", { n: ov.errorsToday }) : t("stat.requestsHint");
    errEl.className = "stat-hint" + (ov.errorsToday ? " is-danger" : "");
    $("#metricRisk").textContent = fmtNum(ov.accountsRisk || 0);
    $("#navCountAccounts").textContent = String(ov.accountsTotal ?? 0);
    $("#navCountRequests").textContent = String(state.requests.length);
    const ma = $("#mobileCountAccounts");
    const mr = $("#mobileCountRequests");
    if (ma) ma.textContent = String(ov.accountsTotal ?? 0);
    if (mr) mr.textContent = String(state.requests.length);

    const holdCN = Number(ov.holdCN || 0);
    const holdIntl = Number(ov.holdIntl || 0);
    const holdEl = $("#holdNotice");
    if (holdCN > 0 || holdIntl > 0) {
      const parts = [];
      if (holdCN > 0) parts.push(`CN ${holdCN}s`);
      if (holdIntl > 0) parts.push(`Intl ${holdIntl}s`);
      $("#holdNoticeText").textContent = t("accounts.holdNotice", { parts: parts.join(" · ") });
      holdEl.hidden = false;
      $("#gatewayDot").className = "dot is-error";
      $("#gatewayStatusText").textContent = t("top.statusHold");
    } else {
      holdEl.hidden = true;
      $("#gatewayDot").className = "dot is-ready";
      $("#gatewayStatusText").textContent = t("top.statusLocked");
    }
  }

  function filteredAccounts() {
    const q = ($("#accountSearch").value || "").trim().toLowerCase();
    const status = $("#filterStatus").value;
    return state.accounts.filter((a) => {
      if (status && a.status !== status) return false;
      if (q) {
        const hay = `${a.nickname} ${a.uid} ${a.note || ""}`.toLowerCase();
        if (!hay.includes(q)) return false;
      }
      return true;
    });
  }

  function renderAccounts() {
    const rows = filteredAccounts();
    const tbody = $("#accountsTbody");
    const empty = $("#accountsEmpty");
    const wrap = $("#accountsTableWrap");
    const cleanupBtn = $("#btnCleanupAccounts");
    if (cleanupBtn) {
      const deadCount = state.accounts.filter((a) => a.status === "revoked" || a.status === "expired" || a.status === "banned").length;
      cleanupBtn.hidden = deadCount === 0;
      if (deadCount > 0) {
        cleanupBtn.textContent = t("accounts.cleanupBtn", { n: deadCount });
      }
    }
    if (rows.length === 0) {
      wrap.hidden = true;
      empty.hidden = false;
      empty.textContent = state.accounts.length === 0
        ? t("accounts.emptyNone")
        : t("accounts.emptyFiltered");
      return;
    }
    wrap.hidden = false;
    empty.hidden = true;
    tbody.innerHTML = rows.map((a) => {
      const remain = a.credits ? fmtNum(a.credits.remain) : "—";
      const sLabel = statusText(a.status);
      const proxyLabel = a.effectiveProxy || t("accounts.direct");
      const shortUID = a.uid.length > 14 ? `${a.uid.slice(0, 6)}…${a.uid.slice(-4)}` : a.uid;
      const displayName = a.nickname || shortUID;
      const nowSec = Math.floor(Date.now() / 1000);

      let statusSub = "";
      if (a.status === "banned" && a.bannedAt) {
        statusSub = `<div class="cell-sub is-danger" title="${esc(a.bannedReason || a.lastError || "")}">${esc(t("accounts.bannedPrefix"))} ${esc(fmtTime(a.bannedAt))}</div>`;
      } else if (a.status === "revoked" && a.revokedAt) {
        statusSub = `<div class="cell-sub is-danger" title="${esc(a.lastAuthError || "")}">${esc(t("accounts.revokedPrefix"))} ${esc(fmtTime(a.revokedAt))}</div>`;
      } else if (a.status === "revoked" && a.lastAuthError) {
        statusSub = `<div class="cell-sub is-danger" title="${esc(a.lastAuthError)}">${esc(a.lastAuthError)}</div>`;
      } else if (a.status === "empty" && a.balanceUntil > nowSec) {
        statusSub = `<div class="cell-sub">${esc(t("accounts.coolUntil", { time: fmtTime(a.balanceUntil) }))}</div>`;
      } else if (a.status === "cooling" && a.modelCooldowns) {
        const vals = Object.values(a.modelCooldowns).filter((ts) => ts > nowSec);
        if (vals.length) {
          statusSub = `<div class="cell-sub is-warning">${esc(t("accounts.coolUntil", { time: fmtTime(Math.max(...vals)) }))}</div>`;
        }
      } else if (a.status === "expired" && a.expiresAt) {
        statusSub = `<div class="cell-sub is-warning">${esc(t("accounts.expiredShort"))} · ${esc(fmtTime(a.expiresAt))}</div>`;
      }

      const importEpoch = a.lastImportedAt && a.lastImportedAt !== a.addedAt ? a.lastImportedAt : a.addedAt;
      const importPrefix = a.lastImportedAt && a.lastImportedAt !== a.addedAt ? t("accounts.reimportedPrefix") : t("accounts.importedPrefix");
      const line1 = importEpoch ? `${importPrefix} ${fmtTime(importEpoch)}` : "—";
      let line2HTML = "";
      if (a.lastError && a.lastErrorAt && a.lastErrorAt >= (a.lastSuccessAt || 0)) {
        line2HTML = `<div class="cell-sub is-danger" title="${esc(a.lastError)}">${esc(t("accounts.lastErrPrefix"))} ${esc(fmtRelPast(a.lastErrorAt))}</div>`;
      } else if (a.lastSuccessAt) {
        line2HTML = `<div class="cell-sub is-success">${esc(t("accounts.lastCallPrefix"))} ${esc(fmtRelPast(a.lastSuccessAt))}</div>`;
      } else if (a.expiresAt) {
        const cls = a.expiresAt <= nowSec ? " is-warning" : "";
        line2HTML = `<div class="cell-sub${cls}">${esc(t("accounts.expiresPrefix"))} ${esc(fmtRelFuture(a.expiresAt))}</div>`;
      }

      let creditsTip = "";
      let creditsSub = "";
      if (a.credits && a.credits.updatedAt) {
        creditsTip = t("accounts.creditsDetailTip", {
          used: fmtNum(a.credits.used || 0),
          size: fmtNum(a.credits.size || 0),
          time: fmtTime(a.credits.updatedAt),
        });
        creditsSub = `<div class="cell-sub" style="max-width:none">${esc(fmtTime(a.credits.updatedAt))}</div>`;
      }

      const toggleDisabled = a.banned || a.refreshRevoked;
      const toggleTitle = a.banned
        ? t("accounts.toggleBanned")
        : a.refreshRevoked
          ? t("accounts.toggleRevoked")
          : (a.enabled ? t("accounts.toggleOn") : t("accounts.toggleOff"));
      return `
        <tr class="is-clickable" data-uid="${esc(a.uid)}">
          <td>
            <button type="button" class="uid-cell" data-copy-uid="${esc(a.uid)}" title="${esc(t("accounts.copyUidTitle"))}">
              <span class="uid-name">${esc(displayName)}</span>
              <span class="uid-code">${esc(shortUID)}</span>
              ${ICONS.copy.replace("<svg", '<svg class="copy-inline-icon"')}
            </button>
            ${a.note ? `<div class="cell-sub" title="${esc(a.note)}">${esc(a.note)}</div>` : ""}
          </td>
          <td>
            <span class="status-cell"><span class="dot is-${esc(a.status)}"></span>${esc(sLabel)}</span>
            ${statusSub}
          </td>
          <td class="hide-xs mono" style="font-size:12px;white-space:nowrap">
            <div>${esc(line1)}</div>
            ${line2HTML}
          </td>
          <td class="hide-xs mono muted" style="font-size:12px;white-space:nowrap">${esc(a.realm.toUpperCase())} · ${esc(a.clientPlatform)}</td>
          <td class="hide-xs mono muted" style="font-size:12px;max-width:170px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap">${esc(proxyLabel)}</td>
          <td class="num" title="${esc(creditsTip)}">
            <div>${esc(remain)}</div>
            ${creditsSub}
          </td>
          <td style="text-align:center" data-stop-row>
            <button type="button" class="switch" role="switch" aria-checked="${a.enabled ? "true" : "false"}" aria-label="${esc(t("accounts.toggleAria", { name: displayName }))}" title="${esc(toggleTitle)}" data-toggle-uid="${esc(a.uid)}" ${toggleDisabled ? "disabled" : ""}>
              <span class="switch-thumb"></span>
            </button>
          </td>
        </tr>`;
    }).join("");
  }

  function renderRequests() {
    const mode = $("#filterReqStatus").value;
    const rows = state.requests.filter((r) => mode !== "err" || r.status >= 400 || r.error);
    $("#navCountRequests").textContent = String(state.requests.length);
    const mr = $("#mobileCountRequests");
    if (mr) mr.textContent = String(state.requests.length);

    const wrap = $("#requestsTableWrap");
    const empty = $("#requestsEmpty");
    const tbody = $("#requestsTbody");
    if (rows.length === 0) {
      wrap.hidden = true;
      empty.hidden = false;
      return;
    }
    wrap.hidden = false;
    empty.hidden = true;
    tbody.innerHTML = rows.map((r) => {
      const ok = r.status >= 200 && r.status < 300 && !r.error;
      const tokens = (r.promptTokens || 0) + (r.completionTokens || 0);
      const cached = r.cachedTokens || 0;
      let cacheCell = "—";
      if (cached > 0 && r.promptTokens > 0) {
        const denom = cached > r.promptTokens ? r.promptTokens + cached + (r.cacheCreationTokens || 0) : r.promptTokens + (r.cacheCreationTokens || 0);
        const pct = denom > 0 ? Math.min(100, Math.round((cached * 100) / denom)) : 0;
        cacheCell = `<span style="color:var(--zen-success)">${pct}%</span> <span class="muted" style="font-size:11px">(${esc(fmtNum(cached))})</span>`;
      }
      return `
        <tr>
          <td style="white-space:nowrap" class="muted">${esc(fmtTime(r.time))}</td>
          <td style="white-space:nowrap">${esc(r.model)}</td>
          <td class="hide-xs muted" style="white-space:nowrap">${esc(r.accountName || (r.uid ? r.uid.slice(0, 8) : "—"))}</td>
          <td style="white-space:nowrap">
            <span class="status-cell"><span class="dot ${ok ? "is-ok" : "is-error"}"></span>${esc(r.status)}</span>
            ${r.error ? `<div class="muted" style="font-size:11px;max-width:220px;overflow:hidden;text-overflow:ellipsis">${esc(r.error)}</div>` : ""}
          </td>
          <td class="num">${esc(r.latencyMs)}ms</td>
          <td class="num hide-xs">${cacheCell}</td>
          <td class="num hide-xs">${tokens ? esc(fmtNum(tokens)) : "—"}</td>
        </tr>`;
    }).join("");
  }

  function fmtCompact(v) {
    const n = Number(v || 0);
    if (!Number.isFinite(n)) return "0";
    if (n >= 1000000) return `${(n / 1000000).toFixed(2)}M`;
    if (n >= 10000) return `${(n / 1000).toFixed(1)}K`;
    return fmtNum(n);
  }

  function cacheRateCell(rate) {
    const r = Number(rate || 0);
    const w = Math.max(0, Math.min(100, r));
    return `<span class="cache-bar-cell"><span>${r.toFixed(1)}%</span><span class="cache-mini-track" aria-hidden="true"><span class="cache-mini-fill" style="width:${w}%"></span></span></span>`;
  }

  function renderStats() {
    $$("[data-stats-range]").forEach((b) => {
      b.classList.toggle("is-active", b.dataset.statsRange === state.statsRange);
    });
    const st = state.stats;
    if (!st) return;
    const sum = st.summary || {};

    const retainedEl = $("#statsRetainedHint");
    if (retainedEl) retainedEl.textContent = t("stats.retainedHint", { n: st.retainedLogs || 0 });

    $("#statsReqTotal").textContent = fmtNum(sum.requests || 0);
    $("#statsReqHint").textContent = t("stats.requestsHint", {
      rate: Number(sum.successRate || 0).toFixed(1),
      err: sum.errors || 0,
    });
    $("#statsTokensTotal").textContent = fmtCompact(sum.totalTokens || 0);
    $("#statsTokensHint").textContent = (sum.reasoningTokens || 0) > 0
      ? t("stats.tokensHintReasoning", {
          in: fmtCompact(sum.promptTokens || 0),
          out: fmtCompact(sum.completionTokens || 0),
          r: fmtCompact(sum.reasoningTokens || 0),
        })
      : t("stats.tokensHint", {
          in: fmtCompact(sum.promptTokens || 0),
          out: fmtCompact(sum.completionTokens || 0),
        });
    $("#statsCacheRate").textContent = `${Number(sum.cacheHitRate || 0).toFixed(1)}%`;
    $("#statsCacheHint").textContent = t("stats.cacheHint", {
      hit: fmtCompact(sum.cachedTokens || 0),
      create: fmtCompact(sum.cacheCreationTokens || 0),
    });
    $("#statsAvgLatency").textContent = `${fmtNum(sum.avgLatencyMs || 0)}ms`;
    $("#statsTtftHint").textContent = (sum.avgTtftMs || 0) > 0
      ? t("stats.ttftHint", { ms: fmtNum(sum.avgTtftMs) })
      : t("stats.ttftNone");

    const mBody = $("#statsModelsTbody");
    if (mBody) {
      const models = st.byModel || [];
      if (!models.length) {
        mBody.innerHTML = `<tr><td colspan="6" class="muted" style="text-align:center;padding:24px 0">${esc(t("stats.emptyData"))}</td></tr>`;
      } else {
        mBody.innerHTML = models.map((m) => `
          <tr>
            <td style="white-space:nowrap">${esc(m.model)}</td>
            <td class="num">${esc(fmtNum(m.requests))}</td>
            <td class="num hide-xs">${Number(m.successRate || 0).toFixed(1)}%</td>
            <td class="num">${esc(fmtCompact(m.totalTokens))}</td>
            <td class="num">${cacheRateCell(m.cacheHitRate)}</td>
            <td class="num hide-xs">${esc(fmtNum(m.avgLatencyMs))}ms${m.avgTtftMs ? ` <span class="muted">/ ${esc(fmtNum(m.avgTtftMs))}ms</span>` : ""}</td>
          </tr>`).join("");
      }
    }

    const aBody = $("#statsAccountsTbody");
    if (aBody) {
      const accounts = st.byAccount || [];
      if (!accounts.length) {
        aBody.innerHTML = `<tr><td colspan="6" class="muted" style="text-align:center;padding:24px 0">${esc(t("stats.emptyData"))}</td></tr>`;
      } else {
        aBody.innerHTML = accounts.map((a) => `
          <tr>
            <td style="white-space:nowrap">${esc(a.name)}</td>
            <td class="num">${esc(fmtNum(a.requests))}</td>
            <td class="num hide-xs">${Number(a.successRate || 0).toFixed(1)}%</td>
            <td class="num">${esc(fmtCompact(a.totalTokens))}</td>
            <td class="num">${cacheRateCell(a.cacheHitRate)}</td>
            <td class="num hide-xs">${esc(fmtNum(a.avgLatencyMs))}ms</td>
          </tr>`).join("");
      }
    }

    const chart = $("#statsTrendChart");
    if (chart) {
      const hourly = st.hourly || [];
      const maxReqs = Math.max(1, ...hourly.map((h) => h.requests || 0));
      chart.innerHTML = hourly.map((h, i) => {
        const reqH = h.requests > 0 ? Math.max(4, Math.round((h.requests / maxReqs) * 100)) : 0;
        const cacheH = h.cacheHitRate > 0 ? Math.max(4, Math.round(h.cacheHitRate)) : 0;
        const showLabel = i % 4 === 0 || i === hourly.length - 1;
        const tip = t("stats.trendTip", {
          label: h.label,
          reqs: h.requests || 0,
          errs: h.errors || 0,
          rate: Number(h.cacheHitRate || 0).toFixed(1),
        });
        return `
          <div class="trend-col" title="${esc(tip)}">
            <div class="trend-bars">
              <div class="trend-bar is-req" style="height:${reqH}%"></div>
              <div class="trend-bar is-cache" style="height:${cacheH}%"></div>
            </div>
            <span class="trend-label">${showLabel ? esc(h.label.slice(0, 2)) : ""}</span>
          </div>`;
      }).join("");
    }
  }

  function renderKeys() {
    const list = $("#keysList");
    const tag = $("#keysCountTag");
    if (tag) tag.textContent = String(state.keys.length);
    if (!state.keys.length) {
      list.innerHTML = `<div class="empty-state">${esc(t("keys.empty"))}</div>`;
      return;
    }
    list.innerHTML = state.keys.map((k) => `
      <div class="row-item">
        <div class="row-item-main">
          <span class="row-item-title">${esc(k.name)} ${k.realm ? `<span class="muted mono" style="font-size:12px">(${esc(k.realm)})</span>` : ""}</span>
          <span class="row-item-sub">${esc(k.key)}</span>
        </div>
        <div style="display:flex;align-items:center;gap:8px;flex-shrink:0">
          <button type="button" class="btn btn-sm btn-ghost" data-copy-key="${esc(k.key)}" aria-label="${esc(t("keys.copyAria"))}">${ICONS.copy}</button>
          <button type="button" class="switch" role="switch" aria-checked="${k.enabled ? "true" : "false"}" aria-label="${esc(t("keys.toggleAria"))}" data-toggle-key="${esc(k.id)}"><span class="switch-thumb"></span></button>
          <button type="button" class="btn btn-sm btn-ghost" data-del-key="${esc(k.id)}">${esc(t("common.delete"))}</button>
        </div>
      </div>`).join("");
  }

  function renderProxies() {
    const tabCount = $("#tabCountProxies");
    if (tabCount) tabCount.textContent = String(state.proxies.length);
    const list = $("#proxiesList");
    if (list) {
      if (!state.proxies.length) {
        list.innerHTML = `<div class="empty-state">${esc(t("proxies.empty"))}</div>`;
      } else {
        list.innerHTML = state.proxies.map((p) => {
          const probe = state.proxyProbes[p.id];
          const probeHTML = probe
            ? `<span class="proxy-probe-tag ${probe.ok ? "" : "is-error"}">${esc(probe.text)}</span>`
            : "";
          return `
          <div class="row-item">
            <div class="row-item-main">
              <span class="row-item-title">${esc(p.name)}</span>
              <span class="row-item-sub">${esc(p.url)}</span>
              ${probeHTML}
            </div>
            <div style="display:flex;align-items:center;gap:6px;flex-shrink:0">
              <button type="button" class="btn btn-sm" data-test-proxy="${esc(p.id)}">${esc(t("common.test"))}</button>
              <button type="button" class="btn btn-sm btn-ghost" data-edit-proxy="${esc(p.id)}">${esc(t("common.edit"))}</button>
              <button type="button" class="switch" role="switch" aria-checked="${p.enabled ? "true" : "false"}" aria-label="${esc(t("proxies.toggleAria", { name: p.name }))}" title="${esc(p.enabled ? t("accounts.toggleOn") : t("accounts.toggleOff"))}" data-toggle-proxy="${esc(p.id)}"><span class="switch-thumb"></span></button>
              <button type="button" class="btn btn-sm btn-ghost" data-del-proxy="${esc(p.id)}">${esc(t("common.delete"))}</button>
            </div>
          </div>`;
        }).join("");
      }
    }
    const sel = $("#drawerProxySlot");
    if (sel) {
      const cur = sel.value;
      sel.innerHTML = `<option value="">${esc(t("drawer.proxySlotDirect"))}</option>` +
        state.proxies.map((p) => `<option value="${esc(p.id)}">${esc(p.name)}</option>`).join("");
      sel.value = cur;
    }
  }

  function fmtCtx(n) {
    const v = Number(n || 0);
    if (!v) return "—";
    if (v >= 1000000) return `${v / 1000000}M`;
    if (v >= 1000) return `${Math.round(v / 1000)}K`;
    return String(v);
  }

  function isFreeModel(m) {
    const cr = (m.credits || "").trim();
    return cr === "x0.00" || cr === "0" || cr === "x0";
  }

  function renderModels() {
    const tbody = $("#modelsTbody");
    const countEl = $("#modelsCount");
    const tabCount = $("#tabCountModels");
    if (!tbody) return;
    const allCN = state.models.filter((m) => m.realm === "cn");
    if (tabCount) tabCount.textContent = String(allCN.length);

    const q = ($("#modelSearch")?.value || "").trim().toLowerCase();
    const freeOnly = Boolean($("#modelFreeOnly")?.checked);
    const rows = allCN.filter((m) => {
      if (freeOnly && !isFreeModel(m)) return false;
      if (q) {
        const hay = `${m.id} ${m.name || ""}`.toLowerCase();
        if (!hay.includes(q)) return false;
      }
      return true;
    });

    if (countEl) countEl.textContent = q || freeOnly ? `${rows.length} / ${allCN.length}` : `${allCN.length}`;
    if (!rows.length) {
      const msg = allCN.length === 0 ? t("models.empty") : t("models.emptyFiltered");
      tbody.innerHTML = `<tr><td colspan="5" class="muted" style="text-align:center;padding:18px 0">${esc(msg)}</td></tr>`;
      return;
    }
    tbody.innerHTML = rows.map((m) => {
      const caps = [];
      if (m.reasoning) caps.push(t("models.capReasoning"));
      if (m.vision) caps.push(t("models.capVision"));
      const cr = (m.credits || "").trim();
      const free = isFreeModel(m);
      const crHTML = cr
        ? (free
            ? `<span style="color:var(--zen-success);font-weight:500">${esc(cr)} ${esc(t("models.freeBadge"))}</span>`
            : `<span class="muted">${esc(cr)}</span>`)
        : '<span class="muted">—</span>';
      return `
        <tr>
          <td>
            <button type="button" class="uid-cell" data-copy-model="${esc(m.id)}" title="${esc(t("models.copyTitle"))}">
              <span class="mono" style="font-size:12px;font-weight:500">${esc(m.id)}</span>
              ${ICONS.copy.replace("<svg", '<svg class="copy-inline-icon"')}
            </button>
          </td>
          <td class="hide-xs muted">${esc(m.name || "—")}</td>
          <td class="mono" style="font-size:12px;white-space:nowrap">${crHTML}</td>
          <td class="num mono muted" style="font-size:12px">${esc(fmtCtx(m.context_length))}</td>
          <td class="hide-xs muted" style="font-size:12px;white-space:nowrap">${caps.length ? esc(caps.join(" · ")) : "—"}</td>
        </tr>`;
    }).join("");
  }

  function renderDeviceTokenStatus(st) {
    const el = $("#deviceTokenStatusLine");
    if (!el) return;
    if (!st || !st.configured) {
      el.textContent = t("policy.deviceTokenUnconfigured");
      return;
    }
    if (st.loaded) {
      el.textContent = t("policy.deviceTokenLoaded")
        .replace("{masked}", st.masked || "***")
        .replace("{len}", String(st.length || 0))
        .replace("{ttl}", String(st.ttlSeconds || 60));
      return;
    }
    el.textContent = t("policy.deviceTokenError").replace("{err}", st.error || "—");
  }

  function renderSettings() {
    const ov = state.overview || {};
    $("#setScheduleMode").value = ov.scheduleMode || "round_robin";
    $("#setSwitchCool").value = ov.switchCooldownSeconds ?? 60;
    $("#setConc").value = ov.maxConcurrentPerAccount || 1;
    $("#setHold").value = ov.restrictionHoldSeconds ?? 300;
    const dtFile = $("#setDeviceTokenFile");
    if (dtFile) dtFile.value = ov.deviceTokenFile || "";
    const dtIntl = $("#setDeviceTokenIntl");
    if (dtIntl) dtIntl.checked = !!ov.deviceTokenIntl;
    renderDeviceTokenStatus(ov.deviceTokenStatus);
    renderLogRefreshUI();
  }

  /* Inspector Drawer */
  function openInspector(uid) {
    const acc = state.accounts.find((a) => a.uid === uid);
    if (!acc) return;
    state.selectedUID = uid;
    $("#drawerTitle").textContent = acc.nickname || acc.uid;
    $("#drawerSub").textContent = `${acc.uid} · ${acc.realm.toUpperCase()} · ${statusText(acc.status)}`;
    $("#drawerTuringLabel").textContent = turingText(acc.turingMode);
    renderProxies();
    $("#drawerProxySlot").value = acc.proxySlot || "";
    $("#drawerProxyUrl").value = acc.proxyUrl || "";
    $("#drawerNote").value = acc.note || "";
    $("#btnUnbanAccount").hidden = !acc.banned;
    const probe = $("#probeResult");
    probe.hidden = true;

    const alertEl = $("#drawerAlert");
    if (alertEl) {
      if (acc.banned) {
        alertEl.className = "drawer-alert";
        alertEl.innerHTML = `<div class="drawer-alert-title"><span>${esc(t("drawer.alertBanned"))}</span><span class="drawer-alert-time">${esc(acc.bannedAt ? fmtTimeWithRel(acc.bannedAt, "past") : "")}</span></div><div>${esc(acc.bannedReason || acc.lastError || "—")}</div>`;
        alertEl.hidden = false;
      } else if (acc.refreshRevoked) {
        alertEl.className = "drawer-alert";
        alertEl.innerHTML = `<div class="drawer-alert-title"><span>${esc(t("drawer.alertRevoked"))}</span><span class="drawer-alert-time">${esc(acc.revokedAt ? fmtTimeWithRel(acc.revokedAt, "past") : "")}</span></div><div>${esc(acc.lastAuthError || acc.lastError || "—")}</div>`;
        alertEl.hidden = false;
      } else if (acc.lastError) {
        alertEl.className = "drawer-alert is-warning";
        alertEl.innerHTML = `<div class="drawer-alert-title"><span>${esc(t("drawer.alertError"))}</span><span class="drawer-alert-time">${esc(acc.lastErrorAt ? fmtTimeWithRel(acc.lastErrorAt, "past") : "")}</span></div><div>${esc(acc.lastError)}</div>`;
        alertEl.hidden = false;
      } else {
        alertEl.hidden = true;
      }
    }

    const kvRow = (label, value, cls = "") => `<dt>${esc(label)}</dt><dd${cls ? ` class="${cls}"` : ""}>${esc(value)}</dd>`;
    const statusPill = $("#drawerStatusPill");
    if (statusPill) statusPill.textContent = statusText(acc.status);

    const nowSec = Math.floor(Date.now() / 1000);
    const lcRows = [];
    lcRows.push(kvRow(t("drawer.kvAddedAt"), fmtTimeWithRel(acc.addedAt, "past")));
    if (acc.lastImportedAt && acc.lastImportedAt !== acc.addedAt) {
      lcRows.push(kvRow(t("drawer.kvLastImportedAt"), fmtTimeWithRel(acc.lastImportedAt, "past")));
    }
    lcRows.push(kvRow(t("drawer.kvUpdatedAt"), fmtTimeWithRel(acc.updatedAt, "past")));
    if (acc.expiresAt) {
      const expCls = acc.expiresAt <= nowSec ? "is-warning" : "";
      lcRows.push(kvRow(t("drawer.kvExpiresAt"), fmtTimeWithRel(acc.expiresAt, "future"), expCls));
    } else {
      lcRows.push(kvRow(t("drawer.kvExpiresAt"), "—"));
    }
    if (acc.lastRefreshedAt) {
      lcRows.push(kvRow(t("drawer.kvLastRefreshedAt"), fmtTimeWithRel(acc.lastRefreshedAt, "past")));
    }
    if (acc.revokedAt) {
      lcRows.push(kvRow(t("drawer.kvRevokedAt"), fmtTimeWithRel(acc.revokedAt, "past"), "is-danger"));
    }
    if (acc.bannedAt) {
      lcRows.push(kvRow(t("drawer.kvBannedAt"), fmtTimeWithRel(acc.bannedAt, "past"), "is-danger"));
    }
    if (acc.lastSuccessAt) {
      lcRows.push(kvRow(t("drawer.kvLastSuccessAt"), fmtTimeWithRel(acc.lastSuccessAt, "past"), "is-success"));
    }
    if (acc.lastErrorAt) {
      lcRows.push(kvRow(t("drawer.kvLastErrorAt"), fmtTimeWithRel(acc.lastErrorAt, "past"), "is-warning"));
    }
    if (acc.credits) {
      const tier = acc.credits.isPaidUser ? t("drawer.kvPaid") : t("drawer.kvFree");
      lcRows.push(kvRow(t("drawer.kvCredits"), `${fmtNum(acc.credits.remain)} / ${fmtNum(acc.credits.size)} (used ${fmtNum(acc.credits.used)}) · ${tier}`));
      if (acc.credits.updatedAt) {
        lcRows.push(kvRow(t("drawer.kvCreditsAt"), fmtTimeWithRel(acc.credits.updatedAt, "past")));
      }
    }
    if (acc.balanceUntil && acc.balanceUntil > nowSec) {
      lcRows.push(kvRow(t("drawer.kvBalanceUntil"), fmtTimeWithRel(acc.balanceUntil, "future"), "is-warning"));
    }
    const cdEntries = Object.entries(acc.modelCooldowns || {}).filter(([, ts]) => ts > nowSec);
    if (cdEntries.length) {
      const cdText = cdEntries.map(([m, ts]) => `${m} (${fmtRelFuture(ts)})`).join(", ");
      lcRows.push(kvRow(t("drawer.kvCooldowns"), cdText, "is-warning"));
    }
    lcRows.push(kvRow(t("drawer.kvInflight"), String(acc.inflight || 0)));
    const lcEl = $("#drawerLifecycle");
    if (lcEl) lcEl.innerHTML = lcRows.join("");

    const refreshSrcEl = $("#drawerRefreshSrc");
    if (refreshSrcEl) refreshSrcEl.textContent = acc.authRefreshSource || "plugin";
    const pfRows = [];
    pfRows.push(kvRow(t("drawer.kvHasRefresh"), acc.hasRefreshToken ? t("drawer.kvYes") : t("drawer.kvNo"), acc.hasRefreshToken ? "is-success" : "is-warning"));
    pfRows.push(kvRow(t("drawer.kvHasDevice"), acc.hasDeviceToken ? `${t("drawer.kvYes")} · ${turingText(acc.turingMode)}` : `${t("drawer.kvNo")} · ${turingText(acc.turingMode)}`));
    pfRows.push(kvRow(t("drawer.kvClient"), `${acc.clientProduct || "—"} ${acc.clientVersion || ""}`.trim()));
    pfRows.push(kvRow(t("drawer.kvPlatform"), `${acc.clientPlatform || "—"} / ${acc.os || "—"} / ${acc.arch || "—"}`));
    if (acc.deviceId || acc.deviceName) {
      pfRows.push(kvRow(t("drawer.kvDevice"), [acc.deviceName, acc.deviceId].filter(Boolean).join(" · ")));
    }
    if (acc.enterpriseId) {
      pfRows.push(kvRow(t("drawer.kvEnterprise"), acc.enterpriseId));
    }
    if (acc.protocolRev) {
      pfRows.push(kvRow(t("drawer.kvProtocolRev"), acc.protocolRev));
    }
    const pfEl = $("#drawerProfile");
    if (pfEl) pfEl.innerHTML = pfRows.join("");

    const entries = Object.entries(acc.previewHeaders || {}).sort(([a], [b]) => a.localeCompare(b));
    $("#drawerHeaders").innerHTML = entries.map(([k, v]) => `<dt>${esc(k)}</dt><dd>${esc(v)}</dd>`).join("");

    const bd = $("#drawerBackdrop");
    const dr = $("#inspectorDrawer");
    bd.hidden = false;
    dr.hidden = false;
    requestAnimationFrame(() => {
      bd.classList.add("is-open");
      dr.classList.add("is-open");
    });
  }

  function closeInspector() {
    const bd = $("#drawerBackdrop");
    const dr = $("#inspectorDrawer");
    bd.classList.remove("is-open");
    dr.classList.remove("is-open");
    setTimeout(() => {
      bd.hidden = true;
      dr.hidden = true;
      state.selectedUID = null;
    }, 210);
  }

  /* Modals */
  function openModal(id) {
    const el = $(id);
    el.classList.remove("is-closing");
    el.hidden = false;
    requestAnimationFrame(() => el.classList.add("is-open"));
  }

  function closeModal(id) {
    const el = $(id);
    el.classList.add("is-closing");
    el.classList.remove("is-open");
    setTimeout(() => {
      el.hidden = true;
      el.classList.remove("is-closing");
    }, 170);
  }

  function confirmDialog(title, message) {
    return new Promise((resolve) => {
      state.confirmResolve = resolve;
      $("#confirmTitle").textContent = title || t("common.confirmTitle");
      $("#confirmMessage").textContent = message;
      openModal("#confirmModal");
    });
  }

  function finishConfirm(ok) {
    closeModal("#confirmModal");
    const fn = state.confirmResolve;
    state.confirmResolve = null;
    if (fn) fn(ok);
  }

  /* Wire Events */
  function bindEvents() {
    $("#loginForm").addEventListener("submit", async (e) => {
      e.preventDefault();
      const errEl = $("#loginError");
      errEl.hidden = true;
      const pw = $("#loginPassword").value;
      try {
        await api("/api/admin/login", { method: "POST", body: JSON.stringify({ password: pw }) });
        $("#loginPassword").value = "";
        showApp();
        await refreshAll();
        setView((location.hash || "").replace("#", "") || localStorage.getItem("ccp_view") || "accounts");
      } catch (err) {
        errEl.textContent = err.message;
        errEl.hidden = false;
        shake($("#loginCard"));
      }
    });

    $("#loginLangBtn")?.addEventListener("click", toggleLang);
    $("#langToggleBtn")?.addEventListener("click", toggleLang);

    $$("[data-set-lang]").forEach((btn) => {
      btn.addEventListener("click", () => applyLang(btn.dataset.setLang));
    });
    $$("[data-set-theme]").forEach((btn) => {
      btn.addEventListener("click", () => applyTheme(btn.dataset.setTheme));
    });

    $("#logoutBtn").addEventListener("click", async () => {
      stopLogAutoRefresh();
      await api("/api/admin/logout", { method: "POST" }).catch(() => {});
      showLogin();
    });
    $("#mobileLogoutBtn")?.addEventListener("click", async () => {
      stopLogAutoRefresh();
      await api("/api/admin/logout", { method: "POST" }).catch(() => {});
      showLogin();
    });

    $("#themeToggleBtn").addEventListener("click", toggleTheme);
    $("#dockMobileFab")?.addEventListener("click", () => {
      const menu = $("#dockMobileMenu");
      if (!menu) return;
      setMobileMenu(menu.hidden || !menu.classList.contains("is-open"));
    });
    window.addEventListener("resize", updateDockIndicator);

    document.addEventListener("visibilitychange", () => {
      if (!$("#appShell").hidden) {
        if (!document.hidden) {
          loadOverviewAndAccounts();
        }
        syncOverviewAutoRefresh();
      }
      if (state.view === "requests" && !$("#appShell").hidden) {
        if (!document.hidden && state.logRefreshSec > 0) {
          loadRequests({ silent: true });
        }
        syncLogAutoRefresh();
      }
    });

    $$(".dock-item[data-view], .dock-menu-item[data-view]").forEach((b) =>
      b.addEventListener("click", () => setView(b.dataset.view))
    );

    $$(".config-tab[data-config-tab]").forEach((b) =>
      b.addEventListener("click", () => setAccessTab(b.dataset.configTab))
    );
    $$(".req-tab").forEach((b) =>
      b.addEventListener("click", () => setReqTab(b.dataset.reqTab))
    );
    $$("[data-stats-range]").forEach((b) =>
      b.addEventListener("click", () => {
        state.statsRange = b.dataset.statsRange;
        localStorage.setItem("ccp_stats_range", state.statsRange);
        renderStats();
        loadRequests({ silent: true });
      })
    );

    $("#accountSearch").addEventListener("input", renderAccounts);
    $("#filterStatus").addEventListener("change", renderAccounts);
    $("#filterReqStatus").addEventListener("change", renderRequests);
    $("#modelSearch")?.addEventListener("input", renderModels);
    $("#modelFreeOnly")?.addEventListener("change", renderModels);
    $("#modelsTbody")?.addEventListener("click", (e) => {
      const btn = e.target.closest("[data-copy-model]");
      if (btn) copyText(btn.dataset.copyModel, btn);
    });
    $("#filterToggleBtn").addEventListener("click", () => $("#secondaryFilters").classList.toggle("is-open"));

    $("#btnCleanupAccounts")?.addEventListener("click", async () => {
      const revoked = state.accounts.filter((a) => a.status === "revoked").length;
      const expired = state.accounts.filter((a) => a.status === "expired").length;
      const banned = state.accounts.filter((a) => a.status === "banned").length;
      const total = revoked + expired + banned;
      if (total === 0) {
        showToast(t("accounts.cleanupNone"));
        return;
      }
      const ok = await confirmDialog(
        t("accounts.cleanupConfirmTitle"),
        t("accounts.cleanupConfirmBody", { revoked, expired, banned, total })
      );
      if (!ok) return;
      try {
        const res = await api("/api/admin/accounts/cleanup", {
          method: "POST",
          body: JSON.stringify({ statuses: ["revoked", "expired", "banned"] }),
        });
        state.accounts = res.accounts || [];
        renderAccounts();
        await refreshAll();
        showToast(t("accounts.cleanupDone", { n: res.deleted || 0 }), false, true);
      } catch (err) {
        showToast(err.message, true);
      }
    });

    $("#btnRefreshList").addEventListener("click", async () => {
      const btn = $("#btnRefreshList");
      btn.classList.add("is-spinning");
      btn.disabled = true;
      await refreshAll();
      setTimeout(() => {
        btn.classList.remove("is-spinning");
        btn.disabled = false;
      }, 280);
    });

    /* Requests Auto-Refresh Controls */
    $("#btnToggleAutoRefresh")?.addEventListener("click", () => {
      if (state.logRefreshSec > 0) {
        setLogRefreshSec(0);
      } else {
        setLogRefreshSec(state.logLastNonZeroSec || 5);
        loadRequests({ silent: true });
      }
    });
    $("#reqRefreshInterval")?.addEventListener("change", (e) => {
      setLogRefreshSec(Number(e.target.value));
      if (state.logRefreshSec > 0) loadRequests({ silent: true });
    });
    $("#prefLogRefresh")?.addEventListener("change", (e) => {
      setLogRefreshSec(Number(e.target.value));
    });
    $("#btnRefreshLogs")?.addEventListener("click", async () => {
      const btn = $("#btnRefreshLogs");
      btn.classList.add("is-spinning");
      btn.disabled = true;
      await loadRequests({ silent: false });
      setTimeout(() => {
        btn.classList.remove("is-spinning");
        btn.disabled = false;
      }, 280);
    });

    $("#btnClearHold").addEventListener("click", async () => {
      await api("/api/admin/hold/clear", { method: "POST", body: "{}" });
      showToast(t("accounts.holdCleared"), false, true);
      refreshAll();
    });

    $("#accountsTbody").addEventListener("click", async (e) => {
      const copyBtn = e.target.closest("[data-copy-uid]");
      if (copyBtn) {
        e.stopPropagation();
        copyText(copyBtn.dataset.copyUid, copyBtn);
        return;
      }
      const sw = e.target.closest("[data-toggle-uid]");
      if (sw) {
        e.stopPropagation();
        const uid = sw.dataset.toggleUid;
        const next = sw.getAttribute("aria-checked") !== "true";
        try {
          const res = await api(`/api/admin/accounts/${encodeURIComponent(uid)}`, {
            method: "PATCH",
            body: JSON.stringify({ enabled: next }),
          });
          state.accounts = res.accounts || [];
          renderAccounts();
          refreshAll();
        } catch (err) {
          showToast(err.message, true);
        }
        return;
      }
      const tr = e.target.closest("tr[data-uid]");
      if (tr) openInspector(tr.dataset.uid);
    });

    /* Drawer */
    $("#drawerCloseBtn").addEventListener("click", closeInspector);
    $("#drawerBackdrop").addEventListener("click", closeInspector);

    $("#btnSaveAccountMeta").addEventListener("click", async () => {
      if (!state.selectedUID) return;
      try {
        const res = await api(`/api/admin/accounts/${encodeURIComponent(state.selectedUID)}`, {
          method: "PATCH",
          body: JSON.stringify({
            proxySlot: $("#drawerProxySlot").value,
            proxyUrl: $("#drawerProxyUrl").value.trim(),
            note: $("#drawerNote").value,
          }),
        });
        state.accounts = res.accounts || [];
        renderAccounts();
        openInspector(state.selectedUID);
        showToast(t("drawer.saved"), false, true);
      } catch (err) {
        showToast(err.message, true);
      }
    });

    $("#btnRefreshToken").addEventListener("click", async () => {
      if (!state.selectedUID) return;
      const btn = $("#btnRefreshToken");
      btn.disabled = true;
      try {
        const res = await api(`/api/admin/accounts/${encodeURIComponent(state.selectedUID)}/refresh`, { method: "POST" });
        state.accounts = res.accounts || [];
        renderAccounts();
        openInspector(state.selectedUID);
        showToast(t("drawer.tokenRefreshed"), false, true);
      } catch (err) {
        showToast(err.message, true);
      } finally {
        btn.disabled = false;
      }
    });

    $("#btnFetchCredits").addEventListener("click", async () => {
      if (!state.selectedUID) return;
      const confirmed = window.confirm(t("drawer.creditsConfirm"));
      if (!confirmed) return;
      const btn = $("#btnFetchCredits");
      btn.disabled = true;
      try {
        const res = await api(`/api/admin/accounts/${encodeURIComponent(state.selectedUID)}/credits`, {
          method: "POST",
          body: JSON.stringify({ confirmNonCLI: true }),
        });
        state.accounts = res.accounts || [];
        renderAccounts();
        openInspector(state.selectedUID);
        showToast(t("drawer.creditsResult", { n: fmtNum(res.credits?.remain || 0) }), false, true);
      } catch (err) {
        showToast(err.message, true);
      } finally {
        btn.disabled = false;
      }
    });

    $("#btnProbeAccount").addEventListener("click", async () => {
      if (!state.selectedUID) return;
      const btn = $("#btnProbeAccount");
      const box = $("#probeResult");
      btn.disabled = true;
      box.hidden = true;
      try {
        const res = await api(`/api/admin/accounts/${encodeURIComponent(state.selectedUID)}/test`, { method: "POST" });
        box.className = "probe-result";
        box.textContent = t("drawer.probeOk", { model: res.model, ms: res.latencyMs, reply: res.reply || "(empty)" });
        box.hidden = false;
        showToast(t("drawer.probeToast"), false, true);
      } catch (err) {
        const boxText = t("drawer.probeFail", { msg: err.message });
        try {
          const ac = await api("/api/admin/accounts");
          state.accounts = ac.accounts || [];
          renderAccounts();
          if (state.selectedUID) openInspector(state.selectedUID);
        } catch (_) {}
        box.className = "probe-result is-error";
        box.textContent = boxText;
        box.hidden = false;
        shake(box);
      } finally {
        btn.disabled = false;
      }
    });

    $("#btnUnbanAccount").addEventListener("click", async () => {
      if (!state.selectedUID) return;
      const ok = await confirmDialog(t("drawer.unbanTitle"), t("drawer.unbanConfirm"));
      if (!ok) return;
      try {
        const res = await api(`/api/admin/accounts/${encodeURIComponent(state.selectedUID)}`, {
          method: "PATCH",
          body: JSON.stringify({ unban: true }),
        });
        state.accounts = res.accounts || [];
        renderAccounts();
        openInspector(state.selectedUID);
        showToast(t("drawer.unbanned"), false, true);
      } catch (err) {
        showToast(err.message, true);
      }
    });

    $("#btnDeleteAccount").addEventListener("click", async () => {
      if (!state.selectedUID) return;
      const ok = await confirmDialog(t("drawer.deleteTitle"), t("drawer.deleteConfirm", { uid: state.selectedUID }));
      if (!ok) return;
      try {
        const res = await api(`/api/admin/accounts/${encodeURIComponent(state.selectedUID)}`, { method: "DELETE" });
        state.accounts = res.accounts || [];
        closeInspector();
        renderAccounts();
        refreshAll();
        showToast(t("drawer.deleted"), false, true);
      } catch (err) {
        showToast(err.message, true);
      }
    });

    /* Import Modal */
    $("#btnOpenImport").addEventListener("click", () => {
      $("#importError").hidden = true;
      openModal("#importModal");
      setTimeout(() => $("#importTextarea").focus(), 80);
    });
    $("#importCancelBtn").addEventListener("click", () => closeModal("#importModal"));
    $("#importDropZone").addEventListener("click", () => $("#importFileInput").click());
    $("#importFileInput").addEventListener("change", async (e) => {
      const f = e.target.files?.[0];
      if (!f) return;
      $("#importTextarea").value = await f.text();
    });
    $("#importDropZone").addEventListener("dragover", (e) => {
      e.preventDefault();
      $("#importDropZone").classList.add("is-drag");
    });
    $("#importDropZone").addEventListener("dragleave", () => $("#importDropZone").classList.remove("is-drag"));
    $("#importDropZone").addEventListener("drop", async (e) => {
      e.preventDefault();
      $("#importDropZone").classList.remove("is-drag");
      const f = e.dataTransfer?.files?.[0];
      if (f) $("#importTextarea").value = await f.text();
    });
    $("#importSubmitBtn").addEventListener("click", async () => {
      const errEl = $("#importError");
      errEl.hidden = true;
      const raw = $("#importTextarea").value.trim();
      if (!raw) {
        errEl.textContent = t("import.emptyErr");
        errEl.hidden = false;
        shake($("#importModal .modal-card"));
        return;
      }
      try {
        const res = await api("/api/admin/accounts/import", { method: "POST", body: raw });
        state.accounts = res.accounts || [];
        $("#importTextarea").value = "";
        closeModal("#importModal");
        renderAccounts();
        refreshAll();
        showToast(t("import.done", { added: res.added, updated: res.updated }), false, true);
      } catch (err) {
        errEl.textContent = err.message;
        errEl.hidden = false;
        shake($("#importModal .modal-card"));
      }
    });

    /* Confirm Modal */
    $("#confirmCancelBtn").addEventListener("click", () => finishConfirm(false));
    $("#confirmOkBtn").addEventListener("click", () => finishConfirm(true));

    /* Logs */
    $("#btnClearLogs").addEventListener("click", async () => {
      const ok = await confirmDialog(t("requests.clearTitle"), t("requests.clearConfirm"));
      if (!ok) return;
      await api("/api/admin/requests", { method: "DELETE" });
      state.requests = [];
      state.logLastUpdatedAt = Date.now();
      renderRequests();
      renderLogRefreshUI();
      refreshAll();
    });

    /* Access / Keys / Proxies / Settings */
    $$("[data-copy-target]").forEach((btn) => {
      btn.addEventListener("click", () => {
        const target = document.getElementById(btn.dataset.copyTarget);
        if (target) copyText(target.textContent, btn);
      });
    });

    $("#keyForm").addEventListener("submit", async (e) => {
      e.preventDefault();
      try {
        const res = await api("/api/admin/keys", {
          method: "POST",
          body: JSON.stringify({ name: $("#newKeyName").value.trim(), realm: "cn" }),
        });
        $("#newKeyName").value = "";
        state.keys = res.keys || [];
        renderKeys();
        showToast(t("keys.created"), false, true);
      } catch (err) {
        showToast(err.message, true);
      }
    });

    $("#keysList").addEventListener("click", async (e) => {
      const copyBtn = e.target.closest("[data-copy-key]");
      if (copyBtn) return copyText(copyBtn.dataset.copyKey, copyBtn);
      const sw = e.target.closest("[data-toggle-key]");
      if (sw) {
        const next = sw.getAttribute("aria-checked") !== "true";
        const res = await api(`/api/admin/keys/${encodeURIComponent(sw.dataset.toggleKey)}`, {
          method: "PATCH",
          body: JSON.stringify({ enabled: next }),
        });
        state.keys = res.keys || [];
        renderKeys();
        return;
      }
      const del = e.target.closest("[data-del-key]");
      if (del) {
        const ok = await confirmDialog(t("keys.deleteTitle"), t("keys.deleteConfirm"));
        if (!ok) return;
        const res = await api(`/api/admin/keys/${encodeURIComponent(del.dataset.delKey)}`, { method: "DELETE" });
        state.keys = res.keys || [];
        renderKeys();
        showToast(t("keys.deleted"), false, true);
      }
    });

    $("#proxyForm").addEventListener("submit", async (e) => {
      e.preventDefault();
      try {
        const res = await api("/api/admin/proxies", {
          method: "POST",
          body: JSON.stringify({
            name: $("#newProxyName").value.trim(),
            url: $("#newProxyUrl").value.trim(),
            enabled: true,
          }),
        });
        $("#newProxyName").value = "";
        $("#newProxyUrl").value = "";
        state.proxies = res.proxies || [];
        renderProxies();
        showToast(t("proxies.added"), false, true);
      } catch (err) {
        showToast(err.message, true);
      }
    });

    $("#proxiesList").addEventListener("click", async (e) => {
      const testBtn = e.target.closest("[data-test-proxy]");
      if (testBtn) {
        const id = testBtn.dataset.testProxy;
        testBtn.disabled = true;
        testBtn.textContent = t("common.testing");
        try {
          const res = await api(`/api/admin/proxies/${encodeURIComponent(id)}/test`, { method: "POST" });
          state.proxyProbes[id] = { ok: true, text: t("proxies.probeOk", { ip: res.ip, ms: res.latencyMs }) };
          showToast(t("proxies.testOk", { ip: res.ip }), false, true);
        } catch (err) {
          state.proxyProbes[id] = { ok: false, text: t("proxies.probeErr", { msg: err.message }) };
          showToast(err.message, true);
        }
        renderProxies();
        return;
      }
      const editBtn = e.target.closest("[data-edit-proxy]");
      if (editBtn) {
        const slot = state.proxies.find((x) => x.id === editBtn.dataset.editProxy);
        if (!slot) return;
        state.editingProxyId = slot.id;
        $("#editProxyName").value = slot.name || "";
        $("#editProxyUrl").value = slot.url || "";
        $("#editProxyError").hidden = true;
        openModal("#editProxyModal");
        setTimeout(() => $("#editProxyName").focus(), 60);
        return;
      }
      const sw = e.target.closest("[data-toggle-proxy]");
      if (sw) {
        const slot = state.proxies.find((x) => x.id === sw.dataset.toggleProxy);
        if (!slot) return;
        const next = sw.getAttribute("aria-checked") !== "true";
        try {
          const res = await api("/api/admin/proxies", {
            method: "POST",
            body: JSON.stringify({ id: slot.id, name: slot.name, url: slot.url, enabled: next }),
          });
          state.proxies = res.proxies || [];
          renderProxies();
          showToast(next ? t("proxies.enabled") : t("proxies.disabled"), false, true);
        } catch (err) {
          showToast(err.message, true);
        }
        return;
      }
      const del = e.target.closest("[data-del-proxy]");
      if (!del) return;
      const ok = await confirmDialog(t("proxies.deleteTitle"), t("proxies.deleteConfirm"));
      if (!ok) return;
      const res = await api(`/api/admin/proxies/${encodeURIComponent(del.dataset.delProxy)}`, { method: "DELETE" });
      state.proxies = res.proxies || [];
      renderProxies();
      showToast(t("proxies.deleted"), false, true);
    });

    $("#editProxyCancelBtn").addEventListener("click", () => {
      state.editingProxyId = null;
      closeModal("#editProxyModal");
    });

    $("#editProxyForm").addEventListener("submit", async (e) => {
      e.preventDefault();
      const id = state.editingProxyId;
      const slot = state.proxies.find((x) => x.id === id);
      if (!slot) return;
      const errEl = $("#editProxyError");
      errEl.hidden = true;
      try {
        const res = await api("/api/admin/proxies", {
          method: "POST",
          body: JSON.stringify({
            id: slot.id,
            name: $("#editProxyName").value.trim(),
            url: $("#editProxyUrl").value.trim(),
            enabled: slot.enabled,
          }),
        });
        state.proxies = res.proxies || [];
        delete state.proxyProbes[slot.id];
        state.editingProxyId = null;
        closeModal("#editProxyModal");
        renderProxies();
        showToast(t("proxies.updated"), false, true);
      } catch (err) {
        errEl.textContent = err.message;
        errEl.hidden = false;
        shake($("#editProxyModal .modal-card"));
      }
    });

    $("#settingsForm").addEventListener("submit", async (e) => {
      e.preventDefault();
      const body = {
        defaultRealm: "cn",
        scheduleMode: $("#setScheduleMode").value || "round_robin",
        switchCooldownSeconds: Number($("#setSwitchCool").value || 0),
        maxConcurrentPerAccount: Number($("#setConc").value || 1),
        restrictionHoldSeconds: Number($("#setHold").value || 0),
        deviceTokenFile: ($("#setDeviceTokenFile")?.value || "").trim(),
        deviceTokenIntl: !!$("#setDeviceTokenIntl")?.checked,
      };
      const np = $("#setNewPassword").value.trim();
      if (np) body.newPanelPassword = np;
      try {
        const res = await api("/api/admin/settings", { method: "PATCH", body: JSON.stringify(body) });
        $("#setNewPassword").value = "";
        if (res && res.deviceTokenStatus) renderDeviceTokenStatus(res.deviceTokenStatus);
        showToast(t("policy.saved"), false, true);
        refreshAll();
      } catch (err) {
        showToast(err.message, true);
      }
    });

    $("#btnReloadDeviceToken")?.addEventListener("click", async () => {
      try {
        const res = await api("/api/admin/settings/device-token/reload", { method: "POST" });
        if (res && res.deviceTokenStatus) {
          if (state.overview) state.overview.deviceTokenStatus = res.deviceTokenStatus;
          renderDeviceTokenStatus(res.deviceTokenStatus);
        }
        showToast(t("policy.deviceTokenReloaded"), false, true);
      } catch (err) {
        showToast(err.message, true);
      }
    });

    document.addEventListener("keydown", (e) => {
      if (e.key === "Escape") {
        if (!$("#confirmModal").hidden) finishConfirm(false);
        else if (!$("#editProxyModal").hidden) { state.editingProxyId = null; closeModal("#editProxyModal"); }
        else if (!$("#importModal").hidden) closeModal("#importModal");
        else if (!$("#inspectorDrawer").hidden) closeInspector();
        else setMobileMenu(false);
      }
    });

    window.addEventListener("hashchange", () => {
      const v = (location.hash || "").replace("#", "");
      if (["accounts", "requests", "access"].includes(v) && v !== state.view) setView(v);
    });
  }

  async function init() {
    applyTheme(localStorage.getItem("ccp_theme") || "light");
    applyLang(state.lang);
    bindEvents();
    try {
      const me = await api("/api/admin/me");
      if (me.authenticated) {
        showApp();
        await refreshAll();
        setView((location.hash || "").replace("#", "") || localStorage.getItem("ccp_view") || "accounts");
      } else {
        showLogin();
      }
    } catch {
      showLogin();
    }
  }

  init();
})();
