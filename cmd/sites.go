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
