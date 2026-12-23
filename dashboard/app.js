// 加载层：依次请求四个看板接口，渲染并维护加载状态。
var loadSeq = 0;
var loadAbort = null;

// todayLocal 返回本地时区的 YYYY-MM-DD。
function todayLocal() {
  var d = new Date();
  var m = ("0" + (d.getMonth() + 1)).slice(-2);
  var day = ("0" + d.getDate()).slice(-2);
  return d.getFullYear() + "-" + m + "-" + day;
}

// fetchBoard 请求单个看板接口：成功调用 onData，失败回退示例或错误态。
// seq 用于丢弃过期响应；signal 用于取消上一次未完成的请求。
function fetchBoard(url, isFile, seq, signal, onData, onError, sample) {
  return fetch(url, { signal: signal })
    .then(function (r) {
      if (!r.ok) { throw new Error("http " + r.status); }
      return r.json();
    })
    .then(function (j) {
      if (seq !== loadSeq) { return { real: false, stale: true }; }
      if (j && j.data) {
        onData(j.data);
        return { real: true };
      }
      throw new Error("nodata");
    })
    .catch(function () {
      if (seq !== loadSeq) { return { real: false, stale: true }; }
      if (isFile) { onData(sample); } else { onError(); }
      return { real: false };
    });
}

// loadAll 依次加载用户、金额、消费 Top、趋势四个看板。
function loadAll(date) {
  var isFile = window.location.protocol === "file:";
  var seq = ++loadSeq;
  if (loadAbort) {
    try { loadAbort.abort(); } catch (e) {}
  }
  loadAbort = new AbortController();
  var signal = loadAbort.signal;
  var q = "?date=" + encodeURIComponent(date);
  setBadge("加载中…");

  fetchBoard("/api/dashboard/user-changes" + q, isFile, seq, signal,
    renderUser, renderUserError, SAMPLE)
    .then(function (ru) {
      return fetchBoard("/api/dashboard/amount-changes" + q, isFile, seq, signal,
        renderAmount, renderAmountError, AMOUNT_SAMPLE)
        .then(function (ra) {
          return fetchBoard("/api/dashboard/consumption-top" + q, isFile, seq, signal,
            renderTop, renderTopError, SAMPLE_TOP)
            .then(function (rtop) {
              return fetchBoard("/api/dashboard/model-trends" + q, isFile, seq, signal,
                renderTrends, renderTrendsError, SAMPLE_TRENDS)
                .then(function (rt) {
                  return fetchBoard("/api/dashboard/user-trends" + q, isFile, seq, signal,
                    renderUserTrends, renderUserTrendsError, SAMPLE)
                    .then(function (rut) {
                      if (seq !== loadSeq) { return; }
                      var realCount = (ru.real ? 1 : 0) + (ra.real ? 1 : 0) +
                        (rtop.real ? 1 : 0) + (rt.real ? 1 : 0) + (rut.real ? 1 : 0);
                      if (realCount === 5) {
                        setBadge("真实数据");
                      } else if (realCount === 0) {
                        setBadge(isFile ? "示例数据" : "无法连接");
                      } else {
                        setBadge("部分数据");
                      }
                    });
                });
            });
        });
    });
}

document.addEventListener("DOMContentLoaded", function () {
  var dp = document.getElementById("date-picker");
  if (dp && !dp.value) { dp.value = todayLocal(); }
  loadAll(dp ? dp.value : SAMPLE.date);
  if (dp) {
    dp.addEventListener("change", function () {
      if (dp.value) { loadAll(dp.value); }
    });
  }
  var btn = document.getElementById("btn-export");
  if (btn) {
    btn.addEventListener("click", function () {
      exportPng(dp ? dp.value : "");
    });
  }
});
