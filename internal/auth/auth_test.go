package auth_test

import (
	"os"
	"testing"

	"github.com/hanm8/agent-gsc/internal/auth"
)

func TestGetClient_noCredentials(t *testing.T) {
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
