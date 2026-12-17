package dashboard

import (
	"fmt"
	"sort"
)

// userAgg 是单用户计费与 token 的聚合中间值。
type userAgg struct {
	cost   float64
	tokens int64
}

// userCost 是排序用的用户计费行。
type userCost struct {
	userID int64
	cost   float64
	tokens int64
}

// ConsumptionTop 计算当日计费金额 topN 的模型与用户（剔除黑名单）。
func (s *Service) ConsumptionTop(date string) (*ConsumptionTop, error) {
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

	userEmail := make(map[int64]string, len(users))
	for _, u := range users {
		userEmail[u.ID] = u.Email
	}
	modelAgg := make(map[string]*TopModel)
	userAggMap := make(map[int64]*userAgg)
	for _, u := range usage {
		if s.cfg.IsBlacklisted(u.UserID, userEmail[u.UserID]) {
			continue
		}
		tokens := u.InputTokens + u.OutputTokens + u.CacheCreationTokens + u.CacheReadTokens
		m := modelAgg[u.Model]
		if m == nil {
			m = &TopModel{Model: u.Model}
			modelAgg[u.Model] = m
		}
		m.Tokens += tokens
		m.ActualCost += u.ActualCost
		ua := userAggMap[u.UserID]
		if ua == nil {
			ua = &userAgg{}
			userAggMap[u.UserID] = ua
		}
		ua.cost += u.ActualCost
		ua.tokens += tokens
	}

	models := make([]TopModel, 0, len(modelAgg))
	for _, m := range modelAgg {
		if m.Model == "" {
			continue
		}
		models = append(models, *m)
	}
	sort.Slice(models, func(i, j int) bool {
		if models[i].ActualCost != models[j].ActualCost {
			return models[i].ActualCost > models[j].ActualCost
		}
		return models[i].Model < models[j].Model
	})
	if len(models) > topLimit {
		models = models[:topLimit]
	}

	var userList []userCost
	for id, a := range userAggMap {
		userList = append(userList, userCost{userID: id, cost: a.cost, tokens: a.tokens})
	}
	sort.Slice(userList, func(i, j int) bool {
		if userList[i].cost != userList[j].cost {
			return userList[i].cost > userList[j].cost
		}
		return userList[i].userID < userList[j].userID
	})
	if len(userList) > topLimit {
		userList = userList[:topLimit]
	}

	out := &ConsumptionTop{Date: day.Format(dateLayout), Models: models}
	for _, uc := range userList {
		out.Users = append(out.Users, TopUser{
			UserID:     uc.userID,
			Email:      userEmail[uc.userID],
			ActualCost: uc.cost,
			Tokens:     uc.tokens,
		})
	}
	return out, nil
}
