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

type occupancyRow struct {
	PropertyID  string  `json:"propertyId,omitempty"`
	Date        string  `json:"date"`
	RoomNights  int     `json:"roomNights"`
	Revenue     float64 `json:"revenue"`
	ADR         float64 `json:"adr"`
	Currency    string  `json:"currency,omitempty"`
}

func newOccupancyCmd(flags *rootFlags) *cobra.Command {
	var from, to string
	var by string
	var dbPath string
	cmd := &cobra.Command{
		Use:   "occupancy",
		Short: "Aggregate room-nights and ADR per property × date over a window",
		Long: `Walks reservations in the local store, expands timeSlices, and groups
by the chosen dimensions. ADR = revenue / room-nights. The Booking API does
not return this shape directly — it falls out of the local store join.
Pre-sync to keep fresh.`,
		Example: `  # Last 30 days, property × date
  apaleo-booking-pp-cli occupancy --from 2026-04-11 --to 2026-05-11

  # Property only, JSON
  apaleo-booking-pp-cli occupancy --from 2026-04-11 --to 2026-05-11 --by property --json`,
		Annotations: map[string]string{"mcp:read-only": "true"},
		RunE: func(cmd *cobra.Command, args []string) error {
			if dryRunOK(flags) {
				return nil
			}
			fromT, err := time.Parse("2006-01-02", from)
			if err != nil {
				return fmt.Errorf("--from: expected YYYY-MM-DD: %w", err)
			}
			toT, err := time.Parse("2006-01-02", to)
			if err != nil {
				return fmt.Errorf("--to: expected YYYY-MM-DD: %w", err)
			}
			db, err := openLocalStore(cmd.Context(), dbPath)
			if err != nil {
				return err
			}
			defer db.Close()
			raws, err := queryResources(cmd.Context(), db, rtReservation)
			if err != nil {
				return err
			}
			byProperty := strings.Contains(by, "property")
			byDate := strings.Contains(by, "date") || by == ""
			type key struct {
				PropertyID string
				Date       string
			}
			agg := map[key]*occupancyRow{}
			for _, raw := range raws {
				var r struct {
					Status   string `json:"status"`
					Property struct {
						ID string `json:"id"`
					} `json:"property"`
					TimeSlices []struct {
						ServiceDate string `json:"serviceDate"`
						BaseAmount  balance `json:"baseAmount"`
					} `json:"timeSlices"`
				}
				if err := json.Unmarshal(raw, &r); err != nil {
					continue
				}
				if r.Status == "Canceled" || r.Status == "NoShow" {
					continue
				}
				for _, ts := range r.TimeSlices {
					d := ts.ServiceDate
					if len(d) > 10 {
						d = d[:10]
					}
					dt, err := time.Parse("2006-01-02", d)
					if err != nil {
						continue
					}
					if dt.Before(fromT) || dt.After(toT) {
						continue
					}
					k := key{}
					if byProperty {
						k.PropertyID = r.Property.ID
					}
					if byDate {
						k.Date = d
					}
					row := agg[k]
					if row == nil {
						row = &occupancyRow{PropertyID: k.PropertyID, Date: k.Date, Currency: ts.BaseAmount.Currency}
						agg[k] = row
					}
					row.RoomNights++
					row.Revenue += ts.BaseAmount.Amount
				}
			}
			out := make([]occupancyRow, 0, len(agg))
			for _, r := range agg {
				if r.RoomNights > 0 {
					r.ADR = r.Revenue / float64(r.RoomNights)
				}
				out = append(out, *r)
			}
			sort.Slice(out, func(i, j int) bool {
				if out[i].Date != out[j].Date {
					return out[i].Date < out[j].Date
				}
				return out[i].PropertyID < out[j].PropertyID
			})
			return printJSONFiltered(cmd.OutOrStdout(), out, flags)
		},
	}
	cmd.Flags().StringVar(&from, "from", "", "Start date YYYY-MM-DD (required)")
	cmd.Flags().StringVar(&to, "to", "", "End date YYYY-MM-DD (required)")
	cmd.Flags().StringVar(&by, "by", "property,date", "Group dimensions: property,date | property | date")
	cmd.Flags().StringVar(&dbPath, "db", "", "Database path")
	return cmd
}
