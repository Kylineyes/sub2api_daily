package dashboard

import (
	"fmt"
	"sort"
	"time"
)

// ModelTrends 计算当日实际计费金额 topN 模型的逐小时累计序列（不剔除黑名单）。
func (s *Service) ModelTrends(date string) (*ModelTrends, error) {
	day, err := s.parseDay(date)
	if err != nil {
		return nil, err
	}
	if err := s.ensureLogin(); err != nil {
		return nil, fmt.Errorf("登录失败: %w", err)
	}
	usage, err := s.fetchUsage(date)
	if err != nil {
		return nil, err
	}

	aggs := make(map[string]*modelHourAgg)
	for _, u := range usage {
		if u.Model == "" {
			continue
		}
		hour, ok := s.hourOf(u.CreatedAt)
		if !ok {
			continue
		}
		tokens := u.InputTokens + u.OutputTokens + u.CacheCreationTokens + u.CacheReadTokens
		agg := aggs[u.Model]
		if agg == nil {
			agg = &modelHourAgg{}
			aggs[u.Model] = agg
		}
		agg.totalTokens += tokens
		agg.totalCost += u.ActualCost
		agg.requests[hour]++
		agg.tokens[hour] += tokens
		agg.cost[hour] += u.ActualCost
	}

	names := rankModelsByCost(aggs)

	out := &ModelTrends{
		Date:   day.Format(dateLayout),
		Cutoff: s.trendCutoff(day),
	}
	for _, name := range names {
		a := aggs[name]
		series := ModelTrendSeries{
			Model:      name,
			Requests:   make([]int64, hoursPerDay),
			Tokens:     make([]int64, hoursPerDay),
			ActualCost: make([]float64, hoursPerDay),
		}
		var cr int64
		var ct int64
		var cc float64
		for h := 0; h < hoursPerDay; h++ {
			cr += a.requests[h]
			ct += a.tokens[h]
			cc += a.cost[h]
			series.Requests[h] = cr
			series.Tokens[h] = ct
			series.ActualCost[h] = cc
		}
		out.Models = append(out.Models, name)
		out.Series = append(out.Series, series)
	}
	return out, nil
}

// rankModelsByCost 按当日实际计费金额降序返回模型名（金额相同按名称升序），最多 topLimit 个。
// 与「当天消费Top·模型Top3」同一选择口径；仅决定折线图展示哪些模型。
func rankModelsByCost(aggs map[string]*modelHourAgg) []string {
	type ranked struct {
		model string
		cost  float64
	}
	list := make([]ranked, 0, len(aggs))
	for m, a := range aggs {
		list = append(list, ranked{model: m, cost: a.totalCost})
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].cost != list[j].cost {
			return list[i].cost > list[j].cost
		}
		return list[i].model < list[j].model
	})
	if len(list) > topLimit {
		list = list[:topLimit]
	}
	names := make([]string, len(list))
	for i, r := range list {
		names[i] = r.model
	}
	return names
}

// trendCutoff 返回序列应展示到的最后小时：过去=23，今天=当前小时，未来=-1。
func (s *Service) trendCutoff(day time.Time) int {
	today := time.Now().In(s.loc)
	todayStart := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, s.loc)
	switch {
	case day.After(todayStart):
		return cutoffNoData
	case day.Equal(todayStart):
		return today.Hour()
	default:
		return hoursPerDay - 1
	}
}

// hourOf 返回 RFC3339 时间在本地时区的小时序号。
func (s *Service) hourOf(raw string) (int, bool) {
	if raw == "" {
		return 0, false
	}
	ts, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return 0, false
	}
	return ts.In(s.loc).Hour(), true
}
