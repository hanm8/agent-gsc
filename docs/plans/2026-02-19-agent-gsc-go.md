# agent-gsc Go Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Build a Go CLI tool `agent-gsc` that wraps Google Search Console API with table/JSON/CSV output, matching the spec in `gsc.md`.

**Architecture:** cobra CLI with 5 command groups (auth, sites, query, inspect, sitemaps), `internal/gsc` API wrapper around `google.golang.org/api/webmasters/v3`, `internal/auth` for OAuth2+service account, `internal/output` for table/json/csv formatting.

**Tech Stack:** Go 1.25, github.com/spf13/cobra, google.golang.org/api/webmasters/v3, golang.org/x/oauth2/google

---

## Task 1: Add dependencies

**Files:**
- Modify: `go.mod`

**Step 1: Add all required packages**

```bash
go get github.com/spf13/cobra@latest
go get google.golang.org/api/webmasters/v3
go get golang.org/x/oauth2
go get golang.org/x/oauth2/google
```

**Step 2: Tidy**

```bash
go mod tidy
```

**Step 3: Commit**

```bash
git add go.mod go.sum
git commit -m "chore: add cobra and Google API dependencies"
```

---

## Task 2: Entry point + root command

**Files:**
- Create: `main.go`
- Create: `cmd/root.go`

**Step 1: Create main.go**

```go
package main

import "github.com/hanm8/agent-gsc/cmd"

func main() {
	cmd.Execute()
}
```

**Step 2: Create cmd/root.go**

```go
package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

// Global flags — read by all subcommands via these package-level vars.
var (
	flagJSON      bool
	flagCSV       bool
	flagVerbose   bool
	flagConfigDir string
)

var rootCmd = &cobra.Command{
	Use:   "agent-gsc",
	Short: "Google Search Console CLI for AI agents",
	Long:  "Fast, stateless commands for querying search analytics, inspecting URLs,\nmanaging sitemaps, and listing sites.",
}

// Execute is the entry point called from main.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	defaultConfigDir := os.Getenv("AGENT_GSC_CONFIG_DIR")
	if defaultConfigDir == "" {
		home, _ := os.UserHomeDir()
		defaultConfigDir = home + "/.agent-gsc"
	}

	rootCmd.PersistentFlags().BoolVar(&flagJSON, "json", false, "Machine-readable JSON output")
	rootCmd.PersistentFlags().BoolVar(&flagCSV, "csv", false, "CSV output")
	rootCmd.PersistentFlags().BoolVar(&flagVerbose, "verbose", false, "Show request/response details")
	rootCmd.PersistentFlags().StringVar(&flagConfigDir, "config-dir", defaultConfigDir, "Config directory (default: ~/.agent-gsc)")
}
```

**Step 3: Build and verify help text**

```bash
go build -o agent-gsc .
./agent-gsc --help
```

Expected: usage text with `--json`, `--csv`, `--verbose`, `--config-dir` flags listed.

**Step 4: Commit**

```bash
git add main.go cmd/root.go
git commit -m "feat: root command with global flags"
```

---

## Task 3: Output formatting package

**Files:**
- Create: `internal/output/output.go`
- Create: `internal/output/output_test.go`

**Step 1: Write failing tests**

```go
// internal/output/output_test.go
package output_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/hanm8/agent-gsc/internal/output"
)

func TestPrintJSON_success(t *testing.T) {
	var buf bytes.Buffer
	output.PrintJSON(&buf, map[string]string{"key": "value"})
	var r map[string]any
	if err := json.Unmarshal(buf.Bytes(), &r); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if r["success"] != true {
		t.Errorf("want success=true, got %v", r["success"])
	}
	if r["data"] == nil {
		t.Error("want data field present")
	}
}

func TestPrintJSONError(t *testing.T) {
	var buf bytes.Buffer
	output.PrintJSONError(&buf, "something failed")
	var r map[string]any
	if err := json.Unmarshal(buf.Bytes(), &r); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if r["success"] != false {
		t.Errorf("want success=false, got %v", r["success"])
	}
	if r["error"] != "something failed" {
		t.Errorf("want error='something failed', got %v", r["error"])
	}
}

func TestNewTableWriter(t *testing.T) {
	var buf bytes.Buffer
	w := output.NewTableWriter(&buf)
	fmt.Fprintln(w, "SITE\tPERMISSION")
	fmt.Fprintln(w, "sc-domain:example.com\tsiteOwner")
	w.Flush()
	if !strings.Contains(buf.String(), "sc-domain:example.com") {
		t.Error("expected table output to contain site URL")
	}
}
```

**Step 2: Run to confirm failure**

```bash
go test ./internal/output/...
```

Expected: compile error — package does not exist yet.

**Step 3: Implement output.go**

```go
// internal/output/output.go
package output

import (
	"encoding/json"
	"fmt"
	"io"
	"text/tabwriter"
)

type envelope struct {
	Success bool   `json:"success"`
	Data    any    `json:"data,omitempty"`
	Error   string `json:"error,omitempty"`
}

// PrintJSON writes {"success":true,"data":...} to w.
func PrintJSON(w io.Writer, data any) {
	b, _ := json.Marshal(envelope{Success: true, Data: data})
	fmt.Fprintln(w, string(b))
}

// PrintJSONError writes {"success":false,"error":"..."} to w.
func PrintJSONError(w io.Writer, msg string) {
	b, _ := json.Marshal(envelope{Success: false, Error: msg})
	fmt.Fprintln(w, string(b))
}

// NewTableWriter returns a tabwriter for aligned column output.
// Caller must call Flush() after writing all rows.
func NewTableWriter(w io.Writer) *tabwriter.Writer {
	return tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
}
```

**Step 4: Run tests**

```bash
go test ./internal/output/... -v
```

Expected: all PASS.

**Step 5: Commit**

```bash
git add internal/output/
git commit -m "feat: output formatting package (json/table)"
```

---

## Task 4: Auth — service account + resolution dispatcher

**Files:**
- Create: `internal/auth/auth.go`
- Create: `internal/auth/serviceaccount.go`
- Create: `internal/auth/auth_test.go`

**Step 1: Write failing tests**

```go
// internal/auth/auth_test.go
package auth_test

import (
	"os"
	"testing"

	"github.com/hanm8/agent-gsc/internal/auth"
)

func TestGetClient_noCredentials(t *testing.T) {
	// Clear both auth sources
	os.Unsetenv("GOOGLE_APPLICATION_CREDENTIALS")
	tmpDir := t.TempDir() // empty dir — no token.json

	_, err := auth.GetClient(tmpDir)
	if err == nil {
		t.Fatal("expected error when no credentials configured")
	}
}

func TestGetClient_missingCredFile(t *testing.T) {
	os.Setenv("GOOGLE_APPLICATION_CREDENTIALS", "/nonexistent/path.json")
	defer os.Unsetenv("GOOGLE_APPLICATION_CREDENTIALS")

	tmpDir := t.TempDir()
	_, err := auth.GetClient(tmpDir)
	if err == nil {
		t.Fatal("expected error for nonexistent credentials file")
	}
}
```

**Step 2: Run to confirm failure**

```bash
go test ./internal/auth/...
```

Expected: compile error.

**Step 3: Create internal/auth/serviceaccount.go**

```go
// internal/auth/serviceaccount.go
package auth

import (
	"context"
	"net/http"
	"os"

	"golang.org/x/oauth2/google"
	"google.golang.org/api/webmasters/v3"
)

func serviceAccountClient(ctx context.Context) (*http.Client, error) {
	credFile := os.Getenv("GOOGLE_APPLICATION_CREDENTIALS")
	data, err := os.ReadFile(credFile)
	if err != nil {
		return nil, err
	}
	creds, err := google.CredentialsFromJSON(ctx, data,
		webmasters.WebmastersScope,
		webmasters.WebmastersReadonlyScope,
	)
	if err != nil {
		return nil, err
	}
	return oauth2Client(ctx, creds.TokenSource), nil
}
```

**Step 4: Create internal/auth/auth.go**

```go
// internal/auth/auth.go
package auth

import (
	"context"
	"errors"
	"net/http"
	"os"
	"path/filepath"

	"golang.org/x/oauth2"
)

// Scopes required for all GSC operations.
var Scopes = []string{
	"https://www.googleapis.com/auth/webmasters",
	"https://www.googleapis.com/auth/webmasters.readonly",
}

// GetClient returns an authenticated HTTP client.
// Resolution order:
//  1. GOOGLE_APPLICATION_CREDENTIALS env var → service account
//  2. <configDir>/token.json exists → OAuth2 token
//  3. Neither → error with hint
func GetClient(configDir string) (*http.Client, error) {
	ctx := context.Background()

	if os.Getenv("GOOGLE_APPLICATION_CREDENTIALS") != "" {
		return serviceAccountClient(ctx)
	}

	tokenPath := filepath.Join(configDir, "token.json")
	if _, err := os.Stat(tokenPath); err == nil {
		return oauthClientFromToken(ctx, tokenPath)
	}

	return nil, errors.New("no credentials found — run `agent-gsc auth` or set GOOGLE_APPLICATION_CREDENTIALS")
}

// oauth2Client wraps a TokenSource into an *http.Client.
func oauth2Client(ctx context.Context, ts oauth2.TokenSource) *http.Client {
	return oauth2.NewClient(ctx, ts)
}
```

**Step 5: Run tests**

```bash
go test ./internal/auth/... -v
```

Expected: PASS (the two no-credential tests pass; no network calls made).

**Step 6: Commit**

```bash
git add internal/auth/
git commit -m "feat: auth package — service account + resolution dispatcher"
```

---

## Task 5: Auth — OAuth2 browser flow

**Files:**
- Create: `internal/auth/oauth2.go`

**Note:** OAuth2 for installed apps requires a `client_id` and `client_secret` from a Google Cloud project with the Search Console API enabled. Set these as constants below, or accept them via env vars `GSC_CLIENT_ID` / `GSC_CLIENT_SECRET`. For the initial build, use env vars so no credentials are hardcoded.

**Step 1: Create internal/auth/oauth2.go**

```go
// internal/auth/oauth2.go
package auth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

func oauthConfig() (*oauth2.Config, error) {
	clientID := os.Getenv("GSC_CLIENT_ID")
	clientSecret := os.Getenv("GSC_CLIENT_SECRET")
	if clientID == "" || clientSecret == "" {
		return nil, errors.New("GSC_CLIENT_ID and GSC_CLIENT_SECRET env vars required for OAuth2 flow")
	}
	return &oauth2.Config{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		Scopes:       Scopes,
		Endpoint:     google.Endpoint,
		RedirectURL:  "http://localhost:0", // overridden per-run with actual port
	}, nil
}

// RunOAuthFlow opens the browser, starts a local callback server,
// exchanges the code for a token, and saves it to configDir/token.json.
func RunOAuthFlow(configDir string) error {
	cfg, err := oauthConfig()
	if err != nil {
		return err
	}

	// Bind to a random available port.
	listener, err := net.Listen("tcp", "localhost:0")
	if err != nil {
		return fmt.Errorf("could not bind local port: %w", err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	cfg.RedirectURL = fmt.Sprintf("http://localhost:%d/callback", port)

	codeCh := make(chan string, 1)
	errCh := make(chan error, 1)

	srv := &http.Server{}
	http.HandleFunc("/callback", func(w http.ResponseWriter, r *http.Request) {
		code := r.URL.Query().Get("code")
		if code == "" {
			errCh <- errors.New("no code in callback")
			http.Error(w, "no code", 400)
			return
		}
		fmt.Fprintln(w, "Authentication successful! You can close this tab.")
		codeCh <- code
	})
	go func() { srv.Serve(listener) }()

	authURL := cfg.AuthCodeURL("state", oauth2.AccessTypeOffline)
	fmt.Println("Opening browser for Google authentication...")
	fmt.Println("If the browser does not open, visit:\n  " + authURL)
	openBrowser(authURL)

	select {
	case code := <-codeCh:
		srv.Close()
		ctx := context.Background()
		token, err := cfg.Exchange(ctx, code)
		if err != nil {
			return fmt.Errorf("token exchange failed: %w", err)
		}
		return saveToken(configDir, token)
	case err := <-errCh:
		srv.Close()
		return err
	case <-time.After(2 * time.Minute):
		srv.Close()
		return errors.New("timed out waiting for browser callback")
	}
}

func oauthClientFromToken(ctx context.Context, tokenPath string) (*http.Client, error) {
	cfg, err := oauthConfig()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(tokenPath)
	if err != nil {
		return nil, err
	}
	var token oauth2.Token
	if err := json.Unmarshal(data, &token); err != nil {
		return nil, fmt.Errorf("malformed token file: %w", err)
	}
	ts := cfg.TokenSource(ctx, &token)
	return oauth2Client(ctx, ts), nil
}

func saveToken(configDir string, token *oauth2.Token) error {
	if err := os.MkdirAll(configDir, 0700); err != nil {
		return err
	}
	path := filepath.Join(configDir, "token.json")
	data, err := json.MarshalIndent(token, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0600)
}

func openBrowser(url string) {
	var cmd string
	var args []string
	switch runtime.GOOS {
	case "darwin":
		cmd, args = "open", []string{url}
	case "linux":
		cmd, args = "xdg-open", []string{url}
	default:
		cmd, args = "cmd", []string{"/c", "start", url}
	}
	exec.Command(cmd, args...).Start()
}
```

**Step 2: Build to check compile**

```bash
go build ./...
```

Expected: clean build.

**Step 3: Commit**

```bash
git add internal/auth/oauth2.go
git commit -m "feat: OAuth2 browser flow with local callback server"
```

---

## Task 6: Auth commands

**Files:**
- Create: `cmd/auth.go`

**Step 1: Create cmd/auth.go**

```go
// cmd/auth.go
package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
	"github.com/hanm8/agent-gsc/internal/auth"
	"github.com/hanm8/agent-gsc/internal/output"
)

var authCmd = &cobra.Command{
	Use:   "auth",
	Short: "Run OAuth2 browser flow, save token",
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := auth.RunOAuthFlow(flagConfigDir); err != nil {
			return err
		}
		fmt.Println("Authentication successful. Token saved to", flagConfigDir)
		return nil
	},
}

var authStatusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show current auth method and account",
	RunE: func(cmd *cobra.Command, args []string) error {
		// Check service account first
		if sa := os.Getenv("GOOGLE_APPLICATION_CREDENTIALS"); sa != "" {
			data := map[string]string{
				"method": "service_account",
				"path":   sa,
			}
			if flagJSON {
				output.PrintJSON(os.Stdout, data)
			} else {
				fmt.Printf("Method:  service_account\nPath:    %s\n", sa)
			}
			return nil
		}

		// Check OAuth2 token
		tokenPath := filepath.Join(flagConfigDir, "token.json")
		raw, err := os.ReadFile(tokenPath)
		if err != nil {
			if flagJSON {
				output.PrintJSONError(os.Stdout, "not authenticated")
			} else {
				fmt.Fprintln(os.Stderr, "Not authenticated. Run `agent-gsc auth` or set GOOGLE_APPLICATION_CREDENTIALS.")
			}
			os.Exit(1)
		}

		var tok map[string]any
		json.Unmarshal(raw, &tok)
		data := map[string]any{
			"method":     "oauth2",
			"token_path": tokenPath,
			"token":      tok,
		}
		if flagJSON {
			output.PrintJSON(os.Stdout, data)
		} else {
			fmt.Printf("Method:     oauth2\nToken path: %s\n", tokenPath)
		}
		return nil
	},
}

var authRevokeCmd = &cobra.Command{
	Use:   "revoke",
	Short: "Remove saved OAuth2 token",
	RunE: func(cmd *cobra.Command, args []string) error {
		tokenPath := filepath.Join(flagConfigDir, "token.json")
		if err := os.Remove(tokenPath); err != nil {
			if os.IsNotExist(err) {
				fmt.Println("No token found.")
				return nil
			}
			return err
		}
		fmt.Println("Token removed.")
		return nil
	},
}

func init() {
	authCmd.AddCommand(authStatusCmd)
	authCmd.AddCommand(authRevokeCmd)
	rootCmd.AddCommand(authCmd)
}
```

**Step 2: Build**

```bash
go build ./...
./agent-gsc auth --help
./agent-gsc auth status --help
./agent-gsc auth revoke --help
```

Expected: each subcommand shows correct help text.

**Step 3: Commit**

```bash
git add cmd/auth.go
git commit -m "feat: auth / auth status / auth revoke commands"
```

---

## Task 7: GSC API client wrapper

**Files:**
- Create: `internal/gsc/client.go`

The `webmasters/v3` package covers sites, searchAnalytics, and sitemaps. URL Inspection uses a newer endpoint — we call it via raw HTTP since the Go client library doesn't expose it yet.

**Step 1: Create internal/gsc/client.go**

```go
// internal/gsc/client.go
package gsc

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"google.golang.org/api/option"
	"google.golang.org/api/webmasters/v3"
)

// Client wraps the webmasters/v3 service.
type Client struct {
	svc        *webmasters.Service
	httpClient *http.Client
}

// New creates a Client from an authenticated http.Client.
func New(httpClient *http.Client) (*Client, error) {
	svc, err := webmasters.New(httpClient)
	if err != nil {
		return nil, err
	}
	return &Client{svc: svc, httpClient: httpClient}, nil
}

// --- Sites ---

func (c *Client) SitesList() (*webmasters.SitesListResponse, error) {
	return c.svc.Sites.List().Do()
}

func (c *Client) SitesGet(siteURL string) (*webmasters.WmxSite, error) {
	return c.svc.Sites.Get(siteURL).Do()
}

func (c *Client) SitesAdd(siteURL string) error {
	return c.svc.Sites.Add(siteURL).Do()
}

func (c *Client) SitesDelete(siteURL string) error {
	return c.svc.Sites.Delete(siteURL).Do()
}

// --- Search Analytics ---

// QueryRequest mirrors the searchAnalytics.query API request body.
type QueryRequest struct {
	StartDate            string              `json:"startDate"`
	EndDate              string              `json:"endDate"`
	Dimensions           []string            `json:"dimensions,omitempty"`
	Type                 string              `json:"type,omitempty"`
	DimensionFilterGroups []DimensionFilterGroup `json:"dimensionFilterGroups,omitempty"`
	AggregationType      string              `json:"aggregationType,omitempty"`
	DataState            string              `json:"dataState,omitempty"`
	RowLimit             int64               `json:"rowLimit,omitempty"`
	StartRow             int64               `json:"startRow,omitempty"`
}

type DimensionFilterGroup struct {
	Filters []DimensionFilter `json:"filters"`
}

type DimensionFilter struct {
	Dimension  string `json:"dimension"`
	Operator   string `json:"operator"`
	Expression string `json:"expression"`
}

func (c *Client) Query(siteURL string, req *QueryRequest) (*webmasters.SearchAnalyticsQueryResponse, error) {
	apiReq := &webmasters.SearchAnalyticsQueryRequest{
		StartDate: req.StartDate,
		EndDate:   req.EndDate,
		Dimensions: req.Dimensions,
		Type:       req.Type,
		AggregationType: req.AggregationType,
		DataState:  req.DataState,
		RowLimit:   req.RowLimit,
		StartRow:   req.StartRow,
	}
	for _, g := range req.DimensionFilterGroups {
		fg := &webmasters.ApiDimensionFilterGroup{}
		for _, f := range g.Filters {
			fg.Filters = append(fg.Filters, &webmasters.ApiDimensionFilter{
				Dimension:  f.Dimension,
				Operator:   f.Operator,
				Expression: f.Expression,
			})
		}
		apiReq.DimensionFilterGroups = append(apiReq.DimensionFilterGroups, fg)
	}
	return c.svc.Searchanalytics.Query(siteURL, apiReq).Do()
}

// --- URL Inspection (raw HTTP — not in webmasters/v3) ---

type InspectRequest struct {
	InspectionURL string `json:"inspectionUrl"`
	SiteURL       string `json:"siteUrl"`
	LanguageCode  string `json:"languageCode,omitempty"`
}

func (c *Client) Inspect(req *InspectRequest) (map[string]any, error) {
	body, _ := json.Marshal(req)
	httpReq, err := http.NewRequestWithContext(
		context.Background(),
		"POST",
		"https://searchconsole.googleapis.com/v1/urlInspection/index:inspect",
		bytes.NewReader(body),
	)
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("API error %d: %s", resp.StatusCode, string(raw))
	}

	var result map[string]any
	if err := json.Unmarshal(raw, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// --- Sitemaps ---

func (c *Client) SitemapsList(siteURL string) (*webmasters.SitemapsListResponse, error) {
	return c.svc.Sitemaps.List(siteURL).Do()
}

func (c *Client) SitemapsGet(siteURL, feedpath string) (*webmasters.WmxSitemap, error) {
	return c.svc.Sitemaps.Get(siteURL, feedpath).Do()
}

func (c *Client) SitemapsSubmit(siteURL, feedpath string) error {
	return c.svc.Sitemaps.Submit(siteURL, feedpath).Do()
}

func (c *Client) SitemapsDelete(siteURL, feedpath string) error {
	return c.svc.Sitemaps.Delete(siteURL, feedpath).Do()
}

// helpers

func (c *Client) newService() option.ClientOption {
	return option.WithHTTPClient(c.httpClient)
}

// encodeURL URL-encodes a site URL for use as path segment.
func encodeURL(s string) string {
	return url.PathEscape(s)
}
```

**Step 2: Build**

```bash
go build ./...
```

Expected: clean build.

**Step 3: Commit**

```bash
git add internal/gsc/
git commit -m "feat: GSC API client wrapper (sites/query/inspect/sitemaps)"
```

---

## Task 8: Sites commands

**Files:**
- Create: `cmd/sites.go`

**Step 1: Create cmd/sites.go**

```go
// cmd/sites.go
package cmd

import (
	"encoding/csv"
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/hanm8/agent-gsc/internal/auth"
	"github.com/hanm8/agent-gsc/internal/gsc"
	"github.com/hanm8/agent-gsc/internal/output"
)

var sitesCmd = &cobra.Command{
	Use:   "sites",
	Short: "Manage Search Console properties",
}

var sitesListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all properties with permission levels",
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := auth.GetClient(flagConfigDir)
		if err != nil {
			return exitError(err)
		}
		gscClient, err := gsc.New(client)
		if err != nil {
			return exitError(err)
		}
		resp, err := gscClient.SitesList()
		if err != nil {
			return exitError(err)
		}

		if flagJSON {
			output.PrintJSON(os.Stdout, resp)
			return nil
		}
		if flagCSV {
			w := csv.NewWriter(os.Stdout)
			w.Write([]string{"siteUrl", "permissionLevel"})
			for _, s := range resp.SiteEntry {
				w.Write([]string{s.SiteUrl, s.PermissionLevel})
			}
			w.Flush()
			return nil
		}
		w := output.NewTableWriter(os.Stdout)
		fmt.Fprintln(w, "SITE URL\tPERMISSION LEVEL")
		for _, s := range resp.SiteEntry {
			fmt.Fprintf(w, "%s\t%s\n", s.SiteUrl, s.PermissionLevel)
		}
		w.Flush()
		return nil
	},
}

var sitesGetCmd = &cobra.Command{
	Use:   "get <site-url>",
	Short: "Get details for a specific property",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := auth.GetClient(flagConfigDir)
		if err != nil {
			return exitError(err)
		}
		gscClient, err := gsc.New(client)
		if err != nil {
			return exitError(err)
		}
		site, err := gscClient.SitesGet(args[0])
		if err != nil {
			return exitError(err)
		}
		if flagJSON {
			output.PrintJSON(os.Stdout, site)
			return nil
		}
		fmt.Printf("Site URL:         %s\nPermission Level: %s\n", site.SiteUrl, site.PermissionLevel)
		return nil
	},
}

var sitesAddCmd = &cobra.Command{
	Use:   "add <site-url>",
	Short: "Add a property",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := auth.GetClient(flagConfigDir)
		if err != nil {
			return exitError(err)
		}
		gscClient, err := gsc.New(client)
		if err != nil {
			return exitError(err)
		}
		if err := gscClient.SitesAdd(args[0]); err != nil {
			return exitError(err)
		}
		if flagJSON {
			output.PrintJSON(os.Stdout, map[string]string{"siteUrl": args[0], "status": "added"})
		} else {
			fmt.Println("Added:", args[0])
		}
		return nil
	},
}

var sitesDeleteCmd = &cobra.Command{
	Use:   "delete <site-url>",
	Short: "Remove a property",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := auth.GetClient(flagConfigDir)
		if err != nil {
			return exitError(err)
		}
		gscClient, err := gsc.New(client)
		if err != nil {
			return exitError(err)
		}
		if err := gscClient.SitesDelete(args[0]); err != nil {
			return exitError(err)
		}
		if flagJSON {
			output.PrintJSON(os.Stdout, map[string]string{"siteUrl": args[0], "status": "deleted"})
		} else {
			fmt.Println("Deleted:", args[0])
		}
		return nil
	},
}

func init() {
	sitesCmd.AddCommand(sitesListCmd, sitesGetCmd, sitesAddCmd, sitesDeleteCmd)
	rootCmd.AddCommand(sitesCmd)
}
```

**Step 2: Add exitError helper to cmd/root.go**

Add this function at the bottom of `cmd/root.go`:

```go
// exitError prints an error (respecting --json) and returns a silent cobra error.
func exitError(err error) error {
	if flagJSON {
		output.PrintJSONError(os.Stdout, err.Error())
	} else {
		fmt.Fprintln(os.Stderr, "Error:", err.Error())
	}
	os.Exit(1)
	return nil
}
```

Also add these imports to `cmd/root.go`:
```go
import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/hanm8/agent-gsc/internal/output"
)
```

**Step 3: Build and verify**

```bash
go build -o agent-gsc .
./agent-gsc sites --help
./agent-gsc sites list --help
```

**Step 4: Commit**

```bash
git add cmd/sites.go cmd/root.go
git commit -m "feat: sites list/get/add/delete commands"
```

---

## Task 9: Query command (search analytics)

**Files:**
- Create: `cmd/query.go`

**Step 1: Create cmd/query.go**

```go
// cmd/query.go
package cmd

import (
	"encoding/csv"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/hanm8/agent-gsc/internal/auth"
	"github.com/hanm8/agent-gsc/internal/gsc"
	"github.com/hanm8/agent-gsc/internal/output"
)

var (
	queryStart     string
	queryEnd       string
	queryDays      int
	queryDims      []string
	queryType      string
	queryLimit     int64
	queryOffset    int64
	queryFilters   []string
	queryAggregate string
	queryDataState string
)

var queryCmd = &cobra.Command{
	Use:   "query <site-url>",
	Short: "Query search analytics data",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		siteURL := args[0]

		// Resolve date range
		end := queryEnd
		start := queryStart
		if end == "" {
			end = time.Now().Format("2006-01-02")
		}
		if queryDays > 0 {
			start = time.Now().AddDate(0, 0, -queryDays).Format("2006-01-02")
			end = time.Now().Format("2006-01-02")
		} else if start == "" {
			start = time.Now().AddDate(0, 0, -7).Format("2006-01-02")
		}

		// Parse filters: "dimension:operator:value"
		var filterGroups []gsc.DimensionFilterGroup
		if len(queryFilters) > 0 {
			fg := gsc.DimensionFilterGroup{}
			for _, f := range queryFilters {
				parts := strings.SplitN(f, ":", 3)
				if len(parts) != 3 {
					return fmt.Errorf("invalid filter %q — use dimension:operator:value", f)
				}
				fg.Filters = append(fg.Filters, gsc.DimensionFilter{
					Dimension:  parts[0],
					Operator:   parts[1],
					Expression: parts[2],
				})
			}
			filterGroups = append(filterGroups, fg)
		}

		client, err := auth.GetClient(flagConfigDir)
		if err != nil {
			return exitError(err)
		}
		gscClient, err := gsc.New(client)
		if err != nil {
			return exitError(err)
		}

		req := &gsc.QueryRequest{
			StartDate:             start,
			EndDate:               end,
			Dimensions:            queryDims,
			Type:                  queryType,
			DimensionFilterGroups: filterGroups,
			AggregationType:       queryAggregate,
			DataState:             queryDataState,
			RowLimit:              queryLimit,
			StartRow:              queryOffset,
		}

		resp, err := gscClient.Query(siteURL, req)
		if err != nil {
			return exitError(err)
		}

		if flagJSON {
			output.PrintJSON(os.Stdout, resp)
			return nil
		}

		// Build column headers from requested dimensions + metrics
		headers := append(queryDims, "clicks", "impressions", "ctr", "position")

		if flagCSV {
			w := csv.NewWriter(os.Stdout)
			w.Write(headers)
			for _, row := range resp.Rows {
				record := append(row.Keys,
					fmt.Sprintf("%d", int64(row.Clicks)),
					fmt.Sprintf("%d", int64(row.Impressions)),
					fmt.Sprintf("%.4f", row.Ctr),
					fmt.Sprintf("%.1f", row.Position),
				)
				w.Write(record)
			}
			w.Flush()
			return nil
		}

		// Table
		w := output.NewTableWriter(os.Stdout)
		fmt.Fprintln(w, strings.ToUpper(strings.Join(headers, "\t")))
		for _, row := range resp.Rows {
			cols := append(row.Keys,
				fmt.Sprintf("%d", int64(row.Clicks)),
				fmt.Sprintf("%d", int64(row.Impressions)),
				fmt.Sprintf("%.4f", row.Ctr),
				fmt.Sprintf("%.1f", row.Position),
			)
			fmt.Fprintln(w, strings.Join(cols, "\t"))
		}
		w.Flush()
		return nil
	},
}

func init() {
	queryCmd.Flags().StringVar(&queryStart, "start", "", "Start date (YYYY-MM-DD)")
	queryCmd.Flags().StringVar(&queryEnd, "end", "", "End date (YYYY-MM-DD)")
	queryCmd.Flags().IntVar(&queryDays, "days", 0, "Last N days (overrides --start/--end)")
	queryCmd.Flags().StringArrayVarP(&queryDims, "dimension", "d", nil, "Dimension (repeatable): query, page, country, device, date, searchAppearance")
	queryCmd.Flags().StringVar(&queryType, "type", "web", "Search type: web, image, video, news, discover, googleNews")
	queryCmd.Flags().Int64Var(&queryLimit, "limit", 1000, "Max rows")
	queryCmd.Flags().Int64Var(&queryOffset, "offset", 0, "Start row for pagination")
	queryCmd.Flags().StringArrayVar(&queryFilters, "filter", nil, "Filter: dimension:operator:value (repeatable)")
	queryCmd.Flags().StringVar(&queryAggregate, "aggregate", "auto", "Aggregation: auto, byPage, byProperty")
	queryCmd.Flags().StringVar(&queryDataState, "data-state", "final", "Data freshness: all, final")

	rootCmd.AddCommand(queryCmd)
}
```

**Step 2: Build and verify flags**

```bash
go build -o agent-gsc .
./agent-gsc query --help
```

Expected: all flags listed with descriptions matching spec.

**Step 3: Commit**

```bash
git add cmd/query.go
git commit -m "feat: query command with all search analytics options"
```

---

## Task 10: Inspect command

**Files:**
- Create: `cmd/inspect.go`

**Step 1: Create cmd/inspect.go**

```go
// cmd/inspect.go
package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/hanm8/agent-gsc/internal/auth"
	"github.com/hanm8/agent-gsc/internal/gsc"
	"github.com/hanm8/agent-gsc/internal/output"
)

var inspectLang string

var inspectCmd = &cobra.Command{
	Use:   "inspect <site-url> <inspection-url>",
	Short: "Inspect URL index status",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		siteURL := args[0]
		inspectionURL := args[1]

		client, err := auth.GetClient(flagConfigDir)
		if err != nil {
			return exitError(err)
		}
		gscClient, err := gsc.New(client)
		if err != nil {
			return exitError(err)
		}

		req := &gsc.InspectRequest{
			InspectionURL: inspectionURL,
			SiteURL:       siteURL,
			LanguageCode:  inspectLang,
		}
		result, err := gscClient.Inspect(req)
		if err != nil {
			return exitError(err)
		}

		if flagJSON {
			output.PrintJSON(os.Stdout, result)
			return nil
		}

		// Human-readable table from the indexStatusResult field
		isr, _ := result["inspectionResult"].(map[string]any)
		if isr == nil {
			fmt.Println("No inspection result returned.")
			return nil
		}
		indexStatus, _ := isr["indexStatusResult"].(map[string]any)
		mobile, _ := isr["mobileUsabilityResult"].(map[string]any)

		w := output.NewTableWriter(os.Stdout)
		fmt.Fprintln(w, "FIELD\tVALUE")
		printField(w, "URL", inspectionURL)
		if indexStatus != nil {
			printField(w, "Verdict", str(indexStatus["verdict"]))
			printField(w, "Coverage State", str(indexStatus["coverageState"]))
			printField(w, "Robots.txt State", str(indexStatus["robotsTxtState"]))
			printField(w, "Indexing State", str(indexStatus["indexingState"]))
			printField(w, "Last Crawl Time", str(indexStatus["lastCrawlTime"]))
			printField(w, "Canonical (Page)", str(indexStatus["pageFetchState"]))
		}
		if mobile != nil {
			printField(w, "Mobile Usability", str(mobile["verdict"]))
		}
		w.Flush()
		return nil
	},
}

func printField(w interface{ Write([]byte) (int, error) }, label, value string) {
	fmt.Fprintf(w.(interface{ Write(p []byte) (n int, err error) }), "%s\t%s\n", label, value)
}

func str(v any) string {
	if v == nil {
		return ""
	}
	return fmt.Sprintf("%v", v)
}

func init() {
	inspectCmd.Flags().StringVar(&inspectLang, "lang", "en", "Language code for results")
	rootCmd.AddCommand(inspectCmd)
}
```

Note: The `printField` helper has a verbose type assertion — simplify it by making the tabwriter the direct parameter type. Fix that now:

Replace the two helper functions with:

```go
func printField(w *tabwriter.Writer, label, value string) {
	fmt.Fprintf(w, "%s\t%s\n", label, value)
}

func str(v any) string {
	if v == nil {
		return ""
	}
	return fmt.Sprintf("%v", v)
}
```

And add `"text/tabwriter"` to imports, change the table block to pass `w` (the `*tabwriter.Writer`) directly.

**Step 2: Build**

```bash
go build -o agent-gsc .
./agent-gsc inspect --help
```

Expected: `inspect <site-url> <inspection-url>` with `--lang` flag.

**Step 3: Commit**

```bash
git add cmd/inspect.go
git commit -m "feat: inspect command for URL index status"
```

---

## Task 11: Sitemaps commands

**Files:**
- Create: `cmd/sitemaps.go`

**Step 1: Create cmd/sitemaps.go**

```go
// cmd/sitemaps.go
package cmd

import (
	"encoding/csv"
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/hanm8/agent-gsc/internal/auth"
	"github.com/hanm8/agent-gsc/internal/gsc"
	"github.com/hanm8/agent-gsc/internal/output"
)

var sitemapsCmd = &cobra.Command{
	Use:   "sitemaps",
	Short: "Manage sitemaps",
}

var sitemapsListCmd = &cobra.Command{
	Use:   "list <site-url>",
	Short: "List all sitemaps for a property",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := auth.GetClient(flagConfigDir)
		if err != nil {
			return exitError(err)
		}
		gscClient, err := gsc.New(client)
		if err != nil {
			return exitError(err)
		}
		resp, err := gscClient.SitemapsList(args[0])
		if err != nil {
			return exitError(err)
		}
		if flagJSON {
			output.PrintJSON(os.Stdout, resp)
			return nil
		}
		if flagCSV {
			w := csv.NewWriter(os.Stdout)
			w.Write([]string{"path", "type", "lastSubmitted", "isPending", "isSitemapsIndex", "lastDownloaded", "warnings", "errors"})
			for _, s := range resp.Sitemap {
				w.Write([]string{
					s.Path, s.Type, s.LastSubmitted,
					fmt.Sprint(s.IsPending), fmt.Sprint(s.IsSitemapsIndex),
					s.LastDownloaded,
					fmt.Sprint(s.Warnings), fmt.Sprint(s.Errors),
				})
			}
			w.Flush()
			return nil
		}
		w := output.NewTableWriter(os.Stdout)
		fmt.Fprintln(w, "PATH\tTYPE\tLAST SUBMITTED\tERRORS\tWARNINGS")
		for _, s := range resp.Sitemap {
			fmt.Fprintf(w, "%s\t%s\t%s\t%d\t%d\n",
				s.Path, s.Type, s.LastSubmitted, s.Errors, s.Warnings)
		}
		w.Flush()
		return nil
	},
}

var sitemapsGetCmd = &cobra.Command{
	Use:   "get <site-url> <sitemap-url>",
	Short: "Get sitemap details",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := auth.GetClient(flagConfigDir)
		if err != nil {
			return exitError(err)
		}
		gscClient, err := gsc.New(client)
		if err != nil {
			return exitError(err)
		}
		sm, err := gscClient.SitemapsGet(args[0], args[1])
		if err != nil {
			return exitError(err)
		}
		if flagJSON {
			output.PrintJSON(os.Stdout, sm)
			return nil
		}
		w := output.NewTableWriter(os.Stdout)
		fmt.Fprintln(w, "FIELD\tVALUE")
		fmt.Fprintf(w, "Path\t%s\n", sm.Path)
		fmt.Fprintf(w, "Type\t%s\n", sm.Type)
		fmt.Fprintf(w, "Last Submitted\t%s\n", sm.LastSubmitted)
		fmt.Fprintf(w, "Last Downloaded\t%s\n", sm.LastDownloaded)
		fmt.Fprintf(w, "Errors\t%d\n", sm.Errors)
		fmt.Fprintf(w, "Warnings\t%d\n", sm.Warnings)
		w.Flush()
		return nil
	},
}

var sitemapsSubmitCmd = &cobra.Command{
	Use:   "submit <site-url> <sitemap-url>",
	Short: "Submit a sitemap",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := auth.GetClient(flagConfigDir)
		if err != nil {
			return exitError(err)
		}
		gscClient, err := gsc.New(client)
		if err != nil {
			return exitError(err)
		}
		if err := gscClient.SitemapsSubmit(args[0], args[1]); err != nil {
			return exitError(err)
		}
		if flagJSON {
			output.PrintJSON(os.Stdout, map[string]string{"sitemap": args[1], "status": "submitted"})
		} else {
			fmt.Println("Submitted:", args[1])
		}
		return nil
	},
}

var sitemapsDeleteCmd = &cobra.Command{
	Use:   "delete <site-url> <sitemap-url>",
	Short: "Delete a sitemap",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := auth.GetClient(flagConfigDir)
		if err != nil {
			return exitError(err)
		}
		gscClient, err := gsc.New(client)
		if err != nil {
			return exitError(err)
		}
		if err := gscClient.SitemapsDelete(args[0], args[1]); err != nil {
			return exitError(err)
		}
		if flagJSON {
			output.PrintJSON(os.Stdout, map[string]string{"sitemap": args[1], "status": "deleted"})
		} else {
			fmt.Println("Deleted:", args[1])
		}
		return nil
	},
}

func init() {
	sitemapsCmd.AddCommand(sitemapsListCmd, sitemapsGetCmd, sitemapsSubmitCmd, sitemapsDeleteCmd)
	rootCmd.AddCommand(sitemapsCmd)
}
```

**Step 2: Build**

```bash
go build -o agent-gsc .
./agent-gsc sitemaps --help
```

**Step 3: Commit**

```bash
git add cmd/sitemaps.go
git commit -m "feat: sitemaps list/get/submit/delete commands"
```

---

## Task 12: Final build verification + smoke test

**Step 1: Full build**

```bash
go build -o agent-gsc .
```

Expected: clean, no errors.

**Step 2: Verify all help text**

```bash
./agent-gsc --help
./agent-gsc auth --help
./agent-gsc sites --help
./agent-gsc query --help
./agent-gsc inspect --help
./agent-gsc sitemaps --help
```

Expected: all 5 command groups listed, all flags shown.

**Step 3: Run unit tests**

```bash
go test ./...
```

Expected: PASS on output and auth packages.

**Step 4: Verify JSON error format**

```bash
./agent-gsc sites list --json 2>/dev/null
```

Expected (no credentials): `{"success":false,"error":"no credentials found — run \`agent-gsc auth\` or set GOOGLE_APPLICATION_CREDENTIALS"}`

**Step 5: Cross-compile for linux/amd64 (optional smoke check)**

```bash
GOOS=linux GOARCH=amd64 go build -o agent-gsc-linux .
```

**Step 6: Final commit**

```bash
git add -A
git commit -m "feat: complete agent-gsc Go CLI implementation"
```

---

## Notes

- **`go.mod` module path:** `github.com/hanm8/agent-gsc` — use this in all imports.
- **OAuth2 credentials:** Set `GSC_CLIENT_ID` and `GSC_CLIENT_SECRET` env vars before using `agent-gsc auth`. Obtain from Google Cloud Console → APIs & Services → Credentials → OAuth 2.0 Client ID (type: Desktop App). Enable the Google Search Console API.
- **`AGENT_GSC_SITE` env var:** Not yet wired (from spec). Add as optional default site URL in a follow-up — each command would check `os.Getenv("AGENT_GSC_SITE")` when no positional arg is given.
- **webmasters.New deprecation:** If the compiler warns about `webmasters.New`, use `webmasters.NewService(ctx, option.WithHTTPClient(client))` instead.
