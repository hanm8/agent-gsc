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

// EmbeddedClientID and EmbeddedClientSecret are set at build time via -ldflags.
// Env vars GSC_CLIENT_ID / GSC_CLIENT_SECRET override them at runtime.
var (
	EmbeddedClientID     string
	EmbeddedClientSecret string
)

func oauthConfig() (*oauth2.Config, error) {
	clientID := firstNonEmpty(os.Getenv("GSC_CLIENT_ID"), EmbeddedClientID)
	clientSecret := firstNonEmpty(os.Getenv("GSC_CLIENT_SECRET"), EmbeddedClientSecret)
	if clientID == "" || clientSecret == "" {
		return nil, errors.New("OAuth2 credentials not configured — set GSC_CLIENT_ID and GSC_CLIENT_SECRET, or rebuild with embedded credentials")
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

	mux := http.NewServeMux()
	srv := &http.Server{Handler: mux}
	mux.HandleFunc("/callback", func(w http.ResponseWriter, r *http.Request) {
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

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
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
