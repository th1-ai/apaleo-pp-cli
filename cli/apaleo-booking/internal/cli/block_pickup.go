// Copyright 2026 piersthackray. Licensed under Apache-2.0. See LICENSE.

package cli

import (
	"encoding/json"
	"sort"
	"time"

	"github.com/spf13/cobra"
)

type blockPickupRow struct {
	BlockID         string  `json:"blockId"`
	BlockName       string  `json:"blockName,omitempty"`
	WashingDate     string  `json:"washingDate,omitempty"`
	RoomNightsHeld  int     `json:"roomNightsHeld"`
	ReservationsLinked int  `json:"reservationsLinked"`
	PickupPercent   float64 `json:"pickupPercent"`
}

func newBlockPickupCmd(flags *rootFlags) *cobra.Command {
	var washingWithin string
	var minPickup float64
	var dbPath string
	cmd := &cobra.Command{
		Use:   "block-pickup",
		Short: "Block pickup rate ranked low-to-high, washing soon at the top",
		Long: `Joins blocks + reservations from the local store. Pickup% = linked
reservations / room-nights held. Filtered to blocks whose washing date is
within the given window (default 14 days). Klara's Friday list.`,
		Example: `  apaleo-booking-pp-cli block-pickup --washing-within 14d
  apaleo-booking-pp-cli block-pickup --washing-within 7d --json`,
		Annotations: map[string]string{"mcp:read-only": "true"},
		RunE: func(cmd *cobra.Command, args []string) error {
			if dryRunOK(flags) {
				return nil
			}
			d, err := parseDuration(washingWithin)
			if err != nil {
				return err
			}
			deadline := time.Now().UTC().Add(d)
			db, err := openLocalStore(cmd.Context(), dbPath)
			if err != nil {
				return err
			}
			defer db.Close()
			blocks, err := queryResources(cmd.Context(), db, rtBlock)
			if err != nil {
				return err
			}
			byID := map[string]*blockPickupRow{}
			for _, raw := range blocks {
				var b struct {
					ID          string `json:"id"`
					Name        string `json:"name"`
					WashingDate string `json:"washingDate"`
					RoomCount   int    `json:"roomCount"`
					TimeSlices  []any  `json:"timeSlices"`
				}
				if err := json.Unmarshal(raw, &b); err != nil {
					continue
				}
				if b.ID == "" {
					continue
				}
				wash := parseTime(b.WashingDate)
				if !wash.IsZero() && wash.After(deadline) {
					continue
				}
				held := b.RoomCount * max1(len(b.TimeSlices))
				byID[b.ID] = &blockPickupRow{
					BlockID:        b.ID,
					BlockName:      b.Name,
					WashingDate:    formatDate(wash),
					RoomNightsHeld: held,
				}
			}
			reservations, err := queryResources(cmd.Context(), db, rtReservation)
			if err == nil {
				for _, raw := range reservations {
					var r struct {
						BlockID string `json:"blockId"`
						Status  string `json:"status"`
					}
					_ = json.Unmarshal(raw, &r)
					if r.BlockID == "" || r.Status == "Canceled" {
						continue
					}
					if row, ok := byID[r.BlockID]; ok {
						row.ReservationsLinked++
					}
				}
			}
			out := make([]blockPickupRow, 0, len(byID))
			for _, row := range byID {
				if row.RoomNightsHeld > 0 {
					row.PickupPercent = float64(row.ReservationsLinked) / float64(row.RoomNightsHeld) * 100.0
				}
				if row.PickupPercent < minPickup {
					out = append(out, *row)
				}
			}
			sort.Slice(out, func(i, j int) bool { return out[i].PickupPercent < out[j].PickupPercent })
			return printJSONFiltered(cmd.OutOrStdout(), out, flags)
		},
	}
	cmd.Flags().StringVar(&washingWithin, "washing-within", "14d", "Look at blocks washing inside this window")
	cmd.Flags().Float64Var(&minPickup, "min-pickup", 100, "Surface blocks below this pickup % (default 100 = all)")
	cmd.Flags().StringVar(&dbPath, "db", "", "Database path")
	return cmd
}

func max1(n int) int {
	if n < 1 {
		return 1
	}
	return n
}
