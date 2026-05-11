// Copyright 2026 piersthackray. Licensed under Apache-2.0. See LICENSE.

package cli

import (
	"encoding/json"
	"sort"

	"github.com/spf13/cobra"
)

type companyRollupRow struct {
	CompanyID      string   `json:"companyId"`
	CompanyName    string   `json:"companyName"`
	Code           string   `json:"code,omitempty"`
	CorporateCodes []string `json:"corporateCodes,omitempty"`
	RatePlans      []string `json:"ratePlans,omitempty"`
}

func newCompanyRollupCmd(flags *rootFlags) *cobra.Command {
	var dbPath string
	cmd := &cobra.Command{
		Use:   "company-rollup",
		Short: "Companies × their corporate codes × their rate plans — sales view",
		Long: `Joins synced companies, corporate codes, and rate plans into one row per
company. The relations only co-exist locally; the API would need N round-trips.`,
		Example: `  apaleo-rate-plan-pp-cli company-rollup --agent
  apaleo-rate-plan-pp-cli company-rollup --json --select companyId,companyName,ratePlans`,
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
			companies, _ := queryResources(cmd.Context(), db, rtCompany)
			corpCodes, _ := queryResources(cmd.Context(), db, rtCorporateCode)
			ratePlans, _ := queryResources(cmd.Context(), db, rtRatePlan)
			byCompany := map[string]*companyRollupRow{}
			for _, raw := range companies {
				var co struct {
					ID   string `json:"id"`
					Name string `json:"name"`
					Code string `json:"code"`
				}
				if err := json.Unmarshal(raw, &co); err != nil {
					continue
				}
				if co.ID == "" {
					continue
				}
				byCompany[co.ID] = &companyRollupRow{
					CompanyID:   co.ID,
					CompanyName: co.Name,
					Code:        co.Code,
				}
			}
			for _, raw := range corpCodes {
				var c struct {
					Code      string `json:"code"`
					CompanyID string `json:"companyId"`
				}
				_ = json.Unmarshal(raw, &c)
				if row, ok := byCompany[c.CompanyID]; ok {
					row.CorporateCodes = append(row.CorporateCodes, c.Code)
				}
			}
			for _, raw := range ratePlans {
				var rp struct {
					ID        string `json:"id"`
					CompanyID string `json:"companyId"`
				}
				_ = json.Unmarshal(raw, &rp)
				if row, ok := byCompany[rp.CompanyID]; ok {
					row.RatePlans = append(row.RatePlans, rp.ID)
				}
			}
			out := make([]companyRollupRow, 0, len(byCompany))
			for _, row := range byCompany {
				out = append(out, *row)
			}
			sort.Slice(out, func(i, j int) bool { return out[i].CompanyName < out[j].CompanyName })
			return printJSONFiltered(cmd.OutOrStdout(), out, flags)
		},
	}
	cmd.Flags().StringVar(&dbPath, "db", "", "Database path")
	return cmd
}
