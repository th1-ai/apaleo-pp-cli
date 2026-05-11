// Copyright 2026 piersthackray. Licensed under Apache-2.0. See LICENSE.

package cli

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"apaleo-booking-pp-cli/internal/store"
)

// reservation-shaped resource type stored in the resources table
const (
	rtReservation    = "booking-v1-reservations"
	rtBooking        = "booking-v1-bookings"
	rtBlock          = "booking-v1-blocks"
	rtGroup          = "booking-v1-groups"
	rtAuthorization  = "booking-v1-authorizations"
	rtPaymentAccount = "booking-v1-payment-accounts"
	rtSource         = "booking-v1-types-sources"
)

// openLocalStore opens the local SQLite DB used by sync. Caller closes.
func openLocalStore(ctx context.Context, dbPath string) (*store.Store, error) {
	if dbPath == "" {
		dbPath = defaultDBPath("apaleo-booking-pp-cli")
	}
	return store.OpenWithContext(ctx, dbPath)
}

// queryResources returns the raw JSON for every row matching resource_type.
// The data column is a JSON object — callers can json.Unmarshal as needed.
func queryResources(ctx context.Context, db *store.Store, resourceType string) ([]json.RawMessage, error) {
	rows, err := db.DB().QueryContext(ctx, `SELECT data FROM resources WHERE resource_type = ?`, resourceType)
	if err != nil {
		return nil, fmt.Errorf("query %s: %w", resourceType, err)
	}
	defer rows.Close()
	var out []json.RawMessage
	for rows.Next() {
		var b []byte
		if err := rows.Scan(&b); err != nil {
			return nil, err
		}
		out = append(out, json.RawMessage(append([]byte(nil), b...)))
	}
	return out, rows.Err()
}

// ensureSnapshotTable creates the reservation_snapshots table if not present.
// Snapshot rows are keyed by (taken_at, reservation_id) so multiple snapshots
// over time enable drift / pace / bottleneck features.
func ensureSnapshotTable(ctx context.Context, db *store.Store) error {
	_, err := db.DB().ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS reservation_snapshots (
			taken_at DATETIME NOT NULL,
			reservation_id TEXT NOT NULL,
			status TEXT,
			arrival DATETIME,
			departure DATETIME,
			balance REAL,
			source TEXT,
			channel TEXT,
			rate_plan TEXT,
			market_segment TEXT,
			property_id TEXT,
			data JSON NOT NULL,
			PRIMARY KEY (taken_at, reservation_id)
		)`)
	if err != nil {
		return err
	}
	_, err = db.DB().ExecContext(ctx, `CREATE INDEX IF NOT EXISTS idx_snap_arrival ON reservation_snapshots(arrival)`)
	if err != nil {
		return err
	}
	_, err = db.DB().ExecContext(ctx, `CREATE INDEX IF NOT EXISTS idx_snap_taken ON reservation_snapshots(taken_at)`)
	return err
}

// takeSnapshot reads current reservations from the resources table and writes
// a snapshot row per reservation, stamped with the given taken_at.
func takeSnapshot(ctx context.Context, db *store.Store, takenAt time.Time) (int, error) {
	if err := ensureSnapshotTable(ctx, db); err != nil {
		return 0, err
	}
	reservations, err := queryResources(ctx, db, rtReservation)
	if err != nil {
		return 0, err
	}
	tx, err := db.DB().BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	stmt, err := tx.PrepareContext(ctx, `
		INSERT OR REPLACE INTO reservation_snapshots
			(taken_at, reservation_id, status, arrival, departure, balance, source, channel, rate_plan, market_segment, property_id, data)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		return 0, err
	}
	defer stmt.Close()
	n := 0
	for _, raw := range reservations {
		var r struct {
			ID            string  `json:"id"`
			Status        string  `json:"status"`
			Arrival       string  `json:"arrival"`
			Departure     string  `json:"departure"`
			Balance       balance `json:"balance"`
			Source        string  `json:"source"`
			ChannelCode   string  `json:"channelCode"`
			RatePlanID    string  `json:"ratePlanId"`
			MarketSegment string  `json:"marketSegment"`
			Property      struct {
				ID string `json:"id"`
			} `json:"property"`
		}
		_ = json.Unmarshal(raw, &r)
		if r.ID == "" {
			continue
		}
		if _, err := stmt.ExecContext(ctx, takenAt, r.ID, r.Status, r.Arrival, r.Departure, r.Balance.Amount, r.Source, r.ChannelCode, r.RatePlanID, r.MarketSegment, r.Property.ID, raw); err != nil {
			return n, err
		}
		n++
	}
	if err := tx.Commit(); err != nil {
		return n, err
	}
	return n, nil
}

// balance unwraps an apaleo MonetaryValue { amount, currency }.
type balance struct {
	Amount   float64 `json:"amount"`
	Currency string  `json:"currency"`
}

// parseDuration accepts "7d", "24h", "30m", "1w" (same shape as sync's parser).
func parseDuration(s string) (time.Duration, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, fmt.Errorf("empty duration")
	}
	unit := s[len(s)-1]
	num := s[:len(s)-1]
	n := 0
	if _, err := fmt.Sscanf(num, "%d", &n); err != nil {
		return 0, fmt.Errorf("expected format like 7d, 24h, 1w, or 30m")
	}
	switch unit {
	case 'd':
		return time.Duration(n) * 24 * time.Hour, nil
	case 'h':
		return time.Duration(n) * time.Hour, nil
	case 'm':
		return time.Duration(n) * time.Minute, nil
	case 'w':
		return time.Duration(n) * 7 * 24 * time.Hour, nil
	default:
		return 0, fmt.Errorf("unknown unit %q (use d/h/w/m)", unit)
	}
}

// nullableTimeFromString parses an RFC3339 timestamp; zero on error.
func parseTime(s string) time.Time {
	if s == "" {
		return time.Time{}
	}
	t, _ := time.Parse(time.RFC3339, s)
	return t
}

// formatDate returns YYYY-MM-DD or empty string.
func formatDate(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format("2006-01-02")
}

// _ avoid unused-import errors when the helpers are added before consumers.
var _ = sql.ErrNoRows
