// Package client 封装 sub2api 管理端 HTTP 调用与响应信封解析。
package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"sub2api_daily/internal/config"
)

const userAgent = "sub2api-daily-crawler/1.0"

// Client 是 sub2api 管理端 HTTP 客户端。
type Client struct {
	baseURL string
	http    *http.Client
	token   string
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
	return &Client{
		baseURL: cfg.BaseURL,
		http:    &http.Client{Timeout: time.Duration(cfg.HTTPTimeoutSeconds) * time.Second, Transport: transport},
	}, nil
}

type envelope struct {
	Code    json.RawMessage `json:"code"`
	Message string          `json:"message"`
	Reason  string          `json:"reason"`
	Data    json.RawMessage `json:"data"`
}

func isSuccessCode(raw json.RawMessage) bool {
	s := strings.TrimSpace(string(raw))
	return s == "0" || s == `"0"` || strings.EqualFold(s, `"success"`)
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max]
}

func (c *Client) do(method, path string, query url.Values, body any) (json.RawMessage, error) {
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
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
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
		return nil, fmt.Errorf("%s %s 响应解析失败(HTTP %d): %s", method, path, resp.StatusCode, truncate(string(raw), 300))
	}
	if !isSuccessCode(env.Code) || resp.StatusCode >= 400 {
		return nil, fmt.Errorf("%s %s 返回错误(HTTP %d): code=%s message=%s", method, path, resp.StatusCode, strings.TrimSpace(string(env.Code)), env.Message)
	}
	return env.Data, nil
}

// Login 使用管理员账号密码登录并保存 access_token。
func (c *Client) Login(account, password string) error {
	data, err := c.do(http.MethodPost, "/api/v1/auth/login", nil, map[string]string{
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
	c.token = result.AccessToken
	return nil
}

// GetData 发起 GET 请求并返回响应中的 data 原始 JSON。
func (c *Client) GetData(path string, query url.Values) (json.RawMessage, error) {
	return c.do(http.MethodGet, path, query, nil)
}
