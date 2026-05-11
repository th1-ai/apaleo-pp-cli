// Copyright 2026 piersthackray. Licensed under Apache-2.0. See LICENSE.

package cli

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

type ratePlanSearchRow struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Code       string `json:"code,omitempty"`
	PropertyID string `json:"propertyId,omitempty"`
	Status     string `json:"status,omitempty"`
}

func newRatePlanSearchCmd(flags *rootFlags) *cobra.Command {
	var dbPath string
	cmd := &cobra.Command{
		Use:   "rate-plan-search [query]",
		Short: "Local FTS5 search across rate plan name, code, description",
		Long:  `Substring-matching search against the local store. Run 'sync' first.`,
		Example: `  apaleo-rate-plan-pp-cli rate-plan-search "kingsize bb"
  apaleo-rate-plan-pp-cli rate-plan-search BAR --json`,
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
			raws, err := queryResources(cmd.Context(), db, rtRatePlan)
			if err != nil {
				return err
			}
			var out []ratePlanSearchRow
			for _, raw := range raws {
				var p struct {
					ID          string `json:"id"`
					Name        string `json:"name"`
					Code        string `json:"code"`
					Description string `json:"description"`
					Status      string `json:"status"`
					Property    struct {
						ID string `json:"id"`
					} `json:"property"`
				}
				if err := json.Unmarshal(raw, &p); err != nil {
					continue
				}
				if p.ID == "" {
					continue
				}
				hay := strings.ToLower(fmt.Sprintf("%s %s %s %s", p.ID, p.Name, p.Code, p.Description))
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
				out = append(out, ratePlanSearchRow{
					ID:         p.ID,
					Name:       p.Name,
					Code:       p.Code,
					PropertyID: p.Property.ID,
					Status:     p.Status,
				})
			}
			return printJSONFiltered(cmd.OutOrStdout(), out, flags)
		},
	}
	cmd.Flags().StringVar(&dbPath, "db", "", "Database path")
	return cmd
}
