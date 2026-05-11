// Copyright 2026 piersthackray. Licensed under Apache-2.0. See LICENSE.

package cli

import (
	"encoding/json"
	"fmt"
	"sort"
	"time"

	"github.com/spf13/cobra"
)

type rateGridRow struct {
	RatePlanID   string  `json:"ratePlanId"`
	RatePlanName string  `json:"ratePlanName,omitempty"`
	Date         string  `json:"date"`
	Amount       float64 `json:"amount"`
	Currency     string  `json:"currency,omitempty"`
}

func newRateGridCmd(flags *rootFlags) *cobra.Command {
	var from, to, propertyID string
	cmd := &cobra.Command{
		Use:   "rate-grid",
		Short: "Cross rate-plan × date rate matrix over a window — replaces N round-trips",
		Long: `Fetches /rateplan/v1/rates with a date window in one call, joins with
synced rate plans for names, and emits one row per (rate plan × date)
combination. The Apaleo UI requires one click per rate plan to see this.`,
		Example: `  apaleo-rate-plan-pp-cli rate-grid --from 2026-05-15 --to 2026-05-30 --agent
  apaleo-rate-plan-pp-cli rate-grid --from 2026-05-15 --to 2026-05-22 --property BER --csv`,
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
				return fmt.Errorf("--from: %w", err)
			}
			toT, err := time.Parse("2006-01-02", to)
			if err != nil {
				return fmt.Errorf("--to: %w", err)
			}
			c, err := flags.newClient()
			if err != nil {
				return err
			}
			// Resolve rate-plan names from local store (best effort)
			names := map[string]string{}
			db, err := openLocalStore(cmd.Context(), "")
			if err == nil {
				raws, _ := queryResources(cmd.Context(), db, rtRatePlan)
				for _, raw := range raws {
					var r struct {
						ID   string `json:"id"`
						Name string `json:"name"`
					}
					_ = json.Unmarshal(raw, &r)
					if r.ID != "" {
						names[r.ID] = r.Name
					}
				}
				_ = db.Close()
			}
			params := map[string]string{
				"from": fromT.Format(time.RFC3339),
				"to":   toT.Format(time.RFC3339),
			}
			if propertyID != "" {
				params["propertyId"] = propertyID
			}
			body, err := c.Get("/rateplan/v1/rates", params)
			if err != nil {
				return fmt.Errorf("fetching rates: %w", err)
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
			if err := json.Unmarshal(body, &resp); err != nil {
				return err
			}
			var out []rateGridRow
			for _, rp := range resp.RatePlans {
				for _, ts := range rp.TimeSlices {
					d := ts.ServiceDate
					if len(d) > 10 {
						d = d[:10]
					}
					out = append(out, rateGridRow{
						RatePlanID:   rp.ID,
						RatePlanName: names[rp.ID],
						Date:         d,
						Amount:       ts.Price.Amount,
						Currency:     ts.Price.Currency,
					})
				}
			}
			sort.Slice(out, func(i, j int) bool {
				if out[i].Date != out[j].Date {
					return out[i].Date < out[j].Date
				}
				return out[i].RatePlanID < out[j].RatePlanID
			})
			return printJSONFiltered(cmd.OutOrStdout(), out, flags)
		},
	}
	cmd.Flags().StringVar(&from, "from", "", "Start date YYYY-MM-DD (required)")
	cmd.Flags().StringVar(&to, "to", "", "End date YYYY-MM-DD (required)")
	cmd.Flags().StringVar(&propertyID, "property", "", "Limit to one property")
	return cmd
}
