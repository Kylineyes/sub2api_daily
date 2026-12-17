package dashboard

import (
	"fmt"
	"sort"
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
