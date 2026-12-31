package service

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type autoSyncAccountRepoStub struct {
	AccountRepository
	mu           sync.Mutex
	accounts     map[int64]*Account
	updateCalls  []int64
	extraUpdates map[int64]map[string]any
}

func newAutoSyncAccountRepoStub(items ...*Account) *autoSyncAccountRepoStub {
	m := make(map[int64]*Account, len(items))
	for _, a := range items {
		m[a.ID] = a
	}
	return &autoSyncAccountRepoStub{
		accounts:     m,
		extraUpdates: make(map[int64]map[string]any),
	}
}

func (r *autoSyncAccountRepoStub) ListActive(_ context.Context) ([]Account, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]Account, 0, len(r.accounts))
	for _, a := range r.accounts {
		if a.Status == StatusActive {
			out = append(out, *a)
		}
	}
	return out, nil
}

func (r *autoSyncAccountRepoStub) GetByID(_ context.Context, id int64) (*Account, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	a, ok := r.accounts[id]
	if !ok {
		return nil, errors.New("not found")
	}
	cp := *a
	return &cp, nil
}

func (r *autoSyncAccountRepoStub) Update(_ context.Context, account *Account) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.updateCalls = append(r.updateCalls, account.ID)
	cp := *account
	r.accounts[account.ID] = &cp
	return nil
}

func (r *autoSyncAccountRepoStub) UpdateExtra(_ context.Context, id int64, updates map[string]any) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	a, ok := r.accounts[id]
	if !ok {
		return errors.New("not found")
	}
	if a.Extra == nil {
		a.Extra = make(map[string]any)
	}
	for k, v := range updates {
		a.Extra[k] = v
	}
	r.extraUpdates[id] = updates
	return nil
}

func TestModelWhitelistAutoSyncConfigAndReconcile(t *testing.T) {
	cfg, ok := parseModelWhitelistAutoSyncConfig(map[string]any{
		ModelWhitelistAutoSyncExtraKey: map[string]any{
			"enabled":        true,
			"interval_hours": float64(999),
		},
	})
	require.True(t, ok)
	require.True(t, cfg.Enabled)
	require.Equal(t, modelWhitelistAutoSyncMaxIntervalHrs, cfg.IntervalHours)
	require.Equal(t, "whitelist", cfg.Mode)

	current := map[string]string{
		"gpt-5.6-sol": "gpt-5.6-sol",
		"gpt-6.2-sol": "gpt-6.2-sol",
		"my-sol":      "gpt-6.2-sol",
		"dead-alias":  "gpt-5.6-sol",
	}
	live := []string{"gpt-6.2-sol", "gpt-6.3-astra"}
	next, added, removed, changed := buildSyncedModelWhitelistMapping(current, live)
	require.True(t, changed)
	require.Equal(t, 1, added)
	require.Equal(t, 2, removed)
	require.Equal(t, map[string]string{
		"gpt-6.2-sol": "gpt-6.2-sol",
		"gpt-6.3-astra": "gpt-6.3-astra",
		"my-sol":      "gpt-6.2-sol",
	}, next)

	_, _, _, changedAgain := buildSyncedModelWhitelistMapping(next, live)
	require.False(t, changedAgain)
}

func TestModelWhitelistAutoSyncRunDue(t *testing.T) {
	now := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)

	repo := newAutoSyncAccountRepoStub(
		// 1: stale model -> should prune gpt-5.6-sol, add gpt-6.3-astra, keep api_key & base_url
		&Account{
			ID:       1,
			Platform: PlatformOpenAI,
			Type:     AccountTypeAPIKey,
			Status:   StatusActive,
			Credentials: map[string]any{
				"api_key":  "sk-keep-me",
				"base_url": "https://kedaya.ai",
				"model_mapping": map[string]any{
					"gpt-5.6-sol": "gpt-5.6-sol",
					"gpt-6.2-sol": "gpt-6.2-sol",
				},
			},
			Extra: map[string]any{
				"unrelated": "stay",
				ModelWhitelistAutoSyncExtraKey: map[string]any{
					"enabled":        true,
					"interval_hours": 1,
					"mode":           "whitelist",
				},
			},
		},
		// 2: unchanged -> UpdateExtra only, never Update
		&Account{
			ID:       2,
			Platform: PlatformOpenAI,
			Type:     AccountTypeAPIKey,
			Status:   StatusActive,
			Credentials: map[string]any{
				"api_key": "sk-unchanged",
				"model_mapping": map[string]any{
					"gpt-6.2-sol": "gpt-6.2-sol",
				},
			},
			Extra: map[string]any{
				ModelWhitelistAutoSyncExtraKey: map[string]any{
					"enabled":        true,
					"interval_hours": 2,
				},
			},
		},
		// 3: unsupported (e.g. typesafe) -> keep mapping intact, backoff 24h
		&Account{
			ID:       3,
			Platform: PlatformTypeSafe,
			Type:     AccountTypeAPIKey,
			Status:   StatusActive,
			Credentials: map[string]any{
				"api_key": "sk-ts",
				"model_mapping": map[string]any{
					"jev-latest": "jev-latest",
				},
			},
			Extra: map[string]any{
				ModelWhitelistAutoSyncExtraKey: map[string]any{
					"enabled":        true,
					"interval_hours": 1,
				},
			},
		},
		// 4: empty upstream list -> keep mapping intact
		&Account{
			ID:       4,
			Platform: PlatformOpenAI,
			Type:     AccountTypeAPIKey,
			Status:   StatusActive,
			Credentials: map[string]any{
				"api_key": "sk-empty",
				"model_mapping": map[string]any{
					"gpt-6.2-sol": "gpt-6.2-sol",
				},
			},
			Extra: map[string]any{
				ModelWhitelistAutoSyncExtraKey: map[string]any{
					"enabled":        true,
					"interval_hours": 1,
				},
			},
		},
		// 5: disabled -> skipped
		&Account{
			ID:       5,
			Platform: PlatformOpenAI,
			Type:     AccountTypeAPIKey,
			Status:   StatusActive,
			Extra: map[string]any{
				ModelWhitelistAutoSyncExtraKey: map[string]any{"enabled": false},
			},
		},
		// 6: not yet due -> skipped
		&Account{
			ID:       6,
			Platform: PlatformOpenAI,
			Type:     AccountTypeAPIKey,
			Status:   StatusActive,
			Extra: map[string]any{
				ModelWhitelistAutoSyncExtraKey: map[string]any{
					"enabled":        true,
					"interval_hours": 1,
					"next_sync_at":   now.Add(30 * time.Minute).Format(time.RFC3339),
				},
			},
		},
	)

	var calledIDs []int64
	var calledMu sync.Mutex
	svc := NewModelWhitelistAutoSyncService(repo, nil)
	svc.now = func() time.Time { return now }
	svc.fetchModels = func(_ context.Context, a *Account) ([]string, error) {
		calledMu.Lock()
		calledIDs = append(calledIDs, a.ID)
		calledMu.Unlock()
		switch a.ID {
		case 1:
			return []string{"gpt-6.2-sol", "gpt-6.3-astra"}, nil
		case 2:
			return []string{"gpt-6.2-sol"}, nil
		case 3:
			return nil, &UpstreamModelSyncError{Kind: UpstreamModelSyncErrorUnsupported, Message: "unsupported"}
		case 4:
			return nil, nil
		default:
			return nil, errors.New("unexpected call")
		}
	}

	require.NoError(t, svc.RunDue(context.Background()))
	require.ElementsMatch(t, []int64{1, 2, 3, 4}, calledIDs)
	require.Equal(t, []int64{1}, repo.updateCalls)

	acc1 := repo.accounts[1]
	require.Equal(t, "sk-keep-me", acc1.Credentials["api_key"])
	require.Equal(t, "https://kedaya.ai", acc1.Credentials["base_url"])
	require.Equal(t, "stay", acc1.Extra["unrelated"])
	require.Equal(t, map[string]any{
		"gpt-6.2-sol":   "gpt-6.2-sol",
		"gpt-6.3-astra": "gpt-6.3-astra",
	}, acc1.Credentials["model_mapping"])
	cfg1, ok := parseModelWhitelistAutoSyncConfig(acc1.Extra)
	require.True(t, ok)
	require.Equal(t, "ok", cfg1.LastStatus)
	require.Equal(t, 2, cfg1.LastModelCount)
	require.Equal(t, 1, cfg1.LastAdded)
	require.Equal(t, 1, cfg1.LastRemoved)
	require.Equal(t, now.Add(time.Hour).Format(time.RFC3339), cfg1.NextSyncAt)

	acc2 := repo.accounts[2]
	cfg2, _ := parseModelWhitelistAutoSyncConfig(acc2.Extra)
	require.Equal(t, "ok", cfg2.LastStatus)
	require.Equal(t, now.Add(2*time.Hour).Format(time.RFC3339), cfg2.NextSyncAt)

	acc3 := repo.accounts[3]
	require.Equal(t, map[string]any{"jev-latest": "jev-latest"}, acc3.Credentials["model_mapping"])
	cfg3, _ := parseModelWhitelistAutoSyncConfig(acc3.Extra)
	require.Equal(t, "unsupported", cfg3.LastStatus)
	require.Equal(t, now.Add(24*time.Hour).Format(time.RFC3339), cfg3.NextSyncAt)

	acc4 := repo.accounts[4]
	require.Equal(t, map[string]any{"gpt-6.2-sol": "gpt-6.2-sol"}, acc4.Credentials["model_mapping"])
	cfg4, _ := parseModelWhitelistAutoSyncConfig(acc4.Extra)
	require.Equal(t, "empty", cfg4.LastStatus)
}
