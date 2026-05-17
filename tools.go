package main

import (
	"context"
	"encoding/json"
	"fmt"

	openapi "github.com/kagisearch/kagi-openapi-golang"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

var (
	validWorkflows = map[string]struct{}{
		"search": {}, "images": {}, "videos": {}, "news": {}, "podcasts": {},
	}
	validFormats = map[string]struct{}{
		"json": {}, "markdown": {},
	}
)

func registerTools(srv *server.MCPServer, client *Client) {
	srv.AddTool(
		mcp.NewTool("kagi_search",
			mcp.WithDescription("Search the web via the Kagi Search API. Returns Kagi's structured results (search, infobox, related questions, etc.) as JSON."),
			mcp.WithString("query", mcp.Description("Search query"), mcp.Required()),
			mcp.WithString("workflow", mcp.Description(`Result type: "search" (default), "images", "videos", "news", or "podcasts"`)),
			mcp.WithString("format", mcp.Description(`Response format: "json" (default) or "markdown" (experimental)`)),
			mcp.WithNumber("page", mcp.Description("Page number, 1-10")),
			mcp.WithNumber("limit", mcp.Description("Max results to return, 1-1024")),
			mcp.WithNumber("timeout", mcp.Description("Server-side timeout in seconds, 0.5-4")),
			mcp.WithBoolean("safe_search", mcp.Description("Filter NSFW content (default: true)")),
			mcp.WithString("lens_id", mcp.Description("Built-in lens identifier or shareable lens ID")),
			mcp.WithString("region", mcp.Description("Filter results by region using an ISO 3166-1 Alpha-2 country code (e.g. \"US\", \"GB\")")),
			mcp.WithString("published_after", mcp.Description("Filter results published/updated on or after this date (YYYY-MM-DD)")),
			mcp.WithString("published_before", mcp.Description("Filter results published/updated on or before this date (YYYY-MM-DD)")),
		),
		handleKagiSearch(client),
	)
}

func handleKagiSearch(client *Client) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		query := request.GetString("query", "")
		if query == "" {
			return errResult("query is required"), nil
		}

		req := openapi.NewSearchRequest(query)

		if workflow := request.GetString("workflow", ""); workflow != "" {
			if _, ok := validWorkflows[workflow]; !ok {
				return errResult(fmt.Sprintf("workflow must be one of search/images/videos/news/podcasts, got %q", workflow)), nil
			}
			req.SetWorkflow(workflow)
		}

		if format := request.GetString("format", ""); format != "" {
			if _, ok := validFormats[format]; !ok {
				return errResult(fmt.Sprintf("format must be json or markdown, got %q", format)), nil
			}
			req.SetFormat(format)
		}

		args := request.GetArguments()

		if _, ok := args["page"]; ok {
			page := request.GetFloat("page", 0)
			if page < 1 || page > 10 {
				return errResult("page must be between 1 and 10"), nil
			}
			req.SetPage(int32(page))
		}

		if _, ok := args["limit"]; ok {
			limit := request.GetFloat("limit", 0)
			if limit < 1 || limit > 1024 {
				return errResult("limit must be between 1 and 1024"), nil
			}
			req.SetLimit(int32(limit))
		}

		if _, ok := args["timeout"]; ok {
			timeout := request.GetFloat("timeout", 0)
			if timeout < 0.5 || timeout > 4 {
				return errResult("timeout must be between 0.5 and 4 seconds"), nil
			}
			req.SetTimeout(float32(timeout))
		}

		if _, ok := args["safe_search"]; ok {
			req.SetSafeSearch(request.GetBool("safe_search", true))
		}

		if lensID := request.GetString("lens_id", ""); lensID != "" {
			req.SetLensId(lensID)
		}

		region := request.GetString("region", "")
		after := request.GetString("published_after", "")
		before := request.GetString("published_before", "")
		if region != "" || after != "" || before != "" {
			filters := openapi.SearchRequestFilters{}
			if region != "" {
				filters.SetRegion(region)
			}
			if after != "" {
				filters.SetAfter(after)
			}
			if before != "" {
				filters.SetBefore(before)
			}
			req.SetFilters(filters)
		}

		resp, err := client.Search(ctx, req)
		if err != nil {
			return errResult(fmt.Sprintf("kagi search failed: %s", err)), nil
		}
		return jsonResult(resp)
	}
}

func errResult(msg string) *mcp.CallToolResult {
	return &mcp.CallToolResult{
		Content: []mcp.Content{mcp.NewTextContent(msg)},
		IsError: true,
	}
}

func jsonResult(v any) (*mcp.CallToolResult, error) {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("marshal result: %w", err)
	}
	return mcp.NewToolResultText(string(b)), nil
}
