package handler

import (
	"sort"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

// homeModelPrice is a display-only snapshot of a single visible offer. Units are
// USD per million tokens at the standard time and base context tier.
type homeModelPrice struct {
	Name     string   `json:"name"`
	Platform string   `json:"platform"`
	Input    float64  `json:"input"`
	Cache    *float64 `json:"cache"`
	Output   float64  `json:"output"`
}

// Use only the localized, visibility-filtered plaza response. Never combine
// rates from different groups into a synthetic offer.
func homeModelPrices(groups []modelPlazaGroup) []homeModelPrice {
	byName := make(map[string]homeModelPrice)
	for _, group := range groups {
		rate := group.RateMultiplier
		if group.UserRateMultiplier != nil {
			rate = *group.UserRateMultiplier
		}
		if rate < 0 {
			continue
		}
		for _, model := range group.Models {
			p := model.Pricing
			if model.Name == "" || p == nil || p.BillingMode != string(service.BillingModeToken) || p.InputPrice == nil || p.OutputPrice == nil || *p.InputPrice < 0 || *p.OutputPrice < 0 {
				continue
			}
			row := homeModelPrice{Name: model.Name, Platform: model.Platform, Input: *p.InputPrice * rate * 1e6, Output: *p.OutputPrice * rate * 1e6}
			if row.Platform == "" {
				row.Platform = group.Platform
			}
			if prev, ok := byName[row.Name]; ok && (prev.Input < row.Input || (prev.Input == row.Input && prev.Output <= row.Output)) {
				continue
			}
			if p.CacheReadPrice != nil && *p.CacheReadPrice >= 0 {
				cache := *p.CacheReadPrice * rate * 1e6
				row.Cache = &cache
			}
			byName[row.Name] = row
		}
	}
	rows := make([]homeModelPrice, 0, len(byName))
	for _, row := range byName {
		rows = append(rows, row)
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].Name < rows[j].Name })
	if len(rows) > 8 {
		rows = rows[:8]
	}
	return rows
}
