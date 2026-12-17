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
