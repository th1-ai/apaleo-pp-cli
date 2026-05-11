// Copyright 2026 piersthackray. Licensed under Apache-2.0. See LICENSE.

package cli

import (
	"encoding/json"
	"fmt"
	"sort"
	"time"

	"github.com/spf13/cobra"
)

type authExpiringRow struct {
	AuthID        string  `json:"authId"`
	ReservationID string  `json:"reservationId,omitempty"`
	ExpiresAt     string  `json:"expiresAt"`
	Arrival       string  `json:"arrival,omitempty"`
	Amount        float64 `json:"amount"`
	Currency      string  `json:"currency,omitempty"`
	RefreshOK     bool    `json:"refreshOK,omitempty"`
	Error         string  `json:"error,omitempty"`
}

func newAuthExpiringCmd(flags *rootFlags) *cobra.Command {
	var within string
	var refresh bool
	var dbPath string
	cmd := &cobra.Command{
		Use:   "auth-expiring",
		Short: "Authorizations expiring before guest arrival; optionally bulk-refresh",
		Long: `Joins synced authorizations + reservations and flags any auth that will
expire before its guest arrives. With --refresh, POSTs the refresh action
for each match. Saves a check-in being declined at the front desk.`,
		Example: `  apaleo-booking-pp-cli auth-expiring --within 48h
  apaleo-booking-pp-cli auth-expiring --within 24h --refresh`,
		Annotations: map[string]string{"pp:typed-exit-codes": "0,2"},
		RunE: func(cmd *cobra.Command, args []string) error {
			if dryRunOK(flags) {
				return nil
			}
			d, err := parseDuration(within)
			if err != nil {
				return fmt.Errorf("--within: %w", err)
			}
			deadline := time.Now().UTC().Add(d)
			db, err := openLocalStore(cmd.Context(), dbPath)
			if err != nil {
				return err
			}
			defer db.Close()
			auths, err := queryResources(cmd.Context(), db, rtAuthorization)
			if err != nil {
				return err
			}
			// Index reservations for arrival lookup
			arrivalByID := map[string]string{}
			reservations, _ := queryResources(cmd.Context(), db, rtReservation)
			for _, raw := range reservations {
				var r struct {
					ID      string `json:"id"`
					Arrival string `json:"arrival"`
				}
				_ = json.Unmarshal(raw, &r)
				if r.ID != "" {
					arrivalByID[r.ID] = r.Arrival
				}
			}
			var out []authExpiringRow
			for _, raw := range auths {
				var a struct {
					ID            string  `json:"id"`
					ReservationID string  `json:"reservationId"`
					ExpiresAt     string  `json:"expiresAt"`
					Amount        balance `json:"amount"`
					Status        string  `json:"status"`
				}
				if err := json.Unmarshal(raw, &a); err != nil {
					continue
				}
				if a.ID == "" {
					continue
				}
				exp := parseTime(a.ExpiresAt)
				if exp.IsZero() || exp.After(deadline) {
					continue
				}
				arrival := arrivalByID[a.ReservationID]
				if arrival != "" {
					at := parseTime(arrival)
					if !exp.Before(at) {
						continue
					}
				}
				out = append(out, authExpiringRow{
					AuthID:        a.ID,
					ReservationID: a.ReservationID,
					ExpiresAt:     a.ExpiresAt,
					Arrival:       arrival,
					Amount:        a.Amount.Amount,
					Currency:      a.Amount.Currency,
				})
			}
			if refresh && !flags.dryRun {
				c, err := flags.newClient()
				if err != nil {
					return err
				}
				for i := range out {
					path := fmt.Sprintf("/booking/v1/authorization-actions/%s/refresh", out[i].AuthID)
					_, _, err := c.Put(path, nil)
					if err != nil {
						out[i].Error = err.Error()
					} else {
						out[i].RefreshOK = true
					}
				}
			}
			sort.Slice(out, func(i, j int) bool { return out[i].ExpiresAt < out[j].ExpiresAt })
			return printJSONFiltered(cmd.OutOrStdout(), out, flags)
		},
	}
	cmd.Flags().StringVar(&within, "within", "48h", "Expiry horizon (48h, 24h, 7d)")
	cmd.Flags().BoolVar(&refresh, "refresh", false, "Refresh each matching authorization")
	cmd.Flags().StringVar(&dbPath, "db", "", "Database path")
	return cmd
}
