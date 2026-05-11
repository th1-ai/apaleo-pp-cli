// Copyright 2026 piersthackray. Licensed under Apache-2.0. See LICENSE.

package cli

import (
	"encoding/json"
	"sort"

	"github.com/spf13/cobra"
)

type coverageRow struct {
	Attribute       string  `json:"attribute"`
	UnitsWith       int     `json:"unitsWith"`
	UnitsWithout    int     `json:"unitsWithout"`
	CoveragePercent float64 `json:"coveragePercent"`
}

func newAttributeCoverageCmd(flags *rootFlags) *cobra.Command {
	var dbPath string
	cmd := &cobra.Command{
		Use:   "attribute-coverage",
		Short: "Unit-attribute coverage % across the portfolio, ranked",
		Long: `For each unit attribute defined in the portfolio, counts how many units
have it and computes coverage %. Run 'sync' first.`,
		Example: `  apaleo-inventory-pp-cli attribute-coverage --json
  apaleo-inventory-pp-cli attribute-coverage --select attribute,coveragePercent --csv`,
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
			attrs, err := queryResources(cmd.Context(), db, rtUnitAttribute)
			if err != nil {
				return err
			}
			attrNames := map[string]string{}
			for _, raw := range attrs {
				var a struct {
					ID   string `json:"id"`
					Name string `json:"name"`
				}
				_ = json.Unmarshal(raw, &a)
				if a.ID != "" {
					attrNames[a.ID] = a.Name
				}
			}
			units, err := queryInventoryRaw(cmd.Context(), db)
			if err != nil {
				return err
			}
			totalUnits := len(units)
			counts := map[string]int{}
			for _, raw := range units {
				var u struct {
					UnitAttributes []struct {
						ID string `json:"id"`
					} `json:"unitAttributes"`
				}
				if err := json.Unmarshal(raw, &u); err != nil {
					continue
				}
				seen := map[string]bool{}
				for _, a := range u.UnitAttributes {
					if !seen[a.ID] {
						counts[a.ID]++
						seen[a.ID] = true
					}
				}
			}
			out := make([]coverageRow, 0, len(attrNames))
			for id, name := range attrNames {
				with := counts[id]
				without := totalUnits - with
				cov := 0.0
				if totalUnits > 0 {
					cov = float64(with) / float64(totalUnits) * 100.0
				}
				display := name
				if display == "" {
					display = id
				}
				out = append(out, coverageRow{
					Attribute:       display,
					UnitsWith:       with,
					UnitsWithout:    without,
					CoveragePercent: cov,
				})
			}
			sort.Slice(out, func(i, j int) bool { return out[i].CoveragePercent < out[j].CoveragePercent })
			return printJSONFiltered(cmd.OutOrStdout(), out, flags)
		},
	}
	cmd.Flags().StringVar(&dbPath, "db", "", "Database path")
	return cmd
}
