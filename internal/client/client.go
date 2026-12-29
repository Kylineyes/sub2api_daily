// Package client 封装 sub2api 管理端 HTTP 调用与响应信封解析。
package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"sub2api_daily/internal/config"
)

// userAgent 是访问管理端时固定的客户端标识。
const userAgent = "sub2api-daily-crawler/1.0"

// loginPath 是登录接口路径（重新登录时避免递归）。
const loginPath = "/api/v1/auth/login"

// Client 是 sub2api 管理端 HTTP 客户端。
type Client struct {
	baseURL string
	http    *http.Client
	sem     chan struct{} // 采集闸门：所有对外请求按此信号量排队

	tokenMu  sync.RWMutex
	token    string
	account  string
	password string
	reauthMu sync.Mutex
}

// New 依据配置创建客户端，支持可选 HTTP 代理。
func New(cfg *config.Config) (*Client, error) {
	transport := &http.Transport{}
	if strings.TrimSpace(cfg.Proxy) != "" {
		proxyURL, err := url.Parse(cfg.Proxy)
		if err != nil {
			return nil, fmt.Errorf("代理地址解析失败: %w", err)
		}
		transport.Proxy = http.ProxyURL(proxyURL)
	} else {
		transport.Proxy = http.ProxyFromEnvironment
	}
	conc := cfg.RequestConcurrency
	if conc < 1 {
		conc = 1
	}
	return &Client{
		baseURL:  cfg.BaseURL,
		http:     &http.Client{Timeout: time.Duration(cfg.HTTPTimeoutSeconds) * time.Second, Transport: transport},
		sem:      make(chan struct{}, conc),
		account:  cfg.Account,
		password: cfg.Password,
	}, nil
}

// envelope 是管理端统一响应信封。
type envelope struct {
	Code    json.RawMessage `json:"code"`
	Message string          `json:"message"`
	Reason  string          `json:"reason"`
	Data    json.RawMessage `json:"data"`
}

// isSuccessCode 判断响应 code 是否表示成功。
func isSuccessCode(raw json.RawMessage) bool {
	s := strings.TrimSpace(string(raw))
	return s == "0" || s == `"0"` || strings.EqualFold(s, `"success"`)
}

// getToken 并发安全地读取当前 access_token。
func (c *Client) getToken() string {
	c.tokenMu.RLock()
	defer c.tokenMu.RUnlock()
	return c.token
}

// setToken 并发安全地设置 access_token。
func (c *Client) setToken(t string) {
	c.tokenMu.Lock()
	c.token = t
	c.tokenMu.Unlock()
}

// isTokenExpired 判断错误是否为 access_token 过期/未授权。
func isTokenExpired(err error) bool {
	if err == nil {
		return false
	}
	s := strings.ToUpper(err.Error())
	return strings.Contains(s, "TOKEN_EXPIRED") || strings.Contains(s, "HTTP 401")
}

// truncate 截断字符串，用于记录错误响应片段。
func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max]
}

// do 发起请求；若因 access_token 过期(401/TOKEN_EXPIRED)失败，则自动重新登录并重试一次。
func (c *Client) do(method, path string, query url.Values, body any) (json.RawMessage, error) {
	tok := c.getToken()
	data, err := c.doOnce(method, path, query, body)
	if err == nil || path == loginPath || !isTokenExpired(err) {
		return data, err
	}
	// access_token 过期：加锁后若仍是我们用的旧 token，则重新登录（只登一次）。
	c.reauthMu.Lock()
	if c.getToken() == tok {
		if lerr := c.Login(c.account, c.password); lerr != nil {
			log.Printf("access_token 过期，自动重新登录失败: %v", lerr)
		} else {
			log.Printf("access_token 已过期，已自动重新登录")
		}
	}
	c.reauthMu.Unlock()
	if c.getToken() != tok {
		return c.doOnce(method, path, query, body)
	}
	return data, err
}

// doOnce 执行一次实际请求（含采集闸门与响应解析）。
func (c *Client) doOnce(method, path string, query url.Values, body any) (json.RawMessage, error) {
	c.sem <- struct{}{}
	defer func() { <-c.sem }()

	fullURL := c.baseURL + path
	if len(query) > 0 {
		fullURL += "?" + query.Encode()
	}
	var reader io.Reader
	if body != nil {
		payload, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		reader = bytes.NewReader(payload)
	}
	req, err := http.NewRequest(method, fullURL, reader)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", userAgent)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if tok := c.getToken(); tok != "" {
		req.Header.Set("Authorization", "Bearer "+tok)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%s %s 请求失败: %w", method, path, err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("%s %s 读取响应失败: %w", method, path, err)
	}
	var env envelope
	if err := json.Unmarshal(raw, &env); err != nil {
		return nil, fmt.Errorf("%s %s 响应解析失败(HTTP %d): %s",
			method, path, resp.StatusCode, truncate(string(raw), 300))
	}
	if !isSuccessCode(env.Code) || resp.StatusCode >= 400 {
		return nil, fmt.Errorf(
			"%s %s 返回错误(HTTP %d): code=%s message=%s",
			method, path, resp.StatusCode,
			strings.TrimSpace(string(env.Code)), env.Message,
		)
	}
	return env.Data, nil
}

// Login 使用管理员账号密码登录并保存 access_token。
func (c *Client) Login(account, password string) error {
	data, err := c.do(http.MethodPost, loginPath, nil, map[string]string{
		"email":    account,
		"password": password,
	})
	if err != nil {
		return err
	}
	var result struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
	}
	if err := json.Unmarshal(data, &result); err != nil {
		return fmt.Errorf("登录响应解析失败: %w", err)
	}
	if result.AccessToken == "" {
		return fmt.Errorf("登录失败：未返回 access_token（账号可能非邮箱或站点开启两步验证）")
	}
	c.setToken(result.AccessToken)
	return nil
}

// GetData 发起 GET 请求并返回响应中的 data 原始 JSON。
func (c *Client) GetData(path string, query url.Values) (json.RawMessage, error) {
	return c.do(http.MethodGet, path, query, nil)
}
