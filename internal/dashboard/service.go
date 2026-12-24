// Package dashboard 负责各看板的数据聚合与对外数据模型。
package dashboard

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"sync"
	"time"
	_ "time/tzdata"

	"sub2api_daily/internal/client"
	"sub2api_daily/internal/config"
	"sub2api_daily/internal/store"
)

// Service 聚合各看板数据，并缓存用户与用量明细。
type Service struct {
	cfg      *config.Config
	cli      *client.Client
	loc      *time.Location
	mu       sync.Mutex
	loggedIn bool

	cacheMu sync.Mutex
	usersC  usersCacheEntry
	usageC  map[string]usageCacheEntry
	utrendC map[string]utrendCacheEntry
	amtC    map[string]amountCacheEntry

	db        *store.DB
	lockMu    sync.Mutex
	locks     map[string]*sync.Mutex
	rebuildMu sync.Mutex
	rebuildSt map[string]string
	rebuildAt map[string]time.Time
}

// New 创建看板服务。
func New(cfg *config.Config) (*Service, error) {
	cli, err := client.New(cfg)
	if err != nil {
		return nil, err
	}
	loc, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		loc = time.FixedZone("CST", 8*3600)
	}
	db, err := store.Open(cfg.SQLitePath)
	if err != nil {
		return nil, err
	}
	return &Service{
		cfg:       cfg,
		cli:       cli,
		loc:       loc,
		usageC:    make(map[string]usageCacheEntry),
		utrendC:   make(map[string]utrendCacheEntry),
		amtC:      make(map[string]amountCacheEntry),
		db:        db,
		locks:     make(map[string]*sync.Mutex),
		rebuildSt: make(map[string]string),
		rebuildAt: make(map[string]time.Time),
	}, nil
}

// Close 关闭底层数据库。
func (s *Service) Close() {
	if s.db != nil {
		_ = s.db.Close()
	}
}

// ensureLogin 保证管理端已登录，并发调用安全。
func (s *Service) ensureLogin() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.loggedIn {
		return nil
	}
	if err := s.cli.Login(s.cfg.Account, s.cfg.Password); err != nil {
		return err
	}
	s.loggedIn = true
	return nil
}

// parseDay 将 YYYY-MM-DD 解析为本地时区的当日零点。
func (s *Service) parseDay(date string) (time.Time, error) {
	day, err := time.ParseInLocation(dateLayout, date, s.loc)
	if err != nil {
		return time.Time{}, fmt.Errorf("日期格式错误，应为 YYYY-MM-DD: %w", err)
	}
	return day, nil
}

// parseDate 将 RFC3339 时间归一到本地时区的日期零点。
func (s *Service) parseDate(raw string) (time.Time, bool) {
	if raw == "" {
		return time.Time{}, false
	}
	ts, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return time.Time{}, false
	}
	local := ts.In(s.loc)
	return time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, s.loc), true
}

// fetchUsers 拉取全量用户，带短时缓存。
func (s *Service) fetchUsers() ([]apiUser, error) {
	s.cacheMu.Lock()
	if s.usersC.items != nil && time.Now().Before(s.usersC.exp) {
		cached := s.usersC.items
		s.cacheMu.Unlock()
		return cached, nil
	}
	s.cacheMu.Unlock()

	items, err := s.cli.GetAllItems(apiPathAdminUsers, nil, boardPageSize)
	if err != nil {
		return nil, fmt.Errorf("拉取用户列表失败: %w", err)
	}
	out := make([]apiUser, 0, len(items))
	for _, raw := range items {
		var u apiUser
		if err := json.Unmarshal(raw, &u); err != nil {
			continue
		}
		out = append(out, u)
	}
	s.cacheMu.Lock()
	s.usersC = usersCacheEntry{items: out, exp: time.Now().Add(cacheTTL)}
	s.cacheMu.Unlock()
	return out, nil
}

// fetchUsage 拉取指定日期的全量用量明细，带短时缓存。
func (s *Service) fetchUsage(date string) ([]apiUsage, error) {
	s.cacheMu.Lock()
	if e, ok := s.usageC[date]; ok && e.items != nil && time.Now().Before(e.exp) {
		cached := e.items
		s.cacheMu.Unlock()
		return cached, nil
	}
	s.cacheMu.Unlock()

	q := url.Values{}
	q.Set("start_date", date)
	q.Set("end_date", date)
	q.Set("exact_total", "true")
	q.Set("sort_by", "created_at")
	q.Set("sort_order", "asc")
	items, err := s.cli.GetAllItems(apiPathAdminUsage, q, boardPageSize)
	if err != nil {
		return nil, fmt.Errorf("拉取用量明细失败: %w", err)
	}
	out := make([]apiUsage, 0, len(items))
	for _, raw := range items {
		var r apiUsage
		if err := json.Unmarshal(raw, &r); err != nil {
			continue
		}
		out = append(out, r)
	}
	s.cacheMu.Lock()
	s.usageC[date] = usageCacheEntry{items: out, exp: time.Now().Add(cacheTTL)}
	s.cacheMu.Unlock()
	return out, nil
}

// fetchUsageNoCache 拉取指定日期的全量用量明细（不走缓存），用于指标沉淀采集。
func (s *Service) fetchUsageNoCache(date string) ([]apiUsage, error) {
	q := url.Values{}
	q.Set("start_date", date)
	q.Set("end_date", date)
	q.Set("exact_total", "true")
	q.Set("sort_by", "created_at")
	q.Set("sort_order", "asc")
	items, err := s.cli.GetAllItems(apiPathAdminUsage, q, boardPageSize)
	if err != nil {
		return nil, fmt.Errorf("拉取用量明细失败: %w", err)
	}
	out := make([]apiUsage, 0, len(items))
	for _, raw := range items {
		var r apiUsage
		if err := json.Unmarshal(raw, &r); err != nil {
			continue
		}
		out = append(out, r)
	}
	return out, nil
}

// fetchUsageNoCacheByUser 按 user_id 逐个拉取当天用量明细（单次请求更小，峰值更平滑）。
func (s *Service) fetchUsageNoCacheByUser(day string, users []apiUser, workers int) ([]apiUsage, error) {
	if workers <= 0 {
		workers = 4
	}
	if workers > len(users) {
		workers = len(users)
	}
	if workers <= 0 {
		return nil, nil
	}
	jobs := make(chan int64)
	var mu sync.Mutex
	var wg sync.WaitGroup
	var errMu sync.Mutex
	var firstErr error
	out := make([]apiUsage, 0, 4096)
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for uid := range jobs {
				q := url.Values{}
				q.Set("user_id", strconv.FormatInt(uid, 10))
				q.Set("start_date", day)
				q.Set("end_date", day)
				q.Set("exact_total", "true")
				q.Set("sort_by", "created_at")
				q.Set("sort_order", "asc")
				items, err := s.cli.GetAllItems(apiPathAdminUsage, q, boardPageSize)
				if err != nil {
					errMu.Lock()
					if firstErr == nil {
						firstErr = err
					}
					errMu.Unlock()
					continue
				}
				var batch []apiUsage
				for _, raw := range items {
					var r apiUsage
					if json.Unmarshal(raw, &r) == nil {
						batch = append(batch, r)
					}
				}
				mu.Lock()
				out = append(out, batch...)
				mu.Unlock()
			}
		}()
	}
	for _, u := range users {
		jobs <- u.ID
	}
	close(jobs)
	wg.Wait()
	if firstErr != nil {
		return nil, firstErr
	}
	return out, nil
}

// fetchDayUsage 依据配置选择“全天一次拉取”或“按用户逐个拉取”。
// fetchDayBreakdown 用「按用户拆分」聚合接口统计某一天：
// 消费用户数（actual_cost>=1 去重）与计费金额合计（均剔除黑名单）。
func (s *Service) fetchDayBreakdown(day string) (int, float64, error) {
	q := url.Values{}
	q.Set("start_date", day)
	q.Set("end_date", day)
	q.Set("limit", "200")
	data, err := s.cli.GetData(apiPathAdminUserBreakdown, q)
	if err != nil {
		return 0, 0, err
	}
	var resp struct {
		Users []struct {
			UserID     int64   `json:"user_id"`
			Email      string  `json:"email"`
			ActualCost float64 `json:"actual_cost"`
		} `json:"users"`
	}
	if err := json.Unmarshal(data, &resp); err != nil {
		return 0, 0, err
	}
	paying := 0
	billing := 0.0
	for _, u := range resp.Users {
		if s.cfg.IsBlacklisted(u.UserID, u.Email) {
			continue
		}
		billing += u.ActualCost
		if u.ActualCost >= payingUserThreshold {
			paying++
		}
	}
	return paying, billing, nil
}

// fetchPayingUserCount 返回某一天的消费用户数（见 fetchDayBreakdown）。
func (s *Service) fetchPayingUserCount(day string) (int, error) {
	n, _, err := s.fetchDayBreakdown(day)
	return n, err
}

// monthDays 返回所选日期所在月需展示的日期序列：
// 过去的月份为整月，当月为 1 号至今天，未来月份为空。
func (s *Service) monthDays(day time.Time) []time.Time {
	monthStart := time.Date(day.Year(), day.Month(), 1, 0, 0, 0, 0, s.loc)
	monthEnd := monthStart.AddDate(0, 1, -1)
	now := time.Now().In(s.loc)
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, s.loc)
	if monthStart.After(todayStart) {
		return nil
	}
	last := monthEnd
	if monthEnd.After(todayStart) {
		last = todayStart
	}
	days := make([]time.Time, 0, last.Day())
	for d := monthStart; !d.After(last); d = d.AddDate(0, 0, 1) {
		days = append(days, d)
	}
	return days
}

// lastNDays 返回以 day 为终点（含）向前 n 天的日期序列；day 晚于今天时以今天为终点。
func (s *Service) lastNDays(day time.Time, n int) []time.Time {
	if n <= 0 {
		return nil
	}
	now := time.Now().In(s.loc)
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, s.loc)
	end := day
	if end.After(todayStart) {
		end = todayStart
	}
	start := end.AddDate(0, 0, -(n - 1))
	days := make([]time.Time, 0, n)
	for d := start; !d.After(end); d = d.AddDate(0, 0, 1) {
		days = append(days, d)
	}
	return days
}

// usageTotals 查询区间内的实际计费总额。
func (s *Service) usageTotals(start, end string) (float64, error) {
	q := url.Values{}
	q.Set("start_date", start)
	q.Set("end_date", end)
	data, err := s.cli.GetData(apiPathAdminUsageStats, q)
	if err != nil {
		return 0, fmt.Errorf("拉取用量统计失败: %w", err)
	}
	var st struct {
		TotalActualCost float64 `json:"total_actual_cost"`
	}
	if err := json.Unmarshal(data, &st); err != nil {
		return 0, fmt.Errorf("解析用量统计失败: %w", err)
	}
	return st.TotalActualCost, nil
}

// fetchUsedBalanceCodes 拉取已使用的余额兑换码。
func (s *Service) fetchUsedBalanceCodes() ([]apiRedeemCode, error) {
	q := url.Values{}
	q.Set("type", redeemTypeBalance)
	q.Set("status", redeemStatusUsed)
	q.Set("sort_by", "used_at")
	q.Set("sort_order", "desc")
	items, err := s.cli.GetAllItems(apiPathAdminRedeemCodes, q, boardPageSize)
	if err != nil {
		return nil, fmt.Errorf("拉取兑换码失败: %w", err)
	}
	out := make([]apiRedeemCode, 0, len(items))
	for _, raw := range items {
		var c apiRedeemCode
		if err := json.Unmarshal(raw, &c); err != nil {
			continue
		}
		out = append(out, c)
	}
	return out, nil
}

// fetchDailyCredits 汇总窗口内各用户余额类入账（balance / admin_balance / affiliate_balance）
// 按日合计（剔除黑名单用户）。用于把管理员调整、赠送/补偿、退款入账等一并视为“充值”。
func (s *Service) fetchDailyCredits(users []apiUser, window map[string]time.Time) (map[string]float64, error) {
	credits := make(map[string]float64)
	ids := make([]int64, 0, len(users))
	for _, u := range users {
		if s.cfg.IsBlacklisted(u.ID, u.Email) {
			continue
		}
		ids = append(ids, u.ID)
	}
	if len(ids) == 0 {
		return credits, nil
	}
	credTypes := map[string]bool{"balance": true, "admin_balance": true, "affiliate_balance": true}
	var mu sync.Mutex
	var wg sync.WaitGroup
	var errMu sync.Mutex
	var firstErr error
	jobs := make(chan int64)
	workers := 12
	if workers > len(ids) {
		workers = len(ids)
	}
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for uid := range jobs {
				path := fmt.Sprintf("/api/v1/admin/users/%d/balance-history", uid)
				items, err := s.cli.GetAllItems(path, nil, 100)
				if err != nil {
					errMu.Lock()
					if firstErr == nil {
						firstErr = err
					}
					errMu.Unlock()
					continue
				}
				for _, raw := range items {
					var rec struct {
						Type      string  `json:"type"`
						Value     float64 `json:"value"`
						UsedAt    *string `json:"used_at"`
						CreatedAt string  `json:"created_at"`
					}
					if json.Unmarshal(raw, &rec) != nil {
						continue
					}
					if !credTypes[rec.Type] {
						continue
					}
					var day time.Time
					var ok bool
					if rec.UsedAt != nil && *rec.UsedAt != "" {
						day, ok = s.parseDate(*rec.UsedAt)
					} else {
						day, ok = s.parseDate(rec.CreatedAt)
					}
					if !ok {
						continue
					}
					key := day.Format(dateLayout)
					if _, in := window[key]; !in {
						continue
					}
					mu.Lock()
					credits[key] += rec.Value
					mu.Unlock()
				}
			}
		}()
	}
	for _, id := range ids {
		jobs <- id
	}
	close(jobs)
	wg.Wait()
	if firstErr != nil {
		return nil, firstErr
	}
	return credits, nil
}

// userUsageCost 查询单个用户在区间内的实际计费总额。
func (s *Service) userUsageCost(userID int64, start, end string) (float64, error) {
	q := url.Values{}
	q.Set("user_id", strconv.FormatInt(userID, 10))
	q.Set("start_date", start)
	q.Set("end_date", end)
	q.Set("exact_total", "true")
	items, err := s.cli.GetAllItems(apiPathAdminUsage, q, boardPageSize)
	if err != nil {
		return 0, err
	}
	var sum float64
	for _, raw := range items {
		var r apiUsage
		if err := json.Unmarshal(raw, &r); err == nil {
			sum += r.ActualCost
		}
	}
	return sum, nil
}

// blacklistedUsage 汇总黑名单用户当日与当月的实际计费。
func (s *Service) blacklistedUsage(users []apiUser, day, monthStart time.Time) (float64, float64, error) {
	var dayCost, monthCost float64
	for _, u := range users {
		d, err := s.userUsageCost(u.ID, day.Format(dateLayout), day.Format(dateLayout))
		if err != nil {
			return 0, 0, err
		}
		m, err := s.userUsageCost(u.ID, monthStart.Format(dateLayout), day.Format(dateLayout))
		if err != nil {
			return 0, 0, err
		}
		dayCost += d
		monthCost += m
	}
	return dayCost, monthCost, nil
}

// firstNonEmpty 返回第一个非空字符串。
func firstNonEmpty(a, b string) string {
	if a != "" {
		return a
	}
	return b
}
