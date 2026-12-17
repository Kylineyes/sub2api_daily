// 渲染层：把接口数据写入指标与表格 DOM。
// 约定：金额统一保留两位小数；token 统一以 M 为单位展示。

// fmtNum 格式化整数（千分位）。
function fmtNum(v) {
  var n = Number(v || 0);
  return isNaN(n) ? String(v) : n.toLocaleString("zh-CN");
}

// fmtMoney 格式化金额（¥ + 两位小数）。
function fmtMoney(v) {
  var n = Number(v || 0);
  if (isNaN(n)) { return "¥0.00"; }
  return "¥" + n.toLocaleString("zh-CN", {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2
  });
}

// fmtDate 将 RFC3339 时间截断为 YYYY-MM-DD HH:mm:ss。
function fmtDate(s) {
  if (!s) { return ""; }
  return String(s).replace("T", " ").slice(0, 19);
}

// makeCell 生成等宽单元格；表格统一字体由 CSS 控制。
function makeCell(v) {
  var td = document.createElement("td");
  td.className = "mono";
  td.textContent = (v === null || v === undefined) ? "" : String(v);
  return td;
}

// makePlain 生成普通单元格。
function makePlain(v) {
  var td = document.createElement("td");
  td.textContent = (v === null || v === undefined) ? "" : String(v);
  return td;
}

// fmtTokensM 将 token 数换算为 M。
function fmtTokensM(v) {
  var n = Number(v || 0) / TOKENS_PER_M;
  return n.toLocaleString("zh-CN", { maximumFractionDigits: 1 }) + "M";
}

// setBadge 更新数据来源角标。
function setBadge(text) {
  var b = document.getElementById("data-badge");
  if (b) { b.textContent = text; }
}

// clearTables 清空可疑用户明细表。
function clearTables() {
  var body = document.getElementById("sus-body");
  if (body) { body.innerHTML = ""; }
}

// renderUser 渲染「用户变更」指标与可疑用户明细。
function renderUser(data) {
  document.getElementById("kpi-total").textContent = fmtNum(data.total_users);
  document.getElementById("kpi-new").textContent = fmtNum(data.new_users);
  document.getElementById("kpi-paying").textContent = fmtNum(data.paying_users);
  var list = data.suspicious || [];
  var total = (typeof data.suspicious_total === "number")
    ? data.suspicious_total
    : list.length;
  document.getElementById("sus-count").textContent = total + " 人";
  var body = document.getElementById("sus-body");
  if (!body) { return; }
  body.innerHTML = "";
  for (var i = 0; i < list.length; i++) {
    var u = list[i];
    var tr = document.createElement("tr");
    tr.appendChild(makeCell(u.user_id));
    tr.appendChild(makeCell(u.account));
    tr.appendChild(makeCell(fmtDate(u.created_at)));
    body.appendChild(tr);
  }
}

// renderUserError 渲染「用户变更」加载失败状态。
function renderUserError() {
  document.getElementById("kpi-total").textContent = "--";
  document.getElementById("kpi-new").textContent = "--";
  document.getElementById("kpi-paying").textContent = "--";
  document.getElementById("sus-count").textContent = "-- 人";
  clearTables();
}

// renderAmount 渲染「金额变更」五个指标。
function renderAmount(data) {
  document.getElementById("amt-day-billing").textContent = fmtMoney(data.day_billing);
  document.getElementById("amt-day-recharge").textContent = fmtMoney(data.day_recharge);
  document.getElementById("amt-month-billing").textContent = fmtMoney(data.month_billing);
  document.getElementById("amt-month-recharge").textContent = fmtMoney(data.month_recharge);
  document.getElementById("amt-balance-total").textContent = fmtMoney(data.user_balance_total);
}

// renderAmountError 渲染「金额变更」加载失败状态。
function renderAmountError() {
  document.getElementById("amt-day-billing").textContent = "--";
  document.getElementById("amt-day-recharge").textContent = "--";
  document.getElementById("amt-month-billing").textContent = "--";
  document.getElementById("amt-month-recharge").textContent = "--";
  document.getElementById("amt-balance-total").textContent = "--";
}

// renderTop 渲染「当天消费Top」的模型与用户两张表。
function renderTop(data) {
  var mb = document.getElementById("top-models-body");
  var ub = document.getElementById("top-users-body");
  if (!mb || !ub) { return; }
  mb.innerHTML = "";
  ub.innerHTML = "";
  var models = (data && data.models) ? data.models : [];
  for (var i = 0; i < models.length; i++) {
    var m = models[i];
    var tr = document.createElement("tr");
    tr.appendChild(makePlain(m.model));
    tr.appendChild(makePlain(fmtTokensM(m.tokens)));
    tr.appendChild(makePlain(fmtMoney(m.actual_cost)));
    mb.appendChild(tr);
  }
  var users = (data && data.users) ? data.users : [];
  for (var j = 0; j < users.length; j++) {
    var u = users[j];
    var tr2 = document.createElement("tr");
    tr2.appendChild(makePlain(u.user_id));
    tr2.appendChild(makePlain(u.email));
    tr2.appendChild(makePlain(fmtTokensM(u.tokens)));
    tr2.appendChild(makePlain(fmtMoney(u.actual_cost)));
    ub.appendChild(tr2);
  }
}

// renderTopError 清空「当天消费Top」两张表。
function renderTopError() {
  var mb = document.getElementById("top-models-body");
  var ub = document.getElementById("top-users-body");
  if (mb) { mb.innerHTML = ""; }
  if (ub) { ub.innerHTML = ""; }
}
