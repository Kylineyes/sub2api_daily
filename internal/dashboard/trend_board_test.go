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
