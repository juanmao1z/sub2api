//go:build unit

package admin_test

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
	adminhandler "github.com/Wei-Shaw/sub2api/internal/handler/admin"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/server/routes"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type compatSettingRepoStub struct {
	mu   sync.RWMutex
	data map[string]string
}

func newCompatSettingRepoStub() *compatSettingRepoStub {
	return &compatSettingRepoStub{data: make(map[string]string)}
}

func (r *compatSettingRepoStub) Get(_ context.Context, key string) (*service.Setting, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	val, ok := r.data[key]
	if !ok {
		return nil, service.ErrSettingNotFound
	}
	return &service.Setting{Key: key, Value: val, UpdatedAt: time.Now()}, nil
}

func (r *compatSettingRepoStub) GetValue(_ context.Context, key string) (string, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	val, ok := r.data[key]
	if !ok {
		return "", service.ErrSettingNotFound
	}
	return val, nil
}

func (r *compatSettingRepoStub) Set(_ context.Context, key, value string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.data[key] = value
	return nil
}

func (r *compatSettingRepoStub) GetMultiple(_ context.Context, keys []string) (map[string]string, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make(map[string]string, len(keys))
	for _, k := range keys {
		if v, ok := r.data[k]; ok {
			out[k] = v
		}
	}
	return out, nil
}

func (r *compatSettingRepoStub) SetMultiple(_ context.Context, settings map[string]string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for k, v := range settings {
		r.data[k] = v
	}
	return nil
}

func (r *compatSettingRepoStub) GetAll(_ context.Context) (map[string]string, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make(map[string]string, len(r.data))
	for k, v := range r.data {
		out[k] = v
	}
	return out, nil
}

func (r *compatSettingRepoStub) Delete(_ context.Context, key string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.data[key]; !ok {
		return service.ErrSettingNotFound
	}
	delete(r.data, key)
	return nil
}

type compatUserRepoStub struct {
	service.UserRepository
	mu              sync.Mutex
	disabledTotpIDs []int64
}

func (r *compatUserRepoStub) GetByID(_ context.Context, id int64) (*service.User, error) {
	return &service.User{ID: id, Email: "u@example.com", Role: service.RoleUser, Status: service.StatusActive}, nil
}

func (r *compatUserRepoStub) DisableTotp(_ context.Context, userID int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.disabledTotpIDs = append(r.disabledTotpIDs, userID)
	return nil
}

type compatAdminServiceStub struct {
	service.AdminService
	accounts []service.Account
	users    map[int64]*service.User
}

func (s *compatAdminServiceStub) ListAccounts(_ context.Context, _, _ int, _, _, _, _ string, _ int64, _, _, _ string) ([]service.Account, int64, error) {
	return s.accounts, int64(len(s.accounts)), nil
}

func (s *compatAdminServiceStub) GetAccount(_ context.Context, id int64) (*service.Account, error) {
	for i := range s.accounts {
		if s.accounts[i].ID == id {
			return &s.accounts[i], nil
		}
	}
	return nil, service.ErrAccountNotFound
}

func (s *compatAdminServiceStub) GetUser(_ context.Context, id int64) (*service.User, error) {
	if u, ok := s.users[id]; ok {
		return u, nil
	}
	return nil, service.ErrUserNotFound
}

func setupCompatTestRouter(t *testing.T) (*gin.Engine, *service.SettingService, *compatUserRepoStub) {
	t.Helper()
	gin.SetMode(gin.TestMode)

	settingRepo := newCompatSettingRepoStub()
	settingSvc := service.NewSettingService(settingRepo, &config.Config{})
	userRepo := &compatUserRepoStub{}
	totpSvc := service.NewTotpService(userRepo, nil, nil, settingSvc, nil, nil)

	adminSvc := &compatAdminServiceStub{
		accounts: []service.Account{
			{
				ID:          42,
				Name:        "OpenAI Primary",
				Platform:    service.PlatformOpenAI,
				Type:        service.AccountTypeAPIKey,
				Status:      service.StatusActive,
				Schedulable: true,
				Credentials: map[string]any{"api_key": "sk-secret-42", "base_url": "https://api.example.com"},
				Extra:       map[string]any{"upstream_billing_balance": 123.45, "upstream_billing_unit": "USD", "upstream_billing_status": "ok"},
				Groups:      []*service.Group{{ID: 7, Name: "default"}},
			},
		},
		users: map[int64]*service.User{
			9: {ID: 9, Email: "alice@example.com", Role: service.RoleUser, Status: service.StatusActive, Concurrency: 10},
		},
	}

	h := &handler.Handlers{
		Admin: &handler.AdminHandlers{
			Setting: adminhandler.NewSettingHandler(settingSvc, nil, nil, nil, nil, nil, nil),
			Account: adminhandler.NewAccountHandler(adminSvc, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil),
			Channel: adminhandler.NewChannelHandler(nil, nil, nil),
			Usage:   adminhandler.NewUsageHandler(nil, nil, adminSvc, &service.UsageCleanupService{}),
			User:    adminhandler.NewUserHandler(adminSvc, nil, nil, nil, totpSvc, nil, settingSvc),
			System:  adminhandler.NewSystemHandler(nil, nil),
		},
	}

	r := gin.New()
	v1 := r.Group("/api/v1")
	pass := func(c *gin.Context) { c.Next() }
	require.NotPanics(t, func() {
		routes.RegisterAdminRoutes(
			v1,
			h,
			middleware.AdminAuthMiddleware(pass),
			middleware.AuditLogMiddleware(pass),
			middleware.StepUpAuthMiddleware(pass),
			nil,
			nil,
		)
	})
	return r, settingSvc, userRepo
}

func doCompatJSONReq(t *testing.T, r *gin.Engine, method, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		require.NoError(t, json.NewEncoder(&buf).Encode(body))
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestRegisterAdminRoutes_OpsCenterAndCompatRoutesNoPanics(t *testing.T) {
	r, _, _ := setupCompatTestRouter(t)

	registered := make(map[string]bool)
	for _, rt := range r.Routes() {
		registered[rt.Method+" "+rt.Path] = true
	}

	expected := []string{
		"GET /api/v1/admin/account-ops/config",
		"PUT /api/v1/admin/account-ops/notification-settings",
		"PUT /api/v1/admin/account-ops/rules/batch",
		"GET /api/v1/admin/account-ops/groups",
		"PUT /api/v1/admin/account-ops/groups",
		"PUT /api/v1/admin/account-ops/webhooks/:id",
		"DELETE /api/v1/admin/account-ops/webhooks/:id",
		"POST /api/v1/admin/account-ops/webhooks/:id/test",
		"POST /api/v1/admin/account-ops/admin-defaults/:channel/test",
		"GET /api/v1/admin/account-ops/threshold-accounts",
		"GET /api/v1/admin/account-ops/alerts",
		"GET /api/v1/admin/settings/theme",
		"PUT /api/v1/admin/settings/theme",
		"GET /api/v1/admin/settings/gateway-ip-notice",
		"PUT /api/v1/admin/settings/gateway-ip-notice",
		"GET /api/v1/admin/settings/key-rotation-risk-ack",
		"PUT /api/v1/admin/settings/key-rotation-risk-ack",
		"GET /api/v1/admin/settings/admin-auth-probe",
		"PUT /api/v1/admin/settings/admin-auth-probe",
		"GET /api/v1/admin/settings/ip-audit",
		"POST /api/v1/admin/settings/ip-audit/release",
		"GET /api/v1/admin/model-plaza",
		"GET /api/v1/admin/channels/operations/snapshot",
		"GET /api/v1/admin/channels/:id/operations",
		"POST /api/v1/admin/channels/:id/operations",
		"GET /api/v1/admin/usage/traffic",
		"GET /api/v1/admin/usage/traffic/health",
		"GET /api/v1/admin/usage/traffic/keys",
		"GET /api/v1/admin/usage/connections",
		"POST /api/v1/admin/usage/cleanup-tasks/preview",
		"GET /api/v1/admin/ops-automation",
		"PUT /api/v1/admin/ops-automation",
		"GET /api/v1/admin/ops-automation/reasoning",
		"PUT /api/v1/admin/ops-automation/reasoning",
		"POST /api/v1/admin/ops-automation/reasoning/:id/run",
		"GET /api/v1/admin/ops-automation/reasoning/:id/ownership",
		"POST /api/v1/admin/ops-automation/reasoning/:id/ownership",
		"GET /api/v1/admin/credential-guard",
		"PUT /api/v1/admin/credential-guard/:id",
		"POST /api/v1/admin/credential-guard/:id/probe",
		"POST /api/v1/admin/credential-guard/:id/relogin",
		"GET /api/v1/admin/excel-grants",
		"PUT /api/v1/admin/excel-grants/:id",
		"POST /api/v1/admin/excel-grants/:id/authorize",
		"POST /api/v1/admin/excel-grants/:id/callback",
		"GET /api/v1/admin/serverless",
		"PUT /api/v1/admin/serverless",
		"GET /api/v1/admin/quality-check/groups",
		"PUT /api/v1/admin/quality-check/groups/:id",
		"GET /api/v1/admin/security-penalties/config",
		"PUT /api/v1/admin/security-penalties/config",
		"GET /api/v1/admin/security-penalties/events",
		"POST /api/v1/admin/security-penalties/:user_id/release",
		"GET /api/v1/admin/request-captures",
		"POST /api/v1/admin/request-captures",
		"GET /api/v1/admin/request-captures/config",
		"PUT /api/v1/admin/request-captures/config",
		"GET /api/v1/admin/request-captures/small",
		"GET /api/v1/admin/request-captures/small/stats",
		"GET /api/v1/admin/upstream-monitor/overview",
		"GET /api/v1/admin/upstream-monitor/channels",
		"GET /api/v1/admin/upstream-monitor/accounts",
		"GET /api/v1/admin/upstream-monitor/alerts",
		"GET /api/v1/admin/upstream-monitor/alert-rules",
		"GET /api/v1/admin/system/mihomo",
		"POST /api/v1/admin/system/mihomo",
		"PUT /api/v1/admin/system/mihomo/download-mode",
		"PUT /api/v1/admin/system/mihomo/exposure",
		"GET /api/v1/admin/accounts/:id/schedulable-timers",
		"POST /api/v1/admin/accounts/:id/schedulable-timers",
		"POST /api/v1/admin/accounts/:id/schedulable-timers/preview",
		"DELETE /api/v1/admin/accounts/:id/schedulable-timers/:action",
		"GET /api/v1/admin/accounts/:id/credential",
		"GET /api/v1/admin/users/:id/load",
		"GET /api/v1/admin/users/:id/teams",
		"POST /api/v1/admin/users/:id/reset-2fa",
		"POST /api/v1/admin/affiliates/users/:user_id/codes",
		"DELETE /api/v1/admin/affiliates/users/:user_id/codes",
	}
	for _, routeKey := range expected {
		require.True(t, registered[routeKey], "expected route %s to be registered", routeKey)
	}
}

func TestAccountOpsEndpoints_ConfigThresholdAccountsAndAlerts(t *testing.T) {
	r, _, _ := setupCompatTestRouter(t)

	// 1. Config & notification settings round-trip
	w := doCompatJSONReq(t, r, http.MethodGet, "/api/v1/admin/account-ops/config", nil)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	var cfgResp struct {
		Data struct {
			Config struct {
				Enabled bool `json:"enabled"`
			} `json:"config"`
			EncryptionKeyConfigured bool `json:"encryption_key_configured"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &cfgResp))
	require.False(t, cfgResp.Data.Config.Enabled)
	require.True(t, cfgResp.Data.EncryptionKeyConfigured)

	w = doCompatJSONReq(t, r, http.MethodPut, "/api/v1/admin/account-ops/notification-settings", map[string]any{
		"enabled":   true,
		"recipient": "ops@example.com",
	})
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	require.Contains(t, w.Body.String(), `"recipient":"ops@example.com"`)

	// 2. Rules batch + groups + webhooks
	w = doCompatJSONReq(t, r, http.MethodPut, "/api/v1/admin/account-ops/rules/batch", map[string]any{
		"account_ids": []int64{42},
		"rule": map[string]any{
			"kind":      "balance",
			"enabled":   true,
			"threshold": 15.0,
			"unit":      "USD",
		},
	})
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	require.Contains(t, w.Body.String(), `"account_id":42`)

	w = doCompatJSONReq(t, r, http.MethodPut, "/api/v1/admin/account-ops/groups", map[string]any{
		"groups": []map[string]any{{"id": "grp-1", "name": "Prod", "account_ids": []int64{42}}},
	})
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())

	w = doCompatJSONReq(t, r, http.MethodGet, "/api/v1/admin/account-ops/groups", nil)
	require.Equal(t, http.StatusOK, w.Code)
	require.Contains(t, w.Body.String(), `"id":"grp-1"`)

	w = doCompatJSONReq(t, r, http.MethodPut, "/api/v1/admin/account-ops/webhooks/wh-1", map[string]any{
		"name":     "Slack Ops",
		"provider": "slack",
		"url":      "https://hooks.slack.com/services/T00/B00/XXX",
		"secret":   "sec",
	})
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	require.Contains(t, w.Body.String(), `"url_configured":true`)
	require.NotContains(t, w.Body.String(), "hooks.slack.com")

	w = doCompatJSONReq(t, r, http.MethodPost, "/api/v1/admin/account-ops/webhooks/wh-1/test", nil)
	require.Equal(t, http.StatusOK, w.Code)

	w = doCompatJSONReq(t, r, http.MethodDelete, "/api/v1/admin/account-ops/webhooks/wh-1", nil)
	require.Equal(t, http.StatusOK, w.Code)
	require.NotContains(t, w.Body.String(), `"id":"wh-1"`)

	w = doCompatJSONReq(t, r, http.MethodPost, "/api/v1/admin/account-ops/admin-defaults/email/test", nil)
	require.Equal(t, http.StatusOK, w.Code)

	// 3. Threshold accounts (real account mapping)
	w = doCompatJSONReq(t, r, http.MethodGet, "/api/v1/admin/account-ops/threshold-accounts", nil)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	var taResp struct {
		Data struct {
			Items []struct {
				AccountID     int64    `json:"account_id"`
				AccountName   string   `json:"account_name"`
				Platform      string   `json:"platform"`
				Status        string   `json:"status"`
				Balance       *float64 `json:"balance"`
				Unit          string   `json:"unit"`
				BalanceStatus string   `json:"balance_status"`
			} `json:"items"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &taResp))
	require.Len(t, taResp.Data.Items, 1)
	require.Equal(t, int64(42), taResp.Data.Items[0].AccountID)
	require.Equal(t, "OpenAI Primary", taResp.Data.Items[0].AccountName)
	require.Equal(t, service.PlatformOpenAI, taResp.Data.Items[0].Platform)
	require.NotNil(t, taResp.Data.Items[0].Balance)
	require.InDelta(t, 123.45, *taResp.Data.Items[0].Balance, 0.001)
	require.Equal(t, "USD", taResp.Data.Items[0].Unit)
	require.Equal(t, "ok", taResp.Data.Items[0].BalanceStatus)

	// 4. Alerts shape
	w = doCompatJSONReq(t, r, http.MethodGet, "/api/v1/admin/account-ops/alerts", nil)
	require.Equal(t, http.StatusOK, w.Code)
	require.Contains(t, w.Body.String(), `"items":[]`)
	require.Contains(t, w.Body.String(), `"has_more":false`)
}

func TestThemeSettingsRoundTripInPublicSettings(t *testing.T) {
	r, settingSvc, _ := setupCompatTestRouter(t)

	// Default public settings before update
	pub, err := settingSvc.GetPublicSettings(context.Background())
	require.NoError(t, err)
	require.Equal(t, "black", pub.ThemePrimary)
	require.Equal(t, "neutral", pub.ThemeNeutral)
	require.Equal(t, 0.5, pub.ThemeRadius)
	require.Equal(t, "system", pub.ThemeFont)
	require.Equal(t, "light", pub.ThemeDefaultMode)

	// PUT /api/v1/admin/settings/theme
	w := doCompatJSONReq(t, r, http.MethodPut, "/api/v1/admin/settings/theme", map[string]any{
		"theme_primary":      "blue",
		"theme_neutral":      "slate",
		"theme_radius":       0.375,
		"theme_font":         "inter",
		"theme_default_mode": "dark",
	})
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())

	// GET /api/v1/admin/settings/theme
	w = doCompatJSONReq(t, r, http.MethodGet, "/api/v1/admin/settings/theme", nil)
	require.Equal(t, http.StatusOK, w.Code)
	require.Contains(t, w.Body.String(), `"theme_primary":"blue"`)

	// Reflected in GetPublicSettings & GetPublicSettingsForInjection
	pub, err = settingSvc.GetPublicSettings(context.Background())
	require.NoError(t, err)
	require.Equal(t, "blue", pub.ThemePrimary)
	require.Equal(t, "slate", pub.ThemeNeutral)
	require.Equal(t, 0.375, pub.ThemeRadius)
	require.Equal(t, "inter", pub.ThemeFont)
	require.Equal(t, "dark", pub.ThemeDefaultMode)

	rawInj, err := settingSvc.GetPublicSettingsForInjection(context.Background())
	require.NoError(t, err)
	inj, ok := rawInj.(*service.PublicSettingsInjectionPayload)
	require.True(t, ok)
	require.Equal(t, "blue", inj.ThemePrimary)
	require.Equal(t, "slate", inj.ThemeNeutral)
	require.Equal(t, 0.375, inj.ThemeRadius)
	require.Equal(t, "inter", inj.ThemeFont)
	require.Equal(t, "dark", inj.ThemeDefaultMode)
}

func TestCompatWorkspacesAndAccountUserEndpoints(t *testing.T) {
	r, _, userRepo := setupCompatTestRouter(t)

	// Account credential reveal
	w := doCompatJSONReq(t, r, http.MethodGet, "/api/v1/admin/accounts/42/credential", nil)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	require.Contains(t, w.Body.String(), `"value":"sk-secret-42"`)

	// User load, teams, reset-2fa (calls DisableTotp)
	w = doCompatJSONReq(t, r, http.MethodGet, "/api/v1/admin/users/9/load", nil)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	require.Contains(t, w.Body.String(), `"max_concurrency":10`)

	w = doCompatJSONReq(t, r, http.MethodGet, "/api/v1/admin/users/9/teams", nil)
	require.Equal(t, http.StatusOK, w.Code)

	w = doCompatJSONReq(t, r, http.MethodPost, "/api/v1/admin/users/9/reset-2fa", map[string]any{"reason": "lost phone"})
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	require.Equal(t, []int64{9}, userRepo.disabledTotpIDs)

	// Usage cleanup preview + traffic + connections
	w = doCompatJSONReq(t, r, http.MethodPost, "/api/v1/admin/usage/cleanup-tasks/preview", map[string]any{
		"start_date": "2026-01-01",
		"end_date":   "2026-01-02",
	})
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	require.Contains(t, w.Body.String(), `"matched_rows":0`)

	for _, path := range []string{
		"/api/v1/admin/settings/gateway-ip-notice",
		"/api/v1/admin/settings/key-rotation-risk-ack",
		"/api/v1/admin/settings/admin-auth-probe",
		"/api/v1/admin/settings/ip-audit",
		"/api/v1/admin/model-plaza",
		"/api/v1/admin/channels/operations/snapshot",
		"/api/v1/admin/channels/1/operations",
		"/api/v1/admin/usage/traffic",
		"/api/v1/admin/usage/traffic/health",
		"/api/v1/admin/usage/connections",
		"/api/v1/admin/ops-automation",
		"/api/v1/admin/ops-automation/reasoning",
		"/api/v1/admin/credential-guard",
		"/api/v1/admin/excel-grants",
		"/api/v1/admin/serverless",
		"/api/v1/admin/quality-check/groups",
		"/api/v1/admin/security-penalties/config",
		"/api/v1/admin/security-penalties/events",
		"/api/v1/admin/request-captures",
		"/api/v1/admin/request-captures/config",
		"/api/v1/admin/request-captures/small/stats",
		"/api/v1/admin/upstream-monitor/overview",
		"/api/v1/admin/upstream-monitor/channels",
		"/api/v1/admin/system/mihomo",
		"/api/v1/admin/accounts/42/schedulable-timers",
	} {
		resp := doCompatJSONReq(t, r, http.MethodGet, path, nil)
		require.Equal(t, http.StatusOK, resp.Code, "GET %s -> %s", path, resp.Body.String())
	}
}
