package cmd

import (
	"encoding/csv"
	"fmt"
	"os"

	"github.com/hanm8/agent-gsc/internal/auth"
	"github.com/hanm8/agent-gsc/internal/gsc"
	"github.com/hanm8/agent-gsc/internal/output"
	"github.com/spf13/cobra"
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
