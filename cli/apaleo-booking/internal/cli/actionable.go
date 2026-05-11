// Copyright 2026 piersthackray. Licensed under Apache-2.0. See LICENSE.

package cli

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

type actionableRow struct {
	ID         string   `json:"id"`
	Status     string   `json:"status"`
	PropertyID string   `json:"propertyId,omitempty"`
	Arrival    string   `json:"arrival,omitempty"`
	Allowed    []string `json:"allowed,omitempty"`
}

type actionDetail struct {
	Action             string   `json:"action"`
	IsAllowed          bool     `json:"isAllowed"`
	ValidationMessages []string `json:"validationMessages,omitempty"`
}

func newActionableCmd(flags *rootFlags) *cobra.Command {
	var action string
	var id string
	var propertyIDs string
	var pageSize int
	cmd := &cobra.Command{
		Use:   "actionable",
		Short: "Filter reservations by what action is currently allowed (uses the actions[] array)",
		Long: `Walks reservations (auto-paginated) and filters by the per-row actions[]
array. Without --id, returns every reservation where the named action is
currently allowed. With --id, shows the full actions × validationMessages
matrix for one reservation so you can see exactly what is blocking the rest.`,
		Example: `  # Which reservations can I CheckIn right now?
  apaleo-booking-pp-cli actionable --action CheckIn

  # Why is reservation RES-12345 blocked from being amended?
  apaleo-booking-pp-cli actionable --id RES-12345`,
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
				body, err := c.Get(fmt.Sprintf("/booking/v1/reservations/%s", id), map[string]string{"expand": "actions"})
				if err != nil {
					return fmt.Errorf("fetching reservation %s: %w", id, err)
				}
				var r struct {
					Actions []struct {
						Action             string `json:"action"`
						IsAllowed          bool   `json:"isAllowed"`
						ValidationMessages []struct {
							Message string `json:"message"`
						} `json:"validationMessages"`
					} `json:"actions"`
				}
				_ = json.Unmarshal(body, &r)
				details := make([]actionDetail, 0, len(r.Actions))
				for _, a := range r.Actions {
					msgs := make([]string, 0, len(a.ValidationMessages))
					for _, v := range a.ValidationMessages {
						msgs = append(msgs, v.Message)
					}
					details = append(details, actionDetail{Action: a.Action, IsAllowed: a.IsAllowed, ValidationMessages: msgs})
				}
				return printJSONFiltered(cmd.OutOrStdout(), details, flags)
			}
			var rows []actionableRow
			page := 1
			for {
				params := map[string]string{
					"pageNumber": fmt.Sprintf("%d", page),
					"pageSize":   fmt.Sprintf("%d", pageSize),
					"expand":     "actions",
				}
				if propertyIDs != "" {
					params["propertyIds"] = propertyIDs
				}
				body, err := c.Get("/booking/v1/reservations", params)
				if err != nil {
					return fmt.Errorf("fetching page %d: %w", page, err)
				}
				var resp struct {
					Reservations []struct {
						ID       string `json:"id"`
						Status   string `json:"status"`
						Arrival  string `json:"arrival"`
						Property struct {
							ID string `json:"id"`
						} `json:"property"`
						Actions []struct {
							Action    string `json:"action"`
							IsAllowed bool   `json:"isAllowed"`
						} `json:"actions"`
					} `json:"reservations"`
				}
				if err := json.Unmarshal(body, &resp); err != nil {
					return err
				}
				if len(resp.Reservations) == 0 {
					break
				}
				for _, r := range resp.Reservations {
					match := false
					var allowed []string
					for _, a := range r.Actions {
						if a.IsAllowed {
							allowed = append(allowed, a.Action)
							if strings.EqualFold(a.Action, action) {
								match = true
							}
						}
					}
					if action == "" || match {
						rows = append(rows, actionableRow{
							ID:         r.ID,
							Status:     r.Status,
							PropertyID: r.Property.ID,
							Arrival:    r.Arrival,
							Allowed:    allowed,
						})
					}
				}
				if len(resp.Reservations) < pageSize {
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
	cmd.Flags().StringVar(&action, "action", "", "Action name to filter for (CheckIn, CheckOut, Cancel, NoShow, Amend, ...)")
	cmd.Flags().StringVar(&id, "id", "", "Show the full actions matrix for a single reservation")
	cmd.Flags().StringVar(&propertyIDs, "property-ids", "", "Comma-separated property IDs (omit for all)")
	cmd.Flags().IntVar(&pageSize, "page-size", 100, "API page size (max 500)")
	return cmd
}
