(() => {
  const $ = (sel) => document.querySelector(sel);
  const $$ = (sel) => Array.from(document.querySelectorAll(sel));

  const state = {
    view: "accounts",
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
  };

  const ICONS = {
    copy: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><rect x="9" y="9" width="13" height="13" rx="2"/><path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"/></svg>',
    check: '<svg class="icon-swap-in" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5"><path class="check-draw" d="M5 12.5 10 17.5 19 7"/></svg>',
    sun: '<svg class="theme-spin" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="12" cy="12" r="4"/><path d="M12 2v2m0 16v2M4.93 4.93l1.41 1.41m11.32 11.32 1.41 1.41M2 12h2m16 0h2M4.93 19.07l1.41-1.41m11.32-11.32 1.41-1.41"/></svg>',
    moon: '<svg class="theme-spin" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M12 3a6 6 0 0 0 9 9 9 9 0 1 1-9-9Z"/></svg>',
  };

  const STATUS_TEXT = {
    ready: "可用",
    cooling: "冷却",
    empty: "耗尽",
    banned: "封禁",
    revoked: "已吊销",
    expired: "过期",
    disabled: "停用",
  };

  const TURING_TEXT = {
    linux_none: "Linux 无图灵头",
    own_token: "自有 Token",
    error_100005: "Win/Mac -100005",
  };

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

  function fmtNum(v) {
    const n = Number(v || 0);
    if (!Number.isFinite(n)) return "0";
    return n % 1 === 0 ? n.toLocaleString("zh-CN") : n.toFixed(1);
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
    showToast("已复制", false, false);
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
      if (res.status === 401 && url !== "/api/admin/login") {
        showLogin();
      }
      const msg = data?.error?.message || data?.message || `HTTP ${res.status}`;
      throw new Error(msg);
    }
    return data;
  }

  /* Theme */
  function applyTheme(theme) {
    const t = theme === "dark" ? "dark" : "light";
    document.documentElement.setAttribute("data-theme", t);
    localStorage.setItem("ccp_theme", t);
    const label = $("#themeLabel");
    const icon = $("#themeIcon");
    if (label) label.textContent = t === "dark" ? "亮色" : "暗色";
    if (icon) icon.outerHTML = (t === "dark" ? ICONS.sun : ICONS.moon).replace("<svg", '<svg id="themeIcon"');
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
    if (valid === "requests") loadRequests();
    if (valid === "access") loadAccess();
  }

  /* Login / Logout */
  function showLogin() {
    $("#appShell").hidden = true;
    $("#loginView").hidden = false;
    setTimeout(() => $("#loginPassword")?.focus(), 50);
  }

  function showApp() {
    $("#loginView").hidden = true;
    $("#appShell").hidden = false;
    $("#accessBaseUrl").textContent = `${location.origin}/v1`;
  }

  async function refreshAll() {
    try {
      const [ov, ac, pr, rq] = await Promise.all([
        api("/api/admin/overview"),
        api("/api/admin/accounts"),
        api("/api/admin/proxies"),
        api("/api/admin/requests"),
      ]);
      state.overview = ov;
      state.accounts = ac.accounts || [];
      state.proxies = pr.proxies || [];
      state.requests = rq.requests || [];
      renderOverview();
      renderAccounts();
      renderRequests();
      renderProxies();
    } catch (e) {
      showToast(e.message, true);
    }
  }

  async function loadRequests() {
    try {
      const rq = await api("/api/admin/requests");
      state.requests = rq.requests || [];
      renderRequests();
    } catch (e) {
      showToast(e.message, true);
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
    errEl.textContent = ov.errorsToday ? `${ov.errorsToday} 异常` : "今日调用次数";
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
      if (holdCN > 0) parts.push(`CN 剩余 ${holdCN}s`);
      if (holdIntl > 0) parts.push(`Intl 剩余 ${holdIntl}s`);
      $("#holdNoticeText").textContent = `命中 11140 风控，已暂停派发防连坐（${parts.join(" · ")}）`;
      holdEl.hidden = false;
      $("#gatewayDot").className = "dot is-error";
      $("#gatewayStatusText").textContent = "风控暂停中";
    } else {
      holdEl.hidden = true;
      $("#gatewayDot").className = "dot is-ready";
      $("#gatewayStatusText").textContent = "纯 CLI 锁定";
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
    if (rows.length === 0) {
      wrap.hidden = true;
      empty.hidden = false;
      empty.textContent = state.accounts.length === 0
        ? "暂无账号，点击「导入账号」粘贴 account-oauth-hub 导出的 JSON。"
        : "没有符合当前筛选条件的账号。";
      return;
    }
    wrap.hidden = false;
    empty.hidden = true;
    tbody.innerHTML = rows.map((a) => {
      const remain = a.credits ? fmtNum(a.credits.remain) : "—";
      const statusLabel = STATUS_TEXT[a.status] || a.status;
      const proxyLabel = a.effectiveProxy || "直连";
      const shortUID = a.uid.length > 14 ? `${a.uid.slice(0, 6)}…${a.uid.slice(-4)}` : a.uid;
      return `
        <tr class="is-clickable" data-uid="${esc(a.uid)}">
          <td>
            <button type="button" class="uid-cell" data-copy-uid="${esc(a.uid)}" title="点击复制完整 UID">
              <span class="uid-name">${esc(a.nickname || shortUID)}</span>
              <span class="uid-code">${esc(shortUID)}</span>
              ${ICONS.copy.replace("<svg", '<svg class="copy-inline-icon"')}
            </button>
          </td>
          <td>
            <span class="status-cell"><span class="dot is-${esc(a.status)}"></span>${esc(statusLabel)}</span>
          </td>
          <td class="hide-xs mono muted" style="font-size:12px;white-space:nowrap">${esc(a.realm.toUpperCase())} · ${esc(a.clientPlatform)}</td>
          <td class="hide-xs mono muted" style="font-size:12px;max-width:170px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap">${esc(proxyLabel)}</td>
          <td class="num">${esc(remain)}</td>
          <td style="text-align:center" data-stop-row>
            <button type="button" class="switch" role="switch" aria-checked="${a.enabled ? "true" : "false"}" aria-label="切换 ${esc(a.nickname || shortUID)} 启用状态" title="${a.enabled ? "点击停用" : "点击启用"}" data-toggle-uid="${esc(a.uid)}" ${a.banned ? "disabled" : ""}>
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
          <td class="num hide-xs">${tokens ? esc(fmtNum(tokens)) : "—"}</td>
        </tr>`;
    }).join("");
  }

  function renderKeys() {
    const list = $("#keysList");
    if (!state.keys.length) {
      list.innerHTML = '<div class="empty-state">暂无 API Key。</div>';
      return;
    }
    list.innerHTML = state.keys.map((k) => `
      <div class="row-item">
        <div class="row-item-main">
          <span class="row-item-title">${esc(k.name)} ${k.realm ? `<span class="muted mono" style="font-size:12px">(${esc(k.realm)})</span>` : ""}</span>
          <span class="row-item-sub">${esc(k.key)}</span>
        </div>
        <div style="display:flex;align-items:center;gap:8px;flex-shrink:0">
          <button type="button" class="btn btn-sm btn-ghost" data-copy-key="${esc(k.key)}" aria-label="复制密钥">${ICONS.copy}</button>
          <button type="button" class="switch" role="switch" aria-checked="${k.enabled ? "true" : "false"}" aria-label="切换密钥状态" data-toggle-key="${esc(k.id)}"><span class="switch-thumb"></span></button>
          <button type="button" class="btn btn-sm btn-ghost" data-del-key="${esc(k.id)}">删除</button>
        </div>
      </div>`).join("");
  }

  function renderProxies() {
    const list = $("#proxiesList");
    if (list) {
      if (!state.proxies.length) {
        list.innerHTML = '<div class="empty-state">暂无代理槽，当前默认直连。建议每号绑定独立出口。</div>';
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
              <button type="button" class="btn btn-sm" data-test-proxy="${esc(p.id)}">测活</button>
              <button type="button" class="btn btn-sm btn-ghost" data-edit-proxy="${esc(p.id)}">编辑</button>
              <button type="button" class="switch" role="switch" aria-checked="${p.enabled ? "true" : "false"}" aria-label="切换代理槽 ${esc(p.name)} 启用状态" title="${p.enabled ? "点击停用" : "点击启用"}" data-toggle-proxy="${esc(p.id)}"><span class="switch-thumb"></span></button>
              <button type="button" class="btn btn-sm btn-ghost" data-del-proxy="${esc(p.id)}">删除</button>
            </div>
          </div>`;
        }).join("");
      }
    }
    const sel = $("#drawerProxySlot");
    if (sel) {
      const cur = sel.value;
      sel.innerHTML = '<option value="">直连（不使用代理槽）</option>' +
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

  function renderModels() {
    const tbody = $("#modelsTbody");
    const countEl = $("#modelsCount");
    if (!tbody) return;
    const rows = state.models.filter((m) => m.realm === "cn");
    if (countEl) countEl.textContent = `${rows.length}`;
    if (!rows.length) {
      tbody.innerHTML = '<tr><td colspan="5" class="muted" style="text-align:center;padding:18px 0">暂无模型。</td></tr>';
      return;
    }
    tbody.innerHTML = rows.map((m) => {
      const caps = [];
      if (m.reasoning) caps.push("推理");
      if (m.vision) caps.push("视觉");
      const cr = (m.credits || "").trim();
      const isFree = cr === "x0.00" || cr === "0" || cr === "x0";
      const crHTML = cr
        ? (isFree
            ? `<span style="color:var(--zen-success);font-weight:500">${esc(cr)} 免费</span>`
            : `<span class="muted">${esc(cr)}</span>`)
        : '<span class="muted">—</span>';
      return `
        <tr>
          <td>
            <button type="button" class="uid-cell" data-copy-model="${esc(m.id)}" title="点击复制模型 ID">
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

  function renderSettings() {
    const ov = state.overview || {};
    $("#setScheduleMode").value = ov.scheduleMode || "round_robin";
    $("#setSwitchCool").value = ov.switchCooldownSeconds ?? 60;
    $("#setConc").value = ov.maxConcurrentPerAccount || 1;
    $("#setHold").value = ov.restrictionHoldSeconds ?? 300;
  }

  /* Inspector Drawer */
  function openInspector(uid) {
    const acc = state.accounts.find((a) => a.uid === uid);
    if (!acc) return;
    state.selectedUID = uid;
    $("#drawerTitle").textContent = acc.nickname || acc.uid;
    $("#drawerSub").textContent = `${acc.uid} · ${acc.realm.toUpperCase()} · ${STATUS_TEXT[acc.status] || acc.status}`;
    $("#drawerTuringLabel").textContent = TURING_TEXT[acc.turingMode] || acc.turingMode;
    renderProxies();
    $("#drawerProxySlot").value = acc.proxySlot || "";
    $("#drawerProxyUrl").value = acc.proxyUrl || "";
    $("#drawerNote").value = acc.note || "";
    $("#btnUnbanAccount").hidden = !acc.banned;
    const probe = $("#probeResult");
    probe.hidden = true;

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
      $("#confirmTitle").textContent = title;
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

    $("#logoutBtn").addEventListener("click", async () => {
      await api("/api/admin/logout", { method: "POST" }).catch(() => {});
      showLogin();
    });
    $("#mobileLogoutBtn")?.addEventListener("click", async () => {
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

    $$(".dock-item[data-view], .dock-menu-item[data-view]").forEach((b) =>
      b.addEventListener("click", () => setView(b.dataset.view))
    );

    $("#accountSearch").addEventListener("input", renderAccounts);
    $("#filterStatus").addEventListener("change", renderAccounts);
    $("#filterReqStatus").addEventListener("change", renderRequests);
    $("#modelsTbody")?.addEventListener("click", (e) => {
      const btn = e.target.closest("[data-copy-model]");
      if (btn) copyText(btn.dataset.copyModel, btn);
    });
    $("#filterToggleBtn").addEventListener("click", () => $("#secondaryFilters").classList.toggle("is-open"));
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

    $("#btnClearHold").addEventListener("click", async () => {
      await api("/api/admin/hold/clear", { method: "POST", body: "{}" });
      showToast("已解除区域暂停", false, true);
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
        showToast("已保存账号配置", false, true);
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
        showToast("Token 刷新成功", false, true);
      } catch (err) {
        showToast(err.message, true);
      } finally {
        btn.disabled = false;
      }
    });

    $("#btnFetchCredits").addEventListener("click", async () => {
      if (!state.selectedUID) return;
      const confirmed = window.confirm(
        "官方 CodeBuddy CLI 2.192.0 不包含余额查询接口；平时聊天遇 402/14018 会自动冷却切号，频繁调用存在风控暴露风险。确认仅对该单号手动查询一次吗？"
      );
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
        showToast(`剩余积分 ${fmtNum(res.credits?.remain || 0)}`, false, true);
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
        box.textContent = `测试通过 · ${res.model} · ${res.latencyMs}ms · ${res.reply || "(空)"}`;
        box.hidden = false;
        showToast("CLI 对话测试通过", false, true);
      } catch (err) {
        box.className = "probe-result is-error";
        box.textContent = `测试失败：${err.message}`;
        box.hidden = false;
        shake(box);
      } finally {
        btn.disabled = false;
      }
    });

    $("#btnUnbanAccount").addEventListener("click", async () => {
      if (!state.selectedUID) return;
      const ok = await confirmDialog("解除封禁标记", "确认该账号已官方解封后再恢复派发？");
      if (!ok) return;
      try {
        const res = await api(`/api/admin/accounts/${encodeURIComponent(state.selectedUID)}`, {
          method: "PATCH",
          body: JSON.stringify({ unban: true }),
        });
        state.accounts = res.accounts || [];
        renderAccounts();
        openInspector(state.selectedUID);
        showToast("已解除封禁", false, true);
      } catch (err) {
        showToast(err.message, true);
      }
    });

    $("#btnDeleteAccount").addEventListener("click", async () => {
      if (!state.selectedUID) return;
      const ok = await confirmDialog("删除账号", `确定从本机移除 ${state.selectedUID}？`);
      if (!ok) return;
      try {
        const res = await api(`/api/admin/accounts/${encodeURIComponent(state.selectedUID)}`, { method: "DELETE" });
        state.accounts = res.accounts || [];
        closeInspector();
        renderAccounts();
        refreshAll();
        showToast("已删除账号", false, true);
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
        errEl.textContent = "请先粘贴或选择 JSON 文件";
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
        showToast(`导入完成：新增 ${res.added}，更新 ${res.updated}`, false, true);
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
      const ok = await confirmDialog("清空请求日志", "仅清空内存中的近期请求流记录。");
      if (!ok) return;
      await api("/api/admin/requests", { method: "DELETE" });
      state.requests = [];
      renderRequests();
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
        showToast("已创建 API Key", false, true);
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
        const ok = await confirmDialog("删除 API Key", "删除后使用该密钥的客户端将立即失效。");
        if (!ok) return;
        const res = await api(`/api/admin/keys/${encodeURIComponent(del.dataset.delKey)}`, { method: "DELETE" });
        state.keys = res.keys || [];
        renderKeys();
        showToast("已删除密钥", false, true);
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
        showToast("已添加代理槽", false, true);
      } catch (err) {
        showToast(err.message, true);
      }
    });

    $("#proxiesList").addEventListener("click", async (e) => {
      const testBtn = e.target.closest("[data-test-proxy]");
      if (testBtn) {
        const id = testBtn.dataset.testProxy;
        testBtn.disabled = true;
        testBtn.textContent = "测试中…";
        try {
          const res = await api(`/api/admin/proxies/${encodeURIComponent(id)}/test`, { method: "POST" });
          state.proxyProbes[id] = { ok: true, text: `出口 IP ${res.ip} · ${res.latencyMs}ms` };
          showToast(`代理可用：${res.ip}`, false, true);
        } catch (err) {
          state.proxyProbes[id] = { ok: false, text: `测试失败：${err.message}` };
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
          showToast(next ? "已启用代理槽" : "已停用代理槽", false, true);
        } catch (err) {
          showToast(err.message, true);
        }
        return;
      }
      const del = e.target.closest("[data-del-proxy]");
      if (!del) return;
      const ok = await confirmDialog("删除代理槽", "已绑定该槽位的账号将回落为直连。");
      if (!ok) return;
      const res = await api(`/api/admin/proxies/${encodeURIComponent(del.dataset.delProxy)}`, { method: "DELETE" });
      state.proxies = res.proxies || [];
      renderProxies();
      showToast("已删除代理槽", false, true);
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
        showToast("已更新代理槽", false, true);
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
      };
      const np = $("#setNewPassword").value.trim();
      if (np) body.newPanelPassword = np;
      try {
        await api("/api/admin/settings", { method: "PATCH", body: JSON.stringify(body) });
        $("#setNewPassword").value = "";
        showToast("已保存网关策略", false, true);
        refreshAll();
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
