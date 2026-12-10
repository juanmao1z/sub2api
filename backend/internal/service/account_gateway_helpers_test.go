package service

import (
	"context"
	"time"
)

func strPtr(v string) *string {
	return &v
}

func circuitTestKey(accountID, proxyID int64) openAIProxyStreamCircuitKey {
	return openAIProxyStreamCircuitKey{accountID: accountID, proxyID: proxyID}
}

func modelRateLimitExtra(model, resetAt, reason string) map[string]any {
	limit := map[string]any{
		"rate_limit_reset_at": resetAt,
	}
	if reason != "" {
		limit["reason"] = reason
	}
	return map[string]any{
		"model_rate_limits": map[string]any{
			model: limit,
		},
	}
}

// openAIWSIngressCapacityShedRepo 补齐 SetError，避免非容量类错误（如
// workspace_suspended）走到账号状态副作用时打空指针。
type openAIWSIngressCapacityShedRepo struct {
	stubOpenAIAccountRepo
}

func (r *openAIWSIngressCapacityShedRepo) SetError(context.Context, int64, string) error { return nil }

func (r *openAIWSIngressCapacityShedRepo) SetRateLimited(context.Context, int64, time.Time) error {
	return nil
}

func (r *openAIWSIngressCapacityShedRepo) UpdateExtra(context.Context, int64, map[string]any) error {
	return nil
}
