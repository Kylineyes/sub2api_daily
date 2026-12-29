package client

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	// pageRetryAttempts 是单页请求的最大尝试次数（含首次）。
	pageRetryAttempts = 3
	// pageRetryBackoff 是分页重试的退避基数（按次数线性递增）。
	pageRetryBackoff = 300 * time.Millisecond
	// defaultPageSize 是分页大小缺省值。
	defaultPageSize = 100
	// defaultPageWorkers 是分页并发拉取的缺省并发度。
	defaultPageWorkers = 4
)

// PageData 是分页响应 data 的结构。
type PageData struct {
	Items    []json.RawMessage `json:"items"`
	Total    int64             `json:"total"`
	Page     int               `json:"page"`
	PageSize int               `json:"page_size"`
	Pages    int               `json:"pages"`
}

// cloneQuery 复制查询参数，避免并发请求相互修改。
func cloneQuery(in url.Values) url.Values {
	out := url.Values{}
	for k, vs := range in {
		for _, v := range vs {
			out.Add(k, v)
		}
	}
	return out
}

// getPage 拉取单页数据，失败时对可重试错误做退避重试。
func (c *Client) getPage(path string, query url.Values, page, pageSize int) (PageData, error) {
	var lastErr error
	for attempt := 0; attempt < pageRetryAttempts; attempt++ {
		q := cloneQuery(query)
		q.Set("page", strconv.Itoa(page))
		q.Set("page_size", strconv.Itoa(pageSize))
		data, err := c.GetData(path, q)
		if err == nil {
			var p PageData
			if uerr := json.Unmarshal(data, &p); uerr != nil {
				return PageData{}, fmt.Errorf("解析分页数据失败(%s 第 %d 页): %w", path, page, uerr)
			}
			return p, nil
		}
		lastErr = err
		if !isRetryable(err) {
			break
		}
		time.Sleep(time.Duration(attempt+1) * pageRetryBackoff)
	}
	return PageData{}, lastErr
}

// isRetryable 判断错误是否适合重试（限流、网关错误、超时等）。
func isRetryable(err error) bool {
	if err == nil {
		return false
	}
	s := strings.ToLower(err.Error())
	return strings.Contains(s, "429") || strings.Contains(s, "502") || strings.Contains(s, "503") ||
		strings.Contains(s, "timeout") || strings.Contains(s, "请求失败")
}

// GetAllItems 并发拉取分页接口的全部条目（原始 JSON），默认并发 4。
func (c *Client) GetAllItems(path string, query url.Values, pageSize int) ([]json.RawMessage, error) {
	return c.GetAllItemsConcurrency(path, query, pageSize, defaultPageWorkers)
}

// GetAllItemsConcurrency 以指定并发度拉取分页接口的全部条目（原始 JSON）。
func (c *Client) GetAllItemsConcurrency(
	path string,
	query url.Values,
	pageSize, maxWorkers int,
) ([]json.RawMessage, error) {
	if pageSize <= 0 {
		pageSize = defaultPageSize
	}
	first, err := c.getPage(path, query, 1, pageSize)
	if err != nil {
		return nil, err
	}
	if len(first.Items) == 0 {
		return nil, nil
	}
	if first.Pages <= 1 {
		return first.Items, nil
	}
	totalPages := first.Pages
	results := make([][]json.RawMessage, totalPages)
	results[0] = first.Items
	workers := maxWorkers
	if workers <= 0 {
		workers = defaultPageWorkers
	}
	if workers > totalPages-1 {
		workers = totalPages - 1
	}
	jobs := make(chan int)
	var wg sync.WaitGroup
	var errMu sync.Mutex
	var firstErr error
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for pg := range jobs {
				p, e := c.getPage(path, query, pg, pageSize)
				if e != nil {
					errMu.Lock()
					if firstErr == nil {
						firstErr = e
					}
					errMu.Unlock()
					continue
				}
				results[pg-1] = p.Items
			}
		}()
	}
	for pg := 2; pg <= totalPages; pg++ {
		jobs <- pg
	}
	close(jobs)
	wg.Wait()
	if firstErr != nil {
		return nil, firstErr
	}
	var all []json.RawMessage
	for _, r := range results {
		all = append(all, r...)
	}
	return all, nil
}
