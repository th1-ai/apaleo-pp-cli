// Copyright 2026 piersthackray. Licensed under Apache-2.0. See LICENSE.

package cli

import (
	"encoding/json"
	"sort"

	"github.com/spf13/cobra"
)

type portfolioRow struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Status    string `json:"status"`
	Brand     string `json:"brand,omitempty"`
	Country   string `json:"country,omitempty"`
	Currency  string `json:"currency,omitempty"`
	Timezone  string `json:"timezone,omitempty"`
	UnitCount int    `json:"unitCount"`
}

func newPortfolioOverviewCmd(flags *rootFlags) *cobra.Command {
	var dbPath string
	cmd := &cobra.Command{
		Use:   "portfolio-overview",
		Short: "One row per property: status, unit count, brand, country, currency, timezone",
		Long: `Joins properties + units from the local store into one cross-property view.
Replaces N UI tabs for chain operators. Run 'sync' first to populate the store.`,
		Example: `  apaleo-inventory-pp-cli portfolio-overview --agent
  apaleo-inventory-pp-cli portfolio-overview --select id,name,status,unitCount,brand --csv`,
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
			props, err := queryResources(cmd.Context(), db, rtProperty)
			if err != nil {
				return err
			}
			units, _ := queryInventoryRaw(cmd.Context(), db)
			unitsByProperty := map[string]int{}
			for _, raw := range units {
				var u struct {
					Property struct {
						ID string `json:"id"`
					} `json:"property"`
				}
				_ = json.Unmarshal(raw, &u)
				if u.Property.ID != "" {
					unitsByProperty[u.Property.ID]++
				}
			}
			out := []portfolioRow{}
			for _, raw := range props {
				var p struct {
					ID          string `json:"id"`
					Name        string `json:"name"`
					Status      string `json:"status"`
					BrandName   string `json:"brandName"`
					CompanyName string `json:"companyName"`
					Currency    string `json:"currency"`
					TimeZone    string `json:"timeZone"`
					Location    struct {
						CountryCode string `json:"countryCode"`
					} `json:"location"`
				}
				if err := json.Unmarshal(raw, &p); err != nil {
					continue
				}
				// Skip placeholder/empty rows (e.g. dry-run sync writes a {"dry_run": true}
				// stub). A real property always has an id; without one, callers cannot
				// reference the row anyway.
				if p.ID == "" {
					continue
				}
				brand := p.BrandName
				if brand == "" {
					brand = p.CompanyName
				}
				out = append(out, portfolioRow{
					ID:        p.ID,
					Name:      p.Name,
					Status:    p.Status,
					Brand:     brand,
					Country:   p.Location.CountryCode,
					Currency:  p.Currency,
					Timezone:  p.TimeZone,
					UnitCount: unitsByProperty[p.ID],
				})
			}
			sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
			return printJSONFiltered(cmd.OutOrStdout(), out, flags)
		},
	}
	cmd.Flags().StringVar(&dbPath, "db", "", "Database path")
	return cmd
}
