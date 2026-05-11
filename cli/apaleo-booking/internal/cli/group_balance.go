// Copyright 2026 piersthackray. Licensed under Apache-2.0. See LICENSE.

package cli

import (
	"encoding/json"
	"sort"

	"github.com/spf13/cobra"
)

type groupBalanceRow struct {
	GroupID         string  `json:"groupId"`
	GroupName       string  `json:"groupName,omitempty"`
	Reservations    int     `json:"reservations"`
	Balance         float64 `json:"balance"`
	Currency        string  `json:"currency,omitempty"`
	CheckedOutDebt  float64 `json:"checkedOutDebt"`
}

func newGroupBalanceCmd(flags *rootFlags) *cobra.Command {
	var debtOnly bool
	var dbPath string
	cmd := &cobra.Command{
		Use:   "group-balance",
		Short: "Outstanding balance by group, ranked descending",
		Long: `Walks reservations in the local store, groups by groupId, sums balance.
checkedOutDebt is the subset of balance owed by reservations already
checked-out — the urgent slice for group sales / revenue.`,
		Example: `  apaleo-booking-pp-cli group-balance --debt-only
  apaleo-booking-pp-cli group-balance --json`,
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
			raws, err := queryResources(cmd.Context(), db, rtReservation)
			if err != nil {
				return err
			}
			groupNames := map[string]string{}
			groups, err := queryResources(cmd.Context(), db, rtGroup)
			if err == nil {
				for _, raw := range groups {
					var g struct {
						ID   string `json:"id"`
						Name string `json:"name"`
					}
					_ = json.Unmarshal(raw, &g)
					if g.ID != "" {
						groupNames[g.ID] = g.Name
					}
				}
			}
			agg := map[string]*groupBalanceRow{}
			for _, raw := range raws {
				var r struct {
					GroupID  string  `json:"groupId"`
					Status   string  `json:"status"`
					Balance  balance `json:"balance"`
				}
				if err := json.Unmarshal(raw, &r); err != nil {
					continue
				}
				if r.GroupID == "" {
					continue
				}
				row := agg[r.GroupID]
				if row == nil {
					row = &groupBalanceRow{
						GroupID:   r.GroupID,
						GroupName: groupNames[r.GroupID],
						Currency:  r.Balance.Currency,
					}
					agg[r.GroupID] = row
				}
				row.Reservations++
				row.Balance += r.Balance.Amount
				if r.Status == "CheckedOut" {
					row.CheckedOutDebt += r.Balance.Amount
				}
			}
			out := make([]groupBalanceRow, 0, len(agg))
			for _, r := range agg {
				if debtOnly && r.Balance <= 0 {
					continue
				}
				out = append(out, *r)
			}
			sort.Slice(out, func(i, j int) bool { return out[i].Balance > out[j].Balance })
			return printJSONFiltered(cmd.OutOrStdout(), out, flags)
		},
	}
	cmd.Flags().BoolVar(&debtOnly, "debt-only", false, "Only show groups with positive balance")
	cmd.Flags().StringVar(&dbPath, "db", "", "Database path")
	return cmd
}
