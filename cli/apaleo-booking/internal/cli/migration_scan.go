// Copyright 2026 piersthackray. Licensed under Apache-2.0. See LICENSE.

package cli

import (
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"
)

type migrationHit struct {
	ID           string `json:"id"`
	ResourceType string `json:"resource_type"`
	FieldValue   any    `json:"field_value"`
}

func newMigrationScanCmd(flags *rootFlags) *cobra.Command {
	var field string
	var dbPath string
	cmd := &cobra.Command{
		Use:   "migration-scan",
		Short: "Scan synced rows for a deprecated/breaking-change field (e.g. paymentAccount)",
		Long: `Walks the local store and reports every row where the named JSON field
is still set to a non-null value. Ahead of an Apaleo breaking-change date
(e.g. 2026-05-15: paymentAccount -> paymentAccountID), run this to find
which bookings/reservations still need migration in your downstream code.`,
		Example: `  # Default scan: paymentAccount field (the 2026-05-15 breaking change)
  apaleo-booking-pp-cli migration-scan

  # Scan a different deprecated field
  apaleo-booking-pp-cli migration-scan --field someOldField --json`,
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
			types := []string{rtReservation, rtBooking, rtGroup}
			var hits []migrationHit
			for _, t := range types {
				rows, err := queryResources(cmd.Context(), db, t)
				if err != nil {
					continue
				}
				for _, raw := range rows {
					var obj map[string]any
					if err := json.Unmarshal(raw, &obj); err != nil {
						continue
					}
					v, present := obj[field]
					if !present || v == nil {
						continue
					}
					id, _ := obj["id"].(string)
					hits = append(hits, migrationHit{
						ID:           id,
						ResourceType: t,
						FieldValue:   v,
					})
				}
			}
			fmt.Fprintf(cmd.ErrOrStderr(), "scanned for %q: %d rows still set\n", field, len(hits))
			return printJSONFiltered(cmd.OutOrStdout(), hits, flags)
		},
	}
	cmd.Flags().StringVar(&field, "field", "paymentAccount", "JSON field name to scan for (top level)")
	cmd.Flags().StringVar(&dbPath, "db", "", "Database path")
	return cmd
}
