package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
)

func TestKagiSearch_RequiresQuery(t *testing.T) {
	handler := handleKagiSearch(NewClient("k", "http://example.invalid"))
	req := mcp.CallToolRequest{}
	req.Params.Arguments = map[string]any{}

	result, err := handler(t.Context(), req)
	if err != nil {
		t.Fatal(err)
	}
	if !result.IsError {
		t.Fatal("expected error for missing query")
	}
	if got := result.Content[0].(mcp.TextContent).Text; got != "query is required" {
		t.Errorf("got %q", got)
	}
}

func TestKagiSearch_Validation(t *testing.T) {
	handler := handleKagiSearch(NewClient("k", "http://example.invalid"))

	tests := []struct {
		name string
		args map[string]any
		want string
	}{
		{
			name: "bad workflow",
			args: map[string]any{"query": "q", "workflow": "bogus"},
			want: `workflow must be one of search/images/videos/news/podcasts, got "bogus"`,
		},
		{
			name: "bad format",
			args: map[string]any{"query": "q", "format": "xml"},
			want: `format must be json or markdown, got "xml"`,
		},
		{
			name: "page too low",
			args: map[string]any{"query": "q", "page": float64(0)},
			want: "page must be between 1 and 10",
		},
		{
			name: "page too high",
			args: map[string]any{"query": "q", "page": float64(11)},
			want: "page must be between 1 and 10",
		},
		{
			name: "limit too low",
			args: map[string]any{"query": "q", "limit": float64(0)},
			want: "limit must be between 1 and 1024",
		},
		{
			name: "limit too high",
			args: map[string]any{"query": "q", "limit": float64(2000)},
			want: "limit must be between 1 and 1024",
		},
		{
			name: "timeout too low",
			args: map[string]any{"query": "q", "timeout": float64(0.1)},
			want: "timeout must be between 0.5 and 4 seconds",
		},
		{
			name: "timeout too high",
			args: map[string]any{"query": "q", "timeout": float64(5)},
			want: "timeout must be between 0.5 and 4 seconds",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := mcp.CallToolRequest{}
			req.Params.Arguments = tt.args
			result, err := handler(t.Context(), req)
			if err != nil {
				t.Fatal(err)
			}
			if !result.IsError {
				t.Fatalf("expected error, got success: %v", result.Content)
			}
			got := result.Content[0].(mcp.TextContent).Text
			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestKagiSearch_SuccessAndFieldMapping(t *testing.T) {
	var captured map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&captured)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"meta":{"trace_id":"abc","node":"x","ms":42},"data":{"search":[]}}`))
	}))
	defer srv.Close()

	handler := handleKagiSearch(NewClient("k", srv.URL))
	req := mcp.CallToolRequest{}
	req.Params.Arguments = map[string]any{
		"query":            "claude code",
		"workflow":         "videos",
		"format":           "json",
		"page":             float64(3),
		"limit":            float64(20),
		"timeout":          float64(2.5),
		"safe_search":      false,
		"lens_id":          "lens-123",
		"region":           "GB",
		"published_after":  "2026-01-01",
		"published_before": "2026-12-31",
	}

	result, err := handler(t.Context(), req)
	if err != nil {
		t.Fatal(err)
	}
	if result.IsError {
		t.Fatalf("unexpected error result: %v", result.Content)
	}

	if captured["query"] != "claude code" {
		t.Errorf("query = %v", captured["query"])
	}
	if captured["workflow"] != "videos" {
		t.Errorf("workflow = %v", captured["workflow"])
	}
	if captured["format"] != "json" {
		t.Errorf("format = %v", captured["format"])
	}
	if captured["page"] != float64(3) {
		t.Errorf("page = %v", captured["page"])
	}
	if captured["limit"] != float64(20) {
		t.Errorf("limit = %v", captured["limit"])
	}
	if captured["safe_search"] != false {
		t.Errorf("safe_search = %v", captured["safe_search"])
	}
	if captured["lens_id"] != "lens-123" {
		t.Errorf("lens_id = %v", captured["lens_id"])
	}
	if to, ok := captured["timeout"].(float64); !ok || to < 2.49 || to > 2.51 {
		t.Errorf("timeout = %v", captured["timeout"])
	}
	f, ok := captured["filters"].(map[string]any)
	if !ok {
		t.Fatalf("filters not a map: %T", captured["filters"])
	}
	if f["region"] != "GB" || f["after"] != "2026-01-01" || f["before"] != "2026-12-31" {
		t.Errorf("filters = %v", f)
	}

	// Output should be JSON text containing the response.
	text := result.Content[0].(mcp.TextContent).Text
	if !strings.Contains(text, `"trace_id"`) {
		t.Errorf("output missing trace_id: %s", text)
	}
}

func TestKagiSearch_NoFiltersWhenAllEmpty(t *testing.T) {
	var captured map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&captured)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"meta":{"trace_id":"t","node":"n","ms":1},"data":{}}`))
	}))
	defer srv.Close()

	handler := handleKagiSearch(NewClient("k", srv.URL))
	req := mcp.CallToolRequest{}
	req.Params.Arguments = map[string]any{"query": "q"}

	if _, err := handler(t.Context(), req); err != nil {
		t.Fatal(err)
	}
	if _, ok := captured["filters"]; ok {
		t.Errorf("filters should be absent when no region/after/before given, got %v", captured["filters"])
	}
}

func TestKagiSearch_UpstreamErrorPropagates(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"error":[{"code":"500","msg":"boom"}]}`))
	}))
	defer srv.Close()

	handler := handleKagiSearch(NewClient("k", srv.URL))
	req := mcp.CallToolRequest{}
	req.Params.Arguments = map[string]any{"query": "q"}

	result, err := handler(t.Context(), req)
	if err != nil {
		t.Fatal(err)
	}
	if !result.IsError {
		t.Fatal("expected IsError=true")
	}
	if !strings.Contains(result.Content[0].(mcp.TextContent).Text, "kagi search failed") {
		t.Errorf("error message not surfaced: %s", result.Content[0].(mcp.TextContent).Text)
	}
}
