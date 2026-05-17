package main

import (
	"github.com/mark3labs/mcp-go/server"
)

func NewServer(client *Client) *server.MCPServer {
	srv := server.NewMCPServer(
		"kagi-mcp",
		version,
		server.WithToolCapabilities(true),
		server.WithInstructions(`Kagi Search MCP server. Use kagi_search to run web/image/video/news/podcast searches via Kagi.

- Default workflow is "search" (general web). Other workflows: "images", "videos", "news", "podcasts".
- Use page (1-10) for pagination; limit (1-1024) caps results per call.
- region uses ISO 3166-1 Alpha-2 codes (e.g. "US", "GB"). See https://help.kagi.com/api/regions.
- published_after / published_before take YYYY-MM-DD dates.
- lens_id applies a built-in or shared Kagi lens.
- Each call is billed against your Kagi API quota.`),
	)
	registerTools(srv, client)
	return srv
}
