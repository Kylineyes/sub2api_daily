// ===== 用户变更面板：当月趋势折线 =====
var userTrendCharts = [];

// destroyUserTrendCharts 销毁当月趋势图实例，避免重复渲染。
function destroyUserTrendCharts() {
  for (var i = 0; i < userTrendCharts.length; i++) {
    try { userTrendCharts[i].destroy(); } catch (e) {}
  }
  userTrendCharts = [];
}

// drawUserTrendChart 绘制单条当月折线（points 为 [{date,value}]，横轴取 MM-DD）。
function drawUserTrendChart(canvasId, points, color, label) {
  var canvas = document.getElementById(canvasId);
  if (!canvas || typeof Chart === "undefined") { return; }
  var labels = [];
  var values = [];
  for (var i = 0; i < points.length; i++) {
    labels.push(String(points[i].date).slice(5));
    values.push(Number(points[i].value || 0));
  }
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
              return label + "：" + Number(ctx.parsed.y).toLocaleString("zh-CN");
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
            maxTicksLimit: CHART_MAX_TICKS_LONG,
            font: { size: CHART_Y_TICK_FONT }
          }
        },
        y: { beginAtZero: true, ticks: { font: { size: CHART_Y_TICK_FONT } } }
      }
    }
  });
  userTrendCharts.push(chart);
}

// renderUserTrends 渲染「用户变更」面板的当月趋势（总用户累计、每日消费用户）。
function renderUserTrends(data) {
  destroyUserTrendCharts();
  var tu = (data && data.total_users_series) ? data.total_users_series : [];
  var pu = (data && data.paying_users_series) ? data.paying_users_series : [];
  var db = (data && data.daily_billing) ? data.daily_billing : [];
  drawUserTrendChart("chart-month-users", tu, CHART_COLOR_INDIGO, "总用户数");
  drawUserTrendDual("chart-daily-paying", pu, db);
}

// renderUserTrendsError 清空当月趋势图。
function renderUserTrendsError() {
  destroyUserTrendCharts();
}

// makeUserDataset 构造单条趋势数据集的统一样式（颜色、线宽、稀疏点规则）。
function makeUserDataset(label, data, color, yAxisID) {
  return {
    label: label,
    data: data,
    borderColor: color,
    backgroundColor: color,
    borderWidth: CHART_BORDER_WIDTH,
    pointRadius: data.length <= CHART_SPARSE_POINT_THRESHOLD ? CHART_POINT_RADIUS : 0,
    tension: CHART_LINE_TENSION,
    fill: false,
    yAxisID: yAxisID
  };
}

// drawUserTrendDual 绘制“每日消费用户数（左轴）+ 每日消费金额（右轴副轴）”双轴折线。
function drawUserTrendDual(canvasId, payingPoints, billingPoints) {
  var canvas = document.getElementById(canvasId);
  if (!canvas || typeof Chart === "undefined") { return; }
  var labels = [], pay = [];
  for (var i = 0; i < payingPoints.length; i++) {
    labels.push(String(payingPoints[i].date).slice(5));
    pay.push(Number(payingPoints[i].value || 0));
  }
  var billMap = {};
  for (var j = 0; j < billingPoints.length; j++) {
    billMap[String(billingPoints[j].date).slice(5)] = Number(billingPoints[j].value || 0);
  }
  var bill = [];
  for (var k = 0; k < labels.length; k++) {
    bill.push(billMap[labels[k]] || 0);
  }
  var chart = new Chart(canvas.getContext("2d"), {
    type: "line",
    data: {
      labels: labels,
      datasets: [
        makeUserDataset("消费用户数", pay, CHART_COLOR_GREEN, "y"),
        makeUserDataset("消费金额", bill, CHART_COLOR_ORANGE, "y1")
      ]
    },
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
              if (ctx.dataset.yAxisID === "y1") {
                return ctx.dataset.label + "：¥" +
                  Number(ctx.parsed.y).toLocaleString("zh-CN", {
                    minimumFractionDigits: 2, maximumFractionDigits: 2
                  });
              }
              return ctx.dataset.label + "：" + Number(ctx.parsed.y).toLocaleString("zh-CN");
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
          position: "left", beginAtZero: true,
          ticks: { font: { size: CHART_Y_TICK_FONT } },
          title: { display: true, text: "用户数", font: { size: CHART_Y_TICK_FONT } }
        },
        y1: {
          position: "right", beginAtZero: true,
          grid: { drawOnChartArea: false },
          ticks: {
            font: { size: CHART_Y_TICK_FONT },
            callback: function (v) { return "¥" + Number(v).toLocaleString("zh-CN"); }
          },
          title: { display: true, text: "金额", font: { size: CHART_Y_TICK_FONT } }
        }
      }
    }
  });
  userTrendCharts.push(chart);
}
