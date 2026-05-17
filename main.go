package main

import (
	"fmt"
	"os"

	"github.com/mark3labs/mcp-go/server"
	"github.com/spf13/cobra"
)

var version = "dev"

func main() {
	rootCmd := &cobra.Command{
		Use:   "kagi-mcp",
		Short: "Kagi Search MCP server for AI agents",
		Long:  "kagi-mcp is an MCP server that exposes the Kagi v1 Search API as a tool for AI agents.",
	}

	rootCmd.AddCommand(mcpCmd())

	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func mcpCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "mcp",
		Short: "Start MCP server (stdio)",
		RunE: func(cmd *cobra.Command, args []string) error {
			apiKey := os.Getenv("KAGI_API_KEY")
			if apiKey == "" {
				return fmt.Errorf("KAGI_API_KEY environment variable is required")
			}
			baseURL := os.Getenv("KAGI_API_BASE_URL")

			client := NewClient(apiKey, baseURL)
			srv := NewServer(client)

			return server.ServeStdio(srv)
		},
	}
}
