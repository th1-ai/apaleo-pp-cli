// Copyright 2026 piersthackray. Licensed under Apache-2.0. See LICENSE.

package cli

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/spf13/cobra"
)

type noshowRow struct {
	ID         string `json:"id"`
	PropertyID string `json:"propertyId,omitempty"`
	Arrival    string `json:"arrival"`
	Guest      string `json:"guest,omitempty"`
	Applied    bool   `json:"applied"`
	Error      string `json:"error,omitempty"`
}

func newNoshowDetectCmd(flags *rootFlags) *cobra.Command {
	var asOf string
	var apply bool
	var dbPath string
	cmd := &cobra.Command{
		Use:   "noshow-detect",
		Short: "Find yesterday's Confirmed arrivals that never checked in; optionally bulk no-show them",
		Long: `Queries the local store for reservations with arrival date = --as-of and
status = Confirmed where checkInTime is empty. By default just reports.
With --apply (and not --dry-run), POSTs /reservation-actions/{id}/noshow for
each match. Always pre-syncs reservations to ensure freshness.`,
		Example: `  apaleo-booking-pp-cli noshow-detect
  apaleo-booking-pp-cli noshow-detect --as-of 2026-05-10 --apply`,
		Annotations: map[string]string{"pp:typed-exit-codes": "0,2"},
		RunE: func(cmd *cobra.Command, args []string) error {
			if dryRunOK(flags) {
				return nil
			}
			day := time.Now().UTC().AddDate(0, 0, -1)
			if asOf != "" {
				t, err := time.Parse("2006-01-02", asOf)
				if err != nil {
					return fmt.Errorf("--as-of: expected YYYY-MM-DD: %w", err)
				}
				day = t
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
			var matches []noshowRow
			for _, raw := range raws {
				var r struct {
					ID            string `json:"id"`
					Status        string `json:"status"`
					Arrival       string `json:"arrival"`
					CheckInTime   string `json:"checkInTime"`
					NoShowTime    string `json:"noShowTime"`
					Property      struct {
						ID string `json:"id"`
					} `json:"property"`
					PrimaryGuest struct {
						LastName string `json:"lastName"`
					} `json:"primaryGuest"`
				}
				if err := json.Unmarshal(raw, &r); err != nil {
					continue
				}
				if r.Status != "Confirmed" {
					continue
				}
				if r.CheckInTime != "" || r.NoShowTime != "" {
					continue
				}
				at := parseTime(r.Arrival)
				if at.IsZero() {
					continue
				}
				if at.Year() != day.Year() || at.YearDay() != day.YearDay() {
					continue
				}
				matches = append(matches, noshowRow{
					ID:         r.ID,
					PropertyID: r.Property.ID,
					Arrival:    r.Arrival,
					Guest:      r.PrimaryGuest.LastName,
				})
			}
			if apply && !flags.dryRun {
				c, err := flags.newClient()
				if err != nil {
					return err
				}
				for i := range matches {
					path := fmt.Sprintf("/booking/v1/reservation-actions/%s/noshow", matches[i].ID)
					_, _, err := c.Put(path, nil)
					if err != nil {
						matches[i].Error = err.Error()
					} else {
						matches[i].Applied = true
					}
				}
			}
			fmt.Fprintf(cmd.ErrOrStderr(), "no-show candidates for %s: %d\n", day.Format("2006-01-02"), len(matches))
			return printJSONFiltered(cmd.OutOrStdout(), matches, flags)
		},
	}
	cmd.Flags().StringVar(&asOf, "as-of", "", "Arrival date YYYY-MM-DD (default: yesterday UTC)")
	cmd.Flags().BoolVar(&apply, "apply", false, "POST the noshow action for each match (otherwise just report)")
	cmd.Flags().StringVar(&dbPath, "db", "", "Database path")
	return cmd
}
