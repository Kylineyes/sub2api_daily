package store

import "database/sql"

const upsertHourlySQL = `INSERT INTO hourly_metrics
(period_start,requests,input_tokens,output_tokens,cache_creation_tokens,cache_read_tokens,
total_tokens,actual_cost,recharge,updated_at)
VALUES (?,?,?,?,?,?,?,?,?,datetime('now'))
ON CONFLICT(period_start) DO UPDATE SET
  requests=excluded.requests, input_tokens=excluded.input_tokens, output_tokens=excluded.output_tokens,
  cache_creation_tokens=excluded.cache_creation_tokens, cache_read_tokens=excluded.cache_read_tokens,
  total_tokens=excluded.total_tokens, actual_cost=excluded.actual_cost, recharge=excluded.recharge,
  updated_at=datetime('now')`

const upsertDailySQL = `INSERT INTO daily_metrics
(period_date,requests,input_tokens,output_tokens,cache_creation_tokens,cache_read_tokens,
total_tokens,actual_cost,new_users,paying_users,total_users,recharge,balance_total,updated_at)
VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,datetime('now'))
ON CONFLICT(period_date) DO UPDATE SET
  requests=excluded.requests, input_tokens=excluded.input_tokens, output_tokens=excluded.output_tokens,
  cache_creation_tokens=excluded.cache_creation_tokens, cache_read_tokens=excluded.cache_read_tokens,
  total_tokens=excluded.total_tokens, actual_cost=excluded.actual_cost, new_users=excluded.new_users,
  paying_users=excluded.paying_users, total_users=excluded.total_users, recharge=excluded.recharge,
  balance_total=excluded.balance_total, updated_at=datetime('now')`

// SaveHour 幂等写入单小时汇总与其分模型明细。
func (d *DB) SaveHour(h HourlyRow, models []ModelHourRow) error {
	tx, err := d.sql.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := upsertHourly(tx, h); err != nil {
		return err
	}
	if _, err := tx.Exec("DELETE FROM model_hourly WHERE period_start = ?", h.PeriodStart); err != nil {
		return err
	}
	for _, m := range models {
		if _, err := tx.Exec(
			"INSERT INTO model_hourly(period_start,model,requests,tokens,actual_cost) VALUES(?,?,?,?,?)",
			m.PeriodStart, m.Model, m.Requests, m.Tokens, m.ActualCost); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// SaveDay 写入日汇总、分模型日、逐用户日快照（先删同日旧数据，再插入，保证一致）。
func (d *DB) SaveDay(drow DailyRow, models []ModelDayRow, users []UserDayRow) error {
	tx, err := d.sql.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(upsertDailySQL, drow.PeriodDate, drow.Requests, drow.InputTokens, drow.OutputTokens,
		drow.CacheCreationTokens, drow.CacheReadTokens, drow.TotalTokens, drow.ActualCost, drow.NewUsers,
		drow.PayingUsers, drow.TotalUsers, drow.Recharge, drow.BalanceTotal); err != nil {
		return err
	}
	if _, err := tx.Exec("DELETE FROM model_daily WHERE period_date = ?", drow.PeriodDate); err != nil {
		return err
	}
	for _, m := range models {
		if _, err := tx.Exec(
			"INSERT INTO model_daily(period_date,model,requests,tokens,actual_cost) VALUES(?,?,?,?,?)",
			m.PeriodDate, m.Model, m.Requests, m.Tokens, m.ActualCost); err != nil {
			return err
		}
	}
	if _, err := tx.Exec("DELETE FROM user_daily WHERE period_date = ?", drow.PeriodDate); err != nil {
		return err
	}
	for _, u := range users {
		if _, err := tx.Exec(`INSERT INTO user_daily
(period_date,user_id,email,username,role,status,total_recharged,balance,created_at,
last_active_at,day_cost,day_tokens,is_new)
VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?)`,
			u.PeriodDate, u.UserID, u.Email, u.Username, u.Role, u.Status, u.TotalRecharged, u.Balance,
			u.CreatedAt, nullIfEmpty(u.LastActiveAt), u.DayCost, u.DayTokens, u.IsNew); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// SaveDayHours 用给定小时行整体替换某一天的所有小时数据。
func (d *DB) SaveDayHours(day string, hours []HourlyRow, modelHours []ModelHourRow) error {
	tx, err := d.sql.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec("DELETE FROM hourly_metrics WHERE substr(period_start,1,10) = ?", day); err != nil {
		return err
	}
	if _, err := tx.Exec("DELETE FROM model_hourly WHERE substr(period_start,1,10) = ?", day); err != nil {
		return err
	}
	for _, h := range hours {
		if err := upsertHourly(tx, h); err != nil {
			return err
		}
	}
	for _, m := range modelHours {
		if _, err := tx.Exec(
			"INSERT INTO model_hourly(period_start,model,requests,tokens,actual_cost) VALUES(?,?,?,?,?)",
			m.PeriodStart, m.Model, m.Requests, m.Tokens, m.ActualCost); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func upsertHourly(tx *sql.Tx, h HourlyRow) error {
	_, err := tx.Exec(upsertHourlySQL, h.PeriodStart, h.Requests, h.InputTokens, h.OutputTokens,
		h.CacheCreationTokens, h.CacheReadTokens, h.TotalTokens, h.ActualCost, h.Recharge)
	return err
}

func nullIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}
