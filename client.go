package main

import (
	"context"
	"fmt"

	openapi "github.com/kagisearch/kagi-openapi-golang"
)

type Client struct {
	api    *openapi.APIClient
	apiKey string
}

func NewClient(apiKey, baseURL string) *Client {
	cfg := openapi.NewConfiguration()
	if baseURL != "" {
		cfg.Servers = openapi.ServerConfigurations{{URL: baseURL}}
	}
	return &Client{
		api:    openapi.NewAPIClient(cfg),
		apiKey: apiKey,
	}
}

func (c *Client) authCtx(ctx context.Context) context.Context {
	return context.WithValue(ctx, openapi.ContextAccessToken, c.apiKey)
}

func (c *Client) Search(ctx context.Context, req *openapi.SearchRequest) (*openapi.Search200Response, error) {
	resp, _, err := c.api.SearchAPI.Search(c.authCtx(ctx)).SearchRequest(*req).Execute()
	if err != nil {
		return nil, fmt.Errorf("kagi search: %w", err)
	}
	return resp, nil
}
