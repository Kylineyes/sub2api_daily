package dashboard

import (
	"fmt"
	"sync"
	"time"
)

// AmountTrends 计算「金额变更」面板趋势：
// 当天逐小时累计计费、当月累计计费总金额、当月用户残留总金额（近似回推）。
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

	// 当月每日计费（剔除黑名单，按用户拆分逐日聚合，并发）。
	days := s.monthDays(day)
	billing := make([]float64, len(days))
	if len(days) > 0 {
		workers := 6
		if workers > len(days) {
			workers = len(days)
		}
		jobs := make(chan int)
		var wg sync.WaitGroup
		var errMu sync.Mutex
		var firstErr error
		for w := 0; w < workers; w++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for i := range jobs {
					_, b, e := s.fetchDayBreakdown(days[i].Format(dateLayout))
					if e != nil {
						errMu.Lock()
						if firstErr == nil {
							firstErr = e
						}
						errMu.Unlock()
						continue
					}
					billing[i] = b
				}
			}()
		}
		for i := range days {
			jobs <- i
		}
		close(jobs)
		wg.Wait()
		if firstErr != nil {
			return nil, firstErr
		}
	}

	// 当月每日充值（剔除黑名单，来自已使用余额兑换码）。
	codes, err := s.fetchUsedBalanceCodes()
	if err != nil {
		return nil, err
	}
	recharge := make(map[string]float64)
	for _, c := range codes {
		if c.UsedBy != nil && blackIDs[*c.UsedBy] {
			continue
		}
		if c.UsedAt == nil || *c.UsedAt == "" {
			continue
		}
		cd, ok := s.parseDate(*c.UsedAt)
		if !ok || cd.After(day) || cd.Before(days[0]) {
			continue
		}
		recharge[cd.Format(dateLayout)] += c.Value
	}

	// 当月累计计费；并按「充值-计费」净变动由当前余额回推每日残留余额（近似）。
	cumBilling := 0.0
	netByDay := make([]float64, len(days))
	for i, d := range days {
		key := d.Format(dateLayout)
		cumBilling += billing[i]
		out.MonthBilling = append(out.MonthBilling, DayValueF{Date: key, Value: cumBilling})
		netByDay[i] = recharge[key] - billing[i]
	}
	now := time.Now().In(s.loc)
	if day.Year() == now.Year() && day.Month() == now.Month() && len(days) > 0 {
		balances := make([]float64, len(days))
		balances[len(days)-1] = currentBalance
		for i := len(days) - 2; i >= 0; i-- {
			balances[i] = balances[i+1] - netByDay[i+1]
		}
		for i, d := range days {
			out.MonthBalance = append(out.MonthBalance, DayValueF{Date: d.Format(dateLayout), Value: balances[i]})
		}
	}
	return out, nil
}
