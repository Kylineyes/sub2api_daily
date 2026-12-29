// ===== 金额变更面板：当天计费、当月累计计费、当月残留余额 =====
var amountTrendCharts = [];

// destroyAmountTrendCharts 销毁金额趋势图实例。
function destroyAmountTrendCharts() {
  for (var i = 0; i < amountTrendCharts.length; i++) {
    try { amountTrendCharts[i].destroy(); } catch (e) {}
  }
  amountTrendCharts = [];
}

// drawAmountLine 绘制金额折线（tooltip 以 ¥ 展示）。
function drawAmountLine(canvasId, labels, values, color, label) {
  var canvas = document.getElementById(canvasId);
  if (!canvas || typeof Chart === "undefined") { return; }
  var chart = new Chart(canvas.getContext("2d"), {
    type: "line",
    data: {
      labels: labels,
      datasets: [{
        data: values,
        borderColor: color,
        backgroundColor: color,
        borderWidth: CHART_BORDER_WIDTH,
        pointRadius: values.length <= CHART_SPARSE_POINT_THRESHOLD ? CHART_POINT_RADIUS : 0,
        tension: CHART_LINE_TENSION,
        fill: false
      }]
    },
    options: {
      responsive: true,
      maintainAspectRatio: false,
      animation: false,
      interaction: { mode: "index", intersect: false },
      plugins: {
        legend: { display: false },
        tooltip: {
          mode: "index",
          intersect: false,
          displayColors: false,
          callbacks: {
            title: function (items) { return items.length ? items[0].label : ""; },
            label: function (ctx) {
              return label + "：¥" + Number(ctx.parsed.y).toLocaleString("zh-CN", {
                minimumFractionDigits: 2, maximumFractionDigits: 2
              });
            }
          }
        }
      },
      scales: {
        x: {
          grid: { display: false },
          ticks: {
            maxRotation: 0, autoSkip: true,
            maxTicksLimit: CHART_MAX_TICKS_LONG,
            font: { size: CHART_Y_TICK_FONT }
          }
        },
        y: {
          beginAtZero: false,
          ticks: {
            font: { size: CHART_Y_TICK_FONT },
            callback: function (v) { return "¥" + Number(v).toLocaleString("zh-CN"); }
          }
        }
      }
    }
  });
  amountTrendCharts.push(chart);
}

// moneyLabels/Values 从 [{date,value}] 提取横轴（MM-DD）与数值。
function toMoneySeries(points) {
  var labels = [], values = [];
  for (var i = 0; i < points.length; i++) {
    labels.push(String(points[i].date).slice(5));
    values.push(Number(points[i].value || 0));
  }
  return { labels: labels, values: values };
}

// renderAmountTrends 渲染金额变更面板的三张折线图。
function renderAmountTrends(data) {
  destroyAmountTrendCharts();
  var cutoff = (data && typeof data.cutoff === "number") ? data.cutoff : SLOTS_PER_DAY - 1;
  var dayBill = (data && data.day_billing) ? data.day_billing.slice(0, cutoff + 1) : [];
  var dayRech = (data && data.day_recharge) ? data.day_recharge.slice(0, cutoff + 1) : [];
  drawAmountLine2("chart-day-billing", SLOT_LABELS.slice(0, cutoff + 1), [
    { label: "当天计费金额", color: CHART_COLOR_ORANGE, values: dayBill },
    { label: "当天充值金额", color: CHART_COLOR_GREEN, values: dayRech }
  ]);
  var db30 = toMoneySeries((data && data.daily_billing_30) ? data.daily_billing_30 : []);
  var dr30 = toMoneySeries((data && data.daily_recharge_30) ? data.daily_recharge_30 : []);
  drawAmountLine2("chart-30d-billing", db30.labels, [
    { label: "每日计费金额", color: CHART_COLOR_ORANGE, values: db30.values },
    { label: "每日充值金额", color: CHART_COLOR_GREEN, values: dr30.values }
  ]);
  var mb = toMoneySeries((data && data.month_billing) ? data.month_billing : []);
  var mr = toMoneySeries((data && data.month_recharge) ? data.month_recharge : []);
  drawAmountLine2("chart-month-billing", mb.labels, [
    { label: "当月计费总金额", color: CHART_COLOR_INDIGO, values: mb.values },
    { label: "当月充值总金额", color: CHART_COLOR_GREEN, values: mr.values }
  ]);
  var bal = toMoneySeries((data && data.balance_30d) ? data.balance_30d : []);
  drawAmountLine("chart-month-balance", bal.labels, bal.values, CHART_COLOR_GREEN, "残留总金额");
}

// renderAmountTrendsError 清空金额趋势图。
function renderAmountTrendsError() {
  destroyAmountTrendCharts();
}
// drawAmountLine2 绘制多条金额折线（如当月计费与当月充值），显示图例。
function drawAmountLine2(canvasId, labels, seriesList) {
  var canvas = document.getElementById(canvasId);
  if (!canvas || typeof Chart === "undefined") { return; }
  var datasets = [];
  for (var i = 0; i < seriesList.length; i++) {
    var s = seriesList[i];
    datasets.push({
      label: s.label,
      data: s.values,
      borderColor: s.color,
      backgroundColor: s.color,
      borderWidth: CHART_BORDER_WIDTH,
      pointRadius: s.values.length <= CHART_SPARSE_POINT_THRESHOLD ? CHART_POINT_RADIUS : 0,
      tension: CHART_LINE_TENSION,
      fill: false
    });
  }
  var chart = new Chart(canvas.getContext("2d"), {
    type: "line",
    data: { labels: labels, datasets: datasets },
    options: {
      responsive: true,
      maintainAspectRatio: false,
      animation: false,
      interaction: { mode: "index", intersect: false },
      plugins: {
        legend: {
          display: true, position: "top",
          labels: { boxWidth: CHART_LEGEND_BOX_WIDTH, font: { size: CHART_Y_TICK_FONT } }
        },
        tooltip: {
          mode: "index",
          intersect: false,
          displayColors: true,
          callbacks: {
            title: function (items) { return items.length ? items[0].label : ""; },
            label: function (ctx) {
              return ctx.dataset.label + "：¥" + Number(ctx.parsed.y).toLocaleString("zh-CN", {
                minimumFractionDigits: 2, maximumFractionDigits: 2
              });
            }
          }
        }
      },
      scales: {
        x: {
          grid: { display: false },
          ticks: {
            maxRotation: 0, autoSkip: true,
            maxTicksLimit: CHART_MAX_TICKS_LONG,
            font: { size: CHART_Y_TICK_FONT }
          }
        },
        y: {
          beginAtZero: false,
          ticks: {
            font: { size: CHART_Y_TICK_FONT },
            callback: function (v) { return "¥" + Number(v).toLocaleString("zh-CN"); }
          }
        }
      }
    }
  });
  amountTrendCharts.push(chart);
}
