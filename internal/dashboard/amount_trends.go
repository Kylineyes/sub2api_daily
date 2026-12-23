package dashboard

import (
	"fmt"
	"sort"
	"sync"
	"time"
)

// AmountTrends 计算「金额变更」面板趋势：
// 当天逐小时累计计费、当月累计计费总金额、近 30 天用户残留总金额（近似回推）。
func (s *Service) AmountTrends(date string) (*AmountTrends, error) {
	day, err := s.parseDay(date)
	if err != nil {
		return nil, err
	}
	if err := s.ensureLogin(); err != nil {
		return nil, fmt.Errorf("登录失败: %w", err)
	}
	users, err := s.fetchUsers()
	if err != nil {
		return nil, err
	}
	userEmail := make(map[int64]string, len(users))
	blackIDs := make(IDSet)
	currentBalance := 0.0
	for _, u := range users {
		userEmail[u.ID] = u.Email
		if s.cfg.IsBlacklisted(u.ID, u.Email) {
			blackIDs[u.ID] = true
			continue
		}
		currentBalance += u.Balance
	}

	out := &AmountTrends{Date: day.Format(dateLayout), Cutoff: s.trendCutoff(day)}

	// 当天逐小时累计计费（剔除黑名单）。
	dayUsage, err := s.fetchUsage(date)
	if err != nil {
		return nil, err
	}
	var hourCost [hoursPerDay]float64
	for _, r := range dayUsage {
		if s.cfg.IsBlacklisted(r.UserID, userEmail[r.UserID]) {
			continue
		}
		h, ok := s.hourOf(r.CreatedAt)
		if !ok {
			continue
		}
		hourCost[h] += r.ActualCost
	}
	out.DayBilling = make([]float64, hoursPerDay)
	acc := 0.0
	for h := 0; h < hoursPerDay; h++ {
		acc += hourCost[h]
		out.DayBilling[h] = acc
	}

	// 需要统计的日期并集：当月各日 ∪ 近 30 天各日。
	monthDays := s.monthDays(day)
	last30 := s.lastNDays(day, 30)
	unionSet := make(map[string]time.Time)
	for _, d := range monthDays {
		unionSet[d.Format(dateLayout)] = d
	}
	for _, d := range last30 {
		unionSet[d.Format(dateLayout)] = d
	}
	unionKeys := make([]string, 0, len(unionSet))
	for k := range unionSet {
		unionKeys = append(unionKeys, k)
	}
	sort.Strings(unionKeys)

	// 每日计费（剔除黑名单，按用户拆分逐日聚合，并发）。
	billingByDay := make(map[string]float64, len(unionKeys))
	if len(unionKeys) > 0 {
		workers := 6
		if workers > len(unionKeys) {
			workers = len(unionKeys)
		}
		jobs := make(chan string)
		var wg sync.WaitGroup
		var mu sync.Mutex
		var errMu sync.Mutex
		var firstErr error
		for w := 0; w < workers; w++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for k := range jobs {
					_, b, e := s.fetchDayBreakdown(k)
					if e != nil {
						errMu.Lock()
						if firstErr == nil {
							firstErr = e
						}
						errMu.Unlock()
						continue
					}
					mu.Lock()
					billingByDay[k] = b
					mu.Unlock()
				}
			}()
		}
		for _, k := range unionKeys {
			jobs <- k
		}
		close(jobs)
		wg.Wait()
		if firstErr != nil {
			return nil, firstErr
		}
	}

	// 每日充值（剔除黑名单，来自已使用余额兑换码）。
	codes, err := s.fetchUsedBalanceCodes()
	if err != nil {
		return nil, err
	}
	rechargeByDay := make(map[string]float64)
	for _, c := range codes {
		if c.UsedBy != nil && blackIDs[*c.UsedBy] {
			continue
		}
		if c.UsedAt == nil || *c.UsedAt == "" {
			continue
		}
		cd, ok := s.parseDate(*c.UsedAt)
		if !ok {
			continue
		}
		key := cd.Format(dateLayout)
		if _, ok := unionSet[key]; !ok {
			continue
		}
		rechargeByDay[key] += c.Value
	}

	// 当月累计计费。
	cumBilling := 0.0
	for _, d := range monthDays {
		key := d.Format(dateLayout)
		cumBilling += billingByDay[key]
		out.MonthBilling = append(out.MonthBilling, DayValueF{Date: key, Value: cumBilling})
	}

	// 近 30 天残留余额：以当前余额为终点、按每日「充值-计费」净变动回推（仅窗口终点为今天时有意义）。
	now := time.Now().In(s.loc)
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, s.loc)
	if len(last30) > 0 && last30[len(last30)-1].Equal(todayStart) {
		net := make([]float64, len(last30))
		for i, d := range last30 {
			key := d.Format(dateLayout)
			net[i] = rechargeByDay[key] - billingByDay[key]
		}
		balances := make([]float64, len(last30))
		balances[len(last30)-1] = currentBalance
		for i := len(last30) - 2; i >= 0; i-- {
			balances[i] = balances[i+1] - net[i+1]
		}
		for i, d := range last30 {
			out.Balance30 = append(out.Balance30, DayValueF{Date: d.Format(dateLayout), Value: balances[i]})
		}
	}
	return out, nil
}
