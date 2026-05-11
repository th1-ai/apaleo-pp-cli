// Copyright 2026 piersthackray. Licensed under Apache-2.0. See LICENSE.

package cli

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/spf13/cobra"
)

type sinceRow struct {
	ID           string    `json:"id"`
	ResourceType string    `json:"resource_type"`
	Modified     time.Time `json:"modified"`
	Summary      string    `json:"summary,omitempty"`
}

func newSinceCmd(flags *rootFlags) *cobra.Command {
	var dur string
	var table string
	var dbPath string
	cmd := &cobra.Command{
		Use:   "since [duration]",
		Short: "What's been modified locally since N (e.g. 6h, 2d)",
		Long: `Reads the local store and returns every record whose 'modified' field
falls inside the window. Webhook substitute for integration devs: run
sync, then 'since 6h' to see the diff. Without --table, scans all
booking-flavored resource types.`,
		Example: `  apaleo-booking-pp-cli since --duration 6h
  apaleo-booking-pp-cli since --duration 24h --table booking-v1-reservations --json`,
		Annotations: map[string]string{"mcp:read-only": "true"},
		RunE: func(cmd *cobra.Command, args []string) error {
			if dryRunOK(flags) {
				return nil
			}
			if len(args) > 0 {
				dur = args[0]
			}
			d, err := parseDuration(dur)
			if err != nil {
				return fmt.Errorf("duration: %w", err)
			}
			cutoff := time.Now().UTC().Add(-d)
			db, err := openLocalStore(cmd.Context(), dbPath)
			if err != nil {
				return err
			}
			defer db.Close()
			types := []string{rtReservation, rtBooking, rtBlock, rtGroup, rtAuthorization, rtPaymentAccount}
			if table != "" {
				types = []string{table}
			}
			var out []sinceRow
			for _, t := range types {
				rows, err := queryResources(cmd.Context(), db, t)
				if err != nil {
					continue
				}
				for _, raw := range rows {
					var meta struct {
						ID       string `json:"id"`
						Modified string `json:"modified"`
						Updated  string `json:"updated"`
						Created  string `json:"created"`
						Status   string `json:"status,omitempty"`
					}
					_ = json.Unmarshal(raw, &meta)
					mod := meta.Modified
					if mod == "" {
						mod = meta.Updated
					}
					if mod == "" {
						mod = meta.Created
					}
					mt := parseTime(mod)
					if mt.Before(cutoff) {
						continue
					}
					out = append(out, sinceRow{
						ID:           meta.ID,
						ResourceType: t,
						Modified:     mt,
						Summary:      meta.Status,
					})
				}
			}
			return printJSONFiltered(cmd.OutOrStdout(), out, flags)
		},
	}
	cmd.Flags().StringVar(&dur, "duration", "24h", "Window: 6h, 24h, 7d, 2w, etc.")
	cmd.Flags().StringVar(&table, "table", "", "Limit to one resource_type (e.g. booking-v1-reservations)")
	cmd.Flags().StringVar(&dbPath, "db", "", "Database path")
	return cmd
}
