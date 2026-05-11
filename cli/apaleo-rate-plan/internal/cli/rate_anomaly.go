// Copyright 2026 piersthackray. Licensed under Apache-2.0. See LICENSE.

package cli

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"time"

	"github.com/spf13/cobra"
)

type rateAnomalyRow struct {
	RatePlanID   string  `json:"ratePlanId"`
	ServiceDate  string  `json:"serviceDate"`
	BaselineRate float64 `json:"baselineRate"`
	CurrentRate  float64 `json:"currentRate"`
	DriftPercent float64 `json:"driftPercent"`
	Currency     string  `json:"currency,omitempty"`
}

func newRateAnomalyCmd(flags *rootFlags) *cobra.Command {
	var threshold float64
	var takeSnap bool
	var from, to string
	var dbPath string
	cmd := &cobra.Command{
		Use:   "rate-anomaly",
		Short: "Detect rate plans whose current rates drift >X% from a saved baseline snapshot",
		Long: `Compares current rates (live) against the oldest snapshot inside --window.
With --take-snapshot, records a snapshot first so future runs have a
baseline to diff against.`,
		Example: `  # Seed the baseline today
  apaleo-rate-plan-pp-cli rate-anomaly --take-snapshot --from 2026-05-15 --to 2026-05-30

  # Detect drift > 25%
  apaleo-rate-plan-pp-cli rate-anomaly --threshold 25 --from 2026-05-15 --to 2026-05-30`,
		Annotations: map[string]string{"mcp:read-only": "true"},
		RunE: func(cmd *cobra.Command, args []string) error {
			if dryRunOK(flags) {
				return nil
			}
			if from == "" || to == "" {
				return fmt.Errorf("--from and --to are required (YYYY-MM-DD)")
			}
			fromT, err := time.Parse("2006-01-02", from)
			if err != nil {
				return err
			}
			toT, err := time.Parse("2006-01-02", to)
			if err != nil {
				return err
			}
			db, err := openLocalStore(cmd.Context(), dbPath)
			if err != nil {
				return err
			}
			defer db.Close()
			if err := ensureRateSnapshotTable(cmd.Context(), db); err != nil {
				return err
			}
			c, err := flags.newClient()
			if err != nil {
				return err
			}
			// Fetch current rates from API
			body, err := c.Get("/rateplan/v1/rates", map[string]string{
				"from": fromT.Format(time.RFC3339),
				"to":   toT.Format(time.RFC3339),
			})
			if err != nil {
				return err
			}
			var resp struct {
				RatePlans []struct {
					ID         string `json:"id"`
					TimeSlices []struct {
						ServiceDate string   `json:"serviceDate"`
						Price       monetary `json:"price"`
					} `json:"timeSlices"`
				} `json:"ratePlans"`
			}
			_ = json.Unmarshal(body, &resp)
			now := time.Now().UTC()
			currentByKey := map[string]struct {
				Amount   float64
				Currency string
			}{}
			for _, rp := range resp.RatePlans {
				for _, ts := range rp.TimeSlices {
					d := ts.ServiceDate
					if len(d) > 10 {
						d = d[:10]
					}
					key := rp.ID + "|" + d
					currentByKey[key] = struct {
						Amount   float64
						Currency string
					}{ts.Price.Amount, ts.Price.Currency}
				}
			}
			if takeSnap {
				tx, _ := db.DB().BeginTx(cmd.Context(), nil)
				stmt, _ := tx.PrepareContext(cmd.Context(), `INSERT OR REPLACE INTO rate_snapshots (taken_at, rate_plan_id, service_date, amount, currency) VALUES (?, ?, ?, ?, ?)`)
				for k, v := range currentByKey {
					var id, date string
					for i := 0; i < len(k); i++ {
						if k[i] == '|' {
							id = k[:i]
							date = k[i+1:]
							break
						}
					}
					_, _ = stmt.ExecContext(cmd.Context(), now, id, date, v.Amount, v.Currency)
				}
				_ = stmt.Close()
				_ = tx.Commit()
				fmt.Fprintln(cmd.ErrOrStderr(), "snapshot saved at", now.Format(time.RFC3339))
			}
			// Baseline = earliest snapshot before now
			var baselineAt sql.NullTime
			_ = db.DB().QueryRowContext(cmd.Context(), `SELECT MIN(taken_at) FROM rate_snapshots WHERE taken_at < ?`, now).Scan(&baselineAt)
			if !baselineAt.Valid {
				fmt.Fprintln(cmd.ErrOrStderr(), "no baseline snapshot — run with --take-snapshot first")
				return printJSONFiltered(cmd.OutOrStdout(), []rateAnomalyRow{}, flags)
			}
			rows, err := db.DB().QueryContext(cmd.Context(), `SELECT rate_plan_id, service_date, amount, currency FROM rate_snapshots WHERE taken_at = ?`, baselineAt.Time)
			if err != nil {
				return err
			}
			defer rows.Close()
			out := []rateAnomalyRow{}
			for rows.Next() {
				var rpID, date, cur string
				var amt float64
				if err := rows.Scan(&rpID, &date, &amt, &cur); err != nil {
					continue
				}
				key := rpID + "|" + date
				curr, ok := currentByKey[key]
				if !ok || amt == 0 {
					continue
				}
				drift := math.Abs(curr.Amount-amt) / amt * 100.0
				if drift < threshold {
					continue
				}
				out = append(out, rateAnomalyRow{
					RatePlanID:   rpID,
					ServiceDate:  date,
					BaselineRate: amt,
					CurrentRate:  curr.Amount,
					DriftPercent: drift,
					Currency:     cur,
				})
			}
			sort.Slice(out, func(i, j int) bool { return out[i].DriftPercent > out[j].DriftPercent })
			return printJSONFiltered(cmd.OutOrStdout(), out, flags)
		},
	}
	cmd.Flags().Float64Var(&threshold, "threshold", 25, "Percent drift threshold")
	cmd.Flags().BoolVar(&takeSnap, "take-snapshot", false, "Record a baseline snapshot before comparing")
	cmd.Flags().StringVar(&from, "from", "", "Start date YYYY-MM-DD (required)")
	cmd.Flags().StringVar(&to, "to", "", "End date YYYY-MM-DD (required)")
	cmd.Flags().StringVar(&dbPath, "db", "", "Database path")
	return cmd
}
