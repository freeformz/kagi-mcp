# kagi-mcp

A [Kagi Search](https://kagi.com/) [MCP](https://modelcontextprotocol.io/) server for AI agents, built in Go. Exposes the [Kagi v1 Search API](https://kagi.redocly.app/openapi/search/search) as a tool so agents can run web, image, video, news, and podcast searches via Kagi.

## Features

- **Single tool, all workflows**: `kagi_search` accepts a `workflow` arg (`search`/`images`/`videos`/`news`/`podcasts`)
- **Lens support**: apply a built-in or shared Kagi lens via `lens_id`
- **Targeted filters**: `region` (ISO 3166-1 Alpha-2), `published_after`, `published_before`
- **Pagination and result caps**: `page` (1–10), `limit` (1–1024)
- **NSFW filter** and configurable server-side `timeout`
- **Simple configuration**: one environment variable (`KAGI_API_KEY`)

## MCP Tools

| Tool | Description |
|------|-------------|
| `kagi_search` | Search the web via the Kagi Search API. Returns Kagi's structured results as JSON. |

## Install

```sh
go install github.com/freeformz/kagi-mcp@latest
```

Or pull the Docker image:

```sh
docker pull ghcr.io/freeformz/kagi-mcp:latest
```

## Configure

You need a [Kagi API key](https://kagi.com/settings/api_keys). API usage is metered against your Kagi account — see [Kagi API pricing](https://kagi.com/api/pricing).

Add to your project's `.mcp.json`:

```json
{
  "mcpServers": {
    "kagi": {
      "type": "stdio",
      "command": "kagi-mcp",
      "args": ["mcp"],
      "env": {
        "KAGI_API_KEY": "your-api-key"
      }
    }
  }
}
```

### Docker

```json
{
  "mcpServers": {
    "kagi": {
      "type": "stdio",
      "command": "docker",
      "args": ["run", "--rm", "-i", "-e", "KAGI_API_KEY", "ghcr.io/freeformz/kagi-mcp:latest", "mcp"],
      "env": {
        "KAGI_API_KEY": "your-api-key"
      }
    }
  }
}
```

## `kagi_search` Parameters

| Parameter | Type | Description |
|-----------|------|-------------|
| `query` | string (required) | Search query |
| `workflow` | string | `search` (default), `images`, `videos`, `news`, `podcasts` |
| `format` | string | `json` (default) or `markdown` (experimental) |
| `page` | number | Page number, 1–10 |
| `limit` | number | Max results to return, 1–1024 |
| `timeout` | number | Server-side timeout in seconds, 0.5–4 |
| `safe_search` | boolean | Filter NSFW content (default: true) |
| `lens_id` | string | Built-in lens identifier or shareable lens ID |
| `region` | string | Filter by ISO 3166-1 Alpha-2 country code (e.g. `US`, `GB`) |
| `published_after` | string | YYYY-MM-DD; only results published/updated on or after this date |
| `published_before` | string | YYYY-MM-DD; only results published/updated on or before this date |

## Environment Variables

| Variable | Required | Description |
|----------|----------|-------------|
| `KAGI_API_KEY` | Yes | Your Kagi API key from [kagi.com/settings/api_keys](https://kagi.com/settings/api_keys) |
| `KAGI_API_BASE_URL` | No | Override the API base URL (default: `https://kagi.com/api/v1`); useful for testing |

## License

MIT
