// Copyright 2026 piersthackray. Licensed under Apache-2.0. See LICENSE.

package cli

import (
	"encoding/json"
	"fmt"
	"sort"
	"time"

	"github.com/spf13/cobra"
)

type bottleneckRow struct {
	PropertyID         string   `json:"propertyId"`
	Date               string   `json:"date"`
	CancellationRate   float64  `json:"cancellationRate"`
	BalanceDebt        float64  `json:"balanceDebt"`
	UnassignedRatio    float64  `json:"unassignedRatio"`
	Score              float64  `json:"score"`
	Reasons            []string `json:"reasons"`
}

func newBottleneckCmd(flags *rootFlags) *cobra.Command {
	var since string
	var dbPath string
	cmd := &cobra.Command{
		Use:   "bottleneck",
		Short: "Property × date anomaly ranker: cancel rate, balance debt, unassigned ratio",
		Long: `Three reason codes per row, summed into a 0-3 score. Pulls live reservations
(no snapshot dependency) inside the lookback window. Ranks worst-first.`,
		Example: `  apaleo-booking-pp-cli bottleneck --since 14d
  apaleo-booking-pp-cli bottleneck --since 7d --json`,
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
			type bucket struct {
				Total      int
				Canceled   int
				Balance    float64
				Currency   string
				Unassigned int
			}
			agg := map[string]*bucket{}
			for _, raw := range raws {
				var r struct {
					Status        string  `json:"status"`
					Arrival       string  `json:"arrival"`
					Balance       balance `json:"balance"`
					AssignedUnits []any   `json:"assignedUnits"`
					Property      struct {
						ID string `json:"id"`
					} `json:"property"`
				}
				if err := json.Unmarshal(raw, &r); err != nil {
					continue
				}
				at := parseTime(r.Arrival)
				if at.Before(cutoff) {
					continue
				}
				key := r.Property.ID + "|" + formatDate(at)
				b := agg[key]
				if b == nil {
					b = &bucket{Currency: r.Balance.Currency}
					agg[key] = b
				}
				b.Total++
				if r.Status == "Canceled" {
					b.Canceled++
				}
				if r.Balance.Amount > 0 {
					b.Balance += r.Balance.Amount
				}
				if len(r.AssignedUnits) == 0 && r.Status != "Canceled" {
					b.Unassigned++
				}
			}
			var out []bottleneckRow
			for key, b := range agg {
				if b.Total == 0 {
					continue
				}
				row := bottleneckRow{}
				for i := 0; i < len(key); i++ {
					if key[i] == '|' {
						row.PropertyID = key[:i]
						row.Date = key[i+1:]
						break
					}
				}
				row.CancellationRate = float64(b.Canceled) / float64(b.Total)
				row.BalanceDebt = b.Balance
				row.UnassignedRatio = float64(b.Unassigned) / float64(b.Total)
				if row.CancellationRate > 0.15 {
					row.Reasons = append(row.Reasons, "high-cancel-rate")
					row.Score++
				}
				if row.BalanceDebt > 1000 {
					row.Reasons = append(row.Reasons, "balance-debt")
					row.Score++
				}
				if row.UnassignedRatio > 0.25 {
					row.Reasons = append(row.Reasons, "unassigned-heavy")
					row.Score++
				}
				if row.Score > 0 {
					out = append(out, row)
				}
			}
			sort.Slice(out, func(i, j int) bool { return out[i].Score > out[j].Score })
			return printJSONFiltered(cmd.OutOrStdout(), out, flags)
		},
	}
	cmd.Flags().StringVar(&since, "since", "14d", "Lookback window from today")
	cmd.Flags().StringVar(&dbPath, "db", "", "Database path")
	return cmd
}
