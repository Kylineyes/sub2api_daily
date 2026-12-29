package dashboard

import (
	"time"

	"sub2api_daily/internal/store"
)

// slotIndexFromKey 从 'YYYY-MM-DD HH:MM:00' 解析 10 分钟槽序号（0..143），失败返回 -1。
func slotIndexFromKey(key string) int {
	t, err := time.ParseInLocation("2006-01-02 15:04:05", key, time.Local)
	if err != nil {
		return -1
	}
	return t.Hour()*6 + t.Minute()/10
}

// slotCutoff 返回 10 分钟槽序列应展示到的最后槽位：过去=143，今天=当前槽，未来=-1。
func (s *Service) slotCutoff(day time.Time) int {
	today := time.Now().In(s.loc)
	todayStart := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, s.loc)
	switch {
	case day.After(todayStart):
		return cutoffNoData
	case day.Equal(todayStart):
		return today.Hour()*6 + today.Minute()/10
	default:
		return slotsPerDay - 1
	}
}

// reconstructBalance 以“最新一天的 balance_total”为锚点，按每日「充值−计费」净变动向前回推每日余额。
// 说明：受限于没有历史余额快照接口，补采的历史日 balance_total 是“补采当时”的余额、不可用；
// 故不再直接使用历史日的 balance_total，而是从最近一次真实余额倒推。忽略人工调整/冻结等非“充值-计费”变动，属近似。
func (s *Service) reconstructBalance(fromDate string) (map[string]float64, error) {
	todayStr := time.Now().In(s.loc).Format(dateLayout)
	rows, err := s.db.DailyRange(fromDate, todayStr)
	if err != nil {
		return nil, err
	}
	out := make(map[string]float64)
	if len(rows) == 0 {
		return out, nil
	}
	byDate := make(map[string]store.DailyRow, len(rows))
	for _, r := range rows {
		byDate[r.PeriodDate] = r
	}
	latest := rows[len(rows)-1]
	out[latest.PeriodDate] = latest.BalanceTotal
	d, err := time.ParseInLocation(dateLayout, latest.PeriodDate, s.loc)
	if err != nil {
		return out, nil
	}
	for {
		prev := d.AddDate(0, 0, -1)
		prevKey := prev.Format(dateLayout)
		if prevKey < fromDate {
			break
		}
		cur := byDate[d.Format(dateLayout)]
		net := cur.Recharge - cur.ActualCost
		out[prevKey] = out[d.Format(dateLayout)] - net
		d = prev
	}
	return out, nil
}

// activitySuspiciousRow 依据用户日快照判断「无活跃或仅注册当天活跃」。
func activitySuspiciousRow(u store.UserDayRow) bool {
	if u.LastActiveAt == "" {
		return true
	}
	la, ok := parseTimeLocal(u.LastActiveAt)
	if !ok {
		return true
	}
	cd, ok := parseTimeLocal(u.CreatedAt)
	if !ok {
		return false
	}
	return la.Equal(cd)
}

// parseTimeLocal 解析 RFC3339 时间到本地日期（零点）。
func parseTimeLocal(raw string) (time.Time, bool) {
	ts, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return time.Time{}, false
	}
	l := ts.In(time.Local)
	return time.Date(l.Year(), l.Month(), l.Day(), 0, 0, 0, 0, time.Local), true
}
