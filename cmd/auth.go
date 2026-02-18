package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/hanm8/agent-gsc/internal/auth"
	"github.com/hanm8/agent-gsc/internal/output"
	"github.com/spf13/cobra"
)

var authCmd = &cobra.Command{
	Use:   "auth",
	Short: "Run OAuth2 browser flow, save token",
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := auth.RunOAuthFlow(flagConfigDir); err != nil {
			return exitError(err)
		}
		fmt.Println("Authentication successful. Token saved to", flagConfigDir)
		return nil
	},
}

var authStatusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show current auth method and account",
	RunE: func(cmd *cobra.Command, args []string) error {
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
