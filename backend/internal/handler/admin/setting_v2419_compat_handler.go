package admin

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

const (
	compatSettingKeyGatewayIPNotice    = "gateway_ip_notice_config"
	compatSettingKeyKeyRotationRiskAck = "key_rotation_risk_ack_config"
	compatSettingKeyAdminAuthProbe     = "admin_auth_probe_config"
	compatSettingKeyIPAuditEntries     = "ip_audit_entries"
	compatSettingKeyQualityCheckGroups = "quality_check_groups_config"
)

func loadCompatJSON[T any](ctx context.Context, svc *service.SettingService, key string, defaults T) (T, error) {
	if svc == nil {
		return defaults, service.ErrSettingNotFound
	}
	raw, found, err := svc.GetRawSetting(ctx, key)
	if err != nil {
		return defaults, err
	}
	if !found || strings.TrimSpace(raw) == "" {
		return defaults, nil
	}
	out := defaults
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		return defaults, nil
	}
	return out, nil
}

func saveCompatJSON(ctx context.Context, svc *service.SettingService, key string, value any) error {
	if svc == nil {
		return service.ErrSettingNotFound
	}
	payload, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return svc.SetRawSetting(ctx, key, string(payload))
}

type themeSettingsResponse struct {
	ThemePrimary     string  `json:"theme_primary"`
	ThemeNeutral     string  `json:"theme_neutral"`
	ThemeRadius      float64 `json:"theme_radius"`
	ThemeFont        string  `json:"theme_font"`
	ThemeDefaultMode string  `json:"theme_default_mode"`
}

type updateThemeSettingsRequest struct {
	ThemePrimary     *string  `json:"theme_primary"`
	ThemeNeutral     *string  `json:"theme_neutral"`
	ThemeRadius      *float64 `json:"theme_radius"`
	ThemeFont        *string  `json:"theme_font"`
	ThemeDefaultMode *string  `json:"theme_default_mode"`
}

func (h *SettingHandler) loadThemeSettings(ctx context.Context) (themeSettingsResponse, error) {
	out := themeSettingsResponse{
		ThemePrimary:     "black",
		ThemeNeutral:     "neutral",
		ThemeRadius:      0.5,
		ThemeFont:        "system",
		ThemeDefaultMode: "light",
	}
	values, err := h.settingService.GetRawSettings(ctx, []string{
		service.SettingKeyThemePrimary,
		service.SettingKeyThemeNeutral,
		service.SettingKeyThemeRadius,
		service.SettingKeyThemeFont,
		service.SettingKeyThemeDefaultMode,
	})
	if err != nil {
		return out, err
	}
	if v := strings.TrimSpace(values[service.SettingKeyThemePrimary]); v != "" {
		out.ThemePrimary = v
	}
	if v := strings.TrimSpace(values[service.SettingKeyThemeNeutral]); v != "" {
		out.ThemeNeutral = v
	}
	if raw := strings.TrimSpace(values[service.SettingKeyThemeRadius]); raw != "" {
		if v, parseErr := strconv.ParseFloat(raw, 64); parseErr == nil && v >= 0 && v <= 2 {
			out.ThemeRadius = v
		}
	}
	if v := strings.TrimSpace(values[service.SettingKeyThemeFont]); v != "" {
		out.ThemeFont = v
	}
	if v := strings.TrimSpace(values[service.SettingKeyThemeDefaultMode]); v != "" {
		out.ThemeDefaultMode = v
	}
	return out, nil
}

// GetTheme returns persisted site theme customization settings.
// GET /api/v1/admin/settings/theme
func (h *SettingHandler) GetTheme(c *gin.Context) {
	if h == nil || h.settingService == nil {
		response.Error(c, http.StatusServiceUnavailable, "Setting service not available")
		return
	}
	out, err := h.loadThemeSettings(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, out)
}

// UpdateTheme updates and persists site theme customization settings.
// PUT /api/v1/admin/settings/theme
func (h *SettingHandler) UpdateTheme(c *gin.Context) {
	if h == nil || h.settingService == nil {
		response.Error(c, http.StatusServiceUnavailable, "Setting service not available")
		return
	}
	var req updateThemeSettingsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	current, err := h.loadThemeSettings(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	if req.ThemePrimary != nil {
		if v := strings.TrimSpace(*req.ThemePrimary); v != "" {
			current.ThemePrimary = v
		}
	}
	if req.ThemeNeutral != nil {
		if v := strings.TrimSpace(*req.ThemeNeutral); v != "" {
			current.ThemeNeutral = v
		}
	}
	if req.ThemeRadius != nil {
		if *req.ThemeRadius < 0 || *req.ThemeRadius > 2 {
			response.BadRequest(c, "theme_radius must be between 0 and 2")
			return
		}
		current.ThemeRadius = *req.ThemeRadius
	}
	if req.ThemeFont != nil {
		if v := strings.TrimSpace(*req.ThemeFont); v != "" {
			current.ThemeFont = v
		}
	}
	if req.ThemeDefaultMode != nil {
		if v := strings.TrimSpace(*req.ThemeDefaultMode); v != "" {
			current.ThemeDefaultMode = v
		}
	}
	updates := map[string]string{
		service.SettingKeyThemePrimary:     current.ThemePrimary,
		service.SettingKeyThemeNeutral:     current.ThemeNeutral,
		service.SettingKeyThemeRadius:      strconv.FormatFloat(current.ThemeRadius, 'f', -1, 64),
		service.SettingKeyThemeFont:        current.ThemeFont,
		service.SettingKeyThemeDefaultMode: current.ThemeDefaultMode,
	}
	if err := h.settingService.SetRawSettings(c.Request.Context(), updates); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, current)
}

type gatewayIPNoticeConfig struct {
	Enabled              bool             `json:"enabled"`
	IPs                  []string         `json:"ips"`
	Message              string           `json:"message"`
	RPM                  int              `json:"rpm"`
	AutoAddEnabled       bool             `json:"auto_add_enabled"`
	SharingWindowMinutes int              `json:"sharing_window_minutes"`
	SharingThreshold     int              `json:"sharing_threshold"`
	KeyDisableEnabled    bool             `json:"key_disable_enabled"`
	AutoEntries          []map[string]any `json:"auto_entries"`
}

func defaultGatewayIPNoticeConfig() gatewayIPNoticeConfig {
	return gatewayIPNoticeConfig{
		Enabled:              false,
		IPs:                  []string{},
		Message:              "",
		RPM:                  100,
		AutoAddEnabled:       true,
		SharingWindowMinutes: 10,
		SharingThreshold:     3,
		KeyDisableEnabled:    false,
		AutoEntries:          []map[string]any{},
	}
}

func normalizeGatewayIPNoticeConfig(cfg *gatewayIPNoticeConfig) {
	if cfg.IPs == nil {
		cfg.IPs = []string{}
	}
	if cfg.AutoEntries == nil {
		cfg.AutoEntries = []map[string]any{}
	}
	if cfg.RPM <= 0 {
		cfg.RPM = 100
	}
	if cfg.SharingWindowMinutes <= 0 {
		cfg.SharingWindowMinutes = 10
	}
	if cfg.SharingThreshold < 2 {
		cfg.SharingThreshold = 3
	}
}

// GetGatewayIPNotice returns gateway IP notice settings.
// GET /api/v1/admin/settings/gateway-ip-notice
func (h *SettingHandler) GetGatewayIPNotice(c *gin.Context) {
	if h == nil || h.settingService == nil {
		response.Error(c, http.StatusServiceUnavailable, "Setting service not available")
		return
	}
	cfg, err := loadCompatJSON(c.Request.Context(), h.settingService, compatSettingKeyGatewayIPNotice, defaultGatewayIPNoticeConfig())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	normalizeGatewayIPNoticeConfig(&cfg)
	response.Success(c, cfg)
}

// UpdateGatewayIPNotice saves gateway IP notice settings.
// PUT /api/v1/admin/settings/gateway-ip-notice
func (h *SettingHandler) UpdateGatewayIPNotice(c *gin.Context) {
	if h == nil || h.settingService == nil {
		response.Error(c, http.StatusServiceUnavailable, "Setting service not available")
		return
	}
	var req gatewayIPNoticeConfig
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	if req.RPM < 1 || req.RPM > 100000 {
		response.BadRequest(c, "rpm must be between 1 and 100000")
		return
	}
	if req.SharingWindowMinutes < 1 || req.SharingWindowMinutes > 1440 {
		response.BadRequest(c, "sharing_window_minutes must be between 1 and 1440")
		return
	}
	if req.SharingThreshold < 2 || req.SharingThreshold > 100 {
		response.BadRequest(c, "sharing_threshold must be between 2 and 100")
		return
	}
	normalizeGatewayIPNoticeConfig(&req)
	if err := saveCompatJSON(c.Request.Context(), h.settingService, compatSettingKeyGatewayIPNotice, req); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, req)
}

type keyRotationRiskAckConfig struct {
	Enabled bool `json:"enabled"`
	Hours   int  `json:"hours"`
}

// GetKeyRotationRiskAck returns key rotation risk acknowledgement settings.
// GET /api/v1/admin/settings/key-rotation-risk-ack
func (h *SettingHandler) GetKeyRotationRiskAck(c *gin.Context) {
	if h == nil || h.settingService == nil {
		response.Error(c, http.StatusServiceUnavailable, "Setting service not available")
		return
	}
	cfg, err := loadCompatJSON(c.Request.Context(), h.settingService, compatSettingKeyKeyRotationRiskAck, keyRotationRiskAckConfig{
		Enabled: true,
		Hours:   24,
	})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	if cfg.Hours < 1 || cfg.Hours > 720 {
		cfg.Hours = 24
	}
	response.Success(c, cfg)
}

// UpdateKeyRotationRiskAck saves key rotation risk acknowledgement settings.
// PUT /api/v1/admin/settings/key-rotation-risk-ack
func (h *SettingHandler) UpdateKeyRotationRiskAck(c *gin.Context) {
	if h == nil || h.settingService == nil {
		response.Error(c, http.StatusServiceUnavailable, "Setting service not available")
		return
	}
	var req keyRotationRiskAckConfig
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	if req.Hours < 1 || req.Hours > 720 {
		response.BadRequest(c, "hours must be between 1 and 720")
		return
	}
	if err := saveCompatJSON(c.Request.Context(), h.settingService, compatSettingKeyKeyRotationRiskAck, req); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, req)
}

type adminAuthProbeConfig struct {
	Enabled         bool `json:"enabled"`
	Threshold       int  `json:"threshold"`
	DistinctPaths   int  `json:"distinct_paths"`
	WindowMinutes   int  `json:"window_minutes"`
	CooldownMinutes int  `json:"cooldown_minutes"`
}

func defaultAdminAuthProbeConfig() adminAuthProbeConfig {
	return adminAuthProbeConfig{
		Enabled:         true,
		Threshold:       30,
		DistinctPaths:   10,
		WindowMinutes:   5,
		CooldownMinutes: 5,
	}
}

// GetAdminAuthProbeSettings returns admin auth probe settings.
// GET /api/v1/admin/settings/admin-auth-probe
func (h *SettingHandler) GetAdminAuthProbeSettings(c *gin.Context) {
	if h == nil || h.settingService == nil {
		response.Error(c, http.StatusServiceUnavailable, "Setting service not available")
		return
	}
	cfg, err := loadCompatJSON(c.Request.Context(), h.settingService, compatSettingKeyAdminAuthProbe, defaultAdminAuthProbeConfig())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, cfg)
}

// UpdateAdminAuthProbeSettings saves admin auth probe settings.
// PUT /api/v1/admin/settings/admin-auth-probe
func (h *SettingHandler) UpdateAdminAuthProbeSettings(c *gin.Context) {
	if h == nil || h.settingService == nil {
		response.Error(c, http.StatusServiceUnavailable, "Setting service not available")
		return
	}
	var req adminAuthProbeConfig
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	if req.Threshold < 1 {
		req.Threshold = 30
	}
	if req.DistinctPaths < 1 {
		req.DistinctPaths = 10
	}
	if req.WindowMinutes < 1 {
		req.WindowMinutes = 5
	}
	if req.CooldownMinutes < 1 {
		req.CooldownMinutes = 5
	}
	if err := saveCompatJSON(c.Request.Context(), h.settingService, compatSettingKeyAdminAuthProbe, req); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, req)
}

type ipAuditEntry struct {
	ID           string `json:"id"`
	Source       string `json:"source"`
	OriginSource string `json:"origin_source,omitempty"`
	Network      string `json:"network,omitempty"`
	CheckIP      string `json:"check_ip,omitempty"`
	UserID       int64  `json:"user_id,omitempty"`
	ActorID      int64  `json:"actor_id,omitempty"`
	Scope        string `json:"scope,omitempty"`
	Reason       string `json:"reason,omitempty"`
	State        string `json:"state"`
	Effective    string `json:"effective,omitempty"`
	Duration     string `json:"duration,omitempty"`
	Result       string `json:"result,omitempty"`
	Manual       bool   `json:"manual"`
	CanRelease   bool   `json:"can_release"`
	Version      int    `json:"version"`
	Count        *int   `json:"count,omitempty"`
	Threshold    *int   `json:"threshold,omitempty"`
	StartedAt    *int64 `json:"started_at,omitempty"`
	ExpiresAt    *int64 `json:"expires_at,omitempty"`
}

// GetIPAudit returns IP restriction audit inventory.
// GET /api/v1/admin/settings/ip-audit
func (h *SettingHandler) GetIPAudit(c *gin.Context) {
	if h == nil || h.settingService == nil {
		response.Error(c, http.StatusServiceUnavailable, "Setting service not available")
		return
	}
	entries, err := loadCompatJSON(c.Request.Context(), h.settingService, compatSettingKeyIPAuditEntries, []ipAuditEntry{})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	sourceFilter := strings.TrimSpace(c.Query("source"))
	stateFilter := strings.TrimSpace(c.Query("state"))
	ipFilter := strings.TrimSpace(c.Query("ip"))
	filtered := make([]ipAuditEntry, 0, len(entries))
	for _, entry := range entries {
		if sourceFilter != "" && entry.Source != sourceFilter {
			continue
		}
		if stateFilter != "" && entry.State != stateFilter {
			continue
		}
		if ipFilter != "" && !strings.Contains(entry.Network, ipFilter) {
			continue
		}
		filtered = append(filtered, entry)
	}
	response.Success(c, gin.H{
		"items": filtered,
		"sources": []gin.H{
			{"id": "anonymous_api"},
			{"id": "login_failures"},
			{"id": "login_limiter"},
		},
		"has_more":    false,
		"next_cursor": 0,
		"partial":     false,
	})
}

type releaseIPAuditRequest struct {
	Source  string `json:"source"`
	ID      string `json:"id"`
	Network string `json:"network"`
	CheckIP string `json:"check_ip"`
	Version int    `json:"version"`
	UserID  int64  `json:"user_id"`
	Confirm bool   `json:"confirm"`
	Reason  string `json:"reason"`
}

// ReleaseIPAudit releases an audited IP restriction entry.
// POST /api/v1/admin/settings/ip-audit/release
func (h *SettingHandler) ReleaseIPAudit(c *gin.Context) {
	if h == nil || h.settingService == nil {
		response.Error(c, http.StatusServiceUnavailable, "Setting service not available")
		return
	}
	var req releaseIPAuditRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	entries, err := loadCompatJSON(c.Request.Context(), h.settingService, compatSettingKeyIPAuditEntries, []ipAuditEntry{})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	kept := make([]ipAuditEntry, 0, len(entries))
	for _, entry := range entries {
		if (req.ID != "" && entry.ID == req.ID) || (req.Network != "" && entry.Source == req.Source && entry.Network == req.Network) {
			continue
		}
		kept = append(kept, entry)
	}
	if len(kept) != len(entries) {
		if err := saveCompatJSON(c.Request.Context(), h.settingService, compatSettingKeyIPAuditEntries, kept); err != nil {
			response.ErrorFrom(c, err)
			return
		}
	}
	response.Success(c, gin.H{
		"readback":        "released",
		"remaining":       []any{},
		"unknown_sources": []string{},
	})
}

type qualityCheckGroupItem struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Platform string `json:"platform,omitempty"`
	Enabled  bool   `json:"enabled"`
}

// ListQualityCheckGroups lists quality-check group toggles.
// GET /api/v1/admin/quality-check/groups
func (h *SettingHandler) ListQualityCheckGroups(c *gin.Context) {
	if h == nil || h.settingService == nil {
		response.Error(c, http.StatusServiceUnavailable, "Setting service not available")
		return
	}
	overrides, err := loadCompatJSON(c.Request.Context(), h.settingService, compatSettingKeyQualityCheckGroups, map[string]bool{})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	items := make([]qualityCheckGroupItem, 0, len(overrides))
	for idStr, enabled := range overrides {
		if id, parseErr := strconv.ParseInt(idStr, 10, 64); parseErr == nil && id > 0 {
			items = append(items, qualityCheckGroupItem{ID: id, Enabled: enabled})
		}
	}
	response.Success(c, gin.H{
		"items":  items,
		"groups": items,
	})
}

// UpdateQualityCheckGroup toggles quality-check state for a group.
// PUT /api/v1/admin/quality-check/groups/:id
func (h *SettingHandler) UpdateQualityCheckGroup(c *gin.Context) {
	if h == nil || h.settingService == nil {
		response.Error(c, http.StatusServiceUnavailable, "Setting service not available")
		return
	}
	groupID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || groupID <= 0 {
		response.BadRequest(c, "Invalid group ID")
		return
	}
	var req struct {
		Enabled bool `json:"enabled"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	overrides, err := loadCompatJSON(c.Request.Context(), h.settingService, compatSettingKeyQualityCheckGroups, map[string]bool{})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	overrides[strconv.FormatInt(groupID, 10)] = req.Enabled
	if err := saveCompatJSON(c.Request.Context(), h.settingService, compatSettingKeyQualityCheckGroups, overrides); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, qualityCheckGroupItem{
		ID:      groupID,
		Enabled: req.Enabled,
	})
}
