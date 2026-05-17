package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	openapi "github.com/kagisearch/kagi-openapi-golang"
)

func TestClient_Search_AuthAndBody(t *testing.T) {
	var (
		gotAuth   string
		gotMethod string
		gotPath   string
		gotBody   map[string]any
	)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		gotMethod = r.Method
		gotPath = r.URL.Path
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"meta":{"trace_id":"t","node":"n","ms":1},"data":{}}`))
	}))
	defer srv.Close()

	client := NewClient("secret", srv.URL)
	req := openapi.NewSearchRequest("golang mcp")
	req.SetWorkflow("news")
	req.SetPage(2)
	req.SetLimit(50)
	filters := openapi.SearchRequestFilters{}
	filters.SetRegion("US")
	filters.SetAfter("2026-01-01")
	req.SetFilters(filters)

	resp, err := client.Search(t.Context(), req)
	if err != nil {
		t.Fatalf("Search returned error: %v", err)
	}
	if resp == nil {
		t.Fatal("expected non-nil response")
	}

	if gotAuth != "Bearer secret" {
		t.Errorf("Authorization header = %q, want %q", gotAuth, "Bearer secret")
	}
	if gotMethod != http.MethodPost {
		t.Errorf("method = %s, want POST", gotMethod)
	}
	if gotPath != "/search" {
		t.Errorf("path = %s, want /search", gotPath)
	}
	if gotBody["query"] != "golang mcp" {
		t.Errorf("body.query = %v, want %q", gotBody["query"], "golang mcp")
	}
	if gotBody["workflow"] != "news" {
		t.Errorf("body.workflow = %v, want news", gotBody["workflow"])
	}
	if gotBody["page"] != float64(2) {
		t.Errorf("body.page = %v, want 2", gotBody["page"])
	}
	if gotBody["limit"] != float64(50) {
		t.Errorf("body.limit = %v, want 50", gotBody["limit"])
	}
	f, ok := gotBody["filters"].(map[string]any)
	if !ok {
		t.Fatalf("body.filters not a map: %T", gotBody["filters"])
	}
	if f["region"] != "US" {
		t.Errorf("filters.region = %v, want US", f["region"])
	}
	if f["after"] != "2026-01-01" {
		t.Errorf("filters.after = %v, want 2026-01-01", f["after"])
	}
}

func TestClient_Search_APIError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error":[{"code":"401","msg":"invalid api key"}]}`))
	}))
	defer srv.Close()

	client := NewClient("bad", srv.URL)
	_, err := client.Search(t.Context(), openapi.NewSearchRequest("hello"))
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "kagi search") {
		t.Errorf("error not wrapped with 'kagi search': %v", err)
	}
}

func TestNewClient_UsesDefaultBaseURLWhenEmpty(t *testing.T) {
	c := NewClient("k", "")
	if c == nil || c.api == nil {
		t.Fatal("client or api is nil")
	}
	// Default base URL should be the Kagi-hosted one.
	if len(c.api.GetConfig().Servers) == 0 {
		t.Fatal("no servers configured")
	}
	got := c.api.GetConfig().Servers[0].URL
	if !strings.Contains(got, "kagi.com") {
		t.Errorf("default server URL = %q, expected to contain kagi.com", got)
	}
}
