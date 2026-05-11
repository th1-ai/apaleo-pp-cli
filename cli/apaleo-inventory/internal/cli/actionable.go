// Copyright 2026 piersthackray. Licensed under Apache-2.0. See LICENSE.

package cli

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

type inventoryActionableRow struct {
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	Status  string   `json:"status"`
	Allowed []string `json:"allowed,omitempty"`
}

type inventoryActionDetail struct {
	Action             string   `json:"action"`
	IsAllowed          bool     `json:"isAllowed"`
	ValidationMessages []string `json:"validationMessages,omitempty"`
}

func newActionableCmd(flags *rootFlags) *cobra.Command {
	var resourceType string
	var action string
	var id string
	cmd := &cobra.Command{
		Use:   "actionable",
		Short: "Filter properties or units by which actions[] are currently allowed",
		Long: `Walks resources of the given --type (property or unit) and filters by the
actions[] array. Without --id, returns every row where the named action is
currently allowed. With --id, shows the full actions × validationMessages
matrix for one row.`,
		Example: `  # Which properties can I currently SetLive?
  apaleo-inventory-pp-cli actionable --type property --action SetLive

  # Why is property BER blocked from being archived?
  apaleo-inventory-pp-cli actionable --type property --id BER`,
		Annotations: map[string]string{"mcp:read-only": "true"},
		RunE: func(cmd *cobra.Command, args []string) error {
			if dryRunOK(flags) {
				return nil
			}
			c, err := flags.newClient()
			if err != nil {
				return err
			}
			var basePath string
			switch resourceType {
			case "property", "":
				basePath = "/inventory/v1/properties"
			case "unit":
				basePath = "/inventory/v1/units"
			default:
				return fmt.Errorf("--type must be property or unit, got %q", resourceType)
			}
			if id != "" {
				body, err := c.Get(fmt.Sprintf("%s/%s", basePath, id), nil)
				if err != nil {
					return fmt.Errorf("fetching %s: %w", id, err)
				}
				var r struct {
					Actions []struct {
						Action    string `json:"action"`
						IsAllowed bool   `json:"isAllowed"`
						Reasons   []struct {
							Code    string `json:"code"`
							Message string `json:"message"`
						} `json:"reasons"`
					} `json:"actions"`
				}
				_ = json.Unmarshal(body, &r)
				details := make([]inventoryActionDetail, 0, len(r.Actions))
				for _, a := range r.Actions {
					msgs := make([]string, 0, len(a.Reasons))
					for _, v := range a.Reasons {
						msgs = append(msgs, v.Message)
					}
					details = append(details, inventoryActionDetail{Action: a.Action, IsAllowed: a.IsAllowed, ValidationMessages: msgs})
				}
				return printJSONFiltered(cmd.OutOrStdout(), details, flags)
			}
			var rows []inventoryActionableRow
			page := 1
			for {
				params := map[string]string{
					"pageNumber": fmt.Sprintf("%d", page),
					"pageSize":   "100",
				}
				body, err := c.Get(basePath, params)
				if err != nil {
					return fmt.Errorf("fetching page %d: %w", page, err)
				}
				var resp struct {
					Properties []struct {
						ID      string `json:"id"`
						Name    string `json:"name"`
						Status  string `json:"status"`
						Actions []struct {
							Action    string `json:"action"`
							IsAllowed bool   `json:"isAllowed"`
						} `json:"actions"`
					} `json:"properties"`
					Units []struct {
						ID      string `json:"id"`
						Name    string `json:"name"`
						Status  string `json:"status"`
						Actions []struct {
							Action    string `json:"action"`
							IsAllowed bool   `json:"isAllowed"`
						} `json:"actions"`
					} `json:"units"`
				}
				if err := json.Unmarshal(body, &resp); err != nil {
					return err
				}
				items := resp.Properties
				if resourceType == "unit" {
					items = nil
					for _, u := range resp.Units {
						items = append(items, struct {
							ID      string `json:"id"`
							Name    string `json:"name"`
							Status  string `json:"status"`
							Actions []struct {
								Action    string `json:"action"`
								IsAllowed bool   `json:"isAllowed"`
							} `json:"actions"`
						}(u))
					}
				}
				if len(items) == 0 {
					break
				}
				for _, item := range items {
					match := false
					var allowed []string
					for _, a := range item.Actions {
						if a.IsAllowed {
							allowed = append(allowed, a.Action)
							if strings.EqualFold(a.Action, action) {
								match = true
							}
						}
					}
					if action == "" || match {
						rows = append(rows, inventoryActionableRow{
							ID:      item.ID,
							Name:    item.Name,
							Status:  item.Status,
							Allowed: allowed,
						})
					}
				}
				if len(items) < 100 {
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
	cmd.Flags().StringVar(&resourceType, "type", "property", "Resource type to walk: property or unit")
	cmd.Flags().StringVar(&action, "action", "", "Action name to filter for (SetLive, Archive, Reset, Clone, ...)")
	cmd.Flags().StringVar(&id, "id", "", "Show the full actions matrix for a single resource")
	return cmd
}
