// Package main 启动看板 HTTP 服务（读 SQLite 快照），并提供定时采集与命令行补拉。
package main

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"flag"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"sub2api_daily/internal/config"
	"sub2api_daily/internal/dashboard"
)

// main 支持两种模式：`poll` 子命令做人工补拉；否则启动 HTTP 服务。
func main() {
	log.SetFlags(log.LstdFlags)
	if len(os.Args) > 1 && os.Args[1] == "poll" {
		runPollCLI(os.Args[2:])
		return
	}
	runServer()
}

// respond 统一输出 JSON 信封。
func respond(w http.ResponseWriter, v any, err error) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if err != nil {
		w.WriteHeader(http.StatusBadGateway)
		_ = json.NewEncoder(w).Encode(map[string]any{"code": 1, "message": err.Error()})
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"code": 0, "message": "success", "data": v})
}

// dateParam 取 date 查询参数，缺省为今天。
func dateParam(r *http.Request) string {
	d := r.URL.Query().Get("date")
	if d == "" {
		d = time.Now().Format("2006-01-02")
	}
	return d
}

// runServer 启动 HTTP 服务与后台定时采集。
func runServer() {
	configPath := flag.String("config", "config.yaml", "配置文件路径")
	addr := flag.String("addr", "", "监听地址 host:port；留空则用配置的 host/port（默认 127.0.0.1:8088）")
	dir := flag.String("dir", "dashboard", "看板静态文件目录")
	flag.Parse()

	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}
	svc, err := dashboard.New(cfg)
	if err != nil {
		log.Fatalf("初始化看板服务失败: %v", err)
	}
	svc.StartBackground(context.Background())

	mux := http.NewServeMux()
	mux.HandleFunc("/api/dashboard/user-changes", func(w http.ResponseWriter, r *http.Request) {
		v, err := svc.StoreBoard(dateParam(r))
		respond(w, v, err)
	})
	mux.HandleFunc("/api/dashboard/amount-changes", func(w http.ResponseWriter, r *http.Request) {
		v, err := svc.StoreAmountBoard(dateParam(r))
		respond(w, v, err)
	})
	mux.HandleFunc("/api/dashboard/consumption-top", func(w http.ResponseWriter, r *http.Request) {
		v, err := svc.StoreConsumptionTop(dateParam(r))
		respond(w, v, err)
	})
	mux.HandleFunc("/api/dashboard/model-trends", func(w http.ResponseWriter, r *http.Request) {
		v, err := svc.StoreModelTrends(dateParam(r))
		respond(w, v, err)
	})
	mux.HandleFunc("/api/dashboard/amount-trends", func(w http.ResponseWriter, r *http.Request) {
		v, err := svc.StoreAmountTrends(dateParam(r))
		respond(w, v, err)
	})
	mux.HandleFunc("/api/dashboard/user-trends", func(w http.ResponseWriter, r *http.Request) {
		v, err := svc.StoreUserTrend(dateParam(r))
		respond(w, v, err)
	})
	mux.HandleFunc("/api/dashboard/rebuild", func(w http.ResponseWriter, r *http.Request) {
		date := dateParam(r)
		if svc.StartRebuild(date) {
			respond(w, map[string]any{"state": "started", "date": date}, nil)
			return
		}
		respond(w, map[string]any{"state": "running", "date": date}, nil)
	})
	mux.HandleFunc("/api/dashboard/rebuild-status", func(w http.ResponseWriter, r *http.Request) {
		date := dateParam(r)
		respond(w, map[string]any{"state": svc.RebuildStatus(date), "date": date}, nil)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(map[string]any{"status": "ok"})
	})

	fileServer := http.FileServer(http.Dir(*dir))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// 静态资源禁用缓存，避免浏览器持有旧版 JS/CSS。
		w.Header().Set("Cache-Control", "no-store, must-revalidate")
		if r.URL.Path == "/" {
			http.ServeFile(w, r, filepath.Join(*dir, "user-changes-today.html"))
			return
		}
		fileServer.ServeHTTP(w, r)
	})

	listenAddr := strings.TrimSpace(*addr)
	if listenAddr == "" {
		listenAddr = cfg.ListenAddr()
	}
	displayAddr := listenAddr
	if strings.HasPrefix(displayAddr, ":") {
		displayAddr = "127.0.0.1" + displayAddr
	} else if strings.HasPrefix(displayAddr, "0.0.0.0:") {
		displayAddr = "127.0.0.1:" + strings.TrimPrefix(displayAddr, "0.0.0.0:")
	}
	var handler http.Handler = mux
	if cfg.AuthEnabled() {
		handler = basicAuth(mux, cfg.HTTPAuthUsername, cfg.HTTPAuthPassword)
		log.Printf("已启用 HTTP 访问认证（用户名: %s）", cfg.HTTPAuthUsername)
	}
	log.Printf("看板服务启动: http://%s  (dir=%s)", displayAddr, *dir)
	if err := http.ListenAndServe(listenAddr, handler); err != nil {
		log.Fatalf("服务退出: %v", err)
	}
}

// runPollCLI 执行命令行补拉。
func runPollCLI(args []string) {
	fs := flag.NewFlagSet("poll", flag.ExitOnError)
	configPath := fs.String("config", "config.yaml", "配置文件路径")
	day := fs.String("day", "", "按整天补拉，格式 YYYY-MM-DD")
	from := fs.String("from", "", "小时区间起点，格式 YYYY-MM-DDTHH")
	to := fs.String("to", "", "小时区间终点，格式 YYYY-MM-DDTHH")
	_ = fs.Parse(args)
	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}
	svc, err := dashboard.New(cfg)
	if err != nil {
		log.Fatalf("初始化失败: %v", err)
	}
	defer svc.Close()
	if err := svc.RunCLIPoll(*day, *from, *to); err != nil {
		log.Fatalf("补拉失败: %v", err)
	}
	log.Printf("补拉完成")
}

// basicAuth 校验 HTTP Basic 凭据；未通过返回 401 并提示浏览器弹出登录框。
func basicAuth(next http.Handler, username, password string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, pass, ok := r.BasicAuth()
		if !ok ||
			subtle.ConstantTimeCompare([]byte(user), []byte(username)) != 1 ||
			subtle.ConstantTimeCompare([]byte(pass), []byte(password)) != 1 {
			w.Header().Set("WWW-Authenticate", "Basic realm=\"sub2api-dashboard\"")
			http.Error(w, "未授权访问", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}
