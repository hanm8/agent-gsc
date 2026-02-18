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
