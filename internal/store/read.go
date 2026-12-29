package store

import "database/sql"

// DailyForDate 取某天的日汇总；不存在返回 ok=false。
func (d *DB) DailyForDate(date string) (DailyRow, bool, error) {
	var r DailyRow
	err := d.sql.QueryRow(`SELECT
period_date,requests,input_tokens,output_tokens,cache_creation_tokens,cache_read_tokens,
total_tokens,actual_cost,new_users,paying_users,total_users,recharge,balance_total
FROM daily_metrics WHERE period_date = ?`, date).Scan(
		&r.PeriodDate, &r.Requests, &r.InputTokens, &r.OutputTokens, &r.CacheCreationTokens, &r.CacheReadTokens,
		&r.TotalTokens, &r.ActualCost, &r.NewUsers, &r.PayingUsers, &r.TotalUsers, &r.Recharge, &r.BalanceTotal)
	if err == sql.ErrNoRows {
		return DailyRow{}, false, nil
	}
	if err != nil {
		return DailyRow{}, false, err
	}
	return r, true, nil
}

// DailyRange 取 [startDate,endDate]（含）的日汇总，按日期升序。
func (d *DB) DailyRange(startDate, endDate string) ([]DailyRow, error) {
	rows, err := d.sql.Query(`SELECT
period_date,requests,input_tokens,output_tokens,cache_creation_tokens,cache_read_tokens,
total_tokens,actual_cost,new_users,paying_users,total_users,recharge,balance_total
FROM daily_metrics
WHERE period_date >= ? AND period_date <= ? ORDER BY period_date ASC`, startDate, endDate)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]DailyRow, 0)
	for rows.Next() {
		var r DailyRow
		if err := rows.Scan(&r.PeriodDate, &r.Requests, &r.InputTokens, &r.OutputTokens, &r.CacheCreationTokens,
			&r.CacheReadTokens, &r.TotalTokens, &r.ActualCost, &r.NewUsers, &r.PayingUsers, &r.TotalUsers,
			&r.Recharge, &r.BalanceTotal); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// UsersForDate 取某天的逐用户快照。
func (d *DB) UsersForDate(date string) ([]UserDayRow, error) {
	rows, err := d.sql.Query(`SELECT
period_date,user_id,email,username,role,status,total_recharged,balance,
created_at,last_active_at,day_cost,day_tokens,is_new
FROM user_daily WHERE period_date = ?`, date)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]UserDayRow, 0)
	for rows.Next() {
		var r UserDayRow
		var la sql.NullString
		if err := rows.Scan(&r.PeriodDate, &r.UserID, &r.Email, &r.Username, &r.Role, &r.Status,
			&r.TotalRecharged, &r.Balance, &r.CreatedAt, &la, &r.DayCost, &r.DayTokens, &r.IsNew); err != nil {
			return nil, err
		}
		if la.Valid {
			r.LastActiveAt = la.String
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// ModelDailyForDate 取某天的分模型日汇总（按计费金额降序）。
func (d *DB) ModelDailyForDate(date string) ([]ModelDayRow, error) {
	rows, err := d.sql.Query(`SELECT
period_date,model,requests,tokens,actual_cost
FROM model_daily WHERE period_date = ? ORDER BY actual_cost DESC`, date)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]ModelDayRow, 0)
	for rows.Next() {
		var r ModelDayRow
		if err := rows.Scan(&r.PeriodDate, &r.Model, &r.Requests, &r.Tokens, &r.ActualCost); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// HourlyForDay 取某天的逐小时汇总，按小时升序。
func (d *DB) HourlyForDay(day string) ([]HourlyRow, error) {
	rows, err := d.sql.Query(`SELECT
period_start,requests,input_tokens,output_tokens,cache_creation_tokens,cache_read_tokens,
total_tokens,actual_cost,recharge
FROM hourly_metrics WHERE substr(period_start,1,10) = ? ORDER BY period_start ASC`, day)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]HourlyRow, 0)
	for rows.Next() {
		var r HourlyRow
		if err := rows.Scan(&r.PeriodStart, &r.Requests, &r.InputTokens, &r.OutputTokens, &r.CacheCreationTokens,
			&r.CacheReadTokens, &r.TotalTokens, &r.ActualCost, &r.Recharge); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// ModelHourlyForDay 取某天的分模型小时明细。
func (d *DB) ModelHourlyForDay(day string) ([]ModelHourRow, error) {
	rows, err := d.sql.Query(`SELECT
period_start,model,requests,tokens,actual_cost
FROM model_hourly WHERE substr(period_start,1,10) = ? ORDER BY period_start ASC`, day)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]ModelHourRow, 0)
	for rows.Next() {
		var r ModelHourRow
		if err := rows.Scan(&r.PeriodStart, &r.Model, &r.Requests, &r.Tokens, &r.ActualCost); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}
