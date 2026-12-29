# 数据看板设计说明

> 看板样式统一由 `dashboard/theme.css` 的 `:root` 令牌驱动，页面不得写死颜色、间距、字号。接口字段定义见 `docs/SUB2API_API.md`。

## 1. 页面结构

- 顶部：整体标题「站点每日总结日报」，右侧日期选择器与「导出 PNG」按钮。
- 四个面板自上而下排列：用户变更、金额变更、当天消费Top、当天额度请求趋势。
- 日期可点选，切换即重新取数；加载中角标显示「加载中…」，完成后恢复「真实数据」，接口异常回退示例数据并显示「示例数据」。
- 「导出 PNG」用 html2canvas 将整页导出为图片；导出宽度由脚本常量 `EXPORT_WIDTH`（默认 1400px）固定，不随浏览器窗口变化。

## 2. 用户变更

布局：左侧三个指标并列（`.usercols` 左栏），右侧「当天可疑用户明细」单列表格（右栏）。指标均排除黑名单用户：

| 指标 | 口径 |
| --- | --- |
| 当天总用户数 | `created_at` 不晚于所选日期的用户数 |
| 当天新增用户数 | `created_at` 为所选日期的用户数 |
| 当天消费用户数 | 所选日期用量按用户汇总 `actual_cost ≥ 1` 的去重用户数（悬停问号显示该口径） |

当天可疑用户明细（对全站用户筛选，不随所选日期变化）：

- 判定条件（需全部满足）：状态启用；非管理员；`total_recharged == 0` 且无有效充值订单或正向入账；`last_active_at` 为空或与 `created_at` 同日；邮箱后缀不在 `config.yaml` 的 `email_suffix_whitelist` 内；不在黑名单。
- 展示：单列单表，三列「用户 ID、账号、注册时间」，按 `created_at` 倒序，最多 10 条，右上角显示命中总人数。

下方两张近 30 天折线（窗口为所选日期（含）向前 30 天）：

- 近30天总用户数（累计）：窗口内每日「`created_at` 截至当日」的累计注册用户数。
- 近30天每日消费用户数：窗口内每日「当日 `actual_cost ≥ 1` 的去重用户数」，剔除黑名单；图中另叠加**副轴（右轴）每日计费金额**。

## 3. 金额变更

五个指标，均排除黑名单用户：

| 指标 | 口径 |
| --- | --- |
| 当天计费金额 | 所选日期 `actual_cost` 合计 |
| 当天充值金额 | 所选日期余额兑换码（`type=balance&status=used`，`used_at` 为当天）`value` 合计；支付履约生成的兑换码同计 |
| 当月计费总金额 | 当月 1 日至所选日期 `actual_cost` 合计 |
| 当月充值总金额 | 当月 1 日至所选日期余额兑换码 `value` 合计 |
| 用户残留总金额 | 全站（排除黑名单）用户 `balance` 合计 |

剔除方式：计费按「全站合计 − 黑名单用户用量」计算；充值与残留金额按用户过滤。

下方四张折线（2×2 两行布局）：

- 第一行左 · 当天计费 / 充值金额：所选日期逐 10 分钟累计计费与充值金额（两条线）。
- 第一行右 · 近三十天每日计费 / 充值金额：近 30 天每日「当日」计费与充值金额（逐日值、非累计，两条线，剔除黑名单；窗口以所选日期为终点）。
- 第二行左 · 当月计费 / 充值总金额：同一张折线图（两条线：当月累计计费、当月累计充值），按日累计。
- 第二行右 · 近三十天用户残留总金额：以当前余额为基准、按每日「入账 − 计费」净变动回推近 30 天每日残留余额；入账含充值、管理员调整（admin_balance）、赠送/补偿、退款入账等余额类流水。无历史余额快照接口，故为近似值（忽略冻结等），且仅当所选日期为今天时可展示。

## 4. 当天消费Top

左右两表（`.topcols`），均按所选日期 `actual_cost` 倒序取前 3，排除黑名单：

- 左表（模型 Top3）：模型名、token消耗量(M)、计费金额。
- 右表（用户 Top3）：用户 ID、用户邮箱、token消耗量(M)、计费金额。

## 5. 当天额度请求趋势

- 2 指标（token消耗量(M)、实际计费金额）× 3 模型（当日实际计费金额 top3，不剔除黑名单，与「当天消费Top·模型Top3」同口径）= 6 张折线图，每行 3 张。
- 曲线为当日累计（0:00 起、逐小时）。
- 时间截止：所选日期为今天仅画到当前小时；过去日期画满 24 小时；未来日期显示空状态。
- 图表用本地 `vendor/chart.umd.min.js`（Chart.js），无动画，悬停显示时间点数值。

## 6. 数据来源与接口

看板服务 `cmd/dashboard`，监听地址由 `config.yaml` 的 `host`/`port` 决定（默认 `127.0.0.1:8088`，`--addr` 可临时覆盖）；出站请求走 `proxy`：

- `GET /api/dashboard/user-changes?date=YYYY-MM-DD`
- `GET /api/dashboard/user-trends?date=YYYY-MM-DD`（用户变更面板当月趋势）
- `GET /api/dashboard/amount-changes?date=YYYY-MM-DD`
- `GET /api/dashboard/amount-trends?date=YYYY-MM-DD`（金额变更面板趋势）
- `GET /api/dashboard/consumption-top?date=YYYY-MM-DD`
- `GET /api/dashboard/model-trends?date=YYYY-MM-DD`
- `GET /api/health`；`/` 提供看板静态页

均返回 `{code,message,data}`。数据源为管理端 `/admin/users`、`/admin/usage`、`/admin/usage/stats`、`/admin/redeem-codes` 等，字段定义见 `docs/SUB2API_API.md`。前提：`config.yaml` 的 `account` 为管理员登录邮箱。

访问认证：`config.yaml` 的 `http_auth_password` 非空即对页面与全部接口启用 HTTP Basic 认证（用户名 `http_auth_username`，默认 `admin`）；留空则不启用。

## 7. 设计令牌（theme.css 的 :root）

| 类别 | 令牌 |
| --- | --- |
| 背景/卡片 | `--c-bg` #f4f6f9、`--c-surface` #ffffff、`--c-surface-2` #f8fafc |
| 边框 | `--c-border` #e6e8ec、`--c-border-strong` #d5dae2 |
| 文本 | `--c-text` #1f2430、`--c-text-2` #5b6472、`--c-text-3` #8a94a6 |
| 品牌/语义 | `--c-accent` #4f46e5；success #128a4f、warning #b45309、danger #d92d20、info #2563eb |
| 圆角 | `--r-lg` 14 / `--r-md` 10 / `--r-sm` 8 / `--r-pill` 999 px |
| 间距 | `--s-1` ~ `--s-7` = 4 / 8 / 12 / 16 / 24 / 32 / 40 px |
| 字号 | `--fs-xs` 12 / `--fs-sm` 13 / `--fs-md` 14 / `--fs-lg` 16 / `--fs-xl` 20 / `--fs-2xl` 28 / `--fs-3xl` 34 px |
| 字体 | `--font-sans` Inter + 苹方/微软雅黑；`--font-mono` JetBrains Mono |
| 阴影 | `--shadow-1`、`--shadow-2` |

数字统一 `font-variant-numeric: tabular-nums`；表格表头与正文统一 `--font-sans` + `--fs-sm`（字重 600 / 400）。

核心组件：`.panel`、`.panel-title`、`.panel-count`、`.metric-grid`、`.metric`、`.usercols`、`.topcols`、`.chart-grid`、`.tbl`、`.badge`、`.help`、`.date-field`、`.btn`。

## 8. 文件清单

| 文件 | 说明 |
| --- | --- |
| `theme.css` | 统一令牌与基础组件 |
| `user-changes-today.html` | 页面结构（四个面板） |
| `constants.js` / `samples.js` | 前端常量、示例数据 |
| `render.js` | 指标与表格渲染 |
| `charts.js` | 趋势折线图 |
| `export.js` | 整页导出 PNG |
| `app.js` | 加载、日期切换与请求编排 |
| `vendor/chart.umd.min.js`、`vendor/html2canvas.min.js` | 本地图表与导出库 |
## 9. 指标沉淀与快照读取（SQLite）

看板改为“快照/复盘”模式：接口读 SQLite，不再实时请求 sub2api；采集与重刷才请求 sub2api。

- 采集：每小时 :05 与 :35 各采一次（按 10 分钟粒度入库并刷新当天日级）；00:05 采“前一天整天”；每小时 :15 清理超过保留天数（默认 365）的数据。
- 表：`hourly_metrics`、`model_hourly`、`daily_metrics`、`model_daily`、`user_daily`（黑名单在入库时剔除；`user_daily` 存全量用户快照）。
- 读库映射：用户变更/金额变更/消费Top/额度趋势/用户趋势/金额趋势 均由上述表组装；缺失天按 0 计；单日缺测显示 0。
- 「数据重刷」：后台重算所选日期整天并写库，前端随后读库重绘；CLI：`dashboard poll --day` 或 `--from/--to`。
