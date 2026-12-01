//go:build unit

package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/handler"
	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/Wei-Shaw/sub2api/internal/pkg/usagestats"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/server/routes"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
)

type compatSettingRepoStub struct {
	mu     sync.RWMutex
	values map[string]string
}

func newCompatSettingRepoStub(initial map[string]string) *compatSettingRepoStub {
	cp := make(map[string]string, len(initial))
	for k, v := range initial {
		cp[k] = v
	}
	return &compatSettingRepoStub{values: cp}
}

func (s *compatSettingRepoStub) Get(_ context.Context, key string) (*service.Setting, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	val, ok := s.values[key]
	if !ok {
		return nil, service.ErrSettingNotFound
	}
	return &service.Setting{Key: key, Value: val}, nil
}

func (s *compatSettingRepoStub) GetValue(_ context.Context, key string) (string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	val, ok := s.values[key]
	if !ok {
		return "", service.ErrSettingNotFound
	}
	return val, nil
}

func (s *compatSettingRepoStub) Set(_ context.Context, key, value string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.values[key] = value
	return nil
}

func (s *compatSettingRepoStub) GetMultiple(_ context.Context, keys []string) (map[string]string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make(map[string]string, len(keys))
	for _, k := range keys {
		if v, ok := s.values[k]; ok {
			out[k] = v
		}
	}
	return out, nil
}

func (s *compatSettingRepoStub) SetMultiple(_ context.Context, settings map[string]string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for k, v := range settings {
		s.values[k] = v
	}
	return nil
}

func (s *compatSettingRepoStub) GetAll(_ context.Context) (map[string]string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make(map[string]string, len(s.values))
	for k, v := range s.values {
		out[k] = v
	}
	return out, nil
}

func (s *compatSettingRepoStub) Delete(_ context.Context, key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.values[key]; !ok {
		return service.ErrSettingNotFound
	}
	delete(s.values, key)
	return nil
}

type compatUserRepoStub struct {
	service.UserRepository
	user *service.User
}

func (s *compatUserRepoStub) GetByID(_ context.Context, id int64) (*service.User, error) {
	if s.user == nil || s.user.ID != id {
		return nil, service.ErrUserNotFound
	}
	clone := *s.user
	return &clone, nil
}

func (s *compatUserRepoStub) GetUserAvatar(context.Context, int64) (*service.UserAvatar, error) {
	return nil, nil
}

type compatAPIKeyRepoStub struct {
	service.APIKeyRepository
	mu   sync.RWMutex
	keys map[int64]*service.APIKey
}

func newCompatAPIKeyRepoStub(items ...*service.APIKey) *compatAPIKeyRepoStub {
	m := make(map[int64]*service.APIKey, len(items))
	for _, k := range items {
		clone := *k
		m[k.ID] = &clone
	}
	return &compatAPIKeyRepoStub{keys: m}
}

func (s *compatAPIKeyRepoStub) GetByID(_ context.Context, id int64) (*service.APIKey, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	k, ok := s.keys[id]
	if !ok {
		return nil, service.ErrAPIKeyNotFound
	}
	clone := *k
	return &clone, nil
}

func (s *compatAPIKeyRepoStub) Update(_ context.Context, key *service.APIKey, _ service.APIKeyUpdateFields) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	clone := *key
	s.keys[key.ID] = &clone
	return nil
}

func (s *compatAPIKeyRepoStub) ListByUserID(_ context.Context, userID int64, _ pagination.PaginationParams, _ service.APIKeyListFilters) ([]service.APIKey, *pagination.PaginationResult, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]service.APIKey, 0)
	for _, k := range s.keys {
		if k.UserID == userID {
			out = append(out, *k)
		}
	}
	return out, &pagination.PaginationResult{Total: int64(len(out)), Page: 1, PageSize: 1000, Pages: 1}, nil
}

type compatAnnouncementRepoStub struct {
	service.AnnouncementRepository
	items []service.Announcement
}

func (s *compatAnnouncementRepoStub) ListActive(_ context.Context, _ time.Time) ([]service.Announcement, error) {
	out := make([]service.Announcement, len(s.items))
	copy(out, s.items)
	return out, nil
}

type compatAnnouncementReadRepoStub struct {
	service.AnnouncementReadRepository
	readMap map[int64]time.Time
}

func (s *compatAnnouncementReadRepoStub) GetReadMapByUser(_ context.Context, _ int64, ids []int64) (map[int64]time.Time, error) {
	out := make(map[int64]time.Time)
	for _, id := range ids {
		if t, ok := s.readMap[id]; ok {
			out[id] = t
		}
	}
	return out, nil
}

type compatUserSubRepoStub struct {
	service.UserSubscriptionRepository
}

func (s *compatUserSubRepoStub) ListActiveByUserID(_ context.Context, _ int64) ([]service.UserSubscription, error) {
	return nil, nil
}

type compatUsageRepoStub struct {
	service.UsageLogRepository
	trend []usagestats.TrendDataPoint
	batch map[int64]*usagestats.BatchAPIKeyUsageStats
}

func (s *compatUsageRepoStub) GetUsageTrendWithFilters(
	_ context.Context,
	_, _ time.Time,
	_ string,
	_, _, _, _ int64,
	_ string,
	_ *int16,
	_ *bool,
	_ *int8,
) ([]usagestats.TrendDataPoint, error) {
	return s.trend, nil
}

func (s *compatUsageRepoStub) GetBatchAPIKeyUsageStats(_ context.Context, _ []int64, _, _ time.Time) (map[int64]*usagestats.BatchAPIKeyUsageStats, error) {
	return s.batch, nil
}

func setupV2419TestRouter(t *testing.T) (*gin.Engine, *compatSettingRepoStub) {
	t.Helper()
	gin.SetMode(gin.TestMode)

	pwHash, err := bcrypt.GenerateFromPassword([]byte("secret-pass-123"), bcrypt.MinCost)
	require.NoError(t, err)

	settingRepo := newCompatSettingRepoStub(map[string]string{
		service.SettingKeyChannelMonitorEnabled: "true",
		service.SettingKeyChannelMonitorMode:    "v2",
		service.SettingKeyTotpEnabled:           "true",
		service.SettingKeyPasskeyEnabled:        "true",
		service.SettingKeyStepUpEnabled:         "true",
	})
	settingSvc := service.NewSettingService(settingRepo, &config.Config{})

	userRepo := &compatUserRepoStub{
		user: &service.User{
			ID:           7,
			Email:        "user7@example.com",
			PasswordHash: string(pwHash),
			TotpEnabled:  true,
			Status:       service.StatusActive,
		},
	}
	userSvc := service.NewUserService(userRepo, nil, nil, nil)

	apiKeyRepo := newCompatAPIKeyRepoStub(
		&service.APIKey{
			ID:     1,
			UserID: 7,
			Key:    "sk-old-1",
			Name:   "Primary",
			Status: service.StatusActive,
		},
		&service.APIKey{
			ID:     2,
			UserID: 7,
			Key:    "sk-old-2",
			Name:   "Inactive",
			Status: service.StatusDisabled,
		},
		&service.APIKey{
			ID:     99,
			UserID: 8,
			Key:    "sk-other-user",
			Name:   "Foreign",
			Status: service.StatusActive,
		},
	)
	apiKeySvc := service.NewAPIKeyService(apiKeyRepo, userRepo, nil, nil, nil, nil, &config.Config{})

	now := time.Now()
	annSvc := service.NewAnnouncementService(
		&compatAnnouncementRepoStub{
			items: []service.Announcement{
				{ID: 101, Title: "Unread Popup", Content: "Popup body", Status: service.AnnouncementStatusActive, NotifyMode: "popup", CreatedAt: now, UpdatedAt: now},
				{ID: 102, Title: "Read Silent", Content: "Silent body", Status: service.AnnouncementStatusActive, NotifyMode: "silent", CreatedAt: now, UpdatedAt: now},
			},
		},
		&compatAnnouncementReadRepoStub{readMap: map[int64]time.Time{102: now}},
		userRepo,
		&compatUserSubRepoStub{},
	)

	usageRepo := &compatUsageRepoStub{
		trend: []usagestats.TrendDataPoint{
			{Date: now.Format("2006-01-02"), Requests: 4, TotalTokens: 1200, Cost: 0.5, ActualCost: 0.4},
		},
		batch: map[int64]*usagestats.BatchAPIKeyUsageStats{
			1: {APIKeyID: 1, TodayActualCost: 0.4, TotalActualCost: 0.4},
			2: {APIKeyID: 2, TodayActualCost: 0, TotalActualCost: 0},
		},
	}
	usageSvc := service.NewUsageService(usageRepo, nil, nil, nil)

	r := gin.New()
	jwtAuth := middleware.JWTAuthMiddleware(func(c *gin.Context) {
		c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: 7})
		c.Set(string(middleware.ContextKeyUserRole), service.RoleUser)
		c.Next()
	})
	auditLog := middleware.AuditLogMiddleware(func(c *gin.Context) { c.Next() })

	require.NotPanics(t, func() {
		routes.RegisterUserRoutes(r.Group("/api/v1"), &handler.Handlers{
			User:             handler.NewUserHandler(userSvc, nil, nil, nil, nil, nil),
			APIKey:           handler.NewAPIKeyHandler(apiKeySvc),
			Usage:            handler.NewUsageHandler(usageSvc, apiKeySvc, nil, settingSvc, nil),
			Announcement:     handler.NewAnnouncementHandler(annSvc),
			ChannelMonitorV2: handler.NewChannelMonitorV2Handler(nil, apiKeySvc),
		}, jwtAuth, auditLog, settingSvc, nil)
	})

	return r, settingRepo
}

func doJSONRequest(t *testing.T, r *gin.Engine, method, path string, body any, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		require.NoError(t, json.NewEncoder(&buf).Encode(body))
	}
	req := httptest.NewRequest(method, path, &buf)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestUserV2419Compat_AnnouncementsAndGroupWatchAndQuality(t *testing.T) {
	r, _ := setupV2419TestRouter(t)

	// Announcements summary
	w := doJSONRequest(t, r, http.MethodGet, "/api/v1/announcements/summary", nil, nil)
	require.Equal(t, http.StatusOK, w.Code)
	var annSummary struct {
		Code int `json:"code"`
		Data struct {
			Total     int  `json:"total"`
			Unread    int  `json:"unread"`
			HasUnread bool `json:"has_unread"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &annSummary))
	require.Equal(t, 2, annSummary.Data.Total)
	require.Equal(t, 1, annSummary.Data.Unread)
	require.True(t, annSummary.Data.HasUnread)

	// Announcements popups
	w = doJSONRequest(t, r, http.MethodGet, "/api/v1/announcements/popups", nil, nil)
	require.Equal(t, http.StatusOK, w.Code)
	var popupsResp struct {
		Data []struct {
			ID         int64  `json:"id"`
			NotifyMode string `json:"notify_mode"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &popupsResp))
	require.Len(t, popupsResp.Data, 1)
	require.Equal(t, int64(101), popupsResp.Data[0].ID)

	// Announcement detail
	w = doJSONRequest(t, r, http.MethodGet, "/api/v1/announcements/item/101", nil, nil)
	require.Equal(t, http.StatusOK, w.Code)
	wNotFound := doJSONRequest(t, r, http.MethodGet, "/api/v1/announcements/item/999", nil, nil)
	require.Equal(t, http.StatusNotFound, wNotFound.Code)

	// Group-watch subscriptions round-trip
	w = doJSONRequest(t, r, http.MethodGet, "/api/v1/group-watch/subscriptions", nil, nil)
	require.Equal(t, http.StatusOK, w.Code)
	require.Contains(t, w.Body.String(), `"group_ids":[]`)

	w = doJSONRequest(t, r, http.MethodPut, "/api/v1/group-watch/subscriptions/12", nil, nil)
	require.Equal(t, http.StatusOK, w.Code)
	w = doJSONRequest(t, r, http.MethodPut, "/api/v1/group-watch/subscriptions/5", nil, nil)
	require.Equal(t, http.StatusOK, w.Code)

	w = doJSONRequest(t, r, http.MethodGet, "/api/v1/group-watch/subscriptions", nil, nil)
	require.Equal(t, http.StatusOK, w.Code)
	var subsResp struct {
		Data struct {
			GroupIDs []int64 `json:"group_ids"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &subsResp))
	require.Equal(t, []int64{5, 12}, subsResp.Data.GroupIDs)

	w = doJSONRequest(t, r, http.MethodDelete, "/api/v1/group-watch/subscriptions/5", nil, nil)
	require.Equal(t, http.StatusOK, w.Code)
	w = doJSONRequest(t, r, http.MethodGet, "/api/v1/group-watch/subscriptions", nil, nil)
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &subsResp))
	require.Equal(t, []int64{12}, subsResp.Data.GroupIDs)

	// Group-watch notifications & quality-events
	w = doJSONRequest(t, r, http.MethodGet, "/api/v1/group-watch/notifications/summary", nil, nil)
	require.Equal(t, http.StatusOK, w.Code)
	require.Contains(t, w.Body.String(), `"unread":0`)

	w = doJSONRequest(t, r, http.MethodGet, "/api/v1/group-watch/notifications", nil, nil)
	require.Equal(t, http.StatusOK, w.Code)
	require.Contains(t, w.Body.String(), `"data":[]`)

	w = doJSONRequest(t, r, http.MethodPost, "/api/v1/group-watch/notifications/1/read", nil, nil)
	require.Equal(t, http.StatusOK, w.Code)
	w = doJSONRequest(t, r, http.MethodPost, "/api/v1/group-watch/notifications/read-all", nil, nil)
	require.Equal(t, http.StatusOK, w.Code)

	w = doJSONRequest(t, r, http.MethodGet, "/api/v1/channel-monitor-v2/quality-events?limit=30", nil, nil)
	require.Equal(t, http.StatusOK, w.Code)
	require.Contains(t, w.Body.String(), `"events":[]`)
	require.Contains(t, w.Body.String(), `"items":[]`)

	w = doJSONRequest(t, r, http.MethodGet, "/api/v1/channel-monitor-v2/quality-events/evt-1/artwork", nil, nil)
	require.Equal(t, http.StatusOK, w.Code)
	require.Contains(t, w.Body.String(), `"response_text":""`)
}

func TestUserV2419Compat_KeysSecurityAffAndSubsiteProbes(t *testing.T) {
	r, _ := setupV2419TestRouter(t)

	// Keys overview
	w := doJSONRequest(t, r, http.MethodGet, "/api/v1/keys/overview?ids=1,2", nil, nil)
	require.Equal(t, http.StatusOK, w.Code)
	var overviewResp struct {
		Data struct {
			Total       int64 `json:"total"`
			Active      int64 `json:"active"`
			Inactive    int64 `json:"inactive"`
			WindowHours int   `json:"window_hours"`
			Items       []struct {
				ID      int64   `json:"id"`
				Cost24h float64 `json:"cost_24h"`
			} `json:"items"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &overviewResp))
	require.Equal(t, int64(2), overviewResp.Data.Total)
	require.Equal(t, int64(1), overviewResp.Data.Active)
	require.Equal(t, int64(1), overviewResp.Data.Inactive)
	require.Equal(t, 24, overviewResp.Data.WindowHours)
	require.Len(t, overviewResp.Data.Items, 2)

	// Keys concurrency
	w = doJSONRequest(t, r, http.MethodGet, "/api/v1/keys/concurrency?ids=1,2,99", nil, nil)
	require.Equal(t, http.StatusOK, w.Code)
	var concResp struct {
		Data struct {
			Items []struct {
				ID             int64 `json:"id"`
				CurrentWaiting int   `json:"current_waiting"`
			} `json:"items"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &concResp))
	require.Len(t, concResp.Data.Items, 2) // key 99 belongs to user 8 and must not leak

	// Batch rotate (1 owned, 99 foreign)
	w = doJSONRequest(t, r, http.MethodPost, "/api/v1/keys/batch-rotate", map[string]any{"ids": []int64{1, 99}}, nil)
	require.Equal(t, http.StatusOK, w.Code)
	var rotateResp struct {
		Data struct {
			SucceededCount int `json:"succeeded_count"`
			FailedCount    int `json:"failed_count"`
			Results        []struct {
				ID     int64  `json:"id"`
				Status string `json:"status"`
				Key    string `json:"key"`
			} `json:"results"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &rotateResp))
	require.Equal(t, 1, rotateResp.Data.SucceededCount)
	require.Equal(t, 1, rotateResp.Data.FailedCount)
	require.Equal(t, "ok", rotateResp.Data.Results[0].Status)
	require.NotEqual(t, "sk-old-1", rotateResp.Data.Results[0].Key)
	require.Equal(t, "failed", rotateResp.Data.Results[1].Status)

	// Block datacenter IPs
	w = doJSONRequest(t, r, http.MethodPost, "/api/v1/keys/1/block-datacenter-ips", nil, nil)
	require.Equal(t, http.StatusOK, w.Code)
	require.Contains(t, w.Body.String(), `"blocked":true`)

	// Per-key usage
	w = doJSONRequest(t, r, http.MethodGet, "/api/v1/user/api-keys/1/usage?days=7", nil, nil)
	require.Equal(t, http.StatusOK, w.Code)
	var usageResp struct {
		Data struct {
			StartDate string `json:"start_date"`
			EndDate   string `json:"end_date"`
			Today     struct {
				Requests int64 `json:"requests"`
			} `json:"today"`
			Range struct {
				Requests int64 `json:"requests"`
			} `json:"range"`
			Items []usagestats.APIKeyDailyUsagePoint `json:"items"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &usageResp))
	require.NotEmpty(t, usageResp.Data.StartDate)
	require.Equal(t, int64(4), usageResp.Data.Today.Requests)
	require.Equal(t, int64(4), usageResp.Data.Range.Requests)
	require.Len(t, usageResp.Data.Items, 1)

	// Secret seal + reveal authorize round-trip
	sealPayload := map[string]any{
		"version": 1,
		"kdf": map[string]any{
			"algo":       "PBKDF2-SHA256",
			"iterations": 310000,
			"salt":       "c2FsdA==",
		},
		"sealed": "Y2lwaGVydGV4dA==",
	}
	w = doJSONRequest(t, r, http.MethodPut, "/api/v1/user/api-keys/1/secret-seal", sealPayload, nil)
	require.Equal(t, http.StatusOK, w.Code)

	// Wrong password fails reveal-authorize
	w = doJSONRequest(t, r, http.MethodPost, "/api/v1/user/api-keys/1/reveal-authorize", map[string]string{"password": "wrong"}, nil)
	require.Equal(t, http.StatusUnauthorized, w.Code)

	// Correct password issues reveal grant
	w = doJSONRequest(t, r, http.MethodPost, "/api/v1/user/api-keys/1/reveal-authorize", map[string]string{"password": "secret-pass-123"}, nil)
	require.Equal(t, http.StatusOK, w.Code)
	var grantResp struct {
		Data struct {
			Grant string `json:"grant"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &grantResp))
	require.NotEmpty(t, grantResp.Data.Grant)

	w = doJSONRequest(t, r, http.MethodGet, "/api/v1/user/api-keys/1/secret-seal", nil, map[string]string{"X-Reveal-Grant": grantResp.Data.Grant})
	require.Equal(t, http.StatusOK, w.Code)
	require.Contains(t, w.Body.String(), `"sealed":"Y2lwaGVydGV4dA=="`)

	w = doJSONRequest(t, r, http.MethodDelete, "/api/v1/user/api-keys/1/secret-seal", nil, nil)
	require.Equal(t, http.StatusOK, w.Code)

	w = doJSONRequest(t, r, http.MethodGet, "/api/v1/user/api-keys/1/secret-seal", nil, map[string]string{"X-Reveal-Grant": grantResp.Data.Grant})
	require.Equal(t, http.StatusNotFound, w.Code)
	require.Contains(t, w.Body.String(), "API_KEY_SECRET_NOT_FOUND")

	// Security / 2FA / IP assist / key-rotation-gate
	w = doJSONRequest(t, r, http.MethodGet, "/api/v1/user/2fa/policy", nil, nil)
	require.Equal(t, http.StatusOK, w.Code)
	require.Contains(t, w.Body.String(), `"totp_enabled":true`)
	require.Contains(t, w.Body.String(), `"step_up_mode":"any"`)

	w = doJSONRequest(t, r, http.MethodGet, "/api/v1/user/ip-whitelist-assist", nil, map[string]string{"X-Forwarded-For": "203.0.113.42"})
	require.Equal(t, http.StatusOK, w.Code)
	require.Contains(t, w.Body.String(), `"current_ip":"203.0.113.42"`)

	w = doJSONRequest(t, r, http.MethodGet, "/api/v1/user/key-rotation-gate", nil, nil)
	require.Equal(t, http.StatusOK, w.Code)
	require.Contains(t, w.Body.String(), `"blocked":false`)

	w = doJSONRequest(t, r, http.MethodPost, "/api/v1/user/security/key-rotation-risk-ack", map[string]any{"acknowledge_risk": true}, nil)
	require.Equal(t, http.StatusOK, w.Code)
	require.Contains(t, w.Body.String(), `"acknowledged":true`)

	w = doJSONRequest(t, r, http.MethodGet, "/api/v1/user/security/summary", nil, nil)
	require.Equal(t, http.StatusOK, w.Code)
	require.Contains(t, w.Body.String(), `"restricted":false`)

	w = doJSONRequest(t, r, http.MethodGet, "/api/v1/user/security/events", nil, nil)
	require.Equal(t, http.StatusOK, w.Code)
	require.Contains(t, w.Body.String(), `"items":[]`)

	w = doJSONRequest(t, r, http.MethodPut, "/api/v1/user/security/api-key-create-verification", map[string]string{"mode": "on"}, nil)
	require.Equal(t, http.StatusOK, w.Code)
	require.Contains(t, w.Body.String(), `"create_verification_required":true`)

	// Aff custom codes
	w = doJSONRequest(t, r, http.MethodPost, "/api/v1/user/aff/codes", map[string]string{"code": "vip2026"}, nil)
	require.Equal(t, http.StatusOK, w.Code)
	require.Contains(t, w.Body.String(), `"code":"VIP2026"`)
	w = doJSONRequest(t, r, http.MethodDelete, "/api/v1/user/aff/codes/1", nil, nil)
	require.Equal(t, http.StatusOK, w.Code)

	// Subsite probes
	w = doJSONRequest(t, r, http.MethodGet, "/api/v1/user/subsite-application", nil, nil)
	require.Equal(t, http.StatusOK, w.Code)
	require.Contains(t, w.Body.String(), `"has_application":false`)

	w = doJSONRequest(t, r, http.MethodGet, "/api/v1/subsite-admin/overview", nil, nil)
	require.Equal(t, http.StatusOK, w.Code)
	require.Contains(t, w.Body.String(), `"has_subsite":false`)
}
