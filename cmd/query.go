package cmd

import (
	"encoding/csv"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/hanm8/agent-gsc/internal/auth"
	"github.com/hanm8/agent-gsc/internal/gsc"
	"github.com/hanm8/agent-gsc/internal/output"
	"github.com/spf13/cobra"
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
