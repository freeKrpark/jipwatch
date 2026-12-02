package ecos

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const DefaultEndpoint = "https://ecos.bok.or.kr/api/StatisticSearch"

// Client talks to the Bank of Korea ECOS Open API.
type Client struct {
	Key      string
	Endpoint string
	HTTP     *http.Client
}

func NewClient(key string) *Client {
	return &Client{
		Key:      strings.TrimSpace(key),
		Endpoint: DefaultEndpoint,
		HTTP:     &http.Client{Timeout: 30 * time.Second},
	}
}

// APIError is a structured error returned by ECOS.
type APIError struct {
	Code    string
	Message string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("ecos api error %s: %s", e.Code, e.Message)
}

type Row struct {
	StatCode  string `json:"STAT_CODE"`
	ItemCode1 string `json:"ITEM_CODE1"`
	ItemName1 string `json:"ITEM_NAME1"`
	Time      string `json:"TIME"`
	Value     string `json:"DATA_VALUE"`
	Unit      string `json:"UNIT_NAME"`
}

// doGet fetches a URL and returns the response body.
func (c *Client) doGet(ctx context.Context, u string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("ecos: HTTP %d: %.200q", resp.StatusCode, body)
	}
	return body, nil
}

// checkError returns an *APIError if the body contains one.
func checkError(body []byte) error {
	var errResp struct {
		Result struct {
			Code    string `json:"CODE"`
			Message string `json:"MESSAGE"`
		} `json:"RESULT"`
	}
	if json.Unmarshal(body, &errResp) == nil && errResp.Result.Code != "" {
		return &APIError{Code: errResp.Result.Code, Message: errResp.Result.Message}
	}
	return nil
}

func (c *Client) Fetch(ctx context.Context, statCode, cycle, startDate, endDate, itemCode1 string) ([]Row, error) {
	u := fmt.Sprintf("%s/%s/json/kr/1/10000/%s/%s/%s/%s",
		c.Endpoint, c.Key, statCode, cycle, startDate, endDate)
	if itemCode1 != "" {
		u += "/" + itemCode1
	}
	body, err := c.doGet(ctx, u)
	if err != nil {
		return nil, err
	}
	return parseResponse(body)
}

// TableInfo is a stat table from StatisticTableList.
type TableInfo struct {
	StatCode string `json:"STAT_CODE"`
	StatName string `json:"STAT_NAME"`
	Cycle    string `json:"CYCLE"`
	SrchYN   string `json:"SRCH_YN"`
	OrgName  string `json:"ORG_NAME"`
}

// SearchTables searches ECOS stat tables by keyword.
func (c *Client) SearchTables(ctx context.Context, keyword string) ([]TableInfo, error) {
	base := strings.TrimSuffix(c.Endpoint, "/StatisticSearch")
	u := fmt.Sprintf("%s/StatisticTableList/%s/json/kr/1/100/%s",
		base, c.Key, keyword)
	body, err := c.doGet(ctx, u)
	if err != nil {
		return nil, err
	}
	if err := checkError(body); err != nil {
		return nil, err
	}
	var resp struct {
		StatisticTableList struct {
			TotalCount int         `json:"list_total_count"`
			Row        []TableInfo `json:"row"`
		} `json:"StatisticTableList"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("ecos: decode table list: %w", err)
	}
	return resp.StatisticTableList.Row, nil
}

// ItemInfo is an item within a stat table.
type ItemInfo struct {
	StatCode  string `json:"STAT_CODE"`
	ItemCode  string `json:"ITEM_CODE"`
	ItemName  string `json:"ITEM_NAME"`
	Cycle     string `json:"CYCLE"`
	StartTime string `json:"START_TIME"`
	EndTime   string `json:"END_TIME"`
}

// ListItems lists all items in a stat table.
func (c *Client) ListItems(ctx context.Context, statCode string) ([]ItemInfo, error) {
	base := strings.TrimSuffix(c.Endpoint, "/StatisticSearch")
	u := fmt.Sprintf("%s/StatisticItemList/%s/json/kr/1/1000/%s",
		base, c.Key, statCode)
	body, err := c.doGet(ctx, u)
	if err != nil {
		return nil, err
	}
	if err := checkError(body); err != nil {
		return nil, err
	}
	var resp struct {
		StatisticItemList struct {
			TotalCount int        `json:"list_total_count"`
			Row        []ItemInfo `json:"row"`
		} `json:"StatisticItemList"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("ecos: decode item list: %w", err)
	}
	return resp.StatisticItemList.Row, nil
}

// GoldCode holds the discovered ECOS stat/item codes for gold price.
type GoldCode struct {
	StatCode string
	ItemCode string
	Cycle    string // "M" or "D"
}

// DiscoverGold searches ECOS tables for a gold price series.
// It tries keywords like "금가격", "원자재" and picks the first item
// whose name contains "금" (but not "금리"/"금융").
func (c *Client) DiscoverGold(ctx context.Context) (*GoldCode, error) {
	keywords := []string{"금가격", "원자재가격", "국제상품", "금", "귀금속"}
	for _, kw := range keywords {
		tables, err := c.SearchTables(ctx, kw)
		if err != nil {
			var apiErr *APIError
			if errors.As(err, &apiErr) {
				continue // no results for this keyword
			}
			return nil, err
		}
		for _, t := range tables {
			if t.SrchYN != "Y" {
				continue
			}
			items, err := c.ListItems(ctx, t.StatCode)
			if err != nil {
				continue
			}
			for _, item := range items {
				if IsGoldItem(item.ItemName) {
					cycle := t.Cycle
					if cycle == "" {
						cycle = item.Cycle
					}
					if cycle != "M" && cycle != "D" && cycle != "MM" && cycle != "DD" {
						continue
					}
					if cycle == "MM" {
						cycle = "M"
					}
					if cycle == "DD" {
						cycle = "D"
					}
					return &GoldCode{StatCode: t.StatCode, ItemCode: item.ItemCode, Cycle: cycle}, nil
				}
			}
		}
	}
	return nil, nil // not found, not an error
}

func IsGoldItem(name string) bool {
	n := strings.ToLower(name)
	if strings.Contains(n, "금리") || strings.Contains(n, "금융") ||
		strings.Contains(n, "금액") || strings.Contains(n, "현금") ||
		strings.Contains(n, "기금") || strings.Contains(n, "세금") ||
		strings.Contains(n, "자금") || strings.Contains(n, "출금") ||
		strings.Contains(n, "입금") {
		return false
	}
	return strings.Contains(n, "금") || strings.Contains(n, "gold")
}

func (c *Client) M2(ctx context.Context, startYM, endYM string) ([]Row, error) {
	return c.Fetch(ctx, "161Y006", "M", startYM, endYM, "BBHA00")
}

func (c *Client) BaseRate(ctx context.Context, startYM, endYM string) ([]Row, error) {
	return c.Fetch(ctx, "722Y001", "M", startYM, endYM, "0101000")
}

// Gold fetches monthly international gold spot prices (USD/oz) from ECOS.
// Stat 902Y003, item 040101.
func (c *Client) Gold(ctx context.Context, startYM, endYM string) ([]Row, error) {
	return c.Fetch(ctx, "902Y003", "M", startYM, endYM, "040101")
}

// CPI fetches the monthly consumer price index (2020=100).
// Stat 901Y009, item 0.
func (c *Client) CPI(ctx context.Context, startYM, endYM string) ([]Row, error) {
	return c.Fetch(ctx, "901Y009", "M", startYM, endYM, "0")
}

// Income fetches quarterly average household current income (천원/month).
// Stat 901Y117, item1 1 (all households), item2 I36D (current income).
func (c *Client) Income(ctx context.Context, startQ, endQ string) ([]Row, error) {
	u := fmt.Sprintf("%s/%s/json/kr/1/10000/901Y117/Q/%s/%s/1/I36D",
		c.Endpoint, c.Key, startQ, endQ)
	body, err := c.doGet(ctx, u)
	if err != nil {
		return nil, err
	}
	return parseResponse(body)
}

func (c *Client) Ping(ctx context.Context) error {
	_, err := c.Fetch(ctx, "722Y001", "M", "202301", "202301", "0101000")
	return err
}

func parseResponse(body []byte) ([]Row, error) {
	if err := checkError(body); err != nil {
		return nil, err
	}
	var resp struct {
		StatisticSearch struct {
			TotalCount int   `json:"list_total_count"`
			Row        []Row `json:"row"`
		} `json:"StatisticSearch"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("ecos: decode response: %w (%.200q)", err, body)
	}
	return resp.StatisticSearch.Row, nil
}

func ParseValue(s string) (float64, bool) {
	s = strings.TrimSpace(s)
	if s == "" || s == "-" {
		return 0, false
	}
	v, err := strconv.ParseFloat(strings.ReplaceAll(s, ",", ""), 64)
	return v, err == nil
}
