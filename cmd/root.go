package cmd

import (
	"fmt"
	"os"

	"github.com/hanm8/agent-gsc/internal/output"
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

// exitError prints an error (respecting --json) and exits with code 1.
func exitError(err error) error {
	if flagJSON {
		output.PrintJSONError(os.Stdout, err.Error())
	} else {
		fmt.Fprintln(os.Stderr, "Error:", err.Error())
	}
	os.Exit(1)
	return nil
}
