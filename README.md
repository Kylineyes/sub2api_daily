# sub2api_daily

## 项目背景

本项目依托 sub2api 工程，调用其公开 API 拉取每日中转站的总概括数据，整理并呈现为可视化看板。

## 功能

- 原始数据爬取：按日期拉取用户、用量明细、兑换码、充值订单等原始数据。
- 可视化看板：用户变更、金额变更、当天消费 Top、当天额度请求趋势。
- 支持黑名单剔除、日期切换、整页导出 PNG。
- 支持 HTTP Basic 访问认证（在 `config.yaml` 配置密码即启用）。

## 技术栈

- 语言：Go（HTTP 服务 + 静态前端资源）
- 配置：YAML
- 看板：静态 HTML/CSS/JS，本地 Chart.js 与 html2canvas

## 构建与运行

```powershell
$env:GOPROXY="https://goproxy.cn,direct"
go mod tidy
go build ./...
```

看板服务：

```powershell
go run ./cmd/dashboard --config config.yaml --dir dashboard
# 默认访问 http://127.0.0.1:8088/（监听地址由 config.yaml 的 host/port 决定，--addr 可临时覆盖）
```

若 `config.yaml` 配置了 `http_auth_password`，页面与接口需 HTTP Basic 认证（用户名 `http_auth_username`，默认 `admin`；密码留空则不加认证）。

出站请求（登录与数据拉取）统一走 `config.yaml` 的 `proxy`（留空直连，支持 http / socks5）。

原始数据爬取：

```powershell
go run ./cmd/crawler --config config.yaml --out data
```

配置参考 `config.example.yaml`，复制为 `config.yaml` 后填写站点与管理员账号（`config.yaml` 已被忽略，不会提交）。

推送 `v*` 标签由 GitHub Actions 生成 linux/windows amd64 发布包；解压后二进制位于 `bin/` 目录，需与 `dashboard/` 静态目录同级运行。

## Docker 部署（使用 GitHub 发布产物）

发布包内附带 `Dockerfile` 与 `docker-compose.yaml`（随 **linux** 产物提供，Docker 运行 linux 容器）。

1. 从 GitHub Releases 下载 linux 产物：
   - 浏览器打开 https://github.com/Kylineyes/sub2api_daily/releases ，下载 `sub2api_daily_vX.Y.Z_linux_amd64.tar.gz`；
   - 或命令行（需 gh）：
     ```bash
     gh release download vX.Y.Z --repo Kylineyes/sub2api_daily --pattern "sub2api_daily_*_linux_amd64.tar.gz"
     ```

2. 解压并进入目录：
   ```bash
   tar -xzf sub2api_daily_vX.Y.Z_linux_amd64.tar.gz
   cd sub2api_daily_vX.Y.Z_linux_amd64
   ```
   包内含：`bin/dashboard`、`bin/crawler`、`dashboard/`、`docs/`、`config.example.yaml`、`README.md`、`Dockerfile`、`docker-compose.yaml`。

3. 准备配置（含账号密码，勿提交）：
   ```bash
   cp config.example.yaml config.yaml
   # 编辑 config.yaml：base_url / account / password / host / port / http_auth_* 等
   ```
   监听地址**完全由 `config.yaml` 的 `host`/`port` 决定**（Dockerfile 不再写死 `--addr`）。compose 使用 **host 网络（无端口映射）**：要被外部访问就把 `host` 设为 `0.0.0.0`（或指定网卡 IP），仅本机/反向代理则设 `127.0.0.1`。

4. 构建并启动容器：
   ```bash
   docker compose up -d --build
   ```

5. 访问：按 `config.yaml` 的 host/port 访问（如 `host: "0.0.0.0"`、`port: 8088` → `http://<宿主机IP>:8088/`；若配了 `http_auth_password` 需 HTTP Basic 认证）。

6. 日志与停止：
   ```bash
   docker compose logs -f
   docker compose down
   ```

说明：`Dockerfile` 直接使用发布包中已编译好的 linux 二进制，不在容器内编译；`config.yaml` 通过挂载只读注入容器；容器用 **host 网络**（不支持 Docker Desktop 的 Windows/macOS，适合 Linux 服务器）。

## 指标沉淀与历史（SQLite 快照模式）

服务内置定时轮询：每小时 **:05 与 :35** 各采集一次（按 **10 分钟粒度**入库），并顺带刷新当天日级（总用户/新增/消费用户/金额/消费Top 等）；**00:05** 采集“前一天整天”；每小时 **:15** 清理超过 `retention_days`（默认 365）天的数据。所有指标写入 `config.yaml` 的 `sqlite_path`（默认 `data/metrics.db`）。**看板接口直接读 SQLite 快照（非实时）**：页面展示截至最近一次采集的数据，库空则显示 0。

- 手动补拉（错过/失败时）：
  ```bash
  dashboard poll --config config.yaml --day 2026-12-23          # 按整天
  dashboard poll --config config.yaml --from 2026-12-24T13 --to 2026-12-24T18   # 按小时区间
  ```
- 页面右上角「数据重刷」：后台重新请求 sub2api、重算所选日期整天（含各小时）并写库，随后前端重新读库渲染。
- 采集失败在同一次触发内自动重试 3 次，重试日志写入服务日志（`logs/`）。

## 目录结构

```
sub2api_daily/
  cmd/crawler/        # 原始数据爬取入口
  cmd/dashboard/      # 看板服务入口
  internal/config/    # 配置加载
  internal/client/    # sub2api 管理端 HTTP 客户端
  internal/crawl/     # 原始数据爬取逻辑
  internal/dashboard/ # 看板数据聚合
  dashboard/          # 看板前端（HTML/CSS/JS、本地 Chart.js/html2canvas）
  docs/               # 接口文档
  .github/workflows/  # GitHub Actions：打 v* tag 发布 linux/windows amd64 产物
  AGENTS.md           # 工程实施规范
  HANDOFF.md          # 交接文档
  Dockerfile          # 容器镜像定义（随 linux 发布产物附带）
  docker-compose.yaml # 容器编排模板（随 linux 发布产物附带）
  go.mod / go.sum
```
