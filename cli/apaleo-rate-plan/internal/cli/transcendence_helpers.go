// Copyright 2026 piersthackray. Licensed under Apache-2.0. See LICENSE.

package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"apaleo-rate-plan-pp-cli/internal/store"
)

const (
	rtRatePlan           = "rateplan-v1-rate-plans"
	rtCancellationPolicy = "rateplan-v1-cancellation-policies"
	rtNoShowPolicy       = "rateplan-v1-no-show-policies"
	rtCompany            = "rateplan-v1-companies"
	rtCorporateCode      = "rateplan-v1-corporate-codes-codes"
	rtPromoCode          = "rateplan-v1-promo-codes-codes"
)

func openLocalStore(ctx context.Context, dbPath string) (*store.Store, error) {
	if dbPath == "" {
		dbPath = defaultDBPath("apaleo-rate-plan-pp-cli")
	}
	return store.OpenWithContext(ctx, dbPath)
}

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

// queryServices reads the promoted `rateplan` table (which holds services).
func queryServices(ctx context.Context, db *store.Store) ([]json.RawMessage, error) {
	rows, err := db.DB().QueryContext(ctx, `SELECT data FROM rateplan`)
	if err != nil {
		return nil, fmt.Errorf("query services: %w", err)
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

func parseDuration(s string) (time.Duration, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, fmt.Errorf("empty duration")
	}
	unit := s[len(s)-1]
	num := s[:len(s)-1]
	n := 0
	if _, err := fmt.Sscanf(num, "%d", &n); err != nil {
		return 0, fmt.Errorf("expected 7d, 24h, 30m, or 1w")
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
		return 0, fmt.Errorf("unknown unit %q", unit)
	}
}

func parseTime(s string) time.Time {
	if s == "" {
		return time.Time{}
	}
	t, _ := time.Parse(time.RFC3339, s)
	return t
}

type monetary struct {
	Amount   float64 `json:"amount"`
	Currency string  `json:"currency"`
}

// ensureRateSnapshotTable for rate-anomaly baseline.
func ensureRateSnapshotTable(ctx context.Context, db *store.Store) error {
	_, err := db.DB().ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS rate_snapshots (
			taken_at DATETIME NOT NULL,
			rate_plan_id TEXT NOT NULL,
			service_date DATE NOT NULL,
			amount REAL,
			currency TEXT,
			PRIMARY KEY (taken_at, rate_plan_id, service_date)
		)`)
	return err
}

// _ keep imports used even if downstream stops referencing them
var _ = sort.Strings
