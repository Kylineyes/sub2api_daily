// 加载层：依次请求各看板接口，渲染并维护加载状态。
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

// loadAll 顺序加载各看板（用户、金额、消费Top、额度趋势、金额趋势、用户趋势）。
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

  var steps = [
    { url: "/api/dashboard/user-changes", onData: renderUser, onErr: renderUserError, sample: SAMPLE },
    { url: "/api/dashboard/amount-changes", onData: renderAmount, onErr: renderAmountError, sample: AMOUNT_SAMPLE },
    { url: "/api/dashboard/consumption-top", onData: renderTop, onErr: renderTopError, sample: SAMPLE_TOP },
    { url: "/api/dashboard/model-trends", onData: renderTrends, onErr: renderTrendsError, sample: SAMPLE_TRENDS },
    {
      url: "/api/dashboard/amount-trends",
      onData: renderAmountTrends, onErr: renderAmountTrendsError, sample: AMOUNT_TRENDS_SAMPLE
    },
    { url: "/api/dashboard/user-trends", onData: renderUserTrends, onErr: renderUserTrendsError, sample: SAMPLE }
  ];
  var results = [];
  var chain = Promise.resolve();
  steps.forEach(function (st) {
    chain = chain.then(function () {
      return fetchBoard(st.url + q, isFile, seq, signal, st.onData, st.onErr, st.sample)
        .then(function (r) { results.push(r.real); });
    });
  });
  chain.then(function () {
    if (seq !== loadSeq) { return; }
    var realCount = 0;
    for (var i = 0; i < results.length; i++) {
      if (results[i]) { realCount++; }
    }
    if (realCount === steps.length) {
      setBadge("真实数据");
    } else if (realCount === 0) {
      setBadge(isFile ? "示例数据" : "无法连接");
    } else {
      setBadge("部分数据");
    }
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
  var btnRebuild = document.getElementById("btn-rebuild");
  if (btnRebuild) {
    btnRebuild.addEventListener("click", function () {
      triggerRebuild(dp ? dp.value : todayLocal());
    });
  }
});

// triggerRebuild 触发后台重刷所选日期数据（会请求 sub2api），完成后重新读库渲染。
function triggerRebuild(date) {
  setBadge("重刷中…");
  fetch("/api/dashboard/rebuild?date=" + encodeURIComponent(date), { method: "POST" })
    .then(function () { pollRebuild(date); })
    .catch(function () { setBadge("重刷失败"); });
}

// pollRebuild 轮询重刷状态，结束后重新加载页面数据。
function pollRebuild(date) {
  var timer = setInterval(function () {
    fetch("/api/dashboard/rebuild-status?date=" + encodeURIComponent(date))
      .then(function (r) { return r.json(); })
      .then(function (j) {
        var st = (j && j.data && j.data.state) || "";
        if (st === "done" || st === "error" || st === "idle") {
          clearInterval(timer);
          loadAll(date);
        }
      })
      .catch(function () { clearInterval(timer); });
  }, 2000);
}
