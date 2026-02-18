package cmd

import (
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/hanm8/agent-gsc/internal/auth"
	"github.com/hanm8/agent-gsc/internal/gsc"
	"github.com/hanm8/agent-gsc/internal/output"
	"github.com/spf13/cobra"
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
			printField(w, "Verdict", anyStr(indexStatus["verdict"]))
			printField(w, "Coverage State", anyStr(indexStatus["coverageState"]))
			printField(w, "Robots.txt State", anyStr(indexStatus["robotsTxtState"]))
			printField(w, "Indexing State", anyStr(indexStatus["indexingState"]))
			printField(w, "Last Crawl Time", anyStr(indexStatus["lastCrawlTime"]))
			printField(w, "Page Fetch State", anyStr(indexStatus["pageFetchState"]))
		}
		if mobile != nil {
			printField(w, "Mobile Usability", anyStr(mobile["verdict"]))
		}
		w.Flush()
		return nil
	},
}

func printField(w *tabwriter.Writer, label, value string) {
	fmt.Fprintf(w, "%s\t%s\n", label, value)
}

func anyStr(v any) string {
	if v == nil {
		return ""
	}
	return fmt.Sprintf("%v", v)
}

func init() {
	inspectCmd.Flags().StringVar(&inspectLang, "lang", "en", "Language code for results")
	rootCmd.AddCommand(inspectCmd)
}
