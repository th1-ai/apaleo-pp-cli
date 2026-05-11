// Copyright 2026 piersthackray. Licensed under Apache-2.0. See LICENSE.

package cli

import (
	"context"
	"time"

	"apaleo-booking-pp-cli/internal/store"
)

// snapshotKey groups rows by chosen dimensions.
type snapshotAgg struct {
	Dim     map[string]string
	Count   int
	Revenue float64
}

// aggSnapshot reads one reservation_snapshots vintage and groups it.
func aggSnapshot(ctx context.Context, db *store.Store, takenAt time.Time, dims []string) (map[string]*snapshotAgg, error) {
	rows, err := db.DB().QueryContext(ctx, `
		SELECT status, source, channel, rate_plan, market_segment, property_id, balance
		FROM reservation_snapshots
		WHERE taken_at = ?`, takenAt)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]*snapshotAgg{}
	for rows.Next() {
		var status, source, channel, ratePlan, marketSegment, propertyID string
		var balance float64
		if err := rows.Scan(&status, &source, &channel, &ratePlan, &marketSegment, &propertyID, &balance); err != nil {
			return nil, err
		}
		if status == "Canceled" || status == "NoShow" {
			continue
		}
		k := map[string]string{}
		for _, d := range dims {
			switch d {
			case "source":
				k["source"] = source
			case "channel":
				k["channel"] = channel
			case "ratePlan":
				k["ratePlan"] = ratePlan
			case "marketSegment":
				k["marketSegment"] = marketSegment
			case "property":
				k["property"] = propertyID
			}
		}
		key := canonKey(k)
		row := out[key]
		if row == nil {
			row = &snapshotAgg{Dim: k}
			out[key] = row
		}
		row.Count++
		row.Revenue += balance
	}
	return out, rows.Err()
}

// mergeSnapshotAgg builds driftRow entries from two aggregations.
func mergeSnapshotAgg(then, now map[string]*snapshotAgg) []driftRow {
	keys := map[string]bool{}
	for k := range then {
		keys[k] = true
	}
	for k := range now {
		keys[k] = true
	}
	out := make([]driftRow, 0, len(keys))
	for k := range keys {
		row := driftRow{}
		if v, ok := then[k]; ok {
			row.Dimension = v.Dim
			row.CountThen = v.Count
			row.RevenueThen = v.Revenue
		}
		if v, ok := now[k]; ok {
			row.Dimension = v.Dim
			row.CountNow = v.Count
			row.RevenueNow = v.Revenue
		}
		row.CountDelta = row.CountNow - row.CountThen
		row.RevenueDelta = row.RevenueNow - row.RevenueThen
		out = append(out, row)
	}
	return out
}
