// Copyright 2026 piersthackray. Licensed under Apache-2.0. See LICENSE.

package cli

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

type mixRow struct {
	Dimension  map[string]string `json:"dimension"`
	RoomNights int               `json:"roomNights"`
	Revenue    float64           `json:"revenue"`
	Share      float64           `json:"share"`
}

func newRevenueMixCmd(flags *rootFlags) *cobra.Command {
	var by string
	var since string
	var dbPath string
	cmd := &cobra.Command{
		Use:   "revenue-mix",
		Short: "Group room-nights and revenue by source/channel/ratePlan/marketSegment",
		Long: `Aggregates the local store's reservations along the chosen dimension and
returns share-of-mix for revenue and room-nights. Use --since to limit the
arrival window. Replaces the Power Query weekly export — and unlike that
export, walks every page automatically before grouping.`,
		Example: `  apaleo-booking-pp-cli revenue-mix --by source --since 30d
  apaleo-booking-pp-cli revenue-mix --by source,channel --since 7d --json`,
		Annotations: map[string]string{"mcp:read-only": "true"},
		RunE: func(cmd *cobra.Command, args []string) error {
			if dryRunOK(flags) {
				return nil
			}
			d, err := parseDuration(since)
			if err != nil {
				return fmt.Errorf("--since: %w", err)
			}
			cutoff := time.Now().UTC().Add(-d)
			db, err := openLocalStore(cmd.Context(), dbPath)
			if err != nil {
				return err
			}
			defer db.Close()
			raws, err := queryResources(cmd.Context(), db, rtReservation)
			if err != nil {
				return err
			}
			dims := strings.Split(by, ",")
			for i := range dims {
				dims[i] = strings.TrimSpace(dims[i])
			}
			agg := map[string]*mixRow{}
			totalRev := 0.0
			for _, raw := range raws {
				var r struct {
					Status        string  `json:"status"`
					Arrival       string  `json:"arrival"`
					Source        string  `json:"source"`
					ChannelCode   string  `json:"channelCode"`
					RatePlanID    string  `json:"ratePlanId"`
					MarketSegment string  `json:"marketSegment"`
					TimeSlices    []struct {
						BaseAmount balance `json:"baseAmount"`
					} `json:"timeSlices"`
				}
				if err := json.Unmarshal(raw, &r); err != nil {
					continue
				}
				if r.Status == "Canceled" || r.Status == "NoShow" {
					continue
				}
				if at := parseTime(r.Arrival); at.Before(cutoff) {
					continue
				}
				k := map[string]string{}
				for _, dim := range dims {
					switch dim {
					case "source":
						k["source"] = r.Source
					case "channel":
						k["channel"] = r.ChannelCode
					case "ratePlan":
						k["ratePlan"] = r.RatePlanID
					case "marketSegment":
						k["marketSegment"] = r.MarketSegment
					}
				}
				keyStr := canonKey(k)
				row := agg[keyStr]
				if row == nil {
					row = &mixRow{Dimension: k}
					agg[keyStr] = row
				}
				rev := 0.0
				for _, ts := range r.TimeSlices {
					row.RoomNights++
					rev += ts.BaseAmount.Amount
				}
				row.Revenue += rev
				totalRev += rev
			}
			out := make([]mixRow, 0, len(agg))
			for _, r := range agg {
				if totalRev > 0 {
					r.Share = r.Revenue / totalRev
				}
				out = append(out, *r)
			}
			sort.Slice(out, func(i, j int) bool { return out[i].Revenue > out[j].Revenue })
			return printJSONFiltered(cmd.OutOrStdout(), out, flags)
		},
	}
	cmd.Flags().StringVar(&by, "by", "source", "CSV of dimensions: source,channel,ratePlan,marketSegment")
	cmd.Flags().StringVar(&since, "since", "30d", "Arrival window backwards from today")
	cmd.Flags().StringVar(&dbPath, "db", "", "Database path")
	return cmd
}

func canonKey(m map[string]string) string {
	if len(m) == 0 {
		return ""
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, k+"="+m[k])
	}
	return strings.Join(parts, "|")
}
