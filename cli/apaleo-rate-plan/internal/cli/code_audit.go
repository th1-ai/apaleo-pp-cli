// Copyright 2026 piersthackray. Licensed under Apache-2.0. See LICENSE.

package cli

import (
	"encoding/json"
	"sort"
	"strings"

	"github.com/spf13/cobra"
)

type codeAuditRow struct {
	Type       string `json:"type"`
	Code       string `json:"code"`
	Name       string `json:"name,omitempty"`
	Status     string `json:"status,omitempty"`
	ValidFrom  string `json:"validFrom,omitempty"`
	ValidUntil string `json:"validUntil,omitempty"`
}

func newCodeAuditCmd(flags *rootFlags) *cobra.Command {
	var typeFilter string
	var dbPath string
	cmd := &cobra.Command{
		Use:   "code-audit",
		Short: "All promo + corporate codes ranked by validity / expiry",
		Long: `Walks promo codes + corporate codes from the local store and returns
one row per code. Sorted by validUntil ascending so soonest-expiring is
on top. Use --type to filter to one kind.`,
		Example: `  apaleo-rate-plan-pp-cli code-audit --type promo,corporate --json
  apaleo-rate-plan-pp-cli code-audit --type promo --json`,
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
			wanted := map[string]bool{}
			for _, t := range strings.Split(typeFilter, ",") {
				wanted[strings.TrimSpace(t)] = true
			}
			var out []codeAuditRow
			if wanted["promo"] || wanted[""] {
				raws, _ := queryResources(cmd.Context(), db, rtPromoCode)
				for _, raw := range raws {
					var c struct {
						Code       string `json:"code"`
						Name       string `json:"name"`
						Status     string `json:"status"`
						ValidFrom  string `json:"validFrom"`
						ValidUntil string `json:"validUntil"`
					}
					_ = json.Unmarshal(raw, &c)
					if c.Code == "" {
						continue
					}
					out = append(out, codeAuditRow{
						Type:       "promo",
						Code:       c.Code,
						Name:       c.Name,
						Status:     c.Status,
						ValidFrom:  c.ValidFrom,
						ValidUntil: c.ValidUntil,
					})
				}
			}
			if wanted["corporate"] || wanted[""] {
				raws, _ := queryResources(cmd.Context(), db, rtCorporateCode)
				for _, raw := range raws {
					var c struct {
						Code       string `json:"code"`
						Name       string `json:"name"`
						Status     string `json:"status"`
						ValidFrom  string `json:"validFrom"`
						ValidUntil string `json:"validUntil"`
					}
					_ = json.Unmarshal(raw, &c)
					if c.Code == "" {
						continue
					}
					out = append(out, codeAuditRow{
						Type:       "corporate",
						Code:       c.Code,
						Name:       c.Name,
						Status:     c.Status,
						ValidFrom:  c.ValidFrom,
						ValidUntil: c.ValidUntil,
					})
				}
			}
			sort.Slice(out, func(i, j int) bool {
				return out[i].ValidUntil < out[j].ValidUntil
			})
			return printJSONFiltered(cmd.OutOrStdout(), out, flags)
		},
	}
	cmd.Flags().StringVar(&typeFilter, "type", "promo,corporate", "Comma-separated: promo,corporate")
	cmd.Flags().StringVar(&dbPath, "db", "", "Database path")
	return cmd
}
