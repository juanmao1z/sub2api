package handler

import (
	"fmt"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestHomeModelPrices(t *testing.T) {
	price := func(in, out float64) *userSupportedModelPricing {
		return &userSupportedModelPricing{BillingMode: string(service.BillingModeToken), InputPrice: &in, OutputPrice: &out}
	}
	personal, cache := 0.25, 0.2e-6
	p := price(2e-6, 12e-6)
	p.CacheReadPrice = &cache
	groups := []modelPlazaGroup{
		{RateMultiplier: 1, Models: []modelPlazaModel{{Name: "model", Pricing: price(1e-6, 1e-6)}, {Name: "free", Pricing: price(0, 0)}, {Name: "unknown"}, {Name: "image", Pricing: &userSupportedModelPricing{BillingMode: "image", InputPrice: &cache, OutputPrice: &cache}}}},
		{RateMultiplier: 2, UserRateMultiplier: &personal, Platform: "openai", Models: []modelPlazaModel{{Name: "model", Pricing: p}}},
	}
	rows := homeModelPrices(groups)
	require.Len(t, rows, 2)
	require.Equal(t, "free", rows[0].Name)
	require.Nil(t, rows[0].Cache)
	require.Equal(t, "openai", rows[1].Platform)
	require.InDelta(t, 0.5, rows[1].Input, 1e-9)
	require.InDelta(t, 3, rows[1].Output, 1e-9)
	require.InDelta(t, 0.05, *rows[1].Cache, 1e-9)
	require.Equal(t, 2e-6, *p.InputPrice)
	require.Equal(t, []homeModelPrice{}, homeModelPrices(nil))
	for i := 9; i >= 0; i-- {
		groups[0].Models = append(groups[0].Models, modelPlazaModel{Name: fmt.Sprintf("a%d", i), Pricing: p})
	}
	rows = homeModelPrices(groups)
	require.Len(t, rows, 8)
	require.Equal(t, "a7", rows[7].Name)
}
