// Copyright 2026 piersthackray. Licensed under Apache-2.0. See LICENSE.

package cli

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

type rpActionableRow struct {
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	Status  string   `json:"status"`
	Allowed []string `json:"allowed,omitempty"`
}

type rpActionDetail struct {
	Action             string   `json:"action"`
	IsAllowed          bool     `json:"isAllowed"`
	ValidationMessages []string `json:"validationMessages,omitempty"`
}

func newActionableCmd(flags *rootFlags) *cobra.Command {
	var action string
	var id string
	cmd := &cobra.Command{
		Use:   "actionable",
		Short: "Filter rate plans by which actions[] are currently allowed (typically Archive)",
		Long: `Walks paginated rate plans, returns one row per plan where the named
action is currently allowed. With --id, returns the full actions ×
validationMessages matrix for one plan.`,
		Example: `  apaleo-rate-plan-pp-cli actionable --action Archive
  apaleo-rate-plan-pp-cli actionable --id RP-12345`,
		Annotations: map[string]string{"mcp:read-only": "true"},
		RunE: func(cmd *cobra.Command, args []string) error {
			if dryRunOK(flags) {
				return nil
			}
			c, err := flags.newClient()
			if err != nil {
				return err
			}
			if id != "" {
				body, err := c.Get(fmt.Sprintf("/rateplan/v1/rate-plans/%s", id), nil)
				if err != nil {
					return fmt.Errorf("fetching rate plan %s: %w", id, err)
				}
				var r struct {
					Actions []struct {
						Action    string `json:"action"`
						IsAllowed bool   `json:"isAllowed"`
						Reasons   []struct {
							Message string `json:"message"`
						} `json:"reasons"`
					} `json:"actions"`
				}
				_ = json.Unmarshal(body, &r)
				details := make([]rpActionDetail, 0, len(r.Actions))
				for _, a := range r.Actions {
					msgs := make([]string, 0, len(a.Reasons))
					for _, v := range a.Reasons {
						msgs = append(msgs, v.Message)
					}
					details = append(details, rpActionDetail{Action: a.Action, IsAllowed: a.IsAllowed, ValidationMessages: msgs})
				}
				return printJSONFiltered(cmd.OutOrStdout(), details, flags)
			}
			var rows []rpActionableRow
			page := 1
			for {
				body, err := c.Get("/rateplan/v1/rate-plans", map[string]string{
					"pageNumber": fmt.Sprintf("%d", page),
					"pageSize":   "100",
				})
				if err != nil {
					return fmt.Errorf("fetching page %d: %w", page, err)
				}
				var resp struct {
					RatePlans []struct {
						ID      string `json:"id"`
						Name    string `json:"name"`
						Status  string `json:"status"`
						Actions []struct {
							Action    string `json:"action"`
							IsAllowed bool   `json:"isAllowed"`
						} `json:"actions"`
					} `json:"ratePlans"`
				}
				if err := json.Unmarshal(body, &resp); err != nil {
					return err
				}
				if len(resp.RatePlans) == 0 {
					break
				}
				for _, rp := range resp.RatePlans {
					match := false
					var allowed []string
					for _, a := range rp.Actions {
						if a.IsAllowed {
							allowed = append(allowed, a.Action)
							if strings.EqualFold(a.Action, action) {
								match = true
							}
						}
					}
					if action == "" || match {
						rows = append(rows, rpActionableRow{ID: rp.ID, Name: rp.Name, Status: rp.Status, Allowed: allowed})
					}
				}
				if len(resp.RatePlans) < 100 {
					break
				}
				page++
				if page > 50 {
					break
				}
			}
			return printJSONFiltered(cmd.OutOrStdout(), rows, flags)
		},
	}
	cmd.Flags().StringVar(&action, "action", "", "Action name (Archive, ...)")
	cmd.Flags().StringVar(&id, "id", "", "Show full actions matrix for one rate plan")
	return cmd
}
