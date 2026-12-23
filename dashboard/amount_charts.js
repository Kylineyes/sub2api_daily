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
        borderWidth: 2,
        pointRadius: values.length <= 2 ? CHART_POINT_RADIUS : 0,
        tension: 0.25,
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
          ticks: { maxRotation: 0, autoSkip: true, maxTicksLimit: 10, font: { size: CHART_Y_TICK_FONT } }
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
  var cutoff = (data && typeof data.cutoff === "number") ? data.cutoff : HOURS_PER_DAY - 1;
  var day = (data && data.day_billing) ? data.day_billing.slice(0, cutoff + 1) : [];
  drawAmountLine("chart-day-billing", HOUR_LABELS.slice(0, cutoff + 1), day, "#b45309", "计费金额");
  var mb = toMoneySeries((data && data.month_billing) ? data.month_billing : []);
  drawAmountLine("chart-month-billing", mb.labels, mb.values, "#4f46e5", "累计计费");
  var bal = toMoneySeries((data && data.month_balance) ? data.month_balance : []);
  drawAmountLine("chart-month-balance", bal.labels, bal.values, "#128a4f", "残留总金额");
}

// renderAmountTrendsError 清空金额趋势图。
function renderAmountTrendsError() {
  destroyAmountTrendCharts();
}
