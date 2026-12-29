package client

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"sub2api_daily/internal/config"
)

// TestAutoReloginOnTokenExpired 验证 access_token 过期(401/TOKEN_EXPIRED)时自动重新登录并重试成功。
func TestAutoReloginOnTokenExpired(t *testing.T) {
	const newToken = "NEW_TOKEN"
	mux := http.NewServeMux()
	mux.HandleFunc(loginPath, func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"code": 0,
			"data": map[string]any{"access_token": newToken, "refresh_token": "r"},
		})
	})
	calls := 0
	mux.HandleFunc("/api/v1/admin/users", func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.Header.Get("Authorization") != "Bearer "+newToken {
			w.WriteHeader(http.StatusUnauthorized)
			_ = json.NewEncoder(w).Encode(map[string]any{"code": "TOKEN_EXPIRED", "message": "Token has expired"})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"code": 0, "data": map[string]any{"items": []any{}}})
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	cfg := &config.Config{
		BaseURL: srv.URL, Account: "a@b.com", Password: "x",
		HTTPTimeoutSeconds: 5, RequestConcurrency: 1,
	}
	c, err := New(cfg)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	// 初始无 token，第一次请求会被 401，触发自动登录后重试成功。
	if _, err := c.GetData("/api/v1/admin/users", nil); err != nil {
		t.Fatalf("首次请求应自动重登并成功，实际错误: %v", err)
	}
	if c.getToken() != newToken {
		t.Fatalf("token 未更新，got %q", c.getToken())
	}
	if calls < 2 {
		t.Fatalf("应至少命中两次 users（先 401 再 200），实际 %d", calls)
	}
}
