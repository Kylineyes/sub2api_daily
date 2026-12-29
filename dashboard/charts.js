// 趋势图渲染：使用本地 Chart.js 绘制逐小时累计曲线。
// 图表固定 3 列（模型），指标由 METRICS 定义；token 以 M 为单位。

var chartInstances = [];

// METRICS 定义趋势图的指标行：字段名、标题、颜色与换算规则。
var METRICS = [
  {
    key: "tokens",
    label: "token消耗量(M)",
    color: CHART_COLOR_GREEN,
    divisor: TOKENS_PER_M,
    unit: "M"
  },
  {
    key: "actual_cost",
    label: "实际计费金额",
    color: CHART_COLOR_ORANGE
  }
];

// HOUR_LABELS 生成 00:00 至 23:00 的小时标签。
var HOUR_LABELS = (function () {
  var arr = [];
  for (var h = 0; h < HOURS_PER_DAY; h++) {
    arr.push((h < 10 ? "0" + h : "" + h) + ":00");
  }
  return arr;
})();

// SLOT_LABELS 生成 00:00、00:10 … 23:50 的 10 分钟槽标签（144 个）。
var SLOT_LABELS = (function () {
  var arr = [];
  for (var s = 0; s < SLOTS_PER_DAY; s++) {
    var h = Math.floor(s / 6);
    var m = (s % 6) * SLOT_MINUTES;
    arr.push((h < 10 ? "0" + h : "" + h) + ":" + (m < 10 ? "0" + m : "" + m));
  }
  return arr;
})();

// destroyCharts 销毁已有图表实例，避免重复渲染。
function destroyCharts() {
  for (var i = 0; i < chartInstances.length; i++) {
    try { chartInstances[i].destroy(); } catch (e) {}
  }
  chartInstances = [];
}

// formatMetricValue 按指标格式化 tooltip 中的数值。
function formatMetricValue(metric, v) {
  var n = Number(v || 0);
  if (metric.key === "tokens") {
    return n.toLocaleString("zh-CN", { maximumFractionDigits: 1 }) + "M";
  }
  if (metric.key === "actual_cost") {
    return "¥" + n.toLocaleString("zh-CN", {
      minimumFractionDigits: 2,
      maximumFractionDigits: 2
    });
  }
  return n.toLocaleString("zh-CN");
}

// renderTrends 渲染「当天额度请求趋势」的 2x3 张累计折线图。
function renderTrends(data) {
  var grid = document.getElementById("chart-grid");
  if (!grid) { return; }
  destroyCharts();
  grid.innerHTML = "";
  var series = (data && data.series) ? data.series : [];
  var cutoff = (data && typeof data.cutoff === "number")
    ? data.cutoff
    : SLOTS_PER_DAY - 1;
  var hasChart = (typeof Chart !== "undefined");
  if (cutoff < 0 || series.length === 0) {
    var empty = document.createElement("div");
    empty.className = "chart-empty";
    empty.textContent = "所选日期暂无数据";
    grid.appendChild(empty);
    return;
  }
  var labels = SLOT_LABELS.slice(0, cutoff + 1);
  for (let m = 0; m < METRICS.length; m++) {
    for (let i = 0; i < CHART_MODEL_COLUMNS; i++) {
      var card = document.createElement("div");
      card.className = "chart-card";
      var title = document.createElement("div");
      title.className = "chart-title";
      var modelName = series[i] ? series[i].model : "无数据";
      title.textContent = modelName + " · " + METRICS[m].label;
      card.appendChild(title);
      var box = document.createElement("div");
      box.className = "chart-box";
      var canvas = document.createElement("canvas");
      box.appendChild(canvas);
      card.appendChild(box);
      grid.appendChild(card);
      if (!series[i] || !hasChart) { continue; }
      var raw = (series[i][METRICS[m].key] || []).slice(0, cutoff + 1);
      var values = raw;
      if (METRICS[m].divisor) {
        values = raw.map(function (v) { return v / METRICS[m].divisor; });
      }
      var yTicks = { font: { size: CHART_Y_TICK_FONT } };
      if (METRICS[m].unit) {
        yTicks.callback = function (v) { return v + METRICS[m].unit; };
      }
      var pointRadius = values.length <= CHART_SPARSE_POINT_THRESHOLD ? CHART_POINT_RADIUS : 0;
      var ctx = canvas.getContext("2d");
      var chart = new Chart(ctx, {
        type: "line",
        data: {
          labels: labels,
          datasets: [{
            data: values,
            borderColor: METRICS[m].color,
            backgroundColor: METRICS[m].color,
            borderWidth: CHART_BORDER_WIDTH,
            pointRadius: pointRadius,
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
                title: function (items) {
                  return items.length ? items[0].label : "";
                },
                label: function (ctx) {
                  var name = METRICS[m].label.replace("(M)", "");
                  return name + "：" + formatMetricValue(METRICS[m], ctx.parsed.y);
                }
              }
            }
          },
          scales: {
            x: {
              grid: { display: false },
              ticks: {
                maxRotation: 0,
                autoSkip: true,
                maxTicksLimit: CHART_MAX_TICKS_SHORT,
                font: { size: CHART_Y_TICK_FONT }
              }
            },
            y: { beginAtZero: true, ticks: yTicks }
          }
        }
      });
      chartInstances.push(chart);
    }
  }
}

// renderTrendsError 清空趋势图区域。
function renderTrendsError() {
  var grid = document.getElementById("chart-grid");
  if (grid) { grid.innerHTML = ""; }
  destroyCharts();
}
