package config

import "testing"

// TestIsBlacklisted 覆盖按用户 ID 与邮箱匹配黑名单的行为。
func TestIsBlacklisted(t *testing.T) {
	c := &Config{BlacklistUsers: []string{"1001", "blocked@example.com"}}
	if !c.IsBlacklisted(1001, "") {
		t.Fatal("按用户 ID 未命中黑名单")
	}
	if !c.IsBlacklisted(0, "BLOCKED@example.com") {
		t.Fatal("按邮箱未命中黑名单（应忽略大小写）")
	}
	if c.IsBlacklisted(1002, "other@example.com") {
		t.Fatal("非黑名单用户被误判")
	}
}

// TestIsWhitelistedEmailSuffix 覆盖邮箱后缀白名单判断。
func TestIsWhitelistedEmailSuffix(t *testing.T) {
	c := &Config{EmailSuffixWhitelist: []string{"qq.com", "163.com"}}
	if !c.IsWhitelistedEmailSuffix("a@QQ.com") {
		t.Fatal("白名单后缀未命中（应忽略大小写）")
	}
	if c.IsWhitelistedEmailSuffix("a@other.com") {
		t.Fatal("非白名单后缀被误判")
	}
	if c.IsWhitelistedEmailSuffix("invalid") {
		t.Fatal("无 @ 的地址不应命中白名单")
	}
}

// TestAuthDefaultsAndEnabled 覆盖 HTTP 访问认证的默认用户名与启用判定。
func TestAuthDefaultsAndEnabled(t *testing.T) {
	c := &Config{HTTPAuthPassword: "secret"}
	c.applyDefaults()
	if c.HTTPAuthUsername != "admin" {
		t.Fatalf("配置密码后用户名应默认 admin，实际为 %q", c.HTTPAuthUsername)
	}
	if !c.AuthEnabled() {
		t.Fatal("配置密码后应启用访问认证")
	}
	noPass := &Config{}
	noPass.applyDefaults()
	if noPass.AuthEnabled() {
		t.Fatal("未配置密码时不应启用访问认证")
	}
}

// TestListenAddr 覆盖监听地址的默认值与自定义 host/port。
func TestListenAddr(t *testing.T) {
	def := &Config{}
	def.applyDefaults()
	if got := def.ListenAddr(); got != "127.0.0.1:8088" {
		t.Fatalf("默认监听地址应为 127.0.0.1:8088，实际为 %q", got)
	}
	custom := &Config{Host: "0.0.0.0", Port: 9000}
	custom.applyDefaults()
	if got := custom.ListenAddr(); got != "0.0.0.0:9000" {
		t.Fatalf("自定义监听地址应为 0.0.0.0:9000，实际为 %q", got)
	}
}
