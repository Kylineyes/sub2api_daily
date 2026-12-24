// Package store 提供基于 SQLite 的指标沉淀读写。
package store

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

// DB 是 SQLite 数据库句柄。
type DB struct {
	sql *sql.DB
}

// HourlyRow 是小时全站汇总行。
type HourlyRow struct {
	PeriodStart         string
	Requests            int64
	InputTokens         int64
	OutputTokens        int64
	CacheCreationTokens int64
	CacheReadTokens     int64
	TotalTokens         int64
	ActualCost          float64
	Recharge            float64
}

// ModelHourRow 是分模型小时明细行。
type ModelHourRow struct {
	PeriodStart string
	Model       string
	Requests    int64
	Tokens      int64
	ActualCost  float64
}

// DailyRow 是日全站汇总行。
type DailyRow struct {
	PeriodDate          string
	Requests            int64
	InputTokens         int64
	OutputTokens        int64
	CacheCreationTokens int64
	CacheReadTokens     int64
	TotalTokens         int64
	ActualCost          float64
	NewUsers            int64
	PayingUsers         int64
	TotalUsers          int64
	Recharge            float64
	BalanceTotal        float64
}

// ModelDayRow 是分模型日汇总行。
type ModelDayRow struct {
	PeriodDate string
	Model      string
	Requests   int64
	Tokens     int64
	ActualCost float64
}

// UserDayRow 是逐用户日快照行。
type UserDayRow struct {
	PeriodDate     string
	UserID         int64
	Email          string
	Username       string
	Role           string
	Status         string
	TotalRecharged float64
	Balance        float64
	CreatedAt      string
	LastActiveAt   string
	DayCost        float64
	DayTokens      int64
	IsNew          int
}

const schemaDDL = `
CREATE TABLE IF NOT EXISTS hourly_metrics (
  period_start          TEXT    NOT NULL PRIMARY KEY,
  requests              INTEGER NOT NULL DEFAULT 0,
  input_tokens          INTEGER NOT NULL DEFAULT 0,
  output_tokens         INTEGER NOT NULL DEFAULT 0,
  cache_creation_tokens INTEGER NOT NULL DEFAULT 0,
  cache_read_tokens     INTEGER NOT NULL DEFAULT 0,
  total_tokens          INTEGER NOT NULL DEFAULT 0,
  actual_cost           REAL    NOT NULL DEFAULT 0,
  recharge              REAL    NOT NULL DEFAULT 0,
  updated_at            TEXT    NOT NULL DEFAULT (datetime('now'))
);
CREATE TABLE IF NOT EXISTS model_hourly (
  period_start TEXT    NOT NULL,
  model        TEXT    NOT NULL,
  requests     INTEGER NOT NULL DEFAULT 0,
  tokens       INTEGER NOT NULL DEFAULT 0,
  actual_cost  REAL    NOT NULL DEFAULT 0,
  PRIMARY KEY (period_start, model)
);
CREATE TABLE IF NOT EXISTS daily_metrics (
  period_date           TEXT    NOT NULL PRIMARY KEY,
  requests              INTEGER NOT NULL DEFAULT 0,
  input_tokens          INTEGER NOT NULL DEFAULT 0,
  output_tokens         INTEGER NOT NULL DEFAULT 0,
  cache_creation_tokens INTEGER NOT NULL DEFAULT 0,
  cache_read_tokens     INTEGER NOT NULL DEFAULT 0,
  total_tokens          INTEGER NOT NULL DEFAULT 0,
  actual_cost           REAL    NOT NULL DEFAULT 0,
  new_users             INTEGER NOT NULL DEFAULT 0,
  paying_users          INTEGER NOT NULL DEFAULT 0,
  total_users           INTEGER NOT NULL DEFAULT 0,
  recharge              REAL    NOT NULL DEFAULT 0,
  balance_total         REAL    NOT NULL DEFAULT 0,
  updated_at            TEXT    NOT NULL DEFAULT (datetime('now'))
);
CREATE TABLE IF NOT EXISTS model_daily (
  period_date TEXT    NOT NULL,
  model       TEXT    NOT NULL,
  requests    INTEGER NOT NULL DEFAULT 0,
  tokens      INTEGER NOT NULL DEFAULT 0,
  actual_cost REAL    NOT NULL DEFAULT 0,
  PRIMARY KEY (period_date, model)
);
CREATE TABLE IF NOT EXISTS user_daily (
  period_date     TEXT    NOT NULL,
  user_id         INTEGER NOT NULL,
  email           TEXT    NOT NULL DEFAULT '',
  username        TEXT    NOT NULL DEFAULT '',
  role            TEXT    NOT NULL DEFAULT '',
  status          TEXT    NOT NULL DEFAULT '',
  total_recharged REAL    NOT NULL DEFAULT 0,
  balance         REAL    NOT NULL DEFAULT 0,
  created_at      TEXT    NOT NULL DEFAULT '',
  last_active_at  TEXT,
  day_cost        REAL    NOT NULL DEFAULT 0,
  day_tokens      INTEGER NOT NULL DEFAULT 0,
  is_new          INTEGER NOT NULL DEFAULT 0,
  PRIMARY KEY (period_date, user_id)
);
CREATE INDEX IF NOT EXISTS idx_user_daily_cost ON user_daily (period_date, day_cost DESC);
CREATE INDEX IF NOT EXISTS idx_model_daily_cost ON model_daily (period_date, actual_cost DESC);
`

// Open 打开（或创建）数据库并完成建表。
func Open(path string) (*DB, error) {
	if dir := filepath.Dir(path); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, fmt.Errorf("创建数据库目录失败: %w", err)
		}
	}
	dsn := "file:" + path + "?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=synchronous(NORMAL)"
	sqlDB, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("打开数据库失败: %w", err)
	}
	sqlDB.SetMaxOpenConns(1)
	if _, err := sqlDB.Exec(schemaDDL); err != nil {
		sqlDB.Close()
		return nil, fmt.Errorf("初始化表结构失败: %w", err)
	}
	// 兼容旧库：hourly_metrics 增列 recharge（已存在则忽略报错）。
	_, _ = sqlDB.Exec("ALTER TABLE hourly_metrics ADD COLUMN recharge REAL NOT NULL DEFAULT 0")
	return &DB{sql: sqlDB}, nil
}

// Close 关闭数据库。
func (d *DB) Close() error {
	if d == nil || d.sql == nil {
		return nil
	}
	return d.sql.Close()
}

// DeleteBefore 删除早于 cutoffDate（YYYY-MM-DD）的指标数据。
func (d *DB) DeleteBefore(cutoffDate string) error {
	hourCut := cutoffDate + " 00:00:00"
	stmts := []struct {
		q    string
		args []any
	}{
		{"DELETE FROM hourly_metrics WHERE period_start < ?", []any{hourCut}},
		{"DELETE FROM model_hourly WHERE period_start < ?", []any{hourCut}},
		{"DELETE FROM daily_metrics WHERE period_date < ?", []any{cutoffDate}},
		{"DELETE FROM model_daily WHERE period_date < ?", []any{cutoffDate}},
		{"DELETE FROM user_daily WHERE period_date < ?", []any{cutoffDate}},
	}
	tx, err := d.sql.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, s := range stmts {
		if _, err := tx.Exec(s.q, s.args...); err != nil {
			return err
		}
	}
	return tx.Commit()
}
