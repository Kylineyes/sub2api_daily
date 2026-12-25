package dashboard

import (
	"sort"
	"time"

	"sub2api_daily/internal/store"
)

// hourIndexFromKey 从 'YYYY-MM-DD HH:00:00' 解析出小时序号（0-23），失败返回 -1。
func hourIndexFromKey(key string) int {
	t, err := time.ParseInLocation("2006-01-02 15:00:00", key, time.Local)
	if err != nil {
		return -1
	}
	return t.Hour()
}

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

// StoreBoard 从 SQLite 读取「用户变更」看板数据。
func (s *Service) StoreBoard(date string) (*Board, error) {
	day, err := s.parseDay(date)
	if err != nil {
		return nil, err
	}
	ds := day.Format(dateLayout)
	board := &Board{Date: ds}
	if dr, ok, err := s.db.DailyForDate(ds); err != nil {
		return nil, err
	} else if ok {
		board.TotalUsers = int(dr.TotalUsers)
		board.NewUsers = int(dr.NewUsers)
		board.PayingUsers = int(dr.PayingUsers)
	}
	users, err := s.db.UsersForDate(ds)
	if err != nil {
		return nil, err
	}
	var sus []SuspiciousUser
	for _, u := range users {
		if u.Status != userStatusActive || u.Role == userRoleAdmin {
			continue
		}
		if u.TotalRecharged != 0 {
			continue
		}
		if s.cfg.IsBlacklisted(u.UserID, u.Email) {
			continue
		}
		if s.cfg.IsWhitelistedEmailSuffix(u.Email) {
			continue
		}
		if !activitySuspiciousRow(u) {
			continue
		}
		sus = append(sus, SuspiciousUser{UserID: u.UserID, Account: firstNonEmpty(u.Email, u.Username), CreatedAt: u.CreatedAt})
	}
	board.SuspiciousTotal = len(sus)
	sort.Slice(sus, func(i, j int) bool { return sus[i].CreatedAt > sus[j].CreatedAt })
	if len(sus) > suspicionLimit {
		sus = sus[:suspicionLimit]
	}
	board.Suspicious = sus
	return board, nil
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

// StoreUserTrend 从 SQLite 读取近 30 天用户趋势。
func (s *Service) StoreUserTrend(date string) (*UserTrend, error) {
	day, err := s.parseDay(date)
	if err != nil {
		return nil, err
	}
	out := &UserTrend{Date: day.Format(dateLayout)}
	days := s.lastNDays(day, 30)
	if len(days) == 0 {
		return out, nil
	}
	rows, err := s.db.DailyRange(days[0].Format(dateLayout), days[len(days)-1].Format(dateLayout))
	if err != nil {
		return nil, err
	}
	byDate := make(map[string]store.DailyRow, len(rows))
	for _, r := range rows {
		byDate[r.PeriodDate] = r
	}
	for _, d := range days {
		key := d.Format(dateLayout)
		r := byDate[key]
		out.TotalUsersSeries = append(out.TotalUsersSeries, DayValue{Date: key, Value: int(r.TotalUsers)})
		out.PayingUsersSeries = append(out.PayingUsersSeries, DayValue{Date: key, Value: int(r.PayingUsers)})
		out.DailyBilling = append(out.DailyBilling, DayValueF{Date: key, Value: r.ActualCost})
	}
	return out, nil
}

// StoreAmountBoard 从 SQLite 读取「金额变更」看板指标。
func (s *Service) StoreAmountBoard(date string) (*AmountBoard, error) {
	day, err := s.parseDay(date)
	if err != nil {
		return nil, err
	}
	ds := day.Format(dateLayout)
	board := &AmountBoard{Date: ds}
	if dr, ok, err := s.db.DailyForDate(ds); err != nil {
		return nil, err
	} else if ok {
		board.DayBilling = dr.ActualCost
		board.DayRecharge = dr.Recharge
	}
	if rec, err := s.reconstructBalance(ds); err == nil {
		if v, ok := rec[ds]; ok {
			board.UserBalanceTotal = v
		}
	}
	monthStart := time.Date(day.Year(), day.Month(), 1, 0, 0, 0, 0, s.loc)
	rows, err := s.db.DailyRange(monthStart.Format(dateLayout), ds)
	if err != nil {
		return nil, err
	}
	var sumB, sumR float64
	for _, r := range rows {
		sumB += r.ActualCost
		sumR += r.Recharge
	}
	board.MonthBilling = sumB
	board.MonthRecharge = sumR
	return board, nil
}

// StoreAmountTrends 从 SQLite 读取金额趋势。
func (s *Service) StoreAmountTrends(date string) (*AmountTrends, error) {
	day, err := s.parseDay(date)
	if err != nil {
		return nil, err
	}
	ds := day.Format(dateLayout)
	out := &AmountTrends{Date: ds, Cutoff: s.slotCutoff(day)}

	hours, err := s.db.HourlyForDay(ds)
	if err != nil {
		return nil, err
	}
	bucket := make([]float64, slotsPerDay)
	rbucket := make([]float64, slotsPerDay)
	for _, h := range hours {
		if hi := slotIndexFromKey(h.PeriodStart); hi >= 0 {
			bucket[hi] += h.ActualCost
			rbucket[hi] += h.Recharge
		}
	}
	out.DayBilling = make([]float64, slotsPerDay)
	out.DayRecharge = make([]float64, slotsPerDay)
	cum := 0.0
	rcum := 0.0
	for i := 0; i < slotsPerDay; i++ {
		cum += bucket[i]
		rcum += rbucket[i]
		out.DayBilling[i] = cum
		out.DayRecharge[i] = rcum
	}

	monthStart := time.Date(day.Year(), day.Month(), 1, 0, 0, 0, 0, s.loc)
	rows, err := s.db.DailyRange(monthStart.Format(dateLayout), ds)
	if err != nil {
		return nil, err
	}
	var cb, cr float64
	for _, r := range rows {
		cb += r.ActualCost
		cr += r.Recharge
		out.MonthBilling = append(out.MonthBilling, DayValueF{Date: r.PeriodDate, Value: cb})
		out.MonthRecharge = append(out.MonthRecharge, DayValueF{Date: r.PeriodDate, Value: cr})
	}

	last30 := s.lastNDays(day, 30)
	if len(last30) > 0 {
		rec, err := s.reconstructBalance(last30[0].Format(dateLayout))
		if err != nil {
			return nil, err
		}
		for _, d := range last30 {
			key := d.Format(dateLayout)
			out.Balance30 = append(out.Balance30, DayValueF{Date: key, Value: rec[key]})
		}
	}
	return out, nil
}

// StoreConsumptionTop 从 SQLite 读取「当天消费Top」。
func (s *Service) StoreConsumptionTop(date string) (*ConsumptionTop, error) {
	day, err := s.parseDay(date)
	if err != nil {
		return nil, err
	}
	ds := day.Format(dateLayout)
	out := &ConsumptionTop{Date: ds}
	models, err := s.db.ModelDailyForDate(ds)
	if err != nil {
		return nil, err
	}
	for i := 0; i < len(models) && i < topLimit; i++ {
		out.Models = append(out.Models, TopModel{Model: models[i].Model, Tokens: models[i].Tokens, ActualCost: models[i].ActualCost})
	}
	users, err := s.db.UsersForDate(ds)
	if err != nil {
		return nil, err
	}
	var list []store.UserDayRow
	for _, u := range users {
		if s.cfg.IsBlacklisted(u.UserID, u.Email) {
			continue
		}
		list = append(list, u)
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].DayCost != list[j].DayCost {
			return list[i].DayCost > list[j].DayCost
		}
		return list[i].UserID < list[j].UserID
	})
	for i := 0; i < len(list) && i < topLimit; i++ {
		u := list[i]
		out.Users = append(out.Users, TopUser{UserID: u.UserID, Email: u.Email, ActualCost: u.DayCost, Tokens: u.DayTokens})
	}
	return out, nil
}
