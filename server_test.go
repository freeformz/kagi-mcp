package main

import "testing"

func TestNewServer_RegistersKagiSearchTool(t *testing.T) {
	srv := NewServer(NewClient("k", "http://example.invalid"))
	tools := srv.ListTools()
	if _, ok := tools["kagi_search"]; !ok {
		got := make([]string, 0, len(tools))
		for n := range tools {
			got = append(got, n)
		}
		t.Fatalf("kagi_search tool not registered; have: %v", got)
	}
}
