// Package config 提供基于 YAML 的运行配置加载。
package config

import (
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// Config 是本项目的运行配置，来源于 --config 指定的 YAML 文件。
type Config struct {
	// BaseURL 目标站点基础地址，例如 https://example.com
	BaseURL string `yaml:"base_url"`
	// Account 管理员登录邮箱（登录接口要求邮箱格式）
	Account string `yaml:"account"`
	// Password 管理员登录密码
	Password string `yaml:"password"`
	// Proxy HTTP 代理地址，留空表示不使用代理
	Proxy string `yaml:"proxy"`
	// BlacklistUsers 黑名单用户（用户 ID 或邮箱），不纳入日报计费统计
	BlacklistUsers []string `yaml:"blacklist_users"`
	// EmailSuffixWhitelist 正常邮箱后缀白名单（不含 @）；不在其中的后缀视为异常邮箱
	EmailSuffixWhitelist []string `yaml:"email_suffix_whitelist"`
	// HTTPTimeoutSeconds HTTP 请求超时（秒），默认 30
	HTTPTimeoutSeconds int `yaml:"http_timeout_seconds"`
	// PageSize 分页大小，默认 100，最大 1000
	PageSize int `yaml:"page_size"`
	// Host 看板服务监听主机，留空默认 127.0.0.1（仅本机）；需局域网访问时设为 0.0.0.0
	Host string `yaml:"host"`
	// Port 看板服务监听端口，留空或非正数默认 8088
	Port int `yaml:"port"`
	// HTTPAuthUsername HTTP 访问认证用户名；仅在 HTTPAuthPassword 非空时生效，留空默认 admin
	HTTPAuthUsername string `yaml:"http_auth_username"`
	// HTTPAuthPassword HTTP 访问认证密码；留空表示不启用访问认证
	HTTPAuthPassword string `yaml:"http_auth_password"`
	// SQLitePath 指标沉淀 SQLite 数据库路径，默认 data/metrics.db
	SQLitePath string `yaml:"sqlite_path"`
	// RetentionDays 指标数据保留天数，默认 365
	RetentionDays int `yaml:"retention_days"`
	// PollingEnabled 是否启用定时轮询；留空默认启用
	PollingEnabled *bool `yaml:"polling_enabled"`
	// FetchByUser 是否按用户逐个拉取用量明细（单次请求更小、峰值更平滑）
	FetchByUser bool `yaml:"fetch_by_user"`
	// FetchWorkers 按用户拉取时的并发数，默认 4
	FetchWorkers int `yaml:"fetch_workers"`
	// RequestConcurrency 对外 HTTP 请求的全局并发（采集闸门），默认 1（全部排队、串行）
	RequestConcurrency int `yaml:"request_concurrency"`
	// EmbedOnly 仅允许被指定父页面以 iframe 嵌入，禁止直接顶层访问
	EmbedOnly bool `yaml:"embed_only"`
	// FrameAncestors 允许嵌入本页的父页面来源列表（scheme://host[:port]）
	FrameAncestors []string `yaml:"frame_ancestors"`
	// EmbedBypassToken 免嵌入校验的请求头令牌（X-Embed-Bypass），用于 curl/自动化；留空不启用
	EmbedBypassToken string `yaml:"embed_bypass_token"`
}

// applyDefaults 填充可选配置的默认值并做基础归一化。
func (c *Config) applyDefaults() {
	if c.HTTPTimeoutSeconds <= 0 {
		c.HTTPTimeoutSeconds = 30
	}
	if c.PageSize <= 0 {
		c.PageSize = 100
	}
	if c.PageSize > 1000 {
		c.PageSize = 1000
	}
	c.BaseURL = strings.TrimRight(strings.TrimSpace(c.BaseURL), "/")
	c.Account = strings.TrimSpace(c.Account)
	c.Host = strings.TrimSpace(c.Host)
	if c.Host == "" {
		c.Host = "127.0.0.1"
	}
	if c.Port <= 0 {
		c.Port = 8088
	}
	c.HTTPAuthUsername = strings.TrimSpace(c.HTTPAuthUsername)
	if c.HTTPAuthPassword != "" && c.HTTPAuthUsername == "" {
		c.HTTPAuthUsername = "admin"
	}
	if strings.TrimSpace(c.SQLitePath) == "" {
		c.SQLitePath = "data/metrics.db"
	}
	if c.RetentionDays <= 0 {
		c.RetentionDays = 365
	}
	if c.FetchWorkers <= 0 {
		c.FetchWorkers = 4
	}
	if c.RequestConcurrency <= 0 {
		c.RequestConcurrency = 1
	}
}

// Validate 校验必填项。
func (c *Config) Validate() error {
	if c.BaseURL == "" {
		return fmt.Errorf("base_url 不能为空")
	}
	if !strings.HasPrefix(c.BaseURL, "http://") && !strings.HasPrefix(c.BaseURL, "https://") {
		return fmt.Errorf("base_url 必须以 http:// 或 https:// 开头")
	}
	if c.Account == "" {
		return fmt.Errorf("account 不能为空")
	}
	if c.Password == "" {
		return fmt.Errorf("password 不能为空")
	}
	if c.Port > 65535 {
		return fmt.Errorf("port 必须在 1-65535 之间")
	}
	return nil
}

// Load 读取并校验配置文件。
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取配置文件失败: %w", err)
	}
	var c Config
	if err := yaml.Unmarshal(data, &c); err != nil {
		return nil, fmt.Errorf("解析配置文件失败: %w", err)
	}
	c.applyDefaults()
	if err := c.Validate(); err != nil {
		return nil, err
	}
	return &c, nil
}

// AuthEnabled 是否启用 HTTP 访问认证（以密码是否配置为准）。
func (c *Config) AuthEnabled() bool {
	return c.HTTPAuthPassword != ""
}

// PollingOn 返回是否启用定时轮询（未配置时默认启用）。
func (c *Config) PollingOn() bool {
	return c.PollingEnabled == nil || *c.PollingEnabled
}

// ListenAddr 返回看板服务的监听地址（host:port）。
func (c *Config) ListenAddr() string {
	return net.JoinHostPort(c.Host, strconv.Itoa(c.Port))
}

// IsBlacklisted 判断用户是否命中黑名单（支持用户 ID 或邮箱，邮箱忽略大小写）。
func (c *Config) IsBlacklisted(userID int64, email string) bool {
	id := strconv.FormatInt(userID, 10)
	for _, entry := range c.BlacklistUsers {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}
		if entry == id || strings.EqualFold(entry, email) {
			return true
		}
	}
	return false
}

// IsWhitelistedEmailSuffix 判断邮箱后缀是否在白名单内（忽略大小写）。
func (c *Config) IsWhitelistedEmailSuffix(email string) bool {
	at := strings.LastIndex(email, "@")
	if at < 0 || at == len(email)-1 {
		return false
	}
	suffix := strings.ToLower(strings.TrimSpace(email[at+1:]))
	for _, s := range c.EmailSuffixWhitelist {
		if strings.ToLower(strings.TrimSpace(s)) == suffix {
			return true
		}
	}
	return false
}
