// Package main 启动看板 HTTP 服务：提供静态看板页面与真实数据接口。
package main

import (
	"crypto/subtle"
	"encoding/json"
	"flag"
	"log"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"sub2api_daily/internal/config"
	"sub2api_daily/internal/dashboard"
)

// main 解析命令行参数并启动看板 HTTP 服务。
func main() {
	configPath := flag.String("config", "config.yaml", "配置文件路径")
	addr := flag.String("addr", "", "监听地址 host:port；留空则使用配置的 host/port（默认 127.0.0.1:8088）")
	dir := flag.String("dir", "dashboard", "看板静态文件目录")
	flag.Parse()

	log.SetFlags(log.LstdFlags)

	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}
	svc, err := dashboard.New(cfg)
	if err != nil {
		log.Fatalf("初始化看板服务失败: %v", err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/api/dashboard/user-changes", func(w http.ResponseWriter, r *http.Request) {
		date := r.URL.Query().Get("date")
		if date == "" {
			date = time.Now().Format("2006-01-02")
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		board, err := svc.Board(date)
		if err != nil {
			w.WriteHeader(http.StatusBadGateway)
			_ = json.NewEncoder(w).Encode(map[string]any{"code": 1, "message": err.Error()})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"code": 0, "message": "success", "data": board})
	})
	mux.HandleFunc("/api/dashboard/amount-changes", func(w http.ResponseWriter, r *http.Request) {
		date := r.URL.Query().Get("date")
		if date == "" {
			date = time.Now().Format("2006-01-02")
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		board, err := svc.AmountBoard(date)
		if err != nil {
			w.WriteHeader(http.StatusBadGateway)
			_ = json.NewEncoder(w).Encode(map[string]any{"code": 1, "message": err.Error()})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"code": 0, "message": "success", "data": board})
	})

	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(map[string]any{"status": "ok"})
	})

	mux.HandleFunc("/api/dashboard/model-trends", func(w http.ResponseWriter, r *http.Request) {
		date := r.URL.Query().Get("date")
		if date == "" {
			date = time.Now().Format("2006-01-02")
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		trends, err := svc.ModelTrends(date)
		if err != nil {
			w.WriteHeader(http.StatusBadGateway)
			_ = json.NewEncoder(w).Encode(map[string]any{"code": 1, "message": err.Error()})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"code": 0, "message": "success", "data": trends})
	})

	mux.HandleFunc("/api/dashboard/consumption-top", func(w http.ResponseWriter, r *http.Request) {
		date := r.URL.Query().Get("date")
		if date == "" {
			date = time.Now().Format("2006-01-02")
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		top, err := svc.ConsumptionTop(date)
		if err != nil {
			w.WriteHeader(http.StatusBadGateway)
			_ = json.NewEncoder(w).Encode(map[string]any{"code": 1, "message": err.Error()})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"code": 0, "message": "success", "data": top})
	})

	mux.HandleFunc("/api/dashboard/amount-trends", func(w http.ResponseWriter, r *http.Request) {
		date := r.URL.Query().Get("date")
		if date == "" {
			date = time.Now().Format("2006-01-02")
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		trend, err := svc.AmountTrends(date)
		if err != nil {
			w.WriteHeader(http.StatusBadGateway)
			_ = json.NewEncoder(w).Encode(map[string]any{"code": 1, "message": err.Error()})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"code": 0, "message": "success", "data": trend})
	})

	mux.HandleFunc("/api/dashboard/user-trends", func(w http.ResponseWriter, r *http.Request) {
		date := r.URL.Query().Get("date")
		if date == "" {
			date = time.Now().Format("2006-01-02")
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		trend, err := svc.UserTrends(date)
		if err != nil {
			w.WriteHeader(http.StatusBadGateway)
			_ = json.NewEncoder(w).Encode(map[string]any{"code": 1, "message": err.Error()})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"code": 0, "message": "success", "data": trend})
	})

	fileServer := http.FileServer(http.Dir(*dir))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// 静态资源禁用缓存，避免浏览器持有旧版 JS/CSS 导致看板显示异常。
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

// basicAuth 校验 HTTP Basic 凭据；未通过时返回 401 并提示浏览器弹出登录框。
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
