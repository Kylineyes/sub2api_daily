package dashboard

import (
	"fmt"
	"sync"
	"time"

	"sub2api_daily/internal/store"
)

// usageTokens 计算一条用量记录的 token 合计。
func usageTokens(u apiUsage) int64 {
	return u.InputTokens + u.OutputTokens + u.CacheCreationTokens + u.CacheReadTokens
}

// hourKey 返回小时起点键（YYYY-MM-DD HH:00:00，本地时区）。
func hourKey(t time.Time) string { return t.Format("2006-01-02 15:00:00") }

// startOfDay 返回本地当天零点。
func (s *Service) startOfDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, s.loc)
}

// fetchDayUsage 依据配置选择「全天一次拉取」或「按用户逐个拉取」。
func (s *Service) fetchDayUsage(dayStr string, users []apiUser) ([]apiUsage, error) {
	if s.cfg.FetchByUser {
		return s.fetchUsageNoCacheByUser(dayStr, users, s.cfg.FetchWorkers)
	}
	return s.fetchUsageNoCache(dayStr)
}

// lockPeriod 获取某时段互斥锁，返回解锁函数。
func (s *Service) lockPeriod(key string) func() {
	s.lockMu.Lock()
	m := s.locks[key]
	if m == nil {
		m = &sync.Mutex{}
		s.locks[key] = m
	}
	s.lockMu.Unlock()
	m.Lock()
	return m.Unlock
}

// CollectHour 采集指定小时的全站汇总与分模型明细（黑名单在入库时剔除）。
func (s *Service) CollectHour(hourStart time.Time) error {
	key := hourKey(hourStart)
	unlock := s.lockPeriod("hour:" + key)
	defer unlock()
	if err := s.ensureLogin(); err != nil {
		return err
	}
	users, err := s.fetchUsers()
	if err != nil {
		return err
	}
	userEmail := make(map[int64]string, len(users))
	blackIDs := make(IDSet)
	for _, u := range users {
		userEmail[u.ID] = u.Email
		if s.cfg.IsBlacklisted(u.ID, u.Email) {
			blackIDs[u.ID] = true
		}
	}
	usage, err := s.fetchDayUsage(hourStart.Format(dateLayout), users)
	if err != nil {
		return err
	}
	h := hourStart.Hour()
	row := store.HourlyRow{PeriodStart: key}
	modelAgg := make(map[string]*store.ModelHourRow)
	for _, u := range usage {
		hr, ok := s.hourOf(u.CreatedAt)
		if !ok || hr != h {
			continue
		}
		if s.cfg.IsBlacklisted(u.UserID, userEmail[u.UserID]) {
			continue
		}
		tk := usageTokens(u)
		row.Requests++
		row.InputTokens += u.InputTokens
		row.OutputTokens += u.OutputTokens
		row.CacheCreationTokens += u.CacheCreationTokens
		row.CacheReadTokens += u.CacheReadTokens
		row.TotalTokens += tk
		row.ActualCost += u.ActualCost
		m := modelAgg[u.Model]
		if m == nil {
			m = &store.ModelHourRow{PeriodStart: key, Model: u.Model}
			modelAgg[u.Model] = m
		}
		m.Requests++
		m.Tokens += tk
		m.ActualCost += u.ActualCost
	}
	codes, err := s.fetchUsedBalanceCodes()
	if err != nil {
		return err
	}
	for _, c := range codes {
		if c.UsedBy != nil && blackIDs[*c.UsedBy] {
			continue
		}
		if c.UsedAt == nil || *c.UsedAt == "" {
			continue
		}
		ts, perr := time.Parse(time.RFC3339, *c.UsedAt)
		if perr != nil {
			continue
		}
		local := ts.In(s.loc)
		if local.Format(dateLayout) != hourStart.Format(dateLayout) || local.Hour() != h {
			continue
		}
		row.Recharge += c.Value
	}
	modelRows := make([]store.ModelHourRow, 0, len(modelAgg))
	for _, m := range modelAgg {
		modelRows = append(modelRows, *m)
	}
	return s.db.SaveHour(row, modelRows)
}

// CollectDay 采集指定日期整天的汇总、分模型、逐用户快照与各小时数据。
func (s *Service) CollectDay(day time.Time) error {
	dayStr := day.Format(dateLayout)
	unlock := s.lockPeriod("day:" + dayStr)
	defer unlock()
	if err := s.ensureLogin(); err != nil {
		return err
	}
	users, err := s.fetchUsers()
	if err != nil {
		return err
	}
	userEmail := make(map[int64]string, len(users))
	blackIDs := make(IDSet)
	for _, u := range users {
		userEmail[u.ID] = u.Email
		if s.cfg.IsBlacklisted(u.ID, u.Email) {
			blackIDs[u.ID] = true
		}
	}

	type ua struct {
		cost   float64
		tokens int64
	}
	type hAgg struct {
		requests, input, output, cacheCr, cacheRd, tokens int64
		cost                                              float64
	}
	userAll := make(map[int64]*ua)
	userPay := make(map[int64]float64)
	modelDay := make(map[string]*store.ModelDayRow)
	hourAgg := make(map[int]*hAgg)
	hourRecharge := make(map[int]float64)
	modelHour := make(map[string]*store.ModelHourRow)

	daily := store.DailyRow{PeriodDate: dayStr}
	usage, err := s.fetchDayUsage(dayStr, users)
	if err != nil {
		return err
	}
	hourPrefix := dayStr + " "
	for _, u := range usage {
		tk := usageTokens(u)
		a := userAll[u.UserID]
		if a == nil {
			a = &ua{}
			userAll[u.UserID] = a
		}
		a.cost += u.ActualCost
		a.tokens += tk
		if blackIDs[u.UserID] {
			continue
		}
		daily.Requests++
		daily.InputTokens += u.InputTokens
		daily.OutputTokens += u.OutputTokens
		daily.CacheCreationTokens += u.CacheCreationTokens
		daily.CacheReadTokens += u.CacheReadTokens
		daily.TotalTokens += tk
		daily.ActualCost += u.ActualCost
		userPay[u.UserID] += u.ActualCost
		md := modelDay[u.Model]
		if md == nil {
			md = &store.ModelDayRow{PeriodDate: dayStr, Model: u.Model}
			modelDay[u.Model] = md
		}
		md.Requests++
		md.Tokens += tk
		md.ActualCost += u.ActualCost
		if hr, ok := s.hourOf(u.CreatedAt); ok {
			ha := hourAgg[hr]
			if ha == nil {
				ha = &hAgg{}
				hourAgg[hr] = ha
			}
			ha.requests++
			ha.input += u.InputTokens
			ha.output += u.OutputTokens
			ha.cacheCr += u.CacheCreationTokens
			ha.cacheRd += u.CacheReadTokens
			ha.tokens += tk
			ha.cost += u.ActualCost
			mk := fmt.Sprintf("%d|%s", hr, u.Model)
			mh := modelHour[mk]
			if mh == nil {
				mh = &store.ModelHourRow{PeriodStart: fmt.Sprintf("%s%02d:00:00", hourPrefix, hr), Model: u.Model}
				modelHour[mk] = mh
			}
			mh.Requests++
			mh.Tokens += tk
			mh.ActualCost += u.ActualCost
		}
	}

	for _, u := range users {
		if cd, ok := s.parseDate(u.CreatedAt); ok {
			if !cd.After(day) {
				daily.TotalUsers++
			}
			if cd.Equal(day) {
				daily.NewUsers++
			}
		}
		if !blackIDs[u.ID] {
			daily.BalanceTotal += u.Balance
		}
	}
	for _, v := range userPay {
		if v >= payingUserThreshold {
			daily.PayingUsers++
		}
	}

	codes, err := s.fetchUsedBalanceCodes()
	if err != nil {
		return err
	}
	for _, c := range codes {
		if c.UsedBy != nil && blackIDs[*c.UsedBy] {
			continue
		}
		if c.UsedAt == nil || *c.UsedAt == "" {
			continue
		}
		ts, perr := time.Parse(time.RFC3339, *c.UsedAt)
		if perr != nil {
			continue
		}
		local := ts.In(s.loc)
		if local.Format(dateLayout) != dayStr {
			continue
		}
		daily.Recharge += c.Value
		hourRecharge[local.Hour()] += c.Value
	}

	modelRows := make([]store.ModelDayRow, 0, len(modelDay))
	for _, m := range modelDay {
		modelRows = append(modelRows, *m)
	}
	userRows := make([]store.UserDayRow, 0, len(users))
	for _, u := range users {
		row := store.UserDayRow{PeriodDate: dayStr, UserID: u.ID, Email: u.Email, Username: u.Username,
			Role: u.Role, Status: u.Status, TotalRecharged: u.TotalRecharged, Balance: u.Balance, CreatedAt: u.CreatedAt}
		if u.LastActiveAt != nil {
			row.LastActiveAt = *u.LastActiveAt
		}
		if a := userAll[u.ID]; a != nil {
			row.DayCost = a.cost
			row.DayTokens = a.tokens
		}
		if cd, ok := s.parseDate(u.CreatedAt); ok && cd.Equal(day) {
			row.IsNew = 1
		}
		userRows = append(userRows, row)
	}

	hours := make([]store.HourlyRow, 0, len(hourAgg)+len(hourRecharge))
	for hr, a := range hourAgg {
		hours = append(hours, store.HourlyRow{PeriodStart: fmt.Sprintf("%s%02d:00:00", hourPrefix, hr),
			Requests: a.requests, InputTokens: a.input, OutputTokens: a.output, CacheCreationTokens: a.cacheCr,
			CacheReadTokens: a.cacheRd, TotalTokens: a.tokens, ActualCost: a.cost, Recharge: hourRecharge[hr]})
	}
	for hr, rv := range hourRecharge {
		if _, ok := hourAgg[hr]; ok {
			continue
		}
		hours = append(hours, store.HourlyRow{PeriodStart: fmt.Sprintf("%s%02d:00:00", hourPrefix, hr), Recharge: rv})
	}
	modelHourRows := make([]store.ModelHourRow, 0, len(modelHour))
	for _, m := range modelHour {
		modelHourRows = append(modelHourRows, *m)
	}

	if err := s.db.SaveDay(daily, modelRows, userRows); err != nil {
		return err
	}
	return s.db.SaveDayHours(dayStr, hours, modelHourRows)
}
