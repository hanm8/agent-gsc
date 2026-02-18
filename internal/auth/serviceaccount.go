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
