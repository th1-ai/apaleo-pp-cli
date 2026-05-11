// Copyright 2026 piersthackray. Licensed under Apache-2.0. See LICENSE.

package cli

import (
	"encoding/json"
	"sort"

	"github.com/spf13/cobra"
)

type brandRollupRow struct {
	Brand       string         `json:"brand"`
	Properties  int            `json:"properties"`
	UnitCount   int            `json:"unitCount"`
	Countries   []string       `json:"countries"`
	StatusMix   map[string]int `json:"statusMix"`
	ArchivedNum int            `json:"archivedCount"`
}

func newBrandRollupCmd(flags *rootFlags) *cobra.Command {
	var dbPath string
	cmd := &cobra.Command{
		Use:   "brand-rollup",
		Short: "Group properties by brand: unit count, countries, status mix, archive count",
		Long:  `Weekly brand-level KPI snapshot. Run 'sync' first.`,
		Example: `  apaleo-inventory-pp-cli brand-rollup --agent
  apaleo-inventory-pp-cli brand-rollup --json`,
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
			agg := map[string]*brandRollupRow{}
			countriesSeen := map[string]map[string]bool{}
			for _, raw := range props {
				var p struct {
					ID          string `json:"id"`
					Status      string `json:"status"`
					BrandName   string `json:"brandName"`
					CompanyName string `json:"companyName"`
					Location    struct {
						CountryCode string `json:"countryCode"`
					} `json:"location"`
				}
				if err := json.Unmarshal(raw, &p); err != nil {
					continue
				}
				// Skip placeholder/empty rows (e.g. dry-run sync writes a {"dry_run": true}
				// stub). A real property always has an id.
				if p.ID == "" {
					continue
				}
				brand := p.BrandName
				if brand == "" {
					brand = p.CompanyName
				}
				if brand == "" {
					brand = "(unbranded)"
				}
				row := agg[brand]
				if row == nil {
					row = &brandRollupRow{Brand: brand, StatusMix: map[string]int{}}
					agg[brand] = row
					countriesSeen[brand] = map[string]bool{}
				}
				row.Properties++
				row.UnitCount += unitsByProperty[p.ID]
				row.StatusMix[p.Status]++
				if p.Location.CountryCode != "" {
					countriesSeen[brand][p.Location.CountryCode] = true
				}
				if p.Status == "Archived" {
					row.ArchivedNum++
				}
			}
			out := make([]brandRollupRow, 0, len(agg))
			for k, row := range agg {
				for c := range countriesSeen[k] {
					row.Countries = append(row.Countries, c)
				}
				sort.Strings(row.Countries)
				out = append(out, *row)
			}
			sort.Slice(out, func(i, j int) bool { return out[i].UnitCount > out[j].UnitCount })
			return printJSONFiltered(cmd.OutOrStdout(), out, flags)
		},
	}
	cmd.Flags().StringVar(&dbPath, "db", "", "Database path")
	return cmd
}
