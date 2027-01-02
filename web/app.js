(() => {
  const $ = (sel) => document.querySelector(sel);
  const $$ = (sel) => Array.from(document.querySelectorAll(sel));
  // Derive mount prefix dynamically so the UI works at "/" and subpaths like "/wbp/" or "/ccp/".
  const BASE_PATH = location.pathname.replace(/\/index\.html$/i, "").replace(/\/+$/, "");
  const apiUrl = (url) => (typeof url === "string" && url.startsWith("/") ? BASE_PATH + url : url);
  const getPref = (key) => {
    const val = localStorage.getItem("wbp_" + key);
    return val !== null ? val : localStorage.getItem("ccp_" + key);
  };
  const setPref = (key, val) => {
    localStorage.setItem("wbp_" + key, val);
  };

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
      "common.moreActions": "更多操作",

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
      "turing.blocked_no_token": "无图灵票（已拒发）",
      "turing.feeder_pending": "已绑定取票源（待拉取）",
      "turing.error_100005": "Win/Mac -100005",

      "nav.aria": "主导航",
      "nav.accounts": "账号队列",
      "nav.usage": "请求与用量",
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
      "accounts.colPriority": "权重",
      "accounts.priorityUpdated": "权重已更新：{val}",
      "accounts.priorityInvalid": "权重需为 -100 到 100 的整数",
      "accounts.colCredits": "剩余积分",
      "accounts.colTokens": "Token 用量",
      "accounts.tokensReqs": "{n} 次",
      "accounts.tokensTip": "输入 {in} · 输出 {out} · 缓存 {cache}% · 成功 {rate}%",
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
      "accounts.creditsRemainOnlyTip": "仅含导入剩余积分 {remain}（总额未知）· 更新于 {time}",
      "accounts.creditsRemainOnlyNoTime": "仅含导入剩余积分 {remain}（总额未知）",
      "accounts.coolUntil": "至 {time}",
      "accounts.pausedModel": "{model} 暂停使用 · {tag} · {time}恢复",
      "accounts.pausedCompact": "{tag} · {time}恢复",
      "accounts.otherModelsOk": "其他模型仍可用",
      "accounts.clearCooldown": "解除",
      "accounts.cooldownCleared": "已解除 {model} 限流冷却",
      "accounts.pausedMore": "+{n}",
      "accounts.rateLimitTag": "429 限流",
      "accounts.rateLimitTagCode": "429 限流 ({code})",
      "accounts.rateLimitHitAt": "触发于 {time}",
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
      "stat.liveBusy": "进行中 {inflight} · 排队中 {queued}",
      "stat.credits": "剩余总积分",
      "stat.creditsHint": "跨账号可用余量汇总",
      "stat.creditsPoolHint": "总配额 {size} · 剩余 {pct}%",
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
      "requests.filterOk": "仅成功",
      "requests.filterErr": "仅异常",
      "requests.searchPlaceholder": "搜索模型 / 账号 / 错误",
      "requests.searchAria": "搜索请求日志",
      "requests.pageSizeAria": "每页条数",
      "requests.perPage50": "50 / 页",
      "requests.perPage100": "100 / 页",
      "requests.perPage200": "200 / 页",
      "requests.perPage500": "500 / 页",
      "requests.prevPage": "上一页",
      "requests.nextPage": "下一页",
      "requests.pagerTotal": "共 {total} 条",
      "requests.pagerRange": "第 {start}–{end} / 共 {total} 条{note}",
      "requests.pagerRetained": "（日志池共 {retained} 条）",
      "requests.pagerCap": "（上限 {max} 条）",
      "requests.queuedMs": "排队 {wait}",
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
      "tab.feeders": "设备票据",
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

      "update.title": "版本更新",
      "update.badgeTitle": "发现新版本，点击查看",
      "update.notChecked": "尚未检查更新",
      "update.upToDate": "当前已是最新版本 v{ver}",
      "update.available": "发现新版本 v{latest}（当前 v{current}）",
      "update.lastChecked": "上次检查：{time}",
      "update.neverChecked": "尚未执行检查",
      "update.modeBinary": "单二进制",
      "update.modeDocker": "Docker 容器",
      "update.checkBtn": "检查更新",
      "update.checkingBtn": "检查中…",
      "update.installBtn": "立即更新",
      "update.installingBtn": "更新中…",
      "update.viewRelease": "查看发布页",
      "update.notesTitle": "更新日志",
      "update.copyCmdAria": "复制升级命令",
      "update.autoCheckLabel": "每日自动检查更新",
      "update.autoCheckHint": "开启后每 24 小时静默查询一次 GitHub 稳定版，不会自动安装",
      "update.proxyLabel": "更新网络代理",
      "update.proxyHint": "用于访问 GitHub Releases 检查与下载更新包",
      "update.proxyDirect": "直连",
      "update.proxySystem": "跟随系统代理",
      "update.stageDownloading": "正在下载更新包…",
      "update.stageVerifying": "正在校验 SHA-256…",
      "update.stageInstalling": "正在解包并预检新版本…",
      "update.stageRestarting": "更新已安装，正在重启服务…",
      "update.stageReconnecting": "正在等待新版本上线…",
      "update.reasonDocker": "当前运行在 Docker / 容器环境中，请通过重建/拉取镜像更新：",
      "update.reasonReadonly": "当前可执行文件所在目录不可写，无法原地替换，请手动更新或使用容器升级：",
      "update.reasonDisabled": "已通过环境变量 WBP_DISABLE_SELF_UPDATE 禁用原地自动更新。",
      "update.reasonPlatform": "当前平台暂不支持一键原地更新，请前往发布页手动下载。",
      "update.confirmTitle": "确认更新到 v{ver}？",
      "update.confirmBody": "将从 GitHub Release 下载校验更新包，替换当前程序并自动重启服务（通常中断 1～3 秒）。账号与配置数据不会丢失。",
      "update.toastFound": "发现新版本 v{ver}",
      "update.toastUpToDate": "当前已是最新版本 v{ver}",
      "update.toastUpdated": "已更新至 v{ver}",
      "update.toastRestartTimeout": "服务重启等待超时，请稍后手动刷新页面",
      "update.toastAutoOn": "已开启每日自动检查更新",
      "update.toastAutoOff": "已关闭每日自动检查更新",
      "update.toastProxySaved": "更新网络代理已保存",
      "update.tokenLabel": "GitHub Token（可选）",
      "update.tokenHint": "共享 IP 触发 GitHub 匿名限流（60 次/小时）时，填写自己的只读 Personal Access Token 即可改用个人额度（5000 次/小时，无需任何写权限）。",
      "update.tokenPlaceholder": "ghp_... 或 github_pat_...（无需勾选权限）",
      "update.tokenPlaceholderSaved": "已保存（留空不变，输入新值可覆盖）",
      "update.tokenSavedBadge": "已配置",
      "update.tokenEnvBadge": "环境变量",
      "update.tokenClearBtn": "清除",
      "update.tokenSavedToast": "GitHub Token 已保存",
      "update.tokenClearedToast": "GitHub Token 已清除",
      "update.tokenEmptyWarn": "请先输入 GitHub Token",

      "pref.title": "界面与刷新偏好",
      "pref.localTag": "本地保存",
      "pref.lang": "界面语言",
      "pref.langHint": "切换控制台全部文案与状态提示",
      "pref.theme": "外观主题",
      "pref.themeHint": "支持亮色与暗色低对比度配色",
      "pref.logRefresh": "调用日志自动刷新",
      "pref.logRefreshHint": "仅在「请求与用量 → 实时请求」标签可见时轮询",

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
      "policy.concHint": "范围 1..10，默认 3，超额请求自动排队",
      "policy.concTip": "同一账号允许同时进行中的最大请求数。默认 3（兼顾并发与稳定），超额并发会自动排队等待，不会立刻 503。",
      "policy.queueWait": "排队超时 (秒)",
      "policy.queueWaitHint": "范围 0..300，设 0 关闭排队",
      "policy.queueWaitTip": "账号槽位已满时，新请求在本地 FIFO 队列等待的最长时间。超时或队列满返回 429 + Retry-After；设 0 表示不排队立即拒绝。",
      "policy.queueMax": "最大排队数",
      "policy.queueMaxHint": "范围 0..200，防并发堆积",
      "policy.queueMaxTip": "同一区域最多允许同时排队的请求数。超出后直接返回 429，防止瞬时突发堆积过多请求；设 0 关闭排队。",
      "policy.hold": "连坐急停 (秒)",
      "policy.holdHint": "命中 11140 后全区域暂停派发",
      "policy.holdTip": "某个账号命中 11140 风控封禁后，立即禁用该号并暂停同区域（cn 或 intl）派发的时长。避免立刻换号硬撞引发连坐封号，建议 300 秒；设 0 则只禁用当前号不暂停整区。",
      "policy.deviceTokenFile": "设备 Token 文件 (X-Device-Token)",
      "policy.deviceTokenTitle": "设备票据 (X-Device-Token)",
      "policy.goFeeders": "前往配置",
      "policy.deviceTokenPlaceholder": "/turing-token/device-token.txt（留空关闭）",
      "policy.deviceTokenTip": "指向外部脚本每 3–4 分钟原子写入的单行纯文本文件或按号目录（≤ 128KB，如 /turing-token/device-token.txt），或通过 PUT /api/admin/device-token 远程推送。网关每 5 秒热读一次，仅对国内版 (CN CLI 109137) 生效，国际版默认关闭。已触发 12153 的账号需重新登录。",
      "policy.deviceTokenReload": "重新加载",
      "policy.deviceTokenIntl": "国际版也启用（默认关闭）",
      "policy.deviceTokenUnconfigured": "未配置",
      "policy.deviceTokenLoaded": "已加载：{masked}（{len}B · {src} · TTL {ttl}s）",
      "policy.deviceTokenError": "未加载：{err}",
      "policy.deviceTokenReloaded": "已重新加载设备 Token 状态",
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
      "drawer.creditsTitleCli": "警告：该账号来自 CLI 渠道，官方 CLI 2.192.0 不含查余额接口，手动调用存在风控/封号风险",
      "drawer.unbanBtn": "解除封禁",
      "drawer.proxySlot": "绑定代理槽",
      "drawer.proxySlotDirect": "直连（不使用代理槽）",
      "drawer.proxyUrl": "自定义单号代理 URL（可选，优先于代理槽）",
      "drawer.priority": "调用优先级（-100..100，默认 0）",
      "drawer.priorityHint": "数字越大越先调用；同优先级内按轮询/粘性调度",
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
      "drawer.usageTitle": "Token 用量",
      "drawer.usage24h": "24h",
      "drawer.usage7d": "7d",
      "drawer.usageAll": "全部",
      "drawer.usageTotalTokens": "总 Token",
      "drawer.usageInputOutput": "输入 / 输出",
      "drawer.usageCacheHit": "缓存命中",
      "drawer.usageRequests": "请求数",
      "drawer.usageLoading": "加载用量中…",
      "drawer.usageEmpty": "当前时间范围暂无请求记录",
      "drawer.usageLoadErr": "用量加载失败",
      "drawer.usageAvgTtft": "首字 {ms}ms",
      "drawer.usageReqSub": "成功 {rate}%",
      "drawer.usageModelReqs": "{n} 次",
      "drawer.usagePeak": "峰值 {val}",
      "drawer.kvCreditsRemain": "剩余",
      "drawer.kvCreditsUsed": "已用",
      "drawer.kvCreditsSize": "总额",
      "drawer.creditsTotalUnknownNote": "仅含导入时的剩余积分快照，未提供总额与已用量",
      "drawer.creditsTotalUnknownShort": "总额未知",
      "drawer.kvCreditsAt": "积分查询时间",
      "drawer.kvBalanceUntil": "耗尽冷却至",
      "drawer.kvCooldowns": "模型冷却",
      "drawer.kvInflight": "当前并发",
      "drawer.kvHasRefresh": "Refresh Token",
      "drawer.kvHasDevice": "Device Token",
      "drawer.kvClient": "客户端版本",
      "drawer.kvAuthChannel": "授权渠道",
      "drawer.kvTuringChannel": "图灵渠道",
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
      "drawer.relSecLeft": "剩 {n}秒",
      "drawer.relMinLeft": "剩 {n}分钟",
      "drawer.relHourLeft": "剩 {n}小时",
      "drawer.relDayLeft": "剩 {n}天",
      "drawer.relExpiredAgo": "已过期 {s}",
      "drawer.saved": "已保存账号配置",
      "drawer.tokenRefreshed": "Token 刷新成功",
      "drawer.creditsConfirm": "官方 CodeBuddy CLI 2.192.0 不包含余额查询接口；平时聊天遇 402/14018 会自动冷却切号，频繁调用存在风控暴露风险。确认仅对该单号手动查询一次吗？",
      "drawer.creditsCliWarnTitle": "CLI 渠道账号查余额警告",
      "drawer.creditsCliBannerTitle": "高风险提示 · 来源：{channel}",
      "drawer.creditsCliBannerBody": "该账号来自 CLI 渠道，官方 CodeBuddy CLI 2.192.0 客户端不包含积分/余额查询接口；手动刷新积分会请求非 CLI 计费接口，破坏纯 CLI 行为一致性，可能触发上游风控、限流或 Token 吊销/封号。平时对话遇 402/14018 会自动冷却切号，且单号有 10 分钟冷却，非必要不建议刷新。",
      "drawer.creditsCliConfirm": "确认仍要对该 CLI 渠道账号手动查询一次积分余额吗？",
      "drawer.creditsCliConfirmBtn": "已知晓风险，继续查询",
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
      "import.placeholder": "粘贴账号 JSON 内容（支持对象或数组）",
      "import.submit": "开始导入",
      "import.emptyErr": "请先粘贴或选择 JSON 文件",
      "import.done": "导入完成：新增 {added}，更新 {updated}",
      "import.autoBound": "（已自动绑定 {n} 个取票源）",

      "feeders.importBtn": "批量导入",
      "feeders.importTitle": "批量导入取票源",
      "feeders.importHint": "粘贴 account-oauth-hub「导出 Proxy 配置」的 JSON，同名自动更新并保留已有账号绑定。",
      "feeders.importDropZone": "点击选择 JSON 文件，或直接拖拽到这里",
      "feeders.importSubmit": "开始导入",
      "feeders.importEmptyErr": "请先粘贴或选择取票源 JSON 配置",
      "feeders.importDone": "导入完成：新增 {added}，更新 {updated}",
      "feeders.title": "设备票据源",
      "feeders.summaryDefault": "未配置 · 默认仅 CN 生效",
      "feeders.summaryEmpty": "尚未配置取票源 · 点击右上角「添加取票源」开始对接",
      "feeders.summaryConfigured": "已配置 {total} 个取票源（{ready} 个就绪）",
      "feeders.summaryDefaultSuffix": " · 默认：{name}",
      "feeders.summaryFallback": "当前使用 {src}：{masked}（{len}B）",
      "feeders.summaryNotReady": "未就绪：{err}",
      "feeders.checkAll": "全部检测",
      "feeders.addBtn": "添加取票源",
      "feeders.empty": "暂无取票源，点击右上角「添加取票源」。",
      "feeders.emptyFiltered": "没有匹配的取票源，试试清空搜索或切换筛选条件。",
      "feeders.searchPlaceholder": "搜索名称、地址或绑定账号",
      "feeders.filterAria": "按状态筛选",
      "feeders.filterAll": "全部",
      "feeders.filterReady": "就绪",
      "feeders.filterError": "异常",
      "feeders.filterDisabled": "停用",
      "feeders.showMore": "显示更多（剩余 {count} 条）",
      "feeders.accountSearchPlaceholder": "搜索昵称、邮箱或 UID",
      "feeders.accountNoMatch": "未找到匹配的账号",
      "feeders.pickedCount": "已选 {n}",
      "feeders.clearPicked": "清空",
      "feeders.boundToOther": "已绑 {name}",
      "feeders.guideTitle": "部署说明与常见问题",
      "feeders.guideDeployTitle": "部署位置",
      "feeders.guideDeployHtml": "任意可运行 <code>ops/turing-feeder</code> 或官方 SDK 的机器，无需与网关同机；开启 <code>FEEDER_HTTP_PORT</code> 与 <code>FEEDER_API_KEY</code> 后填 HTTP 地址即可。",
      "feeders.guideMultiTitle": "单容器多路",
      "feeders.guideMultiHtml": "设置 <code>WINE_PROFILES=1,2,3</code> 后可通过 <code>/token/1</code>、<code>/token/2</code> 等多路取票（<code>/tokens</code> 查列表）。",
      "feeders.guideDiffTitle": "票据每次不同",
      "feeders.guideDiffText": "官方 SDK 含动态时间戳与随机密文，内容不同 ≠ 设备指纹不同；网关每 60s 自动缓存拉取。",
      "feeders.advancedTitle": "高级 / 备用方式",
      "feeders.fallbackFile": "兜底本地文件或目录",
      "feeders.enableIntl": "国际版也启用设备票据",
      "feeders.pushCmdLabel": "反向推送命令",
      "feeders.copyPushAria": "复制推送命令",
      "feeders.pushCurlTemplate": "curl -X PUT {origin}/api/admin/device-token/accounts/账号UID -H \"Authorization: Bearer 你的API_Key\" -H \"Content-Type: application/json\" -d '{\"token\":\"v3:...\",\"ttl_seconds\":600}'",
      "feeders.modeFileShort": "文件",
      "feeders.hasKey": " · 已配密钥",
      "feeders.noKey": " · 无密钥",
      "feeders.statusPending": "待检测",
      "feeders.statusDisabled": "已停用",
      "feeders.bindAccounts": "绑定账号：{list}",
      "feeders.bindPrefixes": "前缀：{list}",
      "feeders.bindDefault": "默认承接未绑定账号",
      "feeders.bindNone": "暂未绑定账号",
      "feeders.defaultTag": "默认",
      "feeders.listSep": "、",
      "feeders.toggleAria": "切换 {name} 启用状态",
      "feeders.noAccountsHint": "当前还没有导入账号，可先保存并设为默认取票源。",
      "feeders.modalAddTitle": "添加取票源",
      "feeders.modalEditTitle": "编辑取票源 · {name}",
      "feeders.fieldName": "名称",
      "feeders.namePlaceholder": "例如 aliyun-1",
      "feeders.fieldMode": "取票方式",
      "feeders.modeHttp": "HTTP 接口",
      "feeders.modeFile": "本地文件",
      "feeders.fieldUrl": "接口地址",
      "feeders.urlHintHtml": "支持 <code>/token</code>、<code>/token/1</code>，自动缓存 60s",
      "feeders.fieldApiKey": "取票密钥（可选）",
      "feeders.apiKeyPlaceholder": "留空表示不启用密钥",
      "feeders.apiKeySavedPlaceholder": "已保存密钥（留空表示不修改）",
      "feeders.clearApiKey": "清除已保存密钥",
      "feeders.fieldPath": "令牌文件路径",
      "feeders.fieldBindAccounts": "绑定账号",
      "feeders.fieldPrefixes": "UID 前缀匹配（可选）",
      "feeders.prefixesPlaceholder": "逗号分隔，如 grp-a-, vip-",
      "feeders.fieldSetDefault": "设为默认取票源",
      "feeders.testConnBtn": "测试连接",
      "feeders.saveAndTestBtn": "保存并检测",
      "feeders.checkAllDone": "已完成全部检测",
      "feeders.advancedSaved": "已保存备用设置",
      "feeders.intlUpdated": "国际版开关已更新",
      "feeders.testSuccess": "连接成功：{masked}（{len}B{lat}）",
      "feeders.testFail": "连接失败：{err}",
      "feeders.testNoToken": "未返回有效票据",
      "feeders.errNoName": "请填写名称",
      "feeders.errNoUrl": "请填写 HTTP 接口地址",
      "feeders.errNoPath": "请填写本地文件绝对路径",
      "feeders.savedAndOk": "已保存并连通：{name}",
      "feeders.savedTestFail": "已保存，但检测失败：{err}",
      "feeders.savedOnly": "已保存：{name}",
      "feeders.rowTestOk": "{name} 连通正常",
      "feeders.rowTestFail": "{name} 检测失败：{err}",
      "feeders.unknownErr": "未知错误",
      "feeders.setDefault": "设为默认",
      "feeders.setDefaultDone": "已将 {name} 设为默认",
      "feeders.deleteTitle": "删除取票源「{name}」？",
      "feeders.deleteConfirm": "删除后绑定到它的账号将回退到默认取票源或无票据状态。",
      "feeders.deleted": "已删除 {name}",
      "feeders.enabledToast": "{name} 已启用",
      "feeders.disabledToast": "{name} 已停用",

      "drawer.openUsage": "查看完整统计 →",
      "editProxy.title": "编辑代理槽",
      "editProxy.name": "备注名",
      "editProxy.url": "代理地址（支持 {uid} 粘性占位符）",
      "editProxy.save": "保存修改",

      "usage.title": "用量统计",
      "usage.desc": "查看账号与模型的 Token 消耗、缓存命中、趋势与响应延迟",
      "usage.refreshAria": "刷新用量统计",
      "usage.range30d": "近 30d",
      "usage.filterAccountAria": "按账号筛选",
      "usage.filterModelAria": "按模型筛选",
      "usage.allAccounts": "全部账号",
      "usage.allModels": "全部模型",
      "usage.resetFilters": "重置筛选",
      "usage.statTokens": "总 Token 消耗",
      "usage.statLatency": "响应耗时 P50",
      "usage.statCredits": "积分消耗",
      "usage.colCredits": "积分 (已用 / 剩余)",
      "usage.colCreditsUsed": "已用",
      "usage.sortCredits": "按积分消耗",
      "usage.metricCredits": "积分",
      "usage.statCreditsHint": "{n} 条计费请求 · 均价 {avg} cr/次",
      "usage.statCreditsNone": "所选范围内没有带积分的请求",
      "usage.statCreditsZero": "命中免费模型，不扣积分",
      "usage.legendCredits": "积分",
      "usage.tooltipCredits": "积分",
      "usage.tooltipCreditReqs": "计费请求",
      "usage.latencyHint": "P95 {p95}ms · 平均 TTFT {ttft}ms",
      "usage.latencyHintNoTtft": "P95 {p95}ms · 峰值 {max}ms",
      "usage.trendTitle": "消耗与性能趋势",
      "usage.granHour": "按小时 · CST",
      "usage.granDay": "按自然日 · CST",
      "usage.metricAria": "图表指标",
      "usage.metricTokens": "Tokens",
      "usage.metricRequests": "请求量",
      "usage.metricLatency": "延迟",
      "usage.legendInput": "常规输入",
      "usage.legendCache": "缓存命中",
      "usage.legendOutput": "输出",
      "usage.legendOk": "成功请求",
      "usage.legendErr": "异常请求",
      "usage.legendCacheRate": "缓存率",
      "usage.legendP50": "P50",
      "usage.legendP95": "P95",
      "usage.legendTtft": "TTFT",
      "usage.accountRankTitle": "账号消耗排行",
      "usage.rankByAria": "排行维度",
      "usage.rankTokens": "Tokens",
      "usage.rankRequests": "请求",
      "usage.rankErrors": "异常",
      "usage.rankShowMore": "展开其余 {n} 个账号",
      "usage.rankCollapse": "收起列表",
      "usage.modelDistTitle": "模型分布",
      "usage.tokenMixTitle": "Token 构成",
      "usage.healthMixTitle": "状态码与流式占比",
      "usage.streamShare": "流式 {pct}%",
      "usage.mixInput": "常规输入",
      "usage.mixCache": "缓存命中",
      "usage.mixOutput": "输出",
      "usage.mixReasoning": "推理思考",
      "usage.detailTabsAria": "明细维度",
      "usage.tabAccounts": "按账号明细",
      "usage.tabModels": "按模型明细",
      "usage.searchPlaceholder": "搜索账号 / 模型",
      "usage.sortAria": "排序方式",
      "usage.sortTokens": "按 Token",
      "usage.sortRequests": "按请求数",
      "usage.sortErrors": "按异常数",
      "usage.sortCache": "按缓存率",
      "usage.sortLatency": "按 P50 耗时",
      "usage.colReqSuccess": "请求 / 成功率",
      "usage.colTokens": "Token 消耗",
      "usage.colLatencyP": "延迟 (P50 / P95)",
      "usage.colTtft": "平均首字",
      "usage.colAction": "操作",
      "usage.pageTitle": "请求与用量",
      "usage.pageDesc": "查看调用统计、Token 消耗趋势与近期实时请求日志",
      "usage.viewTabsAria": "请求与用量视图",
      "usage.tabOverview": "用量统计",
      "usage.tabRequests": "实时请求",
      "usage.actionFilter": "筛选",
      "usage.actionLogs": "日志",
      "usage.actionClearFilter": "取消筛选",
      "usage.emptyChart": "当前筛选条件下暂无趋势数据",
      "usage.emptyData": "当前时间范围内暂无统计数据",
      "usage.topModel": "主力 {model}",
      "usage.ttReqs": "请求 / 异常",
      "usage.ttCacheRate": "缓存命中率",
      "usage.ttTotalTok": "总 Tokens",
      "usage.ttAvg": "平均耗时",
      "usage.ttLatencyUnit": "ms",
      "usage.errCount": "{n} 异常",
      "usage.reqCount": "{n} 次",
      "usage.retainedHint": "日志池 {n} 条",
      "usage.statusCode": "HTTP {code}",
      "usage.activeFilterTag": "已筛选",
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
      "common.moreActions": "More actions",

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
      "turing.blocked_no_token": "No Turing Token (Blocked)",
      "turing.feeder_pending": "Feeder Bound (Pending Fetch)",
      "turing.error_100005": "Win/Mac -100005",

      "nav.aria": "Primary navigation",
      "nav.accounts": "Accounts",
      "nav.usage": "Usage & Logs",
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
      "accounts.colPriority": "Weight",
      "accounts.priorityUpdated": "Weight updated: {val}",
      "accounts.priorityInvalid": "Weight must be an integer from -100 to 100",
      "accounts.colCredits": "Credits",
      "accounts.colTokens": "Tokens",
      "accounts.tokensReqs": "{n} reqs",
      "accounts.tokensTip": "In {in} · Out {out} · Cache {cache}% · OK {rate}%",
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
      "accounts.creditsRemainOnlyTip": "Imported remaining balance only: {remain} (total unknown) · Updated {time}",
      "accounts.creditsRemainOnlyNoTime": "Imported remaining balance only: {remain} (total unknown)",
      "accounts.coolUntil": "until {time}",
      "accounts.pausedModel": "{model} paused · {tag} · resets {time}",
      "accounts.pausedCompact": "{tag} · resets {time}",
      "accounts.otherModelsOk": "other models remain available",
      "accounts.clearCooldown": "Clear",
      "accounts.cooldownCleared": "Cleared cooldown for {model}",
      "accounts.pausedMore": "+{n}",
      "accounts.rateLimitTag": "429 limit",
      "accounts.rateLimitTagCode": "429 limit ({code})",
      "accounts.rateLimitHitAt": "hit at {time}",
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
      "stat.liveBusy": "{inflight} in flight · {queued} queued",
      "stat.credits": "Total Credits",
      "stat.creditsHint": "Remaining balance across pool",
      "stat.creditsPoolHint": "Total {size} · {pct}% left",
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
      "requests.filterOk": "Success only",
      "requests.filterErr": "Errors only",
      "requests.searchPlaceholder": "Search model / account / error",
      "requests.searchAria": "Search request logs",
      "requests.pageSizeAria": "Rows per page",
      "requests.perPage50": "50 / page",
      "requests.perPage100": "100 / page",
      "requests.perPage200": "200 / page",
      "requests.perPage500": "500 / page",
      "requests.prevPage": "Prev",
      "requests.nextPage": "Next",
      "requests.pagerTotal": "{total} total",
      "requests.pagerRange": "{start}–{end} of {total}{note}",
      "requests.pagerRetained": " ({retained} retained)",
      "requests.pagerCap": " (cap {max})",
      "requests.queuedMs": "queued {wait}",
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
      "tab.feeders": "Feeders",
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

      "update.title": "Updates",
      "update.badgeTitle": "New version available — click to view",
      "update.notChecked": "Not checked yet",
      "update.upToDate": "Up to date (v{ver})",
      "update.available": "Update available: v{latest} (current v{current})",
      "update.lastChecked": "Last checked: {time}",
      "update.neverChecked": "Never checked",
      "update.modeBinary": "Binary",
      "update.modeDocker": "Docker",
      "update.checkBtn": "Check updates",
      "update.checkingBtn": "Checking…",
      "update.installBtn": "Update now",
      "update.installingBtn": "Updating…",
      "update.viewRelease": "Release page",
      "update.notesTitle": "Release notes",
      "update.copyCmdAria": "Copy upgrade command",
      "update.autoCheckLabel": "Daily automatic check",
      "update.autoCheckHint": "Silently checks GitHub stable releases every 24h; never auto-installs",
      "update.proxyLabel": "Update network proxy",
      "update.proxyHint": "Used when checking and downloading GitHub Releases",
      "update.proxyDirect": "Direct",
      "update.proxySystem": "System proxy",
      "update.stageDownloading": "Downloading update package…",
      "update.stageVerifying": "Verifying SHA-256 checksum…",
      "update.stageInstalling": "Extracting and smoke-testing binary…",
      "update.stageRestarting": "Update installed, restarting service…",
      "update.stageReconnecting": "Waiting for the new version to come online…",
      "update.reasonDocker": "Running inside Docker / container. Please upgrade by pulling or rebuilding the image:",
      "update.reasonReadonly": "Binary directory is not writable. In-place self-update is disabled; upgrade manually:",
      "update.reasonDisabled": "In-place self-update is disabled via WBP_DISABLE_SELF_UPDATE.",
      "update.reasonPlatform": "One-click self-update is not supported on this platform. Download manually from Releases.",
      "update.confirmTitle": "Update to v{ver}?",
      "update.confirmBody": "The binary will be downloaded, SHA-256 verified, replaced, and restarted (~1–3s interruption). Accounts and settings are preserved.",
      "update.toastFound": "New version available: v{ver}",
      "update.toastUpToDate": "Already on the latest version (v{ver})",
      "update.toastUpdated": "Updated to v{ver}",
      "update.toastRestartTimeout": "Timed out waiting for restart. Please refresh the page shortly.",
      "update.toastAutoOn": "Daily automatic update check enabled",
      "update.toastAutoOff": "Daily automatic update check disabled",
      "update.toastProxySaved": "Update proxy saved",
      "update.tokenLabel": "GitHub Token (optional)",
      "update.tokenHint": "If your shared IP hits GitHub's anonymous rate limit (60 req/hr), add a read-only Personal Access Token to use your own quota (5,000 req/hr, no write scopes needed).",
      "update.tokenPlaceholder": "ghp_... or github_pat_... (no scopes needed)",
      "update.tokenPlaceholderSaved": "Saved (enter a new token to replace)",
      "update.tokenSavedBadge": "Configured",
      "update.tokenEnvBadge": "Env",
      "update.tokenClearBtn": "Clear",
      "update.tokenSavedToast": "GitHub Token saved",
      "update.tokenClearedToast": "GitHub Token cleared",
      "update.tokenEmptyWarn": "Please enter a GitHub Token first",

      "pref.title": "Interface & Refresh",
      "pref.localTag": "Local",
      "pref.lang": "Language",
      "pref.langHint": "Switch all labels, statuses, and alerts",
      "pref.theme": "Appearance",
      "pref.themeHint": "Light and dark neutral Zinc themes",
      "pref.logRefresh": "Log Auto-Refresh",
      "pref.logRefreshHint": "Polls only while Requests & Usage → Live Requests is visible",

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
      "policy.concHint": "Range 1..10; default 3, bursts queue automatically",
      "policy.concTip": "Max concurrent in-flight requests per account. Defaults to 3 to balance concurrency and stability; extra burst requests queue instead of failing with 503.",
      "policy.queueWait": "Queue Wait (s)",
      "policy.queueWaitHint": "Range 0..300; set 0 to disable queueing",
      "policy.queueWaitTip": "Max seconds a request waits in the FIFO queue when slots are full. Timeouts or full queues return 429 with Retry-After; set 0 to reject immediately.",
      "policy.queueMax": "Max Queue Size",
      "policy.queueMaxHint": "Range 0..200; bounds burst backlog",
      "policy.queueMaxTip": "Max queued requests per realm. Requests beyond this return 429 immediately; set 0 to disable queueing.",
      "policy.hold": "Risk Hold (s)",
      "policy.holdHint": "Global pause duration on 11140 hit",
      "policy.holdTip": "After an account hits 11140, disables that account and pauses dispatching for its realm (cn or intl) for this duration to prevent cascading bans. Set to 0 to only disable the offending account.",
      "policy.deviceTokenFile": "Device Token File (X-Device-Token)",
      "policy.deviceTokenTitle": "Device Token (X-Device-Token)",
      "policy.goFeeders": "Configure",
      "policy.deviceTokenPlaceholder": "/turing-token/device-token.txt (blank to disable)",
      "policy.deviceTokenTip": "Absolute path to a single-line plain-text token file or per-account directory (<= 128KB) atomically written every 3–4 min, or pushed via PUT /api/admin/device-token. Hot-reloaded every 5s, enabled for CN (CLI 109137) by default and disabled for Intl. Re-login revoked accounts after enabling.",
      "policy.deviceTokenReload": "Reload",
      "policy.deviceTokenIntl": "Enable for Intl too (off by default)",
      "policy.deviceTokenUnconfigured": "Not configured",
      "policy.deviceTokenLoaded": "Loaded: {masked} ({len}B · {src} · TTL {ttl}s)",
      "policy.deviceTokenError": "Not loaded: {err}",
      "policy.deviceTokenReloaded": "Reloaded device token status",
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
      "drawer.creditsTitleCli": "Warning: CLI-channel account. Official CLI 2.192.0 lacks a credits endpoint; manual checks carry risk-control/ban risk.",
      "drawer.unbanBtn": "Clear Ban",
      "drawer.proxySlot": "Assigned Proxy Slot",
      "drawer.proxySlotDirect": "Direct (no proxy slot)",
      "drawer.proxyUrl": "Custom Per-Account Proxy URL (overrides slot)",
      "drawer.priority": "Call Priority (-100..100, default 0)",
      "drawer.priorityHint": "Higher number is picked first; ties rotate by schedule mode",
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
      "drawer.usageTitle": "Token usage",
      "drawer.usage24h": "24h",
      "drawer.usage7d": "7d",
      "drawer.usageAll": "All",
      "drawer.usageTotalTokens": "Total tokens",
      "drawer.usageInputOutput": "In / Out",
      "drawer.usageCacheHit": "Cache hit",
      "drawer.usageRequests": "Requests",
      "drawer.usageLoading": "Loading usage…",
      "drawer.usageEmpty": "No requests in this range",
      "drawer.usageLoadErr": "Failed to load usage",
      "drawer.usageAvgTtft": "TTFT {ms}ms",
      "drawer.usageReqSub": "{rate}% ok",
      "drawer.usageModelReqs": "{n} reqs",
      "drawer.usagePeak": "Peak {val}",
      "drawer.kvCreditsRemain": "Remain",
      "drawer.kvCreditsUsed": "Used",
      "drawer.kvCreditsSize": "Total",
      "drawer.creditsTotalUnknownNote": "Imported remaining balance snapshot only; total and used credits were not provided.",
      "drawer.creditsTotalUnknownShort": "total unknown",
      "drawer.kvCreditsAt": "Credits updated",
      "drawer.kvBalanceUntil": "Balance hold until",
      "drawer.kvCooldowns": "Model cooldowns",
      "drawer.kvInflight": "In-flight",
      "drawer.kvHasRefresh": "Refresh Token",
      "drawer.kvHasDevice": "Device Token",
      "drawer.kvClient": "Client version",
      "drawer.kvAuthChannel": "Auth channel",
      "drawer.kvTuringChannel": "Turing channel",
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
      "drawer.relSecLeft": "{n}s left",
      "drawer.relMinLeft": "{n}m left",
      "drawer.relHourLeft": "{n}h left",
      "drawer.relDayLeft": "{n}d left",
      "drawer.relExpiredAgo": "expired {s}",
      "drawer.saved": "Account settings saved",
      "drawer.tokenRefreshed": "Token refreshed",
      "drawer.creditsConfirm": "Official CodeBuddy CLI 2.192.0 does not include a credits endpoint. Frequent calls may increase risk. Query this account once?",
      "drawer.creditsCliWarnTitle": "CLI Channel Credits Check Warning",
      "drawer.creditsCliBannerTitle": "High Risk · Source: {channel}",
      "drawer.creditsCliBannerBody": "This account comes from a CLI channel. Official CodeBuddy CLI 2.192.0 does not expose a credits/balance endpoint. Manually refreshing credits calls a non-CLI billing API, breaking pure CLI behavior consistency and risking rate limits, risk-control flags, or token revocation/ban. Normal chat automatically cools down and rotates on 402/14018, with a 10-minute per-account cooldown.",
      "drawer.creditsCliConfirm": "Proceed with a single manual credits query for this CLI-channel account?",
      "drawer.creditsCliConfirmBtn": "I understand, query once",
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
      "import.placeholder": "Paste account JSON (object or array)",
      "import.submit": "Import",
      "import.emptyErr": "Please paste or choose a JSON file first",
      "import.done": "Imported: {added} added, {updated} updated",
      "import.autoBound": " ({n} feeder(s) auto-bound)",

      "feeders.importBtn": "Batch Import",
      "feeders.importTitle": "Batch Import Feeders",
      "feeders.importHint": "Paste the JSON exported from account-oauth-hub (\"Export Proxy Config\"). Existing names update in place while keeping account bindings.",
      "feeders.importDropZone": "Click to choose a JSON file, or drag & drop here",
      "feeders.importSubmit": "Import",
      "feeders.importEmptyErr": "Please paste or choose a feeder JSON config first",
      "feeders.importDone": "Imported: {added} added, {updated} updated",
      "feeders.title": "Device Token Feeders",
      "feeders.summaryDefault": "Not configured · CN only by default",
      "feeders.summaryEmpty": "No feeders yet · Click \"Add Feeder\" to get started",
      "feeders.summaryConfigured": "{total} feeder(s) configured ({ready} ready)",
      "feeders.summaryDefaultSuffix": " · Default: {name}",
      "feeders.summaryFallback": "Using {src}: {masked} ({len}B)",
      "feeders.summaryNotReady": "Not ready: {err}",
      "feeders.checkAll": "Check All",
      "feeders.addBtn": "Add Feeder",
      "feeders.empty": "No feeders yet. Click \"Add Feeder\" in the top right.",
      "feeders.emptyFiltered": "No feeders match your search or filter.",
      "feeders.searchPlaceholder": "Search name, URL, or account",
      "feeders.filterAria": "Filter by status",
      "feeders.filterAll": "All",
      "feeders.filterReady": "Ready",
      "feeders.filterError": "Error",
      "feeders.filterDisabled": "Off",
      "feeders.showMore": "Show more ({count} left)",
      "feeders.accountSearchPlaceholder": "Search nickname, email, or UID",
      "feeders.accountNoMatch": "No matching accounts",
      "feeders.pickedCount": "{n} selected",
      "feeders.clearPicked": "Clear",
      "feeders.boundToOther": "Bound to {name}",
      "feeders.guideTitle": "Deployment Guide & FAQ",
      "feeders.guideDeployTitle": "Where to host",
      "feeders.guideDeployHtml": "Any host that can run <code>ops/turing-feeder</code> or the official SDK—no need to co-locate with this gateway. Set <code>FEEDER_HTTP_PORT</code> and <code>FEEDER_API_KEY</code>, then enter its HTTP URL.",
      "feeders.guideMultiTitle": "Multi-profile in one container",
      "feeders.guideMultiHtml": "Set <code>WINE_PROFILES=1,2,3</code> to serve multiple tokens at <code>/token/1</code>, <code>/token/2</code>, etc. (<code>/tokens</code> lists all).",
      "feeders.guideDiffTitle": "Token changes every time",
      "feeders.guideDiffText": "The official SDK embeds dynamic timestamps and random ciphertext, so different text ≠ different device fingerprint. The gateway caches fetches for 60s.",
      "feeders.advancedTitle": "Advanced / Fallback",
      "feeders.fallbackFile": "Fallback local file or directory",
      "feeders.enableIntl": "Also enable device token for Intl",
      "feeders.pushCmdLabel": "Push command",
      "feeders.copyPushAria": "Copy push command",
      "feeders.pushCurlTemplate": "curl -X PUT {origin}/api/admin/device-token/accounts/<ACCOUNT_UID> -H \"Authorization: Bearer <YOUR_API_KEY>\" -H \"Content-Type: application/json\" -d '{\"token\":\"v3:...\",\"ttl_seconds\":600}'",
      "feeders.modeFileShort": "File",
      "feeders.hasKey": " · Key set",
      "feeders.noKey": " · No key",
      "feeders.statusPending": "Pending check",
      "feeders.statusDisabled": "Disabled",
      "feeders.bindAccounts": "Accounts: {list}",
      "feeders.bindPrefixes": "Prefixes: {list}",
      "feeders.bindDefault": "Default for unbound accounts",
      "feeders.bindNone": "No accounts bound",
      "feeders.defaultTag": "Default",
      "feeders.listSep": ", ",
      "feeders.toggleAria": "Toggle {name}",
      "feeders.noAccountsHint": "No accounts imported yet. You can save and set this as the default feeder first.",
      "feeders.modalAddTitle": "Add Feeder",
      "feeders.modalEditTitle": "Edit Feeder · {name}",
      "feeders.fieldName": "Name",
      "feeders.namePlaceholder": "e.g. aliyun-1",
      "feeders.fieldMode": "Source Type",
      "feeders.modeHttp": "HTTP Endpoint",
      "feeders.modeFile": "Local File",
      "feeders.fieldUrl": "Endpoint URL",
      "feeders.urlHintHtml": "Supports <code>/token</code> and <code>/token/1</code>; cached for 60s",
      "feeders.fieldApiKey": "API Key (optional)",
      "feeders.apiKeyPlaceholder": "Leave blank if auth is disabled",
      "feeders.apiKeySavedPlaceholder": "Key saved (leave blank to keep)",
      "feeders.clearApiKey": "Clear saved key",
      "feeders.fieldPath": "Token File Path",
      "feeders.fieldBindAccounts": "Bound Accounts",
      "feeders.fieldPrefixes": "UID Prefixes (optional)",
      "feeders.prefixesPlaceholder": "Comma-separated, e.g. grp-a-, vip-",
      "feeders.fieldSetDefault": "Set as default feeder",
      "feeders.testConnBtn": "Test Connection",
      "feeders.saveAndTestBtn": "Save & Check",
      "feeders.checkAllDone": "Checked all feeders",
      "feeders.advancedSaved": "Fallback settings saved",
      "feeders.intlUpdated": "Intl toggle updated",
      "feeders.testSuccess": "Connected: {masked} ({len}B{lat})",
      "feeders.testFail": "Connection failed: {err}",
      "feeders.testNoToken": "No valid token returned",
      "feeders.errNoName": "Please enter a name",
      "feeders.errNoUrl": "Please enter an HTTP URL",
      "feeders.errNoPath": "Please enter an absolute local file path",
      "feeders.savedAndOk": "Saved & connected: {name}",
      "feeders.savedTestFail": "Saved, but check failed: {err}",
      "feeders.savedOnly": "Saved: {name}",
      "feeders.rowTestOk": "{name} is reachable",
      "feeders.rowTestFail": "{name} check failed: {err}",
      "feeders.unknownErr": "Unknown error",
      "feeders.setDefault": "Set as default",
      "feeders.setDefaultDone": "Set {name} as default",
      "feeders.deleteTitle": "Delete feeder \"{name}\"?",
      "feeders.deleteConfirm": "Accounts bound to it will fall back to the default feeder or no token.",
      "feeders.deleted": "Deleted {name}",
      "feeders.enabledToast": "Enabled {name}",
      "feeders.disabledToast": "Disabled {name}",

      "drawer.openUsage": "Full stats →",
      "editProxy.title": "Edit Proxy Slot",
      "editProxy.name": "Label",
      "editProxy.url": "Proxy URL (supports {uid} sticky token)",
      "editProxy.save": "Save Changes",

      "usage.title": "Usage Analytics",
      "usage.desc": "Inspect token consumption, cache hits, trends, and latency across accounts and models",
      "usage.refreshAria": "Refresh usage analytics",
      "usage.range30d": "30d",
      "usage.filterAccountAria": "Filter by account",
      "usage.filterModelAria": "Filter by model",
      "usage.allAccounts": "All accounts",
      "usage.allModels": "All models",
      "usage.resetFilters": "Reset filters",
      "usage.statTokens": "Total Tokens",
      "usage.statLatency": "P50 Latency",
      "usage.statCredits": "Credits Used",
      "usage.colCredits": "Credits (used / left)",
      "usage.colCreditsUsed": "used",
      "usage.sortCredits": "By credits used",
      "usage.metricCredits": "Credits",
      "usage.statCreditsHint": "{n} billed requests · avg {avg} cr/req",
      "usage.statCreditsNone": "No requests with credits in range",
      "usage.statCreditsZero": "Free models, no credits charged",
      "usage.legendCredits": "Credits",
      "usage.tooltipCredits": "Credits",
      "usage.tooltipCreditReqs": "Billed reqs",
      "usage.latencyHint": "P95 {p95}ms · Avg TTFT {ttft}ms",
      "usage.latencyHintNoTtft": "P95 {p95}ms · Max {max}ms",
      "usage.trendTitle": "Usage & Performance Trend",
      "usage.granHour": "Hourly · CST",
      "usage.granDay": "Daily · CST",
      "usage.metricAria": "Chart metric",
      "usage.metricTokens": "Tokens",
      "usage.metricRequests": "Calls",
      "usage.metricLatency": "Latency",
      "usage.legendInput": "Uncached in",
      "usage.legendCache": "Cache hit",
      "usage.legendOutput": "Output",
      "usage.legendOk": "OK calls",
      "usage.legendErr": "Errors",
      "usage.legendCacheRate": "Cache %",
      "usage.legendP50": "P50",
      "usage.legendP95": "P95",
      "usage.legendTtft": "TTFT",
      "usage.accountRankTitle": "Account Ranking",
      "usage.rankByAria": "Rank by",
      "usage.rankTokens": "Tokens",
      "usage.rankRequests": "Calls",
      "usage.rankErrors": "Errors",
      "usage.rankShowMore": "Show {n} more accounts",
      "usage.rankCollapse": "Collapse",
      "usage.modelDistTitle": "Model Share",
      "usage.tokenMixTitle": "Token Breakdown",
      "usage.healthMixTitle": "Status & Stream Share",
      "usage.streamShare": "Stream {pct}%",
      "usage.mixInput": "Uncached in",
      "usage.mixCache": "Cache hit",
      "usage.mixOutput": "Output",
      "usage.mixReasoning": "Reasoning",
      "usage.detailTabsAria": "Breakdown view",
      "usage.tabAccounts": "By Account",
      "usage.tabModels": "By Model",
      "usage.searchPlaceholder": "Search account / model",
      "usage.sortAria": "Sort by",
      "usage.sortTokens": "By tokens",
      "usage.sortRequests": "By calls",
      "usage.sortErrors": "By errors",
      "usage.sortCache": "By cache rate",
      "usage.sortLatency": "By P50 latency",
      "usage.colReqSuccess": "Calls / OK%",
      "usage.colTokens": "Tokens",
      "usage.colLatencyP": "Latency (P50 / P95)",
      "usage.colTtft": "Avg TTFT",
      "usage.colAction": "Action",
      "usage.pageTitle": "Requests & Usage",
      "usage.pageDesc": "Monitor token usage, cache hit trends, latency, and recent live request logs",
      "usage.viewTabsAria": "Requests and usage views",
      "usage.tabOverview": "Usage Analytics",
      "usage.tabRequests": "Live Requests",
      "usage.actionFilter": "Filter",
      "usage.actionLogs": "Logs",
      "usage.actionClearFilter": "Clear",
      "usage.emptyChart": "No trend data for current filters",
      "usage.emptyData": "No usage data in this time range",
      "usage.topModel": "Top {model}",
      "usage.ttReqs": "Calls / Errors",
      "usage.ttCacheRate": "Cache hit rate",
      "usage.ttTotalTok": "Total tokens",
      "usage.ttAvg": "Avg latency",
      "usage.ttLatencyUnit": "ms",
      "usage.errCount": "{n} err",
      "usage.reqCount": "{n} calls",
      "usage.retainedHint": "{n} logs retained",
      "usage.statusCode": "HTTP {code}",
      "usage.activeFilterTag": "Filtered",
    },

    ru: {
      "login.sub": "Чистый протокольный шлюз CLI 2.192.0",
      "login.passwordLabel": "Пароль администратора",
      "login.passwordPlaceholder": "При первом запуске по умолчанию: admin",
      "login.submit": "Войти",

      "top.statusTitle": "Статус блокировки протокола",
      "top.statusLocked": "CLI зафиксирован",
      "top.statusHold": "Пауза риска",
      "top.langAria": "Сменить язык",
      "top.themeAria": "Переключить светлую/тёмную тему",
      "theme.light": "Светлая",
      "theme.dark": "Тёмная",

      "common.filter": "Фильтр",
      "common.refresh": "Обновить",
      "common.save": "Сохранить",
      "common.cancel": "Отмена",
      "common.confirm": "Подтвердить",
      "common.delete": "Удалить",
      "common.edit": "Изменить",
      "common.test": "Тест",
      "common.testing": "Проверка…",
      "common.copied": "Скопировано",
      "common.confirmTitle": "Подтверждение",
      "common.moreActions": "Ещё",

      "status.all": "Все статусы",
      "status.ready": "Готов",
      "status.cooling": "Охлаждение",
      "status.empty": "Пусто",
      "status.banned": "Заблокирован",
      "status.revoked": "Отозван",
      "status.expired": "Истёк",
      "status.disabled": "Отключён",

      "turing.linux_none": "Linux (без заголовка Turing)",
      "turing.own_token": "Собственный токен",
      "turing.file_token": "Общий файловый токен",
      "turing.blocked_no_token": "Нет токена Turing (блокировка)",
      "turing.feeder_pending": "Источник привязан (ожидает запроса)",
      "turing.error_100005": "Win/Mac -100005",

      "nav.aria": "Основная навигация",
      "nav.accounts": "Аккаунты",
      "nav.usage": "Запросы и расход",
      "nav.requests": "Запросы",
      "nav.access": "Настройки",
      "nav.logout": "Выход",
      "nav.logoutTitle": "Выйти из системы",
      "nav.groupOverview": "Обзор и диспетчер",
      "nav.groupSystem": "Шлюз и защита",
      "nav.openMenuAria": "Открыть меню навигации",

      "accounts.title": "Очередь аккаунтов",
      "accounts.desc": "Управление планированием аккаунтов, изолированными TLS-прокси и профилями CLI 2.192.0",
      "accounts.importBtn": "Импорт",
      "accounts.clearHold": "Возобновить",
      "accounts.holdNotice": "Сработал риск-контроль 11140; распределение приостановлено ({parts})",
      "accounts.statAria": "Сводка в реальном времени",
      "accounts.searchPlaceholder": "Поиск по имени / UID",
      "accounts.filterStatusAria": "Фильтр по статусу",
      "accounts.refreshAria": "Обновить список",
      "accounts.cleanupBtn": "Очистить ({n})",
      "accounts.cleanupTitle": "Удалить отозванные, истёкшие и заблокированные аккаунты",
      "accounts.cleanupConfirmTitle": "Очистка аккаунтов",
      "accounts.cleanupConfirmBody": "Удалить {revoked} отозв. + {expired} истёк. + {banned} заблок. (всего {total})? Отключённые и рабочие аккаунты сохранятся.",
      "accounts.cleanupNone": "Нет отозванных, истёкших или заблокированных аккаунтов",
      "accounts.cleanupDone": "Удалено аккаунтов: {n}",
      "accounts.colAccount": "Аккаунт / UID",
      "accounts.colStatus": "Статус",
      "accounts.colActivity": "Импорт / Активность",
      "accounts.colProfile": "Профиль",
      "accounts.colProxy": "Прокси-выход",
      "accounts.colPriority": "Вес",
      "accounts.priorityUpdated": "Вес обновлён: {val}",
      "accounts.priorityInvalid": "Вес должен быть целым числом от -100 до 100",
      "accounts.colCredits": "Кредиты",
      "accounts.colTokens": "Токены",
      "accounts.tokensReqs": "{n} запр.",
      "accounts.tokensTip": "Вход {in} · Выход {out} · Кэш {cache}% · ОК {rate}%",
      "accounts.colEnabled": "Активен",
      "accounts.importedPrefix": "Добавл.",
      "accounts.reimportedPrefix": "Повт.",
      "accounts.revokedPrefix": "Отозв.",
      "accounts.bannedPrefix": "Блок.",
      "accounts.lastCallPrefix": "OK",
      "accounts.lastErrPrefix": "Ош.",
      "accounts.expiresPrefix": "До",
      "accounts.expiredShort": "Истёк",
      "accounts.creditsUpdatedTip": "Обновлено {time}",
      "accounts.creditsDetailTip": "Использ. {used} / Всего {size} · Обновлено {time}",
      "accounts.creditsRemainOnlyTip": "Только импортированный остаток: {remain} (итог неизвестен) · Обновлено {time}",
      "accounts.creditsRemainOnlyNoTime": "Только импортированный остаток: {remain} (итог неизвестен)",
      "accounts.coolUntil": "до {time}",
      "accounts.pausedModel": "{model} на паузе · {tag} · до {time}",
      "accounts.pausedCompact": "{tag} · до {time}",
      "accounts.otherModelsOk": "другие модели доступны",
      "accounts.clearCooldown": "Снять",
      "accounts.cooldownCleared": "Охлаждение для {model} снято",
      "accounts.pausedMore": "+{n}",
      "accounts.rateLimitTag": "429 лимит",
      "accounts.rateLimitTagCode": "429 лимит ({code})",
      "accounts.rateLimitHitAt": "в {time}",
      "accounts.emptyNone": "Аккаунтов пока нет. Нажмите «Импорт» и вставьте JSON из account-oauth-hub.",
      "accounts.emptyFiltered": "Нет аккаунтов по выбранным фильтрам.",
      "accounts.direct": "Напрямую",
      "accounts.copyUidTitle": "Нажмите, чтобы скопировать полный UID",
      "accounts.toggleOn": "Нажмите, чтобы отключить",
      "accounts.toggleOff": "Нажмите, чтобы включить",
      "accounts.toggleBanned": "Аккаунт заблокирован; сначала снимите блокировку",
      "accounts.toggleRevoked": "Отозван; выполните повторный импорт или обновление токена",
      "accounts.toggleAria": "Переключить {name}",
      "accounts.holdCleared": "Региональная пауза снята",

      "stat.ready": "Готовые аккаунты",
      "stat.readyHint": "Доступны для запросов",
      "stat.liveBusy": "в работе {inflight} · в очереди {queued}",
      "stat.credits": "Всего кредитов",
      "stat.creditsHint": "Суммарный остаток в пуле",
      "stat.creditsPoolHint": "Всего {size} · ост. {pct}%",
      "stat.requests": "Запросов сегодня",
      "stat.requestsHint": "Вызовы за текущий день",
      "stat.requestsErr": "Ошибок: {n}",
      "stat.risk": "Риск / Блок",
      "stat.riskHint": "11140 или отзыв токена",

      "requests.title": "Журнал запросов",
      "requests.desc": "Последние маршрутизированные вызовы, коды статуса, задержки и расход токенов",
      "requests.autoToggleTitle": "Переключить автообновление",
      "requests.autoOn": "Онлайн",
      "requests.autoOff": "Пауза",
      "requests.intervalAria": "Интервал автообновления",
      "requests.filterAria": "Фильтр результатов",
      "requests.filterAll": "Все",
      "requests.filterOk": "Только успешные",
      "requests.filterErr": "Только ошибки",
      "requests.searchPlaceholder": "Поиск по модели / аккаунту / ошибке",
      "requests.searchAria": "Поиск по журналу запросов",
      "requests.pageSizeAria": "Строк на странице",
      "requests.perPage50": "50 / стр.",
      "requests.perPage100": "100 / стр.",
      "requests.perPage200": "200 / стр.",
      "requests.perPage500": "500 / стр.",
      "requests.prevPage": "Назад",
      "requests.nextPage": "Далее",
      "requests.pagerTotal": "Всего: {total}",
      "requests.pagerRange": "{start}–{end} из {total}{note}",
      "requests.pagerRetained": " (в пуле: {retained})",
      "requests.pagerCap": " (лимит {max})",
      "requests.queuedMs": "очередь {wait}",
      "requests.refreshAria": "Обновить журнал",
      "requests.clearBtn": "Очистить",
      "requests.colTime": "Время",
      "requests.colModel": "Модель",
      "requests.colAccount": "Аккаунт",
      "requests.colStatus": "Статус",
      "requests.colLatency": "Задержка",
      "requests.colCache": "Кэш",
      "requests.colTokens": "Токены",
      "requests.empty": "Записей пока нет.",

      "stats.rangeAria": "Период статистики",
      "stats.rangeToday": "Сегодня",
      "stats.range24h": "24ч",
      "stats.range7d": "7д",
      "stats.rangeAll": "Всё",
      "stats.retainedHint": "Хранится записей: {n}",
      "stats.summaryAria": "Сводка расхода",
      "stats.requests": "Всего запросов",
      "stats.requestsHint": "Успех {rate}% (ошибок: {err})",
      "stats.tokens": "Расход токенов",
      "stats.tokensHint": "Вход {in} · Выход {out}",
      "stats.tokensHintReasoning": "Вход {in} · Выход {out} · Рассужд. {r}",
      "stats.cacheRate": "Попадание в кэш",
      "stats.cacheHint": "Чтение {hit} / Запись {create}",
      "stats.latency": "Ср. задержка",
      "stats.ttftHint": "Ср. TTFT {ms}мс",
      "stats.ttftNone": "Пока нет данных TTFT",
      "stats.tabsAria": "Представления журнала и статистики",
      "stats.tabLogs": "Запросы",
      "stats.tabModels": "По моделям",
      "stats.tabAccounts": "По аккаунтам",
      "stats.tabTrend": "Тренд 24ч",
      "stats.colModel": "Модель",
      "stats.colAccount": "Аккаунт",
      "stats.colReqs": "Вызовы",
      "stats.colSuccess": "Успех",
      "stats.colTokens": "Токены",
      "stats.colCacheRate": "Кэш %",
      "stats.colLatency": "Задержка / TTFT",
      "stats.colAvgLatency": "Ср. задержка",
      "stats.trendTitle": "Тренд запросов и кэша за 24 часа",
      "stats.legendReq": "Запросы",
      "stats.legendCache": "Кэш %",
      "stats.emptyData": "Нет данных за выбранный период.",
      "stats.trendTip": "{label} · {reqs} выз. (ош. {errs}) · Кэш {rate}%",
      "requests.lastUpdated": "Обновлено: {time}",
      "requests.stateRunning": "Автообновление каждые {sec}с",
      "requests.statePausedHidden": "Пауза (вкладка скрыта)",
      "requests.statePaused": "Автообновление выключено",
      "requests.stateError": "Ошибка обновления: {msg}",
      "requests.clearTitle": "Очистить журнал запросов",
      "requests.clearConfirm": "Будет очищен только журнал запросов в памяти.",

      "refresh.off": "Выкл",
      "refresh.2s": "Каждые 2с",
      "refresh.5s": "Каждые 5с",
      "refresh.10s": "Каждые 10с",
      "refresh.30s": "Каждые 30с",

      "access.title": "Настройки и доступ",
      "access.desc": "Предпочтения, политика распределения, API-ключи, прокси-слоты и каталог моделей",
      "access.tabsAria": "Разделы настроек",

      "tab.general": "Политика",
      "tab.feeders": "Источники",
      "tab.access": "Ключи API",
      "tab.proxies": "Прокси",
      "tab.models": "Модели",
      "tab.about": "О проекте",

      "about.projectTitle": "О проекте",
      "about.projectDesc": "Лёгкий Go-шлюз без зависимостей для CodeBuddy CLI 2.192.0 с изоляцией аккаунтов и защитой от блокировок без десктопных и VSCode-компонентов.",
      "about.chipTls": "Изоляция TLS",
      "about.chipLinux": "Профиль Linux",
      "about.repoLabel": "Репозиторий GitHub",
      "about.repoHint": "Исходный код, документация и релизы",
      "about.linkPending": "Ссылка пока не указана",
      "about.refsTitle": "Источники и благодарности",
      "about.refsTag": "Адаптировано",
      "about.refUiRole": "Референс UI",
      "about.refUiDesc": "Вдохновлено центрированной рабочей областью без сайдбара, верхними пилюлями и нижней плавающей панелью; добавлены мультиязычность и светлая/тёмная темы.",

      "update.title": "Обновление",
      "update.badgeTitle": "Доступна новая версия — нажмите для просмотра",
      "update.notChecked": "Проверка ещё не выполнялась",
      "update.upToDate": "Установлена актуальная версия v{ver}",
      "update.available": "Доступно обновление: v{latest} (текущая v{current})",
      "update.lastChecked": "Последняя проверка: {time}",
      "update.neverChecked": "Не проверялось",
      "update.modeBinary": "Бинарник",
      "update.modeDocker": "Docker",
      "update.checkBtn": "Проверить",
      "update.checkingBtn": "Проверка…",
      "update.installBtn": "Обновить",
      "update.installingBtn": "Обновление…",
      "update.viewRelease": "Страница релиза",
      "update.notesTitle": "Список изменений",
      "update.copyCmdAria": "Скопировать команду обновления",
      "update.autoCheckLabel": "Ежедневная автопроверка",
      "update.autoCheckHint": "Раз в 24 ч проверяет стабильные релизы на GitHub без автоустановки",
      "update.proxyLabel": "Прокси для обновлений",
      "update.proxyHint": "Используется при проверке и загрузке GitHub Releases",
      "update.proxyDirect": "Напрямую",
      "update.proxySystem": "Системный прокси",
      "update.stageDownloading": "Загрузка пакета обновления…",
      "update.stageVerifying": "Проверка SHA-256…",
      "update.stageInstalling": "Распаковка и проверка бинарника…",
      "update.stageRestarting": "Обновление установлено, перезапуск…",
      "update.stageReconnecting": "Ожидание запуска новой версии…",
      "update.reasonDocker": "Запущено в Docker / контейнере. Обновите образ командой:",
      "update.reasonReadonly": "Каталог бинарника недоступен для записи. Обновите вручную:",
      "update.reasonDisabled": "Автообновление отключено через WBP_DISABLE_SELF_UPDATE.",
      "update.reasonPlatform": "Самообновление не поддерживается на этой платформе. Скачайте релиз вручную.",
      "update.confirmTitle": "Обновить до v{ver}?",
      "update.confirmBody": "Файл будет загружен, проверен по SHA-256, заменён и перезапущен (пауза ~1–3 сек). Аккаунты и настройки сохранятся.",
      "update.toastFound": "Доступна новая версия v{ver}",
      "update.toastUpToDate": "У вас уже актуальная версия v{ver}",
      "update.toastUpdated": "Обновлено до v{ver}",
      "update.toastRestartTimeout": "Время ожидания перезапуска истекло, обновите страницу вручную.",
      "update.toastAutoOn": "Ежедневная автопроверка включена",
      "update.toastAutoOff": "Ежедневная автопроверка отключена",
      "update.toastProxySaved": "Прокси для обновлений сохранён",
      "update.tokenLabel": "GitHub Token (необязательно)",
      "update.tokenHint": "Если общий IP упирается в лимит GitHub API (60 запр./ч), укажите личный Personal Access Token для своей квоты (5000 запр./ч, права записи не нужны).",
      "update.tokenPlaceholder": "ghp_... или github_pat_... (без лишних прав)",
      "update.tokenPlaceholderSaved": "Сохранён (введите новый, чтобы заменить)",
      "update.tokenSavedBadge": "Задан",
      "update.tokenEnvBadge": "Env",
      "update.tokenClearBtn": "Очистить",
      "update.tokenSavedToast": "GitHub Token сохранён",
      "update.tokenClearedToast": "GitHub Token очищен",
      "update.tokenEmptyWarn": "Сначала введите GitHub Token",

      "pref.title": "Интерфейс и обновление",
      "pref.localTag": "Локально",
      "pref.lang": "Язык",
      "pref.langHint": "Переключить все подписи, статусы и уведомления",
      "pref.theme": "Оформление",
      "pref.themeHint": "Светлая и тёмная нейтральные темы Zinc",
      "pref.logRefresh": "Автообновление логов",
      "pref.logRefreshHint": "Опрос работает только на открытой вкладке «Запросы» в разделе «Запросы и расход»",

      "policy.title": "Политика шлюза",
      "policy.serverTag": "Сервер",
      "policy.scheduleMode": "Режим планирования",
      "policy.roundRobin": "Липкий Round-Robin (с прокси)",
      "policy.singleActive": "Один активный (прямой IP)",
      "policy.scheduleHint": "Распределение с прокси или изоляция на прямом IP",
      "policy.scheduleTip": "Используйте липкий Round-Robin, если у каждого аккаунта свой прокси. На одном прямом IP лучше выбирать «Один активный» с охлаждением перед переключением.",
      "policy.switchCool": "Пауза смены (с)",
      "policy.switchCoolHint": "Окно тишины после переключения аккаунта",
      "policy.switchCoolTip": "Задержка перед переключением на другой аккаунт в режиме «Один активный». Рекомендуется 60–300с для прямого подключения.",
      "policy.conc": "Параллельность / аккаунт",
      "policy.concHint": "Диапазон 1..10; по умолчанию 3, лишние в очередь",
      "policy.concTip": "Максимум одновременных запросов на один аккаунт. По умолчанию 3 для баланса скорости и стабильности; лишние запросы ждут в очереди вместо ошибки 503.",
      "policy.queueWait": "Таймаут очереди (с)",
      "policy.queueWaitHint": "Диапазон 0..300; 0 отключает очередь",
      "policy.queueWaitTip": "Максимум секунд ожидания в FIFO-очереди при занятых слотах. При таймауте или переполнении возвращается 429 + Retry-After.",
      "policy.queueMax": "Макс. размер очереди",
      "policy.queueMaxHint": "Диапазон 0..200; защита от накопления",
      "policy.queueMaxTip": "Максимум запросов в очереди на регион. Сверх лимита сразу возвращается 429; 0 отключает очередь.",
      "policy.hold": "Пауза риска (с)",
      "policy.holdHint": "Глобальная пауза при срабатывании 11140",
      "policy.holdTip": "При получении 11140 отключает аккаунт и ставит на паузу регион (cn или intl), чтобы избежать каскадной блокировки. Значение 0 отключает только проблемный аккаунт.",
      "policy.deviceTokenFile": "Файл токена устройства (X-Device-Token)",
      "policy.deviceTokenTitle": "Токен устройства (X-Device-Token)",
      "policy.goFeeders": "Настроить",
      "policy.deviceTokenPlaceholder": "/turing-token/device-token.txt (пусто — выкл)",
      "policy.deviceTokenTip": "Абсолютный путь к однострочному файлу токена или каталогу по аккаунтам (<= 128KB), либо отправка через PUT /api/admin/device-token. Автоперезагрузка каждые 5с, для CN включено по умолчанию.",
      "policy.deviceTokenReload": "Перечитать",
      "policy.deviceTokenIntl": "Включить и для Intl (по умолчанию выкл)",
      "policy.deviceTokenUnconfigured": "Не настроено",
      "policy.deviceTokenLoaded": "Загружен: {masked} ({len}B · {src} · TTL {ttl}s)",
      "policy.deviceTokenError": "Не загружен: {err}",
      "policy.deviceTokenReloaded": "Статус токена устройства обновлён",
      "policy.password": "Смена пароля администратора",
      "policy.passwordPlaceholder": "Новый пароль (мин. 8 симв., пусто — без изменений)",
      "policy.saveHint": "Применяется сразу; смена пароля завершит другие сессии",
      "policy.saveBtn": "Сохранить",
      "policy.saved": "Политика шлюза сохранена",

      "client.title": "Подключение клиента",
      "client.copyBaseAria": "Копировать Base URL",
      "client.specLabel": "Спецификация CLI 2.192.0",
      "client.specTls": "Изоляция TLS",
      "client.curlLabel": "Команда быстрой проверки",
      "client.copyCurlAria": "Копировать команду cURL",

      "keys.namePlaceholder": "Имя, напр. Zcode / Hermes",
      "keys.createBtn": "Создать ключ",
      "keys.empty": "API-ключей пока нет.",
      "keys.created": "API-ключ создан",
      "keys.copyAria": "Копировать API-ключ",
      "keys.toggleAria": "Переключить API-ключ",
      "keys.deleteTitle": "Удалить API-ключ",
      "keys.deleteConfirm": "Клиенты с этим ключом сразу потеряют доступ.",
      "keys.deleted": "API-ключ удалён",

      "proxies.title": "Прокси-слоты",
      "proxies.hintTag": "Поддерживается {uid}",
      "proxies.namePlaceholder": "Метка, напр. GZ-Home-1",
      "proxies.namePlaceholderShort": "напр. GZ-Home-1",
      "proxies.urlPlaceholder": "http://user:pass@host:port или socks5h://host:port",
      "proxies.addBtn": "Добавить",
      "proxies.empty": "Прокси-слотов пока нет (прямой выход). По возможности привяжите отдельный выход каждому аккаунту.",
      "proxies.added": "Прокси-слот добавлен",
      "proxies.updated": "Прокси-слот обновлён",
      "proxies.enabled": "Прокси-слот включён",
      "proxies.disabled": "Прокси-слот отключён",
      "proxies.testOk": "Прокси OK: {ip}",
      "proxies.probeOk": "Внешний IP {ip} · {ms}мс",
      "proxies.probeErr": "Ошибка проверки: {msg}",
      "proxies.toggleAria": "Переключить прокси-слот {name}",
      "proxies.deleteTitle": "Удалить прокси-слот",
      "proxies.deleteConfirm": "Аккаунты на этом слоте перейдут на прямой выход.",
      "proxies.deleted": "Прокси-слот удалён",

      "models.title": "Доступные модели (CN)",
      "models.searchPlaceholder": "Поиск по ID или названию",
      "models.freeOnly": "Только бесплатные",
      "models.colId": "ID модели (клик — копировать)",
      "models.colName": "Название",
      "models.colCredits": "Коэфф.",
      "models.colContext": "Контекст",
      "models.colCaps": "Возможности",
      "models.empty": "Нет доступных моделей.",
      "models.emptyFiltered": "Подходящие модели не найдены.",
      "models.freeBadge": "Бесплатно",
      "models.capReasoning": "Рассуждение",
      "models.capVision": "Зрение",
      "models.copyTitle": "Нажмите, чтобы скопировать ID модели",
      "models.note": "Синхронизировано с официальным снимком CN /v3/config (бесплатные x0.00 и платные множители). Доступность зависит от тарифа аккаунта.",

      "drawer.aria": "Инспектор аккаунта",
      "drawer.title": "Инспектор аккаунта",
      "drawer.closeAria": "Закрыть панель",
      "drawer.testBtn": "Тест чата",
      "drawer.refreshTokenBtn": "Обновить токен",
      "drawer.creditsBtn": "Кредиты (не CLI)",
      "drawer.creditsTitle": "Официальный CLI 2.192.0 не содержит этот эндпоинт. Избегайте частых ручных вызовов.",
      "drawer.creditsTitleCli": "Внимание: аккаунт из канала CLI. Официальный CLI 2.192.0 не имеет запроса баланса — ручной вызов несёт риск блокировки.",
      "drawer.unbanBtn": "Снять блок",
      "drawer.proxySlot": "Назначенный прокси-слот",
      "drawer.proxySlotDirect": "Напрямую (без слота)",
      "drawer.proxyUrl": "Личный URL прокси (перекрывает слот)",
      "drawer.priority": "Приоритет (-100..100, по умолчанию 0)",
      "drawer.priorityHint": "Большее число выбирается раньше; при равенстве — по режиму",
      "drawer.note": "Заметка",
      "drawer.notePlaceholder": "Клиент / партия",
      "drawer.headerPreview": "Предпросмотр заголовков CLI 2.192.0",
      "drawer.lifecycleTitle": "Жизненный цикл и диагностика",
      "drawer.profileTitle": "Учётные данные и профиль",
      "drawer.alertBanned": "Аккаунт заблокирован риск-контролем (11140)",
      "drawer.alertRevoked": "Refresh token отозван сервером",
      "drawer.alertError": "Последняя ошибка",
      "drawer.kvAddedAt": "Первый импорт",
      "drawer.kvLastImportedAt": "Последний реимпорт",
      "drawer.kvUpdatedAt": "Обновлено",
      "drawer.kvExpiresAt": "Истекает токен",
      "drawer.kvLastRefreshedAt": "Последнее обновление",
      "drawer.kvRevokedAt": "Отозван в",
      "drawer.kvBannedAt": "Заблокирован в",
      "drawer.kvLastSuccessAt": "Последний успех",
      "drawer.kvLastErrorAt": "Последняя ошибка",
      "drawer.kvCredits": "Детали кредитов",
      "drawer.usageTitle": "Расход токенов",
      "drawer.usage24h": "24ч",
      "drawer.usage7d": "7д",
      "drawer.usageAll": "Все",
      "drawer.usageTotalTokens": "Всего токенов",
      "drawer.usageInputOutput": "Вход / Выход",
      "drawer.usageCacheHit": "Кэш",
      "drawer.usageRequests": "Запросы",
      "drawer.usageLoading": "Загрузка…",
      "drawer.usageEmpty": "Запросов за период нет",
      "drawer.usageLoadErr": "Ошибка загрузки",
      "drawer.usageAvgTtft": "TTFT {ms}мс",
      "drawer.usageReqSub": "{rate}% ОК",
      "drawer.usageModelReqs": "{n} запр.",
      "drawer.usagePeak": "Пик {val}",
      "drawer.kvCreditsRemain": "Остаток",
      "drawer.kvCreditsUsed": "Использ.",
      "drawer.kvCreditsSize": "Всего",
      "drawer.creditsTotalUnknownNote": "Только снимок остатка при импорте; общий лимит и расход не указаны.",
      "drawer.creditsTotalUnknownShort": "итог неизвестен",
      "drawer.kvCreditsAt": "Кредиты обновлены",
      "drawer.kvBalanceUntil": "Пауза баланса до",
      "drawer.kvCooldowns": "Охлаждение моделей",
      "drawer.kvInflight": "В работе",
      "drawer.kvHasRefresh": "Refresh Token",
      "drawer.kvHasDevice": "Device Token",
      "drawer.kvClient": "Версия клиента",
      "drawer.kvAuthChannel": "Канал авторизации",
      "drawer.kvTuringChannel": "Канал Turing",
      "drawer.kvPlatform": "ОС / Архит.",
      "drawer.kvDevice": "Device ID / Имя",
      "drawer.kvEnterprise": "Enterprise ID",
      "drawer.kvProtocolRev": "Ревизия протокола",
      "drawer.kvYes": "Есть",
      "drawer.kvNo": "Нет",
      "drawer.kvPaid": "Платный",
      "drawer.kvFree": "Бесплатный",
      "drawer.relJustNow": "только что",
      "drawer.relMinAgo": "{n} мин назад",
      "drawer.relHourAgo": "{n} ч назад",
      "drawer.relDayAgo": "{n} дн назад",
      "drawer.relSecLeft": "ост. {n} с",
      "drawer.relMinLeft": "ост. {n} мин",
      "drawer.relHourLeft": "ост. {n} ч",
      "drawer.relDayLeft": "ост. {n} дн",
      "drawer.relExpiredAgo": "истёк {s}",
      "drawer.saved": "Настройки аккаунта сохранены",
      "drawer.tokenRefreshed": "Токен обновлён",
      "drawer.creditsConfirm": "Официальный CodeBuddy CLI 2.192.0 не включает запрос баланса. Частые вызовы повышают риск. Запросить один раз?",
      "drawer.creditsCliWarnTitle": "Предупреждение для аккаунта CLI",
      "drawer.creditsCliBannerTitle": "Высокий риск · Источник: {channel}",
      "drawer.creditsCliBannerBody": "Этот аккаунт получен через канал CLI. Официальный клиент CodeBuddy CLI 2.192.0 не содержит эндпоинта проверки баланса. Ручной запрос кредитов обращается к не-CLI API биллинга, нарушая чистоту поведения CLI, что может вызвать лимиты, срабатывание риск-контроля или отзыв/бан токена. В обычном чате при 402/14018 выполняется автосмена аккаунта, а на ручной запрос действует пауза 10 мин.",
      "drawer.creditsCliConfirm": "Всё равно выполнить один ручной запрос баланса для этого аккаунта CLI?",
      "drawer.creditsCliConfirmBtn": "Понимаю риск, запросить",
      "drawer.creditsResult": "Остаток кредитов: {n}",
      "drawer.probeOk": "Успешно · {model} · {ms}мс · {reply}",
      "drawer.probeToast": "Тест чата CLI пройден",
      "drawer.probeFail": "Ошибка теста: {msg}",
      "drawer.unbanTitle": "Снятие метки блокировки",
      "drawer.unbanConfirm": "Убедитесь, что аккаунт разблокирован на стороне сервиса, прежде чем возвращать его в работу?",
      "drawer.unbanned": "Блокировка снята",
      "drawer.deleteTitle": "Удалить аккаунт",
      "drawer.deleteConfirm": "Удалить {uid} с этого узла?",
      "drawer.deleted": "Аккаунт удалён",

      "import.title": "Импорт аккаунтов JSON",
      "import.dropZone": "Нажмите, чтобы выбрать JSON, или перетащите сюда",
      "import.placeholder": "Вставьте JSON аккаунта (объект или массив)",
      "import.submit": "Импортировать",
      "import.emptyErr": "Сначала вставьте или выберите JSON-файл",
      "import.done": "Импортировано: добавлено {added}, обновлено {updated}",
      "import.autoBound": " (автопривязано источников: {n})",

      "feeders.importBtn": "Импорт списком",
      "feeders.importTitle": "Массовый импорт источников",
      "feeders.importHint": "Вставьте JSON из account-oauth-hub («Export Proxy Config»). Совпадающие имена обновятся с сохранением привязок.",
      "feeders.importDropZone": "Нажмите, чтобы выбрать JSON, или перетащите сюда",
      "feeders.importSubmit": "Импортировать",
      "feeders.importEmptyErr": "Сначала вставьте или выберите JSON с источниками",
      "feeders.importDone": "Импортировано: добавлено {added}, обновлено {updated}",
      "feeders.title": "Источники токенов устройства",
      "feeders.summaryDefault": "Не настроено · По умолчанию только CN",
      "feeders.summaryEmpty": "Источники не добавлены · Нажмите «Добавить»",
      "feeders.summaryConfigured": "Настроено источников: {total} (готово: {ready})",
      "feeders.summaryDefaultSuffix": " · По умолчанию: {name}",
      "feeders.summaryFallback": "Используется {src}: {masked} ({len}B)",
      "feeders.summaryNotReady": "Не готово: {err}",
      "feeders.checkAll": "Проверить все",
      "feeders.addBtn": "Добавить",
      "feeders.empty": "Источников пока нет. Нажмите «Добавить» справа вверху.",
      "feeders.emptyFiltered": "Нет источников по текущему поиску или фильтру.",
      "feeders.searchPlaceholder": "Поиск по имени, URL или аккаунту",
      "feeders.filterAria": "Фильтр по статусу",
      "feeders.filterAll": "Все",
      "feeders.filterReady": "Готовы",
      "feeders.filterError": "Ошибки",
      "feeders.filterDisabled": "Выкл",
      "feeders.showMore": "Показать ещё ({count})",
      "feeders.accountSearchPlaceholder": "Поиск по имени, email или UID",
      "feeders.accountNoMatch": "Аккаунты не найдены",
      "feeders.pickedCount": "Выбрано: {n}",
      "feeders.clearPicked": "Очистить",
      "feeders.boundToOther": "Привязан к {name}",
      "feeders.guideTitle": "Инструкция и частые вопросы",
      "feeders.guideDeployTitle": "Где размещать",
      "feeders.guideDeployHtml": "Любой сервер с <code>ops/turing-feeder</code> или официальным SDK, не обязательно рядом со шлюзом. Задайте <code>FEEDER_HTTP_PORT</code> и <code>FEEDER_API_KEY</code> и укажите HTTP-адрес.",
      "feeders.guideMultiTitle": "Несколько профилей в контейнере",
      "feeders.guideMultiHtml": "Задайте <code>WINE_PROFILES=1,2,3</code>, чтобы получать токены через <code>/token/1</code>, <code>/token/2</code> и т. д. (<code>/tokens</code> — список).",
      "feeders.guideDiffTitle": "Токен каждый раз разный",
      "feeders.guideDiffText": "Официальный SDK добавляет метку времени и случайный шифртекст: разная строка ≠ другой отпечаток устройства. Шлюз кэширует запросы на 60с.",
      "feeders.advancedTitle": "Дополнительно / Резервный режим",
      "feeders.fallbackFile": "Резервный локальный файл или каталог",
      "feeders.enableIntl": "Включить токен устройства и для Intl",
      "feeders.pushCmdLabel": "Команда обратной отправки",
      "feeders.copyPushAria": "Копировать команду отправки",
      "feeders.pushCurlTemplate": "curl -X PUT {origin}/api/admin/device-token/accounts/<ACCOUNT_UID> -H \"Authorization: Bearer <YOUR_API_KEY>\" -H \"Content-Type: application/json\" -d '{\"token\":\"v3:...\",\"ttl_seconds\":600}'",
      "feeders.modeFileShort": "Файл",
      "feeders.hasKey": " · Ключ задан",
      "feeders.noKey": " · Без ключа",
      "feeders.statusPending": "Ожидает проверки",
      "feeders.statusDisabled": "Отключён",
      "feeders.bindAccounts": "Аккаунты: {list}",
      "feeders.bindPrefixes": "Префиксы: {list}",
      "feeders.bindDefault": "По умолчанию для непривязанных",
      "feeders.bindNone": "Аккаунты не привязаны",
      "feeders.defaultTag": "По умолч.",
      "feeders.listSep": ", ",
      "feeders.toggleAria": "Переключить {name}",
      "feeders.noAccountsHint": "Аккаунты ещё не импортированы. Можно сохранить источник и назначить его по умолчанию.",
      "feeders.modalAddTitle": "Добавить источник",
      "feeders.modalEditTitle": "Изменить источник · {name}",
      "feeders.fieldName": "Имя",
      "feeders.namePlaceholder": "напр. aliyun-1",
      "feeders.fieldMode": "Способ получения",
      "feeders.modeHttp": "HTTP-адрес",
      "feeders.modeFile": "Локальный файл",
      "feeders.fieldUrl": "Адрес интерфейса",
      "feeders.urlHintHtml": "Поддерживает <code>/token</code> и <code>/token/1</code>; кэш 60с",
      "feeders.fieldApiKey": "Ключ доступа (необязательно)",
      "feeders.apiKeyPlaceholder": "Оставьте пустым, если ключ не нужен",
      "feeders.apiKeySavedPlaceholder": "Ключ сохранён (пусто — не менять)",
      "feeders.clearApiKey": "Очистить сохранённый ключ",
      "feeders.fieldPath": "Путь к файлу токена",
      "feeders.fieldBindAccounts": "Привязанные аккаунты",
      "feeders.fieldPrefixes": "Префиксы UID (необязательно)",
      "feeders.prefixesPlaceholder": "Через запятую, напр. grp-a-, vip-",
      "feeders.fieldSetDefault": "Сделать источником по умолчанию",
      "feeders.testConnBtn": "Проверить",
      "feeders.saveAndTestBtn": "Сохранить и проверить",
      "feeders.checkAllDone": "Все источники проверены",
      "feeders.advancedSaved": "Резервные настройки сохранены",
      "feeders.intlUpdated": "Переключатель Intl обновлён",
      "feeders.testSuccess": "Успешно: {masked} ({len}B{lat})",
      "feeders.testFail": "Ошибка подключения: {err}",
      "feeders.testNoToken": "Действительный токен не получен",
      "feeders.errNoName": "Укажите имя",
      "feeders.errNoUrl": "Укажите HTTP-адрес",
      "feeders.errNoPath": "Укажите абсолютный путь к файлу",
      "feeders.savedAndOk": "Сохранено и доступно: {name}",
      "feeders.savedTestFail": "Сохранено, но проверка не удалась: {err}",
      "feeders.savedOnly": "Сохранено: {name}",
      "feeders.rowTestOk": "{name} доступен",
      "feeders.rowTestFail": "Ошибка проверки {name}: {err}",
      "feeders.unknownErr": "Неизвестная ошибка",
      "feeders.setDefault": "По умолчанию",
      "feeders.setDefaultDone": "{name} назначен по умолчанию",
      "feeders.deleteTitle": "Удалить источник «{name}»?",
      "feeders.deleteConfirm": "Привязанные аккаунты перейдут на источник по умолчанию или останутся без токена.",
      "feeders.deleted": "Удалён {name}",
      "feeders.enabledToast": "{name} включён",
      "feeders.disabledToast": "{name} отключён",

      "drawer.openUsage": "Полная статистика →",
      "editProxy.title": "Изменить прокси-слот",
      "editProxy.name": "Метка",
      "editProxy.url": "URL прокси (поддерживается {uid})",
      "editProxy.save": "Сохранить",

      "usage.title": "Статистика использования",
      "usage.desc": "Расход токенов, попадания в кэш, тренды и задержки по аккаунтам и моделям",
      "usage.refreshAria": "Обновить статистику",
      "usage.range30d": "30д",
      "usage.filterAccountAria": "Фильтр по аккаунту",
      "usage.filterModelAria": "Фильтр по модели",
      "usage.allAccounts": "Все аккаунты",
      "usage.allModels": "Все модели",
      "usage.resetFilters": "Сбросить",
      "usage.statTokens": "Всего токенов",
      "usage.statLatency": "Задержка P50",
      "usage.statCredits": "Потрачено кредитов",
      "usage.colCredits": "Кредиты (потрачено / остаток)",
      "usage.colCreditsUsed": "потрачено",
      "usage.sortCredits": "По потраченным кредитам",
      "usage.metricCredits": "Кредиты",
      "usage.statCreditsHint": "{n} платных запросов · в среднем {avg} кр/зап",
      "usage.statCreditsNone": "Нет запросов с кредитами за период",
      "usage.statCreditsZero": "Бесплатные модели, кредиты не списываются",
      "usage.legendCredits": "Кредиты",
      "usage.tooltipCredits": "Кредиты",
      "usage.tooltipCreditReqs": "Платные запросы",
      "usage.latencyHint": "P95 {p95}мс · Ср. TTFT {ttft}мс",
      "usage.latencyHintNoTtft": "P95 {p95}мс · Пик {max}мс",
      "usage.trendTitle": "Тренд расхода и задержек",
      "usage.granHour": "По часам · CST",
      "usage.granDay": "По дням · CST",
      "usage.metricAria": "Метрика графика",
      "usage.metricTokens": "Токены",
      "usage.metricRequests": "Вызовы",
      "usage.metricLatency": "Задержка",
      "usage.legendInput": "Вход (без кэша)",
      "usage.legendCache": "Из кэша",
      "usage.legendOutput": "Выход",
      "usage.legendOk": "Успешные",
      "usage.legendErr": "Ошибки",
      "usage.legendCacheRate": "Кэш %",
      "usage.legendP50": "P50",
      "usage.legendP95": "P95",
      "usage.legendTtft": "TTFT",
      "usage.accountRankTitle": "Рейтинг аккаунтов",
      "usage.rankByAria": "Сортировка рейтинга",
      "usage.rankTokens": "Токены",
      "usage.rankRequests": "Вызовы",
      "usage.rankErrors": "Ошибки",
      "usage.rankShowMore": "Показать ещё {n}",
      "usage.rankCollapse": "Свернуть",
      "usage.modelDistTitle": "Доли моделей",
      "usage.tokenMixTitle": "Состав токенов",
      "usage.healthMixTitle": "Коды ответов и stream",
      "usage.streamShare": "Stream {pct}%",
      "usage.mixInput": "Вход (без кэша)",
      "usage.mixCache": "Из кэша",
      "usage.mixOutput": "Выход",
      "usage.mixReasoning": "Рассуждения",
      "usage.detailTabsAria": "Детализация",
      "usage.tabAccounts": "По аккаунтам",
      "usage.tabModels": "По моделям",
      "usage.searchPlaceholder": "Поиск аккаунта / модели",
      "usage.sortAria": "Сортировка",
      "usage.sortTokens": "По токенам",
      "usage.sortRequests": "По вызовам",
      "usage.sortErrors": "По ошибкам",
      "usage.sortCache": "По кэшу %",
      "usage.sortLatency": "По P50",
      "usage.colReqSuccess": "Вызовы / ОК%",
      "usage.colTokens": "Токены",
      "usage.colLatencyP": "Задержка (P50 / P95)",
      "usage.colTtft": "Ср. TTFT",
      "usage.colAction": "Действие",
      "usage.pageTitle": "Запросы и расход",
      "usage.pageDesc": "Статистика расхода токенов, кэш, задержки и журнал последних запросов",
      "usage.viewTabsAria": "Разделы запросов и расхода",
      "usage.tabOverview": "Статистика",
      "usage.tabRequests": "Запросы",
      "usage.actionFilter": "Фильтр",
      "usage.actionLogs": "Логи",
      "usage.actionClearFilter": "Снять",
      "usage.emptyChart": "Нет данных для графика по выбранным фильтрам",
      "usage.emptyData": "Нет данных за выбранный период",
      "usage.topModel": "Осн. {model}",
      "usage.ttReqs": "Вызовы / Ошибки",
      "usage.ttCacheRate": "Попадание в кэш",
      "usage.ttTotalTok": "Всего токенов",
      "usage.ttAvg": "Ср. задержка",
      "usage.ttLatencyUnit": "мс",
      "usage.errCount": "{n} ош.",
      "usage.reqCount": "{n} выз.",
      "usage.retainedHint": "В пуле {n} записей",
      "usage.statusCode": "HTTP {code}",
      "usage.activeFilterTag": "Фильтр",
    },
  };

  const SUPPORTED_LANGS = ["zh-CN", "en", "ru"];
  const LANG_LABELS = { "zh-CN": "中文", en: "EN", ru: "RU" };

  function detectDefaultLang() {
    const saved = getPref("lang");
    if (SUPPORTED_LANGS.includes(saved)) return saved;
    const raw = (Array.isArray(navigator.languages) && navigator.languages.length
      ? navigator.languages[0]
      : navigator.language) || "";
    const sys = String(raw).trim().toLowerCase();
    if (sys.startsWith("zh")) return "zh-CN";
    if (sys.startsWith("ru")) return "ru";
    return "en";
  }

  function loadRefreshSec() {
    const raw = getPref("log_refresh");
    if (raw === null) return 5;
    const n = Number(raw);
    return [0, 2, 5, 10, 30].includes(n) ? n : 5;
  }

  const state = {
    lang: detectDefaultLang(),
    view: "accounts",
    accessTab: getPref("access_tab") || "general",
    statsRange: getPref("stats_range") || "24h",
    stats: null,
    usageViewTab: getPref("usage_view_tab") === "requests" ? "requests" : "overview",
    usageRange: getPref("usage_range") || "24h",
    usageUID: "",
    usageModel: "",
    usageMetric: getPref("usage_metric") || "tokens",
    usageRankBy: "tokens",
    usageRankExpanded: false,
    usageDetailTab: getPref("usage_detail_tab") || "accounts",
    usageDetailSort: "tokens",
    usageDetailSearch: "",
    usageStats: null,
    usageReqSeq: 0,
    usageInFlight: false,
    accounts: [],
    requests: [],
    requestsTotal: 0,
    requestsRetained: 0,
    requestsMaxLogs: 10000,
    reqPage: 1,
    reqLimit: Number(getPref("req_limit") || 100) || 100,
    reqStatus: "",
    reqQuery: "",
    reqSearchTimer: null,
    proxies: [],
    proxyProbes: {},
    deviceTokenFeeders: [],
    defaultFeeder: "",
    feederTests: {},
    editingFeederName: null,
    feederMode: "http",
    feederSearch: "",
    feederStatusFilter: "all",
    feederLimit: 20,
    feederAccountSearch: "",
    feederSelectedUIDs: new Set(),
    editingProxyId: null,
    models: [],
    keys: [],
    overview: {},
    selectedUID: null,
    drawerUsageRange: "24h",
    drawerUsageReqSeq: 0,
    confirmResolve: null,
    logRefreshSec: loadRefreshSec(),
    logLastNonZeroSec: 5,
    logTimer: null,
    logInFlight: false,
    logLastUpdatedAt: 0,
    logLastError: "",
    overviewTimer: null,
    overviewInFlight: false,
    updateStatus: null,
    updatePollTimer: null,
    updateReconnecting: false,
  };
  if (state.logRefreshSec > 0) state.logLastNonZeroSec = state.logRefreshSec;

  const ICONS = {
    copy: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><rect x="9" y="9" width="13" height="13" rx="2"/><path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"/></svg>',
    check: '<svg class="icon-swap-in" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5"><path class="check-draw" d="M5 12.5 10 17.5 19 7"/></svg>',
    sun: '<svg class="theme-spin" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="12" cy="12" r="4"/><path d="M12 2v2m0 16v2M4.93 4.93l1.41 1.41m11.32 11.32 1.41 1.41M2 12h2m16 0h2M4.93 19.07l1.41-1.41m11.32-11.32 1.41-1.41"/></svg>',
    moon: '<svg class="theme-spin" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M12 3a6 6 0 0 0 9 9 9 9 0 1 1-9-9Z"/></svg>',
    more: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><circle cx="12" cy="12" r="1"/><circle cx="19" cy="12" r="1"/><circle cx="5" cy="12" r="1"/></svg>',
  };

  function t(key, vars = {}) {
    const dict = I18N[state.lang] || I18N.en;
    let str = dict[key] ?? I18N.en[key] ?? I18N["zh-CN"][key] ?? key;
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

  function fmtMonthDayTime(epoch) {
    if (!epoch) return "—";
    const d = new Date(epoch * 1000);
    const pad = (n) => String(n).padStart(2, "0");
    const hm = `${pad(d.getHours())}:${pad(d.getMinutes())}`;
    if (state.lang === "en") {
      const m = d.toLocaleString("en-US", { month: "short" });
      return `${m} ${d.getDate()} ${hm}`;
    }
    if (state.lang === "ru") {
      return `${pad(d.getDate())}.${pad(d.getMonth() + 1)} ${hm}`;
    }
    return `${d.getMonth() + 1}月${d.getDate()}日 ${hm}`;
  }

  function normalizeCooldownDetails(acc, nowSec) {
    if (Array.isArray(acc.modelCooldownDetails) && acc.modelCooldownDetails.length) {
      return acc.modelCooldownDetails.filter((item) => item && item.resetAt > nowSec);
    }
    return Object.entries(acc.modelCooldowns || {})
      .filter(([, ts]) => ts > nowSec)
      .map(([model, resetAt]) => ({ model, resetAt }))
      .sort((a, b) => a.resetAt - b.resetAt);
  }

  function formatCooldownLine(item) {
    const tag = item.code ? t("accounts.rateLimitTagCode", { code: item.code }) : t("accounts.rateLimitTag");
    return t("accounts.pausedModel", {
      model: item.model,
      tag,
      time: fmtMonthDayTime(item.resetAt),
    });
  }

  function formatCooldownTip(item) {
    const parts = [formatCooldownLine(item), t("accounts.otherModelsOk")];
    if (item.hitAt) parts.push(t("accounts.rateLimitHitAt", { time: fmtDateTimeFull(item.hitAt) }));
    if (item.reason) parts.push(item.reason);
    return parts.join(" · ");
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
    if (diff < 60) return t("drawer.relSecLeft", { n: diff });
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
    const loc = state.lang === "ru" ? "ru-RU" : (state.lang === "en" ? "en-US" : "zh-CN");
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
    const res = await fetch(apiUrl(url), {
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
  function applyLang(lang, persist = false) {
    state.lang = SUPPORTED_LANGS.includes(lang) ? lang : "en";
    if (persist) setPref("lang", state.lang);
    document.documentElement.lang = state.lang;

    $$("[data-i18n]").forEach((el) => {
      const k = el.getAttribute("data-i18n");
      if (k) el.textContent = t(k);
    });
    $$("[data-i18n-html]").forEach((el) => {
      const k = el.getAttribute("data-i18n-html");
      if (k) el.innerHTML = t(k);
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
    if (langLabel) langLabel.textContent = LANG_LABELS[state.lang];
    const loginLangLabel = $("#loginLangLabel");
    if (loginLangLabel) {
      const nextLang = SUPPORTED_LANGS[(SUPPORTED_LANGS.indexOf(state.lang) + 1) % SUPPORTED_LANGS.length];
      loginLangLabel.textContent = LANG_LABELS[nextLang];
    }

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
    renderUsage();
    renderKeys();
    renderProxies();
    renderModels();
    renderFeeders();
    if (state.overview && state.overview.deviceTokenStatus) {
      renderDeviceTokenStatus(state.overview.deviceTokenStatus);
    }
    renderFeederPushCurl();
    renderAboutLinks();
    renderUpdateProxyOptions();
    renderUpdatePanel();
    renderLogRefreshUI();
    syncAllCustomSelects();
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
    const idx = SUPPORTED_LANGS.indexOf(state.lang);
    const nextLang = SUPPORTED_LANGS[(idx + 1) % SUPPORTED_LANGS.length];
    applyLang(nextLang, true);
  }

  /* Theme */
  function applyTheme(theme) {
    const tt = theme === "dark" ? "dark" : "light";
    document.documentElement.setAttribute("data-theme", tt);
    setPref("theme", tt);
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
    repo: "https://github.com/hey-yx/workbuddy2api-pure",
    workbuddyManager: "https://github.com/ithtelab/workbuddy-manager",
  };

  /* Access Sub-tabs */
  function renderAboutLinks() {
    const slots = [
      ["aboutRepoLink", ABOUT_LINKS.repo],
      ["aboutRefUiLink", ABOUT_LINKS.workbuddyManager],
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
    const valid = ["general", "feeders", "access", "proxies", "models", "about"].includes(tab) ? tab : "general";
    state.accessTab = valid;
    setPref("access_tab", valid);
    $$(".config-tab").forEach((b) => {
      const active = b.dataset.configTab === valid;
      b.classList.toggle("is-active", active);
      b.setAttribute("aria-selected", active ? "true" : "false");
    });
    $$(".config-pane").forEach((p) => {
      p.hidden = p.dataset.configPane !== valid;
    });
    if (valid === "about") {
      renderAboutLinks();
      loadUpdateStatus();
    }
  }

  function setUsageViewTab(tab) {
    const valid = tab === "requests" ? "requests" : "overview";
    state.usageViewTab = valid;
    setPref("usage_view_tab", valid);
    hideUsageTooltip();
    $$("[data-usage-view-tab]").forEach((b) => {
      const active = b.dataset.usageViewTab === valid;
      b.classList.toggle("is-active", active);
      b.setAttribute("aria-selected", active ? "true" : "false");
    });
    $$("[data-usage-view-pane]").forEach((p) => {
      p.hidden = p.dataset.usageViewPane !== valid;
    });
    const isReq = valid === "requests";
    if ($("#usageRetainedHint")) $("#usageRetainedHint").hidden = isReq;
    if ($("#btnRefreshUsage")) $("#btnRefreshUsage").hidden = isReq;
    if ($("#reqLastUpdated")) $("#reqLastUpdated").hidden = !isReq;
    if ($("#btnRefreshLogs")) $("#btnRefreshLogs").hidden = !isReq;
    if ($("#btnClearLogs")) $("#btnClearLogs").hidden = !isReq;
    if (state.view === "usage") {
      if (isReq) {
        loadRequests({ silent: true });
        syncLogAutoRefresh();
      } else {
        stopLogAutoRefresh();
        renderUsage();
        loadUsage({ silent: true });
      }
    } else {
      stopLogAutoRefresh();
    }
  }

  /* Navigation */
  function setView(view) {
    let targetSubTab = null;
    if (view === "requests") {
      view = "usage";
      targetSubTab = "requests";
    }
    const valid = ["accounts", "usage", "access"].includes(view) ? view : "accounts";
    state.view = valid;
    location.hash = valid;
    setPref("view", valid);
    hideUsageTooltip();
    $$(".dock-item[data-view], .dock-menu-item[data-view]").forEach((b) => b.classList.toggle("is-active", b.dataset.view === valid));
    $("#viewAccounts").hidden = valid !== "accounts";
    $("#viewUsage").hidden = valid !== "usage";
    $("#viewAccess").hidden = valid !== "access";
    setMobileMenu(false);
    requestAnimationFrame(updateDockIndicator);
    if (valid === "usage") {
      setUsageViewTab(targetSubTab || state.usageViewTab || "overview");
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
    if (prefSel) {
      prefSel.value = String(sec);
      syncCustomSelect(prefSel);
    }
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
      state.view === "usage" &&
      state.usageViewTab === "requests" &&
      state.logRefreshSec > 0 &&
      !document.hidden &&
      !$("#appShell").hidden;
    if (shouldRun) {
      state.logTimer = setInterval(() => {
        if (state.view === "usage" && state.usageViewTab === "requests" && !document.hidden && !$("#appShell").hidden) {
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
    setPref("log_refresh", String(valid));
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
    const base = `${location.origin}${BASE_PATH}/v1`;
    $("#accessBaseUrl").textContent = base;
    const curl = $("#accessCurlSnippet");
    if (curl) curl.textContent = `curl ${base}/models -H "Authorization: Bearer sk-ccp-..."`;
    renderFeederPushCurl();
    syncOverviewAutoRefresh();
  }

  function renderFeederPushCurl() {
    const pushCurl = $("#feederPushCurl");
    if (pushCurl) {
      pushCurl.textContent = t("feeders.pushCurlTemplate", { origin: `${location.origin}${BASE_PATH}` });
    }
  }

  function buildRequestsURL() {
    const params = new URLSearchParams();
    params.set("limit", String(state.reqLimit || 100));
    params.set("page", String(state.reqPage || 1));
    if (state.reqStatus) params.set("status", state.reqStatus);
    if (state.reqQuery) params.set("q", state.reqQuery);
    return `/api/admin/requests?${params.toString()}`;
  }

  function applyRequestsResponse(rq) {
    state.requests = rq.requests || [];
    state.requestsTotal = Number(rq.total ?? state.requests.length);
    state.requestsRetained = Number(rq.retained ?? state.requestsTotal);
    if (rq.maxLogs) state.requestsMaxLogs = Number(rq.maxLogs);
    const totalPages = Math.max(1, Math.ceil(state.requestsTotal / (state.reqLimit || 100)));
    if (state.reqPage > totalPages) state.reqPage = totalPages;
  }

  async function refreshAll() {
    try {
      const [ov, ac, pr, rq, st] = await Promise.all([
        api("/api/admin/overview"),
        api("/api/admin/accounts"),
        api("/api/admin/proxies"),
        api(buildRequestsURL()),
        api(`/api/admin/stats?range=${encodeURIComponent(state.statsRange)}`),
      ]);
      state.overview = ov;
      state.accounts = ac.accounts || [];
      state.proxies = pr.proxies || [];
      applyRequestsResponse(rq);
      state.stats = st;
      state.logLastUpdatedAt = Date.now();
      state.logLastError = "";
      renderOverview();
      renderAccounts();
      renderRequests();
      renderStats();
      if (state.view === "usage") {
        loadUsage({ silent: true });
      } else if (!state.usageUID && !state.usageModel && state.usageRange === state.statsRange) {
        state.usageStats = st;
        renderUsage();
      }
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
        api(buildRequestsURL()),
        api(`/api/admin/stats?range=${encodeURIComponent(state.statsRange)}`),
      ]);
      state.overview = ov;
      applyRequestsResponse(rq);
      state.stats = st;
      state.logLastUpdatedAt = Date.now();
      state.logLastError = "";
      renderOverview();
      renderAccounts();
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

  function buildUsageURL() {
    const params = new URLSearchParams();
    params.set("range", state.usageRange || "24h");
    if (state.usageUID) params.set("uid", state.usageUID);
    if (state.usageModel) params.set("model", state.usageModel);
    return `/api/admin/stats?${params.toString()}`;
  }

  async function loadUsage({ silent = false } = {}) {
    const seq = (state.usageReqSeq = (state.usageReqSeq || 0) + 1);
    state.usageInFlight = true;
    try {
      const [st, ac] = await Promise.all([
        api(buildUsageURL()),
        state.accounts.length ? Promise.resolve(null) : api("/api/admin/accounts"),
      ]);
      if (seq !== state.usageReqSeq) return;
      state.usageStats = st;
      if (ac && Array.isArray(ac.accounts)) {
        state.accounts = ac.accounts;
      }
      if (!state.usageUID && !state.usageModel && state.usageRange === state.statsRange) {
        state.stats = st;
      }
      renderUsage();
    } catch (e) {
      if (seq !== state.usageReqSeq) return;
      if (!silent) showToast(e.message, true);
    } finally {
      if (seq === state.usageReqSeq) state.usageInFlight = false;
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
      loadUpdateStatus();
    } catch (e) {
      showToast(e.message, true);
    }
  }

  /* Rendering */
  function renderOverview() {
    const ov = state.overview || {};
    $("#sidebarVer").textContent = `CLI ${ov.cliVersion || "2.192.0"}`;
    const badgeBtn = $("#updateBadgeBtn");
    const badgeLabel = $("#updateBadgeLabel");
    if (badgeBtn && badgeLabel) {
      const hasUpd = Boolean(ov.updateAvailable && ov.latestVersion);
      badgeBtn.hidden = !hasUpd;
      if (hasUpd) badgeLabel.textContent = `v${ov.latestVersion}`;
    }
    const aboutVer = $("#aboutAppVersion");
    if (aboutVer && ov.version) aboutVer.textContent = `v${ov.version}`;
    $("#metricReady").textContent = `${ov.accountsReady ?? 0} / ${ov.accountsTotal ?? 0}`;
    const readyHintEl = $("#metricReadyHint");
    if (readyHintEl) {
      const inflight = Number(ov.inflightTotal || 0);
      const queued = Number(ov.queuedTotal || 0);
      readyHintEl.textContent = (inflight > 0 || queued > 0)
        ? t("stat.liveBusy", { inflight, queued })
        : t("stat.readyHint");
    }
    $("#metricCredits").textContent = fmtNum(ov.totalCredits || 0);
    const poolBarWrap = $("#metricCreditsBarWrap");
    const poolBarFill = $("#metricCreditsBarFill");
    const poolHint = $("#metricCreditsHint");
    let poolRemain = 0;
    let poolSize = 0;
    let creditedCount = 0;
    let knownTotalCount = 0;
    state.accounts.forEach((a) => {
      const m = computeCreditsMetrics(a.credits);
      if (m) {
        creditedCount += 1;
        if (m.hasTotal) {
          knownTotalCount += 1;
          poolRemain += m.remain;
          poolSize += m.size;
        }
      }
    });
    if (poolBarWrap && poolBarFill && poolSize > 0 && knownTotalCount === creditedCount) {
      const poolPct = Math.max(0, Math.min(100, (poolRemain / poolSize) * 100));
      const poolTone = poolPct <= 10 ? "is-danger" : (poolPct <= 30 ? "is-warning" : "");
      poolBarWrap.hidden = false;
      poolBarFill.style.width = `${poolPct.toFixed(1)}%`;
      poolBarFill.className = "credit-bar-fill" + (poolTone ? ` ${poolTone}` : "");
      if (poolHint) {
        poolHint.textContent = t("stat.creditsPoolHint", {
          size: fmtNum(poolSize),
          pct: Math.round(poolPct),
        });
      }
    } else {
      if (poolBarWrap) poolBarWrap.hidden = true;
      if (poolHint) poolHint.textContent = t("stat.creditsHint");
    }
    $("#metricRequests").textContent = fmtNum(ov.requestsToday || 0);
    const errEl = $("#metricReqErr");
    errEl.textContent = ov.errorsToday ? t("stat.requestsErr", { n: ov.errorsToday }) : t("stat.requestsHint");
    errEl.className = "stat-hint" + (ov.errorsToday ? " is-danger" : "");
    $("#metricRisk").textContent = fmtNum(ov.accountsRisk || 0);
    const reqBadge = String(state.requestsRetained || state.requests.length);
    $("#navCountAccounts").textContent = String(ov.accountsTotal ?? 0);
    $("#navCountRequests").textContent = reqBadge;
    const tcReq = $("#usageTabCountRequests");
    if (tcReq) tcReq.textContent = reqBadge;
    const ma = $("#mobileCountAccounts");
    const mr = $("#mobileCountRequests");
    if (ma) ma.textContent = String(ov.accountsTotal ?? 0);
    if (mr) mr.textContent = reqBadge;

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
    const usageByUID = {};
    const statAccounts = (state.stats && Array.isArray(state.stats.byAccount)) ? state.stats.byAccount : [];
    statAccounts.forEach((row) => {
      if (row && row.uid) usageByUID[row.uid] = row;
    });
    tbody.innerHTML = rows.map((a) => {
      const sLabel = statusText(a.status);
      const u = usageByUID[a.uid];
      const tokenHTML = u && (u.requests > 0 || u.totalTokens > 0)
        ? `<div class="mono" style="font-size:13px">${esc(fmtCompact(u.totalTokens || 0))}</div><div class="cell-sub" style="max-width:none">${esc(t("accounts.tokensReqs", { n: u.requests || 0 }))}</div>`
        : `<span class="muted">—</span>`;
      const tokenTip = u && u.requests > 0
        ? t("accounts.tokensTip", {
          in: fmtCompact(u.promptTokens || 0),
          out: fmtCompact(u.completionTokens || 0),
          cache: Number(u.cacheHitRate || 0).toFixed(1),
          rate: Number(u.successRate || 0).toFixed(1),
        })
        : "";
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
      } else if (a.status === "cooling") {
        const cds = normalizeCooldownDetails(a, nowSec);
        if (cds.length) {
          const head = cds[0];
          const suffix = cds.length > 1 ? ` ${t("accounts.pausedMore", { n: cds.length - 1 })}` : "";
          const tag = head.code ? t("accounts.rateLimitTagCode", { code: head.code }) : t("accounts.rateLimitTag");
          const line2 = t("accounts.pausedCompact", { tag, time: fmtMonthDayTime(head.resetAt) });
          const tip = cds.map(formatCooldownTip).join("\n");
          statusSub = `<div class="cell-sub is-warning" title="${esc(tip)}">${esc(head.model + suffix)}</div>`
            + `<div class="cell-sub is-warning is-keep" title="${esc(tip)}">${esc(line2)}</div>`;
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
      let creditsHTML = "—";
      const cm = computeCreditsMetrics(a.credits);
      if (cm) {
        if (cm.hasTotal) {
          if (a.credits.updatedAt) {
            creditsTip = t("accounts.creditsDetailTip", {
              used: fmtNum(cm.used),
              size: fmtNum(cm.size),
              time: fmtTime(a.credits.updatedAt),
            });
          }
        } else {
          creditsTip = a.credits.updatedAt
            ? t("accounts.creditsRemainOnlyTip", {
              remain: fmtNum(cm.remain),
              time: fmtTime(a.credits.updatedAt),
            })
            : t("accounts.creditsRemainOnlyNoTime", {
              remain: fmtNum(cm.remain),
            });
        }
        const metaParts = [];
        if (cm.hasTotal) metaParts.push(`${Math.round(cm.pct)}%`);
        if (a.credits.updatedAt) metaParts.push(fmtTime(a.credits.updatedAt));
        const metaText = metaParts.join(" · ");
        if (cm.hasTotal) {
          const toneCls = cm.tone ? ` ${cm.tone}` : "";
          creditsHTML = `
            <div class="credit-cell">
              <div class="credit-cell-top">
                <span class="credit-remain${toneCls}">${esc(fmtNum(cm.remain))}</span>
                <span class="credit-size">/ ${esc(fmtNum(cm.size))}</span>
              </div>
              <div class="credit-bar">
                <div class="credit-bar-fill${toneCls}" style="width:${cm.pct.toFixed(1)}%"></div>
              </div>
              ${metaText ? `<div class="credit-cell-meta">${esc(metaText)}</div>` : ""}
            </div>`;
        } else {
          creditsHTML = `
            <div>${esc(fmtNum(cm.remain))}</div>
            ${a.credits.updatedAt ? `<div class="cell-sub" style="max-width:none">${esc(fmtTime(a.credits.updatedAt))}</div>` : ""}`;
        }
      }

      const pri = Number(a.priority || 0);
      const priTone = pri > 0 ? "is-success" : (pri < 0 ? "is-warning" : "muted");
      const toggleDisabled = a.banned || a.refreshRevoked;
      const toggleTitle = a.banned
        ? t("accounts.toggleBanned")
        : a.refreshRevoked
          ? t("accounts.toggleRevoked")
          : (a.enabled ? t("accounts.toggleOn") : t("accounts.toggleOff"));
      return `
        <tr class="is-clickable" data-uid="${esc(a.uid)}">
          <td>
            <div class="account-id-line">
              <span class="dot is-${esc(a.status)}" title="${esc(sLabel)}" aria-label="${esc(sLabel)}"></span>
              <button type="button" class="uid-cell" data-copy-uid="${esc(a.uid)}" title="${esc(t("accounts.copyUidTitle"))}">
                <span class="uid-name">${esc(displayName)}</span>
                <span class="uid-code">${esc(shortUID)}</span>
                ${ICONS.copy.replace("<svg", '<svg class="copy-inline-icon"')}
              </button>
            </div>
            ${statusSub}
            ${a.note ? `<div class="cell-sub" title="${esc(a.note)}">${esc(a.note)}</div>` : ""}
          </td>
          <td class="hide-xs mono" style="font-size:12px;white-space:nowrap">
            <div>${esc(line1)}</div>
            ${line2HTML}
          </td>
          <td class="hide-md mono muted" style="font-size:12px;max-width:170px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap">${esc(proxyLabel)}</td>
          <td class="hide-xs" style="text-align:center;white-space:nowrap" data-stop-row>
            <div class="pri-stepper" title="${esc(t("accounts.colPriority"))} (-100..100)">
              <button type="button" class="pri-step-btn" data-pri-step="-1" data-pri-uid="${esc(a.uid)}" aria-label="-1"${pri <= -100 ? " disabled" : ""}>−</button>
              <input type="number" class="pri-input ${priTone}" min="-100" max="100" step="1" value="${esc(String(pri))}" data-pri-input="${esc(a.uid)}" aria-label="${esc(t("accounts.colPriority"))}">
              <button type="button" class="pri-step-btn" data-pri-step="1" data-pri-uid="${esc(a.uid)}" aria-label="+1"${pri >= 100 ? " disabled" : ""}>+</button>
            </div>
          </td>
          <td class="num" style="white-space:nowrap"${tokenTip ? ` title="${esc(tokenTip)}"` : ""}>${tokenHTML}</td>
          <td class="num" title="${esc(creditsTip)}">${creditsHTML}</td>
          <td style="text-align:center" data-stop-row>
            <button type="button" class="switch" role="switch" aria-checked="${a.enabled ? "true" : "false"}" aria-label="${esc(t("accounts.toggleAria", { name: displayName }))}" title="${esc(toggleTitle)}" data-toggle-uid="${esc(a.uid)}" ${toggleDisabled ? "disabled" : ""}>
              <span class="switch-thumb"></span>
            </button>
          </td>
        </tr>`;
    }).join("");
  }

  function renderRequests() {
    const rows = state.requests;
    const total = Number(state.requestsTotal || 0);
    const retained = Number(state.requestsRetained || total);
    const limit = Number(state.reqLimit || 100);
    const totalPages = Math.max(1, Math.ceil(total / limit));
    const page = Math.min(Math.max(1, Number(state.reqPage || 1)), totalPages);
    state.reqPage = page;

    const badge = String(retained);
    $("#navCountRequests").textContent = badge;
    const tcReq = $("#usageTabCountRequests");
    if (tcReq) tcReq.textContent = badge;
    const mr = $("#mobileCountRequests");
    if (mr) mr.textContent = badge;

    const sizeSel = $("#reqPageSize");
    if (sizeSel && Number(sizeSel.value) !== limit) {
      sizeSel.value = String(limit);
      syncCustomSelect(sizeSel);
    }

    const wrap = $("#requestsTableWrap");
    const empty = $("#requestsEmpty");
    const pager = $("#requestsPager");
    const tbody = $("#requestsTbody");
    if (rows.length === 0) {
      wrap.hidden = true;
      empty.hidden = false;
      if (pager) pager.hidden = total === 0;
      if (pager && total > 0) {
        $("#reqPagerSummary").textContent = t("requests.pagerTotal", { total: fmtNum(total) });
        $("#reqPageLabel").textContent = `${page} / ${totalPages}`;
        $("#reqPrevPage").disabled = page <= 1;
        $("#reqNextPage").disabled = page >= totalPages;
      }
      return;
    }
    wrap.hidden = false;
    empty.hidden = true;
    if (pager) {
      pager.hidden = false;
      const start = (page - 1) * limit + 1;
      const end = Math.min(total, start + rows.length - 1);
      const retainedNote = total !== retained
        ? t("requests.pagerRetained", { retained: fmtNum(retained) })
        : t("requests.pagerCap", { max: fmtNum(state.requestsMaxLogs) });
      $("#reqPagerSummary").textContent = t("requests.pagerRange", {
        start: fmtNum(start),
        end: fmtNum(end),
        total: fmtNum(total),
        note: retainedNote,
      });
      $("#reqPageLabel").textContent = `${page} / ${totalPages}`;
      $("#reqPrevPage").disabled = page <= 1;
      $("#reqNextPage").disabled = page >= totalPages;
    }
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
      const qMs = Number(r.queueWaitMs || 0);
      const qLabel = qMs > 0
        ? (qMs >= 1000 ? `${(qMs / 1000).toFixed(1)}s` : `${qMs}ms`)
        : "";
      const reqCr = Number(r.credits || 0);
      const reqCrHtml = reqCr > 0
        ? `<div class="muted" style="font-size:11px">${esc(fmtCredits(reqCr))} cr</div>`
        : "";
      return `
        <tr>
          <td style="white-space:nowrap" class="muted">${esc(fmtTime(r.time))}</td>
          <td style="white-space:nowrap">${esc(r.model)}</td>
          <td class="hide-xs muted" style="white-space:nowrap">${esc(r.accountName || (r.uid ? r.uid.slice(0, 8) : "—"))}</td>
          <td style="white-space:nowrap">
            <span class="status-cell"><span class="dot ${ok ? "is-ok" : "is-error"}"></span>${esc(r.status)}</span>
            ${r.error ? `<div class="muted" title="${esc(r.error)}" style="font-size:11px;max-width:220px;overflow:hidden;text-overflow:ellipsis">${esc(r.error)}</div>` : ""}
          </td>
          <td class="num">
            ${esc(r.latencyMs)}ms
            ${qLabel ? `<div class="muted" style="font-size:11px">${esc(t("requests.queuedMs", { wait: qLabel }))}</div>` : ""}
          </td>
          <td class="num hide-xs">${cacheCell}</td>
          <td class="num hide-xs">${tokens ? esc(fmtNum(tokens)) : "—"}${reqCrHtml}</td>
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

  function fmtCredits(v) {
    const n = Number(v || 0);
    if (!Number.isFinite(n)) return "0";
    return String(Number(n.toFixed(4)));
  }

  function cacheRateCell(rate) {
    const r = Number(rate || 0);
    const w = Math.max(0, Math.min(100, r));
    return `<span class="cache-bar-cell"><span>${r.toFixed(1)}%</span><span class="cache-mini-track" aria-hidden="true"><span class="cache-mini-fill" style="width:${w}%"></span></span></span>`;
  }

  function renderStats() {
    const st = state.stats;
    if (!st) return;
    const retainedEl = $("#statsRetainedHint");
    if (retainedEl) retainedEl.textContent = t("stats.retainedHint", { n: st.retainedLogs || 0 });
  }

  /* ---------- Usage Analytics Page ---------- */
  let usageTooltipEl = null;

  function ensureUsageTooltip() {
    if (usageTooltipEl && document.body.contains(usageTooltipEl)) return usageTooltipEl;
    const el = document.createElement("div");
    el.id = "usageChartTooltip";
    el.className = "usage-chart-tooltip";
    el.hidden = true;
    document.body.appendChild(el);
    usageTooltipEl = el;
    return el;
  }

  function hideUsageTooltip() {
    if (usageTooltipEl) usageTooltipEl.hidden = true;
    $$("#usageHeroChart .usage-bucket-group.is-active").forEach((g) => g.classList.remove("is-active"));
  }

  function showUsageTooltip(bucket, clientX, clientY) {
    if (!bucket) return;
    const tip = ensureUsageTooltip();
    const errs = Number(bucket.errors || 0);
    const reqs = Number(bucket.requests || 0);
    const inUncached = Number(bucket.uncachedInputTokens || 0);
    const cached = Number(bucket.cachedTokens || 0);
    const outTok = Number(bucket.completionTokens || 0);
    const reasoning = Number(bucket.reasoningTokens || 0);
    const totalTok = Number(bucket.totalTokens || 0);
    const cacheRate = Number(bucket.cacheHitRate || 0).toFixed(1);
    const p50 = Number(bucket.p50LatencyMs || 0);
    const p95 = Number(bucket.p95LatencyMs || 0);
    const avg = Number(bucket.avgLatencyMs || 0);
    const ttft = Number(bucket.avgTtftMs || 0);

    tip.innerHTML = `
      <div class="usage-tt-head">
        <span>${esc(bucket.fullLabel || bucket.label || "")}</span>
        <span>${esc(fmtCompact(totalTok))} tok</span>
      </div>
      <div class="usage-tt-row">
        <span class="usage-tt-label">${esc(t("usage.ttReqs"))}</span>
        <span class="usage-tt-val${errs > 0 ? " is-err" : ""}">${esc(fmtNum(reqs))}${errs > 0 ? ` / ${esc(fmtNum(errs))}` : " / 0"}</span>
      </div>
      <div class="usage-tt-sep"></div>
      <div class="usage-tt-row">
        <span class="usage-tt-label"><span class="legend-dot is-input"></span>${esc(t("usage.legendInput"))}</span>
        <span class="usage-tt-val">${esc(fmtCompact(inUncached))}</span>
      </div>
      <div class="usage-tt-row">
        <span class="usage-tt-label"><span class="legend-dot is-cache"></span>${esc(t("usage.legendCache"))}</span>
        <span class="usage-tt-val">${esc(fmtCompact(cached))}</span>
      </div>
      <div class="usage-tt-row">
        <span class="usage-tt-label"><span class="legend-dot is-output"></span>${esc(t("usage.legendOutput"))}</span>
        <span class="usage-tt-val">${esc(fmtCompact(outTok))}</span>
      </div>
      ${reasoning > 0 ? `
      <div class="usage-tt-row">
        <span class="usage-tt-label">${esc(t("usage.mixReasoning"))}</span>
        <span class="usage-tt-val">${esc(fmtCompact(reasoning))}</span>
      </div>` : ""}
      <div class="usage-tt-row">
        <span class="usage-tt-label">${esc(t("usage.ttCacheRate"))}</span>
        <span class="usage-tt-val">${esc(cacheRate)}%</span>
      </div>
      ${Number(bucket.credits || 0) > 0 ? `
      <div class="usage-tt-row">
        <span class="usage-tt-label"><span class="legend-dot is-credits"></span>${esc(t("usage.tooltipCredits"))}</span>
        <span class="usage-tt-val">${esc(fmtCredits(bucket.credits))} cr · ${esc(fmtNum(bucket.creditRequests || 0))} ${esc(t("usage.tooltipCreditReqs"))}</span>
      </div>` : ""}
      <div class="usage-tt-sep"></div>
      <div class="usage-tt-row">
        <span class="usage-tt-label">P50 / P95</span>
        <span class="usage-tt-val">${reqs > 0 ? `${esc(fmtNum(p50))} / ${esc(fmtNum(p95))}ms` : "—"}</span>
      </div>
      <div class="usage-tt-row">
        <span class="usage-tt-label">${ttft > 0 ? "TTFT" : esc(t("usage.ttAvg"))}</span>
        <span class="usage-tt-val">${ttft > 0 ? `${esc(fmtNum(ttft))}ms` : (reqs > 0 ? `${esc(fmtNum(avg))}ms` : "—")}</span>
      </div>`;

    tip.hidden = false;
    const pad = 14;
    const vw = window.innerWidth;
    const vh = window.innerHeight;
    const rect = tip.getBoundingClientRect();
    let left = clientX + pad;
    let top = clientY - rect.height / 2;
    if (left + rect.width > vw - 8) {
      left = clientX - rect.width - pad;
    }
    if (left < 8) left = 8;
    if (top + rect.height > vh - 8) top = vh - rect.height - 8;
    if (top < 8) top = 8;
    tip.style.left = `${Math.round(left)}px`;
    tip.style.top = `${Math.round(top)}px`;
  }

  function niceAxisMax(rawMax) {
    if (!Number.isFinite(rawMax) || rawMax <= 0) return 10;
    const exp = Math.pow(10, Math.floor(Math.log10(rawMax)));
    const frac = rawMax / exp;
    let nice;
    if (frac <= 1) nice = 1;
    else if (frac <= 2) nice = 2;
    else if (frac <= 2.5) nice = 2.5;
    else if (frac <= 5) nice = 5;
    else nice = 10;
    return nice * exp;
  }

  function renderUsageHeroLegend(metric) {
    const el = $("#usageHeroLegend");
    if (!el) return;
    if (metric === "requests") {
      el.innerHTML = `
        <span class="legend-item"><span class="legend-dot is-req"></span><span>${esc(t("usage.legendOk"))}</span></span>
        <span class="legend-item"><span class="legend-dot is-err"></span><span>${esc(t("usage.legendErr"))}</span></span>
        <span class="legend-item"><span class="legend-dot is-cache is-line"></span><span>${esc(t("usage.legendCacheRate"))}</span></span>`;
    } else if (metric === "latency") {
      el.innerHTML = `
        <span class="legend-item"><span class="legend-dot is-req is-line"></span><span>${esc(t("usage.legendP50"))}</span></span>
        <span class="legend-item"><span class="legend-dot is-output is-dashed"></span><span>${esc(t("usage.legendP95"))}</span></span>
        <span class="legend-item"><span class="legend-dot is-input is-line"></span><span>${esc(t("usage.legendTtft"))}</span></span>`;
    } else if (metric === "credits") {
      el.innerHTML = `
        <span class="legend-item"><span class="legend-dot is-credits"></span><span>${esc(t("usage.legendCredits"))}</span></span>`;
    } else {
      el.innerHTML = `
        <span class="legend-item"><span class="legend-dot is-input"></span><span>${esc(t("usage.legendInput"))}</span></span>
        <span class="legend-item"><span class="legend-dot is-cache"></span><span>${esc(t("usage.legendCache"))}</span></span>
        <span class="legend-item"><span class="legend-dot is-output"></span><span>${esc(t("usage.legendOutput"))}</span></span>`;
    }
  }

  function buildUsageHeroSVG(series, metric) {
    const pts = Array.isArray(series) ? series : [];
    const hasData = pts.some((p) => Number(p.requests || 0) > 0 || Number(p.totalTokens || 0) > 0);
    if (!pts.length || !hasData) {
      return `<div class="usage-hero-empty">${esc(t("usage.emptyChart"))}</div>`;
    }

    const wrap = $("#usageHeroChart");
    const measuredW = wrap ? Math.round(wrap.getBoundingClientRect().width) : 0;
    const isNarrow = window.innerWidth < 640 || (measuredW > 0 && measuredW < 520);
    const W = measuredW > 0 ? Math.max(320, measuredW) : (isNarrow ? 540 : 960);
    const H = isNarrow ? 210 : 252;
    const padL = 54;
    const padR = metric === "requests" ? 44 : 12;
    const padT = 16;
    const padB = 30;
    const innerW = W - padL - padR;
    const innerH = H - padT - padB;
    const n = pts.length;
    const stepX = innerW / n;
    const barW = Math.max(6, Math.min(48, stepX * 0.68));
    const baseY = padT + innerH;

    let maxVal = 0;
    if (metric === "credits") {
      maxVal = niceAxisMax(Math.max(0.01, ...pts.map((p) => Number(p.credits || 0))));
    } else if (metric === "requests") {
      maxVal = niceAxisMax(Math.max(1, ...pts.map((p) => Number(p.requests || 0))));
    } else if (metric === "latency") {
      maxVal = niceAxisMax(Math.max(100, ...pts.map((p) => Math.max(Number(p.p95LatencyMs || 0), Number(p.p50LatencyMs || 0), Number(p.avgTtftMs || 0)))));
    } else {
      maxVal = niceAxisMax(Math.max(1, ...pts.map((p) => Number(p.uncachedInputTokens || 0) + Number(p.cachedTokens || 0) + Number(p.completionTokens || 0))));
    }

    const yFor = (v) => baseY - (Math.max(0, v) / maxVal) * innerH;
    const fmtTick = (v) => {
      if (metric === "credits") return fmtCredits(v);
      if (metric === "latency") return v >= 1000 ? `${(v / 1000).toFixed(v % 1000 === 0 ? 0 : 1)}s` : `${Math.round(v)}ms`;
      if (metric === "requests") return fmtNum(Math.round(v));
      // Tiny scales (idle chart) otherwise render as 1 / 1 / 1 / 0 / 0
      return maxVal <= 4 ? `${Number(v.toFixed(1))}` : fmtCompact(Math.round(v));
    };

    const gridSteps = [0, 0.25, 0.5, 0.75, 1];
    const gridHTML = gridSteps.map((ratio) => {
      const val = maxVal * ratio;
      const y = (baseY - ratio * innerH).toFixed(1);
      const cls = ratio === 0 ? "usage-axis-base" : "usage-grid-line";
      const rightTick = metric === "requests" && (ratio === 0 || ratio === 0.5 || ratio === 1)
        ? `<text class="usage-axis-text" x="${W - padR + 8}" y="${(Number(y) + 4).toFixed(1)}">${Math.round(ratio * 100)}%</text>`
        : "";
      return `
        <line class="${cls}" x1="${padL}" y1="${y}" x2="${W - padR}" y2="${y}"></line>
        <text class="usage-axis-text" x="${padL - 8}" y="${(Number(y) + 4).toFixed(1)}" text-anchor="end">${esc(fmtTick(val))}</text>
        ${rightTick}`;
    }).join("");

    // Sparse X-axis labels to avoid overlap
    const maxLabels = isNarrow ? 5 : Math.max(8, Math.floor(innerW / 110));
    const labelStride = Math.max(1, Math.ceil(n / maxLabels));
    const xLabelsHTML = pts.map((p, i) => {
      if (i % labelStride !== 0 && i !== n - 1) return "";
      if (i !== n - 1 && n - 1 - i < Math.ceil(labelStride * 0.55)) return "";
      const cx = padL + stepX * i + stepX / 2;
      return `<text class="usage-axis-text" x="${cx.toFixed(1)}" y="${H - 8}" text-anchor="middle">${esc(p.label || "")}</text>`;
    }).join("");

    let dataHTML = "";
    if (metric === "credits") {
      dataHTML = pts.map((p, i) => {
        const cx = padL + stepX * i + stepX / 2;
        const bx = cx - barW / 2;
        const cr = Number(p.credits || 0);
        let segs = "";
        if (cr > 0) {
          const h = Math.max(2, (cr / maxVal) * innerH);
          segs += `<rect class="usage-bar-credits" x="${bx.toFixed(1)}" y="${(baseY - h).toFixed(1)}" width="${barW.toFixed(1)}" height="${h.toFixed(1)}" rx="2"></rect>`;
        }
        return `
          <g class="usage-bucket-group" data-bucket-idx="${i}">
            <rect class="usage-hit-bg" x="${(padL + stepX * i).toFixed(1)}" y="${padT}" width="${stepX.toFixed(1)}" height="${innerH}"></rect>
            ${segs}
          </g>`;
      }).join("");
    } else if (metric === "tokens") {
      dataHTML = pts.map((p, i) => {
        const cx = padL + stepX * i + stepX / 2;
        const bx = cx - barW / 2;
        const inTok = Number(p.uncachedInputTokens || 0);
        const caTok = Number(p.cachedTokens || 0);
        const outTok = Number(p.completionTokens || 0);
        let yCursor = baseY;
        let segs = "";
        const pushSeg = (val, cls) => {
          if (val <= 0) return;
          const h = Math.max(1.5, (val / maxVal) * innerH);
          yCursor -= h;
          segs += `<rect class="${cls}" x="${bx.toFixed(1)}" y="${yCursor.toFixed(1)}" width="${barW.toFixed(1)}" height="${h.toFixed(1)}" rx="1.5"></rect>`;
        };
        pushSeg(inTok, "usage-bar-input");
        pushSeg(caTok, "usage-bar-cache");
        pushSeg(outTok, "usage-bar-output");
        return `
          <g class="usage-bucket-group" data-bucket-idx="${i}">
            <rect class="usage-hit-bg" x="${(padL + stepX * i).toFixed(1)}" y="${padT}" width="${stepX.toFixed(1)}" height="${innerH}"></rect>
            ${segs}
          </g>`;
      }).join("");
    } else if (metric === "requests") {
      const barsHTML = pts.map((p, i) => {
        const cx = padL + stepX * i + stepX / 2;
        const bx = cx - barW / 2;
        const ok = Number(p.ok || 0);
        const err = Number(p.errors || 0);
        let yCursor = baseY;
        let segs = "";
        if (ok > 0) {
          const h = Math.max(2, (ok / maxVal) * innerH);
          yCursor -= h;
          segs += `<rect class="usage-bar-ok" x="${bx.toFixed(1)}" y="${yCursor.toFixed(1)}" width="${barW.toFixed(1)}" height="${h.toFixed(1)}" rx="2"></rect>`;
        }
        if (err > 0) {
          const h = Math.max(2, (err / maxVal) * innerH);
          yCursor -= h;
          segs += `<rect class="usage-bar-err" x="${bx.toFixed(1)}" y="${yCursor.toFixed(1)}" width="${barW.toFixed(1)}" height="${h.toFixed(1)}" rx="2"></rect>`;
        }
        return `
          <g class="usage-bucket-group" data-bucket-idx="${i}">
            <rect class="usage-hit-bg" x="${(padL + stepX * i).toFixed(1)}" y="${padT}" width="${stepX.toFixed(1)}" height="${innerH}"></rect>
            ${segs}
          </g>`;
      }).join("");

      const cachePts = [];
      pts.forEach((p, i) => {
        if (Number(p.requests || 0) <= 0) return;
        const cx = padL + stepX * i + stepX / 2;
        const cy = baseY - (Math.max(0, Math.min(100, Number(p.cacheHitRate || 0))) / 100) * innerH;
        cachePts.push({ x: cx, y: cy });
      });
      const cacheLine = cachePts.length > 1
        ? `<path class="usage-line-cache" d="${cachePts.map((pt, i) => `${i === 0 ? "M" : "L"}${pt.x.toFixed(1)},${pt.y.toFixed(1)}`).join(" ")}"></path>`
        : "";
      const cacheDots = cachePts.map((pt) => `<circle class="usage-pt-dot is-cache" cx="${pt.x.toFixed(1)}" cy="${pt.y.toFixed(1)}" r="2.8"></circle>`).join("");
      dataHTML = barsHTML + cacheLine + cacheDots;
    } else {
      // Latency mode: P95 dashed, P50 solid + soft area, TTFT solid
      const buildLine = (getter, cls, areaCls, dotCls) => {
        const coords = [];
        pts.forEach((p, i) => {
          const val = getter(p);
          if (val <= 0) return;
          const cx = padL + stepX * i + stepX / 2;
          coords.push({ x: cx, y: yFor(val) });
        });
        if (!coords.length) return "";
        const d = coords.map((pt, i) => `${i === 0 ? "M" : "L"}${pt.x.toFixed(1)},${pt.y.toFixed(1)}`).join(" ");
        const area = areaCls && coords.length > 1
          ? `<path class="${areaCls}" d="${d} L${coords[coords.length - 1].x.toFixed(1)},${baseY.toFixed(1)} L${coords[0].x.toFixed(1)},${baseY.toFixed(1)} Z"></path>`
          : "";
        const path = coords.length > 1 ? `<path class="${cls}" d="${d}"></path>` : "";
        const dots = coords.map((pt) => `<circle class="usage-pt-dot ${dotCls}" cx="${pt.x.toFixed(1)}" cy="${pt.y.toFixed(1)}" r="2.8"></circle>`).join("");
        return area + path + dots;
      };
      const hitBands = pts.map((_, i) => `
        <g class="usage-bucket-group" data-bucket-idx="${i}">
          <rect class="usage-hit-bg" x="${(padL + stepX * i).toFixed(1)}" y="${padT}" width="${stepX.toFixed(1)}" height="${innerH}"></rect>
        </g>`).join("");
      dataHTML =
        hitBands +
        buildLine((p) => Number(p.p50LatencyMs || 0), "usage-line-p50", "usage-area-p50", "is-p50") +
        buildLine((p) => Number(p.p95LatencyMs || 0), "usage-line-p95", "", "is-p95") +
        buildLine((p) => Number(p.avgTtftMs || 0), "usage-line-ttft", "", "is-ttft");
    }

    return `
      <svg class="usage-hero-svg" viewBox="0 0 ${W} ${H}" preserveAspectRatio="xMidYMid meet" role="img" aria-label="${esc(t("usage.trendTitle"))}">
        ${gridHTML}
        ${dataHTML}
        ${xLabelsHTML}
      </svg>`;
  }

  function renderUsageFilterSelects(st) {
    const accSel = $("#usageAccountFilter");
    const modSel = $("#usageModelFilter");
    const resetBtn = $("#btnUsageResetFilters");
    const filters = (st && st.filters) || {};

    if (accSel) {
      const accOpts = Array.isArray(filters.accounts) ? filters.accounts : [];
      const cur = state.usageUID || "";
      const html = [`<option value="">${esc(t("usage.allAccounts"))}</option>`]
        .concat(accOpts.map((a) => {
          const label = a.requests > 0 ? `${a.name} (${fmtCompact(a.totalTokens || 0)})` : a.name;
          return `<option value="${esc(a.uid)}">${esc(label)}</option>`;
        }));
      if (cur && !accOpts.some((a) => a.uid === cur)) {
        html.push(`<option value="${esc(cur)}">${esc(cur)}</option>`);
      }
      accSel.innerHTML = html.join("");
      accSel.value = cur;
      syncCustomSelect(accSel);
    }

    if (modSel) {
      const modOpts = Array.isArray(filters.models) ? filters.models : [];
      const cur = state.usageModel || "";
      const html = [`<option value="">${esc(t("usage.allModels"))}</option>`]
        .concat(modOpts.map((m) => `<option value="${esc(m.model)}">${esc(`${m.model} (${fmtNum(m.requests || 0)})`)}</option>`));
      if (cur && !modOpts.some((m) => m.model === cur)) {
        html.push(`<option value="${esc(cur)}">${esc(cur)}</option>`);
      }
      modSel.innerHTML = html.join("");
      modSel.value = cur;
      syncCustomSelect(modSel);
    }

    if (resetBtn) {
      resetBtn.hidden = !(state.usageUID || state.usageModel);
    }
  }

  function renderUsageAccountRank(st) {
    const listEl = $("#usageAccountRankList");
    const moreWrap = $("#usageAccountRankMoreWrap");
    const moreBtn = $("#btnUsageRankToggle");
    if (!listEl) return;
    const raw = (st && Array.isArray(st.byAccount)) ? [...st.byAccount] : [];
    const by = state.usageRankBy || "tokens";
    const metricVal = (a) => by === "requests" ? Number(a.requests || 0) : (by === "errors" ? Number(a.errors || 0) : Number(a.totalTokens || 0));
    raw.sort((a, b) => metricVal(b) - metricVal(a) || Number(b.totalTokens || 0) - Number(a.totalTokens || 0));

    if (!raw.length) {
      listEl.innerHTML = `<div class="usage-empty-inline">${esc(t("usage.emptyData"))}</div>`;
      if (moreWrap) moreWrap.hidden = true;
      return;
    }

    const totalAll = raw.reduce((s, a) => s + metricVal(a), 0);
    const maxVal = Math.max(1, ...raw.map(metricVal));
    const limit = state.usageRankExpanded ? raw.length : 8;
    const shown = raw.slice(0, limit);
    const accStatusMap = {};
    state.accounts.forEach((a) => { accStatusMap[a.uid] = a.status; });

    listEl.innerHTML = shown.map((a) => {
      const val = metricVal(a);
      const pct = totalAll > 0 ? Math.round((val / totalAll) * 100) : 0;
      const barPct = maxVal > 0 ? Math.max(val > 0 ? 2 : 0, (val / maxVal) * 100) : 0;
      const isSelected = state.usageUID === a.uid;
      const dotStatus = accStatusMap[a.uid] || (a.errors > 0 && a.ok === 0 ? "error" : "ready");

      let segsHTML = "";
      if (by === "tokens") {
        const inTok = Number(a.uncachedInputTokens || 0);
        const caTok = Number(a.cachedTokens || 0);
        const outTok = Number(a.completionTokens || 0);
        const rowSum = Math.max(1, inTok + caTok + outTok);
        segsHTML = `
          <span class="usage-hbar-seg is-cache" style="width:${(barPct * caTok / rowSum).toFixed(2)}%"></span>
          <span class="usage-hbar-seg is-input" style="width:${(barPct * inTok / rowSum).toFixed(2)}%"></span>
          <span class="usage-hbar-seg is-output" style="width:${(barPct * outTok / rowSum).toFixed(2)}%"></span>`;
      } else if (by === "errors") {
        segsHTML = `<span class="usage-hbar-seg is-err" style="width:${barPct.toFixed(2)}%"></span>`;
      } else {
        const ok = Number(a.ok || 0);
        const err = Number(a.errors || 0);
        const rowSum = Math.max(1, ok + err);
        segsHTML = `
          <span class="usage-hbar-seg is-req" style="width:${(barPct * ok / rowSum).toFixed(2)}%"></span>
          <span class="usage-hbar-seg is-err" style="width:${(barPct * err / rowSum).toFixed(2)}%"></span>`;
      }

      const displayVal = by === "tokens" ? fmtCompact(val) : fmtNum(val);
      const subLeft = `${fmtNum(a.requests || 0)} · ${Number(a.successRate || 0).toFixed(1)}% · ${t("stats.cacheRate")} ${Number(a.cacheHitRate || 0).toFixed(1)}%`;
      const subRight = a.topModel ? a.topModel : "";

      return `
        <button type="button" class="usage-rank-item${isSelected ? " is-selected" : ""}" data-usage-pick-uid="${esc(a.uid)}" aria-pressed="${isSelected ? "true" : "false"}">
          <div class="usage-rank-top">
            <span class="usage-rank-name-wrap">
              <span class="dot is-${esc(dotStatus)}" aria-hidden="true"></span>
              <span class="usage-rank-name">${esc(a.name || a.uid)}</span>
            </span>
            <span class="usage-rank-val-wrap">
              <span class="usage-rank-val">${esc(displayVal)}</span>
              <span class="usage-rank-pct">${pct}%</span>
            </span>
          </div>
          <div class="usage-hbar-track" aria-hidden="true">${segsHTML}</div>
          <div class="usage-rank-meta">
            <span>${esc(subLeft)}</span>
            <span title="${esc(subRight)}">${esc(subRight)}</span>
          </div>
        </button>`;
    }).join("");

    if (moreWrap && moreBtn) {
      if (raw.length > 8) {
        moreWrap.hidden = false;
        moreBtn.textContent = state.usageRankExpanded
          ? t("usage.rankCollapse")
          : t("usage.rankShowMore", { n: raw.length - 8 });
      } else {
        moreWrap.hidden = true;
      }
    }
  }

  function renderUsageSidePanel(st) {
    const modelList = $("#usageModelRankList");
    const modelCount = $("#usageModelDistCount");
    const mixEl = $("#usageTokenMix");
    const mixTotalEl = $("#usageTokenMixTotal");
    const healthEl = $("#usageHealthMix");
    const streamEl = $("#usageStreamShare");

    const models = (st && Array.isArray(st.byModel)) ? st.byModel : [];
    if (modelCount) modelCount.textContent = String(models.length);
    if (modelList) {
      if (!models.length) {
        modelList.innerHTML = `<div class="usage-empty-inline">${esc(t("usage.emptyData"))}</div>`;
      } else {
        const totalTok = Math.max(1, models.reduce((s, m) => s + Number(m.totalTokens || 0), 0));
        const maxTok = Math.max(1, ...models.map((m) => Number(m.totalTokens || 0)));
        modelList.innerHTML = models.slice(0, 6).map((m) => {
          const val = Number(m.totalTokens || 0);
          const pct = Math.round((val / totalTok) * 100);
          const barW = Math.max(val > 0 ? 2 : 0, (val / maxTok) * 100);
          const isSelected = state.usageModel === m.model;
          const inTok = Number(m.uncachedInputTokens || 0);
          const caTok = Number(m.cachedTokens || 0);
          const outTok = Number(m.completionTokens || 0);
          const rowSum = Math.max(1, inTok + caTok + outTok);
          return `
            <button type="button" class="usage-rank-item${isSelected ? " is-selected" : ""}" data-usage-pick-model="${esc(m.model)}" aria-pressed="${isSelected ? "true" : "false"}">
              <div class="usage-rank-top">
                <span class="usage-rank-name mono" title="${esc(m.model)}">${esc(m.model)}</span>
                <span class="usage-rank-val-wrap">
                  <span class="usage-rank-val">${esc(fmtCompact(val))}</span>
                  <span class="usage-rank-pct">${pct}%</span>
                </span>
              </div>
              <div class="usage-hbar-track" aria-hidden="true">
                <span class="usage-hbar-seg is-cache" style="width:${(barW * caTok / rowSum).toFixed(2)}%"></span>
                <span class="usage-hbar-seg is-input" style="width:${(barW * inTok / rowSum).toFixed(2)}%"></span>
                <span class="usage-hbar-seg is-output" style="width:${(barW * outTok / rowSum).toFixed(2)}%"></span>
              </div>
            </button>`;
        }).join("");
      }
    }

    const sum = (st && st.summary) || {};
    const inUncached = Number(sum.uncachedInputTokens || 0);
    const cached = Number(sum.cachedTokens || 0);
    const outTok = Number(sum.completionTokens || 0);
    const reasoning = Number(sum.reasoningTokens || 0);
    const mixSum = inUncached + cached + outTok;
    if (mixTotalEl) mixTotalEl.textContent = mixSum > 0 ? fmtCompact(sum.totalTokens || mixSum) : "—";
    if (mixEl) {
      if (mixSum <= 0) {
        mixEl.innerHTML = `<div class="usage-empty-inline">${esc(t("usage.emptyData"))}</div>`;
      } else {
        const pCache = (cached / mixSum) * 100;
        const pIn = (inUncached / mixSum) * 100;
        const pOut = (outTok / mixSum) * 100;
        mixEl.innerHTML = `
          <div class="usage-mix-bar" aria-hidden="true">
            <span class="usage-mix-seg is-cache" style="width:${pCache.toFixed(2)}%"></span>
            <span class="usage-mix-seg is-input" style="width:${pIn.toFixed(2)}%"></span>
            <span class="usage-mix-seg is-output" style="width:${pOut.toFixed(2)}%"></span>
          </div>
          <div class="usage-mix-legend">
            <div class="usage-mix-kv"><span class="usage-mix-label"><span class="legend-dot is-cache"></span>${esc(t("usage.mixCache"))}</span><span class="usage-mix-val">${esc(fmtCompact(cached))} (${Math.round(pCache)}%)</span></div>
            <div class="usage-mix-kv"><span class="usage-mix-label"><span class="legend-dot is-input"></span>${esc(t("usage.mixInput"))}</span><span class="usage-mix-val">${esc(fmtCompact(inUncached))} (${Math.round(pIn)}%)</span></div>
            <div class="usage-mix-kv"><span class="usage-mix-label"><span class="legend-dot is-output"></span>${esc(t("usage.mixOutput"))}</span><span class="usage-mix-val">${esc(fmtCompact(outTok))} (${Math.round(pOut)}%)</span></div>
            ${reasoning > 0 ? `<div class="usage-mix-kv"><span class="usage-mix-label">${esc(t("usage.mixReasoning"))}</span><span class="usage-mix-val">${esc(fmtCompact(reasoning))}</span></div>` : ""}
          </div>`;
      }
    }

    const reqTotal = Number(sum.requests || 0);
    const streamPct = reqTotal > 0 ? Math.round((Number(sum.streamRequests || 0) / reqTotal) * 100) : 0;
    if (streamEl) streamEl.textContent = reqTotal > 0 ? t("usage.streamShare", { pct: streamPct }) : "—";
    if (healthEl) {
      const statuses = (st && Array.isArray(st.byStatus)) ? st.byStatus : [];
      if (!statuses.length || reqTotal <= 0) {
        healthEl.innerHTML = `<div class="usage-empty-inline">${esc(t("usage.emptyData"))}</div>`;
      } else {
        const segHTML = statuses.map((s) => {
          const code = Number(s.status || 0);
          const cls = code >= 200 && code < 300 ? "is-ok" : (code === 429 ? "is-warn" : "is-err");
          return `<span class="usage-mix-seg ${cls}" style="width:${Number(s.share || 0).toFixed(2)}%"></span>`;
        }).join("");
        const chipsHTML = statuses.map((s) => {
          const code = Number(s.status || 0);
          const dotCls = code >= 200 && code < 300 ? "is-ok" : (code === 429 ? "is-warning" : "is-error");
          return `<span class="usage-status-item"><span class="dot ${dotCls}" aria-hidden="true"></span><span>${code || "ERR"}</span><span class="muted">${esc(fmtNum(s.requests || 0))} (${Number(s.share || 0).toFixed(1)}%)</span></span>`;
        }).join("");
        healthEl.innerHTML = `<div class="usage-mix-bar" aria-hidden="true">${segHTML}</div><div class="usage-status-chips">${chipsHTML}</div>`;
      }
    }
  }

  function renderUsageDetailTables(st) {
    const tab = state.usageDetailTab === "models" ? "models" : "accounts";
    $$(".usage-detail-tab").forEach((b) => {
      const active = b.dataset.usageDetailTab === tab;
      b.classList.toggle("is-active", active);
      b.setAttribute("aria-selected", active ? "true" : "false");
    });
    $$(".usage-detail-pane").forEach((p) => {
      p.hidden = p.dataset.usageDetailPane !== tab;
    });

    const accounts = (st && Array.isArray(st.byAccount)) ? st.byAccount : [];
    const models = (st && Array.isArray(st.byModel)) ? st.byModel : [];
    const tcAcc = $("#usageTabCountAccounts");
    const tcMod = $("#usageTabCountModels");
    if (tcAcc) tcAcc.textContent = String(accounts.length);
    if (tcMod) tcMod.textContent = String(models.length);

    const q = (state.usageDetailSearch || "").trim().toLowerCase();
    const sortBy = state.usageDetailSort || "tokens";
    const sorter = (a, b) => {
      if (sortBy === "requests") return Number(b.requests || 0) - Number(a.requests || 0);
      if (sortBy === "errors") return Number(b.errors || 0) - Number(a.errors || 0) || Number(b.requests || 0) - Number(a.requests || 0);
      if (sortBy === "cache") return Number(b.cacheHitRate || 0) - Number(a.cacheHitRate || 0);
      if (sortBy === "latency") return Number(b.p50LatencyMs || 0) - Number(a.p50LatencyMs || 0);
      if (sortBy === "credits") return Number(b.credits || 0) - Number(a.credits || 0) || Number(b.creditRequests || 0) - Number(a.creditRequests || 0);
      return Number(b.totalTokens || 0) - Number(a.totalTokens || 0);
    };

    const poolMap = {};
    state.accounts.forEach((a) => { poolMap[a.uid] = a; });

    const aBody = $("#usageAccountsTbody");
    if (aBody) {
      const rows = accounts
        .filter((a) => !q || `${a.name || ""} ${a.uid || ""} ${a.topModel || ""}`.toLowerCase().includes(q))
        .sort(sorter);
      if (!rows.length) {
        aBody.innerHTML = `<tr><td colspan="7" class="muted" style="text-align:center;padding:24px 0">${esc(t("usage.emptyData"))}</td></tr>`;
      } else {
        aBody.innerHTML = rows.map((a) => {
          const poolAcc = poolMap[a.uid];
          const dotStatus = poolAcc ? poolAcc.status : (a.errors > 0 && a.ok === 0 ? "error" : "ready");
          const isFiltered = state.usageUID === a.uid;
          const shortUID = a.uid && a.uid.length > 12 ? `${a.uid.slice(0, 6)}…${a.uid.slice(-4)}` : (a.uid || "");
          const cm = poolAcc ? computeCreditsMetrics(poolAcc.credits) : null;
          const creditCell = cm
            ? (cm.hasTotal
              ? `<span class="usage-inline-credit"><span class="${cm.tone ? `credit-remain ${cm.tone}` : ""}">${esc(fmtNum(cm.remain))}</span><span class="credit-bar"><span class="credit-bar-fill${cm.tone ? ` ${cm.tone}` : ""}" style="width:${cm.pct.toFixed(1)}%"></span></span></span>`
              : esc(fmtNum(cm.remain)))
            : `<span class="muted">—</span>`;
          const errSub = a.errors > 0 ? ` <span class="usage-sub-inline is-danger">(${esc(t("usage.errCount", { n: a.errors }))})</span>` : "";
          return `
            <tr class="is-clickable" data-usage-row-uid="${esc(a.uid)}">
              <td>
                <div class="account-id-line">
                  <span class="dot is-${esc(dotStatus)}" aria-hidden="true"></span>
                  <span class="uid-name">${esc(a.name || shortUID)}</span>
                </div>
                ${a.topModel ? `<div class="cell-sub" title="${esc(a.topModel)}">${esc(t("usage.topModel", { model: a.topModel }))}</div>` : ""}
              </td>
              <td class="num">
                <div>${esc(fmtNum(a.requests || 0))}${errSub}</div>
                <div class="cell-sub" style="max-width:none">${Number(a.successRate || 0).toFixed(1)}%</div>
              </td>
              <td class="num">
                <div>${esc(fmtCompact(a.totalTokens || 0))}</div>
                <div class="cell-sub" style="max-width:none">${esc(fmtCompact(a.promptTokens || 0))} / ${esc(fmtCompact(a.completionTokens || 0))}</div>
              </td>
              <td class="num">${cacheRateCell(a.cacheHitRate)}</td>
              <td class="num hide-xs">${esc(fmtNum(a.p50LatencyMs || 0))}ms <span class="muted">/ ${esc(fmtNum(a.p95LatencyMs || 0))}ms</span></td>
              <td class="num hide-md">
                ${creditCell}
                ${Number(a.credits || 0) > 0 ? `<div class="cell-sub" style="max-width:none">${esc(t("usage.colCreditsUsed"))} ${esc(fmtCredits(a.credits))} cr</div>` : ""}
              </td>
              <td class="num hide-xs" data-stop-row>
                <span class="usage-row-actions">
                  <button type="button" class="btn-action-text" data-usage-jump-logs="${esc(a.uid)}">${esc(t("usage.actionLogs"))}</button>
                  <button type="button" class="btn-action-text" data-usage-pick-uid="${esc(a.uid)}">${esc(isFiltered ? t("usage.actionClearFilter") : t("usage.actionFilter"))}</button>
                </span>
              </td>
            </tr>`;
        }).join("");
      }
    }

    const mBody = $("#usageModelsTbody");
    if (mBody) {
      const rows = models
        .filter((m) => !q || String(m.model || "").toLowerCase().includes(q))
        .sort(sorter);
      if (!rows.length) {
        mBody.innerHTML = `<tr><td colspan="7" class="muted" style="text-align:center;padding:24px 0">${esc(t("usage.emptyData"))}</td></tr>`;
      } else {
        mBody.innerHTML = rows.map((m) => {
          const isFiltered = state.usageModel === m.model;
          const errSub = m.errors > 0 ? ` <span class="usage-sub-inline is-danger">(${esc(t("usage.errCount", { n: m.errors }))})</span>` : "";
          return `
            <tr class="is-clickable" data-usage-row-model="${esc(m.model)}">
              <td style="white-space:nowrap">${esc(m.model)}</td>
              <td class="num">
                <div>${esc(fmtNum(m.requests || 0))}${errSub}</div>
                <div class="cell-sub" style="max-width:none">${Number(m.successRate || 0).toFixed(1)}%</div>
              </td>
              <td class="num">
                <div>${esc(fmtCompact(m.totalTokens || 0))}</div>
                <div class="cell-sub" style="max-width:none">${esc(fmtCompact(m.promptTokens || 0))} / ${esc(fmtCompact(m.completionTokens || 0))}${Number(m.credits || 0) > 0 ? ` · ${esc(fmtCredits(m.credits))} cr` : ""}</div>
              </td>
              <td class="num">${cacheRateCell(m.cacheHitRate)}</td>
              <td class="num hide-xs">${esc(fmtNum(m.p50LatencyMs || 0))}ms <span class="muted">/ ${esc(fmtNum(m.p95LatencyMs || 0))}ms</span></td>
              <td class="num hide-md">${m.avgTtftMs > 0 ? `${esc(fmtNum(m.avgTtftMs))}ms` : `<span class="muted">—</span>`}</td>
              <td class="num hide-xs" data-stop-row>
                <span class="usage-row-actions">
                  <button type="button" class="btn-action-text" data-usage-jump-logs="${esc(m.model)}">${esc(t("usage.actionLogs"))}</button>
                  <button type="button" class="btn-action-text" data-usage-pick-model="${esc(m.model)}">${esc(isFiltered ? t("usage.actionClearFilter") : t("usage.actionFilter"))}</button>
                </span>
              </td>
            </tr>`;
        }).join("");
      }
    }
  }

  // Credits KPI: total credits consumed in range. Distinguishes "no billed
  // requests" (older logs / free models) from a real 0 so the card never lies.
  function creditKpiText(sum) {
    const total = Number(sum.credits || 0);
    const billed = Number(sum.creditRequests || 0);
    if (total > 0) {
      return { value: `${fmtCredits(total)} cr`, hint: t("usage.statCreditsHint", { n: fmtNum(billed), avg: fmtCredits(total / Math.max(1, billed)) }) };
    }
    if (billed > 0) return { value: "0 cr", hint: t("usage.statCreditsZero") };
    return { value: "—", hint: t("usage.statCreditsNone") };
  }

  function renderUsage() {
    const rangeSel = $("#usageRangeFilter");
    if (rangeSel && rangeSel.value !== state.usageRange) {
      rangeSel.value = state.usageRange;
      syncCustomSelect(rangeSel);
    }
    $$("[data-usage-metric]").forEach((b) => {
      b.classList.toggle("is-active", b.dataset.usageMetric === state.usageMetric);
    });
    $$("[data-usage-rank-by]").forEach((b) => {
      b.classList.toggle("is-active", b.dataset.usageRankBy === state.usageRankBy);
    });
    const sortSel = $("#usageDetailSort");
    if (sortSel && sortSel.value !== state.usageDetailSort) {
      sortSel.value = state.usageDetailSort;
      syncCustomSelect(sortSel);
    }

    const st = state.usageStats;
    renderUsageHeroLegend(state.usageMetric);
    if (!st) {
      const chart = $("#usageHeroChart");
      if (chart) chart.innerHTML = `<div class="usage-hero-empty">${esc(t("drawer.usageLoading"))}</div>`;
      return;
    }

    const sum = st.summary || {};
    const retainedEl = $("#usageRetainedHint");
    if (retainedEl) retainedEl.textContent = t("usage.retainedHint", { n: st.retainedLogs || 0 });

    const tokEl = $("#usageStatTokens");
    const tokBar = $("#usageStatTokenBar");
    const tokHint = $("#usageStatTokensHint");
    if (tokEl) tokEl.textContent = fmtCompact(sum.totalTokens || 0);
    if (tokBar) {
      const inUncached = Number(sum.uncachedInputTokens || 0);
      const cached = Number(sum.cachedTokens || 0);
      const outTok = Number(sum.completionTokens || 0);
      const mixSum = inUncached + cached + outTok;
      if (mixSum > 0) {
        tokBar.hidden = false;
        const segs = tokBar.querySelectorAll(".usage-mini-seg");
        if (segs[0]) segs[0].style.width = `${((cached / mixSum) * 100).toFixed(1)}%`;
        if (segs[1]) segs[1].style.width = `${((inUncached / mixSum) * 100).toFixed(1)}%`;
        if (segs[2]) segs[2].style.width = `${((outTok / mixSum) * 100).toFixed(1)}%`;
      } else {
        tokBar.hidden = true;
      }
    }
    if (tokHint) {
      const baseHint = (sum.reasoningTokens || 0) > 0
        ? t("stats.tokensHintReasoning", {
            in: fmtCompact(sum.promptTokens || 0),
            out: fmtCompact(sum.completionTokens || 0),
            r: fmtCompact(sum.reasoningTokens || 0),
          })
        : t("stats.tokensHint", {
            in: fmtCompact(sum.promptTokens || 0),
            out: fmtCompact(sum.completionTokens || 0),
          });
      tokHint.textContent = Number(sum.credits || 0) > 0
        ? `${baseHint} · ${fmtCredits(sum.credits)} cr`
        : baseHint;
    }

    const reqEl = $("#usageStatReqs");
    const reqHint = $("#usageStatReqsHint");
    if (reqEl) reqEl.textContent = fmtNum(sum.requests || 0);
    if (reqHint) {
      reqHint.textContent = t("stats.requestsHint", {
        rate: Number(sum.successRate || 0).toFixed(1),
        err: sum.errors || 0,
      });
    }

    const cacheEl = $("#usageStatCache");
    const cacheHint = $("#usageStatCacheHint");
    if (cacheEl) cacheEl.textContent = `${Number(sum.cacheHitRate || 0).toFixed(1)}%`;
    if (cacheHint) {
      cacheHint.textContent = t("stats.cacheHint", {
        hit: fmtCompact(sum.cachedTokens || 0),
        create: fmtCompact(sum.cacheCreationTokens || 0),
      });
    }

    const latEl = $("#usageStatLatency");
    const latHint = $("#usageStatLatencyHint");
    const hasReqs = Number(sum.requests || 0) > 0;
    if (latEl) latEl.textContent = hasReqs ? `${fmtNum(sum.p50LatencyMs || 0)}ms` : "—";
    if (latHint) {
      if (!hasReqs) {
        latHint.textContent = t("stats.ttftNone");
      } else if (Number(sum.avgTtftMs || 0) > 0) {
        latHint.textContent = t("usage.latencyHint", {
          p95: fmtNum(sum.p95LatencyMs || 0),
          ttft: fmtNum(sum.avgTtftMs || 0),
        });
      } else {
        latHint.textContent = t("usage.latencyHintNoTtft", {
          p95: fmtNum(sum.p95LatencyMs || 0),
          max: fmtNum(sum.maxLatencyMs || 0),
        });
      }
    }

    const crEl = $("#usageStatCredits");
    const crHint = $("#usageStatCreditsHint");
    if (crEl || crHint) {
      const kpi = creditKpiText(sum);
      if (crEl) crEl.textContent = kpi.value;
      if (crHint) crHint.textContent = kpi.hint;
    }

    const granEl = $("#usageTrendGranularity");
    if (granEl) granEl.textContent = st.granularity === "day" ? t("usage.granDay") : t("usage.granHour");

    renderUsageFilterSelects(st);

    const heroChart = $("#usageHeroChart");
    if (heroChart) {
      heroChart.innerHTML = buildUsageHeroSVG(st.series, state.usageMetric);
    }

    renderUsageAccountRank(st);
    renderUsageSidePanel(st);
    renderUsageDetailTables(st);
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
          <span class="row-item-title">${esc(k.name)} ${k.realm ? `<span class="muted mono" style="font-size:12px;font-weight:400">(${esc(k.realm)})</span>` : ""}</span>
          <button type="button" class="uid-cell" data-copy-key="${esc(k.key)}" title="${esc(t("keys.copyAria"))}">
            <span class="row-item-sub">${esc(k.key)}</span>
            ${ICONS.copy.replace("<svg", '<svg class="copy-inline-icon"')}
          </button>
        </div>
        <div class="row-item-actions">
          <button type="button" class="btn btn-sm btn-danger-outline" data-del-key="${esc(k.id)}">${esc(t("common.delete"))}</button>
          <button type="button" class="switch" role="switch" aria-checked="${k.enabled ? "true" : "false"}" aria-label="${esc(t("keys.toggleAria"))}" data-toggle-key="${esc(k.id)}"><span class="switch-thumb"></span></button>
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
          <div class="row-item is-clickable" data-proxy-row="${esc(p.id)}" title="${esc(t("common.edit"))}">
            <div class="row-item-main">
              <span class="row-item-title">${esc(p.name)}</span>
              <span class="row-item-sub">${esc(p.url)}</span>
              ${probeHTML}
            </div>
            <div class="row-item-actions">
              <button type="button" class="btn-action-text" data-test-proxy="${esc(p.id)}">${esc(t("common.test"))}</button>
              <button type="button" class="switch" role="switch" aria-checked="${p.enabled ? "true" : "false"}" aria-label="${esc(t("proxies.toggleAria", { name: p.name }))}" title="${esc(p.enabled ? t("accounts.toggleOn") : t("accounts.toggleOff"))}" data-toggle-proxy="${esc(p.id)}"><span class="switch-thumb"></span></button>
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
      syncCustomSelect(sel);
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
    if (el) {
      if (!st || !st.configured) {
        el.textContent = t("policy.deviceTokenUnconfigured");
      } else if (st.loaded) {
        let src = st.source || st.mode || "file";
        if (st.pushedAccounts > 0) src += ` · +${st.pushedAccounts}acct`;
        if (st.stale) src += " · stale";
        el.textContent = t("policy.deviceTokenLoaded")
          .replace("{masked}", st.masked || "***")
          .replace("{len}", String(st.length || 0))
          .replace("{src}", src)
          .replace("{ttl}", String(st.ttlSeconds || 5));
      } else {
        el.textContent = t("policy.deviceTokenError").replace("{err}", st.error || "—");
      }
    }
    const sum = $("#feederSummaryLine");
    if (sum) {
      const total = (state.deviceTokenFeeders || []).length;
      if (!st || !st.configured) {
        sum.textContent = t("feeders.summaryEmpty");
      } else if (total > 0) {
        const ready = (st.feeders || []).filter((f) => f.ready && !f.error).length;
        const defName = state.defaultFeeder || st.defaultFeeder || "";
        sum.textContent = t("feeders.summaryConfigured", { total, ready }) +
          (defName ? t("feeders.summaryDefaultSuffix", { name: defName }) : "");
      } else if (st.loaded) {
        sum.textContent = t("feeders.summaryFallback", {
          src: st.source || st.mode,
          masked: st.masked || "***",
          len: st.length || 0,
        });
      } else {
        sum.textContent = t("feeders.summaryNotReady", { err: st.error || "—" });
      }
    }
  }

  function renderSettings() {
    const ov = state.overview || {};
    $("#setScheduleMode").value = ov.scheduleMode || "round_robin";
    syncCustomSelect($("#setScheduleMode"));
    $("#setSwitchCool").value = ov.switchCooldownSeconds ?? 60;
    $("#setConc").value = ov.maxConcurrentPerAccount || 1;
    const qwEl = $("#setQueueWait");
    if (qwEl) qwEl.value = ov.queueWaitSeconds ?? 30;
    const qmEl = $("#setQueueMax");
    if (qmEl) qmEl.value = ov.queueMaxSize ?? 32;
    $("#setHold").value = ov.restrictionHoldSeconds ?? 300;
    const dtFile = $("#setDeviceTokenFile");
    if (dtFile) dtFile.value = ov.deviceTokenFile || "";
    const dtIntl = $("#setDeviceTokenIntl");
    if (dtIntl) dtIntl.checked = !!ov.deviceTokenIntl;
    state.deviceTokenFeeders = Array.isArray(ov.deviceTokenFeeders) ? ov.deviceTokenFeeders : [];
    state.defaultFeeder = ov.defaultFeeder || "";
    renderDeviceTokenStatus(ov.deviceTokenStatus);
    renderFeeders();
    renderUpdateProxyOptions();
    renderUpdatePanel();
    renderLogRefreshUI();
  }

  function renderUpdateProxyOptions() {
    const sel = $("#setUpdateProxySlot");
    if (!sel) return;
    const ov = state.overview || {};
    const ust = state.updateStatus || {};
    const curVal = ust.proxySlot ?? ov.updateProxySlot ?? "";
    const opts = [
      { value: "", label: t("update.proxyDirect") },
      { value: "system", label: t("update.proxySystem") },
    ];
    (state.proxies || []).forEach((p) => {
      if (p && p.id) {
        opts.push({ value: p.id, label: p.name || p.url || p.id });
      }
    });
    const sig = opts.map((o) => `${o.value}\t${o.label}`).join("\n");
    if (sel.dataset.sig !== sig) {
      sel.innerHTML = opts.map((o) => `<option value="${esc(o.value)}">${esc(o.label)}</option>`).join("");
      sel.dataset.sig = sig;
    }
    sel.value = opts.some((o) => o.value === curVal) ? curVal : "";
    syncCustomSelect(sel);
  }

  function formatUnixTime(ts) {
    if (!ts) return "";
    try {
      return new Date(ts * 1000).toLocaleString(state.lang === "zh-CN" ? "zh-CN" : state.lang === "ru" ? "ru-RU" : "en-US", {
        month: "2-digit", day: "2-digit", hour: "2-digit", minute: "2-digit",
      });
    } catch {
      return "";
    }
  }

  function renderUpdatePanel() {
    const st = state.updateStatus || {};
    const ov = state.overview || {};
    const curVer = st.currentVersion || ov.version || "0.1.0";
    const commit = st.commit || ov.commit || "";
    const deployMode = st.deployMode || ov.deployMode || "binary";

    const aboutVer = $("#aboutAppVersion");
    if (aboutVer) aboutVer.textContent = `v${curVer}`;
    const aboutMeta = $("#aboutBuildMeta");
    if (aboutMeta) {
      const parts = ["workbuddy2api-pure"];
      if (commit) parts.push(commit);
      if (st.os && st.arch) parts.push(`${st.os}/${st.arch}`);
      aboutMeta.textContent = parts.join(" · ");
    }

    const modeTag = $("#updateModeTag");
    if (modeTag) {
      modeTag.textContent = deployMode === "docker" ? t("update.modeDocker") : t("update.modeBinary");
    }

    const badgeBtn = $("#updateBadgeBtn");
    const badgeLabel = $("#updateBadgeLabel");
    if (badgeBtn && badgeLabel) {
      const hasUpd = Boolean(st.updateAvailable && st.latestVersion);
      badgeBtn.hidden = !hasUpd;
      if (hasUpd) badgeLabel.textContent = `v${st.latestVersion}`;
    }

    const lastEl = $("#updateLastChecked");
    if (lastEl) {
      const ts = st.lastSuccess || st.lastAttempt || 0;
      lastEl.textContent = ts ? t("update.lastChecked", { time: formatUnixTime(ts) }) : t("update.neverChecked");
    }

    const dotEl = $("#updateStatusDot");
    const textEl = $("#updateStatusText");
    const latestTag = $("#updateLatestTag");
    const busyStates = ["downloading", "verifying", "installing", "restarting"];
    const isBusy = busyStates.includes(st.state) || state.updateReconnecting;

    if (dotEl && textEl) {
      if (st.state === "failed") {
        dotEl.className = "dot is-error";
        textEl.textContent = st.updateAvailable && st.latestVersion
          ? t("update.available", { latest: st.latestVersion, current: curVer })
          : t("update.upToDate", { ver: curVer });
      } else if (isBusy) {
        dotEl.className = "dot is-cooling";
        textEl.textContent = state.updateReconnecting
          ? t("update.stageReconnecting")
          : t(
              st.state === "downloading" ? "update.stageDownloading"
                : st.state === "verifying" ? "update.stageVerifying"
                  : st.state === "installing" ? "update.stageInstalling"
                    : "update.stageRestarting"
            );
      } else if (st.updateAvailable && st.latestVersion) {
        dotEl.className = "dot is-cooling";
        textEl.textContent = t("update.available", { latest: st.latestVersion, current: curVer });
      } else if (st.lastSuccess) {
        dotEl.className = "dot is-ready";
        textEl.textContent = t("update.upToDate", { ver: curVer });
      } else {
        dotEl.className = "dot is-ready";
        textEl.textContent = t("update.notChecked");
      }
    }

    if (latestTag) {
      if (st.latestVersion) {
        latestTag.hidden = false;
        latestTag.textContent = `v${st.latestVersion}`;
      } else {
        latestTag.hidden = true;
      }
    }

    const relLink = $("#updateReleaseLink");
    if (relLink) {
      if (st.releaseUrl && /^https?:\/\//i.test(st.releaseUrl)) {
        relLink.hidden = false;
        relLink.href = st.releaseUrl;
      } else {
        relLink.hidden = true;
      }
    }

    const checkBtn = $("#btnCheckUpdate");
    if (checkBtn) {
      checkBtn.disabled = Boolean(st.checking || isBusy);
      checkBtn.textContent = st.checking ? t("update.checkingBtn") : t("update.checkBtn");
    }

    const installBtn = $("#btnInstallUpdate");
    if (installBtn) {
      const canInstall = Boolean(st.updateAvailable && st.canSelfUpdate);
      installBtn.hidden = !canInstall && !isBusy;
      installBtn.disabled = Boolean(isBusy || st.checking);
      installBtn.textContent = isBusy ? t("update.installingBtn") : t("update.installBtn");
    }

    const errBanner = $("#updateErrorBanner");
    if (errBanner) {
      if (st.lastError) {
        errBanner.hidden = false;
        errBanner.textContent = st.lastError;
      } else {
        errBanner.hidden = true;
      }
    }

    const progWrap = $("#updateProgressWrap");
    const progFill = $("#updateProgressFill");
    const progText = $("#updateProgressText");
    const progPct = $("#updateProgressPct");
    if (progWrap && progFill && progText && progPct) {
      if (isBusy) {
        progWrap.hidden = false;
        let pct = 10;
        let label = t("update.stageDownloading");
        if (state.updateReconnecting || st.state === "restarting") {
          pct = 100;
          label = state.updateReconnecting ? t("update.stageReconnecting") : t("update.stageRestarting");
        } else if (st.state === "installing") {
          pct = 88;
          label = t("update.stageInstalling");
        } else if (st.state === "verifying") {
          pct = 75;
          label = t("update.stageVerifying");
        } else if (st.state === "downloading") {
          const rawPct = Number(st.progressPct || 0);
          pct = Math.max(8, Math.min(72, Math.round(rawPct * 0.72)));
          label = t("update.stageDownloading");
        }
        progFill.style.width = `${pct}%`;
        progText.textContent = label;
        progPct.textContent = `${pct}%`;
      } else {
        progWrap.hidden = true;
      }
    }

    const dockerBox = $("#updateDockerBox");
    const dockerReason = $("#updateDockerReason");
    const dockerCmd = $("#updateDockerCmd");
    if (dockerBox && dockerReason && dockerCmd) {
      const showBox = st.updateAvailable && st.canSelfUpdate === false;
      dockerBox.hidden = !showBox;
      if (showBox) {
        const reasonKey = st.selfUpdateReason === "docker_container"
          ? "update.reasonDocker"
          : st.selfUpdateReason === "readonly_binary"
            ? "update.reasonReadonly"
            : st.selfUpdateReason === "disabled_by_env"
              ? "update.reasonDisabled"
              : "update.reasonPlatform";
        dockerReason.textContent = t(reasonKey);
        dockerCmd.textContent = st.dockerUpgradeHint || "docker compose pull && docker compose up -d";
      }
    }

    const notesDetails = $("#updateNotesDetails");
    const notesText = $("#updateNotesText");
    if (notesDetails && notesText) {
      if (st.releaseNotes && st.releaseNotes.trim()) {
        notesDetails.hidden = false;
        notesText.textContent = st.releaseNotes.trim();
      } else {
        notesDetails.hidden = true;
      }
    }

    const autoEl = $("#setUpdateAutoCheck");
    if (autoEl) autoEl.checked = Boolean(st.autoCheck ?? ov.updateAutoCheck);

    const hasTok = Boolean(st.hasGithubToken ?? ov.hasUpdateGithubToken);
    const tokSrc = st.githubTokenSource ?? ov.updateGithubTokenSource ?? "";
    const tokBadge = $("#updateGithubTokenBadge");
    if (tokBadge) {
      tokBadge.hidden = !hasTok;
      if (hasTok) {
        tokBadge.textContent = tokSrc === "env" ? t("update.tokenEnvBadge") : t("update.tokenSavedBadge");
      }
    }
    const tokInput = $("#setUpdateGithubToken");
    if (tokInput) {
      tokInput.placeholder = hasTok ? t("update.tokenPlaceholderSaved") : t("update.tokenPlaceholder");
    }
    const tokClearBtn = $("#btnClearUpdateGithubToken");
    if (tokClearBtn) {
      tokClearBtn.hidden = tokSrc !== "config";
    }
  }

  async function loadUpdateStatus({ silent = true } = {}) {
    try {
      const st = await api("/api/admin/update/status");
      state.updateStatus = st;
      if (state.overview) {
        state.overview.updateAvailable = st.updateAvailable;
        state.overview.latestVersion = st.latestVersion || "";
        state.overview.updateAutoCheck = st.autoCheck;
        state.overview.updateProxySlot = st.proxySlot;
        state.overview.hasUpdateGithubToken = Boolean(st.hasGithubToken);
        state.overview.updateGithubTokenSource = st.githubTokenSource || "";
      }
      renderUpdateProxyOptions();
      renderUpdatePanel();
      if (["downloading", "verifying", "installing", "restarting"].includes(st.state)) {
        startUpdatePoll();
      }
    } catch (e) {
      if (!silent) showToast(e.message, true);
    }
  }

  function stopUpdatePoll() {
    if (state.updatePollTimer) {
      clearInterval(state.updatePollTimer);
      state.updatePollTimer = null;
    }
  }

  function startUpdatePoll() {
    if (state.updatePollTimer) return;
    state.updatePollTimer = setInterval(async () => {
      try {
        const st = await api("/api/admin/update/status");
        state.updateStatus = st;
        renderUpdatePanel();
        if (st.state === "restarting") {
          stopUpdatePoll();
          waitForRestartAndReload(st.targetVersion || st.latestVersion || "");
        } else if (st.state === "failed" || st.state === "idle") {
          stopUpdatePoll();
          if (st.state === "failed" && st.lastError) showToast(st.lastError, true);
        }
      } catch {
        stopUpdatePoll();
        const target = (state.updateStatus && (state.updateStatus.targetVersion || state.updateStatus.latestVersion)) || "";
        waitForRestartAndReload(target);
      }
    }, 800);
  }

  async function waitForRestartAndReload(targetVersion) {
    if (state.updateReconnecting) return;
    state.updateReconnecting = true;
    renderUpdatePanel();
    const deadline = Date.now() + 60000;
    let sawDown = false;
    while (Date.now() < deadline) {
      await new Promise((r) => setTimeout(r, 1200));
      try {
        const res = await fetch(apiUrl("/health"), { cache: "no-store" });
        if (!res.ok) {
          sawDown = true;
          continue;
        }
        const health = await res.json();
        const liveVer = String(health.version || "").replace(/^v/i, "");
        const target = String(targetVersion || "").replace(/^v/i, "");
        if ((target && liveVer === target) || (sawDown && liveVer)) {
          state.updateReconnecting = false;
          showToast(t("update.toastUpdated", { ver: liveVer || target }), false, true);
          setTimeout(() => location.reload(), 900);
          return;
        }
      } catch {
        sawDown = true;
      }
    }
    state.updateReconnecting = false;
    renderUpdatePanel();
    showToast(t("update.toastRestartTimeout"), true);
  }

  async function handleCheckUpdate() {
    if (state.updateStatus) {
      state.updateStatus.checking = true;
      renderUpdatePanel();
    }
    try {
      const st = await api("/api/admin/update/check", { method: "POST" });
      state.updateStatus = st;
      if (state.overview) {
        state.overview.updateAvailable = st.updateAvailable;
        state.overview.latestVersion = st.latestVersion || "";
      }
      renderUpdatePanel();
      if (st.lastError) {
        showToast(st.lastError, true);
      } else if (st.updateAvailable && st.latestVersion) {
        showToast(t("update.toastFound", { ver: st.latestVersion }), false, true);
      } else {
        showToast(t("update.toastUpToDate", { ver: st.currentVersion || "0.1.0" }), false, true);
      }
    } catch (e) {
      if (state.updateStatus) state.updateStatus.checking = false;
      renderUpdatePanel();
      showToast(e.message, true);
    }
  }

  async function handleInstallUpdate() {
    const st = state.updateStatus || {};
    const targetVer = st.latestVersion || "";
    if (!targetVer) return;
    const ok = await confirmDialog(
      t("update.confirmTitle", { ver: targetVer }),
      t("update.confirmBody")
    );
    if (!ok) return;
    try {
      const res = await fetch(apiUrl("/api/admin/update/install"), {
        method: "POST",
        credentials: "same-origin",
        headers: { "Content-Type": "application/json" },
      });
      const data = await res.json().catch(() => ({}));
      if (!res.ok) {
        if (data.status) {
          state.updateStatus = data.status;
          renderUpdatePanel();
        }
        throw new Error(data?.error?.message || `HTTP ${res.status}`);
      }
      state.updateStatus = data;
      renderUpdatePanel();
      startUpdatePoll();
    } catch (e) {
      showToast(e.message, true);
    }
  }

  function accountLabelByUID(uid) {
    const acc = (state.accounts || []).find((a) => a.uid === uid);
    if (!acc) return uid.slice(0, 8) + "…";
    return acc.nickname || acc.email || uid.slice(0, 8) + "…";
  }

  function renderFeeders() {
    const list = state.deviceTokenFeeders || [];
    const tabCount = $("#tabCountFeeders");
    if (tabCount) tabCount.textContent = String(list.length);
    const toolbar = $("#feederToolbar");
    if (toolbar) toolbar.hidden = list.length === 0;
    const moreWrap = $("#feedersMoreWrap");
    const moreBtn = $("#btnFeedersShowMore");
    const box = $("#feedersList");
    if (!box) return;
    if (!list.length) {
      if (moreWrap) moreWrap.hidden = true;
      box.innerHTML = `<div class="empty-state">${esc(t("feeders.empty"))}</div>`;
      return;
    }
    const statusMap = {};
    const stFeeders = (state.overview && state.overview.deviceTokenStatus && state.overview.deviceTokenStatus.feeders) || [];
    stFeeders.forEach((sf) => { statusMap[sf.name] = sf; });
    const activeUIDs = new Set((state.accounts || []).map((a) => a.uid));

    const q = (state.feederSearch || "").trim().toLowerCase();
    const filter = state.feederStatusFilter || "all";

    const filtered = list.filter((f) => {
      const sf = state.feederTests[f.name] || statusMap[f.name] || {};
      const enabled = f.enabled !== false;
      const isPendingErr = !!(sf.error && sf.error.includes("待测试"));
      const isReady = enabled && sf.ready && !sf.error;
      const isError = enabled && !!sf.error && !isPendingErr;
      if (filter === "ready" && !isReady) return false;
      if (filter === "error" && !isError) return false;
      if (filter === "disabled" && enabled) return false;
      if (q) {
        const uids = (Array.isArray(f.uids) ? f.uids : []).filter((uid) => activeUIDs.has(uid));
        const hay = [
          f.name,
          f.url || "",
          f.path || "",
          ...uids,
          ...uids.map(accountLabelByUID),
        ].join(" ").toLowerCase();
        if (!hay.includes(q)) return false;
      }
      return true;
    });

    if (!filtered.length) {
      if (moreWrap) moreWrap.hidden = true;
      box.innerHTML = `<div class="empty-state">${esc(t("feeders.emptyFiltered"))}</div>`;
      return;
    }

    const limit = state.feederLimit || 20;
    const visible = filtered.slice(0, limit);
    const remaining = filtered.length - visible.length;
    if (moreWrap && moreBtn) {
      moreWrap.hidden = remaining <= 0;
      if (remaining > 0) moreBtn.textContent = t("feeders.showMore", { count: remaining });
    }

    box.innerHTML = visible.map((f) => {
      const sf = state.feederTests[f.name] || statusMap[f.name] || {};
      const isDefault = state.defaultFeeder && state.defaultFeeder === f.name;
      const enabled = f.enabled !== false;
      const modeLabel = f.url ? "HTTP" : t("feeders.modeFileShort");
      const target = f.url || f.path || "";
      const keyLabel = f.url ? (f.hasApiKey ? t("feeders.hasKey") : t("feeders.noKey")) : "";
      const isPendingErr = !!(sf.error && sf.error.includes("待测试"));

      let dotCls = "";
      let stateText = t("feeders.statusPending");
      if (!enabled) {
        stateText = t("feeders.statusDisabled");
      } else if (sf.ready && !sf.error) {
        dotCls = "is-ready";
        const lat = sf.latencyMs ? ` · ${sf.latencyMs}ms` : "";
        stateText = `${sf.masked || "***"} · ${sf.length || 0}B${lat}`;
      } else if (sf.error) {
        dotCls = isPendingErr ? "is-warn" : "is-error";
        stateText = isPendingErr ? t("feeders.statusPending") : sf.error;
      }

      const uids = (Array.isArray(f.uids) ? f.uids : []).filter((uid) => activeUIDs.has(uid));
      const bindParts = [];
      let bindTitle = "";
      if (uids.length) {
        const labels = uids.map(accountLabelByUID);
        const fullList = labels.join(t("feeders.listSep"));
        const shortList = labels.length > 2
          ? `${labels.slice(0, 2).join(t("feeders.listSep"))} +${labels.length - 2}`
          : fullList;
        bindParts.push(t("feeders.bindAccounts", { list: shortList }));
        bindTitle = t("feeders.bindAccounts", { list: fullList });
      }
      const bindText = bindParts.length ? bindParts.join(" · ") : (isDefault ? t("feeders.bindDefault") : t("feeders.bindNone"));

      return `
        <div class="row-item is-clickable" data-feeder-row="${esc(f.name)}" title="${esc(t("common.edit"))}">
          <div class="row-item-main">
            <div class="feeder-title-line">
              <span class="feeder-status-dot ${dotCls}" aria-hidden="true"></span>
              <span class="row-item-title">${esc(f.name)}</span>
              ${isDefault ? `<span class="feeder-default-tag">${esc(t("feeders.defaultTag"))}</span>` : ""}
              <span class="muted feeder-mode-meta">${esc(modeLabel)}${esc(keyLabel)}</span>
            </div>
            <span class="row-item-sub mono">${esc(target)}</span>
            <div class="feeder-meta-line">
              <span class="mono ${sf.error && !isPendingErr ? "feeder-err-text" : ""}">${esc(stateText)}</span>
              <span class="feeder-sep">·</span>
              <span class="feeder-bind-text"${bindTitle ? ` title="${esc(bindTitle)}"` : ""}>${esc(bindText)}</span>
            </div>
          </div>
          <div class="row-item-actions feeder-actions">
            <button type="button" class="btn-action-text" data-feeder-test="${esc(f.name)}">${esc(t("common.test"))}</button>
            <button type="button" class="switch" role="switch" aria-checked="${enabled ? "true" : "false"}" aria-label="${esc(t("feeders.toggleAria", { name: f.name }))}" data-feeder-toggle="${esc(f.name)}"><span class="switch-thumb"></span></button>
          </div>
        </div>`;
    }).join("");
  }

  function setFeederMode(mode) {
    const m = mode === "file" ? "file" : "http";
    state.feederMode = m;
    $$("[data-feeder-mode]").forEach((b) => {
      b.classList.toggle("is-active", b.dataset.feederMode === m);
    });
    const hf = $("#feederHttpFields");
    const ff = $("#feederFileFields");
    if (hf) hf.hidden = m !== "http";
    if (ff) ff.hidden = m !== "file";
  }

  function updateFeederPickedMeta() {
    const activeUIDs = new Set((state.accounts || []).map((a) => a.uid));
    let n = 0;
    if (state.feederSelectedUIDs) {
      state.feederSelectedUIDs.forEach((uid) => {
        if (activeUIDs.has(uid)) n++;
      });
    }
    const countEl = $("#feederPickedCount");
    const clearBtn = $("#feederClearPickedBtn");
    if (countEl) countEl.textContent = n > 0 ? t("feeders.pickedCount", { n }) : "";
    if (clearBtn) clearBtn.hidden = n === 0;
  }

  function renderFeederAccountsPicker() {
    const box = $("#feederAccountsPicker");
    if (!box) return;
    const accts = state.accounts || [];
    const searchEl = $("#feederAccountSearch");
    if (searchEl) searchEl.hidden = accts.length < 6;
    updateFeederPickedMeta();
    if (!accts.length) {
      box.innerHTML = `<span class="muted" style="font-size:12px">${esc(t("feeders.noAccountsHint"))}</span>`;
      return;
    }
    const otherBound = {};
    (state.deviceTokenFeeders || []).forEach((f) => {
      if (f.name === state.editingFeederName) return;
      (Array.isArray(f.uids) ? f.uids : []).forEach((uid) => {
        if (!otherBound[uid]) otherBound[uid] = f.name;
      });
    });
    const q = (state.feederAccountSearch || "").trim().toLowerCase();
    const visible = q
      ? accts.filter((a) => `${a.nickname || ""} ${a.email || ""} ${a.uid || ""}`.toLowerCase().includes(q))
      : accts;
    if (!visible.length) {
      box.innerHTML = `<span class="muted" style="font-size:12px">${esc(t("feeders.accountNoMatch"))}</span>`;
      return;
    }
    const selected = state.feederSelectedUIDs || new Set();
    box.innerHTML = visible.map((a) => {
      const label = a.nickname || a.email || a.uid.slice(0, 12);
      const shortUID = a.uid.length > 14 ? a.uid.slice(0, 8) + "…" + a.uid.slice(-4) : a.uid;
      const other = otherBound[a.uid];
      return `
        <label class="feeder-account-opt">
          <input type="checkbox" value="${esc(a.uid)}" ${selected.has(a.uid) ? "checked" : ""}>
          <span>${esc(label)}</span>
          ${other ? `<span class="feeder-account-other">${esc(t("feeders.boundToOther", { name: other }))}</span>` : ""}
          <span class="feeder-account-uid mono">${esc(shortUID)}</span>
        </label>`;
    }).join("");
  }

  function showFeederModalMsg(text, isOk) {
    const el = $("#feederModalMsg");
    if (!el) return;
    el.className = isOk ? "feeder-ok-msg" : "login-error";
    el.textContent = text;
    el.hidden = !text;
  }

  function openFeederModal(name) {
    const existing = name ? (state.deviceTokenFeeders || []).find((f) => f.name === name) : null;
    state.editingFeederName = existing ? existing.name : null;
    $("#feederModalTitle").textContent = existing ? t("feeders.modalEditTitle", { name: existing.name }) : t("feeders.modalAddTitle");
    const nameEl = $("#feederNameInput");
    nameEl.value = existing ? existing.name : "";
    nameEl.disabled = !!existing;
    const mode = existing && !existing.url && existing.path ? "file" : "http";
    setFeederMode(mode);
    $("#feederUrlInput").value = existing ? (existing.url || "") : "";
    const keyEl = $("#feederApiKeyInput");
    keyEl.value = "";
    keyEl.placeholder = existing && existing.hasApiKey ? t("feeders.apiKeySavedPlaceholder") : t("feeders.apiKeyPlaceholder");
    $("#feederClearKeyWrap").hidden = !(existing && existing.hasApiKey);
    $("#feederClearKeyInput").checked = false;
    $("#feederPathInput").value = existing ? (existing.path || "") : "";
    $("#feederDefaultInput").checked = existing ? state.defaultFeeder === existing.name : !(state.deviceTokenFeeders || []).length;
    const feederDelBtn = $("#feederDeleteBtn");
    if (feederDelBtn) feederDelBtn.hidden = !existing;
    const activeUIDs = new Set((state.accounts || []).map((a) => a.uid));
    state.feederSelectedUIDs = new Set(
      (existing && Array.isArray(existing.uids) ? existing.uids : []).filter((uid) => activeUIDs.has(uid))
    );
    state.feederAccountSearch = "";
    const accSearchEl = $("#feederAccountSearch");
    if (accSearchEl) accSearchEl.value = "";
    renderFeederAccountsPicker();
    showFeederModalMsg("", false);
    openModal("#feederModal");
    (existing ? (mode === "http" ? $("#feederUrlInput") : $("#feederPathInput")) : nameEl).focus();
  }

  function readFeederModalPayload() {
    const mode = state.feederMode || "http";
    const name = ($("#feederNameInput").value || "").trim();
    const url = mode === "http" ? ($("#feederUrlInput").value || "").trim() : "";
    const apiKey = mode === "http" ? ($("#feederApiKeyInput").value || "").trim() : "";
    const clearApiKey = mode === "http" && !!$("#feederClearKeyInput").checked;
    const path = mode === "file" ? ($("#feederPathInput").value || "").trim() : "";
    const uids = Array.from(state.feederSelectedUIDs || []);
    const existing = state.editingFeederName
      ? (state.deviceTokenFeeders || []).find((f) => f.name === state.editingFeederName)
      : null;
    return {
      name,
      url,
      apiKey,
      clearApiKey,
      path,
      uids,
      uidPrefixes: [],
      enabled: existing ? existing.enabled !== false : true,
      setDefault: !!$("#feederDefaultInput").checked,
    };
  }

  function applyFeederResponse(res) {
    if (!res) return;
    if (Array.isArray(res.deviceTokenFeeders)) state.deviceTokenFeeders = res.deviceTokenFeeders;
    if (typeof res.defaultFeeder === "string") state.defaultFeeder = res.defaultFeeder;
    if (res.deviceTokenStatus) {
      if (state.overview) state.overview.deviceTokenStatus = res.deviceTokenStatus;
      renderDeviceTokenStatus(res.deviceTokenStatus);
    }
    renderFeeders();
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
    syncCustomSelect($("#drawerProxySlot"));
    $("#drawerProxyUrl").value = acc.proxyUrl || "";
    $("#drawerPriority").value = String(Number(acc.priority || 0));
    $("#drawerNote").value = acc.note || "";
    $("#btnUnbanAccount").hidden = !acc.banned;
    const isCliAcc = isCLIChannelAccount(acc);
    const creditsBtn = $("#btnFetchCredits");
    if (creditsBtn) {
      creditsBtn.classList.toggle("is-warning-action", isCliAcc);
      creditsBtn.title = t(isCliAcc ? "drawer.creditsTitleCli" : "drawer.creditsTitle");
    }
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

    const creditsCard = $("#drawerCreditsCard");
    if (creditsCard) {
      const cm = computeCreditsMetrics(acc.credits);
      if (cm) {
        const tier = acc.credits.isPaidUser ? t("drawer.kvPaid") : t("drawer.kvFree");
        const toneCls = cm.tone ? ` ${cm.tone}` : "";
        const pctLabel = cm.hasTotal ? `${Math.round(cm.pct)}%` : "—";
        const hist = Array.isArray(acc.creditHistory) ? acc.creditHistory.slice(-6).reverse() : [];
        const histHtml = hist.length
          ? `<div class="drawer-credit-history">
              ${hist.map((h) => {
                const d = Number(h.delta || 0);
                const dCls = d > 0 ? " is-pos" : (d < 0 ? " is-neg" : "");
                const dText = d > 0 ? `+${fmtCredits(d)}` : (d < 0 ? fmtCredits(d) : "—");
                return `<div class="drawer-credit-history-row">
                  <span class="muted">${esc(fmtTime(h.at))}</span>
                  <span class="drawer-credit-history-remain">${esc(fmtNum(h.remain))}</span>
                  <span class="drawer-credit-history-delta${dCls}">${esc(dText)}</span>
                </div>`;
              }).join("")}
            </div>`
          : "";
        creditsCard.innerHTML = `
          <div class="drawer-credit-head">
            <div class="drawer-credit-title-row">
              <span>${esc(t("drawer.kvCredits"))}</span>
              <span class="drawer-credit-tier">${esc(tier)}</span>
            </div>
            <span class="drawer-credit-pct${toneCls}">${esc(pctLabel)}</span>
          </div>
          ${cm.hasTotal ? `<div class="credit-bar is-lg"><div class="credit-bar-fill${toneCls}" style="width:${cm.pct.toFixed(1)}%"></div></div>` : ""}
          <div class="drawer-credit-stats">
            <div class="drawer-credit-stat">
              <span class="drawer-credit-stat-label">${esc(t("drawer.kvCreditsRemain"))}</span>
              <span class="drawer-credit-stat-val">${esc(fmtNum(cm.remain))}</span>
            </div>
            <div class="drawer-credit-stat">
              <span class="drawer-credit-stat-label">${esc(t("drawer.kvCreditsUsed"))}</span>
              <span class="drawer-credit-stat-val">${esc(cm.hasUsed ? fmtNum(cm.used) : "—")}</span>
            </div>
            <div class="drawer-credit-stat">
              <span class="drawer-credit-stat-label">${esc(t("drawer.kvCreditsSize"))}</span>
              <span class="drawer-credit-stat-val">${esc(cm.hasTotal ? fmtNum(cm.size) : "—")}</span>
            </div>
          </div>
          ${!cm.hasTotal ? `<div class="drawer-credit-note">${esc(t("drawer.creditsTotalUnknownNote"))}</div>` : ""}
          ${acc.credits.updatedAt ? `<div class="drawer-credit-foot">${esc(t("accounts.creditsUpdatedTip", { time: fmtTimeWithRel(acc.credits.updatedAt, "past") }))}</div>` : ""}
          ${histHtml}`;
        creditsCard.hidden = false;
      } else {
        creditsCard.hidden = true;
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
      const cm = computeCreditsMetrics(acc.credits);
      const tier = acc.credits.isPaidUser ? t("drawer.kvPaid") : t("drawer.kvFree");
      const creditText = cm && cm.hasTotal
        ? `${fmtNum(cm.remain)} / ${fmtNum(cm.size)} (${t("drawer.kvCreditsUsed")} ${fmtNum(cm.used)}) · ${tier}`
        : `${fmtNum(cm ? cm.remain : acc.credits.remain)} (${t("drawer.creditsTotalUnknownShort")}) · ${tier}`;
      lcRows.push(kvRow(t("drawer.kvCredits"), creditText));
      if (acc.credits.updatedAt) {
        lcRows.push(kvRow(t("drawer.kvCreditsAt"), fmtTimeWithRel(acc.credits.updatedAt, "past")));
      }
    }
    if (acc.balanceUntil && acc.balanceUntil > nowSec) {
      lcRows.push(kvRow(t("drawer.kvBalanceUntil"), fmtTimeWithRel(acc.balanceUntil, "future"), "is-warning"));
    }
    const cdDetails = normalizeCooldownDetails(acc, nowSec);
    if (cdDetails.length) {
      const cdHtml = cdDetails
        .map((item) => `<div class="cooldown-item" title="${esc(formatCooldownTip(item))}">`
          + `<span>${esc(formatCooldownLine(item))} (${esc(fmtRelFuture(item.resetAt))})</span>`
          + `<button type="button" class="btn-link cooldown-clear-btn" data-clear-cooldown-uid="${esc(acc.uid)}" data-clear-cooldown-model="${esc(item.model)}">${esc(t("accounts.clearCooldown"))}</button>`
          + `</div>`)
        .join("");
      lcRows.push(`<dt>${esc(t("drawer.kvCooldowns"))}</dt><dd class="is-warning">${cdHtml}</dd>`);
    }
    lcRows.push(kvRow(t("drawer.kvInflight"), String(acc.inflight || 0)));
    const lcEl = $("#drawerLifecycle");
    if (lcEl) lcEl.innerHTML = lcRows.join("");

    const refreshSrcEl = $("#drawerRefreshSrc");
    if (refreshSrcEl) refreshSrcEl.textContent = acc.authRefreshSource || "plugin";
    const pfRows = [];
    pfRows.push(kvRow(t("drawer.kvHasRefresh"), acc.hasRefreshToken ? t("drawer.kvYes") : t("drawer.kvNo"), acc.hasRefreshToken ? "is-success" : "is-warning"));
    const dtDisplay = acc.hasDeviceToken
      ? `${t("drawer.kvYes")} · ${turingText(acc.turingMode)}`
      : (acc.turingMode === "feeder_pending" ? turingText(acc.turingMode) : `${t("drawer.kvNo")} · ${turingText(acc.turingMode)}`);
    pfRows.push(kvRow(t("drawer.kvHasDevice"), dtDisplay));
    pfRows.push(kvRow(t("drawer.kvClient"), `${acc.clientProduct || "—"} ${acc.clientVersion || ""}`.trim()));
    if (acc.authChannel) {
      pfRows.push(kvRow(t("drawer.kvAuthChannel"), acc.authChannel, isCliAcc ? "is-warning" : ""));
    }
    if (acc.turingChannel) {
      pfRows.push(kvRow(t("drawer.kvTuringChannel"), acc.turingChannel));
    }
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

    loadDrawerUsage(uid);

    const bd = $("#drawerBackdrop");
    const dr = $("#inspectorDrawer");
    bd.hidden = false;
    dr.hidden = false;
    requestAnimationFrame(() => {
      bd.classList.add("is-open");
      dr.classList.add("is-open");
    });
  }

  function buildUsageLineSVG(hourly) {
    const pts = (Array.isArray(hourly) ? hourly : []).map((h) => ({
      label: h.label || "",
      tokens: (Number(h.promptTokens) || 0) + (Number(h.completionTokens) || 0),
      requests: Number(h.requests) || 0,
      errors: Number(h.errors) || 0,
    }));
    const maxTok = pts.reduce((m, p) => Math.max(m, p.tokens), 0);
    if (!pts.length || maxTok <= 0) {
      return `<div class="usage-chart-empty">${esc(t("drawer.usageEmpty"))}</div>`;
    }
    const W = 400;
    const H = 104;
    const padX = 6;
    const padY = 10;
    const innerW = W - padX * 2;
    const innerH = H - padY * 2;
    const stepX = pts.length > 1 ? innerW / (pts.length - 1) : 0;

    const coords = pts.map((p, i) => {
      const x = padX + stepX * i;
      const y = padY + innerH * (1 - p.tokens / maxTok);
      return { x, y, ...p };
    });

    const linePath = coords.map((c, i) => `${i === 0 ? "M" : "L"}${c.x.toFixed(1)},${c.y.toFixed(1)}`).join(" ");
    const areaPath = `${linePath} L${coords[coords.length - 1].x.toFixed(1)},${(padY + innerH).toFixed(1)} L${coords[0].x.toFixed(1)},${(padY + innerH).toFixed(1)} Z`;

    const midY = (padY + innerH / 2).toFixed(1);
    const botY = (padY + innerH).toFixed(1);
    const dots = coords
      .filter((c) => c.tokens > 0 || c.requests > 0)
      .map((c) => {
        const tip = `${c.label} · ${fmtCompact(c.tokens)} tok · ${c.requests} req${c.errors ? ` (${c.errors} err)` : ""}`;
        return `<circle class="usage-chart-dot${c.errors ? " is-err" : ""}" cx="${c.x.toFixed(1)}" cy="${c.y.toFixed(1)}" r="3"><title>${esc(tip)}</title></circle>`;
      }).join("");

    const firstLabel = pts[0].label;
    const midLabel = pts[Math.floor(pts.length / 2)].label;
    const lastLabel = pts[pts.length - 1].label;

    return `
      <div class="usage-chart-wrap">
        <svg class="usage-chart-svg" viewBox="0 0 ${W} ${H}" role="img" aria-label="Token usage trend">
          <line class="usage-chart-grid" x1="${padX}" y1="${padY}" x2="${W - padX}" y2="${padY}"></line>
          <line class="usage-chart-grid" x1="${padX}" y1="${midY}" x2="${W - padX}" y2="${midY}"></line>
          <line class="usage-chart-grid" x1="${padX}" y1="${botY}" x2="${W - padX}" y2="${botY}"></line>
          <path class="usage-chart-area" d="${areaPath}"></path>
          <path class="usage-chart-line" d="${linePath}"></path>
          ${dots}
        </svg>
        <div class="usage-chart-axis">
          <span>${esc(firstLabel)}</span>
          <span>${esc(midLabel)}</span>
          <span>${esc(t("drawer.usagePeak", { val: fmtCompact(maxTok) }))}</span>
          <span>${esc(lastLabel)}</span>
        </div>
      </div>`;
  }

  function renderDrawerUsage(data) {
    const body = $("#drawerUsageBody");
    if (!body) return;
    const sum = (data && data.summary) || {};
    const totalReq = Number(sum.requests) || 0;
    const totalTok = Number(sum.totalTokens) || 0;
    const inTok = Number(sum.promptTokens) || 0;
    const outTok = Number(sum.completionTokens) || 0;
    const cacheRate = Number(sum.cacheHitRate) || 0;
    const okRate = Number(sum.successRate) || 0;
    const ttft = Number(sum.avgTtftMs) || 0;
    const models = (data && Array.isArray(data.byModel) ? data.byModel : []).slice(0, 5);

    const metricsHTML = `
      <div class="drawer-usage-metrics">
        <div class="drawer-usage-metric">
          <span class="drawer-usage-metric-label">${esc(t("drawer.usageTotalTokens"))}</span>
          <span class="drawer-usage-metric-val">${esc(fmtCompact(totalTok))}</span>
          <span class="drawer-usage-metric-sub">${ttft > 0 ? esc(t("drawer.usageAvgTtft", { ms: ttft })) : "—"}</span>
        </div>
        <div class="drawer-usage-metric">
          <span class="drawer-usage-metric-label">${esc(t("drawer.usageInputOutput"))}</span>
          <span class="drawer-usage-metric-val">${esc(fmtCompact(inTok))} / ${esc(fmtCompact(outTok))}</span>
          <span class="drawer-usage-metric-sub">${sum.reasoningTokens ? `R ${esc(fmtCompact(sum.reasoningTokens))}` : "—"}</span>
        </div>
        <div class="drawer-usage-metric">
          <span class="drawer-usage-metric-label">${esc(t("drawer.usageCacheHit"))}</span>
          <span class="drawer-usage-metric-val">${esc(cacheRate.toFixed(1))}%</span>
          <span class="drawer-usage-metric-sub">${esc(fmtCompact(sum.cachedTokens || 0))}</span>
        </div>
        <div class="drawer-usage-metric">
          <span class="drawer-usage-metric-label">${esc(t("drawer.usageRequests"))}</span>
          <span class="drawer-usage-metric-val">${esc(fmtNum(totalReq))}</span>
          <span class="drawer-usage-metric-sub">${totalReq > 0 ? esc(t("drawer.usageReqSub", { rate: okRate })) : "—"}</span>
        </div>
      </div>`;

    const chartHTML = totalReq > 0
      ? buildUsageLineSVG(data.hourly)
      : `<div class="usage-chart-empty">${esc(t("drawer.usageEmpty"))}</div>`;

    const modelsHTML = models.length
      ? `<div class="usage-model-list">${models.map((m) => `
          <div class="usage-model-row">
            <span class="usage-model-name mono" title="${esc(m.model)}">${esc(m.model)}</span>
            <span class="usage-model-val mono">${esc(fmtCompact(m.totalTokens || 0))} · ${esc(t("drawer.usageModelReqs", { n: m.requests || 0 }))}</span>
          </div>`).join("")}</div>`
      : "";

    body.innerHTML = metricsHTML + chartHTML + modelsHTML;
  }

  async function loadDrawerUsage(uid) {
    const body = $("#drawerUsageBody");
    if (!body || !uid) return;
    const range = state.drawerUsageRange || "24h";
    $$("[data-drawer-usage-range]").forEach((b) => {
      b.classList.toggle("is-active", b.dataset.drawerUsageRange === range);
    });
    const seq = (state.drawerUsageReqSeq = (state.drawerUsageReqSeq || 0) + 1);
    body.innerHTML = `<div class="usage-chart-empty">${esc(t("drawer.usageLoading"))}</div>`;
    try {
      const data = await api(`/api/admin/stats?range=${encodeURIComponent(range)}&uid=${encodeURIComponent(uid)}`);
      if (seq !== state.drawerUsageReqSeq || state.selectedUID !== uid) return;
      renderDrawerUsage(data);
    } catch (err) {
      if (seq !== state.drawerUsageReqSeq || state.selectedUID !== uid) return;
      body.innerHTML = `<div class="usage-chart-empty">${esc(t("drawer.usageLoadErr"))}: ${esc(err.message)}</div>`;
    }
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

  function isCLIChannelAccount(acc) {
    if (!acc) return false;
    if (typeof acc.isCliChannel === "boolean") return acc.isCliChannel;
    const authCh = String(acc.authChannel || "").trim().toLowerCase();
    if (authCh.includes("cli")) return true;
    const rev = String(acc.protocolRev || "").trim().toLowerCase();
    if (rev.includes("cli")) return true;
    const tch = String(acc.turingChannel || "").trim().toLowerCase();
    if (tch && (tch === "cli" || tch.startsWith("cli-") || tch.startsWith("cli_") || tch.endsWith("-cli") || tch.endsWith("_cli"))) {
      return true;
    }
    return false;
  }

  function formatChannelTag(acc) {
    if (!acc) return "CLI";
    const parts = [];
    if (acc.authChannel) parts.push(acc.authChannel);
    if (acc.protocolRev && !parts.includes(acc.protocolRev)) parts.push(acc.protocolRev);
    if (!parts.length && acc.turingChannel) parts.push(acc.turingChannel);
    return parts.length ? parts.join(" / ") : "CLI";
  }

  function computeCreditsMetrics(credits) {
    if (!credits) return null;
    const size = Math.max(0, Number(credits.size || 0));
    const rawUsed = Math.max(0, Number(credits.used || 0));
    const remain = credits.remain != null ? Math.max(0, Number(credits.remain)) : Math.max(0, size - rawUsed);
    const hasTotal = size > 0;
    const used = hasTotal && rawUsed === 0 && remain < size
      ? Math.max(0, Math.round((size - remain) * 100) / 100)
      : rawUsed;
    const hasUsed = hasTotal || rawUsed > 0;
    const pct = hasTotal ? Math.max(0, Math.min(100, (remain / size) * 100)) : 0;
    const tone = !hasTotal ? "" : (pct <= 10 ? "is-danger" : (pct <= 30 ? "is-warning" : ""));
    return { remain, used, size, hasTotal, hasUsed, pct, tone };
  }

  /* Custom Select Component (Progressive Enhancement over native <select>) */
  const SELECT_CHEVRON_SVG = `<svg class="ui-select-chevron" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="m6 9 6 6 6-6"/></svg>`;
  const SELECT_CHECK_SVG = `<svg class="ui-select-check" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M20 6 9 17l-5-5"/></svg>`;

  let activeSelectMenu = null;
  let activeSelectState = null;

  function closeCustomSelect(restoreFocus = false) {
    if (!activeSelectState) return;
    const st = activeSelectState;
    const menu = activeSelectMenu;
    activeSelectState = null;
    activeSelectMenu = null;
    st.trigger.setAttribute("aria-expanded", "false");
    st.activeIndex = -1;
    if (menu) {
      menu.classList.remove("is-open");
      menu.classList.add("is-closing");
      setTimeout(() => menu.remove(), 140);
    }
    if (restoreFocus && st.trigger) st.trigger.focus();
  }

  function syncCustomSelect(selectEl) {
    if (!selectEl || !selectEl._uiSelect) return;
    const { trigger, labelEl, valueEl } = selectEl._uiSelect;
    const opts = Array.from(selectEl.options || []);
    const cur = opts.find((o) => o.value === selectEl.value) || opts[0];
    const dot = cur ? cur.dataset.dot : "";
    const oldDot = valueEl.querySelector(".dot");
    if (oldDot) oldDot.remove();
    if (dot) {
      const dotEl = document.createElement("span");
      dotEl.className = `dot is-${dot}`;
      dotEl.setAttribute("aria-hidden", "true");
      valueEl.insertBefore(dotEl, labelEl);
    }
    labelEl.textContent = cur ? cur.textContent.trim() : "—";
    trigger.disabled = Boolean(selectEl.disabled);
    const aria = selectEl.getAttribute("aria-label");
    if (aria) trigger.setAttribute("aria-label", aria);
    else trigger.removeAttribute("aria-label");
  }

  function syncAllCustomSelects() {
    $$("select.select").forEach(syncCustomSelect);
  }

  function positionSelectMenu(trigger, menu) {
    const rect = trigger.getBoundingClientRect();
    const minW = Math.max(rect.width, 132);
    menu.style.minWidth = `${Math.round(minW)}px`;
    const mw = Math.max(menu.offsetWidth || minW, minW);
    const mh = Math.min(menu.scrollHeight || 160, 268);
    let left = rect.left;
    if (left + mw > window.innerWidth - 8) left = window.innerWidth - mw - 8;
    if (left < 8) left = 8;
    let top = rect.bottom + 6;
    let originY = "top";
    if (top + mh > window.innerHeight - 12 && rect.top - mh - 6 > 8) {
      top = rect.top - mh - 6;
      originY = "bottom";
    }
    menu.style.left = `${Math.round(left)}px`;
    menu.style.top = `${Math.round(top)}px`;
    menu.style.transformOrigin = `center ${originY}`;
  }

  function setSelectMenuActiveIndex(index) {
    if (!activeSelectMenu || !activeSelectState) return;
    const items = Array.from(activeSelectMenu.querySelectorAll(".ui-select-option:not(:disabled)"));
    if (!items.length) return;
    const next = ((index % items.length) + items.length) % items.length;
    items.forEach((btn, i) => btn.classList.toggle("is-active", i === next));
    activeSelectState.activeIndex = next;
    items[next].scrollIntoView({ block: "nearest" });
  }

  function openCustomSelect(selectEl) {
    const st = selectEl._uiSelect;
    if (!st || selectEl.disabled) return;
    if (activeSelectState === st) {
      closeCustomSelect(false);
      return;
    }
    closeRowMenu();
    closeCustomSelect(false);

    const isCompact = selectEl.classList.contains("select-compact");
    const menu = document.createElement("div");
    menu.className = "ui-select-menu" + (isCompact ? " is-compact" : "");
    menu.setAttribute("role", "listbox");

    const opts = Array.from(selectEl.options || []);
    let selectedEnabledIdx = 0;
    let enabledCounter = 0;
    opts.forEach((opt) => {
      const btn = document.createElement("button");
      btn.type = "button";
      btn.className = "ui-select-option" + (isCompact ? " is-compact-dot" : "");
      btn.setAttribute("role", "option");
      const isSelected = opt.value === selectEl.value;
      btn.setAttribute("aria-selected", isSelected ? "true" : "false");
      btn.disabled = Boolean(opt.disabled);
      if (!btn.disabled && isSelected) selectedEnabledIdx = enabledCounter;
      if (!btn.disabled) enabledCounter += 1;

      const dotHTML = opt.dataset.dot
        ? `<span class="dot is-${esc(opt.dataset.dot)}" aria-hidden="true"></span>`
        : "";
      btn.innerHTML = `<span class="ui-select-option-main">${dotHTML}<span class="ui-select-option-label">${esc(opt.textContent.trim())}</span></span>${SELECT_CHECK_SVG}`;
      btn.addEventListener("click", () => {
        if (opt.disabled) return;
        const changed = selectEl.value !== opt.value;
        selectEl.value = opt.value;
        syncCustomSelect(selectEl);
        closeCustomSelect(true);
        if (changed) selectEl.dispatchEvent(new Event("change", { bubbles: true }));
      });
      btn.addEventListener("pointerenter", () => {
        if (btn.disabled) return;
        const enabled = Array.from(menu.querySelectorAll(".ui-select-option:not(:disabled)"));
        const idx = enabled.indexOf(btn);
        if (idx >= 0) {
          enabled.forEach((b, i) => b.classList.toggle("is-active", i === idx));
          if (activeSelectState) activeSelectState.activeIndex = idx;
        }
      });
      menu.appendChild(btn);
    });

    document.body.appendChild(menu);
    activeSelectMenu = menu;
    activeSelectState = st;
    st.trigger.setAttribute("aria-expanded", "true");
    positionSelectMenu(st.trigger, menu);
    setSelectMenuActiveIndex(selectedEnabledIdx);
    requestAnimationFrame(() => menu.classList.add("is-open"));
  }

  function enhanceSelect(selectEl) {
    if (!selectEl || selectEl._uiSelect) return;
    const isBlock = selectEl.style.width === "100%" || selectEl.classList.contains("select-block");
    const isCompact = selectEl.classList.contains("select-compact");

    const wrap = document.createElement("div");
    wrap.className = "ui-select" + (isBlock ? " is-block" : "");
    selectEl.parentNode.insertBefore(wrap, selectEl);
    wrap.appendChild(selectEl);

    selectEl.classList.add("ui-select-native");
    selectEl.tabIndex = -1;
    selectEl.setAttribute("aria-hidden", "true");

    const trigger = document.createElement("button");
    trigger.type = "button";
    trigger.className = "ui-select-trigger" + (isCompact ? " is-compact" : "");
    trigger.setAttribute("aria-haspopup", "listbox");
    trigger.setAttribute("aria-expanded", "false");
    trigger.innerHTML = `<span class="ui-select-value"><span class="ui-select-label"></span></span>${SELECT_CHEVRON_SVG}`;
    wrap.appendChild(trigger);

    const valueEl = trigger.querySelector(".ui-select-value");
    const labelEl = trigger.querySelector(".ui-select-label");
    selectEl._uiSelect = { wrap, trigger, valueEl, labelEl, activeIndex: -1 };

    trigger.addEventListener("click", (e) => {
      e.preventDefault();
      e.stopPropagation();
      openCustomSelect(selectEl);
    });
    trigger.addEventListener("keydown", (e) => {
      const isOpen = activeSelectState === selectEl._uiSelect;
      if (e.key === "ArrowDown" || e.key === "ArrowUp") {
        e.preventDefault();
        if (!isOpen) {
          openCustomSelect(selectEl);
        } else {
          const delta = e.key === "ArrowDown" ? 1 : -1;
          setSelectMenuActiveIndex(selectEl._uiSelect.activeIndex + delta);
        }
      } else if (e.key === "Home" && isOpen) {
        e.preventDefault();
        setSelectMenuActiveIndex(0);
      } else if (e.key === "End" && isOpen) {
        e.preventDefault();
        setSelectMenuActiveIndex(9999);
      } else if (e.key === "Enter" || e.key === " ") {
        if (isOpen && activeSelectMenu) {
          e.preventDefault();
          const enabled = Array.from(activeSelectMenu.querySelectorAll(".ui-select-option:not(:disabled)"));
          const pick = enabled[selectEl._uiSelect.activeIndex];
          if (pick) pick.click();
        }
      } else if (e.key === "Tab" && isOpen) {
        closeCustomSelect(false);
      }
    });

    selectEl.addEventListener("change", () => syncCustomSelect(selectEl));

    const observer = new MutationObserver(() => syncCustomSelect(selectEl));
    observer.observe(selectEl, {
      childList: true,
      subtree: true,
      characterData: true,
      attributes: true,
      attributeFilter: ["disabled", "aria-label", "data-dot"],
    });

    syncCustomSelect(selectEl);
  }

  function enhanceAllSelects() {
    $$("select.select").forEach(enhanceSelect);
  }

  /* Floating Row Action Menu (Portal to document.body, fixed positioning) */
  let activeMenuEl = null;
  let activeMenuTrigger = null;

  function closeRowMenu() {
    if (activeMenuTrigger) {
      activeMenuTrigger.setAttribute("aria-expanded", "false");
      activeMenuTrigger = null;
    }
    if (!activeMenuEl) return;
    const el = activeMenuEl;
    activeMenuEl = null;
    el.classList.remove("is-open");
    el.classList.add("is-closing");
    setTimeout(() => el.remove(), 150);
  }

  function openRowMenu(trigger, items) {
    if (activeMenuTrigger === trigger) {
      closeRowMenu();
      return;
    }
    closeCustomSelect(false);
    closeRowMenu();
    const menu = document.createElement("div");
    menu.className = "row-menu";
    menu.setAttribute("role", "menu");
    items.forEach((it) => {
      if (it.divider) {
        const sep = document.createElement("div");
        sep.className = "row-menu-sep";
        menu.appendChild(sep);
        return;
      }
      const btn = document.createElement("button");
      btn.type = "button";
      btn.className = "row-menu-item" + (it.danger ? " is-danger" : "");
      btn.setAttribute("role", "menuitem");
      btn.textContent = it.label;
      if (it.disabled) btn.disabled = true;
      btn.addEventListener("click", () => {
        closeRowMenu();
        if (it.onClick) it.onClick();
      });
      menu.appendChild(btn);
    });
    document.body.appendChild(menu);

    const rect = trigger.getBoundingClientRect();
    const mw = menu.offsetWidth || 136;
    const mh = menu.offsetHeight || 100;
    let left = rect.right - mw;
    if (left < 8) left = 8;
    if (left + mw > window.innerWidth - 8) left = window.innerWidth - mw - 8;
    let top = rect.bottom + 6;
    let originY = "top";
    if (top + mh > window.innerHeight - 12 && rect.top - mh - 6 > 8) {
      top = rect.top - mh - 6;
      originY = "bottom";
    }
    menu.style.left = `${left}px`;
    menu.style.top = `${top}px`;
    menu.style.transformOrigin = `right ${originY}`;

    activeMenuEl = menu;
    activeMenuTrigger = trigger;
    trigger.setAttribute("aria-expanded", "true");
    requestAnimationFrame(() => menu.classList.add("is-open"));
  }

  document.addEventListener("click", (e) => {
    if (activeSelectMenu && activeSelectState) {
      const inMenu = activeSelectMenu.contains(e.target);
      const inTrigger = activeSelectState.trigger && activeSelectState.trigger.contains(e.target);
      if (!inMenu && !inTrigger) closeCustomSelect(false);
    }
    if (activeMenuEl) {
      const inRowMenu = activeMenuEl.contains(e.target);
      const inRowTrigger = activeMenuTrigger && activeMenuTrigger.contains(e.target);
      if (!inRowMenu && !inRowTrigger) closeRowMenu();
    }
  });
  window.addEventListener("scroll", (e) => {
    if (activeSelectMenu && !activeSelectMenu.contains(e.target)) closeCustomSelect(false);
    if (activeMenuEl && !activeMenuEl.contains(e.target)) closeRowMenu();
  }, true);
  window.addEventListener("resize", () => {
    closeCustomSelect(false);
    closeRowMenu();
  });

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

  function confirmDialog(title, message, opts = {}) {
    return new Promise((resolve) => {
      state.confirmResolve = resolve;
      $("#confirmTitle").textContent = title || t("common.confirmTitle");
      $("#confirmMessage").textContent = message;
      const warnEl = $("#confirmWarning");
      if (warnEl) {
        const wTitle = opts.warningTitle || "";
        const wBody = opts.warningBody || "";
        if (wTitle || wBody) {
          warnEl.className = "modal-warning" + (opts.dangerWarning ? " is-danger" : "");
          warnEl.innerHTML =
            (wTitle ? `<div class="modal-warning-title">${esc(wTitle)}</div>` : "") +
            (wBody ? `<div class="modal-warning-body">${esc(wBody)}</div>` : "");
          warnEl.hidden = false;
        } else {
          warnEl.innerHTML = "";
          warnEl.hidden = true;
        }
      }
      const okBtn = $("#confirmOkBtn");
      if (okBtn) okBtn.textContent = opts.confirmLabel || t("common.confirm");
      openModal("#confirmModal");
    });
  }

  function finishConfirm(ok) {
    closeModal("#confirmModal");
    const warnEl = $("#confirmWarning");
    if (warnEl) {
      warnEl.innerHTML = "";
      warnEl.hidden = true;
    }
    const okBtn = $("#confirmOkBtn");
    if (okBtn) okBtn.textContent = t("common.confirm");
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
        setView((location.hash || "").replace("#", "") || getPref("view") || "accounts");
      } catch (err) {
        errEl.textContent = err.message;
        errEl.hidden = false;
        shake($("#loginCard"));
      }
    });

    $("#loginLangBtn")?.addEventListener("click", toggleLang);
    $("#langToggleBtn")?.addEventListener("click", toggleLang);

    $$("[data-set-lang]").forEach((btn) => {
      btn.addEventListener("click", () => applyLang(btn.dataset.setLang, true));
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
    window.addEventListener("resize", () => {
      updateDockIndicator();
      hideUsageTooltip();
      if (state.view === "usage" && state.usageStats) {
        const heroChart = $("#usageHeroChart");
        if (heroChart) heroChart.innerHTML = buildUsageHeroSVG(state.usageStats.series, state.usageMetric);
      }
    });
    window.addEventListener("scroll", hideUsageTooltip, true);

    document.addEventListener("visibilitychange", () => {
      if (!$("#appShell").hidden) {
        if (!document.hidden) {
          loadOverviewAndAccounts();
        }
        syncOverviewAutoRefresh();
      }
      if (state.view === "usage" && state.usageViewTab === "requests" && !$("#appShell").hidden) {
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

    $$("[data-usage-view-tab]").forEach((b) =>
      b.addEventListener("click", () => setUsageViewTab(b.dataset.usageViewTab))
    );

    /* Usage Analytics Controls */
    $("#usageRangeFilter")?.addEventListener("change", () => {
      state.usageRange = $("#usageRangeFilter").value || "24h";
      setPref("usage_range", state.usageRange);
      hideUsageTooltip();
      renderUsage();
      loadUsage({ silent: false });
    });
    $$("[data-usage-metric]").forEach((b) =>
      b.addEventListener("click", () => {
        state.usageMetric = b.dataset.usageMetric;
        setPref("usage_metric", state.usageMetric);
        hideUsageTooltip();
        renderUsage();
      })
    );
    $$("[data-usage-rank-by]").forEach((b) =>
      b.addEventListener("click", () => {
        state.usageRankBy = b.dataset.usageRankBy;
        if (state.usageStats) renderUsageAccountRank(state.usageStats);
        $$("[data-usage-rank-by]").forEach((btn) => {
          btn.classList.toggle("is-active", btn.dataset.usageRankBy === state.usageRankBy);
        });
      })
    );
    $("#btnUsageRankToggle")?.addEventListener("click", () => {
      state.usageRankExpanded = !state.usageRankExpanded;
      if (state.usageStats) renderUsageAccountRank(state.usageStats);
    });
    $("#usageAccountFilter")?.addEventListener("change", () => {
      state.usageUID = $("#usageAccountFilter").value || "";
      hideUsageTooltip();
      loadUsage({ silent: false });
    });
    $("#usageModelFilter")?.addEventListener("change", () => {
      state.usageModel = $("#usageModelFilter").value || "";
      hideUsageTooltip();
      loadUsage({ silent: false });
    });
    $("#btnUsageResetFilters")?.addEventListener("click", () => {
      state.usageUID = "";
      state.usageModel = "";
      hideUsageTooltip();
      loadUsage({ silent: false });
    });
    $("#btnRefreshUsage")?.addEventListener("click", async () => {
      const btn = $("#btnRefreshUsage");
      btn.classList.add("is-spinning");
      btn.disabled = true;
      await loadUsage({ silent: false });
      setTimeout(() => {
        btn.classList.remove("is-spinning");
        btn.disabled = false;
      }, 280);
    });
    $$(".usage-detail-tab").forEach((b) =>
      b.addEventListener("click", () => {
        state.usageDetailTab = b.dataset.usageDetailTab;
        setPref("usage_detail_tab", state.usageDetailTab);
        if (state.usageStats) renderUsageDetailTables(state.usageStats);
      })
    );
    $("#usageDetailSearch")?.addEventListener("input", () => {
      state.usageDetailSearch = $("#usageDetailSearch").value || "";
      if (state.usageStats) renderUsageDetailTables(state.usageStats);
    });
    $("#usageDetailSort")?.addEventListener("change", () => {
      state.usageDetailSort = $("#usageDetailSort").value || "tokens";
      if (state.usageStats) renderUsageDetailTables(state.usageStats);
    });
    $("#viewUsage")?.addEventListener("click", (e) => {
      const jumpBtn = e.target.closest("[data-usage-jump-logs]");
      if (jumpBtn) {
        const kw = jumpBtn.dataset.usageJumpLogs || "";
        state.reqQuery = kw;
        state.reqPage = 1;
        const searchEl = $("#reqSearch");
        if (searchEl) searchEl.value = kw;
        setUsageViewTab("requests");
        return;
      }
      const pickUidBtn = e.target.closest("[data-usage-pick-uid]");
      if (pickUidBtn) {
        const uid = pickUidBtn.dataset.usagePickUid;
        state.usageUID = state.usageUID === uid ? "" : uid;
        hideUsageTooltip();
        loadUsage({ silent: false });
        return;
      }
      const pickModBtn = e.target.closest("[data-usage-pick-model]");
      if (pickModBtn) {
        const mod = pickModBtn.dataset.usagePickModel;
        state.usageModel = state.usageModel === mod ? "" : mod;
        hideUsageTooltip();
        loadUsage({ silent: false });
        return;
      }
      if (e.target.closest("[data-stop-row]")) return;
      const rowUid = e.target.closest("[data-usage-row-uid]");
      if (rowUid) {
        const uid = rowUid.dataset.usageRowUid;
        if (state.accounts.some((a) => a.uid === uid)) {
          openInspector(uid);
        } else {
          state.usageUID = state.usageUID === uid ? "" : uid;
          loadUsage({ silent: false });
        }
        return;
      }
      const rowMod = e.target.closest("[data-usage-row-model]");
      if (rowMod) {
        const mod = rowMod.dataset.usageRowModel;
        state.usageModel = state.usageModel === mod ? "" : mod;
        loadUsage({ silent: false });
      }
    });
    const heroChartWrap = $("#usageHeroChart");
    if (heroChartWrap) {
      const handleHeroPointer = (e) => {
        const grp = e.target.closest("[data-bucket-idx]");
        if (!grp || !state.usageStats || !Array.isArray(state.usageStats.series)) {
          hideUsageTooltip();
          return;
        }
        const idx = Number(grp.dataset.bucketIdx);
        const bucket = state.usageStats.series[idx];
        if (!bucket) return;
        $$("#usageHeroChart .usage-bucket-group.is-active").forEach((g) => {
          if (g !== grp) g.classList.remove("is-active");
        });
        grp.classList.add("is-active");
        showUsageTooltip(bucket, e.clientX, e.clientY);
      };
      heroChartWrap.addEventListener("pointermove", handleHeroPointer);
      heroChartWrap.addEventListener("pointerdown", handleHeroPointer);
      heroChartWrap.addEventListener("pointerleave", hideUsageTooltip);
    }
    $("#btnDrawerOpenUsage")?.addEventListener("click", () => {
      const uid = state.selectedUID;
      if (!uid) return;
      closeInspector();
      state.usageUID = uid;
      state.usageModel = "";
      state.usageViewTab = "overview";
      setView("usage");
    });

    $("#accountSearch").addEventListener("input", renderAccounts);
    $("#filterStatus").addEventListener("change", renderAccounts);
    $("#filterReqStatus").addEventListener("change", () => {
      state.reqStatus = $("#filterReqStatus").value;
      state.reqPage = 1;
      loadRequests({ silent: true });
    });
    $("#reqSearch")?.addEventListener("input", () => {
      clearTimeout(state.reqSearchTimer);
      state.reqSearchTimer = setTimeout(() => {
        state.reqQuery = ($("#reqSearch")?.value || "").trim();
        state.reqPage = 1;
        loadRequests({ silent: true });
      }, 250);
    });
    $("#reqPageSize")?.addEventListener("change", () => {
      const next = Number($("#reqPageSize").value || 100);
      if ([50, 100, 200, 500].includes(next)) {
        state.reqLimit = next;
        setPref("req_limit", String(next));
        state.reqPage = 1;
        loadRequests({ silent: true });
      }
    });
    $("#reqPrevPage")?.addEventListener("click", () => {
      if (state.reqPage > 1) {
        state.reqPage -= 1;
        loadRequests({ silent: false });
      }
    });
    $("#reqNextPage")?.addEventListener("click", () => {
      const totalPages = Math.max(1, Math.ceil((state.requestsTotal || 0) / (state.reqLimit || 100)));
      if (state.reqPage < totalPages) {
        state.reqPage += 1;
        loadRequests({ silent: false });
      }
    });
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

    const lcDelegated = $("#drawerLifecycle");
    if (lcDelegated) {
      lcDelegated.addEventListener("click", async (ev) => {
        const btn = ev.target.closest("[data-clear-cooldown-uid]");
        if (!btn) return;
        const uid = btn.dataset.clearCooldownUid;
        const model = btn.dataset.clearCooldownModel || "";
        btn.disabled = true;
        try {
          await api(`/api/admin/accounts/${encodeURIComponent(uid)}/cooldowns/clear`, {
            method: "POST",
            body: JSON.stringify({ model }),
          });
          showToast(t("accounts.cooldownCleared", { model }), false, true);
          await refreshAll();
          if (state.selectedUID === uid) {
            openInspector(uid);
          }
        } catch (err) {
          showToast(err.message || String(err), true);
          btn.disabled = false;
        }
      });
    }

    async function saveAccountPriority(uid, rawVal) {
      const n = Math.round(Number(rawVal));
      if (!Number.isFinite(n) || n < -100 || n > 100) {
        showToast(t("accounts.priorityInvalid"), true);
        renderAccounts();
        return;
      }
      const cur = state.accounts.find((a) => a.uid === uid);
      if (cur && Number(cur.priority || 0) === n) return;
      try {
        const res = await api(`/api/admin/accounts/${encodeURIComponent(uid)}`, {
          method: "PATCH",
          body: JSON.stringify({ priority: n }),
        });
        state.accounts = res.accounts || [];
        renderAccounts();
        if (state.selectedUID === uid && $("#drawerPriority")) {
          $("#drawerPriority").value = String(n);
        }
        showToast(t("accounts.priorityUpdated", { val: n > 0 ? `+${n}` : String(n) }), false, true);
      } catch (err) {
        showToast(err.message, true);
        renderAccounts();
      }
    }

    $("#accountsTbody").addEventListener("change", (e) => {
      const inp = e.target.closest("[data-pri-input]");
      if (!inp) return;
      e.stopPropagation();
      saveAccountPriority(inp.dataset.priInput, inp.value);
    });

    $("#accountsTbody").addEventListener("keydown", (e) => {
      const inp = e.target.closest("[data-pri-input]");
      if (!inp) return;
      if (e.key === "Enter") {
        e.preventDefault();
        inp.blur();
      } else if (e.key === "Escape") {
        renderAccounts();
      }
    });

    $("#accountsTbody").addEventListener("click", async (e) => {
      if (e.target.closest("[data-pri-input]")) {
        e.stopPropagation();
        return;
      }
      const priBtn = e.target.closest("[data-pri-step]");
      if (priBtn) {
        e.stopPropagation();
        const uid = priBtn.dataset.priUid;
        const delta = Number(priBtn.dataset.priStep) || 0;
        const cur = state.accounts.find((a) => a.uid === uid);
        const next = Math.max(-100, Math.min(100, Number((cur && cur.priority) || 0) + delta));
        saveAccountPriority(uid, next);
        return;
      }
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
    $$("[data-drawer-usage-range]").forEach((btn) => {
      btn.addEventListener("click", () => {
        state.drawerUsageRange = btn.dataset.drawerUsageRange || "24h";
        if (state.selectedUID) loadDrawerUsage(state.selectedUID);
      });
    });

    $("#btnSaveAccountMeta").addEventListener("click", async () => {
      if (!state.selectedUID) return;
      const rawPri = Number.parseInt($("#drawerPriority").value, 10);
      const priority = Number.isNaN(rawPri) ? 0 : Math.max(-100, Math.min(100, rawPri));
      try {
        const res = await api(`/api/admin/accounts/${encodeURIComponent(state.selectedUID)}`, {
          method: "PATCH",
          body: JSON.stringify({
            proxySlot: $("#drawerProxySlot").value,
            proxyUrl: $("#drawerProxyUrl").value.trim(),
            priority,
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
      const acc = state.accounts.find((a) => a.uid === state.selectedUID);
      const isCli = isCLIChannelAccount(acc);
      const confirmed = isCli
        ? await confirmDialog(
          t("drawer.creditsCliWarnTitle"),
          t("drawer.creditsCliConfirm"),
          {
            warningTitle: t("drawer.creditsCliBannerTitle", { channel: formatChannelTag(acc) }),
            warningBody: t("drawer.creditsCliBannerBody"),
            dangerWarning: true,
            confirmLabel: t("drawer.creditsCliConfirmBtn"),
          }
        )
        : await confirmDialog(t("drawer.creditsBtn"), t("drawer.creditsConfirm"));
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
        if (Array.isArray(res.deviceTokenFeeders)) applyFeederResponse(res);
        $("#importTextarea").value = "";
        closeModal("#importModal");
        renderAccounts();
        refreshAll();
        let msg = t("import.done", { added: res.added, updated: res.updated });
        if (res.autoBoundFeeders > 0) msg += t("import.autoBound", { n: res.autoBoundFeeders });
        showToast(msg, false, true);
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
      state.requestsTotal = 0;
      state.requestsRetained = 0;
      state.reqPage = 1;
      state.usageStats = null;
      state.logLastUpdatedAt = Date.now();
      renderRequests();
      renderLogRefreshUI();
      loadUsage({ silent: true });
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
      const row = e.target.closest("[data-proxy-row]");
      if (row && !e.target.closest("[data-toggle-proxy]")) {
        const id = row.dataset.proxyRow;
        const slot = state.proxies.find((x) => x.id === id);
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
    $("#editProxyDeleteBtn")?.addEventListener("click", async () => {
      const id = state.editingProxyId;
      if (!id) return;
      const ok = await confirmDialog(t("proxies.deleteTitle"), t("proxies.deleteConfirm"));
      if (!ok) return;
      try {
        const res = await api(`/api/admin/proxies/${encodeURIComponent(id)}`, { method: "DELETE" });
        state.proxies = res.proxies || [];
        state.editingProxyId = null;
        closeModal("#editProxyModal");
        renderProxies();
        showToast(t("proxies.deleted"), false, true);
      } catch (err) {
        showToast(err.message, true);
      }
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

    $("#updateBadgeBtn")?.addEventListener("click", () => {
      setView("access");
      setAccessTab("about");
    });
    $("#btnCheckUpdate")?.addEventListener("click", handleCheckUpdate);
    $("#btnInstallUpdate")?.addEventListener("click", handleInstallUpdate);
    $("#setUpdateAutoCheck")?.addEventListener("change", async (e) => {
      const enabled = Boolean(e.target.checked);
      try {
        const res = await api("/api/admin/settings", {
          method: "PATCH",
          body: JSON.stringify({ updateAutoCheck: enabled }),
        });
        if (state.overview) state.overview.updateAutoCheck = Boolean(res.updateAutoCheck);
        if (state.updateStatus) state.updateStatus.autoCheck = Boolean(res.updateAutoCheck);
        renderUpdatePanel();
        showToast(t(enabled ? "update.toastAutoOn" : "update.toastAutoOff"), false, true);
      } catch (err) {
        e.target.checked = !enabled;
        showToast(err.message, true);
      }
    });
    $("#setUpdateProxySlot")?.addEventListener("change", async (e) => {
      const slot = String(e.target.value || "");
      try {
        const res = await api("/api/admin/settings", {
          method: "PATCH",
          body: JSON.stringify({ updateProxySlot: slot }),
        });
        if (state.overview) state.overview.updateProxySlot = res.updateProxySlot || "";
        if (state.updateStatus) state.updateStatus.proxySlot = res.updateProxySlot || "";
        showToast(t("update.toastProxySaved"), false, true);
      } catch (err) {
        renderUpdateProxyOptions();
        showToast(err.message, true);
      }
    });
    $("#btnSaveUpdateGithubToken")?.addEventListener("click", async () => {
      const input = $("#setUpdateGithubToken");
      const val = String(input?.value || "").trim();
      if (!val) {
        showToast(t("update.tokenEmptyWarn"), true);
        return;
      }
      try {
        const res = await api("/api/admin/settings", {
          method: "PATCH",
          body: JSON.stringify({ updateGithubToken: val }),
        });
        if (input) input.value = "";
        if (state.overview) {
          state.overview.hasUpdateGithubToken = Boolean(res.hasUpdateGithubToken);
          state.overview.updateGithubTokenSource = res.updateGithubTokenSource || "";
        }
        if (state.updateStatus) {
          state.updateStatus.hasGithubToken = Boolean(res.hasUpdateGithubToken);
          state.updateStatus.githubTokenSource = res.updateGithubTokenSource || "";
        }
        renderUpdatePanel();
        showToast(t("update.tokenSavedToast"), false, true);
      } catch (err) {
        showToast(err.message, true);
      }
    });
    $("#btnClearUpdateGithubToken")?.addEventListener("click", async () => {
      try {
        const res = await api("/api/admin/settings", {
          method: "PATCH",
          body: JSON.stringify({ updateGithubToken: "" }),
        });
        if (state.overview) {
          state.overview.hasUpdateGithubToken = Boolean(res.hasUpdateGithubToken);
          state.overview.updateGithubTokenSource = res.updateGithubTokenSource || "";
        }
        if (state.updateStatus) {
          state.updateStatus.hasGithubToken = Boolean(res.hasUpdateGithubToken);
          state.updateStatus.githubTokenSource = res.updateGithubTokenSource || "";
        }
        renderUpdatePanel();
        showToast(t("update.tokenClearedToast"), false, true);
      } catch (err) {
        showToast(err.message, true);
      }
    });

    $("#settingsForm").addEventListener("submit", async (e) => {
      e.preventDefault();
      const body = {
        defaultRealm: "cn",
        scheduleMode: $("#setScheduleMode").value || "round_robin",
        switchCooldownSeconds: Number($("#setSwitchCool").value || 0),
        maxConcurrentPerAccount: Number($("#setConc").value || 1),
        queueWaitSeconds: Number($("#setQueueWait")?.value ?? 30),
        queueMaxSize: Number($("#setQueueMax")?.value ?? 32),
        restrictionHoldSeconds: Number($("#setHold").value || 0),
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

    $("#btnGoFeedersTab")?.addEventListener("click", () => setAccessTab("feeders"));
    $("#btnOpenAddFeeder")?.addEventListener("click", () => openFeederModal(null));
    $("#feederCancelBtn")?.addEventListener("click", () => closeModal("#feederModal"));
    $("#feederDeleteBtn")?.addEventListener("click", async () => {
      const name = state.editingFeederName;
      if (!name) return;
      const ok = await confirmDialog(t("feeders.deleteTitle", { name }), t("feeders.deleteConfirm"));
      if (!ok) return;
      try {
        const res = await api("/api/admin/device-token/feeders/" + encodeURIComponent(name), { method: "DELETE" });
        delete state.feederTests[name];
        state.editingFeederName = null;
        closeModal("#feederModal");
        applyFeederResponse(res);
        showToast(t("feeders.deleted", { name }), false, true);
      } catch (err) {
        showToast(err.message, true);
      }
    });
    $("#btnOpenImportFeeders")?.addEventListener("click", () => {
      const errEl = $("#importFeedersError");
      if (errEl) errEl.hidden = true;
      openModal("#importFeedersModal");
      setTimeout(() => $("#importFeedersTextarea")?.focus(), 80);
    });
    $("#importFeedersCancelBtn")?.addEventListener("click", () => closeModal("#importFeedersModal"));
    $("#importFeedersModal")?.addEventListener("click", (e) => {
      if (e.target === $("#importFeedersModal")) closeModal("#importFeedersModal");
    });
    $("#importFeedersDropZone")?.addEventListener("click", () => $("#importFeedersFileInput")?.click());
    $("#importFeedersFileInput")?.addEventListener("change", async (e) => {
      const f = e.target.files?.[0];
      if (!f) return;
      $("#importFeedersTextarea").value = await f.text();
      e.target.value = "";
    });
    $("#importFeedersDropZone")?.addEventListener("dragover", (e) => {
      e.preventDefault();
      $("#importFeedersDropZone").classList.add("is-drag");
    });
    $("#importFeedersDropZone")?.addEventListener("dragleave", () => $("#importFeedersDropZone").classList.remove("is-drag"));
    $("#importFeedersDropZone")?.addEventListener("drop", async (e) => {
      e.preventDefault();
      $("#importFeedersDropZone").classList.remove("is-drag");
      const f = e.dataTransfer?.files?.[0];
      if (f) $("#importFeedersTextarea").value = await f.text();
    });
    $("#importFeedersSubmitBtn")?.addEventListener("click", async () => {
      const errEl = $("#importFeedersError");
      const btn = $("#importFeedersSubmitBtn");
      errEl.hidden = true;
      const raw = ($("#importFeedersTextarea")?.value || "").trim();
      if (!raw) {
        errEl.textContent = t("feeders.importEmptyErr");
        errEl.hidden = false;
        shake($("#importFeedersModal .modal-card"));
        return;
      }
      if (btn) btn.disabled = true;
      try {
        const res = await api("/api/admin/device-token/feeders/import", { method: "POST", body: raw });
        applyFeederResponse(res);
        $("#importFeedersTextarea").value = "";
        closeModal("#importFeedersModal");
        showToast(t("feeders.importDone", { added: res.added || 0, updated: res.updated || 0 }), false, true);
      } catch (err) {
        errEl.textContent = err.message;
        errEl.hidden = false;
        shake($("#importFeedersModal .modal-card"));
      } finally {
        if (btn) btn.disabled = false;
      }
    });
    $$("[data-feeder-mode]").forEach((btn) => {
      btn.addEventListener("click", () => setFeederMode(btn.dataset.feederMode));
    });

    $("#feederSearchInput")?.addEventListener("input", (e) => {
      state.feederSearch = e.target.value || "";
      state.feederLimit = 20;
      renderFeeders();
    });
    $$("[data-feeder-filter]").forEach((btn) => {
      btn.addEventListener("click", () => {
        state.feederStatusFilter = btn.dataset.feederFilter || "all";
        state.feederLimit = 20;
        $$("[data-feeder-filter]").forEach((b) => b.classList.toggle("is-active", b === btn));
        renderFeeders();
      });
    });
    $("#btnFeedersShowMore")?.addEventListener("click", () => {
      state.feederLimit = (state.feederLimit || 20) + 20;
      renderFeeders();
    });
    $("#feederAccountSearch")?.addEventListener("input", (e) => {
      state.feederAccountSearch = e.target.value || "";
      renderFeederAccountsPicker();
    });
    $("#feederAccountsPicker")?.addEventListener("change", (e) => {
      const cb = e.target.closest("input[type='checkbox']");
      if (!cb) return;
      if (!state.feederSelectedUIDs) state.feederSelectedUIDs = new Set();
      if (cb.checked) state.feederSelectedUIDs.add(cb.value);
      else state.feederSelectedUIDs.delete(cb.value);
      updateFeederPickedMeta();
    });
    $("#feederClearPickedBtn")?.addEventListener("click", () => {
      state.feederSelectedUIDs = new Set();
      renderFeederAccountsPicker();
    });

    $("#btnReloadAllFeeders")?.addEventListener("click", async () => {
      const btn = $("#btnReloadAllFeeders");
      btn.disabled = true;
      try {
        const res = await api("/api/admin/settings/device-token/reload", { method: "POST" });
        state.feederTests = {};
        if (res && res.deviceTokenStatus) {
          if (state.overview) state.overview.deviceTokenStatus = res.deviceTokenStatus;
          renderDeviceTokenStatus(res.deviceTokenStatus);
          renderFeeders();
        }
        showToast(t("feeders.checkAllDone"), false, true);
      } catch (err) {
        showToast(err.message, true);
      } finally {
        btn.disabled = false;
      }
    });

    $("#btnSaveFeederAdvanced")?.addEventListener("click", async () => {
      try {
        const res = await api("/api/admin/settings", {
          method: "PATCH",
          body: JSON.stringify({
            deviceTokenFile: ($("#setDeviceTokenFile")?.value || "").trim(),
            deviceTokenIntl: !!$("#setDeviceTokenIntl")?.checked,
          }),
        });
        applyFeederResponse(res);
        showToast(t("feeders.advancedSaved"), false, true);
      } catch (err) {
        showToast(err.message, true);
      }
    });

    $("#setDeviceTokenIntl")?.addEventListener("change", async () => {
      try {
        const res = await api("/api/admin/settings", {
          method: "PATCH",
          body: JSON.stringify({ deviceTokenIntl: !!$("#setDeviceTokenIntl").checked }),
        });
        applyFeederResponse(res);
        showToast(t("feeders.intlUpdated"), false, true);
      } catch (err) {
        showToast(err.message, true);
      }
    });

    $("#feederTestBtn")?.addEventListener("click", async () => {
      const payload = readFeederModalPayload();
      const btn = $("#feederTestBtn");
      btn.disabled = true;
      showFeederModalMsg("", false);
      try {
        const res = await api("/api/admin/device-token/feeders/test", {
          method: "POST",
          body: JSON.stringify({
            name: state.editingFeederName || payload.name,
            url: payload.url,
            apiKey: payload.apiKey,
            path: payload.path,
          }),
        });
        const ts = res && res.status;
        if (ts && ts.ready && !ts.error) {
          const lat = ts.latencyMs ? ` · ${ts.latencyMs}ms` : "";
          showFeederModalMsg(t("feeders.testSuccess", { masked: ts.masked, len: ts.length, lat }), true);
        } else {
          showFeederModalMsg(t("feeders.testFail", { err: (ts && ts.error) || t("feeders.testNoToken") }), false);
        }
      } catch (err) {
        showFeederModalMsg(err.message, false);
      } finally {
        btn.disabled = false;
      }
    });

    $("#feederForm")?.addEventListener("submit", async (e) => {
      e.preventDefault();
      const payload = readFeederModalPayload();
      if (!payload.name) {
        showFeederModalMsg(t("feeders.errNoName"), false);
        return;
      }
      if (state.feederMode === "http" && !payload.url) {
        showFeederModalMsg(t("feeders.errNoUrl"), false);
        return;
      }
      if (state.feederMode === "file" && !payload.path) {
        showFeederModalMsg(t("feeders.errNoPath"), false);
        return;
      }
      const btn = $("#feederSaveBtn");
      btn.disabled = true;
      showFeederModalMsg("", false);
      try {
        const res = await api("/api/admin/device-token/feeders", {
          method: "POST",
          body: JSON.stringify({ ...payload, test: true }),
        });
        if (res.testStatus) state.feederTests[payload.name] = res.testStatus;
        applyFeederResponse(res);
        closeModal("#feederModal");
        if (res.testStatus && res.testStatus.ready && !res.testStatus.error) {
          showToast(t("feeders.savedAndOk", { name: payload.name }), false, true);
        } else if (res.testStatus && res.testStatus.error) {
          showToast(t("feeders.savedTestFail", { err: res.testStatus.error }), true);
        } else {
          showToast(t("feeders.savedOnly", { name: payload.name }), false, true);
        }
      } catch (err) {
        showFeederModalMsg(err.message, false);
      } finally {
        btn.disabled = false;
      }
    });

    $("#feedersList")?.addEventListener("click", async (e) => {
      const testBtn = e.target.closest("[data-feeder-test]");
      if (testBtn) {
        const name = testBtn.dataset.feederTest;
        testBtn.disabled = true;
        try {
          const res = await api("/api/admin/device-token/feeders/test", {
            method: "POST",
            body: JSON.stringify({ name }),
          });
          if (res.status) state.feederTests[name] = res.status;
          applyFeederResponse(res);
          if (res.ok) {
            showToast(t("feeders.rowTestOk", { name }), false, true);
          } else {
            showToast(t("feeders.rowTestFail", { name, err: (res.status && res.status.error) || t("feeders.unknownErr") }), true);
          }
        } catch (err) {
          showToast(err.message, true);
        } finally {
          testBtn.disabled = false;
        }
        return;
      }
      const row = e.target.closest("[data-feeder-row]");
      if (row && !e.target.closest("[data-feeder-toggle]")) {
        openFeederModal(row.dataset.feederRow);
        return;
      }
      const toggleBtn = e.target.closest("[data-feeder-toggle]");
      if (toggleBtn) {
        const name = toggleBtn.dataset.feederToggle;
        const f = (state.deviceTokenFeeders || []).find((x) => x.name === name);
        if (!f) return;
        try {
          const res = await api("/api/admin/device-token/feeders", {
            method: "POST",
            body: JSON.stringify({
              name: f.name,
              url: f.url || "",
              path: f.path || "",
              uids: f.uids || [],
              uidPrefixes: f.uidPrefixes || [],
              enabled: f.enabled === false,
            }),
          });
          applyFeederResponse(res);
          showToast(t(f.enabled === false ? "feeders.enabledToast" : "feeders.disabledToast", { name }), false, true);
        } catch (err) {
          showToast(err.message, true);
        }
        return;
      }
    });

    document.addEventListener("keydown", (e) => {
      if (e.key === "Escape") {
        if (activeSelectMenu) closeCustomSelect(true);
        else if (activeMenuEl) closeRowMenu();
        else if (!$("#confirmModal").hidden) finishConfirm(false);
        else if ($("#importFeedersModal") && !$("#importFeedersModal").hidden) closeModal("#importFeedersModal");
        else if ($("#feederModal") && !$("#feederModal").hidden) closeModal("#feederModal");
        else if (!$("#editProxyModal").hidden) { state.editingProxyId = null; closeModal("#editProxyModal"); }
        else if (!$("#importModal").hidden) closeModal("#importModal");
        else if (!$("#inspectorDrawer").hidden) closeInspector();
        else setMobileMenu(false);
      }
    });

    window.addEventListener("hashchange", () => {
      const v = (location.hash || "").replace("#", "");
      if (["accounts", "usage", "requests", "access"].includes(v) && v !== state.view) setView(v);
    });
  }

  async function init() {
    applyTheme(getPref("theme") || "light");
    enhanceAllSelects();
    applyLang(state.lang, false);
    bindEvents();
    try {
      const me = await api("/api/admin/me");
      if (me.authenticated) {
        showApp();
        await refreshAll();
        setView((location.hash || "").replace("#", "") || getPref("view") || "accounts");
      } else {
        showLogin();
      }
    } catch {
      showLogin();
    }
  }

  init();
})();
