package service

import (
	"encoding/json"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/stretchr/testify/require"
)

func TestPlazaCatalogMetadataIsOptionalAndExact(t *testing.T) {
	s := &PricingService{cfg: &config.Config{}}
	entries, err := s.parsePricingData([]byte(`{
		"sample": {"input_cost_per_token":0.000002,"context_window":128000,"max_output_tokens":4096,"supported_modalities":["text","image","internal"],"supports_vision":true,"supports_pdf_input":true,"supports_reasoning":false,"supports_function_calling":true},
		"invalid": {"input_cost_per_token":0.000003,"max_output_tokens":"bad"}
	}`))
	require.NoError(t, err)
	s.pricingData = entries
	require.Nil(t, s.plazaCapabilitiesFor("sample-variant"))
	require.Nil(t, s.plazaCapabilitiesFor("invalid"))
	require.Equal(t, 0.000003, entries["invalid"].InputCostPerToken)
	capabilities, err := json.Marshal(s.plazaCapabilitiesFor("sample"))
	require.NoError(t, err)
	require.JSONEq(t, `{"context_window":128000,"max_output_tokens":4096,"input_modalities":["text","image","pdf"],"reasoning":false,"tool_call":true}`, string(capabilities))
}
