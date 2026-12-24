# HANDOFF

> 交接文档：只记录最新业务状态与下一步计划。

## 当前状态

- 架构：`cmd/dashboard` 单进程 = Web 服务（读 SQLite 快照） + 定时采集（:05） + 历史清理（:15）。
- 存储：SQLite（纯 Go `modernc.org/sqlite`），路径见 config `sqlite_path`（默认 data/metrics.db），保留 `retention_days`（默认 365）。
- 采集：每小时 :05 与 :35 各采一次（10 分钟槽入库 + 刷新当天日级，CollectDay(今天)）；00:05 采前一天整天。失败同触发内重试 3 次，日志写 logs/。
- 看板：接口全部读 SQLite（用户变更/金额变更/当天消费Top/额度趋势/用户趋势/金额趋势）；缺测显示 0。
- 页面：右上角「数据重刷」触发后台重算所选日期整天并写库，前端随后读库重绘。
- CLI 补拉：`dashboard poll --config config.yaml --day YYYY-MM-DD` 或 `--from/--to YYYY-MM-DDTHH`。
- 部署：Docker（发布包 linux 版含 Dockerfile/docker-compose.yaml，挂载 ./config.yaml 与 ./data）。

## 下一步

- 可选：页面显示“数据截至 <最近采集时间>”标识。
- 可选：为 store/采集/查询补单元测试。
- 发布：打 v* tag 触发 release，产物含 linux/windows 包（linux 含 Docker 模板）。

## 关键文件

- `internal/store/`（SQLite 建表/读写/清理）
- `internal/dashboard/collect.go`（采集）、`scheduler.go`（定时/重刷/CLI）、`query*.go`（读库组装）
- `cmd/dashboard/main.go`（HTTP + 子命令）
