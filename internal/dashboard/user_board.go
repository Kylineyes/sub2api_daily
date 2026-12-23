package dashboard

import (
	"fmt"
	"sort"
	"sync"
	"time"
)

// Board 计算指定日期（YYYY-MM-DD）的「用户变更」看板数据。
func (s *Service) Board(date string) (*Board, error) {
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
	usage, err := s.fetchUsage(date)
	if err != nil {
		return nil, err
	}
	return s.computeUserBoard(day, users, usage), nil
}

// computeUserBoard 由用户与用量明细计算用户变更指标。
func (s *Service) computeUserBoard(day time.Time, users []apiUser, usage []apiUsage) *Board {
	board := &Board{Date: day.Format(dateLayout)}
	userEmail := make(map[int64]string, len(users))
	for _, u := range users {
		userEmail[u.ID] = u.Email
		cd, ok := s.parseDate(u.CreatedAt)
		if !ok {
			continue
		}
		if !cd.After(day) {
			board.TotalUsers++
		}
		if cd.Equal(day) {
			board.NewUsers++
		}
	}

	spend := make(map[int64]float64)
	for _, r := range usage {
		if s.cfg.IsBlacklisted(r.UserID, userEmail[r.UserID]) {
			continue
		}
		spend[r.UserID] += r.ActualCost
	}
	for _, v := range spend {
		if v >= payingUserThreshold {
			board.PayingUsers++
		}
	}

	var suspicious []SuspiciousUser
	for _, u := range users {
		if u.Status != userStatusActive || u.Role == userRoleAdmin {
			continue
		}
		if u.TotalRecharged != 0 {
			continue
		}
		if s.cfg.IsBlacklisted(u.ID, u.Email) {
			continue
		}
		if s.cfg.IsWhitelistedEmailSuffix(u.Email) {
			continue
		}
		if !s.activitySuspicious(u) {
			continue
		}
		suspicious = append(suspicious, SuspiciousUser{
			UserID:    u.ID,
			Account:   firstNonEmpty(u.Email, u.Username),
			CreatedAt: u.CreatedAt,
		})
	}
	board.SuspiciousTotal = len(suspicious)
	sort.Slice(suspicious, func(i, j int) bool {
		return suspicious[i].CreatedAt > suspicious[j].CreatedAt
	})
	if len(suspicious) > suspicionLimit {
		suspicious = suspicious[:suspicionLimit]
	}
	board.Suspicious = suspicious
	return board
}

// UserTrends 计算「用户变更」面板近 30 天趋势：每日累计总用户数 + 每日消费用户数。
// 窗口为所选日期（含）向前 30 天；每日消费用户数按「按用户拆分」聚合逐日统计（并发），结果缓存 trendCacheTTL。
func (s *Service) UserTrends(date string) (*UserTrend, error) {
	day, err := s.parseDay(date)
	if err != nil {
		return nil, err
	}
	days := s.lastNDays(day, 30)
	endKey := day.Format(dateLayout)
	if len(days) > 0 {
		endKey = days[len(days)-1].Format(dateLayout)
	}
	cacheKey := "u30:" + endKey
	s.cacheMu.Lock()
	if e, ok := s.utrendC[cacheKey]; ok && e.item != nil && time.Now().Before(e.exp) {
		cached := e.item
		s.cacheMu.Unlock()
		return cached, nil
	}
	s.cacheMu.Unlock()

	if err := s.ensureLogin(); err != nil {
		return nil, fmt.Errorf("登录失败: %w", err)
	}
	users, err := s.fetchUsers()
	if err != nil {
		return nil, err
	}
	out := &UserTrend{Date: day.Format(dateLayout)}

	createdDays := make([]time.Time, 0, len(users))
	for _, u := range users {
		if cd, ok := s.parseDate(u.CreatedAt); ok {
			createdDays = append(createdDays, cd)
		}
	}

	// 每日消费用户数：按天并发查询「按用户拆分」聚合结果。
	paying := make([]int, len(days))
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
					n, e := s.fetchPayingUserCount(days[i].Format(dateLayout))
					if e != nil {
						errMu.Lock()
						if firstErr == nil {
							firstErr = e
						}
						errMu.Unlock()
						continue
					}
					paying[i] = n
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

	for i, d := range days {
		key := d.Format(dateLayout)
		total := 0
		for _, cd := range createdDays {
			if !cd.After(d) {
				total++
			}
		}
		out.TotalUsersSeries = append(out.TotalUsersSeries, DayValue{Date: key, Value: total})
		out.PayingUsersSeries = append(out.PayingUsersSeries, DayValue{Date: key, Value: paying[i]})
	}

	s.cacheMu.Lock()
	s.utrendC[cacheKey] = utrendCacheEntry{item: out, exp: time.Now().Add(trendCacheTTL)}
	s.cacheMu.Unlock()
	return out, nil
}

// activitySuspicious 判断用户是否「无活跃或仅注册当天活跃」。
func (s *Service) activitySuspicious(u apiUser) bool {
	if u.LastActiveAt == nil || *u.LastActiveAt == "" {
		return true
	}
	la, ok := s.parseDate(*u.LastActiveAt)
	if !ok {
		return true
	}
	cd, ok := s.parseDate(u.CreatedAt)
	if !ok {
		return false
	}
	return la.Equal(cd)
}
