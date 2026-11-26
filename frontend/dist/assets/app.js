/* SecVault 前端逻辑（原生 JS，无框架） */
"use strict";

/* ---------- 图标 ---------- */
const I = {
  shield: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10z"/><path d="M9 12l2 2 4-4"/></svg>',
  grid: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><rect x="3" y="3" width="7" height="7" rx="1.5"/><rect x="14" y="3" width="7" height="7" rx="1.5"/><rect x="3" y="14" width="7" height="7" rx="1.5"/><rect x="14" y="14" width="7" height="7" rx="1.5"/></svg>',
  health: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M22 12h-4l-3 9L9 3l-3 9H2"/></svg>',
  list: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><line x1="8" y1="6" x2="21" y2="6"/><line x1="8" y1="12" x2="21" y2="12"/><line x1="8" y1="18" x2="21" y2="18"/><line x1="3" y1="6" x2="3.01" y2="6"/><line x1="3" y1="12" x2="3.01" y2="12"/><line x1="3" y1="18" x2="3.01" y2="18"/></svg>',
  gear: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="3"/><path d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 1 1-2.83 2.83l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 1 1-4 0v-.09A1.65 1.65 0 0 0 9 19.4a1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 1 1-2.83-2.83l.06-.06a1.65 1.65 0 0 0 .33-1.82 1.65 1.65 0 0 0-1.51-1H3a2 2 0 1 1 0-4h.09A1.65 1.65 0 0 0 4.6 9a1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 1 1 2.83-2.83l.06.06a1.65 1.65 0 0 0 1.82.33H9a1.65 1.65 0 0 0 1-1.51V3a2 2 0 1 1 4 0v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 1 1 2.83 2.83l-.06.06a1.65 1.65 0 0 0-.33 1.82V9a1.65 1.65 0 0 0 1.51 1H21a2 2 0 1 1 0 4h-.09a1.65 1.65 0 0 0-1.51 1z"/></svg>',
  search: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><circle cx="11" cy="11" r="8"/><line x1="21" y1="21" x2="16.65" y2="16.65"/></svg>',
  lock: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><rect x="3" y="11" width="18" height="11" rx="2"/><path d="M7 11V7a5 5 0 0 1 10 0v4"/></svg>',
  sun: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><circle cx="12" cy="12" r="4"/><path d="M12 2v2m0 16v2M4.93 4.93l1.41 1.41m11.32 11.32 1.41 1.41M2 12h2m16 0h2M4.93 19.07l1.41-1.41M17.66 6.34l1.41-1.41"/></svg>',
  moon: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M21 12.79A9 9 0 1 1 11.21 3 7 7 0 0 0 21 12.79z"/></svg>',
  folder: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M22 19a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h5l2 3h9a2 2 0 0 1 2 2z"/></svg>',
  copy: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><rect x="9" y="9" width="13" height="13" rx="2"/><path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"/></svg>',
  eye: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M1 12s4-8 11-8 11 8 11 8-4 8-11 8-11-8-11-8z"/><circle cx="12" cy="12" r="3"/></svg>',
  eyeOff: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M17.94 17.94A10.07 10.07 0 0 1 12 20c-7 0-11-8-11-8a18.45 18.45 0 0 1 5.06-5.94M9.9 4.24A9.12 9.12 0 0 1 12 4c7 0 11 8 11 8a18.5 18.5 0 0 1-2.16 3.19m-6.72-1.07a3 3 0 1 1-4.24-4.24"/><line x1="1" y1="1" x2="23" y2="23"/></svg>',
  edit: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M11 4H4a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h14a2 2 0 0 0 2-2v-7"/><path d="M18.5 2.5a2.12 2.12 0 0 1 3 3L12 15l-4 1 1-4z"/></svg>',
  trash: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><polyline points="3 6 5 6 21 6"/><path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"/></svg>',
  x: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><line x1="18" y1="6" x2="6" y2="18"/><line x1="6" y1="6" x2="18" y2="18"/></svg>',
  box: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"><path d="M21 8v13H3V8M1 3h22v5H1zM10 12h4"/></svg>',
  key: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M21 2l-2 2m-7.61 7.61a5.5 5.5 0 1 1-7.778 7.778 5.5 5.5 0 0 1 7.777-7.777zm0 0L15.5 7.5m0 0l3 3L22 7l-3-3m-3.5 3.5L19 4"/></svg>',
  refresh: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><polyline points="23 4 23 10 17 10"/><polyline points="1 20 1 14 7 14"/><path d="M3.51 9a9 9 0 0 1 14.85-3.36L23 10M1 14l4.64 4.36A9 9 0 0 0 20.49 15"/></svg>',
};

/* ---------- 工具 ---------- */
const $ = (sel, root = document) => root.querySelector(sel);
const $$ = (sel, root = document) => [...root.querySelectorAll(sel)];
const esc = (s) => String(s ?? "").replace(/[&<>"']/g, c => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c]));

/* ---------- 后端返回字段归一化 ----------
 * Go 结构体的 json tag 是小写键（name/username…），统一转成前端使用的
 * PascalCase；同时兼容大写键，避免序列化行为差异导致界面空白。 */
const pick = (obj, ...keys) => {
  for (const k of keys) {
    if (obj && obj[k] !== undefined && obj[k] !== null) return obj[k];
  }
  return undefined;
};

function normEntry(e) {
  const cf = pick(e, "customFields", "customfields", "CustomFields") || [];
  return {
    ID: String(pick(e, "id", "ID") ?? ""),
    Name: String(pick(e, "name", "Name") ?? ""),
    URL: String(pick(e, "url", "URL") ?? ""),
    DeviceType: String(pick(e, "deviceType", "devicetype", "DeviceType") ?? ""),
    Username: String(pick(e, "username", "Username") ?? ""),
    Password: String(pick(e, "password", "Password") ?? ""),
    Group: String(pick(e, "group", "Group") ?? ""),
    Notes: String(pick(e, "notes", "Notes") ?? ""),
    PasswordChanged: String(pick(e, "passwordChanged", "passwordchanged", "PasswordChanged") ?? ""),
    CustomFields: cf.map(c => ({
      Key: String(pick(c, "key", "Key") ?? ""),
      Value: String(pick(c, "value", "Value") ?? ""),
      Secret: !!(pick(c, "secret", "Secret")),
    })),
  };
}
function normGroup(g) {
  return { Name: String(pick(g, "name", "Name") ?? ""), Count: Number(pick(g, "count", "Count") ?? 0) };
}
function normSettings(s) {
  return {
    AutoLockMin: Number(pick(s, "autoLockMin", "autolockmin", "AutoLockMin") ?? 5),
    ClipboardClearSec: Number(pick(s, "clipboardClearSec", "clipboardclearsec", "ClipboardClearSec") ?? 30),
    HealthOldDays: Number(pick(s, "healthOldDays", "healtholddays", "HealthOldDays") ?? 90),
  };
}
function normAudit(r) {
  return {
    Time: String(pick(r, "time", "Time") ?? ""),
    Action: String(pick(r, "action", "Action") ?? ""),
    Detail: String(pick(r, "detail", "Detail") ?? ""),
  };
}
function normHealth(rep) {
  const s = pick(rep, "summary", "Summary") || {};
  const items = pick(rep, "items", "Items") || [];
  return {
    Summary: {
      Total: Number(pick(s, "total", "Total") ?? 0),
      High: Number(pick(s, "high", "High") ?? 0),
      Mid: Number(pick(s, "mid", "Mid") ?? 0),
      Low: Number(pick(s, "low", "Low") ?? 0),
      Clean: Number(pick(s, "clean", "Clean") ?? 0),
    },
    Items: items.map(it => ({
      Level: String(pick(it, "level", "Level") ?? "low"),
      Entry: String(pick(it, "entry", "Entry") ?? ""),
      Issue: String(pick(it, "issue", "Issue") ?? ""),
      Advice: String(pick(it, "advice", "Advice") ?? ""),
    })),
  };
}

let api = null;
const state = {
  entries: [], groups: [], settings: null,
  filter: { type: "all", group: null },
  search: "", clipTimer: null, lockTimer: null, theme: "light",
};

function toast(msg, opts = {}) {
  const root = $("#toast-root");
  const t = document.createElement("div");
  t.className = "toast " + (opts.type || "ok");
  t.textContent = msg;
  root.appendChild(t);
  const handle = {
    el: t,
    update(m) { t.textContent = m; },
    dismiss(delay = 2200) { setTimeout(() => t.remove(), delay); },
  };
  if (!opts.sticky) handle.dismiss(opts.delay || 2200);
  return handle;
}

function showError(handle, msg) { handle.textContent = msg || ""; }

/* ---------- 图标注入 ---------- */
function injectIcons(root = document) {
  $$("[data-icon]", root).forEach(el => { el.innerHTML = I[el.dataset.icon] || ""; });
}

/* ---------- 弹窗框架 ---------- */
function openModal({ title, bodyHTML, footHTML, wide, small, onClose }) {
  const overlay = document.createElement("div");
  overlay.className = "modal-overlay";
  overlay.innerHTML = `
    <div class="modal-card ${wide ? "wide" : ""} ${small ? "small" : ""}">
      <div class="modal-head">
        <div class="modal-title">${title}</div>
        <button class="icon-btn m-close" title="关闭">${I.x}</button>
      </div>
      <div class="modal-body"></div>
      ${footHTML ? `<div class="modal-foot">${footHTML}</div>` : ""}
    </div>`;
  $("#modal-root").appendChild(overlay);
  overlay.querySelector(".modal-body").innerHTML = bodyHTML;
  let closed = false;
  const close = () => { if (closed) return; closed = true; overlay.remove(); onClose && onClose(); };
  overlay.querySelector(".m-close").onclick = close;
  overlay.addEventListener("mousedown", e => { if (e.target === overlay) close(); });
  return { overlay, body: overlay.querySelector(".modal-body"), foot: overlay.querySelector(".modal-foot"), close };
}

function confirmModal(title, html, okText, onOk) {
  const m = openModal({
    title, small: true, bodyHTML: html,
    footHTML: `<span class="spacer"></span>
      <button class="btn ghost c-cancel">取消</button>
      <button class="btn primary c-ok">${esc(okText)}</button>`,
  });
  $(".c-cancel", m.foot).onclick = m.close;
  $(".c-ok", m.foot).onclick = async () => { await onOk(); m.close(); };
  return m;
}

/* ---------- 剪贴板（走 Go 后端，避免 WebView 权限差异） ---------- */
async function writeClip(text) {
  return api.ClipboardRestore(text);
}
async function readClip() {
  try { return (await api.ClipboardGetText()) || ""; } catch (e) { return ""; }
}

async function copyWithProtection(text, auditAction, auditDetail) {
  let old = "";
  try {
    old = await api.ClipboardCopyText(text); // Go 侧原子完成：记录原内容 + 写入
  } catch (e) {
    toast("复制失败: " + e, { type: "err" });
    return;
  }
  api.AuditUserAction(auditAction, auditDetail).catch(() => {});
  const sec = (state.settings && state.settings.ClipboardClearSec) || 30;
  if (sec > 0 && text) startClipCountdown(sec, old, text);
  return sec;
}

function startClipCountdown(sec, old, copied) {
  if (state.clipTimer) clearInterval(state.clipTimer);
  let remain = sec;
  const t = toast(`密码已复制，${remain} 秒后自动清除剪贴板`, { sticky: true, type: "ok" });
  state.clipTimer = setInterval(async () => {
    remain--;
    if (remain <= 0) {
      clearInterval(state.clipTimer);
      state.clipTimer = null;
      try {
        const cur = await readClip();
        if (cur === copied) await writeClip(old); // 用户没复制新内容才恢复
      } catch (e) { /* ignore */ }
      t.update("剪贴板已恢复原内容");
      t.dismiss(1800);
    } else {
      t.update(`密码已复制，${remain} 秒后自动清除剪贴板`);
    }
  }, 1000);
}

/* ---------- 自动锁定 ---------- */
function resetLockTimer() {
  if (!state.entries) return;
  if (state.lockTimer) clearTimeout(state.lockTimer);
  const min = (state.settings && state.settings.AutoLockMin) ?? 5;
  if (min > 0) state.lockTimer = setTimeout(lockNow, min * 60000);
}

async function lockNow() {
  if (state.lockTimer) clearTimeout(state.lockTimer);
  state.lockTimer = null;
  try { await api.Lock(); } catch (e) { /* ignore */ }
  state.entries = [];
  state.groups = [];
  state.settings = null;
  showLogin(false);
}

/* ---------- 登录 / 创建 ---------- */
function showLogin(createMode) {
  $("#app-shell").classList.add("hidden");
  $("#login-screen").classList.remove("hidden");
  $("#login-mode-unlock").classList.toggle("hidden", !!createMode);
  $("#login-mode-create").classList.toggle("hidden", !createMode);
  $("#login-error").textContent = "";
  $("#create-error").textContent = "";
  const input = createMode ? $("#create-password") : $("#login-password");
  input.value = "";
  setTimeout(() => input.focus(), 50);
}

function bindLogin() {
  // 解锁
  const doUnlock = async () => {
    const pw = $("#login-password").value;
    if (!pw) return;
    try {
      await api.Unlock(pw);
      await enterApp();
    } catch (e) {
      showError($("#login-error"), "主密码错误（注意：没有任何找回手段）");
      $("#login-password").value = "";
    }
  };
  $("#login-submit").onclick = doUnlock;
  $("#login-password").addEventListener("keydown", e => { if (e.key === "Enter") doUnlock(); });
  $("#login-toggle").innerHTML = I.eye;
  $("#login-toggle").onclick = () => {
    const inp = $("#login-password");
    inp.type = inp.type === "password" ? "text" : "password";
    $("#login-toggle").innerHTML = inp.type === "password" ? I.eye : I.eyeOff;
  };
  // 创建
  const createInput = $("#create-password");
  createInput.addEventListener("input", async () => {
    const pw = createInput.value;
    const fill = $("#create-strength-fill"), label = $("#create-strength-label");
    if (!pw) { fill.style.width = "0"; label.textContent = ""; return; }
    let score = 0, lab = "";
    try { [score, lab] = await api.Strength(pw); } catch (e) { /* ignore */ }
    fill.style.width = Math.max(score, 4) + "%";
    fill.style.background = score >= 60 ? "var(--ok)" : score >= 35 ? "var(--warn)" : "var(--danger)";
    label.textContent = `${lab}（${score} 分）`;
  });
  $("#create-submit").onclick = async () => {
    const p1 = $("#create-password").value, p2 = $("#create-password2").value;
    if (p1.length < 8) return showError($("#create-error"), "主密码至少 8 位，它是唯一防线，请勿使用弱口令。");
    if (p1 !== p2) return showError($("#create-error"), "两次输入不一致");
    try {
      await api.CreateVault(p1);
      await enterApp();
    } catch (e) { showError($("#create-error"), String(e)); }
  };
}

async function enterApp() {
  $("#login-screen").classList.add("hidden");
  $("#app-shell").classList.remove("hidden");
  await reloadAll();
  resetLockTimer();
  toast("已解锁", { type: "ok" });
}

/* ---------- 数据加载 ---------- */
async function reloadAll() {
  const [entries, groups, settings] = await Promise.all([
    api.GetEntries(), api.GetGroups(), api.GetSettings(),
  ]);
  state.entries = (entries || []).map(normEntry);
  state.groups = (groups || []).map(normGroup);
  state.settings = normSettings(settings || {});
  renderSidebar();
  renderTable();
}

/* ---------- 侧边栏 ---------- */
function renderSidebar() {
  $("#nav-all-count").textContent = state.entries.length;
  const wrap = $("#nav-groups");
  if (!state.groups.length) {
    wrap.innerHTML = `<div style="padding:4px 10px;font-size:12.5px;color:var(--text-3)">暂无分组</div>`;
    return;
  }
  wrap.innerHTML = state.groups.map(g => `
    <button class="nav-item ${state.filter.type === "group" && state.filter.group === g.Name ? "active" : ""}" data-group="${esc(g.Name)}">
      <span class="nav-icon">${I.folder}</span>${esc(g.Name || "未分组")}
      <span class="nav-count">${g.Count}</span>
    </button>`).join("");
  $$("#nav-groups .nav-item").forEach(b => {
    b.onclick = () => {
      state.filter = { type: "group", group: b.dataset.group };
      $("#nav-all").classList.remove("active");
      renderSidebar(); renderTable();
    };
  });
}

/* ---------- 表格 ---------- */
function visibleEntries() {
  let list = state.entries;
  if (state.filter.type === "group") {
    list = list.filter(e => (e.Group || "") === state.filter.group);
  }
  const kw = state.search.trim().toLowerCase();
  if (kw) {
    list = list.filter(e => [e.Name, e.URL, e.DeviceType, e.Username, e.Group, e.Notes,
      ...(e.CustomFields || []).flatMap(c => [c.Key, c.Value])]
      .some(f => String(f || "").toLowerCase().includes(kw)));
  }
  return list;
}

function renderTable() {
  const list = visibleEntries();
  const tbody = $("#entry-tbody");
  const scope = state.filter.type === "group" ? `分组「${esc(state.filter.group)}」` : "全部";
  const kw = state.search.trim();
  $("#list-meta").textContent = `${scope} · 共 ${list.length} 条` + (kw ? `（按“${esc(kw)}”过滤）` : "");
  $("#empty-state").classList.toggle("hidden", list.length > 0);
  $("#entry-table").classList.toggle("hidden", list.length === 0);
  tbody.innerHTML = list.map(e => {
    const detail = detailOf(e);
    return `<tr data-id="${esc(e.ID)}" title="${esc(e.Notes)}">
      <td><span class="cell-name">${esc(e.Name)}</span>${e.DeviceType ? `<span class="type-badge">${esc(e.DeviceType)}</span>` : ""}</td>
      <td class="cell-mono">${esc(e.URL)}</td>
      <td>${esc(e.Username)}</td>
      <td>${e.Password ? `<span class="cell-dots">••••••••</span>` : `<span style="color:var(--text-3)">（空）</span>`}</td>
      <td style="color:var(--text-2);white-space:nowrap">${esc(e.Group)}</td>
      <td style="color:var(--text-2);font-size:13px;white-space:nowrap">${esc(e.PasswordChanged)}</td>
      <td class="cell-actions"><span class="row-actions">
        <button class="icon-btn act-copy-u" title="复制账号">${I.copy}</button>
        <button class="icon-btn act-copy-p" title="复制密码（自动清除）">${I.key}</button>
        <button class="icon-btn act-reveal" title="查看密码">${I.eye}</button>
        <button class="icon-btn act-edit" title="编辑">${I.edit}</button>
        <button class="icon-btn danger act-del" title="删除">${I.trash}</button>
      </span></td>
    </tr>`;
  }).join("");
  // 行内按钮事件
  $$("#entry-tbody tr").forEach(tr => {
    const entry = state.entries.find(e => e.ID === tr.dataset.id);
    if (!entry) return;
    $(".act-copy-u", tr).onclick = async () => {
      await writeClip(entry.Username);
      api.AuditUserAction("copy_user", detailOf(entry)).catch(() => {});
      toast("账号已复制", { type: "ok" });
    };
    $(".act-copy-p", tr).onclick = async () => {
      if (!entry.Password) return toast("该条目密码为空", { type: "err" });
      await copyWithProtection(entry.Password, "copy_pwd", detailOf(entry));
    };
    $(".act-reveal", tr).onclick = () => openReveal(entry);
    $(".act-edit", tr).onclick = () => openEntryModal(entry);
    $(".act-del", tr).onclick = () => confirmDelete(entry);
  });
}

function displayNameOf(e) { return e.Name || e.URL || ""; }
function detailOf(e) { return `${displayNameOf(e)} / ${e.Username}`; }

/* ---------- 查看 / 删除 ---------- */
function openReveal(entry) {
  api.AuditUserAction("reveal", detailOf(entry)).catch(() => {});
  const m = openModal({
    title: `查看密码 · ${esc(entry.Name)}`, small: true,
    bodyHTML: `
      <div style="color:var(--text-2);font-size:13px">${esc(entry.Username)}${entry.URL ? " · " + esc(entry.URL) : ""}</div>
      <div class="reveal-pwd">${esc(entry.Password) || "（空）"}</div>`,
    footHTML: `<span class="spacer"></span>
      <button class="btn ghost rv-copy">${I.key}&nbsp;复制密码（自动倒计时清除）</button>
      <button class="btn primary rv-close">关闭</button>`,
  });
  $(".rv-copy", m.foot).onclick = async () => {
    if (!entry.Password) return;
    await copyWithProtection(entry.Password, "copy_pwd", detailOf(entry));
  };
  $(".rv-close", m.foot).onclick = m.close;
  setTimeout(() => { if (!closed(m)) m.close(); }, 60000); // 60 秒自动关闭
  function closed(mm) { return !mm.overlay.isConnected; }
}

function confirmDelete(entry) {
  confirmModal("确认删除",
    `确定删除「<b>${esc(entry.Name)}</b> / ${esc(entry.Username)}」吗？<br>
     <span style="color:var(--text-2);font-size:12.5px">删除后不可恢复（除非有 .bak 备份）。</span>`,
    "确认删除", async () => {
      try {
        await api.DeleteEntry(entry.ID);
        toast("已删除", { type: "ok" });
        await reloadAll();
      } catch (e) { toast(String(e), { type: "err" }); }
    });
}

/* ---------- 新增 / 编辑 ---------- */
const DEVICE_TYPES = ["防火墙", "交换机", "路由器", "堡垒机", "VPN网关", "WAF", "IDS/IPS",
  "日志审计", "上网行为管理", "服务器", "数据库", "网站/应用", "其他"];

function openEntryModal(entry) {
  const isNew = !entry;
  const e = entry || { Name: "", URL: "", DeviceType: "", Username: "", Password: "", Group: "", Notes: "", PasswordChanged: today(), CustomFields: [] };
  const m = openModal({
    title: isNew ? "新增设备账号" : `编辑 · ${esc(e.Name)}`,
    wide: true,
    bodyHTML: `
      <div class="form-grid">
        <div><label class="form-label">设备名称 <span class="req">*</span></label>
          <input type="text" id="f-name" value="${esc(e.Name)}" placeholder="如：出口防火墙-1"/></div>
        <div><label class="form-label">URL / IP</label>
          <input type="text" id="f-url" value="${esc(e.URL)}" placeholder="如：https://10.1.1.1 或 10.1.1.1"/></div>
        <div><label class="form-label">设备类型</label>
          <input type="text" id="f-type" list="dt-list" value="${esc(e.DeviceType)}" placeholder="可输入或选择"/>
          <datalist id="dt-list">${DEVICE_TYPES.map(t => `<option value="${esc(t)}">`).join("")}</datalist></div>
        <div><label class="form-label">分组</label>
          <input type="text" id="f-group" value="${esc(e.Group)}" placeholder="如：机房A / 核心网" list="grp-list"/>
          <datalist id="grp-list">${state.groups.map(g => `<option value="${esc(g.Name)}">`).join("")}</datalist></div>
        <div><label class="form-label">账号 <span class="req">*</span></label>
          <input type="text" id="f-user" value="${esc(e.Username)}" placeholder="如：admin"/></div>
        <div><label class="form-label">密码</label>
          <div style="display:flex;gap:8px">
            <input type="password" id="f-pwd" value="${esc(e.Password)}" style="flex:1"/>
            <button class="btn ghost" id="f-pwd-toggle" type="button" style="padding:0 10px">${I.eye}</button>
            <button class="btn ghost" id="f-gen-btn" type="button">生成…</button>
          </div>
          <div id="gen-mount"></div></div>
        <div class="full"><label class="form-label">备注</label>
          <input type="text" id="f-notes" value="${esc(e.Notes)}" placeholder="用途、责任人、机柜位置…"/></div>
        <div class="full"><div class="label-row">
          <label class="form-label">密码修改日期</label>
          <button class="btn ghost" id="f-today" type="button" style="height:24px;padding:0 8px;font-size:12px">改为今天</button>
        </div>
          <input type="date" id="f-changed" value="${esc(e.PasswordChanged)}" style="width:200px"/></div>
      </div>
      <label class="form-label" style="margin-top:16px">自定义字段
        <span style="color:var(--text-3);font-weight:400">（如 端口、SN序列号、资产编号；勾选“敏感”会按密码一样掩码显示）</span></label>
      <div id="cf-list"></div>
      <button class="btn ghost add-cf-btn" id="add-cf">＋ 添加字段</button>
      <div class="form-error" id="f-error"></div>`,
    footHTML: `<span class="spacer"></span>
      <button class="btn ghost f-cancel">取消</button>
      <button class="btn primary f-save">保存</button>`,
  });
  const body = m.body;
  const cfList = $("#cf-list", body);
  const addCfRow = (cf) => {
    const row = document.createElement("div");
    row.className = "cf-row";
    row.innerHTML = `
      <input type="text" class="key" placeholder="字段名" value="${esc(cf.Key)}"/>
      <input type="text" class="val" placeholder="值" value="${esc(cf.Value)}"/>
      <label class="cf-secret"><input type="checkbox" ${cf.Secret ? "checked" : ""}/>敏感</label>
      <button class="icon-btn danger cf-del" title="移除">${I.trash}</button>`;
    $(".cf-del", row).onclick = () => row.remove();
    cfList.appendChild(row);
  };
  (e.CustomFields || []).forEach(addCfRow);
  $("#add-cf", body).onclick = () => addCfRow({ Key: "", Value: "", Secret: false });
  $("#f-today", body).onclick = () => { $("#f-changed", body).value = today(); };
  // 密码显示切换
  $("#f-pwd-toggle", body).onclick = () => {
    const inp = $("#f-pwd", body);
    inp.type = inp.type === "password" ? "text" : "password";
    $("#f-pwd-toggle", body).innerHTML = inp.type === "password" ? I.eye : I.eyeOff;
  };
  // 生成器
  $("#f-gen-btn", body).onclick = () => {
    const mount = $("#gen-mount", body);
    if (mount.innerHTML) { mount.innerHTML = ""; return; }
    mount.innerHTML = `
      <div class="gen-panel">
        <div class="gen-len">长度 <input type="number" id="g-len" value="16" min="6" max="64"/></div>
        <div class="gen-options">
          <label><input type="checkbox" id="g-up" checked/>大写</label>
          <label><input type="checkbox" id="g-low" checked/>小写</label>
          <label><input type="checkbox" id="g-num" checked/>数字</label>
          <label><input type="checkbox" id="g-sym" checked/>符号</label>
          <label><input type="checkbox" id="g-amb" checked/>排除易混淆 (0O1lI…)</label>
        </div>
        <div class="gen-result" id="g-out"></div>
        <div class="gen-meta" id="g-meta"></div>
        <div style="display:flex;gap:8px;justify-content:flex-end">
          <button class="btn ghost" id="g-regen">${I.refresh}&nbsp;重新生成</button>
          <button class="btn primary" id="g-use">使用该密码</button>
        </div>
      </div>`;
    const gen = async () => {
      try {
        const pwd = await api.GeneratePassword({
          Length: parseInt($("#g-len", mount).value) || 16,
          Upper: $("#g-up", mount).checked, Lower: $("#g-low", mount).checked,
          Digits: $("#g-num", mount).checked, Symbols: $("#g-sym", mount).checked,
          ExcludeAmbiguous: $("#g-amb", mount).checked,
        });
        $("#g-out", mount).textContent = pwd;
        const [score, lab] = await api.Strength(pwd);
        $("#g-meta", mount).textContent = `强度：${lab}（${score}/100）`;
      } catch (err) { $("#g-meta", mount).textContent = String(err); }
    };
    $("#g-regen", mount).onclick = gen;
    $("#g-use", mount).onclick = () => {
      const pwd = $("#g-out", mount).textContent;
      if (pwd) $("#f-pwd", body).value = pwd;
      mount.innerHTML = "";
    };
    gen();
  };
  // 保存
  $(".f-cancel", m.foot).onclick = m.close;
  $(".f-save", m.foot).onclick = async () => {
    const payload = {
      ID: isNew ? "" : e.ID,
      Name: $("#f-name", body).value.trim(),
      URL: $("#f-url", body).value.trim(),
      DeviceType: $("#f-type", body).value.trim(),
      Username: $("#f-user", body).value.trim(),
      Password: $("#f-pwd", body).value,
      Group: $("#f-group", body).value.trim(),
      Notes: $("#f-notes", body).value.trim(),
      PasswordChanged: $("#f-changed", body).value || today(),
      CustomFields: $$(".cf-row", cfList).map(r => ({
        Key: $(".key", r).value.trim(), Value: $(".val", r).value, Secret: $(".cf-secret input", r).checked,
      })).filter(c => c.Key),
    };
    if (!payload.Name) return showError($("#f-error", body), "设备名称必填");
    if (!payload.Username) return showError($("#f-error", body), "账号必填");
    try {
      await api.SaveEntry(payload, isNew);
      toast(isNew ? "已新增" : "已保存", { type: "ok" });
      m.close();
      await reloadAll();
    } catch (err) { showError($("#f-error", body), String(err)); }
  };
  setTimeout(() => $("#f-name", body).focus(), 60);
}

function today() { return new Date().toISOString().slice(0, 10); }

/* ---------- 导入 ---------- */
const FIELD_LABELS = {
  name: "设备名称", url: "URL / IP", deviceType: "设备类型", username: "账号",
  password: "密码", group: "分组", notes: "备注", passwordChanged: "密码修改日期",
};

async function openImportWizard() {
  const path = await api.ChooseImportFile();
  if (!path) return;
  let preview;
  try {
    const p = await api.PreviewImport(path);
    preview = {
      Headers: pick(p, "headers", "Headers") || [],
      Rows: pick(p, "rows", "Rows") || [],
      Mapping: pick(p, "mapping", "Mapping") || {},
      Total: Number(pick(p, "total", "Total") ?? 0),
    };
  }
  catch (e) { return toast(String(e), { type: "err" }); }
  const fields = Object.keys(FIELD_LABELS);
  const m = openModal({
    title: "导入向导", wide: true,
    bodyHTML: `
      <div style="font-size:13px;color:var(--text-2);margin-bottom:12px;word-break:break-all">
        文件：${esc(path)}　·　${preview.Headers.length} 列，${preview.Total} 行数据</div>
      <div style="font-size:13px;margin-bottom:8px">已自动识别列映射，可手动调整：</div>
      <div class="map-grid">${fields.map(f => `
        <div class="map-cell"><label>${FIELD_LABELS[f]}</label>
          <select data-field="${f}">
            <option value="-1">（不导入）</option>
            ${preview.Headers.map((h, i) => `<option value="${i}">${esc(h)}</option>`).join("")}
          </select></div>`).join("")}
      </div>
      <div style="font-size:13px;margin:14px 0 2px">预览（前 5 行）：</div>
      <div class="preview-wrap"><table class="preview-table"><thead></thead><tbody></tbody></table></div>
      <div class="import-hint" id="import-hint"></div>
      <div class="form-error" id="import-error"></div>`,
    footHTML: `<span class="spacer"></span>
      <button class="btn ghost i-cancel">取消</button>
      <button class="btn primary i-do" id="i-do">导入</button>`,
  });
  const body = m.body;
  // 初始映射
  $$("select[data-field]", body).forEach(sel => {
    const f = sel.dataset.field;
    if (preview.Mapping[f] !== undefined) sel.value = String(preview.Mapping[f]);
    else sel.value = "-1";
    sel.addEventListener("change", renderPreview);
  });
  function currentMapping() {
    const map = {};
    $$("select[data-field]", body).forEach(sel => {
      const v = parseInt(sel.value);
      if (v >= 0) map[sel.dataset.field] = v;
    });
    return map;
  }
  function renderPreview() {
    const map = currentMapping();
    const cols = Object.keys(map);
    const thead = $(".preview-table thead", body), tbody = $(".preview-table tbody", body);
    thead.innerHTML = `<tr>${cols.map(c => `<th>${FIELD_LABELS[c]}</th>`).join("")}</tr>`;
    tbody.innerHTML = preview.Rows.slice(0, 5).map(r => `<tr>${cols.map(c => `<td>${esc(r[map[c]] || "")}</td>`).join("")}</tr>`).join("");
    const importable = preview.Rows.filter(r => {
      const u = map.username !== undefined ? (r[map.username] || "").trim() : "";
      const p = map.password !== undefined ? (r[map.password] || "").trim() : "";
      return u || p;
    }).length;
    $("#import-hint", body).textContent = `按当前映射，实际可导入 ${importable} 行（账号、密码均为空的行会跳过）`;
    $("#i-do", m.foot || m.overlay).textContent = `导入 ${importable} 行`;
  }
  $(".i-cancel", m.foot).onclick = m.close;
  $(".i-do", m.foot).onclick = async () => {
    const map = currentMapping();
    if (map.username === undefined && map.password === undefined) {
      return showError($("#import-error", body), "至少要映射「账号」或「密码」其中一列");
    }
    try {
      const n = await api.DoImport(path, map);
      toast(`成功导入 ${n} 条`, { type: "ok" });
      m.close();
      await reloadAll();
    } catch (e) { showError($("#import-error", body), String(e)); }
  };
  renderPreview();
}

/* ---------- 导出 ---------- */
async function openExportFlow() {
  const path = await api.ChooseExportFile();
  if (!path) return;
  const m = openModal({
    title: "导出风险确认", small: true,
    bodyHTML: `
      <div class="risk-box">
        即将把全部账号密码以<b>明文</b>写入：<br>
        <span class="cell-mono" style="word-break:break-all">${esc(path)}</span><br><br>
        导出的文件<b>没有任何加密</b>，任何拿到它的人（包括病毒、网盘同步、U盘拷贝）
        都能看到全部密码。仅在确有需要时使用，用完务必删除。
      </div>`,
    footHTML: `<span class="spacer"></span>
      <button class="btn ghost e-cancel">取消</button>
      <button class="btn danger-ghost e-ok">我已知晓风险，确认导出</button>`,
  });
  $(".e-cancel", m.foot).onclick = m.close;
  $(".e-ok", m.foot).onclick = async () => {
    try {
      const n = await api.DoExport(path);
      m.close();
      toast(`已导出 ${n} 条（明文文件，注意保管！）`, { type: "ok", delay: 4000 });
    } catch (e) { toast(String(e), { type: "err" }); }
  };
}

/* ---------- 密码体检 ---------- */
const LEVEL_NAMES = { high: "高危", mid: "中危", low: "提醒" };
async function openHealth() {
  let rep;
  try { rep = normHealth(await api.HealthReport()); }
  catch (e) { return toast(String(e), { type: "err" }); }
  const s = rep.Summary;
  const m = openModal({
    title: "密码体检报告", wide: true,
    bodyHTML: `
      <div class="health-summary">
        <div class="stat-chip"><div class="num">${s.Total}</div><div class="lab">共检查条目</div></div>
        <div class="stat-chip high"><div class="num">${s.High}</div><div class="lab">高危</div></div>
        <div class="stat-chip mid"><div class="num">${s.Mid}</div><div class="lab">中危</div></div>
        <div class="stat-chip low"><div class="num">${s.Low}</div><div class="lab">提醒</div></div>
        <div class="stat-chip clean"><div class="num">${s.Clean}</div><div class="lab">无问题</div></div>
      </div>
      <div id="health-list">
        ${rep.Items.length ? rep.Items.map(it => `
          <div class="issue-item ${it.Level}">
            <span class="lv">${LEVEL_NAMES[it.Level] || it.Level}</span>
            <div class="issue-main">
              <div class="issue-entry">${esc(it.Entry)}</div>
              <div class="issue-detail">${esc(it.Issue)}</div>
              <div class="issue-advice">建议：${esc(it.Advice)}</div>
            </div>
          </div>`).join("")
      : `<div style="text-align:center;padding:30px 0;color:var(--ok);font-weight:600">全部条目通过检查 ✓</div>`}
      </div>`,
    footHTML: `<span class="spacer"></span><button class="btn primary h-close">关闭</button>`,
  });
  $(".h-close", m.foot).onclick = m.close;
  await reloadAll(); // 体检本身写入了审计
}

/* ---------- 审计日志 ---------- */
const AUDIT_NAMES = {
  create: "新增", edit: "修改", delete: "删除", copy_pwd: "复制密码",
  copy_user: "复制账号", reveal: "查看密码", import: "导入", export: "导出",
  health: "密码体检", unlock: "解锁", lock: "锁定",
};
async function openAudit() {
  let records;
  try { records = (await api.GetAudit() || []).map(normAudit); }
  catch (e) { return toast(String(e), { type: "err" }); }
  const recent = records.slice(-300).reverse();
  const m = openModal({
    title: "审计日志", wide: true,
    bodyHTML: `
      <div class="audit-list">
        ${recent.length ? recent.map(r => `
          <div class="audit-row">
            <span class="audit-time">${esc(r.Time)}</span>
            <span class="audit-action">${AUDIT_NAMES[r.Action] || esc(r.Action)}</span>
            <span class="audit-detail">${esc(r.Detail)}</span>
          </div>`).join("")
      : `<div style="text-align:center;padding:30px;color:var(--text-2)">暂无记录</div>`}
      </div>
      <div style="font-size:12px;color:var(--text-3);margin-top:10px">共 ${records.length} 条，窗口内显示最近 ${recent.length} 条（新→旧）</div>`,
    footHTML: `<span class="spacer"></span><button class="btn primary a-close">关闭</button>`,
  });
  $(".a-close", m.foot).onclick = m.close;
}

/* ---------- 设置 ---------- */
async function openSettings() {
  const s = state.settings || { AutoLockMin: 5, ClipboardClearSec: 30, HealthOldDays: 90 };
  const m = openModal({
    title: "设置", small: true,
    bodyHTML: `
      <div class="settings-row"><label>无操作自动锁定（分钟，0 = 不锁定）</label>
        <input type="number" id="s-lock" min="0" max="120" value="${s.AutoLockMin}"/></div>
      <div class="settings-row"><label>复制密码后剪贴板自动清除（秒，0 = 不清除）</label>
        <input type="number" id="s-clip" min="0" max="300" value="${s.ClipboardClearSec}"/></div>
      <div class="settings-row"><label>密码超过多少天未改算过期（体检用）</label>
        <input type="number" id="s-old" min="30" max="730" value="${s.HealthOldDays}"/></div>
      <div style="font-size:12.5px;color:var(--text-3);margin-top:8px">
        数据文件：${esc(await api.DataPath())}</div>`,
    footHTML: `<span class="spacer"></span>
      <button class="btn ghost s-cancel">取消</button>
      <button class="btn primary s-save">保存</button>`,
  });
  $(".s-cancel", m.foot).onclick = m.close;
  $(".s-save", m.foot).onclick = async () => {
    try {
      await api.SaveSettings({
        AutoLockMin: clampInt($("#s-lock", m.body).value, 0, 120, 5),
        ClipboardClearSec: clampInt($("#s-clip", m.body).value, 0, 300, 30),
        HealthOldDays: clampInt($("#s-old", m.body).value, 30, 730, 90),
      });
      state.settings = await api.GetSettings();
      resetLockTimer();
      toast("设置已保存", { type: "ok" });
      m.close();
    } catch (e) { toast(String(e), { type: "err" }); }
  };
}
function clampInt(v, min, max, dft) {
  const n = parseInt(v);
  if (isNaN(n)) return dft;
  return Math.min(max, Math.max(min, n));
}

/* ---------- 主题 ---------- */
function applyTheme(theme) {
  state.theme = theme;
  document.documentElement.dataset.theme = theme;
  localStorage.setItem("sv-theme", theme);
  $("#theme-toggle").innerHTML = theme === "light" ? I.moon : I.sun;
}

/* ---------- 启动 ---------- */
function bindAppUI() {
  $("#search-input").addEventListener("input", e => { state.search = e.target.value; renderTable(); });
  $("#nav-all").onclick = () => {
    state.filter = { type: "all", group: null };
    $$("#nav-groups .nav-item").forEach(b => b.classList.remove("active"));
    $("#nav-all").classList.add("active");
    renderSidebar(); renderTable();
  };
  $("#nav-health").onclick = openHealth;
  $("#nav-audit").onclick = openAudit;
  $("#nav-settings").onclick = openSettings;
  $("#btn-add").onclick = () => openEntryModal(null);
  $("#btn-import").onclick = openImportWizard;
  $("#btn-export").onclick = openExportFlow;
  $("#lock-btn").innerHTML = `${I.lock}&nbsp;锁定`;
  $("#lock-btn").onclick = lockNow;
  $("#theme-toggle").onclick = () => applyTheme(state.theme === "light" ? "dark" : "light");
  $("#open-folder").innerHTML = I.folder;
  $("#open-folder").onclick = () => api.OpenDataFolder().catch(e => toast(String(e), { type: "err" }));
  // 活动检测 → 重置自动锁定
  ["pointerdown", "keydown", "wheel"].forEach(ev =>
    window.addEventListener(ev, () => {
      if (state.settings && !$("#app-shell").classList.contains("hidden")) resetLockTimer();
    }, { passive: true }));
}

async function boot() {
  applyTheme(localStorage.getItem("sv-theme") || "light");
  injectIcons();
  $("#logo-mark").innerHTML = I.shield;
  $("#logo-mark-side").innerHTML = I.shield;
  $(".empty-icon").innerHTML = I.box;
  bindLogin();
  bindAppUI();
  const exists = await api.VaultExists();
  showLogin(!exists); // 无库 → 创建模式；有库 → 解锁
}

// 等 Wails 注入 window.go 绑定
function whenReady(fn, tries = 0) {
  if (window.go && window.go.main && window.go.main.App) {
    api = window.go.main.App;
    fn();
  } else if (tries < 100) {
    setTimeout(() => whenReady(fn, tries + 1), 100);
  } else {
    document.body.innerHTML = "<div style='padding:40px'>前端初始化失败：未找到后端绑定。请重新打包运行。</div>";
  }
}
whenReady(boot);
