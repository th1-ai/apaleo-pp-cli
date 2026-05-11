// Copyright 2026 piersthackray. Licensed under Apache-2.0. See LICENSE.

package cli

import (
	"context"
	"time"

	"apaleo-booking-pp-cli/internal/store"
)

type paceBucket struct {
	Count   int
	Revenue float64
}

// snapshotByArrival groups one snapshot vintage by arrival date.
func snapshotByArrival(ctx context.Context, db *store.Store, takenAt time.Time, property string, from, to time.Time) (map[string]*paceBucket, error) {
	q := `SELECT arrival, balance, property_id, status FROM reservation_snapshots WHERE taken_at = ?`
	args := []any{takenAt}
	if property != "" {
		q += ` AND property_id = ?`
		args = append(args, property)
	}
	rows, err := db.DB().QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]*paceBucket{}
	for rows.Next() {
		var arrival, propertyID, status string
		var bal float64
		if err := rows.Scan(&arrival, &bal, &propertyID, &status); err != nil {
			return nil, err
		}
		if status == "Canceled" || status == "NoShow" {
			continue
		}
		at := parseTime(arrival)
		if at.IsZero() || at.Before(from) || at.After(to) {
			continue
		}
		key := formatDate(at)
		b := out[key]
		if b == nil {
			b = &paceBucket{}
			out[key] = b
		}
		b.Count++
		b.Revenue += bal
	}
	return out, rows.Err()
}
