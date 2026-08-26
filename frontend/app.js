"use strict";

const state = {
  datasets: [],
  policies: [],
  holds: [],
  exceptions: [],
  purgeJobs: [],
  audit: [],
  overview: null,
  activeView: "overview",
};

async function api(path, options = {}) {
  const headers = new Headers(options.headers || {});
  headers.set("Accept", "application/json");
  headers.set("X-Actor", "web-operator");
  if (options.body) headers.set("Content-Type", "application/json");
  if (options.method && options.method !== "GET") {
    headers.set("Idempotency-Key", makeKey());
  }
  const response = await fetch(path, { ...options, headers });
  let payload;
  try {
    payload = await response.json();
  } catch {
    throw new Error(`服务器返回了 ${response.status} 但没有 JSON`);
  }
  if (!response.ok) {
    const error = new Error(payload.error?.message || `请求失败 (${response.status})`);
    error.code = payload.error?.code || "request_failed";
    error.fields = payload.error?.fields || {};
    throw error;
  }
  return payload.data;
}

function makeKey() {
  if (globalThis.crypto?.randomUUID) return globalThis.crypto.randomUUID();
  return `web-${Date.now()}-${Math.random().toString(16).slice(2)}`;
}

async function loadAll({ quiet = false } = {}) {
  setConnection("pending", "正在刷新");
  try {
    const statusFilter = document.querySelector("#dataset-status-filter")?.value || "";
    const jobFilter = document.querySelector("#job-state-filter")?.value || "";
    const auditFilter = document.querySelector("#audit-entity-filter")?.value || "";
    const [datasets, policies, holds, exceptions, purgeJobs, audit, overview] = await Promise.all([
      api(`/api/datasets?limit=500&status=${encodeURIComponent(statusFilter)}`),
      api("/api/policies"),
      api("/api/holds"),
      api("/api/exceptions"),
      api(`/api/purge-jobs?limit=500&state=${encodeURIComponent(jobFilter)}`),
      api(`/api/audit?limit=100&entity_type=${encodeURIComponent(auditFilter)}`),
      api("/api/overview"),
    ]);
    Object.assign(state, { datasets, policies, holds, exceptions, purgeJobs, audit, overview });
    renderAll();
    setConnection("ok", "控制台就绪");
    if (!quiet) toast("数据已刷新");
  } catch (error) {
    setConnection("error", "连接失败");
    toast(error.message, true);
  }
}

function setConnection(status, label) {
  const dot = document.querySelector("#connection-dot");
  const text = document.querySelector("#connection-label");
  dot.className = "status-dot" + (status === "pending" ? "" : " " + status);
  text.textContent = label;
}

function renderAll() {
  renderOverview();
  renderDatasets();
  renderPolicies();
  renderHolds();
  renderExceptions();
  renderPurgeJobs();
  renderAudit();
  renderSelects();
}

function renderOverview() {
  const o = state.overview || {};
  document.querySelector("#metric-datasets").textContent = o.datasets ?? 0;
  document.querySelector("#metric-purged").textContent = `${o.purged_datasets ?? 0} 已清除`;
  document.querySelector("#metric-policies").textContent = o.active_policies ?? 0;
  document.querySelector("#metric-holds").textContent = o.active_holds ?? 0;
  document.querySelector("#metric-awaiting").textContent = o.awaiting_approval ?? 0;
  document.querySelector("#metric-open").textContent = `${o.open_purge_jobs ?? 0} 待清除`;
  const list = document.querySelector("#overview-audit");
  list.innerHTML = "";
  for (const record of state.audit.slice(0, 12)) {
    const item = document.createElement("li");
    item.textContent = `${record.action} · ${record.entity_id || "—"}`;
    const when = document.createElement("span");
    when.className = "when";
    when.textContent = fmtTime(record.occurred_at);
    item.appendChild(when);
    list.appendChild(item);
  }
}

function renderDatasets() {
  document.querySelector("#dataset-count").textContent = `${state.datasets.length} 个数据集`;
  const body = document.querySelector("#datasets-table");
  body.innerHTML = "";
  if (!state.datasets.length) {
    body.innerHTML = '<tr class="empty-row"><td colspan="7">暂无数据集，点击“登记数据集”开始</td></tr>';
    return;
  }
  for (const d of state.datasets) {
    const tr = document.createElement("tr");
    tr.innerHTML = `
      <td><strong>${esc(d.name)}</strong><br><small>${esc(d.id)}</small></td>
      <td>${esc(d.category)}</td>
      <td><span class="badge ${classificationClass(d.classification)}">${esc(d.classification)}</span></td>
      <td>${esc(d.owner)}</td>
      <td>${statusBadge(d.status)}</td>
      <td>${fmtTime(d.last_modified_at)}</td>
      <td class="actions"></td>`;
    const actions = tr.querySelector(".actions");
    if (d.status === "active") {
      actions.appendChild(actionButton("归档", () => datasetAction(`/api/datasets/${d.id}/archive`, "归档")));
      actions.appendChild(actionButton("绑定策略", () => openBind(d)));
    } else if (d.status === "archived") {
      actions.appendChild(actionButton("恢复", () => datasetAction(`/api/datasets/${d.id}/restore`, "恢复")));
    }
    body.appendChild(tr);
  }
}

function renderPolicies() {
  document.querySelector("#policy-count").textContent = `${state.policies.length} 条策略`;
  const body = document.querySelector("#policies-table");
  body.innerHTML = "";
  if (!state.policies.length) {
    body.innerHTML = '<tr class="empty-row"><td colspan="7">暂无策略</td></tr>';
    return;
  }
  for (const p of state.policies) {
    const tr = document.createElement("tr");
    tr.innerHTML = `
      <td><strong>${esc(p.name)}</strong><br><small>${esc(p.id)}</small></td>
      <td>${esc(p.retention_duration)}</td>
      <td>${esc(p.purge_method)}</td>
      <td>${p.requires_approval ? "是" : "否"}</td>
      <td>${statusBadge(p.status)}</td>
      <td>v${p.version}</td>
      <td class="actions"></td>`;
    const actions = tr.querySelector(".actions");
    if (p.status === "draft") actions.appendChild(actionButton("激活", () => policyAction(`/api/policies/${p.id}/activate`)));
    if (p.status === "active") actions.appendChild(actionButton("退役", () => policyAction(`/api/policies/${p.id}/retire`)));
    body.appendChild(tr);
  }
}

function renderHolds() {
  document.querySelector("#hold-count").textContent = `${state.holds.length} 条冻结`;
  const body = document.querySelector("#holds-table");
  body.innerHTML = "";
  if (!state.holds.length) {
    body.innerHTML = '<tr class="empty-row"><td colspan="6">暂无保留冻结</td></tr>';
    return;
  }
  for (const h of state.holds) {
    const tr = document.createElement("tr");
    tr.innerHTML = `
      <td><strong>${esc(h.name)}</strong><br><small>${esc(h.id)}</small></td>
      <td>${esc(h.reason)}</td>
      <td>${h.dataset_ids ? h.dataset_ids.join(", ") : ""}</td>
      <td>${statusBadge(h.status)}</td>
      <td>${h.expires_at ? fmtTime(h.expires_at) : "—"}</td>
      <td class="actions"></td>`;
    const actions = tr.querySelector(".actions");
    if (h.status === "active") actions.appendChild(actionButton("释放", () => holdAction(h.id)));
    body.appendChild(tr);
  }
}

function renderExceptions() {
  document.querySelector("#exception-count").textContent = `${state.exceptions.length} 条例外`;
  const body = document.querySelector("#exceptions-table");
  body.innerHTML = "";
  if (!state.exceptions.length) {
    body.innerHTML = '<tr class="empty-row"><td colspan="6">暂无策略例外</td></tr>';
    return;
  }
  for (const e of state.exceptions) {
    const tr = document.createElement("tr");
    tr.innerHTML = `
      <td>${esc(e.dataset_id)}</td>
      <td>${esc(e.policy_id)}</td>
      <td>${esc(e.retention_duration)}</td>
      <td>${esc(e.reason)}</td>
      <td>${statusBadge(e.status)}</td>
      <td class="actions"></td>`;
    const actions = tr.querySelector(".actions");
    if (e.status === "pending") {
      actions.appendChild(actionButton("批准", () => exceptionAction(`/api/exceptions/${e.id}/approve`)));
      actions.appendChild(actionButton("驳回", () => exceptionAction(`/api/exceptions/${e.id}/reject`), true));
    }
    if (e.status === "approved") actions.appendChild(actionButton("撤销", () => exceptionAction(`/api/exceptions/${e.id}/revoke`), true));
    body.appendChild(tr);
  }
}

function renderPurgeJobs() {
  document.querySelector("#job-count").textContent = `${state.purgeJobs.length} 个任务`;
  const body = document.querySelector("#purge-jobs-table");
  body.innerHTML = "";
  if (!state.purgeJobs.length) {
    body.innerHTML = '<tr class="empty-row"><td colspan="7">暂无清除任务</td></tr>';
    return;
  }
  for (const j of state.purgeJobs) {
    const tr = document.createElement("tr");
    tr.innerHTML = `
      <td><small>${esc(j.id)}</small></td>
      <td>${esc(j.dataset_id)}</td>
      <td>${statusBadge(j.state)}</td>
      <td>${j.attempt_count}/${j.max_attempts}</td>
      <td>${j.evidence_digest ? `<small>${esc(j.evidence_digest.slice(0, 12))}…</small>` : "—"}</td>
      <td>${fmtTime(j.created_at)}</td>
      <td class="actions"></td>`;
    const actions = tr.querySelector(".actions");
    if (j.state === "awaiting_approval") actions.appendChild(actionButton("批准", () => purgeJobAction(`/api/purge-jobs/${j.id}/approve`)));
    if (["scheduled", "awaiting_approval", "approved"].includes(j.state)) actions.appendChild(actionButton("取消", () => purgeJobAction(`/api/purge-jobs/${j.id}/cancel`), true));
    body.appendChild(tr);
  }
}

function renderAudit() {
  document.querySelector("#audit-count").textContent = `${state.audit.length} 条记录`;
  const body = document.querySelector("#audit-table");
  body.innerHTML = "";
  if (!state.audit.length) {
    body.innerHTML = '<tr class="empty-row"><td colspan="5">暂无审计记录</td></tr>';
    return;
  }
  for (const r of state.audit) {
    const tr = document.createElement("tr");
    tr.innerHTML = `
      <td>${fmtTime(r.occurred_at)}</td>
      <td>${esc(r.actor)}</td>
      <td>${esc(r.action)}</td>
      <td>${esc(r.entity_type)}/${esc(r.entity_id || "—")}</td>
      <td><small>${esc(JSON.stringify(r.details || {}))}</small></td>`;
    body.appendChild(tr);
  }
}

function renderSelects() {
  const bindSelect = document.querySelector("#bind-policy-select");
  const exceptionDataset = document.querySelector("#exception-dataset-select");
  const exceptionPolicy = document.querySelector("#exception-policy-select");
  bindSelect.innerHTML = state.policies.filter((p) => p.status === "active")
    .map((p) => `<option value="${esc(p.id)}">${esc(p.name)} (${esc(p.id)})</option>`).join("");
  exceptionDataset.innerHTML = state.datasets.filter((d) => d.status !== "purged")
    .map((d) => `<option value="${esc(d.id)}">${esc(d.name)} (${esc(d.id)})</option>`).join("");
  exceptionPolicy.innerHTML = state.policies.filter((p) => p.status === "active")
    .map((p) => `<option value="${esc(p.id)}">${esc(p.name)} (${esc(p.id)})</option>`).join("");
}

function actionButton(label, onClick, danger = false) {
  const button = document.createElement("button");
  button.type = "button";
  button.className = "row-action" + (danger ? " danger" : "");
  button.textContent = label;
  button.addEventListener("click", onClick);
  return button;
}

async function datasetAction(path, label) {
  try {
    await api(path, { method: "POST" });
    toast(`已${label}`);
    await loadAll({ quiet: true });
  } catch (error) {
    toast(error.message, true);
  }
}

async function policyAction(path) {
  try {
    await api(path, { method: "POST" });
    toast("策略状态已更新");
    await loadAll({ quiet: true });
  } catch (error) {
    toast(error.message, true);
  }
}

async function holdAction(id) {
  try {
    await api(`/api/holds/${id}/release`, { method: "POST" });
    toast("冻结已释放");
    await loadAll({ quiet: true });
  } catch (error) {
    toast(error.message, true);
  }
}

async function exceptionAction(path) {
  try {
    await api(path, { method: "POST" });
    toast("例外状态已更新");
    await loadAll({ quiet: true });
  } catch (error) {
    toast(error.message, true);
  }
}

async function purgeJobAction(path) {
  try {
    await api(path, { method: "POST" });
    toast("清除任务已更新");
    await loadAll({ quiet: true });
  } catch (error) {
    toast(error.message, true);
  }
}

function openBind(dataset) {
  const dialog = document.querySelector("#bind-dialog");
  document.querySelector("#bind-form input[name=dataset_id]").value = dataset.id;
  renderSelects();
  dialog.showModal();
}

function openDialog(id) {
  const dialog = document.querySelector(`#${id}`);
  const form = dialog.querySelector("form");
  if (form) {
    form.reset();
    form.querySelector("[data-form-error]").textContent = "";
  }
  if (id === "bind-dialog" || id === "exception-dialog") renderSelects();
  dialog.showModal();
}

function submitForm(formId, path, onSuccess) {
  const form = document.querySelector(`#${formId}`);
  const errorEl = form.querySelector("[data-form-error]");
  form.addEventListener("submit", async (event) => {
    event.preventDefault();
    errorEl.textContent = "";
    const payload = Object.fromEntries(new FormData(form).entries());
    if (formId === "hold-form") {
      payload.dataset_ids = payload.dataset_ids.split(",").map((s) => s.trim()).filter(Boolean);
    }
    if (formId === "policy-form") {
      payload.requires_approval = form.querySelector("[name=requires_approval]").checked;
      payload.review_days = Number(payload.review_days || 0);
    }
    try {
      const target = typeof path === "function" ? path() : path;
      await api(target, { method: "POST", body: JSON.stringify(payload) });
      toast("操作成功");
      form.closest("dialog").close();
      if (onSuccess) onSuccess();
      await loadAll({ quiet: true });
    } catch (error) {
      errorEl.textContent = error.message;
    }
  });
}

function esc(value) {
  return String(value ?? "").replace(/[&<>"']/g, (ch) => ({
    "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;",
  }[ch]));
}

function fmtTime(iso) {
  if (!iso) return "—";
  const date = new Date(iso);
  if (Number.isNaN(date.getTime())) return iso;
  return date.toLocaleString("zh-CN", { hour12: false });
}

function statusBadge(status) {
  const map = {
    active: "active", archived: "info", purged: "", draft: "info", retired: "",
    released: "info", pending: "warn", approved: "active", rejected: "danger", revoked: "",
    scheduled: "info", awaiting_approval: "warn", running: "info", completed: "active", failed: "danger", cancelled: "",
  };
  return `<span class="badge ${map[status] || ""}">${esc(status)}</span>`;
}

function classificationClass(c) {
  if (c === "confidential" || c === "restricted") return "danger";
  if (c === "internal") return "info";
  return "";
}

function toast(message, isError = false) {
  const region = document.querySelector("#toast-region");
  const el = document.createElement("div");
  el.className = "toast" + (isError ? " error" : "");
  el.textContent = message;
  region.appendChild(el);
  setTimeout(() => el.remove(), 3500);
}

function bindEvents() {
  document.querySelectorAll(".tab").forEach((tab) => {
    tab.addEventListener("click", () => {
      document.querySelectorAll(".tab").forEach((t) => t.classList.remove("active"));
      document.querySelectorAll(".view").forEach((v) => v.classList.remove("active"));
      tab.classList.add("active");
      document.querySelector(`#view-${tab.dataset.view}`).classList.add("active");
      state.activeView = tab.dataset.view;
    });
  });

  document.querySelectorAll("[data-open-dialog]").forEach((button) => {
    button.addEventListener("click", () => openDialog(button.dataset.openDialog));
  });
  document.querySelectorAll("[data-close-dialog]").forEach((button) => {
    button.addEventListener("click", () => button.closest("dialog").close());
  });
  document.querySelectorAll("[data-show-view]").forEach((button) => {
    button.addEventListener("click", () => document.querySelector(`.tab[data-view=${button.dataset.showView}]`).click());
  });

  document.querySelector("#refresh-button").addEventListener("click", () => loadAll());
  document.querySelector("#evaluate-button").addEventListener("click", async () => {
    try {
      const result = await api("/api/evaluations/run", { method: "POST" });
      toast(`评估完成，新调度 ${result.created} 个清除任务`);
      await loadAll({ quiet: true });
    } catch (error) {
      toast(error.message, true);
    }
  });

  ["#dataset-status-filter", "#job-state-filter", "#audit-entity-filter"].forEach((selector) => {
    document.querySelector(selector).addEventListener("change", () => loadAll({ quiet: true }));
  });

  submitForm("dataset-form", "/api/datasets");
  submitForm("bind-form", () => `/api/datasets/${document.querySelector("#bind-form input[name=dataset_id]").value}/bindings`);
  submitForm("policy-form", "/api/policies");
  submitForm("hold-form", "/api/holds");
  submitForm("exception-form", "/api/exceptions");
}

if (typeof document !== "undefined") {
  document.addEventListener("DOMContentLoaded", () => {
    bindEvents();
    loadAll();
  });
}
