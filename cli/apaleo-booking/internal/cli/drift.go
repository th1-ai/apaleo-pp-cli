// Copyright 2026 piersthackray. Licensed under Apache-2.0. See LICENSE.

package cli

import (
	"database/sql"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

type driftRow struct {
	Dimension     map[string]string `json:"dimension"`
	CountThen     int               `json:"countThen"`
	CountNow      int               `json:"countNow"`
	CountDelta    int               `json:"countDelta"`
	RevenueThen   float64           `json:"revenueThen"`
	RevenueNow    float64           `json:"revenueNow"`
	RevenueDelta  float64           `json:"revenueDelta"`
}

func newDriftCmd(flags *rootFlags) *cobra.Command {
	var since string
	var by string
	var takeSnap bool
	var dbPath string
	cmd := &cobra.Command{
		Use:   "drift",
		Short: "Diff a saved reservation snapshot vs today, grouped by dimension",
		Long: `Compares the oldest reservation_snapshots rows newer than --since against
today's snapshot. With --take-snapshot, writes a snapshot first so future
runs have a baseline to diff against. If no prior snapshot is present,
returns nothing and reminds you to seed with --take-snapshot.`,
		Example: `  # Seed the baseline today, run drift next week
  apaleo-booking-pp-cli drift --take-snapshot

  # Drift since 7 days ago, by source and segment
  apaleo-booking-pp-cli drift --since 7d --by source,marketSegment`,
		Annotations: map[string]string{"mcp:read-only": "true"},
		RunE: func(cmd *cobra.Command, args []string) error {
			if dryRunOK(flags) {
				return nil
			}
			db, err := openLocalStore(cmd.Context(), dbPath)
			if err != nil {
				return err
			}
			defer db.Close()
			now := time.Now().UTC()
			if takeSnap {
				if _, err := takeSnapshot(cmd.Context(), db, now); err != nil {
					return fmt.Errorf("taking snapshot: %w", err)
				}
				if _, err := takeSnapshot(cmd.Context(), db, now); err == nil {
					fmt.Fprintln(cmd.ErrOrStderr(), "snapshot saved at", now.Format(time.RFC3339))
				}
			}
			if err := ensureSnapshotTable(cmd.Context(), db); err != nil {
				return err
			}
			d, err := parseDuration(since)
			if err != nil {
				return fmt.Errorf("--since: %w", err)
			}
			cutoff := now.Add(-d)
			// Find the oldest snapshot newer than cutoff
			var thenTime sql.NullTime
			err = db.DB().QueryRowContext(cmd.Context(), `SELECT MIN(taken_at) FROM reservation_snapshots WHERE taken_at >= ?`, cutoff).Scan(&thenTime)
			if err != nil || !thenTime.Valid {
				fmt.Fprintln(cmd.ErrOrStderr(), "no baseline snapshot found inside the window — run with --take-snapshot to seed")
				return printJSONFiltered(cmd.OutOrStdout(), []driftRow{}, flags)
			}
			// Latest snapshot
			var nowTime sql.NullTime
			_ = db.DB().QueryRowContext(cmd.Context(), `SELECT MAX(taken_at) FROM reservation_snapshots`).Scan(&nowTime)
			if !nowTime.Valid {
				return nil
			}
			dims := strings.Split(by, ",")
			for i := range dims {
				dims[i] = strings.TrimSpace(dims[i])
			}
			thenAgg, err := aggSnapshot(cmd.Context(), db, thenTime.Time, dims)
			if err != nil {
				return err
			}
			nowAgg, err := aggSnapshot(cmd.Context(), db, nowTime.Time, dims)
			if err != nil {
				return err
			}
			rows := mergeSnapshotAgg(thenAgg, nowAgg)
			sort.Slice(rows, func(i, j int) bool { return rows[i].RevenueDelta > rows[j].RevenueDelta })
			return printJSONFiltered(cmd.OutOrStdout(), rows, flags)
		},
	}
	cmd.Flags().StringVar(&since, "since", "7d", "Window backward from now to look for a baseline snapshot")
	cmd.Flags().StringVar(&by, "by", "source", "CSV of dimensions: source,channel,ratePlan,marketSegment,property")
	cmd.Flags().BoolVar(&takeSnap, "take-snapshot", false, "Write a fresh snapshot row before computing drift")
	cmd.Flags().StringVar(&dbPath, "db", "", "Database path")
	return cmd
}
