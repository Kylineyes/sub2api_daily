# HANDOFF

> 交接文档：只记录最新业务状态与下一步计划。

## 当前状态

- 原始数据爬取：`cmd/crawler`，按日期拉取用户、用量明细、兑换码、充值订单等。
- 看板服务：`cmd/dashboard`，默认 `http://127.0.0.1:8088/`。
- 看板面板：用户变更、金额变更、当天消费Top、当天额度请求趋势。
- 已支持：黑名单剔除（五个金额指标均生效）、日期切换、整页导出 PNG、趋势图小时截断。
- 工程规范：Go 与前端已按职责拆分、补充中文注释、处理超长行、常量化。

## 下一步

- 发布：推送 `v*` 标签触发 `.github/workflows/release.yml`，产出 linux/windows amd64 的 tgz/zip；
  需确保 `dashboard/vendor/` 已提交，否则发布包缺少 Chart.js 与 html2canvas。
- 补齐看板聚合的单元测试（当前已有 `config` 与 `trendCutoff` 基础测试）。
- `docs/SUB2API_API.md` 的长表格行可按需拆行（文档表格，不受代码行宽约束）。
- 如需提交：按约定式提交，确认 `config.yaml` 未入库、敏感数据已脱敏。

## 关键文件

- `cmd/dashboard/`、`internal/dashboard/`（看板聚合）
- `dashboard/`（HTML/CSS/JS、本地 Chart.js 与 html2canvas）
- `docs/SUB2API_API.md`（接口文档）
