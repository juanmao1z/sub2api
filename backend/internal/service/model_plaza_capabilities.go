package service

import (
	"encoding/json"
	"slices"
)

// PlazaCapabilities is an explicit display-only allowlist, never the provider's raw catalog.
type PlazaCapabilities struct {
	ContextWindow    int      `json:"context_window,omitempty"`
	MaxOutputTokens  int      `json:"max_output_tokens,omitempty"`
	Reasoning        *bool    `json:"reasoning,omitempty"`
	ToolCall         *bool    `json:"tool_call,omitempty"`
	InputModalities  []string `json:"input_modalities,omitempty"`
	OutputModalities []string `json:"output_modalities,omitempty"`
}

func parsePlazaCapabilities(raw json.RawMessage) *PlazaCapabilities {
	var source struct {
		Context   int      `json:"context_window"`
		Output    int      `json:"max_output_tokens"`
		Reasoning *bool    `json:"supports_reasoning"`
		Tools     *bool    `json:"supports_function_calling"`
		Vision    bool     `json:"supports_vision"`
		PDF       bool     `json:"supports_pdf_input"`
		Video     bool     `json:"supports_video_input"`
		Audio     bool     `json:"supports_audio_input"`
		Inputs    []string `json:"supported_modalities"`
		Outputs   []string `json:"supported_output_modalities"`
	}
	// A malformed optional capability must not discard a valid price record.
	if json.Unmarshal(raw, &source) != nil {
		return nil
	}
	c := PlazaCapabilities{ContextWindow: max(0, source.Context), MaxOutputTokens: max(0, source.Output), Reasoning: source.Reasoning, ToolCall: source.Tools}
	flags := map[string]bool{"image": source.Vision, "pdf": source.PDF, "video": source.Video, "audio": source.Audio}
	for _, kind := range []string{"text", "image", "audio", "video", "pdf"} {
		if flags[kind] || slices.Contains(source.Inputs, kind) {
			c.InputModalities = append(c.InputModalities, kind)
		}
		if slices.Contains(source.Outputs, kind) {
			c.OutputModalities = append(c.OutputModalities, kind)
		}
	}
	if c.ContextWindow == 0 && c.MaxOutputTokens == 0 && c.Reasoning == nil && c.ToolCall == nil && len(c.InputModalities)+len(c.OutputModalities) == 0 {
		return nil
	}
	return &c
}

// A family fallback used for billing is not evidence of a model's capabilities.
func (s *PricingService) plazaCapabilitiesFor(name string) *PlazaCapabilities {
	if s == nil {
		return nil
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if entry := s.pricingData[name]; entry != nil {
		return entry.plazaCapabilities
	}
	return nil
}
