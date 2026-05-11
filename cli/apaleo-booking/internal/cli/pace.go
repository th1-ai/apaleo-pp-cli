// Copyright 2026 piersthackray. Licensed under Apache-2.0. See LICENSE.

package cli

import (
	"database/sql"
	"fmt"
	"sort"
	"time"

	"github.com/spf13/cobra"
)

type paceRow struct {
	Date            string  `json:"date"`
	BookingsThen    int     `json:"bookingsThen"`
	BookingsNow     int     `json:"bookingsNow"`
	NetNewPerDay    float64 `json:"netNewPerDay"`
	RevenueThen     float64 `json:"revenueThen"`
	RevenueNow      float64 `json:"revenueNow"`
}

func newPaceCmd(flags *rootFlags) *cobra.Command {
	var property string
	var window string
	var comparePrior string
	var vsWeeks int
	var dbPath string
	cmd := &cobra.Command{
		Use:   "pace",
		Short: "Forward booking pace vs same window N weeks ago, by arrival date",
		Long: `Snapshot-based forward-look. For each arrival date inside the window,
returns count and revenue from the latest snapshot vs the snapshot N weeks
ago. Run with --take-snapshot in 'drift' weekly to keep history.`,
		Example: `  apaleo-booking-pp-cli pace --property BER --window 30d
  apaleo-booking-pp-cli pace --window 14d --compare-prior 2w --json`,
		Annotations: map[string]string{"mcp:read-only": "true"},
		RunE: func(cmd *cobra.Command, args []string) error {
			if dryRunOK(flags) {
				return nil
			}
			windowD, err := parseDuration(window)
			if err != nil {
				return fmt.Errorf("--window: %w", err)
			}
			priorStr := comparePrior
			if vsWeeks > 0 {
				priorStr = fmt.Sprintf("%dw", vsWeeks)
			}
			priorD, err := parseDuration(priorStr)
			if err != nil {
				return fmt.Errorf("--vs-weeks/--compare-prior: %w", err)
			}
			db, err := openLocalStore(cmd.Context(), dbPath)
			if err != nil {
				return err
			}
			defer db.Close()
			if err := ensureSnapshotTable(cmd.Context(), db); err != nil {
				return err
			}
			now := time.Now().UTC()
			cutoffPrior := now.Add(-priorD)
			var nowTaken, priorTaken sql.NullTime
			_ = db.DB().QueryRowContext(cmd.Context(), `SELECT MAX(taken_at) FROM reservation_snapshots`).Scan(&nowTaken)
			_ = db.DB().QueryRowContext(cmd.Context(), `SELECT MAX(taken_at) FROM reservation_snapshots WHERE taken_at <= ?`, cutoffPrior).Scan(&priorTaken)
			if !nowTaken.Valid || !priorTaken.Valid {
				fmt.Fprintln(cmd.ErrOrStderr(), "need two snapshots to compute pace — run 'drift --take-snapshot' on a schedule first")
				return printJSONFiltered(cmd.OutOrStdout(), []paceRow{}, flags)
			}
			windowEnd := now.Add(windowD)
			nowByDate, err := snapshotByArrival(cmd.Context(), db, nowTaken.Time, property, now, windowEnd)
			if err != nil {
				return err
			}
			priorByDate, err := snapshotByArrival(cmd.Context(), db, priorTaken.Time, property, now, windowEnd)
			if err != nil {
				return err
			}
			keys := map[string]bool{}
			for k := range nowByDate {
				keys[k] = true
			}
			for k := range priorByDate {
				keys[k] = true
			}
			var out []paceRow
			for k := range keys {
				row := paceRow{Date: k}
				if v, ok := priorByDate[k]; ok {
					row.BookingsThen = v.Count
					row.RevenueThen = v.Revenue
				}
				if v, ok := nowByDate[k]; ok {
					row.BookingsNow = v.Count
					row.RevenueNow = v.Revenue
				}
				days := nowTaken.Time.Sub(priorTaken.Time).Hours() / 24.0
				if days > 0 {
					row.NetNewPerDay = float64(row.BookingsNow-row.BookingsThen) / days
				}
				out = append(out, row)
			}
			sort.Slice(out, func(i, j int) bool { return out[i].Date < out[j].Date })
			return printJSONFiltered(cmd.OutOrStdout(), out, flags)
		},
	}
	cmd.Flags().StringVar(&property, "property", "", "Limit to one property (omit for all)")
	cmd.Flags().StringVar(&window, "window", "30d", "Forward window from today")
	cmd.Flags().StringVar(&comparePrior, "compare-prior", "1w", "How far back the comparison snapshot should be (e.g. 1w, 14d)")
	cmd.Flags().IntVar(&vsWeeks, "vs-weeks", 0, "Shortcut: compare to a snapshot N weeks ago (overrides --compare-prior)")
	cmd.Flags().StringVar(&dbPath, "db", "", "Database path")
	return cmd
}
