// Copyright 2026 piersthackray. Licensed under Apache-2.0. See LICENSE.

package cli

import (
	"encoding/json"
	"sort"

	"github.com/spf13/cobra"
)

type serviceCoverageRow struct {
	ServiceID   string   `json:"serviceId"`
	ServiceName string   `json:"serviceName,omitempty"`
	UsedByCount int      `json:"usedByCount"`
	RatePlans   []string `json:"ratePlans,omitempty"`
}

func newServiceCoverageCmd(flags *rootFlags) *cobra.Command {
	var dbPath string
	cmd := &cobra.Command{
		Use:   "service-coverage",
		Short: "Which services are referenced from which rate plans",
		Long: `Joins synced services + rate plans. Returns one row per service with
the list of rate plans referencing it. Surfaces services not linked to
any plan (candidates for cleanup) and rate plans missing expected services.`,
		Example: `  apaleo-rate-plan-pp-cli service-coverage --json
  apaleo-rate-plan-pp-cli service-coverage --select serviceName,usedByCount,ratePlans`,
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
			services, _ := queryServices(cmd.Context(), db)
			ratePlans, _ := queryResources(cmd.Context(), db, rtRatePlan)
			byID := map[string]*serviceCoverageRow{}
			for _, raw := range services {
				var s struct {
					ID   string `json:"id"`
					Name string `json:"name"`
				}
				_ = json.Unmarshal(raw, &s)
				if s.ID == "" {
					continue
				}
				byID[s.ID] = &serviceCoverageRow{ServiceID: s.ID, ServiceName: s.Name}
			}
			for _, raw := range ratePlans {
				var rp struct {
					ID       string `json:"id"`
					Services []struct {
						ServiceID string `json:"serviceId"`
					} `json:"services"`
				}
				if err := json.Unmarshal(raw, &rp); err != nil {
					continue
				}
				for _, s := range rp.Services {
					if row, ok := byID[s.ServiceID]; ok {
						row.RatePlans = append(row.RatePlans, rp.ID)
					}
				}
			}
			out := make([]serviceCoverageRow, 0, len(byID))
			for _, row := range byID {
				row.UsedByCount = len(row.RatePlans)
				out = append(out, *row)
			}
			sort.Slice(out, func(i, j int) bool { return out[i].UsedByCount < out[j].UsedByCount })
			return printJSONFiltered(cmd.OutOrStdout(), out, flags)
		},
	}
	cmd.Flags().StringVar(&dbPath, "db", "", "Database path")
	return cmd
}
