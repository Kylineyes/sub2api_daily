package dashboard

import (
	"fmt"
	"time"
)

// AmountBoard 计算「金额变更」看板数据（全部指标剔除黑名单用户）。
func (s *Service) AmountBoard(date string) (*AmountBoard, error) {
	day, err := s.parseDay(date)
	if err != nil {
		return nil, err
	}
	if err := s.ensureLogin(); err != nil {
		return nil, fmt.Errorf("登录失败: %w", err)
	}
	monthStart := time.Date(day.Year(), day.Month(), 1, 0, 0, 0, 0, s.loc)
	users, err := s.fetchUsers()
	if err != nil {
		return nil, err
	}
	blackIDs := make(IDSet)
	var blackUsers []apiUser
	for _, u := range users {
		if s.cfg.IsBlacklisted(u.ID, u.Email) {
			blackIDs[u.ID] = true
			blackUsers = append(blackUsers, u)
		}
	}

	totalDay, err := s.usageTotals(date, date)
	if err != nil {
		return nil, err
	}
	totalMonth, err := s.usageTotals(monthStart.Format(dateLayout), date)
	if err != nil {
		return nil, err
	}
	blackDay, blackMonth, err := s.blacklistedUsage(blackUsers, day, monthStart)
	if err != nil {
		return nil, err
	}
	dayBilling := totalDay - blackDay
	monthBilling := totalMonth - blackMonth
	if dayBilling < 0 {
		dayBilling = 0
	}
	if monthBilling < 0 {
		monthBilling = 0
	}

	codes, err := s.fetchUsedBalanceCodes()
	if err != nil {
		return nil, err
	}
	return s.computeAmountBoard(day, users, dayBilling, monthBilling, codes, blackIDs), nil
}

// computeAmountBoard 由用户、计费与兑换码计算金额看板。
func (s *Service) computeAmountBoard(
	day time.Time,
	users []apiUser,
	dayBilling, monthBilling float64,
	codes []apiRedeemCode,
	blackIDs IDSet,
) *AmountBoard {
	monthStart := time.Date(day.Year(), day.Month(), 1, 0, 0, 0, 0, s.loc)
	board := &AmountBoard{
		Date:         day.Format(dateLayout),
		DayBilling:   dayBilling,
		MonthBilling: monthBilling,
	}
	for _, u := range users {
		if s.cfg.IsBlacklisted(u.ID, u.Email) {
			continue
		}
		board.UserBalanceTotal += u.Balance
	}
	for _, c := range codes {
		if c.UsedBy != nil && blackIDs[*c.UsedBy] {
			continue
		}
		if c.UsedAt == nil || *c.UsedAt == "" {
			continue
		}
		cd, ok := s.parseDate(*c.UsedAt)
		if !ok || cd.After(day) {
			continue
		}
		if !cd.Before(monthStart) {
			board.MonthRecharge += c.Value
		}
		if cd.Equal(day) {
			board.DayRecharge += c.Value
		}
	}
	return board
}
