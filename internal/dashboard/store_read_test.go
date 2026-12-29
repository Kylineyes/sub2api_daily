package dashboard

import (
	"path/filepath"
	"testing"
	"time"

	"sub2api_daily/internal/config"
	"sub2api_daily/internal/store"
)

// newTestService 构造一个连到临时空库的 Service，用于验证读库路径（同时校验 SQL 可执行）。
func newTestService(t *testing.T) *Service {
	t.Helper()
	db, err := store.Open(filepath.Join(t.TempDir(), "metrics.db"))
	if err != nil {
		t.Fatalf("打开临时数据库失败: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	loc, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		loc = time.FixedZone("CST", 8*3600)
	}
	return &Service{cfg: &config.Config{}, db: db, loc: loc}
}

// TestStoreBoardsEmptyDB 在空库上调用各看板读库接口，验证不报错、返回零值结构且长度正确。
func TestStoreBoardsEmptyDB(t *testing.T) {
	s := newTestService(t)
	const day = "2026-12-24"

	b, err := s.StoreBoard(day)
	if err != nil {
		t.Fatalf("StoreBoard: %v", err)
	}
	if b.TotalUsers != 0 || len(b.Suspicious) != 0 {
		t.Fatalf("空库用户看板应全零，实际 %+v", b)
	}

	ab, err := s.StoreAmountBoard(day)
	if err != nil {
		t.Fatalf("StoreAmountBoard: %v", err)
	}
	if ab.DayBilling != 0 || ab.MonthRecharge != 0 {
		t.Fatalf("空库金额看板应全零，实际 %+v", ab)
	}

	at, err := s.StoreAmountTrends(day)
	if err != nil {
		t.Fatalf("StoreAmountTrends: %v", err)
	}
	if len(at.DayBilling) != slotsPerDay || len(at.DayRecharge) != slotsPerDay {
		t.Fatalf("当天累计计费/充值序列长度应为 %d，实际 %d/%d", slotsPerDay, len(at.DayBilling), len(at.DayRecharge))
	}
	if len(at.DailyBilling30) != 30 || len(at.DailyRecharge30) != 30 {
		t.Fatalf("近30天每日计费/充值序列长度应为 30，实际 %d/%d", len(at.DailyBilling30), len(at.DailyRecharge30))
	}

	ct, err := s.StoreConsumptionTop(day)
	if err != nil {
		t.Fatalf("StoreConsumptionTop: %v", err)
	}
	if len(ct.Models) != 0 || len(ct.Users) != 0 {
		t.Fatalf("空库消费Top应为空，实际 %+v", ct)
	}

	mt, err := s.StoreModelTrends(day)
	if err != nil {
		t.Fatalf("StoreModelTrends: %v", err)
	}
	if len(mt.Series) != 0 {
		t.Fatalf("空库模型趋势应为空，实际 %d 条", len(mt.Series))
	}

	ut, err := s.StoreUserTrend(day)
	if err != nil {
		t.Fatalf("StoreUserTrend: %v", err)
	}
	if len(ut.TotalUsersSeries) != 30 || len(ut.PayingUsersSeries) != 30 {
		t.Fatalf("近30天用户趋势应为 30 点，实际 %d/%d", len(ut.TotalUsersSeries), len(ut.PayingUsersSeries))
	}
}
