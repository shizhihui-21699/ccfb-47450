/* 二歧式分类检索表系统 —— 原生 JS 前端 */
"use strict";

const state = {
  data: null,        // GET /api/data 的快照
  key: null,         // GET /api/key 的检索表
  identifyPath: "",  // 逐步检索当前节点 path
  history: [],       // 逐步检索已选路径
  editingSpeciesId: null,
};

const $ = (sel, root = document) => root.querySelector(sel);
const $$ = (sel, root = document) => [...root.querySelectorAll(sel)];
const esc = (s) => String(s ?? "").replace(/[&<>"']/g, (c) =>
  ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c]));

async function api(path, opts = {}) {
  const res = await fetch(path, {
    headers: { "Content-Type": "application/json" },
    ...opts,
  });
  const body = await res.json().catch(() => ({}));
  if (!res.ok) throw new Error(body.error || `请求失败 (${res.status})`);
  return body;
}

function toast(msg, isError = false) {
  const el = $("#toast");
  el.textContent = msg;
  el.className = "toast" + (isError ? " error" : "");
  el.hidden = false;
  clearTimeout(toast._t);
  toast._t = setTimeout(() => { el.hidden = true; }, 3200);
}

// ---------- 启动 ----------
async function boot() {
  bindTabs();
  bindModals();
  bindStaticActions();
  await refreshAll();
}

async function refreshAll() {
  state.data = await api("/api/data");
  state.key = await api("/api/key");
  renderAll();
}

async function refreshKey() {
  state.key = await api("/api/key");
  renderKey();
  renderIdentify();
}

function renderAll() {
  $("#genusTitle").textContent =
    `${state.data.genus}（${state.data.species.length} 种 · ${state.data.characters.length} 个性状）`;
  renderKey();
  renderIdentify();
  renderDataTab();
}

function bindTabs() {
  $$(".tab").forEach((tab) => tab.addEventListener("click", () => {
    $$(".tab").forEach((t) => t.classList.remove("active"));
    $$(".tab-panel").forEach((p) => p.classList.remove("active"));
    tab.classList.add("active");
    $(`#tab-${tab.dataset.tab}`).classList.add("active");
  }));
}

function bindModals() {
  $$("[data-close]").forEach((btn) =>
    btn.addEventListener("click", () => { $(`#${btn.dataset.close}`).hidden = true; }));
  $$(".modal-backdrop").forEach((bd) =>
    bd.addEventListener("click", (e) => { if (e.target === bd) bd.hidden = true; }));
}

function bindStaticActions() {
  $("#btnAddChar").addEventListener("click", openCharModal);
  $("#btnSaveChar").addEventListener("click", saveChar);
  $("#btnAddSpecies").addEventListener("click", () => openSpeciesModal(null));
  $("#btnSaveSpecies").addEventListener("click", saveSpecies);
  $("#btnBack").addEventListener("click", identifyBack);
  $("#btnRestart").addEventListener("click", () => { state.identifyPath = ""; state.history = []; renderIdentify(); });
  $("#btnClearOverride").addEventListener("click", clearOverride);
}

// ---------- 检索表渲染 ----------
function speciesMap() {
  const m = new Map();
  state.data.species.forEach((s) => m.set(s.id, s));
  return m;
}

function renderKey() {
  const { stats } = state.key;
  $("#keyStats").innerHTML = [
    `分岐对 <b>${stats.couplets}</b>`,
    `最大层数 <b>${stats.height}</b>`,
    `死胡同 <b>${stats.blocks}</b>`,
  ].map((t) => `<span class="stat-chip">${t}</span>`).join("");

  const warns = [];
  stats.blocksDetail.forEach((g) => {
    const names = g.speciesIds.map((id) => labelOf(id)).join("、");
    if (g.reason === "no-effective-character") {
      warns.push(`<div class="warning-card block-card">⚠ 无法继续检索：${esc(names)}
        —— 这些物种虽有不同的性状记录，但缺失/多态数据使任何性状分区都无法把它们拆开，建议补测缺失性状。</div>`);
    } else if (g.speciesIds.length > 1) {
      warns.push(`<div class="warning-card block-card">⚠ 无法区分：${esc(names)}
        —— 这些物种在全部 ${state.data.characters.length} 个性状上的观测完全相同，需要补充新的鉴别性状。</div>`);
    }
  });
  const invalid = collectInvalid(state.key.root);
  invalid.forEach((n) => warns.push(
    `<div class="warning-card">↩ 节点「${esc(n.characterName)}」(${esc(n.path || "根")})：${esc(n.overrideInvalid)}</div>`));
  $("#keyWarnings").innerHTML = warns.join("");

  $("#keyTree").innerHTML = renderNode(state.key.root);
  bindTreeEvents();
}

function collectInvalid(n, acc = []) {
  if (!n) return acc;
  if (n.overrideInvalid) acc.push(n);
  if (n.kind === "couplet") { collectInvalid(n.a, acc); collectInvalid(n.b, acc); }
  return acc;
}

function labelOf(id) {
  const sp = speciesMap().get(id);
  return sp ? `${state.data.genus} ${sp.epithet}${sp.chineseName ? "（" + sp.chineseName + "）" : ""}` : id;
}

const nodeDomId = (path) => `node-${path || "root"}`;

function renderNode(n) {
  if (n.kind === "terminal") {
    return `<div class="endpoint terminal" id="${nodeDomId(n.path)}">
      <div class="endpoint-title">🌿 <span class="species-name">${esc(labelOf(n.speciesIds[0]))}</span></div>
    </div>`;
  }
  if (n.kind === "block") {
    const list = n.block.speciesIds.map((id) =>
      `<span class="species-name">${esc(labelOf(id))}</span>`).join("<br>");
    const multi = n.block.speciesIds.length > 1;
    const head = multi
      ? `<span class="badge block">无法区分</span>` : `<span class="badge warn">终点</span>`;
    const reasonText = n.block.reason === "no-effective-character"
      ? "缺失/多态数据使现有性状无法继续拆分"
      : "下列物种在全部性状上的观测完全相同";
    return `<div class="endpoint block" id="${nodeDomId(n.path)}">
      <div class="endpoint-title">${head}${multi ? ` ${esc(reasonText)}` : ""}</div>
      <div class="block-species">${list}</div>
    </div>`;
  }
  const dupBadge = n.duplicated?.length
    ? `<span class="badge dup" title="这些物种因性状缺失或多态跨界而同时出现在两支">重复出现 ${n.duplicated.length} 种</span>` : "";
  const manualBadge = n.manual ? `<span class="badge manual">手工调整</span>` : "";
  return `
  <div class="couplet" id="${nodeDomId(n.path)}">
    <div class="couplet-head">
      <span class="couplet-no">${n.coupletNo}</span>
      <span class="couplet-char">${esc(n.characterName)}</span>
      ${dupBadge}${manualBadge}
      <span class="spacer"></span>
      <button class="btn small btn-adjust" data-path="${esc(n.path)}">调整本步</button>
    </div>
    ${n.overrideInvalid ? `<div class="invalid-note">↩ ${esc(n.overrideInvalid)}</div>` : ""}
    <div class="couplet-body">
      ${renderLead(n, "a", 1)}
      ${renderLead(n, "b", 2)}
    </div>
    <div class="children">
      ${renderNode(n.a)}
      ${renderNode(n.b)}
    </div>
  </div>`;
}

function renderLead(n, branch, leadNo) {
  const child = n[branch];
  const states = branch === "a" ? n.stateNamesA : n.stateNamesB;
  const goto = branch === "a" ? n.gotoA : n.gotoB;
  const dupIds = new Set(n.duplicated || []);
  const childIds = child.speciesIds.filter((id) => dupIds.has(id));
  const dupNote = childIds.length
    ? `<span class="badge dup">含重复物种：${childIds.map(esc).join(", ")}</span>` : "";
  const gotoHtml = goto
    ? `<a class="goto-link" href="#${nodeDomId(child.path)}" data-goto="${esc(child.path)}">→ 第 ${goto} 对</a>`
    : child.kind === "terminal"
      ? `<span class="goto-link">→ 检索终点</span>`
      : `<span class="goto-link">→ 死胡同（${child.block.speciesIds.length} 种）</span>`;
  return `
  <div class="lead">
    <div class="lead-label"><span class="lead-no">${n.coupletNo}.${leadNo}</span>
      <span class="lead-states">${esc(states.join(" / "))}</span></div>
    <div class="lead-meta">${gotoHtml}${dupNote}</div>
  </div>`;
}

function bindTreeEvents() {
  $$(".btn-adjust").forEach((btn) =>
    btn.addEventListener("click", () => openOptionsModal(btn.dataset.path)));
  $$("[data-goto]").forEach((a) =>
    a.addEventListener("click", (e) => {
      e.preventDefault();
      $(`#${nodeDomId(a.dataset.goto)}`)?.scrollIntoView({ behavior: "smooth", block: "start" });
    }));
}

// ---------- 手工调整 ----------
let modalPath = "";

async function openOptionsModal(path) {
  modalPath = path;
  $("#optionsModal").hidden = false;
  $("#optionsList").innerHTML = `<p class="modal-note">正在加载可选分区…</p>`;
  try {
    const { options, node } = await api(`/api/node-options?path=${encodeURIComponent(path)}`);
    $("#btnClearOverride").hidden = !node.manual;
    $("#optionsList").innerHTML = options.map((o, i) => `
      <div class="option-row ${o.manual ? "manual-current" : o.current ? "current" : ""}"
           data-idx="${i}">
        <div class="or-head">
          <span class="or-char">${esc(o.characterName)}</span>
          ${o.manual ? `<span class="badge manual">当前手工</span>`
            : o.current ? `<span class="badge dup">当前自动</span>` : ""}
        </div>
        <div class="or-split">A：${esc(o.stateNamesA.join(" / "))}　｜　B：${esc(o.stateNamesB.join(" / "))}</div>
        <div class="or-metrics">
          <span>评分（最大支）<b>${o.score}</b></span>
          <span>A 支 ${o.sizeA} 种 / B 支 ${o.sizeB} 种</span>
          <span>重复出现 ${o.dupCount} 种</span>
        </div>
      </div>`).join("");
    $$("#optionsList .option-row").forEach((row) =>
      row.addEventListener("click", () => applyOverride(options[+row.dataset.idx])));
  } catch (err) {
    $("#optionsList").innerHTML = `<p class="modal-note">${esc(err.message)}</p>`;
  }
}

async function applyOverride(opt) {
  try {
    state.key = await api(`/api/overrides/${encodeURIComponent(modalPath)}`, {
      method: "PUT",
      body: JSON.stringify({ characterId: opt.characterId, statesA: opt.statesA }),
    });
    $("#optionsModal").hidden = true;
    renderKey();
    renderIdentify();
    toast("已应用手工调整，子树已重新生成");
  } catch (err) {
    toast(err.message, true);
  }
}

async function clearOverride() {
  try {
    state.key = await api(`/api/overrides/${encodeURIComponent(modalPath)}`, { method: "DELETE" });
    $("#optionsModal").hidden = true;
    renderKey();
    renderIdentify();
    toast("已恢复自动选择");
  } catch (err) {
    toast(err.message, true);
  }
}

// ---------- 逐步检索 ----------
function renderIdentify() {
  const root = state.key.root;
  let node = findNode(root, state.identifyPath);
  if (!node) {
    // 数据变更后旧路径失效：回到起点并清空历史
    state.identifyPath = "";
    state.history = [];
    node = root;
  }
  const crumb = $("#identifyBreadcrumb");
  crumb.innerHTML = `<span class="crumb">起点（${root.speciesIds.length} 种）</span>` +
    state.history.map((h, i) =>
      `<span class="crumb">第 ${i + 1} 步：<b>${esc(h.characterName)} → ${esc(h.choice)}</b></span>`).join("");

  const body = $("#identifyBody");
  $("#btnBack").hidden = state.history.length === 0;

  if (node.kind === "terminal") {
    const sp = speciesMap().get(node.speciesIds[0]);
    body.innerHTML = `
      <div class="identify-card result-hero">
        <div class="big">${esc(state.data.genus)} ${esc(sp.epithet)}</div>
        <div class="zh">${esc(sp.chineseName || "")}</div>
        <p class="endpoint-detail">经 ${state.history.length} 步分岐检索到唯一物种。</p>
      </div>`;
    return;
  }
  if (node.kind === "block") {
    const noEffective = node.block.reason === "no-effective-character";
    body.innerHTML = `
      <div class="identify-card">
        <div class="endpoint-title"><span class="badge block">${noEffective ? "无有效鉴别性状" : "无法区分"}</span></div>
        <p>${noEffective
          ? "剩余物种虽有不同记录，但缺失或多态数据使任何性状分区都无法把它们拆开："
          : "剩余物种在全部性状上的观测完全相同，现有数据无法继续检索："}</p>
        <div class="block-species">${node.block.speciesIds.map((id) =>
          `<span class="species-name">${esc(labelOf(id))}</span>`).join("<br>")}</div>
        <p class="endpoint-detail">${noEffective ? "建议补测这些物种的缺失性状。" : "建议为它们补充新的鉴别性状。"}</p>
      </div>`;
    return;
  }

  const dup = new Set(node.duplicated || []);
  const dupNote = (ids) => dup.size
    ? `<span class="opt-meta">本步有 ${dup.size} 个物种因性状缺失/多态同时保留在两支：
        ${[...dup].map(esc).join("、")}</span>` : "";
  body.innerHTML = `
    <div class="identify-card">
      <div class="identify-question">${esc(node.characterName)}？
        <span class="endpoint-detail">（尚余 ${node.speciesIds.length} 种）</span></div>
      <div class="identify-options">
        <button class="identify-option" data-branch="a">
          <span class="opt-states">${esc(node.stateNamesA.join(" / "))}</span>
          <span class="opt-meta">该支含 ${node.a.speciesIds.length} 种${node.gotoA ? `，通向第 ${node.gotoA} 对` : ""}</span>
          ${dupNote()}
        </button>
        <button class="identify-option" data-branch="b">
          <span class="opt-states">${esc(node.stateNamesB.join(" / "))}</span>
          <span class="opt-meta">该支含 ${node.b.speciesIds.length} 种${node.gotoB ? `，通向第 ${node.gotoB} 对` : ""}</span>
        </button>
      </div>
      <details class="remain-list">
        <summary>当前候选物种（${node.speciesIds.length}）</summary>
        <div class="remain-chips">${node.speciesIds
          .map((id) => `<span class="mini-chip species-name">${esc(labelOf(id))}</span>`).join("")}</div>
      </details>
    </div>`;
  $$("#identifyBody .identify-option").forEach((btn) =>
    btn.addEventListener("click", () => {
      const branch = btn.dataset.branch;
      const choice = (branch === "a" ? node.stateNamesA : node.stateNamesB).join(" / ");
      state.history.push({ characterName: node.characterName, choice });
      state.identifyPath = node[branch].path;
      renderIdentify();
    }));
}

function identifyBack() {
  state.history.pop();
  const parts = state.identifyPath.split("/").filter(Boolean);
  parts.pop();
  state.identifyPath = parts.join("/");
  renderIdentify();
}

function findNode(n, path) {
  if (!n) return null;
  if (n.path === path) return n;
  return findNode(n.a, path) || findNode(n.b, path);
}

// ---------- 数据管理 ----------
function renderDataTab() {
  $("#charList").innerHTML = state.data.characters.map((c) => `
    <div class="char-item">
      <div class="cname">${esc(c.name)} <span class="endpoint-detail">(${c.id})</span></div>
      <div class="cstates">${c.states.map(esc).join(" · ")}</div>
    </div>`).join("");

  const chars = state.data.characters;
  const table = $("#speciesTable");
  $("thead", table).innerHTML = `<tr>
    <th>物种</th>${chars.map((c) => `<th>${esc(c.name)}</th>`).join("")}<th>操作</th></tr>`;
  $("tbody", table).innerHTML = state.data.species.map((sp) => `
    <tr>
      <td><span class="sp-epithet">${esc(sp.epithet)}</span>
        <div class="endpoint-detail">${esc(sp.chineseName || "")} <span>(${sp.id})</span></div></td>
      ${chars.map((c) => stateCell(sp, c)).join("")}
      <td><div class="row-actions">
        <button class="btn small btn-edit" data-id="${esc(sp.id)}">编辑</button>
        <button class="btn small danger btn-del" data-id="${esc(sp.id)}">删除</button>
      </div></td>
    </tr>`).join("");

  $$(".btn-edit").forEach((b) => b.addEventListener("click", () => openSpeciesModal(b.dataset.id)));
  $$(".btn-del").forEach((b) => b.addEventListener("click", () => deleteSpecies(b.dataset.id)));
}

function stateCell(sp, c) {
  const obs = sp.states[c.id];
  if (!obs || obs.length === 0) return `<td class="missing">缺失</td>`;
  const poly = obs.length > 1;
  return `<td class="${poly ? "poly" : ""}">${obs.map((i) => esc(c.states[i])).join(" / ")}
    ${poly ? '<span class="badge dup">多态</span>' : ""}</td>`;
}

function openCharModal() {
  $("#fCharName").value = "";
  $("#fCharStates").value = "";
  $("#charModal").hidden = false;
}

async function saveChar() {
  const name = $("#fCharName").value.trim();
  const states = $("#fCharStates").value.split("\n").map((s) => s.trim()).filter(Boolean);
  try {
    await api("/api/characters", { method: "POST", body: JSON.stringify({ name, states }) });
    $("#charModal").hidden = true;
    await refreshAll();
    toast("性状已添加");
  } catch (err) { toast(err.message, true); }
}

function openSpeciesModal(id) {
  state.editingSpeciesId = id;
  const sp = id ? state.data.species.find((s) => s.id === id) : null;
  $("#speciesModalTitle").textContent = sp ? `编辑物种 ${sp.epithet}` : "新增物种";
  $("#fEpithet").value = sp?.epithet || "";
  $("#fChinese").value = sp?.chineseName || "";
  $("#fStates").innerHTML = state.data.characters.map((c) => {
    const sel = new Set(sp?.states[c.id] || []);
    return `<div class="state-group">
      <div class="sg-name">${esc(c.name)}</div>
      <div class="state-checks">${c.states.map((st, i) => `
        <label><input type="checkbox" data-char="${esc(c.id)}" value="${i}" ${sel.has(i) ? "checked" : ""}>
          ${esc(st)}</label>`).join("")}
        <label><input type="checkbox" class="missing-check" data-char="${esc(c.id)}"
          ${!sel.size ? "checked" : ""}> 数据缺失（全不选等同此项）</label>
      </div>
    </div>`;
  }).join("");
  // “数据缺失”勾选框与状态勾选互斥联动
  $$("#fStates .missing-check").forEach((mc) => {
    mc.addEventListener("change", () => {
      if (mc.checked) $$(`#fStates input[data-char="${CSS.escape(mc.dataset.char)}"]:not(.missing-check)`)
        .forEach((cb) => { cb.checked = false; });
    });
  });
  $$("#fStates input[type=checkbox]:not(.missing-check)").forEach((cb) => {
    cb.addEventListener("change", () => {
      if (cb.checked) {
        const mc = $(`#fStates .missing-check[data-char="${CSS.escape(cb.dataset.char)}"]`);
        if (mc) mc.checked = false;
      }
    });
  });
  $("#speciesModal").hidden = false;
}

async function saveSpecies() {
  const states = {};
  state.data.characters.forEach((c) => {
    const vals = $$(`#fStates input[data-char="${CSS.escape(c.id)}"]:not(.missing-check):checked`)
      .map((cb) => +cb.value).sort((a, b) => a - b);
    states[c.id] = vals; // 空数组即缺失
  });
  const payload = {
    epithet: $("#fEpithet").value.trim(),
    chineseName: $("#fChinese").value.trim(),
    states,
  };
  try {
    if (state.editingSpeciesId) {
      await api(`/api/species/${encodeURIComponent(state.editingSpeciesId)}`, {
        method: "PUT", body: JSON.stringify(payload),
      });
    } else {
      await api("/api/species", { method: "POST", body: JSON.stringify(payload) });
    }
    $("#speciesModal").hidden = true;
    await refreshAll();
    toast("物种已保存");
  } catch (err) { toast(err.message, true); }
}

async function deleteSpecies(id) {
  const sp = state.data.species.find((s) => s.id === id);
  if (!confirm(`确定删除物种 ${sp.epithet}？`)) return;
  try {
    await api(`/api/species/${encodeURIComponent(id)}`, { method: "DELETE" });
    await refreshAll();
    toast("物种已删除");
  } catch (err) { toast(err.message, true); }
}

boot();
