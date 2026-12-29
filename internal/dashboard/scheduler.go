package dashboard

import (
	"context"
	"fmt"
	"log"
	"time"
)

// 轮询与清理的分钟点：采集在每小时的 :05 与 :35 各一次；清理在 :15。
const (
	pollMinute    = 5
	pollMinute2   = 35
	cleanupMinute = 15
)

// 采集重试参数（避免魔法数字）。
const (
	// collectRetryAttempts 是单次采集失败后的最大尝试次数（含首次）。
	collectRetryAttempts = 3
	// collectRetryBackoff 是采集重试的退避基数（按次数线性递增）。
	collectRetryBackoff = time.Second
)

// StartBackground 启动定时轮询与历史清理（若配置启用）。
func (s *Service) StartBackground(ctx context.Context) {
	if !s.cfg.PollingOn() {
		log.Printf("定时轮询未启用（polling_enabled=false）")
		return
	}
	go s.pollLoop(ctx)
	go s.cleanupLoop(ctx)
	log.Printf("定时轮询已启用：每小时 :%02d 与 :%02d 采集，:%02d 清理历史（保留 %d 天）",
		pollMinute, pollMinute2, cleanupMinute, s.cfg.RetentionDays)
}

// nextAt 返回严格晚于 t 的下一个“小时:minute”时刻。
func nextAt(t time.Time, minute int) time.Time {
	c := time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), minute, 0, 0, t.Location())
	if !c.After(t) {
		c = c.Add(time.Hour)
	}
	return c
}

// nextPoll 返回严格晚于 t 的下一个采集时刻（:05 或 :35）。
func nextPoll(t time.Time) time.Time {
	best := nextAt(t, pollMinute)
	if n := nextAt(t, pollMinute2); n.Before(best) {
		best = n
	}
	return best
}

// pollLoop 每到 :05 与 :35 各触发一次采集。
func (s *Service) pollLoop(ctx context.Context) {
	for {
		now := time.Now().In(s.loc)
		next := nextPoll(now)
		select {
		case <-ctx.Done():
			return
		case <-time.After(next.Sub(now)):
		}
		s.runScheduledPoll(time.Now().In(s.loc))
	}
}

// cleanupLoop 每到 :15 删除超过保留天数的历史数据。
func (s *Service) cleanupLoop(ctx context.Context) {
	for {
		now := time.Now().In(s.loc)
		next := nextAt(now, cleanupMinute)
		select {
		case <-ctx.Done():
			return
		case <-time.After(next.Sub(now)):
		}
		cutoff := s.startOfDay(time.Now().In(s.loc)).AddDate(0, 0, -s.cfg.RetentionDays).Format(dateLayout)
		if err := s.db.DeleteBefore(cutoff); err != nil {
			log.Printf("清理历史数据失败: %v", err)
		} else {
			log.Printf("已清理早于 %s 的指标数据", cutoff)
		}
	}
}

// runScheduledPoll：00:05 采集前一天整天；其余（含 00:35、各 :05/:35）采集/刷新当天。
func (s *Service) runScheduledPoll(now time.Time) {
	if now.Hour() == 0 && now.Minute() < 30 {
		target := s.startOfDay(now).AddDate(0, 0, -1)
		if err := s.retryCollect("day:"+target.Format(dateLayout), func() error { return s.CollectDay(target) }); err != nil {
			log.Printf("采集前一天(%s)失败: %v", target.Format(dateLayout), err)
		} else {
			log.Printf("已采集前一天(%s)指标", target.Format(dateLayout))
		}
		return
	}
	// 采“上一小时”并顺带刷新“当天日级”：CollectDay(今天) 会重算今天到当前为止的全部小时
	// （含上一小时）与日级表（daily/model_daily/user_daily），无需额外拉取。
	today := s.startOfDay(now)
	if err := s.retryCollect("today:"+today.Format(dateLayout), func() error { return s.CollectDay(today) }); err != nil {
		log.Printf("采集当天(%s)失败: %v", today.Format(dateLayout), err)
	} else {
		log.Printf("已采集当天(%s)指标（含上一小时与日级刷新）", today.Format(dateLayout))
	}
}

// retryCollect 失败重试（最多 collectRetryAttempts 次，递增退避），并记录重试日志。
func (s *Service) retryCollect(name string, fn func() error) error {
	var err error
	for attempt := 1; attempt <= collectRetryAttempts; attempt++ {
		if err = fn(); err == nil {
			if attempt > 1 {
				log.Printf("[%s] 第 %d 次重试成功", name, attempt)
			}
			return nil
		}
		log.Printf("[%s] 第 %d 次采集失败: %v", name, attempt, err)
		time.Sleep(time.Duration(attempt) * collectRetryBackoff)
	}
	return err
}

// StartRebuild 异步重算所选日期整天（含当天各小时）；若该日已在重算则返回 false。
func (s *Service) StartRebuild(date string) bool {
	day, err := s.parseDay(date)
	if err != nil {
		return false
	}
	key := day.Format(dateLayout)
	s.rebuildMu.Lock()
	if s.rebuildSt[key] == "running" {
		s.rebuildMu.Unlock()
		return false
	}
	s.rebuildSt[key] = "running"
	s.rebuildMu.Unlock()

	go func() {
		err := s.retryCollect("rebuild:"+key, func() error { return s.CollectDay(day) })
		s.rebuildMu.Lock()
		if err != nil {
			s.rebuildSt[key] = "error"
		} else {
			s.rebuildSt[key] = "done"
		}
		s.rebuildMu.Unlock()
		log.Printf("数据重刷(%s)结束，err=%v", key, err)
	}()
	return true
}

// RebuildStatus 返回某日重刷状态：idle/running/done/error。
func (s *Service) RebuildStatus(date string) string {
	s.rebuildMu.Lock()
	defer s.rebuildMu.Unlock()
	if v, ok := s.rebuildSt[date]; ok {
		return v
	}
	return "idle"
}

// RunCLIPoll 执行命令行补拉：day 非空按整天；否则按小时区间 [from,to]（形如 2026-12-24T13）。
func (s *Service) RunCLIPoll(day, from, to string) error {
	if day != "" {
		d, err := s.parseDay(day)
		if err != nil {
			return err
		}
		return s.retryCollect("cli-day:"+day, func() error { return s.CollectDay(d) })
	}
	f, err := time.ParseInLocation("2006-01-02T15", from, s.loc)
	if err != nil {
		return fmt.Errorf("--from 需形如 2026-12-24T13: %w", err)
	}
	t, err := time.ParseInLocation("2006-01-02T15", to, s.loc)
	if err != nil {
		return fmt.Errorf("--to 需形如 2026-12-24T18: %w", err)
	}
	startDay := s.startOfDay(f)
	endDay := s.startOfDay(t)
	for d := startDay; !d.After(endDay); d = d.AddDate(0, 0, 1) {
		dd := d
		if err := s.retryCollect("cli-day:"+dd.Format(dateLayout), func() error { return s.CollectDay(dd) }); err != nil {
			return err
		}
	}
	return nil
}
