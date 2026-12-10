//go:build unit

package service

import (
	"context"
	"time"
)

type oauth429RateLimitRepo struct {
	mockAccountRepoForGemini
	setRateLimitedCalls    int
	setModelRateLimitCalls int
}

func (r *oauth429RateLimitRepo) SetRateLimited(_ context.Context, _ int64, _ time.Time) error {
	r.setRateLimitedCalls++
	return nil
}

func (r *oauth429RateLimitRepo) SetModelRateLimit(_ context.Context, _ int64, _ string, _ time.Time, _ ...string) error {
	r.setModelRateLimitCalls++
	return nil
}
