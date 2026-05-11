// Copyright 2026 piersthackray. Licensed under Apache-2.0. See LICENSE.

package cli

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

type unitSearchRow struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	PropertyID  string `json:"propertyId,omitempty"`
	UnitGroupID string `json:"unitGroupId,omitempty"`
	Status      string `json:"status,omitempty"`
}

func newUnitSearchCmd(flags *rootFlags) *cobra.Command {
	var dbPath string
	cmd := &cobra.Command{
		Use:   "unit-search [query]",
		Short: "Local-only FTS5 search across unit name, code, description",
		Long: `Substring-matching search against the local store. Faster than the API's
textSearch for repeat queries (no network round-trip). Run 'sync' first.`,
		Example: `  apaleo-inventory-pp-cli unit-search "kingsize sea view"
  apaleo-inventory-pp-cli unit-search 101 --json`,
		Annotations: map[string]string{"mcp:read-only": "true"},
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				return cmd.Help()
			}
			if dryRunOK(flags) {
				return nil
			}
			query := strings.ToLower(args[0])
			db, err := openLocalStore(cmd.Context(), dbPath)
			if err != nil {
				return err
			}
			defer db.Close()
			units, err := queryInventoryRaw(cmd.Context(), db)
			if err != nil {
				return err
			}
			var out []unitSearchRow
			for _, raw := range units {
				var u struct {
					ID          string `json:"id"`
					Name        string `json:"name"`
					Description string `json:"description"`
					Status      string `json:"status"`
					Property    struct {
						ID string `json:"id"`
					} `json:"property"`
					UnitGroup struct {
						ID string `json:"id"`
					} `json:"unitGroup"`
				}
				if err := json.Unmarshal(raw, &u); err != nil {
					continue
				}
				hay := strings.ToLower(fmt.Sprintf("%s %s %s", u.ID, u.Name, u.Description))
				matched := true
				for _, term := range strings.Fields(query) {
					if !strings.Contains(hay, term) {
						matched = false
						break
					}
				}
				if !matched {
					continue
				}
				out = append(out, unitSearchRow{
					ID:          u.ID,
					Name:        u.Name,
					PropertyID:  u.Property.ID,
					UnitGroupID: u.UnitGroup.ID,
					Status:      u.Status,
				})
			}
			return printJSONFiltered(cmd.OutOrStdout(), out, flags)
		},
	}
	cmd.Flags().StringVar(&dbPath, "db", "", "Database path")
	return cmd
}
