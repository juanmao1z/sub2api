package apicompat

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// feedResponsesEvents converts a whole event sequence with a single state.
func feedResponsesEvents(events ...*ResponsesStreamEvent) []AnthropicStreamEvent {
	state := NewResponsesEventToAnthropicState()
	var out []AnthropicStreamEvent
	for _, evt := range events {
		out = append(out, ResponsesEventToAnthropicEvents(evt, state)...)
	}
	return out
}

// collectAnthropicText accumulates the visible assistant text a Claude client
// reconstructs from a converted event stream.
func collectAnthropicText(events []AnthropicStreamEvent) string {
	text := ""
	for _, event := range events {
		if event.Type == "content_block_delta" && event.Delta != nil && event.Delta.Type == "text_delta" {
			text += event.Delta.Text
		}
	}
	return text
}

// requireAnthropicBlockLifecycle checks the block framing a strict client
// relies on: indices start at zero and increase by one, every block is closed,
// and no delta arrives outside an open block.
func requireAnthropicBlockLifecycle(t *testing.T, events []AnthropicStreamEvent) {
	t.Helper()

	open := false
	next := 0
	for _, event := range events {
		switch event.Type {
		case "content_block_start":
			require.False(t, open, "content_block_start while a block is open")
			require.NotNil(t, event.Index)
			require.Equal(t, next, *event.Index, "content block indices must increase by one")
			open = true
		case "content_block_delta":
			require.True(t, open, "content_block_delta outside an open block")
			require.NotNil(t, event.Index)
			require.Equal(t, next, *event.Index)
		case "content_block_stop":
			require.True(t, open, "content_block_stop without an open block")
			require.NotNil(t, event.Index)
			require.Equal(t, next, *event.Index)
			open = false
			next++
		}
	}
	require.False(t, open, "stream ended with an unclosed content block")
}

func responsesCreated() *ResponsesStreamEvent {
	return &ResponsesStreamEvent{
		Type:     "response.created",
		Response: &ResponsesResponse{ID: "resp_text_recovery", Model: "gpt-5.2"},
	}
}

func responsesMessageOutput(texts ...string) []ResponsesOutput {
	content := make([]ResponsesContentPart, 0, len(texts))
	for _, text := range texts {
		content = append(content, ResponsesContentPart{Type: "output_text", Text: text})
	}
	return []ResponsesOutput{{Type: "message", Role: "assistant", Content: content}}
}
