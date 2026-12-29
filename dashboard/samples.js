// 看板示例数据：仅在 file:// 直接打开或接口不可用时回退展示。
var SAMPLE = {
  date: "2026-12-18",
  total_users: 12486, new_users: 86, paying_users: 47, suspicious_total: 10,
  suspicious: [
    { user_id: 10248, account: "x8k2m@tempmail.com", created_at: "2026-12-18T22:41:12+08:00" },
    { user_id: 10245, account: "qz7p1@mailinator.com", created_at: "2026-12-18T21:07:55+08:00" },
    { user_id: 10239, account: "testuser88@yopmail.com", created_at: "2026-12-18T19:52:30+08:00" },
    { user_id: 10233, account: "a91kf@guerrillamail.com", created_at: "2026-12-18T18:20:11+08:00" },
    { user_id: 10228, account: "spam01@10minutemail.com", created_at: "2026-12-18T16:44:09+08:00" },
    { user_id: 10221, account: "user_9x2@throwaway.email", created_at: "2026-12-18T15:13:41+08:00" },
    { user_id: 10215, account: "trial@test-mail.cn", created_at: "2026-12-18T13:58:02+08:00" },
    { user_id: 10208, account: "mike2026@example.org", created_at: "2026-12-18T12:31:27+08:00" },
    { user_id: 10199, account: "zz_88@dispostable.com", created_at: "2026-12-18T10:12:53+08:00" },
    { user_id: 10190, account: "hello@fakeinbox.com", created_at: "2026-12-18T09:03:18+08:00" }
  ]
};

var AMOUNT_SAMPLE = {
  date: "2026-12-18",
  day_billing: 1234.56,
  day_recharge: 500.0,
  month_billing: 23456.78,
  month_recharge: 8000.0,
  user_balance_total: 15678.9
};

var SAMPLE_TOP = {
  date: "2026-12-18",
  models: [
    { model: "gpt-6.3-astra", tokens: 3669288425, actual_cost: 120.5 },
    { model: "deepseek-v4.1-flash", tokens: 788303725, actual_cost: 50.2 },
    { model: "gpt-6.1-sol", tokens: 258129257, actual_cost: 30.1 }
  ],
  users: [
    { user_id: 164, email: "lunarmaxim@qq.com", actual_cost: 48.02, tokens: 512000000 },
    { user_id: 2, email: "1029914166@qq.com", actual_cost: 20.5, tokens: 210000000 },
    { user_id: 151, email: "silly4867@foxmail.com", actual_cost: 10.0, tokens: 98000000 }
  ]
};

var SAMPLE_TRENDS = (function () {
  function build(baseReq, baseTok, baseCost) {
    var req = [], tok = [], cost = [];
    var r = 0, t = 0, c = 0;
    for (var s = 0; s < SLOTS_PER_DAY; s++) {
      var hh = Math.floor(s / 6);
      var f = hh < 6 ? 0 : (hh < 20 ? (hh - 5) : 15);
      r += baseReq * f;
      t += baseTok * f;
      c += baseCost * f;
      req.push(r);
      tok.push(t);
      cost.push(c);
    }
    return { requests: req, tokens: tok, actual_cost: cost };
  }
  var s1 = build(3, 1400, 0.6); s1.model = "claude-sonnet-4";
  var s2 = build(2, 1100, 0.5); s2.model = "gpt-4o";
  var s3 = build(1, 900, 0.4); s3.model = "gpt-5";
  return {
    date: "2026-12-18",
    models: ["claude-sonnet-4", "gpt-4o", "gpt-5"],
    series: [s1, s2, s3]
  };
})();
// 用户变更近30天趋势示例：总用户累计与每日消费用户。
(function () {
  var tu = [], pu = [], db = [];
  var end = new Date(2026, 11, 18);
  for (var i = 29; i >= 0; i--) {
    var dt = new Date(end.getTime());
    dt.setDate(end.getDate() - i);
    var ds = dt.getFullYear() + "-" + ("0" + (dt.getMonth() + 1)).slice(-2) + "-" + ("0" + dt.getDate()).slice(-2);
    var idx = 30 - i;
    tu.push({ date: ds, value: 12200 + idx * 10 });
    pu.push({ date: ds, value: 18 + (idx % 7) * 3 });
    db.push({ date: ds, value: 200 + (idx % 9) * 40 });
  }
  SAMPLE.total_users_series = tu;
  SAMPLE.paying_users_series = pu;
  SAMPLE.daily_billing = db;
})();
// 金额变更趋势示例：当天逐小时累计计费、当月累计计费、当月残留余额。
var AMOUNT_TRENDS_SAMPLE = (function () {
  var day = [], rday = [], acc = 0, racc = 0;
  for (var s = 0; s < SLOTS_PER_DAY; s++) {
    var hh = Math.floor(s / 6);
    acc += (hh < 6 ? 0 : (8 + (hh % 5)) / 6);
    day.push(Math.round(acc * 100) / 100);
    racc += (hh < 6 ? 0 : (5 + (hh % 4)) / 6);
    rday.push(Math.round(racc * 100) / 100);
  }
  var mb = [], mr = [], bal = [], cum = 0, rc = 0, b = 20000;
  for (var d = 1; d <= 18; d++) {
    var ds = "2026-12-" + ("0" + d).slice(-2);
    cum += 300 + d * 20;
    mb.push({ date: ds, value: Math.round(cum * 100) / 100 });
    rc += 400 + d * 30;
    mr.push({ date: ds, value: Math.round(rc * 100) / 100 });
    b += 100 - (300 + d * 20);
    bal.push({ date: ds, value: Math.round(b * 100) / 100 });
  }
  // 近30天每日计费/充值示例（逐日当日值）。
  var db30 = [], dr30 = [];
  var end = new Date(2026, 11, 18);
  for (var i = 29; i >= 0; i--) {
    var dt = new Date(end.getTime());
    dt.setDate(end.getDate() - i);
    var dstr = dt.getFullYear() + "-" + ("0" + (dt.getMonth() + 1)).slice(-2) + "-" +
      ("0" + dt.getDate()).slice(-2);
    db30.push({ date: dstr, value: Math.round((260 + (i % 7) * 35) * 100) / 100 });
    dr30.push({ date: dstr, value: Math.round((360 + (i % 5) * 55) * 100) / 100 });
  }
  return {
    date: "2026-12-18",
    cutoff: SLOTS_PER_DAY - 1,
    day_billing: day,
    day_recharge: rday,
    daily_billing_30: db30,
    daily_recharge_30: dr30,
    month_billing: mb,
    month_recharge: mr,
    balance_30d: bal
  };
})();
