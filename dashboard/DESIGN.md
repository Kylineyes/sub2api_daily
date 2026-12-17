# 数据看板设计说明（Dashboard Design）

> 本文件定义看板的统一结构与样式规范。所有看板复用 `theme.css` 的设计令牌（tokens），不得在页面内写死颜色、间距、字号。

## 1. 布局结构

```
┌──────────────────────────────────────────────────────────────┐
│  用户变更                                        日期 [ 日期选择 ] │
├───────────────────────────┬──────────────────────────────────┤
│  当天总用户数       12,486  │  当天可疑用户明细           10 人  │
│  ------------------------  ├──────────────────────────────────┤
│  当天新增用户数         86  │  账号        用户 ID      注册时间  │
│  ------------------------  │  ...                             │
│  当天消费用户数(>=1)    47  │  （最多展示 10 条）               │
└───────────────────────────┴──────────────────────────────────┘
```

- 顶部为整体标题「站点每日总结日报」，右侧为日期选择器与「导出 PNG」按钮；各看板标题置于各自面板内（用户变更、金额变更、当天消费Top、当天额度请求趋势）。
- 左右两栏：左侧三个指标并列（复用指标网格样式），右侧为「当天可疑用户明细」单列表格。
- 可疑用户明细改为单列单表展示（每行三条：用户 ID、账号、注册时间）。
- 左侧三个指标为等高区块，整体向左上角对齐；消费指标旁提供问号图标，鼠标悬停展示口径「当天花费金额>=1的用户数」。
- 四个标题（当天总用户数、当天新增用户数、当天消费用户数、当天可疑用户明细）统一字号与字重。
- 日期可点选；切换日期即获取对应日期的数据。
- 「导出 PNG」按钮通过 html2canvas 将整页导出为图片；导出宽度固定为 1400px（脚本内 `EXPORT_WIDTH` 可调），不随浏览器窗口变化，保证不同设备导出一致。

## 2. 指标定义

| 指标 | 定义 | 数据来源建议 |
| --- | --- | --- |
| 当天总用户数 | 截至所选日期的累计注册用户 | `/api/v1/admin/dashboard/stats` 的 `total_users` |
| 当天新增用户数 | 所选日期的新注册用户 | 同接口 `today_new_users`（按所选日期口径） |
| 当天消费用户数 | 所选日期消费金额（actual_cost 汇总）不低于 1 的去重用户数 | 当天用量明细按 user 聚合 `actual_cost`，>=1 去重计数 |

## 3. 当天可疑用户明细

命中全部下列条件的用户：

| 条件 | 判定逻辑 |
| --- | --- |
| 启用状态 | `user.status == active` |
| 非管理员 | `user.role != admin` |
| 无充值记录 | `total_recharged == 0`，且无有效充值订单（order_type=balance 且状态 COMPLETED），且余额流水无正向入账 |
| 无活跃或仅当天活跃 | `last_active_at` 为空，或 `last_active_at` 与 `created_at` 为同一天 |
| 异常邮箱后缀 | `email` 后缀不在 `config.yaml` 的 `email_suffix_whitelist` 内（以配置文件为准，无内置默认值） |

展示规则：

- 仅展示三列，顺序为：用户 ID、账号（邮箱/用户名）、注册时间。
- 按注册时间 `created_at` 倒序。
- 最多展示 10 条，并显示命中总人数；单列展示。
- 不提供任何筛选按钮或额外列。

## 4. 数据来源汇总

- 用户维度：`GET /api/v1/admin/users`（含 `balance`、`total_recharged`、`role`、`status`、`created_at`、`last_active_at`）。
- 充值记录：`GET /api/v1/admin/users/{id}/balance-history`、`GET /api/v1/admin/payment/orders`。
- 活跃记录：`last_active_at` 或 `GET /api/v1/admin/usage`。
- 明细口径详见 `docs/SUB2API_API.md`。

## 5. 统一视觉规范（Design Tokens）

全部变量定义于 `dashboard/theme.css` 的 `:root`，页面只使用变量。

| 类别 | 令牌 | 取值 |
| --- | --- | --- |
| 背景 | `--c-bg` | #f4f6f9 |
| 卡片 | `--c-surface` | #ffffff |
| 边框 | `--c-border` | #e6e8ec |
| 主文本 | `--c-text` | #1f2430 |
| 次文本 | `--c-text-2` / `--c-text-3` | #5b6472 / #8a94a6 |
| 品牌色 | `--c-accent` | #4f46e5 |
| 语义色 | success / warning / danger / info | #128a4f / #b45309 / #d92d20 / #2563eb |
| 圆角 | `--r-lg` / `--r-md` / `--r-sm` | 14 / 10 / 8 px |
| 间距 | `--s-1` ~ `--s-7` | 4 / 8 / 12 / 16 / 24 / 32 / 40 px |
| 字体 | `--font-sans` / `--font-mono` | Inter + 苹方/微软雅黑 / JetBrains Mono |
| 数字 | 指标与表格 | `font-variant-numeric: tabular-nums` |

核心组件：`.panel`、`.metric-grid`、`.metric`、`.usercols`、`.topcols`、`.chart-grid`、`.tbl`、`.panel-count`、`.date-field`、`.date-input`、`.mono`。

## 6. 文件清单

| 文件 | 说明 |
| --- | --- |
| `dashboard/theme.css` | 统一主题令牌与基础组件（所有看板复用） |
| `dashboard/user-changes-today.html` | 看板页结构（四个面板） |
| `dashboard/constants.js` / `samples.js` | 前端常量与示例数据 |
| `dashboard/render.js` / `charts.js` / `export.js` / `app.js` | 渲染、图表、导出、加载逻辑 |
| `dashboard/vendor/chart.umd.min.js` | 本地 Chart.js，用于趋势折线图 |
| `dashboard/preview.png` / `preview_real.png` | 渲染预览图 |

## 7. 待定

- 后续看板指标由产品确认后在此追加，每个看板复用第 5 节令牌。

## 8. 真实数据接入

- 后端聚合：`internal/dashboard` 计算「用户变更」数据。
  - 当天总用户数：`created_at` 不晚于所选日期的用户数。
  - 当天新增用户数：`created_at` 为所选日期的用户数。
  - 当天消费用户数：所选日期用量明细按用户汇总 `actual_cost`，不低于 1 的去重用户数（排除黑名单）。
  - 当天可疑用户明细：启用 + 非管理员 + `total_recharged==0` + 无活跃或仅当天活跃 + 邮箱后缀不在白名单（排除黑名单）；按注册时间倒序，最多 10 条，`suspicious_total` 为总数。
- HTTP 服务：`cmd/dashboard`
  - 启动：`go run ./cmd/dashboard --config config.yaml --dir dashboard`；
    `--addr` 默认 `127.0.0.1:8088`（仅本机监听，不触发防火墙提示），
    需局域网访问时显式传 `--addr 0.0.0.0:8088`。
  - 接口：
    - `GET /api/dashboard/user-changes?date=YYYY-MM-DD`
    - `GET /api/dashboard/amount-changes?date=YYYY-MM-DD`
    - `GET /api/dashboard/consumption-top?date=YYYY-MM-DD`
    - `GET /api/dashboard/model-trends?date=YYYY-MM-DD`
    - 健康检查 `GET /api/health`；均返回 `{code,message,data}`。
  - 静态：`/` 提供看板静态页面。
- 前端：`dashboard/app.js`
  - 打开/切换日期即分别请求 `.../user-changes` 与 `.../amount-changes` 渲染两个看板；`file://` 直接打开或接口不可用时回退示例数据，角标显示「示例数据」。
  - 数据来源为管理端接口 `/admin/users` 与 `/admin/usage`。
- 前提：`config.yaml` 的 `account` 需为管理员登录邮箱。

## 9. 金额变更看板

作为「用户变更」页面内的第二个面板，置于其下方、同页一起呈现，共用 `theme.css`。

| 指标 | 口径 | 数据来源 |
| --- | --- | --- |
| 当天计费金额 | 所选日期 `actual_cost` 合计 | `GET /admin/usage/stats?start_date=date&end_date=date` 的 `total_actual_cost` |
| 当天充值金额 | 所选日期成功入账的余额充值合计 | `GET /admin/redeem-codes?type=balance&status=used` 中 `used_at` 为当天的 `value` 之和（支付履约生成的兑换码亦计入） |
| 当月计费总金额 | 当月 1 日至所选日期的 `actual_cost` 合计 | `/admin/usage/stats` 区间聚合 |
| 当月充值总金额 | 当月 1 日至所选日期的余额充值合计 | 同上兑换码按 `used_at` 落在当月区间求和 |
| 用户残留总金额 | 全站用户 `balance` 合计 | `GET /admin/users` 的 `balance` 求和 |

- 接口：`GET /api/dashboard/amount-changes?date=YYYY-MM-DD`。
- 说明：五个金额指标均已剔除黑名单用户——计费金额按「总量减去黑名单用户用量」计算，充值按兑换码 `used_by` 过滤，残留金额按用户过滤。

## 10. 当天额度请求趋势看板

- 位置：金额变更下方，第三个面板。
- 展示：当日累计折线图（0:00 起、逐小时），取当日 token 消耗 top3 模型；2 指标（token 消耗量、实际计费金额）× 3 模型 = 6 张图，每行 3 张（总体请求量图已移除）。
- 时间截止：所选日期为今天时只画到当前小时（`cutoff`），过去日期画满 24 小时，未来日期显示空状态。
- 指标：总体请求量、token 消耗量、实际计费金额。
- 数据来源：`GET /admin/usage` 当日明细（`model`、`input_tokens`/`output_tokens`/缓存 token、
  `actual_cost`、`created_at`），按「模型 × 小时」聚合后累计。
- 接口：`GET /api/dashboard/model-trends?date=YYYY-MM-DD`，
  返回 `{date, models[3], series[3]{requests[24], tokens[24], actual_cost[24]}}`。
- 图表：本地 `vendor/chart.umd.min.js`（Chart.js），线图、累计值、无动画。

## 11. 当天消费Top

- 位置：金额变更下方、当天额度请求趋势上方。
- 左侧表：当日计费金额 top3 模型，列为 模型名、token消耗量(M)、计费金额。
- 右侧表：当日计费金额 top3 用户，列为 用户 ID、用户邮箱、token消耗量(M)、计费金额。
- 数据来源：当日用量明细按模型/用户聚合 `actual_cost`，剔除黑名单用户；
  接口 `GET /api/dashboard/consumption-top?date=YYYY-MM-DD`，返回 `{date, models[3], users[3]}`。
