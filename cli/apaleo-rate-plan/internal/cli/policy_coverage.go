// Copyright 2026 piersthackray. Licensed under Apache-2.0. See LICENSE.

package cli

import (
	"encoding/json"
	"sort"

	"github.com/spf13/cobra"
)

type policyCoverageRow struct {
	PolicyType  string   `json:"policyType"`
	PolicyID    string   `json:"policyId"`
	PolicyName  string   `json:"policyName,omitempty"`
	UsedByCount int      `json:"usedByCount"`
	RatePlans   []string `json:"ratePlans,omitempty"`
}

type uncoveredRatePlan struct {
	RatePlanID          string `json:"ratePlanId"`
	RatePlanName        string `json:"ratePlanName,omitempty"`
	MissingCancellation bool   `json:"missingCancellationPolicy"`
	MissingNoShow       bool   `json:"missingNoShowPolicy"`
}

type policyCoverageOutput struct {
	Cancellation []policyCoverageRow `json:"cancellationPolicies"`
	NoShow       []policyCoverageRow `json:"noShowPolicies"`
	Uncovered    []uncoveredRatePlan `json:"uncoveredRatePlans"`
}

func newPolicyCoverageCmd(flags *rootFlags) *cobra.Command {
	var dbPath string
	cmd := &cobra.Command{
		Use:   "policy-coverage",
		Short: "Map cancellation/no-show policies to their consuming rate plans + flag uncovered plans",
		Long: `Walks synced policies + rate plans. For each policy, lists the rate plans
using it. Surfaces orphaned policies (usedByCount=0) and rate plans missing
either kind of policy.`,
		Example: `  apaleo-rate-plan-pp-cli policy-coverage --json
  apaleo-rate-plan-pp-cli policy-coverage --select cancellationPolicies --json`,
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
			cancelRaws, _ := queryResources(cmd.Context(), db, rtCancellationPolicy)
			noShowRaws, _ := queryResources(cmd.Context(), db, rtNoShowPolicy)
			rateRaws, _ := queryResources(cmd.Context(), db, rtRatePlan)
			policyName := func(raws []json.RawMessage) map[string]string {
				out := map[string]string{}
				for _, raw := range raws {
					var p struct {
						ID   string `json:"id"`
						Name string `json:"name"`
					}
					_ = json.Unmarshal(raw, &p)
					if p.ID != "" {
						out[p.ID] = p.Name
					}
				}
				return out
			}
			cancelNames := policyName(cancelRaws)
			noShowNames := policyName(noShowRaws)
			cancelUsers := map[string][]string{}
			noShowUsers := map[string][]string{}
			var uncovered []uncoveredRatePlan
			for _, raw := range rateRaws {
				var rp struct {
					ID                 string `json:"id"`
					Name               string `json:"name"`
					CancellationPolicy struct {
						ID string `json:"id"`
					} `json:"cancellationPolicy"`
					NoShowPolicy struct {
						ID string `json:"id"`
					} `json:"noShowPolicy"`
				}
				if err := json.Unmarshal(raw, &rp); err != nil {
					continue
				}
				if rp.ID == "" {
					continue
				}
				missingCancel := rp.CancellationPolicy.ID == ""
				missingNoShow := rp.NoShowPolicy.ID == ""
				if missingCancel || missingNoShow {
					uncovered = append(uncovered, uncoveredRatePlan{
						RatePlanID:          rp.ID,
						RatePlanName:        rp.Name,
						MissingCancellation: missingCancel,
						MissingNoShow:       missingNoShow,
					})
				}
				if !missingCancel {
					cancelUsers[rp.CancellationPolicy.ID] = append(cancelUsers[rp.CancellationPolicy.ID], rp.ID)
				}
				if !missingNoShow {
					noShowUsers[rp.NoShowPolicy.ID] = append(noShowUsers[rp.NoShowPolicy.ID], rp.ID)
				}
			}
			rollUp := func(names map[string]string, users map[string][]string, label string) []policyCoverageRow {
				out := make([]policyCoverageRow, 0, len(names))
				for id, name := range names {
					ups := users[id]
					out = append(out, policyCoverageRow{
						PolicyType:  label,
						PolicyID:    id,
						PolicyName:  name,
						UsedByCount: len(ups),
						RatePlans:   ups,
					})
				}
				sort.Slice(out, func(i, j int) bool { return out[i].UsedByCount < out[j].UsedByCount })
				return out
			}
			return printJSONFiltered(cmd.OutOrStdout(), policyCoverageOutput{
				Cancellation: rollUp(cancelNames, cancelUsers, "cancellation"),
				NoShow:       rollUp(noShowNames, noShowUsers, "noShow"),
				Uncovered:    uncovered,
			}, flags)
		},
	}
	cmd.Flags().StringVar(&dbPath, "db", "", "Database path")
	return cmd
}
