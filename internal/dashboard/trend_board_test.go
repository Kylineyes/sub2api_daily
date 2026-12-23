package dashboard

import (
	"testing"
	"time"
)

// TestTrendCutoff 覆盖过去、今天、未来三种日期的截止小时。
func TestTrendCutoff(t *testing.T) {
	loc := time.FixedZone("CST", 8*3600)
	s := &Service{loc: loc}
	now := time.Now().In(loc)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)

	if got := s.trendCutoff(today); got != now.Hour() {
		t.Fatalf("今天截止小时=%d，期望 %d", got, now.Hour())
	}
	if got := s.trendCutoff(today.AddDate(0, 0, -1)); got != hoursPerDay-1 {
		t.Fatalf("过去日期截止小时=%d，期望 %d", got, hoursPerDay-1)
	}
	if got := s.trendCutoff(today.AddDate(0, 0, 1)); got != cutoffNoData {
		t.Fatalf("未来日期截止小时=%d，期望 %d", got, cutoffNoData)
	}
}

// TestRankModelsByCost 覆盖按实际计费金额降序选模型，以及同额时按模型名升序。
func TestRankModelsByCost(t *testing.T) {
	aggs := map[string]*modelHourAgg{
		"pricey": {totalTokens: 10, totalCost: 50.0},
		"zeta":   {totalTokens: 900, totalCost: 10.0},
		"alpha":  {totalTokens: 800, totalCost: 10.0},
		"cheap":  {totalTokens: 5000, totalCost: 1.0},
	}
	got := rankModelsByCost(aggs)
	want := []string{"pricey", "alpha", "zeta"}
	if len(got) != len(want) {
		t.Fatalf("模型数量=%d，期望 %d（实际=%v）", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("第 %d 个=%q，期望 %q（实际=%v）", i+1, got[i], want[i], got)
		}
	}
}
