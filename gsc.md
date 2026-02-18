# agent-gsc

Google Search Console CLI for AI agents. Fast, stateless commands for querying search analytics, inspecting URLs, managing sitemaps, and listing sites.

Built in Go — single binary, no runtime required.

## Installation

Download the latest binary for your platform from [GitHub Releases](https://github.com/hanm8/agent-gsc/releases/latest):

```bash
# macOS (Apple Silicon)
curl -L https://github.com/hanm8/agent-gsc/releases/latest/download/agent-gsc-darwin-arm64 \
  -o /usr/local/bin/agent-gsc && chmod +x /usr/local/bin/agent-gsc

# macOS (Intel)
curl -L https://github.com/hanm8/agent-gsc/releases/latest/download/agent-gsc-darwin-amd64 \
  -o /usr/local/bin/agent-gsc && chmod +x /usr/local/bin/agent-gsc

# Linux (amd64)
curl -L https://github.com/hanm8/agent-gsc/releases/latest/download/agent-gsc-linux-amd64 \
  -o /usr/local/bin/agent-gsc && chmod +x /usr/local/bin/agent-gsc
```

Then authenticate (one-time):

```bash
agent-gsc auth              # OAuth2 browser flow
```

Or with a service account:

```bash
export GOOGLE_APPLICATION_CREDENTIALS=/path/to/service-account.json
agent-gsc sites list        # Ready to go
```

## Build from Source

Requires Go 1.21+.

```bash
git clone https://github.com/hanm8/agent-gsc.git
cd agent-gsc
make build CLIENT_ID=<your-oauth2-client-id> CLIENT_SECRET=<your-oauth2-client-secret>
```

OAuth2 credentials are obtained from [Google Cloud Console](https://console.cloud.google.com) → APIs & Services → Credentials → Create OAuth 2.0 Client ID (Desktop app). Enable the Search Console API first.

## Quick Start

```
agent-gsc sites list                                          # List all properties
agent-gsc query sc-domain:example.com --days 7                # Last 7 days performance
agent-gsc query sc-domain:example.com -d query -d page        # By query + page
agent-gsc inspect sc-domain:example.com https://example.com/  # URL index status
agent-gsc sitemaps list sc-domain:example.com                 # List sitemaps
```

## Commands

### Auth

```
agent-gsc auth                    # Run OAuth2 browser flow, save token
agent-gsc auth status             # Show current auth method + account
agent-gsc auth revoke             # Remove saved token
```

### Sites

```
agent-gsc sites list              # List all properties with permission levels
agent-gsc sites get <site-url>    # Get details for a specific property
agent-gsc sites add <site-url>    # Add a property
agent-gsc sites delete <site-url> # Remove a property
```

### Search Analytics (query)

```
agent-gsc query <site-url> [options]
```

**Options:**

| Option | Description | Default |
|---|---|---|
| `--start <YYYY-MM-DD>` | Start date | 7 days ago |
| `--end <YYYY-MM-DD>` | End date | today |
| `--days <n>` | Shorthand: last N days (overrides start/end) | - |
| `-d, --dimension <dim>` | Dimensions (repeatable): `query`, `page`, `country`, `device`, `date`, `searchAppearance` | - |
| `--type <type>` | Search type: `web`, `image`, `video`, `news`, `discover`, `googleNews` | `web` |
| `--limit <n>` | Max rows | `1000` |
| `--offset <n>` | Start row for pagination | `0` |
| `--filter <expr>` | Filter expression (repeatable), format: `dimension:operator:value` | - |
| `--aggregate <type>` | Aggregation: `auto`, `byPage`, `byProperty` | `auto` |
| `--data-state <state>` | Data freshness: `all` (includes fresh data), `final` | `final` |

**Filter operators:** `equals`, `contains`, `notEquals`, `notContains`, `includingRegex`, `excludingRegex`

**Examples:**

```
# Top queries last 28 days
agent-gsc query sc-domain:example.com --days 28 -d query --limit 50

# Page performance with country breakdown
agent-gsc query sc-domain:example.com -d page -d country --start 2025-01-01 --end 2025-01-31

# Mobile-only traffic
agent-gsc query sc-domain:example.com -d query --filter device:equals:MOBILE

# Regex filter for branded queries
agent-gsc query sc-domain:example.com -d query --filter query:includingRegex:"brand|Brand"

# Daily click trend
agent-gsc query sc-domain:example.com -d date --days 30

# Discover feed performance
agent-gsc query sc-domain:example.com -d page --type discover --days 7

# Paginate through all results
agent-gsc query sc-domain:example.com -d query --limit 25000 --offset 0
```

### URL Inspection (inspect)

```
agent-gsc inspect <site-url> <inspection-url> [options]
```

| Option | Description | Default |
|---|---|---|
| `--lang <code>` | Language code for results | `en` |

**Output includes:** index status verdict, coverage state, robots.txt state, crawl time, canonical URL, mobile usability, rich results.

**Examples:**

```
# Check index status
agent-gsc inspect sc-domain:example.com https://example.com/blog/post-1

# Japanese language results
agent-gsc inspect sc-domain:example.com https://example.com/ja/page --lang ja
```

### Sitemaps

```
agent-gsc sitemaps list <site-url>                    # List all sitemaps
agent-gsc sitemaps get <site-url> <sitemap-url>       # Get sitemap details
agent-gsc sitemaps submit <site-url> <sitemap-url>    # Submit a sitemap
agent-gsc sitemaps delete <site-url> <sitemap-url>    # Delete a sitemap
```

**Examples:**

```
agent-gsc sitemaps list sc-domain:example.com
agent-gsc sitemaps submit sc-domain:example.com https://example.com/sitemap.xml
agent-gsc sitemaps delete sc-domain:example.com https://example.com/old-sitemap.xml
```

## Global Options

| Option | Description |
|---|---|
| `--json` | Machine-readable JSON output (for AI agents) |
| `--csv` | CSV output (for spreadsheets/piping) |
| `--verbose` | Show request/response details |
| `--config-dir <path>` | Config directory (default: `~/.agent-gsc`) |

## Agent Mode

Use `--json` for structured output that agents can parse:

```
agent-gsc sites list --json
# {"success":true,"data":[{"siteUrl":"sc-domain:example.com","permissionLevel":"siteOwner"}]}

agent-gsc query sc-domain:example.com -d query --days 7 --json
# {"success":true,"data":{"rows":[{"keys":["best coffee"],"clicks":142,"impressions":3200,"ctr":0.044,"position":4.2},...]}}}

agent-gsc inspect sc-domain:example.com https://example.com/page --json
# {"success":true,"data":{"indexStatusResult":{"verdict":"PASS","coverageState":"Submitted and indexed",...}}}
```

### Optimal AI Workflow

```
# 1. Discover available properties
agent-gsc sites list --json

# 2. Query performance data
agent-gsc query sc-domain:example.com -d query -d page --days 7 --json

# 3. Inspect specific URLs that need attention
agent-gsc inspect sc-domain:example.com https://example.com/problem-page --json

# 4. Check sitemap health
agent-gsc sitemaps list sc-domain:example.com --json
```

## Environment Variables

| Variable | Description |
|---|---|
| `GOOGLE_APPLICATION_CREDENTIALS` | Path to service account JSON key |
| `AGENT_GSC_CONFIG_DIR` | Custom config directory |
| `AGENT_GSC_SITE` | Default site URL (skip passing `<site-url>` every time) |
| `GSC_CLIENT_ID` | OAuth2 client ID (overrides embedded credentials) |
| `GSC_CLIENT_SECRET` | OAuth2 client secret (overrides embedded credentials) |

## Authentication

### Option 1: OAuth2 (Interactive — for personal use)

```
agent-gsc auth
# Opens browser → Google sign-in → token saved to ~/.agent-gsc/token.json
```

### Option 2: Service Account (Headless — for automation/CI)

```
# 1. Create service account in Google Cloud Console
# 2. Enable Search Console API
# 3. Add service account email as owner in Search Console
# 4. Set env var
export GOOGLE_APPLICATION_CREDENTIALS=/path/to/key.json
```

## Architecture

Simple stateless CLI written in Go. Each command = one API call → stdout.

```
agent-gsc <command> [args] [options]
       │
       ▼
  Auth (service account or OAuth2 token)
       │
       ▼
  Google Search Console API (webmasters/v3 + searchconsole/v1)
       │
       ▼
  stdout (human table, --json, or --csv)
```

```
agent-gsc/
├── main.go
├── cmd/               # one file per command group
│   ├── root.go        # global flags, error handling
│   ├── auth.go
│   ├── sites.go
│   ├── query.go
│   ├── inspect.go
│   └── sitemaps.go
└── internal/
    ├── auth/          # OAuth2 browser flow + service account
    ├── gsc/           # API client wrapper
    └── output/        # table / json / csv formatting
```

No daemon. No state between commands. No runtime required.

## Rate Limits

Google Search Console API: 1,200 queries/min, 2,000 queries/day per property.
URL Inspection: 2,000 inspections/day per property, 600/min.
