// Copyright 2026 piersthackray. Licensed under Apache-2.0. See LICENSE.

package cli

import (
	"encoding/json"
	"fmt"
	"sort"

	"github.com/spf13/cobra"
)

type driftRow struct {
	GroupKey   string   `json:"groupKey"`
	GroupValue string   `json:"groupValue"`
	PropertyID string   `json:"propertyId"`
	Name       string   `json:"name"`
	Mismatches []string `json:"mismatches"`
	Currency   string   `json:"currency,omitempty"`
	Timezone   string   `json:"timezone,omitempty"`
	Country    string   `json:"country,omitempty"`
}

func newConfigDriftCmd(flags *rootFlags) *cobra.Command {
	var by string
	var dbPath string
	cmd := &cobra.Command{
		Use:   "config-drift",
		Short: "Group properties by --by and flag mismatched currency/timezone/country",
		Long: `Walks properties from the local store, groups by the chosen dimension
(default brand), and for each group computes the majority value of
currency / timezone / country. Properties whose values differ from the
majority are surfaced with the specific mismatches.`,
		Example: `  apaleo-inventory-pp-cli config-drift --by brand
  apaleo-inventory-pp-cli config-drift --by country --json`,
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
			props, err := queryResources(cmd.Context(), db, rtProperty)
			if err != nil {
				return err
			}
			type pInfo struct {
				ID       string
				Name     string
				Brand    string
				Currency string
				Timezone string
				Country  string
			}
			var all []pInfo
			for _, raw := range props {
				var p struct {
					ID          string `json:"id"`
					Name        string `json:"name"`
					BrandName   string `json:"brandName"`
					CompanyName string `json:"companyName"`
					Currency    string `json:"currency"`
					TimeZone    string `json:"timeZone"`
					Location    struct {
						CountryCode string `json:"countryCode"`
					} `json:"location"`
				}
				if err := json.Unmarshal(raw, &p); err != nil {
					continue
				}
				// Skip placeholder/empty rows (e.g. dry-run sync stub).
				if p.ID == "" {
					continue
				}
				brand := p.BrandName
				if brand == "" {
					brand = p.CompanyName
				}
				all = append(all, pInfo{
					ID:       p.ID,
					Name:     p.Name,
					Brand:    brand,
					Currency: p.Currency,
					Timezone: p.TimeZone,
					Country:  p.Location.CountryCode,
				})
			}
			groupOf := func(p pInfo) string {
				switch by {
				case "brand":
					return p.Brand
				case "country":
					return p.Country
				case "currency":
					return p.Currency
				default:
					return p.Brand
				}
			}
			groups := map[string][]pInfo{}
			for _, p := range all {
				k := groupOf(p)
				groups[k] = append(groups[k], p)
			}
			majority := func(values []string) string {
				if len(values) == 0 {
					return ""
				}
				counts := map[string]int{}
				for _, v := range values {
					counts[v]++
				}
				best := ""
				bestN := 0
				for v, n := range counts {
					if n > bestN {
						bestN = n
						best = v
					}
				}
				return best
			}
			out := []driftRow{}
			for groupVal, members := range groups {
				if groupVal == "" || len(members) < 2 {
					continue
				}
				var currencies, timezones, countries []string
				for _, m := range members {
					currencies = append(currencies, m.Currency)
					timezones = append(timezones, m.Timezone)
					countries = append(countries, m.Country)
				}
				majCur := majority(currencies)
				majTz := majority(timezones)
				majCountry := majority(countries)
				for _, m := range members {
					var mismatches []string
					if m.Currency != majCur && m.Currency != "" {
						mismatches = append(mismatches, fmt.Sprintf("currency=%s (group majority: %s)", m.Currency, majCur))
					}
					if m.Timezone != majTz && m.Timezone != "" {
						mismatches = append(mismatches, fmt.Sprintf("timezone=%s (group majority: %s)", m.Timezone, majTz))
					}
					if m.Country != majCountry && m.Country != "" {
						mismatches = append(mismatches, fmt.Sprintf("country=%s (group majority: %s)", m.Country, majCountry))
					}
					if len(mismatches) == 0 {
						continue
					}
					out = append(out, driftRow{
						GroupKey:   by,
						GroupValue: groupVal,
						PropertyID: m.ID,
						Name:       m.Name,
						Mismatches: mismatches,
						Currency:   m.Currency,
						Timezone:   m.Timezone,
						Country:    m.Country,
					})
				}
			}
			sort.Slice(out, func(i, j int) bool {
				if out[i].GroupValue != out[j].GroupValue {
					return out[i].GroupValue < out[j].GroupValue
				}
				return out[i].Name < out[j].Name
			})
			return printJSONFiltered(cmd.OutOrStdout(), out, flags)
		},
	}
	cmd.Flags().StringVar(&by, "by", "brand", "Group dimension: brand, country, currency")
	cmd.Flags().StringVar(&dbPath, "db", "", "Database path")
	return cmd
}
