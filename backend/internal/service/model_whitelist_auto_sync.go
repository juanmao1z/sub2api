package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
	"github.com/google/uuid"
)

const (
	// ModelWhitelistAutoSyncExtraKey stores per-account auto-sync settings and status in account.Extra.
	ModelWhitelistAutoSyncExtraKey = "model_whitelist_auto_sync"

	modelWhitelistAutoSyncInitialDelay       = 30 * time.Second
	modelWhitelistAutoSyncCycleInterval      = 5 * time.Minute
	modelWhitelistAutoSyncPerAccountTimeout  = 20 * time.Second
	modelWhitelistAutoSyncConcurrency        = 3
	modelWhitelistAutoSyncDefaultIntervalHrs = 1
	modelWhitelistAutoSyncMinIntervalHrs     = 1
	modelWhitelistAutoSyncMaxIntervalHrs     = 168
	modelWhitelistAutoSyncUnsupportedBackoff = 24 * time.Hour
	modelWhitelistAutoSyncLeaderLockKey      = "model_whitelist_auto_sync:leader"
	modelWhitelistAutoSyncLeaderLockTTL      = 4 * time.Minute
	modelWhitelistAutoSyncMaxErrorLen        = 160
)

type modelWhitelistAutoSyncConfig struct {
	Enabled        bool   `json:"enabled"`
	IntervalHours  int    `json:"interval_hours"`
	Mode           string `json:"mode,omitempty"`
	LastSyncedAt   string `json:"last_synced_at,omitempty"`
	NextSyncAt     string `json:"next_sync_at,omitempty"`
	LastStatus     string `json:"last_status,omitempty"`
	LastModelCount int    `json:"last_model_count,omitempty"`
	LastAdded      int    `json:"last_added,omitempty"`
	LastRemoved    int    `json:"last_removed,omitempty"`
	LastError      string `json:"last_error,omitempty"`
}

// ModelWhitelistAutoSyncService periodically syncs credentials.model_mapping for
// active API-key accounts that opt in via extra.model_whitelist_auto_sync.
type ModelWhitelistAutoSyncService struct {
	accountRepo        AccountRepository
	accountTestService *AccountTestService
	fetchModels        func(context.Context, *Account) ([]string, error)

	parentCtx    context.Context
	parentCancel context.CancelFunc
	wg           sync.WaitGroup
	mu           sync.Mutex
	started      bool
	stopped      bool
	cycleMu      sync.Mutex
	slots        chan struct{}
	now          func() time.Time
	lockCache    LeaderLockCache
	db           *sql.DB
	instanceID   string
}

func NewModelWhitelistAutoSyncService(
	accountRepo AccountRepository,
	accountTestService *AccountTestService,
) *ModelWhitelistAutoSyncService {
	ctx, cancel := context.WithCancel(context.Background())
	svc := &ModelWhitelistAutoSyncService{
		accountRepo:        accountRepo,
		accountTestService: accountTestService,
		parentCtx:          ctx,
		parentCancel:       cancel,
		slots:              make(chan struct{}, modelWhitelistAutoSyncConcurrency),
		now:                time.Now,
		instanceID:         uuid.NewString(),
	}
	if accountTestService != nil {
		svc.fetchModels = accountTestService.FetchUpstreamSupportedModels
	}
	return svc
}

func (s *ModelWhitelistAutoSyncService) SetLeaderLock(lockCache LeaderLockCache, db *sql.DB) {
	if s == nil {
		return
	}
	s.lockCache = lockCache
	s.db = db
}

// ProvideModelWhitelistAutoSyncService starts the process-wide periodic runner.
func ProvideModelWhitelistAutoSyncService(
	accountRepo AccountRepository,
	accountTestService *AccountTestService,
	lockCache LeaderLockCache,
	db *sql.DB,
) *ModelWhitelistAutoSyncService {
	svc := NewModelWhitelistAutoSyncService(accountRepo, accountTestService)
	svc.SetLeaderLock(lockCache, db)
	svc.Start()
	return svc
}

func (s *ModelWhitelistAutoSyncService) Start() {
	if s == nil {
		return
	}
	s.mu.Lock()
	if s.started || s.stopped {
		s.mu.Unlock()
		return
	}
	s.started = true
	s.wg.Add(1)
	s.mu.Unlock()
	go s.runLoop()
}

func (s *ModelWhitelistAutoSyncService) Stop() {
	if s == nil {
		return
	}
	s.mu.Lock()
	if s.stopped {
		s.mu.Unlock()
		return
	}
	s.stopped = true
	s.parentCancel()
	s.mu.Unlock()
	s.wg.Wait()
}

func (s *ModelWhitelistAutoSyncService) runLoop() {
	defer s.wg.Done()

	initTimer := time.NewTimer(modelWhitelistAutoSyncInitialDelay)
	defer initTimer.Stop()
	select {
	case <-s.parentCtx.Done():
		return
	case <-initTimer.C:
	}

	if err := s.RunDue(s.parentCtx); err != nil {
		logger.LegacyPrintf("service.model_whitelist_auto_sync", "initial_run_due_failed: err=%v", err)
	}

	ticker := time.NewTicker(modelWhitelistAutoSyncCycleInterval)
	defer ticker.Stop()
	for {
		select {
		case <-s.parentCtx.Done():
			return
		case <-ticker.C:
			if err := s.RunDue(s.parentCtx); err != nil {
				logger.LegacyPrintf("service.model_whitelist_auto_sync", "run_due_failed: err=%v", err)
			}
		}
	}
}

// RunDue syncs all eligible active API-key accounts whose whitelist auto-sync is due.
func (s *ModelWhitelistAutoSyncService) RunDue(ctx context.Context) error {
	if s == nil || s.accountRepo == nil || s.fetchModels == nil {
		return nil
	}
	s.cycleMu.Lock()
	defer s.cycleMu.Unlock()

	release, acquired, lockErr := s.tryAcquireLeaderLock(ctx, modelWhitelistAutoSyncLeaderLockKey)
	if lockErr != nil {
		return fmt.Errorf("acquire model whitelist auto-sync leader lock: %w", lockErr)
	}
	if !acquired {
		return nil
	}
	defer release()

	accounts, err := s.accountRepo.ListActive(ctx)
	if err != nil {
		return fmt.Errorf("list active accounts: %w", err)
	}

	now := s.currentTime().UTC()
	type dueItem struct {
		account Account
		cfg     modelWhitelistAutoSyncConfig
	}
	due := make([]dueItem, 0)
	for i := range accounts {
		account := accounts[i]
		if !account.IsActive() || account.Type != AccountTypeAPIKey || account.IsCredentialShadow() {
			continue
		}
		cfg, ok := parseModelWhitelistAutoSyncConfig(account.Extra)
		if !ok || !cfg.Enabled {
			continue
		}
		if !isModelWhitelistAutoSyncDue(cfg, now) {
			continue
		}
		due = append(due, dueItem{account: account, cfg: cfg})
	}
	if len(due) == 0 {
		return nil
	}

	sort.SliceStable(due, func(i, j int) bool {
		return due[i].account.ID < due[j].account.ID
	})

	var wg sync.WaitGroup
	for _, item := range due {
		if ctx.Err() != nil {
			break
		}
		select {
		case s.slots <- struct{}{}:
		case <-ctx.Done():
			wg.Wait()
			return ctx.Err()
		}
		wg.Add(1)
		go func(acc Account, cfg modelWhitelistAutoSyncConfig) {
			defer wg.Done()
			defer func() { <-s.slots }()
			s.syncAccount(ctx, &acc, cfg, now)
		}(item.account, item.cfg)
	}
	wg.Wait()
	return nil
}

func (s *ModelWhitelistAutoSyncService) syncAccount(
	ctx context.Context,
	account *Account,
	cfg modelWhitelistAutoSyncConfig,
	now time.Time,
) {
	if account == nil || account.ID <= 0 {
		return
	}
	interval := time.Duration(cfg.IntervalHours) * time.Hour

	fetchCtx, cancel := context.WithTimeout(ctx, modelWhitelistAutoSyncPerAccountTimeout)
	liveModels, err := s.fetchModels(fetchCtx, account)
	cancel()

	if err != nil {
		status := "error"
		nextAt := now.Add(interval)
		errMsg := sanitizeAutoSyncError(err)

		var syncErr *UpstreamModelSyncError
		if errors.As(err, &syncErr) && syncErr.Kind == UpstreamModelSyncErrorUnsupported {
			status = "unsupported"
			nextAt = now.Add(modelWhitelistAutoSyncUnsupportedBackoff)
		}

		updated := cfg
		updated.LastSyncedAt = now.Format(time.RFC3339)
		updated.NextSyncAt = nextAt.Format(time.RFC3339)
		updated.LastStatus = status
		updated.LastError = errMsg
		updated.LastAdded = 0
		updated.LastRemoved = 0
		if updateErr := s.accountRepo.UpdateExtra(ctx, account.ID, map[string]any{
			ModelWhitelistAutoSyncExtraKey: updated.toExtraMap(),
		}); updateErr != nil {
			slog.Warn("model_whitelist_auto_sync_status_update_failed",
				"account_id", account.ID,
				"error", updateErr,
			)
		}
		slog.Info("model_whitelist_auto_sync_skipped",
			"account_id", account.ID,
			"platform", account.Platform,
			"status", status,
			"error", errMsg,
		)
		return
	}

	cleanLive := dedupeAndSortModelIDs(liveModels)
	if len(cleanLive) == 0 {
		updated := cfg
		updated.LastSyncedAt = now.Format(time.RFC3339)
		updated.NextSyncAt = now.Add(interval).Format(time.RFC3339)
		updated.LastStatus = "empty"
		updated.LastError = "upstream returned empty model list; kept existing mapping"
		updated.LastAdded = 0
		updated.LastRemoved = 0
		_ = s.accountRepo.UpdateExtra(ctx, account.ID, map[string]any{
			ModelWhitelistAutoSyncExtraKey: updated.toExtraMap(),
		})
		slog.Info("model_whitelist_auto_sync_skipped",
			"account_id", account.ID,
			"platform", account.Platform,
			"status", "empty",
		)
		return
	}

	currentMapping := readAccountModelMapping(account.Credentials)
	_, added, removed, changed := buildSyncedModelWhitelistMapping(currentMapping, cleanLive)

	updated := cfg
	updated.LastSyncedAt = now.Format(time.RFC3339)
	updated.NextSyncAt = now.Add(interval).Format(time.RFC3339)
	updated.LastStatus = "ok"
	updated.LastModelCount = len(cleanLive)
	updated.LastAdded = added
	updated.LastRemoved = removed
	updated.LastError = ""

	if !changed {
		if updateErr := s.accountRepo.UpdateExtra(ctx, account.ID, map[string]any{
			ModelWhitelistAutoSyncExtraKey: updated.toExtraMap(),
		}); updateErr != nil {
			slog.Warn("model_whitelist_auto_sync_status_update_failed",
				"account_id", account.ID,
				"error", updateErr,
			)
		}
		return
	}

	// Re-read the latest row before updating credentials so concurrent edits are never overwritten.
	latest, err := s.accountRepo.GetByID(ctx, account.ID)
	if err != nil || latest == nil {
		slog.Warn("model_whitelist_auto_sync_reload_failed", "account_id", account.ID, "error", err)
		return
	}
	if !latest.IsActive() || latest.Type != AccountTypeAPIKey || latest.IsCredentialShadow() {
		return
	}
	latestCfg, ok := parseModelWhitelistAutoSyncConfig(latest.Extra)
	if !ok || !latestCfg.Enabled {
		return
	}

	latestCurrent := readAccountModelMapping(latest.Credentials)
	finalMapping, added, removed, changed := buildSyncedModelWhitelistMapping(latestCurrent, cleanLive)
	updated.LastAdded = added
	updated.LastRemoved = removed
	if !changed {
		_ = s.accountRepo.UpdateExtra(ctx, latest.ID, map[string]any{
			ModelWhitelistAutoSyncExtraKey: updated.toExtraMap(),
		})
		return
	}

	newCreds := make(map[string]any, len(latest.Credentials)+1)
	maps.Copy(newCreds, latest.Credentials)
	mappingAny := make(map[string]any, len(finalMapping))
	for k, v := range finalMapping {
		mappingAny[k] = v
	}
	newCreds["model_mapping"] = mappingAny
	latest.Credentials = newCreds

	newExtra := make(map[string]any, len(latest.Extra)+1)
	maps.Copy(newExtra, latest.Extra)
	newExtra[ModelWhitelistAutoSyncExtraKey] = updated.toExtraMap()
	latest.Extra = newExtra

	if err := s.accountRepo.Update(ctx, latest); err != nil {
		slog.Warn("model_whitelist_auto_sync_update_failed",
			"account_id", latest.ID,
			"platform", latest.Platform,
			"error", err,
		)
		return
	}

	slog.Info("model_whitelist_auto_sync_updated",
		"account_id", latest.ID,
		"platform", latest.Platform,
		"model_count", len(cleanLive),
		"added", added,
		"removed", removed,
	)
}

func (s *ModelWhitelistAutoSyncService) tryAcquireLeaderLock(ctx context.Context, key string) (func(), bool, error) {
	lockCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	if s.lockCache != nil {
		acquired, err := s.lockCache.TryAcquireLeaderLock(lockCtx, key, s.instanceID, modelWhitelistAutoSyncLeaderLockTTL)
		if err != nil {
			return nil, false, err
		}
		if !acquired {
			return nil, false, nil
		}
		return func() {
			releaseCtx, releaseCancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer releaseCancel()
			_ = s.lockCache.ReleaseLeaderLock(releaseCtx, key, s.instanceID)
		}, true, nil
	}
	if s.db != nil {
		return tryAcquireDBAdvisoryLockWithError(lockCtx, s.db, hashAdvisoryLockID(key))
	}
	return func() {}, true, nil
}

func (s *ModelWhitelistAutoSyncService) currentTime() time.Time {
	if s != nil && s.now != nil {
		return s.now()
	}
	return time.Now()
}

func parseModelWhitelistAutoSyncConfig(extra map[string]any) (modelWhitelistAutoSyncConfig, bool) {
	var cfg modelWhitelistAutoSyncConfig
	if len(extra) == 0 {
		return cfg, false
	}
	raw, ok := extra[ModelWhitelistAutoSyncExtraKey]
	if !ok || raw == nil {
		return cfg, false
	}
	buf, err := json.Marshal(raw)
	if err != nil {
		return cfg, false
	}
	if err := json.Unmarshal(buf, &cfg); err != nil {
		return cfg, false
	}
	if cfg.IntervalHours <= 0 {
		cfg.IntervalHours = modelWhitelistAutoSyncDefaultIntervalHrs
	} else if cfg.IntervalHours < modelWhitelistAutoSyncMinIntervalHrs {
		cfg.IntervalHours = modelWhitelistAutoSyncMinIntervalHrs
	} else if cfg.IntervalHours > modelWhitelistAutoSyncMaxIntervalHrs {
		cfg.IntervalHours = modelWhitelistAutoSyncMaxIntervalHrs
	}
	if strings.TrimSpace(cfg.Mode) == "" {
		cfg.Mode = "whitelist"
	}
	return cfg, true
}

func (c modelWhitelistAutoSyncConfig) toExtraMap() map[string]any {
	out := map[string]any{
		"enabled":        c.Enabled,
		"interval_hours": c.IntervalHours,
		"mode":           c.Mode,
	}
	if c.LastSyncedAt != "" {
		out["last_synced_at"] = c.LastSyncedAt
	}
	if c.NextSyncAt != "" {
		out["next_sync_at"] = c.NextSyncAt
	}
	if c.LastStatus != "" {
		out["last_status"] = c.LastStatus
	}
	if c.LastModelCount > 0 {
		out["last_model_count"] = c.LastModelCount
	}
	if c.LastAdded > 0 {
		out["last_added"] = c.LastAdded
	}
	if c.LastRemoved > 0 {
		out["last_removed"] = c.LastRemoved
	}
	if c.LastError != "" {
		out["last_error"] = c.LastError
	}
	return out
}

func isModelWhitelistAutoSyncDue(cfg modelWhitelistAutoSyncConfig, now time.Time) bool {
	if strings.TrimSpace(cfg.NextSyncAt) == "" {
		return true
	}
	nextAt, err := time.Parse(time.RFC3339, cfg.NextSyncAt)
	if err != nil {
		return true
	}
	return !now.Before(nextAt)
}

func readAccountModelMapping(creds map[string]any) map[string]string {
	out := make(map[string]string)
	if len(creds) == 0 {
		return out
	}
	raw, ok := creds["model_mapping"]
	if !ok || raw == nil {
		return out
	}
	switch m := raw.(type) {
	case map[string]string:
		for k, v := range m {
			k = strings.TrimSpace(k)
			v = strings.TrimSpace(v)
			if k != "" && v != "" {
				out[k] = v
			}
		}
	case map[string]any:
		for k, v := range m {
			k = strings.TrimSpace(k)
			s, ok := v.(string)
			s = strings.TrimSpace(s)
			if ok && k != "" && s != "" {
				out[k] = s
			}
		}
	}
	return out
}

// buildSyncedModelWhitelistMapping reconciles currentMapping against liveModels.
// Every live model gets an identity mapping (m -> m), custom aliases (k -> v where k != v)
// whose target v is still live are preserved, and entries targeting retired models are pruned.
func buildSyncedModelWhitelistMapping(current map[string]string, liveModels []string) (map[string]string, int, int, bool) {
	liveSet := make(map[string]struct{}, len(liveModels))
	result := make(map[string]string, len(liveModels))
	for _, m := range liveModels {
		liveSet[m] = struct{}{}
		result[m] = m
	}

	// Preserve custom aliases whose upstream target is still advertised live.
	for k, v := range current {
		if k == v {
			continue
		}
		if _, ok := liveSet[v]; ok {
			result[k] = v
		}
	}

	added := 0
	for k, v := range result {
		if curVal, ok := current[k]; !ok || curVal != v {
			added++
		}
	}
	removed := 0
	for k := range current {
		if _, ok := result[k]; !ok {
			removed++
		}
	}

	changed := len(result) != len(current)
	if !changed {
		for k, v := range result {
			if curVal, ok := current[k]; !ok || curVal != v {
				changed = true
				break
			}
		}
	}
	return result, added, removed, changed
}

func sanitizeAutoSyncError(err error) string {
	if err == nil {
		return ""
	}
	var syncErr *UpstreamModelSyncError
	msg := err.Error()
	if errors.As(err, &syncErr) {
		msg = syncErr.SafeMessage()
	}
	msg = strings.TrimSpace(strings.ReplaceAll(strings.ReplaceAll(msg, "\n", " "), "\r", " "))
	if len(msg) > modelWhitelistAutoSyncMaxErrorLen {
		msg = msg[:modelWhitelistAutoSyncMaxErrorLen]
	}
	return msg
}
