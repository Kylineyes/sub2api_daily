package dashboard

import (
	"testing"
	"time"

	"sub2api_daily/internal/store"
)

// storeRow 构造一条用户日快照行，用于可疑判定测试。
func storeRow(lastActiveAt, createdAt string) store.UserDayRow {
	return store.UserDayRow{LastActiveAt: lastActiveAt, CreatedAt: createdAt}
}

// TestSlotStartKeyAndIndex 验证 10 分钟槽的键生成与还原互为逆运算。
func TestSlotStartKeyAndIndex(t *testing.T) {
	cases := []struct {
		day string
		si  int
		key string
	}{
		{"2026-12-24", 0, "2026-12-24 00:00:00"},
		{"2026-12-24", 6, "2026-12-24 01:00:00"},
		{"2026-12-24", 90, "2026-12-24 15:00:00"},
		{"2026-12-24", 143, "2026-12-24 23:50:00"},
	}
	for _, c := range cases {
		if got := slotStartKey(c.day, c.si); got != c.key {
			t.Fatalf("slotStartKey(%s,%d)=%s，期望 %s", c.day, c.si, got, c.key)
		}
		if idx := slotIndexFromKey(c.key); idx != c.si {
			t.Fatalf("slotIndexFromKey(%s)=%d，期望 %d", c.key, idx, c.si)
		}
	}
}

// TestSlotIndexInvalid 验证非法键返回 -1。
func TestSlotIndexInvalid(t *testing.T) {
	if got := slotIndexFromKey("bad"); got != -1 {
		t.Fatalf("非法键应返回 -1，实际 %d", got)
	}
}

// TestFirstNonEmpty 验证首个非空字符串选择。
func TestFirstNonEmpty(t *testing.T) {
	if got := firstNonEmpty("", "b"); got != "b" {
		t.Fatalf("应返回 b，实际 %s", got)
	}
	if got := firstNonEmpty("a", "b"); got != "a" {
		t.Fatalf("应返回 a，实际 %s", got)
	}
}

// TestUsageQueryValues 验证用量明细查询参数：按用户过滤与否、日期与排序。
func TestUsageQueryValues(t *testing.T) {
	all := usageQueryValues("2026-12-24", 0)
	if all.Get("user_id") != "" {
		t.Fatalf("未指定用户时不应带 user_id，实际 %q", all.Get("user_id"))
	}
	if all.Get("start_date") != "2026-12-24" || all.Get("end_date") != "2026-12-24" {
		t.Fatalf("日期参数不正确: %v", all)
	}
	if all.Get("exact_total") != "true" || all.Get("sort_by") != "created_at" || all.Get("sort_order") != "asc" {
		t.Fatalf("排序/精确参数不正确: %v", all)
	}
	one := usageQueryValues("2026-12-24", 42)
	if one.Get("user_id") != "42" {
		t.Fatalf("指定用户时 user_id 应为 42，实际 %q", one.Get("user_id"))
	}
}

// TestSlotCutoff 验证槽位截止：过去=143，未来=-1。
func TestSlotCutoff(t *testing.T) {
	loc, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		loc = time.FixedZone("CST", 8*3600)
	}
	s := &Service{loc: loc}
	now := time.Now().In(loc)
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	if got := s.slotCutoff(todayStart.AddDate(0, 0, -1)); got != slotsPerDay-1 {
		t.Fatalf("过去日期截止槽=%d，期望 %d", got, slotsPerDay-1)
	}
	if got := s.slotCutoff(todayStart.AddDate(0, 0, 1)); got != cutoffNoData {
		t.Fatalf("未来日期截止槽=%d，期望 %d", got, cutoffNoData)
	}
	if got := s.slotCutoff(todayStart); got < 0 || got > slotsPerDay-1 {
		t.Fatalf("今天截止槽=%d 超出范围", got)
	}
}

// TestActivitySuspiciousRow 验证「无活跃或仅注册当天活跃」判定。
func TestActivitySuspiciousRow(t *testing.T) {
	if !activitySuspiciousRow(storeRow("", "2026-12-24T10:00:00+08:00")) {
		t.Fatalf("无活跃时间应视为可疑")
	}
	if !activitySuspiciousRow(storeRow("2026-12-24T10:00:00+08:00", "2026-12-24T10:00:00+08:00")) {
		t.Fatalf("最后活跃=注册日应视为可疑")
	}
	if activitySuspiciousRow(storeRow("2026-12-25T10:00:00+08:00", "2026-12-24T10:00:00+08:00")) {
		t.Fatalf("注册后仍有活跃不应视为可疑")
	}
}
