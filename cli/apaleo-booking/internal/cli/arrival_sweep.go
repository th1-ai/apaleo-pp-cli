// Copyright 2026 piersthackray. Licensed under Apache-2.0. See LICENSE.

package cli

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

type arrivalSweepRow struct {
	ID                 string   `json:"id"`
	PropertyID         string   `json:"propertyId,omitempty"`
	Arrival            string   `json:"arrival"`
	Status             string   `json:"status"`
	PrimaryGuest       string   `json:"primaryGuest,omitempty"`
	Balance            float64  `json:"balance"`
	Currency           string   `json:"currency,omitempty"`
	UnitAssigned       bool     `json:"unitAssigned"`
	HasPaymentAccount  bool     `json:"hasPaymentAccount"`
	IsPreCheckedIn     bool     `json:"isPreCheckedIn"`
	Severity           string   `json:"severity"`
	Flags              []string `json:"flags"`
}

func newArrivalSweepCmd(flags *rootFlags) *cobra.Command {
	var propertyIDs string
	var days int
	cmd := &cobra.Command{
		Use:   "arrival-sweep",
		Short: "Pre-arrival risk sweep: balance owed, unassigned unit, missing payment, not pre-checked-in",
		Long: `Walks reservations arriving today through today+N days across one or more
properties (auto-paginated) and locally flags every row that needs attention:
balance > 0, unit not assigned, no active payment account, not pre-checked-in.
Severity is the count of flags raised. Designed for the daily front-office sweep.`,
		Example: `  # Today + tomorrow across two properties
  apaleo-booking-pp-cli arrival-sweep --property-ids BER,MUC --days 2

  # Today only, JSON for an agent
  apaleo-booking-pp-cli arrival-sweep --days 1 --json`,
		Annotations: map[string]string{"mcp:read-only": "true"},
		RunE: func(cmd *cobra.Command, args []string) error {
			if dryRunOK(flags) {
				return nil
			}
			c, err := flags.newClient()
			if err != nil {
				return err
			}
			today := time.Now().UTC().Truncate(24 * time.Hour)
			end := today.Add(time.Duration(days) * 24 * time.Hour)
			params := map[string]string{
				"from":         today.Format(time.RFC3339),
				"to":           end.Format(time.RFC3339),
				"dateFilter":   "Arrival",
				"pageSize":     "100",
			}
			if propertyIDs != "" {
				params["propertyIds"] = propertyIDs
			}
			var rows []arrivalSweepRow
			page := 1
			for {
				params["pageNumber"] = fmt.Sprintf("%d", page)
				body, err := c.Get("/booking/v1/reservations", params)
				if err != nil {
					return fmt.Errorf("fetching reservations page %d: %w", page, err)
				}
				var resp struct {
					Reservations []struct {
						ID            string `json:"id"`
						Status        string `json:"status"`
						Arrival       string `json:"arrival"`
						Property      struct {
							ID string `json:"id"`
						} `json:"property"`
						PrimaryGuest  struct {
							FirstName string `json:"firstName"`
							LastName  string `json:"lastName"`
						} `json:"primaryGuest"`
						Balance        balance  `json:"balance"`
						AssignedUnits  []any    `json:"assignedUnits"`
						IsPreCheckedIn bool     `json:"isPreCheckedIn"`
						HasActivePaymentAccount bool `json:"hasActivePaymentAccount"`
					} `json:"reservations"`
					Count int `json:"count"`
				}
				if err := json.Unmarshal(body, &resp); err != nil {
					return fmt.Errorf("decoding page %d: %w", page, err)
				}
				if len(resp.Reservations) == 0 {
					break
				}
				for _, r := range resp.Reservations {
					row := arrivalSweepRow{
						ID:                r.ID,
						PropertyID:        r.Property.ID,
						Arrival:           r.Arrival,
						Status:            r.Status,
						PrimaryGuest:      strings.TrimSpace(r.PrimaryGuest.FirstName + " " + r.PrimaryGuest.LastName),
						Balance:           r.Balance.Amount,
						Currency:          r.Balance.Currency,
						UnitAssigned:      len(r.AssignedUnits) > 0,
						HasPaymentAccount: r.HasActivePaymentAccount,
						IsPreCheckedIn:    r.IsPreCheckedIn,
					}
					if row.Balance > 0 {
						row.Flags = append(row.Flags, "balance>0")
					}
					if !row.UnitAssigned {
						row.Flags = append(row.Flags, "unassigned-unit")
					}
					if !row.HasPaymentAccount {
						row.Flags = append(row.Flags, "no-payment-account")
					}
					if !row.IsPreCheckedIn {
						row.Flags = append(row.Flags, "not-pre-checked-in")
					}
					switch len(row.Flags) {
					case 0:
						row.Severity = "ok"
					case 1:
						row.Severity = "low"
					case 2:
						row.Severity = "medium"
					default:
						row.Severity = "high"
					}
					rows = append(rows, row)
				}
				if len(resp.Reservations) < 100 {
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
	cmd.Flags().StringVar(&propertyIDs, "property-ids", "", "Comma-separated property IDs (omit to sweep all)")
	cmd.Flags().IntVar(&days, "days", 1, "Days ahead from today (1 = today only)")
	return cmd
}
