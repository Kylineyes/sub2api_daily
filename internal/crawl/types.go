package crawl

import "encoding/json"

// CrawlCounts 记录本次爬取各资源的条数。
type CrawlCounts struct {
	Users         int `json:"users"`
	Blacklisted   int `json:"blacklisted_users"`
	UsageRecords  int `json:"usage_records"`
	RedeemCodes   int `json:"redeem_codes"`
	PaymentOrders int `json:"payment_orders"`
}

// paginated 是分页接口的 data 结构。
type paginated struct {
	Items    []json.RawMessage `json:"items"`
	Total    int64             `json:"total"`
	Page     int               `json:"page"`
	PageSize int               `json:"page_size"`
	Pages    int               `json:"pages"`
}
