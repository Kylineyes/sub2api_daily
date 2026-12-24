package dashboard

// StoreModelTrends 从 SQLite 读取「当天额度请求趋势」。
func (s *Service) StoreModelTrends(date string) (*ModelTrends, error) {
	day, err := s.parseDay(date)
	if err != nil {
		return nil, err
	}
	ds := day.Format(dateLayout)
	out := &ModelTrends{Date: ds, Cutoff: s.trendCutoff(day)}

	md, err := s.db.ModelDailyForDate(ds)
	if err != nil {
		return nil, err
	}
	var top []string
	for i := 0; i < len(md) && i < topLimit; i++ {
		top = append(top, md[i].Model)
	}
	mh, err := s.db.ModelHourlyForDay(ds)
	if err != nil {
		return nil, err
	}
	type acc struct {
		tok, cost, req [hoursPerDay]float64
	}
	byModel := make(map[string]*acc)
	for _, r := range mh {
		hi := hourIndexFromKey(r.PeriodStart)
		if hi < 0 {
			continue
		}
		a := byModel[r.Model]
		if a == nil {
			a = &acc{}
			byModel[r.Model] = a
		}
		a.tok[hi] += float64(r.Tokens)
		a.cost[hi] += r.ActualCost
		a.req[hi] += float64(r.Requests)
	}
	for _, model := range top {
		a := byModel[model]
		if a == nil {
			a = &acc{}
		}
		series := ModelTrendSeries{
			Model:      model,
			Requests:   make([]int64, hoursPerDay),
			Tokens:     make([]int64, hoursPerDay),
			ActualCost: make([]float64, hoursPerDay),
		}
		var ct int64
		var cc float64
		var cr int64
		for h := 0; h < hoursPerDay; h++ {
			ct += int64(a.tok[h])
			cc += a.cost[h]
			cr += int64(a.req[h])
			series.Tokens[h] = ct
			series.ActualCost[h] = cc
			series.Requests[h] = cr
		}
		out.Models = append(out.Models, model)
		out.Series = append(out.Series, series)
	}
	return out, nil
}
