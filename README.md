# sub2api_daily

## 项目背景

本项目依托 sub2api 工程，调用其公开 API 拉取每日中转站的总概括数据，整理并呈现为可视化日报。

## 技术栈

- 语言：Go（单二进制实现）
- 模板：Go html/template
- 出图：chromedp 驱动本机 Chrome/Edge 无头渲染

## 构建与运行

```powershell
# 拉取依赖（国内网络可走镜像）
$env:GOPROXY="https://goproxy.cn,direct"
go mod tidy

# 启动（默认端口 8080）
go run . -port 8080
# 或先编译再运行
go build -o sub2api-daily.exe . ; ./sub2api-daily.exe -port 8080
```

启动后访问 http://127.0.0.1:8080 ，选择日期并导出日报。

## 目录结构

```
sub2api_daily/
  main.go            # HTTP 服务、数据构造与出图
  web/
    card.tmpl        # 日报卡片模板
    index.tmpl       # 前端交互页
  go.mod / go.sum
```
