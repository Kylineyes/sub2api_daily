package dashboard

import "time"

const (
	// dateLayout 是接口与看板统一使用的日期格式。
	dateLayout = "2006-01-02"
	// boardPageSize 是看板聚合时的分页大小（服务端上限 1000）。
	boardPageSize = 1000
	// cacheTTL 是用户与用量明细短时缓存的有效期。
	cacheTTL = 60 * time.Second
	// trendCacheTTL 是「当月用户趋势」结果的缓存有效期（计算较慢，缓存更久）。
	trendCacheTTL = 10 * time.Minute
	// suspicionLimit 是可疑用户明细最多展示的条数。
	suspicionLimit = 10
	// topLimit 是消费 Top 榜的条数。
	topLimit = 3
	// hoursPerDay 表示一天的小时数，用于逐小时序列。
	hoursPerDay = 24
	// slotsPerDay 表示一天的 10 分钟槽数（144）。
	slotsPerDay = 144
	// cutoffNoData 表示所选日期尚未开始，无任何时间点。
	cutoffNoData = -1
	// payingUserThreshold 是「消费用户」的实际计费金额阈值。
	payingUserThreshold = 1.0
)

const (
	// 用户状态与角色取值。
	userStatusActive = "active"
	userRoleAdmin    = "admin"
	// 兑换码类型与状态取值。
	redeemTypeBalance = "balance"
	redeemStatusUsed  = "used"
)

const (
	// 管理端接口路径。
	apiPathAdminUsers       = "/api/v1/admin/users"
	apiPathAdminUsage       = "/api/v1/admin/usage"
	apiPathAdminUsageStats  = "/api/v1/admin/usage/stats"
	apiPathAdminRedeemCodes = "/api/v1/admin/redeem-codes"
	// apiPathAdminUserBreakdown 是「按用户拆分」聚合接口（可按日统计消费用户）。
	apiPathAdminUserBreakdown = "/api/v1/admin/dashboard/user-breakdown"
)

// IDSet 表示用户 ID 集合，用于黑名单等语义化传参。
type IDSet map[int64]bool

// SuspiciousUser 是可疑用户明细项。
type SuspiciousUser struct {
	UserID    int64  `json:"user_id"`
	Account   string `json:"account"`
	CreatedAt string `json:"created_at"`
}

// DayValue 是某一天的单值点（用于当月趋势折线，整数值）。
type DayValue struct {
	Date  string `json:"date"`
	Value int    `json:"value"`
}

// DayValueF 是某一天的单值点（金额等浮点值）。
type DayValueF struct {
	Date  string  `json:"date"`
	Value float64 `json:"value"`
}

// AmountTrends 是「金额变更」面板的趋势数据。
type AmountTrends struct {
	Date string `json:"date"`
	// Cutoff 是当天逐小时序列展示到的最后小时。
	Cutoff int `json:"cutoff"`
	// DayBilling 是所选日期逐小时累计计费金额（剔除黑名单）。
	DayBilling []float64 `json:"day_billing"`
	// DayRecharge 是所选日期逐小时累计充值金额（剔除黑名单）。
	DayRecharge []float64 `json:"day_recharge"`
	// MonthBilling 是当月每日累计计费总金额（剔除黑名单）。
	MonthBilling []DayValueF `json:"month_billing"`
	// MonthRecharge 是当月每日累计充值总金额（余额兑换码入账，剔除黑名单）。
	MonthRecharge []DayValueF `json:"month_recharge"`
	// Balance30 是近 30 天每日用户残留总金额（以当前余额按每日净变动回推，近似；仅窗口终点为今天时有值）。
	Balance30 []DayValueF `json:"balance_30d"`
}

// Board 是「用户变更」看板数据。
type Board struct {
	Date            string           `json:"date"`
	TotalUsers      int              `json:"total_users"`
	NewUsers        int              `json:"new_users"`
	PayingUsers     int              `json:"paying_users"`
	SuspiciousTotal int              `json:"suspicious_total"`
	Suspicious      []SuspiciousUser `json:"suspicious"`
}

// UserTrend 是「用户变更」面板的近 30 天趋势数据。
type UserTrend struct {
	Date string `json:"date"`
	// TotalUsersSeries 是近 30 天每日累计总用户数。
	TotalUsersSeries []DayValue `json:"total_users_series"`
	// PayingUsersSeries 是近 30 天每日消费用户数（当日 actual_cost>=1 去重、剔除黑名单）。
	PayingUsersSeries []DayValue `json:"paying_users_series"`
	// DailyBilling 是近 30 天每日计费金额（消费用户图的副轴）。
	DailyBilling []DayValueF `json:"daily_billing"`
}

// AmountBoard 是「金额变更」看板数据。
type AmountBoard struct {
	Date             string  `json:"date"`
	DayBilling       float64 `json:"day_billing"`
	DayRecharge      float64 `json:"day_recharge"`
	MonthBilling     float64 `json:"month_billing"`
	MonthRecharge    float64 `json:"month_recharge"`
	UserBalanceTotal float64 `json:"user_balance_total"`
}

// ModelTrendSeries 是单个模型的逐小时累计序列。
type ModelTrendSeries struct {
	Model      string    `json:"model"`
	Requests   []int64   `json:"requests"`
	Tokens     []int64   `json:"tokens"`
	ActualCost []float64 `json:"actual_cost"`
}

// ModelTrends 是「当天额度请求趋势」数据。
type ModelTrends struct {
	Date   string             `json:"date"`
	Cutoff int                `json:"cutoff"`
	Models []string           `json:"models"`
	Series []ModelTrendSeries `json:"series"`
}

// TopModel 是当期计费金额最高的模型。
type TopModel struct {
	Model      string  `json:"model"`
	Tokens     int64   `json:"tokens"`
	ActualCost float64 `json:"actual_cost"`
}

// TopUser 是当期计费金额最高的用户。
type TopUser struct {
	UserID     int64   `json:"user_id"`
	Email      string  `json:"email"`
	ActualCost float64 `json:"actual_cost"`
	Tokens     int64   `json:"tokens"`
}

// ConsumptionTop 是「当天消费Top」数据。
type ConsumptionTop struct {
	Date   string     `json:"date"`
	Models []TopModel `json:"models"`
	Users  []TopUser  `json:"users"`
}

// apiUser 是管理端用户列表的响应结构。
type apiUser struct {
	ID             int64   `json:"id"`
	Email          string  `json:"email"`
	Username       string  `json:"username"`
	Role           string  `json:"role"`
	Status         string  `json:"status"`
	TotalRecharged float64 `json:"total_recharged"`
	Balance        float64 `json:"balance"`
	CreatedAt      string  `json:"created_at"`
	LastActiveAt   *string `json:"last_active_at"`
}

// apiUsage 是用量明细的响应结构。
type apiUsage struct {
	UserID              int64   `json:"user_id"`
	Model               string  `json:"model"`
	InputTokens         int64   `json:"input_tokens"`
	OutputTokens        int64   `json:"output_tokens"`
	CacheCreationTokens int64   `json:"cache_creation_tokens"`
	CacheReadTokens     int64   `json:"cache_read_tokens"`
	ActualCost          float64 `json:"actual_cost"`
	CreatedAt           string  `json:"created_at"`
}

// apiRedeemCode 是兑换码列表的响应结构。
type apiRedeemCode struct {
	Value  float64 `json:"value"`
	UsedAt *string `json:"used_at"`
	UsedBy *int64  `json:"used_by"`
}

// usersCacheEntry 是用户列表缓存项。
type usersCacheEntry struct {
	items []apiUser
	exp   time.Time
}

// usageCacheEntry 是用量明细缓存项。
type usageCacheEntry struct {
	items []apiUsage
	exp   time.Time
}

// utrendCacheEntry 是「近30天用户趋势」缓存项。
type utrendCacheEntry struct {
	item *UserTrend
	exp  time.Time
}

// amountCacheEntry 是「金额趋势」缓存项。
type amountCacheEntry struct {
	item *AmountTrends
	exp  time.Time
}

// modelHourAgg 是单个模型按小时聚合的中间结果。
type modelHourAgg struct {
	totalTokens int64
	totalCost   float64
	requests    [hoursPerDay]int64
	tokens      [hoursPerDay]int64
	cost        [hoursPerDay]float64
}
