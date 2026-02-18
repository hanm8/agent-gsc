# agent-gsc Go Implementation Design

Date: 2026-02-19

## Overview

Go reimplementation of the `agent-gsc` CLI described in `gsc.md`. A simple, stateless CLI for querying Google Search Console — one command = one API call → stdout.

## Technology Choices

| Concern | Choice | Rationale |
|---|---|---|
| CLI framework | cobra + pflag | Industry standard, hierarchical subcommands, auto help/completions |
| Auth | google.golang.org/api oauth2 + service account | Official library, handles token refresh |
| API client | google.golang.org/api/webmasters/v3 | Typed structs, maintained by Google |
| Output | encoding/json, encoding/csv, tabwriter | Zero extra deps for formatting |

## Project Structure

```
agent-gsc/
├── main.go
├── cmd/
│   ├── root.go        # global flags: --json, --csv, --verbose, --config-dir
│   ├── auth.go        # auth, auth status, auth revoke
│   ├── sites.go       # sites list/get/add/delete
│   ├── query.go       # query (search analytics)
│   ├── inspect.go     # inspect (URL inspection)
│   └── sitemaps.go    # sitemaps list/get/submit/delete
├── internal/
│   ├── auth/
│   │   ├── auth.go           # GetClient() → *http.Client
│   │   ├── oauth2.go         # browser flow, token save/load
│   │   └── serviceaccount.go # GOOGLE_APPLICATION_CREDENTIALS
│   ├── gsc/
│   │   └── client.go         # thin wrapper over webmasters/v3 API
│   └── output/
│       └── output.go         # Print(data any, format string)
├── go.mod
└── go.sum
```

## Data Flow

```
cmd/*.go (parse flags)
    → auth.GetClient() → *http.Client
    → gsc.Client.Method() → typed response
    → output.Print(response, format)
    → stdout
```

No global state. No daemon. No inter-command communication.

## Auth Resolution Order

1. `GOOGLE_APPLICATION_CREDENTIALS` env var → service account flow
2. `~/.agent-gsc/token.json` exists → OAuth2 token flow
3. Neither → stderr: "Run `agent-gsc auth` to authenticate" + exit 1

## Output Formatting

- **Default (table):** `text/tabwriter` aligned columns, command-specific headers
- **`--json`:** `{"success":true,"data":...}` envelope via `encoding/json`
- **`--csv`:** header row + data rows via `encoding/csv`

## Error Handling

- All errors: exit code 1, message to stderr
- With `--json`: `{"success":false,"error":"<message>"}` to stdout (agent-parseable)

## Commands Summary

| Command | API endpoint |
|---|---|
| `auth` | OAuth2 browser flow |
| `auth status` | local token/credentials check |
| `auth revoke` | delete token file |
| `sites list` | `GET /sites` |
| `sites get <url>` | `GET /sites/<url>` |
| `sites add <url>` | `PUT /sites/<url>` |
| `sites delete <url>` | `DELETE /sites/<url>` |
| `query <site> [opts]` | `POST /sites/<url>/searchAnalytics/query` |
| `inspect <site> <url>` | `POST /urlInspection/index:inspect` |
| `sitemaps list <site>` | `GET /sites/<url>/sitemaps` |
| `sitemaps get <site> <sitemap>` | `GET /sites/<url>/sitemaps/<sitemap>` |
| `sitemaps submit <site> <sitemap>` | `PUT /sites/<url>/sitemaps/<sitemap>` |
| `sitemaps delete <site> <sitemap>` | `DELETE /sites/<url>/sitemaps/<sitemap>` |

## Global Flags

| Flag | Description |
|---|---|
| `--json` | JSON output |
| `--csv` | CSV output |
| `--verbose` | Show request/response details |
| `--config-dir <path>` | Config dir (default: `~/.agent-gsc`) |
