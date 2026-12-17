// Package crawl 实现从 sub2api 拉取原始原子数据的爬取逻辑。
package crawl

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"sub2api_daily/internal/client"
	"sub2api_daily/internal/config"
)

// Crawler 负责从 sub2api 拉取原始原子数据。
type Crawler struct {
	cfg    *config.Config
	cli    *client.Client
	outDir string

	counts CrawlCounts
}

// CrawlCounts 记录本次爬取各资源的条数。
type CrawlCounts struct {
	Users         int `json:"users"`
	Blacklisted   int `json:"blacklisted_users"`
	UsageRecords  int `json:"usage_records"`
	RedeemCodes   int `json:"redeem_codes"`
	PaymentOrders int `json:"payment_orders"`
}

// New 创建爬虫并准备输出目录。
func New(cfg *config.Config, outDir string) (*Crawler, error) {
	cli, err := client.New(cfg)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return nil, fmt.Errorf("创建输出目录失败: %w", err)
	}
	return &Crawler{cfg: cfg, cli: cli, outDir: outDir}, nil
}

type paginated struct {
	Items    []json.RawMessage `json:"items"`
	Total    int64             `json:"total"`
	Page     int               `json:"page"`
	PageSize int               `json:"page_size"`
	Pages    int               `json:"pages"`
}

// Run 执行完整爬取流程，产出原始原子数据。
func (c *Crawler) Run(start, end string) error {
	log.Printf("登录 %s ...", c.cfg.BaseURL)
	if err := c.cli.Login(c.cfg.Account, c.cfg.Password); err != nil {
		return fmt.Errorf("登录失败: %w", err)
	}
	log.Printf("登录成功")
	if err := c.dumpUsers(); err != nil {
		return err
	}
	if err := c.dumpUsage(start, end); err != nil {
		return err
	}
	if err := c.dumpRedeemCodes(); err != nil {
		return err
	}
	if err := c.dumpPaymentOrders(); err != nil {
		return err
	}
	if err := c.dumpDashboard(start, end); err != nil {
		return err
	}
	return c.writeMeta(start, end)
}

func cloneValues(in url.Values) url.Values {
	out := url.Values{}
	for k, vs := range in {
		for _, v := range vs {
			out.Add(k, v)
		}
	}
	return out
}

// fetchAll 逐页拉取分页数据，onPage 回调处理每页原始条目。
func (c *Crawler) fetchAll(path string, query url.Values, onPage func(items []json.RawMessage) error) error {
	page := 1
	for {
		q := cloneValues(query)
		q.Set("page", strconv.Itoa(page))
		q.Set("page_size", strconv.Itoa(c.cfg.PageSize))
		data, err := c.cli.GetData(path, q)
		if err != nil {
			return err
		}
		var pg paginated
		if err := json.Unmarshal(data, &pg); err != nil {
			return fmt.Errorf("解析分页数据失败(%s 第 %d 页): %w", path, page, err)
		}
		if len(pg.Items) == 0 {
			break
		}
		if onPage != nil {
			if err := onPage(pg.Items); err != nil {
				return err
			}
		}
		if pg.Pages <= 1 || page >= pg.Pages {
			break
		}
		page++
	}
	return nil
}

func (c *Crawler) writeRawArray(name string, items []json.RawMessage) error {
	var b strings.Builder
	b.WriteString("[\n")
	for i, item := range items {
		b.Write(item)
		if i != len(items)-1 {
			b.WriteString(",")
		}
		b.WriteString("\n")
	}
	b.WriteString("]\n")
	return os.WriteFile(filepath.Join(c.outDir, name), []byte(b.String()), 0o644)
}

func (c *Crawler) dumpUsers() error {
	log.Printf("拉取用户列表 ...")
	var all []json.RawMessage
	err := c.fetchAll("/api/v1/admin/users", nil, func(items []json.RawMessage) error {
		all = append(all, items...)
		return nil
	})
	if err != nil {
		return err
	}
	c.counts.Users = len(all)
	for _, item := range all {
		var ref struct {
			ID    int64  `json:"id"`
			Email string `json:"email"`
		}
		if json.Unmarshal(item, &ref) == nil && c.cfg.IsBlacklisted(ref.ID, ref.Email) {
			c.counts.Blacklisted++
		}
	}
	if err := c.writeRawArray("users.json", all); err != nil {
		return err
	}
	log.Printf("用户列表拉取完成：%d 条（黑名单命中 %d）", c.counts.Users, c.counts.Blacklisted)
	return nil
}

func (c *Crawler) dumpUsage(start, end string) error {
	log.Printf("拉取用量明细（原子数据）...")
	query := url.Values{}
	query.Set("exact_total", "true")
	query.Set("sort_by", "created_at")
	query.Set("sort_order", "asc")
	if start != "" {
		query.Set("start_date", start)
	}
	if end != "" {
		query.Set("end_date", end)
	}
	f, err := os.Create(filepath.Join(c.outDir, "usage.jsonl"))
	if err != nil {
		return fmt.Errorf("创建用量明细文件失败: %w", err)
	}
	defer f.Close()
	writer := bufio.NewWriter(f)
	usageCount := 0
	err = c.fetchAll("/api/v1/admin/usage", query, func(items []json.RawMessage) error {
		for _, item := range items {
			if _, err := writer.Write(item); err != nil {
				return err
			}
			if err := writer.WriteByte(10); err != nil {
				return err
			}
		}
		usageCount += len(items)
		return nil
	})
	if err != nil {
		return err
	}
	if err := writer.Flush(); err != nil {
		return err
	}
	c.counts.UsageRecords = usageCount
	log.Printf("用量明细拉取完成：%d 条", usageCount)
	return nil
}

func (c *Crawler) dumpRedeemCodes() error {
	log.Printf("拉取兑换码 ...")
	var all []json.RawMessage
	err := c.fetchAll("/api/v1/admin/redeem-codes", nil, func(items []json.RawMessage) error {
		all = append(all, items...)
		return nil
	})
	if err != nil {
		return err
	}
	c.counts.RedeemCodes = len(all)
	if err := c.writeRawArray("redeem_codes.json", all); err != nil {
		return err
	}
	log.Printf("兑换码拉取完成：%d 条", c.counts.RedeemCodes)
	return nil
}

func (c *Crawler) dumpPaymentOrders() error {
	log.Printf("拉取充值订单 ...")
	var all []json.RawMessage
	err := c.fetchAll("/api/v1/admin/payment/orders", nil, func(items []json.RawMessage) error {
		all = append(all, items...)
		return nil
	})
	if err != nil {
		return err
	}
	c.counts.PaymentOrders = len(all)
	if err := c.writeRawArray("payment_orders.json", all); err != nil {
		return err
	}
	log.Printf("充值订单拉取完成：%d 条", c.counts.PaymentOrders)
	return nil
}

func (c *Crawler) saveRaw(name, path string, query url.Values) error {
	data, err := c.cli.GetData(path, query)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(c.outDir, name), data, 0o644)
}

func (c *Crawler) dumpDashboard(start, end string) error {
	log.Printf("拉取仪表盘汇总快照 ...")
	rangeQuery := url.Values{}
	if start != "" {
		rangeQuery.Set("start_date", start)
	}
	if end != "" {
		rangeQuery.Set("end_date", end)
	}
	if err := c.saveRaw("dashboard_stats.json", "/api/v1/admin/dashboard/stats", nil); err != nil {
		return err
	}
	if err := c.saveRaw("dashboard_models.json", "/api/v1/admin/dashboard/models", cloneValues(rangeQuery)); err != nil {
		return err
	}
	trendQuery := cloneValues(rangeQuery)
	trendQuery.Set("granularity", "day")
	if err := c.saveRaw("dashboard_trend.json", "/api/v1/admin/dashboard/trend", trendQuery); err != nil {
		return err
	}
	return nil
}

func (c *Crawler) writeMeta(start, end string) error {
	meta := map[string]any{
		"base_url":       c.cfg.BaseURL,
		"start_date":     start,
		"end_date":       end,
		"fetched_at":     time.Now().Format(time.RFC3339),
		"counts":         c.counts,
		"blacklist_size": len(c.cfg.BlacklistUsers),
	}
	pretty, err := json.MarshalIndent(meta, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(c.outDir, "meta.json"), pretty, 0o644); err != nil {
		return err
	}
	log.Printf("元数据写入完成")
	return nil
}
