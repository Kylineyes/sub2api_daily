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

// Service 聚合各看板数据：既负责向 sub2api 采集并沉淀到 SQLite，也从 SQLite 读取各看板数据。
type Service struct {
	cfg      *config.Config
	cli      *client.Client
	loc      *time.Location
	mu       sync.Mutex
	loggedIn bool

	// usersC 是全量用户列表的短时缓存（仅在采集路径使用）。
	cacheMu sync.Mutex
	usersC  usersCacheEntry

	db *store.DB

	// 时段级互斥锁：同一 (粒度,时段) 的采集串行，避免重复重算。
	lockMu sync.Mutex
	locks  map[string]*sync.Mutex

	// 数据重刷状态：日期 -> idle/running/done/error。
	rebuildMu sync.Mutex
	rebuildSt map[string]string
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
		db:        db,
		locks:     make(map[string]*sync.Mutex),
		rebuildSt: make(map[string]string),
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

// usageQueryValues 构造「拉取某天全量用量明细」的查询参数（按创建时间升序、精确总数）。
// 传入 userID<=0 表示不按用户过滤；否则仅拉该用户。
func usageQueryValues(day string, userID int64) url.Values {
	q := url.Values{}
	if userID > 0 {
		q.Set("user_id", strconv.FormatInt(userID, 10))
	}
	q.Set("start_date", day)
	q.Set("end_date", day)
	q.Set("exact_total", "true")
	q.Set("sort_by", "created_at")
	q.Set("sort_order", "asc")
	return q
}

// fetchUsageNoCache 拉取指定日期的全量用量明细（不走缓存），用于指标沉淀采集。
func (s *Service) fetchUsageNoCache(date string) ([]apiUsage, error) {
	items, err := s.cli.GetAllItems(apiPathAdminUsage, usageQueryValues(date, 0), boardPageSize)
	if err != nil {
		return nil, fmt.Errorf("拉取用量明细失败: %w", err)
	}
	return decodeUsageItems(items), nil
}

// fetchUsageNoCacheByUser 按 user_id 逐个拉取当天用量明细（单次请求更小，峰值更平滑）。
func (s *Service) fetchUsageNoCacheByUser(day string, users []apiUser, workers int) ([]apiUsage, error) {
	if workers <= 0 {
		workers = defaultFetchWorkers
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
	out := make([]apiUsage, 0, usagePrefetchCap)
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for uid := range jobs {
				items, err := s.cli.GetAllItems(apiPathAdminUsage, usageQueryValues(day, uid), boardPageSize)
				if err != nil {
					errMu.Lock()
					if firstErr == nil {
						firstErr = err
					}
					errMu.Unlock()
					continue
				}
				batch := decodeUsageItems(items)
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

// decodeUsageItems 将原始 JSON 数组解析为用量明细，单条解析失败则跳过。
func decodeUsageItems(items []json.RawMessage) []apiUsage {
	batch := make([]apiUsage, 0, len(items))
	for _, raw := range items {
		var r apiUsage
		if json.Unmarshal(raw, &r) == nil {
			batch = append(batch, r)
		}
	}
	return batch
}

// fetchUsedBalanceCodes 拉取已使用的余额兑换码（用于采集充值金额）。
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

// firstNonEmpty 返回第一个非空字符串。
func firstNonEmpty(a, b string) string {
	if a != "" {
		return a
	}
	return b
}
