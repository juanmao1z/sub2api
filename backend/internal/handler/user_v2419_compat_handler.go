package handler

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/pkg/ip"
	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/pkg/timezone"
	"github.com/Wei-Shaw/sub2api/internal/pkg/usagestats"
	middleware2 "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

const (
	groupWatchSubsSettingPrefix        = "group_watch_subs_u_"
	userKeyRotationRiskAckPrefix       = "user_key_rotation_risk_ack_"
	userAPIKeyCreateVerificationPrefix = "user_api_key_create_verif_"
	userAPIKeySecretSealPrefix         = "user_api_key_seal_"
	userAPIKeyBlockDCPrefix            = "user_api_key_block_dc_"
	userAffCodesPrefix                 = "user_aff_codes_"
	maxUserAffCustomCodes              = 9
	maxBatchRotateKeys                 = 100
	revealGrantTTL                     = 5 * time.Minute
)

var affCustomCodePattern = regexp.MustCompile(`^[A-Z0-9_-]{4,32}$`)

type revealGrantEntry struct {
	UserID    int64
	KeyID     int64
	ExpiresAt time.Time
}

var (
	revealGrantsMu sync.Mutex
	revealGrants   = map[string]revealGrantEntry{}
)

func issueRevealGrant(userID, keyID int64) (string, error) {
	buf := make([]byte, 24)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	token := hex.EncodeToString(buf)
	now := time.Now()

	revealGrantsMu.Lock()
	defer revealGrantsMu.Unlock()
	for k, entry := range revealGrants {
		if now.After(entry.ExpiresAt) {
			delete(revealGrants, k)
		}
	}
	revealGrants[token] = revealGrantEntry{
		UserID:    userID,
		KeyID:     keyID,
		ExpiresAt: now.Add(revealGrantTTL),
	}
	return token, nil
}

func validateRevealGrant(token string, userID, keyID int64) bool {
	token = strings.TrimSpace(token)
	if token == "" {
		return false
	}
	now := time.Now()
	revealGrantsMu.Lock()
	defer revealGrantsMu.Unlock()

	entry, ok := revealGrants[token]
	if !ok {
		return false
	}
	if now.After(entry.ExpiresAt) {
		delete(revealGrants, token)
		return false
	}
	return entry.UserID == userID && entry.KeyID == keyID
}

func requireAuthUserID(c *gin.Context) (int64, bool) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok || subject.UserID <= 0 {
		response.Unauthorized(c, "User not authenticated")
		return 0, false
	}
	return subject.UserID, true
}

func parsePositiveIDParam(c *gin.Context, param string, label string) (int64, bool) {
	id, err := strconv.ParseInt(strings.TrimSpace(c.Param(param)), 10, 64)
	if err != nil || id <= 0 {
		response.BadRequest(c, "Invalid "+label)
		return 0, false
	}
	return id, true
}

func parseCommaPositiveIDs(raw string) []int64 {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	seen := make(map[int64]struct{})
	out := make([]int64, 0)
	for _, part := range strings.Split(raw, ",") {
		id, err := strconv.ParseInt(strings.TrimSpace(part), 10, 64)
		if err != nil || id <= 0 {
			continue
		}
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out
}

func loadJSONSetting[T any](ctx context.Context, settingService *service.SettingService, key string) (T, bool, error) {
	var zero T
	if settingService == nil {
		return zero, false, nil
	}
	raw, found, err := settingService.GetRawSetting(ctx, key)
	if err != nil || !found || strings.TrimSpace(raw) == "" {
		return zero, false, err
	}
	var val T
	if err := json.Unmarshal([]byte(raw), &val); err != nil {
		return zero, false, nil
	}
	return val, true, nil
}

func saveJSONSetting(ctx context.Context, settingService *service.SettingService, key string, val any) error {
	if settingService == nil {
		return nil
	}
	encoded, err := json.Marshal(val)
	if err != nil {
		return err
	}
	return settingService.SetRawSetting(ctx, key, string(encoded))
}

func groupWatchSubsKey(userID int64) string {
	return groupWatchSubsSettingPrefix + strconv.FormatInt(userID, 10)
}

func userKeyRotationRiskAckKey(userID int64) string {
	return userKeyRotationRiskAckPrefix + strconv.FormatInt(userID, 10)
}

func userAPIKeyCreateVerificationKey(userID int64) string {
	return userAPIKeyCreateVerificationPrefix + strconv.FormatInt(userID, 10)
}

func userAPIKeySecretSealKey(userID, keyID int64) string {
	return fmt.Sprintf("%s%d_%d", userAPIKeySecretSealPrefix, userID, keyID)
}

func userAPIKeyBlockDCKey(userID, keyID int64) string {
	return fmt.Sprintf("%s%d_%d", userAPIKeyBlockDCPrefix, userID, keyID)
}

func userAffCodesKey(userID int64) string {
	return userAffCodesPrefix + strconv.FormatInt(userID, 10)
}

func loadOwnedAPIKey(c *gin.Context, svc *service.APIKeyService, userID, keyID int64) (*service.APIKey, bool) {
	if svc == nil {
		response.InternalError(c, "API key service is not configured")
		return nil, false
	}
	key, err := svc.GetByID(c.Request.Context(), keyID)
	if err != nil {
		response.ErrorFrom(c, err)
		return nil, false
	}
	if key == nil || key.UserID != userID {
		response.NotFound(c, "API key not found")
		return nil, false
	}
	return key, true
}

func normalizeSortedUniqueIDs(ids []int64) []int64 {
	if len(ids) == 0 {
		return []int64{}
	}
	seen := make(map[int64]struct{}, len(ids))
	out := make([]int64, 0, len(ids))
	for _, id := range ids {
		if id <= 0 {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

// QualityEvents returns channel monitor quality events (empty default when passive mode has no quality events).
// GET /api/v1/channel-monitor-v2/quality-events
func (h *ChannelMonitorV2Handler) QualityEvents(c *gin.Context) {
	if _, ok := requireAuthUserID(c); !ok {
		return
	}
	response.Success(c, gin.H{
		"events": []any{},
		"items":  []any{},
		"total":  0,
	})
}

// QualityEventArtwork returns quality event artwork metadata.
// GET /api/v1/channel-monitor-v2/quality-events/:id/artwork
func (h *ChannelMonitorV2Handler) QualityEventArtwork(c *gin.Context) {
	if _, ok := requireAuthUserID(c); !ok {
		return
	}
	id := strings.TrimSpace(c.Param("id"))
	if id == "" {
		response.BadRequest(c, "Invalid quality event ID")
		return
	}
	response.Success(c, gin.H{
		"id":            id,
		"response_text": "",
	})
}

// GroupWatchSubscriptionsHandler returns the current user's subscribed group IDs.
// GET /api/v1/group-watch/subscriptions
func (h *ChannelMonitorV2Handler) GroupWatchSubscriptionsHandler(settingService *service.SettingService) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := requireAuthUserID(c)
		if !ok {
			return
		}
		ids, _, err := loadJSONSetting[[]int64](c.Request.Context(), settingService, groupWatchSubsKey(userID))
		if err != nil {
			response.ErrorFrom(c, err)
			return
		}
		response.Success(c, gin.H{
			"group_ids": normalizeSortedUniqueIDs(ids),
		})
	}
}

// SubscribeGroupWatchHandler subscribes the current user to a group watch target.
// PUT /api/v1/group-watch/subscriptions/:groupId
func (h *ChannelMonitorV2Handler) SubscribeGroupWatchHandler(settingService *service.SettingService) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := requireAuthUserID(c)
		if !ok {
			return
		}
		groupID, ok := parsePositiveIDParam(c, "groupId", "group ID")
		if !ok {
			return
		}
		ids, _, err := loadJSONSetting[[]int64](c.Request.Context(), settingService, groupWatchSubsKey(userID))
		if err != nil {
			response.ErrorFrom(c, err)
			return
		}
		updated := normalizeSortedUniqueIDs(append(ids, groupID))
		if err := saveJSONSetting(c.Request.Context(), settingService, groupWatchSubsKey(userID), updated); err != nil {
			response.ErrorFrom(c, err)
			return
		}
		response.Success(c, gin.H{
			"group_id":   groupID,
			"subscribed": true,
			"group_ids":  updated,
		})
	}
}

// UnsubscribeGroupWatchHandler unsubscribes the current user from a group watch target.
// DELETE /api/v1/group-watch/subscriptions/:groupId
func (h *ChannelMonitorV2Handler) UnsubscribeGroupWatchHandler(settingService *service.SettingService) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := requireAuthUserID(c)
		if !ok {
			return
		}
		groupID, ok := parsePositiveIDParam(c, "groupId", "group ID")
		if !ok {
			return
		}
		ids, _, err := loadJSONSetting[[]int64](c.Request.Context(), settingService, groupWatchSubsKey(userID))
		if err != nil {
			response.ErrorFrom(c, err)
			return
		}
		filtered := make([]int64, 0, len(ids))
		for _, id := range ids {
			if id != groupID {
				filtered = append(filtered, id)
			}
		}
		updated := normalizeSortedUniqueIDs(filtered)
		if err := saveJSONSetting(c.Request.Context(), settingService, groupWatchSubsKey(userID), updated); err != nil {
			response.ErrorFrom(c, err)
			return
		}
		response.Success(c, gin.H{
			"group_id":   groupID,
			"subscribed": false,
			"group_ids":  updated,
		})
	}
}

// GroupWatchNotificationSummary returns summary counts for group-watch notifications.
// GET /api/v1/group-watch/notifications/summary
func (h *ChannelMonitorV2Handler) GroupWatchNotificationSummary(c *gin.Context) {
	if _, ok := requireAuthUserID(c); !ok {
		return
	}
	response.Success(c, gin.H{
		"total":  0,
		"unread": 0,
	})
}

// GroupWatchNotifications returns group-watch notifications for the current user.
// GET /api/v1/group-watch/notifications
func (h *ChannelMonitorV2Handler) GroupWatchNotifications(c *gin.Context) {
	if _, ok := requireAuthUserID(c); !ok {
		return
	}
	response.Success(c, []any{})
}

// MarkGroupWatchNotificationRead marks a single group-watch notification as read.
// POST /api/v1/group-watch/notifications/:id/read
func (h *ChannelMonitorV2Handler) MarkGroupWatchNotificationRead(c *gin.Context) {
	if _, ok := requireAuthUserID(c); !ok {
		return
	}
	response.Success(c, gin.H{"ok": true})
}

// MarkAllGroupWatchNotificationsRead marks all group-watch notifications as read.
// POST /api/v1/group-watch/notifications/read-all
func (h *ChannelMonitorV2Handler) MarkAllGroupWatchNotificationsRead(c *gin.Context) {
	if _, ok := requireAuthUserID(c); !ok {
		return
	}
	response.Success(c, gin.H{"ok": true, "updated": 0})
}

type apiKeyOverviewItem struct {
	ID                 int64   `json:"id"`
	Requests24h        int64   `json:"requests_24h"`
	Cost24h            float64 `json:"cost_24h"`
	Status             string  `json:"status"`
	Quota              float64 `json:"quota"`
	QuotaUsed          float64 `json:"quota_used"`
	CurrentConcurrency int     `json:"current_concurrency"`
}

// OverviewHandler returns overview counts and per-key 24h metrics for the user's API keys.
// GET /api/v1/keys/overview
func (h *APIKeyHandler) OverviewHandler(usageHandler *UsageHandler) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := requireAuthUserID(c)
		if !ok {
			return
		}
		if h == nil || h.apiKeyService == nil {
			response.InternalError(c, "API key service is not configured")
			return
		}

		keys, result, err := h.apiKeyService.List(
			c.Request.Context(),
			userID,
			pagination.PaginationParams{Page: 1, PageSize: 1000, SortBy: "created_at", SortOrder: "desc"},
			service.APIKeyListFilters{},
		)
		if err != nil {
			response.ErrorFrom(c, err)
			return
		}

		var activeCount, inactiveCount int64
		for i := range keys {
			if keys[i].Status == service.StatusActive {
				activeCount++
			} else {
				inactiveCount++
			}
		}
		totalCount := int64(len(keys))
		if result != nil && result.Total > totalCount {
			totalCount = result.Total
		}

		requestedIDs := parseCommaPositiveIDs(c.Query("ids"))
		requestedSet := make(map[int64]struct{}, len(requestedIDs))
		for _, id := range requestedIDs {
			requestedSet[id] = struct{}{}
		}

		items := make([]apiKeyOverviewItem, 0, len(keys))
		itemIDs := make([]int64, 0, len(keys))
		for i := range keys {
			if len(requestedSet) > 0 {
				if _, match := requestedSet[keys[i].ID]; !match {
					continue
				}
			}
			itemIDs = append(itemIDs, keys[i].ID)
			items = append(items, apiKeyOverviewItem{
				ID:                 keys[i].ID,
				Requests24h:        0,
				Cost24h:            keys[i].Usage1d,
				Status:             keys[i].Status,
				Quota:              keys[i].Quota,
				QuotaUsed:          keys[i].QuotaUsed,
				CurrentConcurrency: keys[i].CurrentConcurrency,
			})
		}

		if usageHandler != nil && usageHandler.usageService != nil && len(itemIDs) > 0 && len(itemIDs) <= 100 {
			now := time.Now()
			if batchStats, statErr := usageHandler.usageService.GetBatchAPIKeyUsageStats(
				c.Request.Context(),
				itemIDs,
				now.Add(-24*time.Hour),
				now,
			); statErr == nil {
				for i := range items {
					if st, exists := batchStats[items[i].ID]; exists && st != nil {
						items[i].Cost24h = st.TotalActualCost
					}
				}
			}
		}

		response.Success(c, gin.H{
			"total":        totalCount,
			"active":       activeCount,
			"inactive":     inactiveCount,
			"window_hours": 24,
			"items":        items,
		})
	}
}

type apiKeyConcurrencyItem struct {
	ID                 int64 `json:"id"`
	CurrentConcurrency int   `json:"current_concurrency"`
	CurrentWaiting     int   `json:"current_waiting"`
}

// Concurrency returns real-time concurrency and queue counts for owned API keys.
// GET /api/v1/keys/concurrency
func (h *APIKeyHandler) Concurrency(c *gin.Context) {
	userID, ok := requireAuthUserID(c)
	if !ok {
		return
	}
	if h == nil || h.apiKeyService == nil {
		response.InternalError(c, "API key service is not configured")
		return
	}

	requestedIDs := parseCommaPositiveIDs(c.Query("ids"))
	keys, _, err := h.apiKeyService.List(
		c.Request.Context(),
		userID,
		pagination.PaginationParams{Page: 1, PageSize: 1000},
		service.APIKeyListFilters{},
	)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}

	byID := make(map[int64]service.APIKey, len(keys))
	for i := range keys {
		byID[keys[i].ID] = keys[i]
	}

	items := make([]apiKeyConcurrencyItem, 0, len(keys))
	if len(requestedIDs) > 0 {
		for _, id := range requestedIDs {
			if k, exists := byID[id]; exists {
				items = append(items, apiKeyConcurrencyItem{
					ID:                 k.ID,
					CurrentConcurrency: k.CurrentConcurrency,
					CurrentWaiting:     0,
				})
				continue
			}
			// Fallback to GetByID when key is outside the first 1000 listed keys.
			if k, gErr := h.apiKeyService.GetByID(c.Request.Context(), id); gErr == nil && k != nil && k.UserID == userID {
				items = append(items, apiKeyConcurrencyItem{
					ID:                 k.ID,
					CurrentConcurrency: k.CurrentConcurrency,
					CurrentWaiting:     0,
				})
			}
		}
	} else {
		for i := range keys {
			items = append(items, apiKeyConcurrencyItem{
				ID:                 keys[i].ID,
				CurrentConcurrency: keys[i].CurrentConcurrency,
				CurrentWaiting:     0,
			})
		}
	}

	response.Success(c, gin.H{"items": items})
}

type batchRotateKeysRequest struct {
	IDs []int64 `json:"ids"`
}

type batchRotateKeyResult struct {
	ID        int64  `json:"id"`
	Status    string `json:"status"`
	Key       string `json:"key,omitempty"`
	ErrorCode string `json:"error_code,omitempty"`
}

// BatchRotate regenerates secrets for multiple owned API keys.
// POST /api/v1/keys/batch-rotate
func (h *APIKeyHandler) BatchRotate(c *gin.Context) {
	userID, ok := requireAuthUserID(c)
	if !ok {
		return
	}
	if h == nil || h.apiKeyService == nil {
		response.InternalError(c, "API key service is not configured")
		return
	}

	var req batchRotateKeysRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}

	seen := make(map[int64]struct{}, len(req.IDs))
	ids := make([]int64, 0, len(req.IDs))
	for _, id := range req.IDs {
		if id <= 0 {
			continue
		}
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
	}
	if len(ids) == 0 {
		response.BadRequest(c, "ids must contain at least one positive API key ID")
		return
	}
	if len(ids) > maxBatchRotateKeys {
		response.BadRequest(c, "Too many API key IDs (maximum 100 allowed)")
		return
	}

	results := make([]batchRotateKeyResult, 0, len(ids))
	succeededCount := 0
	failedCount := 0

	for _, id := range ids {
		updated, err := h.apiKeyService.Update(c.Request.Context(), id, userID, service.UpdateAPIKeyRequest{
			RegenerateKey: true,
		})
		if err != nil {
			_, status := infraerrors.ToHTTP(err)
			errCode := strings.TrimSpace(status.Reason)
			if errCode == "" {
				errCode = "ROTATE_FAILED"
			}
			results = append(results, batchRotateKeyResult{
				ID:        id,
				Status:    "failed",
				ErrorCode: errCode,
			})
			failedCount++
			continue
		}
		results = append(results, batchRotateKeyResult{
			ID:     id,
			Status: "ok",
			Key:    updated.Key,
		})
		succeededCount++
	}

	response.Success(c, gin.H{
		"succeeded_count": succeededCount,
		"failed_count":    failedCount,
		"results":         results,
	})
}

// BlockDatacenterIPsHandler enables datacenter IP blocking preference on an owned API key.
// POST /api/v1/keys/:id/block-datacenter-ips
func (h *APIKeyHandler) BlockDatacenterIPsHandler(settingService *service.SettingService) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := requireAuthUserID(c)
		if !ok {
			return
		}
		keyID, ok := parsePositiveIDParam(c, "id", "key ID")
		if !ok {
			return
		}
		key, ok := loadOwnedAPIKey(c, h.apiKeyService, userID, keyID)
		if !ok {
			return
		}
		if err := saveJSONSetting(c.Request.Context(), settingService, userAPIKeyBlockDCKey(userID, key.ID), map[string]any{
			"blocked":    true,
			"updated_at": time.Now().UTC().Format(time.RFC3339),
		}); err != nil {
			response.ErrorFrom(c, err)
			return
		}
		response.Success(c, gin.H{
			"id":                       key.ID,
			"blocked":                  true,
			"auto_block_datacenter_ips": true,
			"updated":                  true,
		})
	}
}

type apiKeyUsageSummary struct {
	Requests    int64   `json:"requests"`
	TotalTokens int64   `json:"total_tokens"`
	Cost        float64 `json:"cost"`
	ActualCost  float64 `json:"actual_cost"`
}

// GetMyAPIKeyUsage returns usage summary and daily breakdown for an owned API key.
// GET /api/v1/user/api-keys/:id/usage
func (h *UsageHandler) GetMyAPIKeyUsage(c *gin.Context) {
	userID, ok := requireAuthUserID(c)
	if !ok {
		return
	}
	apiKeyID, ok := parsePositiveIDParam(c, "id", "API key ID")
	if !ok {
		return
	}
	if h == nil || h.apiKeyService == nil || h.usageService == nil {
		response.InternalError(c, "Usage service is not configured")
		return
	}

	apiKey, err := h.apiKeyService.GetByID(c.Request.Context(), apiKeyID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	if apiKey == nil || apiKey.UserID != userID {
		response.Forbidden(c, "Not authorized to access this API key's usage")
		return
	}

	userTZ := c.Query("timezone")
	startStr := strings.TrimSpace(c.Query("start_date"))
	endStr := strings.TrimSpace(c.Query("end_date"))

	var startTime, endTime time.Time
	if startStr != "" && endStr != "" {
		parsedStart, err := timezone.ParseInUserLocation("2006-01-02", startStr, userTZ)
		if err != nil {
			response.BadRequest(c, "Invalid start_date format, expected YYYY-MM-DD")
			return
		}
		parsedEnd, err := timezone.ParseInUserLocation("2006-01-02", endStr, userTZ)
		if err != nil {
			response.BadRequest(c, "Invalid end_date format, expected YYYY-MM-DD")
			return
		}
		if parsedEnd.Before(parsedStart) {
			response.BadRequest(c, "end_date must not be earlier than start_date")
			return
		}
		startTime = timezone.StartOfDayInUserLocation(parsedStart, userTZ)
		endTime = timezone.StartOfDayInUserLocation(parsedEnd.AddDate(0, 0, 1), userTZ)
	} else {
		days := 1
		if rawDays := strings.TrimSpace(c.Query("days")); rawDays != "" {
			parsedDays, ok := parseAPIKeyDailyUsageDays(rawDays)
			if !ok {
				response.BadRequest(c, "Invalid days, allowed range is 1-90")
				return
			}
			days = parsedDays
		}
		startTime, endTime = apiKeyDailyUsageRange(days, userTZ)
	}

	items, err := h.usageService.GetAPIKeyDailyUsage(c.Request.Context(), userID, apiKeyID, startTime, endTime)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	if items == nil {
		items = []usagestats.APIKeyDailyUsagePoint{}
	}

	var rangeSummary apiKeyUsageSummary
	for i := range items {
		rangeSummary.Requests += items[i].Requests
		rangeSummary.TotalTokens += items[i].TotalTokens
		rangeSummary.Cost += items[i].Cost
		rangeSummary.ActualCost += items[i].ActualCost
	}

	todayStart, todayEnd := apiKeyDailyUsageRange(1, userTZ)
	todayPoints, err := h.usageService.GetAPIKeyDailyUsage(c.Request.Context(), userID, apiKeyID, todayStart, todayEnd)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	var todaySummary apiKeyUsageSummary
	for i := range todayPoints {
		todaySummary.Requests += todayPoints[i].Requests
		todaySummary.TotalTokens += todayPoints[i].TotalTokens
		todaySummary.Cost += todayPoints[i].Cost
		todaySummary.ActualCost += todayPoints[i].ActualCost
	}

	response.Success(c, gin.H{
		"start_date": startTime.Format("2006-01-02"),
		"end_date":   endTime.AddDate(0, 0, -1).Format("2006-01-02"),
		"today":      todaySummary,
		"range":      rangeSummary,
		"items":      items,
	})
}

// GetTwoFactorPolicyHandler returns the user's 2FA / step-up policy.
// GET /api/v1/user/2fa/policy
func (h *UserHandler) GetTwoFactorPolicyHandler(settingService *service.SettingService) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := requireAuthUserID(c)
		if !ok {
			return
		}
		if h == nil || h.userService == nil {
			response.InternalError(c, "User service is not configured")
			return
		}

		user, err := h.userService.GetByID(c.Request.Context(), userID)
		if err != nil {
			response.ErrorFrom(c, err)
			return
		}

		totpFeature := settingService != nil && settingService.IsTotpEnabled(c.Request.Context())
		passkeyFeature := false
		if settingService != nil {
			if enabled, pkErr := settingService.PasskeyEnabled(c.Request.Context()); pkErr == nil {
				passkeyFeature = enabled
			}
		}
		stepUpEnabled := settingService != nil && settingService.IsStepUpEnabled(c.Request.Context())

		requiredFactors := make([]string, 0, 1)
		if user.TotpEnabled {
			requiredFactors = append(requiredFactors, "totp")
		}

		response.Success(c, gin.H{
			"feature_enabled":  totpFeature,
			"totp_enabled":     user.TotpEnabled,
			"passkey_enabled":  passkeyFeature,
			"step_up_enabled":  stepUpEnabled,
			"step_up_mode":     "any",
			"required_factors": requiredFactors,
		})
	}
}

// GetIPWhitelistAssist returns the caller's detected client IP for whitelist editing.
// GET /api/v1/user/ip-whitelist-assist
func (h *UserHandler) GetIPWhitelistAssist(c *gin.Context) {
	if _, ok := requireAuthUserID(c); !ok {
		return
	}
	clientIP := strings.TrimSpace(ip.GetClientIP(c))
	response.Success(c, gin.H{
		"current_ip": clientIP,
		"current_geo": gin.H{
			"country": "",
			"region":  "",
			"city":    "",
			"isp":     "",
			"hosting": false,
		},
		"recent_ips": []any{},
	})
}

type keyRotationRiskAckRecord struct {
	Acknowledged bool   `json:"acknowledged"`
	ExpiresAt    string `json:"expires_at,omitempty"`
}

// GetKeyRotationGateHandler returns whether the user is gated by mandatory key rotation.
// GET /api/v1/user/key-rotation-gate
func (h *UserHandler) GetKeyRotationGateHandler(settingService *service.SettingService) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := requireAuthUserID(c)
		if !ok {
			return
		}
		var ackExpiresAt *string
		if rec, found, err := loadJSONSetting[keyRotationRiskAckRecord](c.Request.Context(), settingService, userKeyRotationRiskAckKey(userID)); err == nil && found && rec.ExpiresAt != "" {
			if parsed, parseErr := time.Parse(time.RFC3339, rec.ExpiresAt); parseErr == nil && time.Now().Before(parsed) {
				exp := rec.ExpiresAt
				ackExpiresAt = &exp
			}
		}
		response.Success(c, gin.H{
			"blocked":             false,
			"required":            false,
			"remediation_path":    "/keys",
			"active_key_count":    0,
			"pending_key_count":   0,
			"risk_ack_enabled":    false,
			"risk_ack_expires_at": ackExpiresAt,
		})
	}
}

// AcknowledgeKeyRotationRiskHandler records a user acknowledgement for key rotation risk.
// POST /api/v1/user/security/key-rotation-risk-ack
func (h *UserHandler) AcknowledgeKeyRotationRiskHandler(settingService *service.SettingService) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := requireAuthUserID(c)
		if !ok {
			return
		}
		expiresAt := time.Now().UTC().Add(24 * time.Hour).Format(time.RFC3339)
		if err := saveJSONSetting(c.Request.Context(), settingService, userKeyRotationRiskAckKey(userID), keyRotationRiskAckRecord{
			Acknowledged: true,
			ExpiresAt:    expiresAt,
		}); err != nil {
			response.ErrorFrom(c, err)
			return
		}
		response.Success(c, gin.H{
			"acknowledged":        true,
			"blocked":             false,
			"required":            false,
			"risk_ack_expires_at": expiresAt,
		})
	}
}

// GetSecuritySummary returns the user's API security restriction summary.
// GET /api/v1/user/security/summary
func (h *UserHandler) GetSecuritySummary(c *gin.Context) {
	if _, ok := requireAuthUserID(c); !ok {
		return
	}
	response.Success(c, gin.H{
		"restricted":   false,
		"observe_only": false,
		"threshold":    0,
		"states":       []any{},
	})
}

// GetSecurityEvents returns paginated user security events.
// GET /api/v1/user/security/events
func (h *UserHandler) GetSecurityEvents(c *gin.Context) {
	if _, ok := requireAuthUserID(c); !ok {
		return
	}
	response.Success(c, gin.H{
		"items": []any{},
		"total": 0,
	})
}

type apiKeyCreateVerificationRequest struct {
	Mode string `json:"mode" binding:"required"`
}

// UpdateAPIKeyCreateVerificationHandler updates user API-key creation verification preference.
// PUT /api/v1/user/security/api-key-create-verification
func (h *UserHandler) UpdateAPIKeyCreateVerificationHandler(settingService *service.SettingService) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := requireAuthUserID(c)
		if !ok {
			return
		}
		if h == nil || h.userService == nil {
			response.InternalError(c, "User service is not configured")
			return
		}

		var req apiKeyCreateVerificationRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			response.BadRequest(c, "Invalid request: "+err.Error())
			return
		}
		mode := strings.ToLower(strings.TrimSpace(req.Mode))
		if mode != "on" && mode != "off" && mode != "auto" {
			response.BadRequest(c, "mode must be one of: on, off, auto")
			return
		}

		if err := saveJSONSetting(c.Request.Context(), settingService, userAPIKeyCreateVerificationKey(userID), map[string]string{
			"mode": mode,
		}); err != nil {
			response.ErrorFrom(c, err)
			return
		}

		user, err := h.userService.GetByID(c.Request.Context(), userID)
		if err != nil {
			response.ErrorFrom(c, err)
			return
		}

		hasPassword := strings.TrimSpace(user.PasswordHash) != ""
		hasTOTP := user.TotpEnabled
		methods := make([]string, 0, 2)
		if hasTOTP {
			methods = append(methods, "totp")
		}
		if hasPassword {
			methods = append(methods, "password")
		}
		preferred := ""
		if len(methods) > 0 {
			preferred = methods[0]
		}
		required := mode == "on"

		response.Success(c, SecurityVerificationFactorsResponse{
			AvailableMethods:                  methods,
			Required:                          required,
			CreateVerificationRequired:        required,
			CreateVerificationDefaultRequired: false,
			CreateVerificationConfigurable:    settingService != nil,
			PasswordAvailable:                 hasPassword,
			TotpEnabled:                       hasTOTP,
			PasskeyCount:                      0,
			Preferred:                         preferred,
			SealAvailable:                     settingService != nil,
		})
	}
}

type secretSealKDF struct {
	Algo       string `json:"algo" binding:"required"`
	Iterations int    `json:"iterations" binding:"required"`
	Salt       string `json:"salt" binding:"required"`
}

type storedSecretSeal struct {
	Version int           `json:"version" binding:"required"`
	KDF     secretSealKDF `json:"kdf" binding:"required"`
	Sealed  string        `json:"sealed" binding:"required"`
}

type putSecretSealRequest struct {
	Version    int           `json:"version" binding:"required"`
	KDF        secretSealKDF `json:"kdf" binding:"required"`
	Sealed     string        `json:"sealed" binding:"required"`
	Password   string        `json:"password"`
	AuthFactor string        `json:"auth_factor"`
}

// PutSecretSealHandler stores an encrypted client-sealed secret for an owned API key.
// PUT /api/v1/user/api-keys/:id/secret-seal
func (h *APIKeyHandler) PutSecretSealHandler(settingService *service.SettingService) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := requireAuthUserID(c)
		if !ok {
			return
		}
		keyID, ok := parsePositiveIDParam(c, "id", "key ID")
		if !ok {
			return
		}
		if _, ok := loadOwnedAPIKey(c, h.apiKeyService, userID, keyID); !ok {
			return
		}

		var req putSecretSealRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			response.BadRequest(c, "Invalid secret seal payload: "+err.Error())
			return
		}
		if req.Version != 1 || req.KDF.Iterations <= 0 || strings.TrimSpace(req.Sealed) == "" {
			response.BadRequest(c, "Invalid secret seal parameters")
			return
		}

		seal := storedSecretSeal{
			Version: req.Version,
			KDF:     req.KDF,
			Sealed:  req.Sealed,
		}
		if err := saveJSONSetting(c.Request.Context(), settingService, userAPIKeySecretSealKey(userID, keyID), seal); err != nil {
			response.ErrorFrom(c, err)
			return
		}
		response.Success(c, gin.H{
			"api_key_id": keyID,
			"sealed":     true,
		})
	}
}

// GetSecretSealHandler retrieves the encrypted secret seal for an owned API key.
// GET /api/v1/user/api-keys/:id/secret-seal
func (h *APIKeyHandler) GetSecretSealHandler(settingService *service.SettingService) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := requireAuthUserID(c)
		if !ok {
			return
		}
		keyID, ok := parsePositiveIDParam(c, "id", "key ID")
		if !ok {
			return
		}
		if _, ok := loadOwnedAPIKey(c, h.apiKeyService, userID, keyID); !ok {
			return
		}

		grant := strings.TrimSpace(c.GetHeader("X-Reveal-Grant"))
		if !validateRevealGrant(grant, userID, keyID) {
			response.Unauthorized(c, "Valid X-Reveal-Grant header is required")
			return
		}

		seal, found, err := loadJSONSetting[storedSecretSeal](c.Request.Context(), settingService, userAPIKeySecretSealKey(userID, keyID))
		if err != nil {
			response.ErrorFrom(c, err)
			return
		}
		if !found || strings.TrimSpace(seal.Sealed) == "" {
			response.ErrorFrom(c, infraerrors.NotFound("API_KEY_SECRET_NOT_FOUND", "sealed secret not found"))
			return
		}

		response.Success(c, seal)
	}
}

// DeleteSecretSealHandler deletes the stored secret seal for an owned API key.
// DELETE /api/v1/user/api-keys/:id/secret-seal
func (h *APIKeyHandler) DeleteSecretSealHandler(settingService *service.SettingService) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := requireAuthUserID(c)
		if !ok {
			return
		}
		keyID, ok := parsePositiveIDParam(c, "id", "key ID")
		if !ok {
			return
		}
		if _, ok := loadOwnedAPIKey(c, h.apiKeyService, userID, keyID); !ok {
			return
		}
		if settingService != nil {
			if err := settingService.DeleteRawSetting(c.Request.Context(), userAPIKeySecretSealKey(userID, keyID)); err != nil {
				response.ErrorFrom(c, err)
				return
			}
		}
		response.Success(c, gin.H{
			"api_key_id": keyID,
			"deleted":    true,
		})
	}
}

type revealAuthorizeRequest struct {
	Password string `json:"password"`
}

// RevealAuthorizeHandler validates user credentials when provided and issues a short-lived reveal grant.
// POST /api/v1/user/api-keys/:id/reveal-authorize
func (h *APIKeyHandler) RevealAuthorizeHandler(userHandler *UserHandler) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := requireAuthUserID(c)
		if !ok {
			return
		}
		keyID, ok := parsePositiveIDParam(c, "id", "key ID")
		if !ok {
			return
		}
		if _, ok := loadOwnedAPIKey(c, h.apiKeyService, userID, keyID); !ok {
			return
		}

		var req revealAuthorizeRequest
		_ = c.ShouldBindJSON(&req)
		if req.Password != "" && userHandler != nil && userHandler.userService != nil {
			user, err := userHandler.userService.GetByID(c.Request.Context(), userID)
			if err != nil {
				response.ErrorFrom(c, err)
				return
			}
			if user.PasswordHash != "" && !user.CheckPassword(req.Password) {
				response.ErrorFrom(c, infraerrors.Unauthorized("VERIFY_PASSWORD_INVALID", "invalid password"))
				return
			}
		}

		grant, err := issueRevealGrant(userID, keyID)
		if err != nil {
			response.InternalError(c, "Failed to issue reveal grant")
			return
		}
		response.Success(c, gin.H{
			"grant":      grant,
			"expires_in": int(revealGrantTTL.Seconds()),
		})
	}
}

type userAffCodeRecord struct {
	ID             int64   `json:"id"`
	Code           string  `json:"code"`
	CreatedByAdmin bool    `json:"created_by_admin"`
	InviteCount    int     `json:"invite_count"`
	RebateAmount   float64 `json:"rebate_amount"`
	Retired        bool    `json:"retired"`
	CreatedAt      string  `json:"created_at"`
}

type createAffCodeRequest struct {
	Code string `json:"code" binding:"required"`
}

// CreateAffiliateCodeHandler creates a custom affiliate referral code for the current user.
// POST /api/v1/user/aff/codes
func (h *UserHandler) CreateAffiliateCodeHandler(settingService *service.SettingService) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := requireAuthUserID(c)
		if !ok {
			return
		}
		var req createAffCodeRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			response.BadRequest(c, "Invalid request: "+err.Error())
			return
		}
		code := strings.ToUpper(strings.TrimSpace(req.Code))
		if !affCustomCodePattern.MatchString(code) {
			response.ErrorFrom(c, infraerrors.BadRequest("AFFILIATE_CODE_INVALID", "invalid affiliate code format"))
			return
		}

		codes, _, err := loadJSONSetting[[]userAffCodeRecord](c.Request.Context(), settingService, userAffCodesKey(userID))
		if err != nil {
			response.ErrorFrom(c, err)
			return
		}
		activeCount := 0
		var maxID int64
		for i := range codes {
			if codes[i].ID > maxID {
				maxID = codes[i].ID
			}
			if !codes[i].Retired {
				activeCount++
				if codes[i].Code == code {
					response.ErrorFrom(c, infraerrors.Conflict("AFFILIATE_CODE_TAKEN", "affiliate code already exists"))
					return
				}
			}
		}
		if activeCount >= maxUserAffCustomCodes {
			response.ErrorFrom(c, infraerrors.BadRequest("AFFILIATE_CODE_LIMIT_REACHED", "maximum custom affiliate codes reached"))
			return
		}

		if h != nil && h.affiliateService != nil {
			if err := h.affiliateService.AdminUpdateUserAffCode(c.Request.Context(), userID, code); err != nil {
				if !errors.Is(err, service.ErrAffiliateProfileNotFound) {
					response.ErrorFrom(c, err)
					return
				}
			}
		}

		entry := userAffCodeRecord{
			ID:           maxID + 1,
			Code:         code,
			InviteCount:  0,
			RebateAmount: 0,
			Retired:      false,
			CreatedAt:    time.Now().UTC().Format(time.RFC3339),
		}
		codes = append(codes, entry)
		if err := saveJSONSetting(c.Request.Context(), settingService, userAffCodesKey(userID), codes); err != nil {
			response.ErrorFrom(c, err)
			return
		}

		response.Success(c, entry)
	}
}

// DeleteAffiliateCodeHandler deletes or retires a user's custom affiliate code.
// DELETE /api/v1/user/aff/codes/:id
func (h *UserHandler) DeleteAffiliateCodeHandler(settingService *service.SettingService) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := requireAuthUserID(c)
		if !ok {
			return
		}
		rawID := strings.TrimSpace(c.Param("id"))
		if rawID == "" {
			response.BadRequest(c, "Invalid affiliate code ID")
			return
		}
		parsedID, parseErr := strconv.ParseInt(rawID, 10, 64)

		codes, _, err := loadJSONSetting[[]userAffCodeRecord](c.Request.Context(), settingService, userAffCodesKey(userID))
		if err != nil {
			response.ErrorFrom(c, err)
			return
		}

		removed := false
		kept := make([]userAffCodeRecord, 0, len(codes))
		for i := range codes {
			matchID := parseErr == nil && parsedID > 0 && codes[i].ID == parsedID
			matchCode := strings.EqualFold(codes[i].Code, rawID)
			if matchID || matchCode {
				removed = true
				continue
			}
			kept = append(kept, codes[i])
		}
		if !removed && len(codes) > 0 {
			response.NotFound(c, "Affiliate code not found")
			return
		}
		if err := saveJSONSetting(c.Request.Context(), settingService, userAffCodesKey(userID), kept); err != nil {
			response.ErrorFrom(c, err)
			return
		}
		response.Success(c, gin.H{"deleted": true})
	}
}

// GetSubsiteApplication returns a disabled subsite application probe payload.
// GET /api/v1/user/subsite-application
func (h *UserHandler) GetSubsiteApplication(c *gin.Context) {
	if _, ok := requireAuthUserID(c); !ok {
		return
	}
	response.Success(c, gin.H{
		"enabled":         false,
		"has_application": false,
		"owns_subsite":    false,
		"application":     nil,
	})
}

// GetSubsiteAdminOverview returns a disabled subsite admin overview probe payload.
// GET /api/v1/subsite-admin/overview
func (h *UserHandler) GetSubsiteAdminOverview(c *gin.Context) {
	if _, ok := requireAuthUserID(c); !ok {
		return
	}
	response.Success(c, gin.H{
		"enabled":     false,
		"has_subsite": false,
		"subsite":     nil,
	})
}
