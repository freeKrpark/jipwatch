package ecos

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func fakeECOS(t *testing.T, body []byte) *Client {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write(body)
	}))
	t.Cleanup(srv.Close)
	c := NewClient("testkey")
	c.Endpoint = srv.URL
	return c
}

func TestFetchM2(t *testing.T) {
	body := []byte(`{"StatisticSearch":{"list_total_count":2,"row":[
		{"STAT_CODE":"161Y006","ITEM_CODE1":"BBHA00","TIME":"202301","DATA_VALUE":"3812.5","UNIT_NAME":"조원"},
		{"STAT_CODE":"161Y006","ITEM_CODE1":"BBHA00","TIME":"202302","DATA_VALUE":"3830.1","UNIT_NAME":"조원"}
	]}}`)
	c := fakeECOS(t, body)
	rows, err := c.M2(context.Background(), "202301", "202302")
	if err != nil {
		t.Fatalf("M2: %v", err)
	}
	if len(rows) != 2 {
		t.Fatalf("got %d rows, want 2", len(rows))
	}
	if rows[0].Value != "3812.5" || rows[1].Time != "202302" {
		t.Fatalf("unexpected rows: %+v", rows)
	}
}

func TestFetchBaseRate(t *testing.T) {
	body := []byte(`{"StatisticSearch":{"list_total_count":1,"row":[
		{"STAT_CODE":"722Y001","ITEM_CODE1":"0101000","TIME":"202301","DATA_VALUE":"3.50","UNIT_NAME":"연%"}
	]}}`)
	c := fakeECOS(t, body)
	rows, err := c.BaseRate(context.Background(), "202301", "202301")
	if err != nil {
		t.Fatalf("BaseRate: %v", err)
	}
	if len(rows) != 1 || rows[0].Value != "3.50" {
		t.Fatalf("unexpected: %+v", rows)
	}
}

func TestAPIError(t *testing.T) {
	body := []byte(`{"RESULT":{"CODE":"ERROR-100","MESSAGE":"인증키가 유효하지 않습니다."}}`)
	c := fakeECOS(t, body)
	err := c.Ping(context.Background())
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("want APIError, got %v", err)
	}
	if apiErr.Code != "ERROR-100" {
		t.Fatalf("want ERROR-100, got %s", apiErr.Code)
	}
}

func TestParseValue(t *testing.T) {
	tests := []struct {
		in   string
		want float64
		ok   bool
	}{
		{"3812.5", 3812.5, true},
		{"3.50", 3.5, true},
		{"1,234.5", 1234.5, true},
		{"-", 0, false},
		{"", 0, false},
		{"  ", 0, false},
	}
	for _, tt := range tests {
		v, ok := ParseValue(tt.in)
		if ok != tt.ok || (ok && v != tt.want) {
			t.Errorf("ParseValue(%q) = %v, %v; want %v, %v", tt.in, v, ok, tt.want, tt.ok)
		}
	}
}

func TestPing(t *testing.T) {
	body := []byte(`{"StatisticSearch":{"list_total_count":1,"row":[
		{"STAT_CODE":"722Y001","ITEM_CODE1":"0101000","TIME":"202301","DATA_VALUE":"3.50","UNIT_NAME":"연%"}
	]}}`)
	c := fakeECOS(t, body)
	if err := c.Ping(context.Background()); err != nil {
		t.Fatalf("Ping: %v", err)
	}
}

func TestGold(t *testing.T) {
	body := []byte(`{"StatisticSearch":{"list_total_count":1,"row":[
		{"STAT_CODE":"902Y003","ITEM_CODE1":"040101","TIME":"202301","DATA_VALUE":"1,928.03","UNIT_NAME":"USD/toz"}
	]}}`)
	c := fakeECOS(t, body)
	rows, err := c.Gold(context.Background(), "202301", "202301")
	if err != nil {
		t.Fatalf("Gold: %v", err)
	}
	if len(rows) != 1 || rows[0].Value != "1,928.03" {
		t.Fatalf("unexpected: %+v", rows)
	}
}

func TestCPI(t *testing.T) {
	body := []byte(`{"StatisticSearch":{"list_total_count":1,"row":[
		{"STAT_CODE":"901Y009","ITEM_CODE1":"0","TIME":"202301","DATA_VALUE":"108.52","UNIT_NAME":"2020=100"}
	]}}`)
	c := fakeECOS(t, body)
	rows, err := c.CPI(context.Background(), "202301", "202301")
	if err != nil {
		t.Fatalf("CPI: %v", err)
	}
	if len(rows) != 1 || rows[0].Value != "108.52" {
		t.Fatalf("unexpected: %+v", rows)
	}
}

func TestIncome(t *testing.T) {
	body := []byte(`{"StatisticSearch":{"list_total_count":1,"row":[
		{"STAT_CODE":"901Y117","ITEM_CODE1":"1","TIME":"2023Q1","DATA_VALUE":"4,856.7","UNIT_NAME":"천원"}
	]}}`)
	c := fakeECOS(t, body)
	rows, err := c.Income(context.Background(), "2023Q1", "2023Q1")
	if err != nil {
		t.Fatalf("Income: %v", err)
	}
	if len(rows) != 1 || rows[0].Value != "4,856.7" {
		t.Fatalf("unexpected: %+v", rows)
	}
}

func TestSearchTables(t *testing.T) {
	body := []byte(`{"StatisticTableList":{"list_total_count":1,"row":[
		{"STAT_CODE":"902Y013","STAT_NAME":"국제원자재가격","CYCLE":"D","SRCH_YN":"Y","ORG_NAME":"한국은행"}
	]}}`)
	c := fakeECOS(t, body)
	tables, err := c.SearchTables(context.Background(), "원자재")
	if err != nil {
		t.Fatalf("SearchTables: %v", err)
	}
	if len(tables) != 1 || tables[0].StatCode != "902Y013" {
		t.Fatalf("unexpected: %+v", tables)
	}
}

func TestListItems(t *testing.T) {
	body := []byte(`{"StatisticItemList":{"list_total_count":2,"row":[
		{"STAT_CODE":"902Y013","ITEM_CODE":"AU","ITEM_NAME":"금(Gold)","CYCLE":"D","START_TIME":"200101","END_TIME":"202612"},
		{"STAT_CODE":"902Y013","ITEM_CODE":"CRUDE","ITEM_NAME":"원유","CYCLE":"D","START_TIME":"200101","END_TIME":"202612"}
	]}}`)
	c := fakeECOS(t, body)
	items, err := c.ListItems(context.Background(), "902Y013")
	if err != nil {
		t.Fatalf("ListItems: %v", err)
	}
	if len(items) != 2 || items[0].ItemCode != "AU" {
		t.Fatalf("unexpected: %+v", items)
	}
}

func TestDiscoverGold(t *testing.T) {
	// Fake server that returns tables for SearchTables and items for ListItems
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		path := r.URL.Path
		if strings.Contains(path, "StatisticTableList") {
			w.Write([]byte(`{"StatisticTableList":{"list_total_count":1,"row":[
				{"STAT_CODE":"902Y013","STAT_NAME":"국제원자재가격","CYCLE":"D","SRCH_YN":"Y","ORG_NAME":"한국은행"}
			]}}`))
		} else if strings.Contains(path, "StatisticItemList") {
			w.Write([]byte(`{"StatisticItemList":{"list_total_count":2,"row":[
				{"STAT_CODE":"902Y013","ITEM_CODE":"AU","ITEM_NAME":"금(Gold)","CYCLE":"D","START_TIME":"200101","END_TIME":"202612"},
				{"STAT_CODE":"902Y013","ITEM_CODE":"CRUDE","ITEM_NAME":"원유","CYCLE":"D","START_TIME":"200101","END_TIME":"202612"}
			]}}`))
		}
	}))
	t.Cleanup(srv.Close)
	c := NewClient("testkey")
	c.Endpoint = srv.URL + "/StatisticSearch"

	gc, err := c.DiscoverGold(context.Background())
	if err != nil {
		t.Fatalf("DiscoverGold: %v", err)
	}
	if gc == nil {
		t.Fatal("expected gold code, got nil")
	}
	if gc.StatCode != "902Y013" || gc.ItemCode != "AU" || gc.Cycle != "D" {
		t.Fatalf("unexpected: %+v", gc)
	}
}

func TestIsGoldItem(t *testing.T) {
	tests := []struct {
		name string
		want bool
	}{
		{"금(Gold)", true},
		{"금가격", true},
		{"Gold", true},
		{"금리", false},
		{"금융기관", false},
		{"현금", false},
		{"기금", false},
		{"원유", false},
	}
	for _, tt := range tests {
		if got := IsGoldItem(tt.name); got != tt.want {
			t.Errorf("IsGoldItem(%q) = %v, want %v", tt.name, got, tt.want)
		}
	}
}
