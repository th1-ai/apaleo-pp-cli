// Copyright 2026 piersthackray. Licensed under Apache-2.0. See LICENSE.

package cli

import (
	"encoding/json"
	"sort"
	"time"

	"github.com/spf13/cobra"
)

type actionAuditRow struct {
	PropertyID string `json:"propertyId"`
	Name       string `json:"name"`
	Status     string `json:"status"`
	ArchivedAt string `json:"archivedAt,omitempty"`
	CreatedAt  string `json:"createdAt,omitempty"`
	Brand      string `json:"brand,omitempty"`
}

func newActionAuditCmd(flags *rootFlags) *cobra.Command {
	var since string
	var status string
	var dbPath string
	cmd := &cobra.Command{
		Use:   "action-audit",
		Short: "Surface archived/inactive properties; compliance audit trail",
		Long: `Walks properties in the local store, filters by status (default Archived),
and surfaces their metadata. Use --since to limit to those modified recently.`,
		Example: `  apaleo-inventory-pp-cli action-audit --since 90d
  apaleo-inventory-pp-cli action-audit --status TemplateForTrial --json`,
		Annotations: map[string]string{"mcp:read-only": "true"},
		RunE: func(cmd *cobra.Command, args []string) error {
			if dryRunOK(flags) {
				return nil
			}
			cutoff := time.Time{}
			if since != "" {
				d, err := parseDuration(since)
				if err == nil {
					cutoff = time.Now().UTC().Add(-d)
				}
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
			out := []actionAuditRow{}
			for _, raw := range props {
				var p struct {
					ID          string `json:"id"`
					Name        string `json:"name"`
					Status      string `json:"status"`
					BrandName   string `json:"brandName"`
					CompanyName string `json:"companyName"`
					Created     string `json:"created"`
					Modified    string `json:"modified"`
				}
				if err := json.Unmarshal(raw, &p); err != nil {
					continue
				}
				if status != "" && p.Status != status {
					continue
				}
				if status == "" && p.Status != "Archived" {
					continue
				}
				if !cutoff.IsZero() {
					mt := parseTime(p.Modified)
					if mt.IsZero() || mt.Before(cutoff) {
						continue
					}
				}
				brand := p.BrandName
				if brand == "" {
					brand = p.CompanyName
				}
				out = append(out, actionAuditRow{
					PropertyID: p.ID,
					Name:       p.Name,
					Status:     p.Status,
					ArchivedAt: p.Modified,
					CreatedAt:  p.Created,
					Brand:      brand,
				})
			}
			sort.Slice(out, func(i, j int) bool { return out[i].ArchivedAt > out[j].ArchivedAt })
			return printJSONFiltered(cmd.OutOrStdout(), out, flags)
		},
	}
	cmd.Flags().StringVar(&since, "since", "", "Limit to properties modified within this window (e.g. 90d, 1w)")
	cmd.Flags().StringVar(&status, "status", "", "Filter status (default: Archived)")
	cmd.Flags().StringVar(&dbPath, "db", "", "Database path")
	return cmd
}
