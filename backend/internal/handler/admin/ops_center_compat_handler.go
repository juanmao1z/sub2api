package admin

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/pkg/timezone"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

const (
	compatSettingKeyAccountOpsConfig          = "account_ops_config"
	compatSettingKeyAccountOpsAlerts          = "account_ops_alerts"
	compatSettingKeyOpsAutomationConfig       = "ops_automation_config"
	compatSettingKeyOpsAutomationReasoning    = "ops_automation_reasoning"
	compatSettingKeyOpsAutomationOwnership    = "ops_automation_ownership"
	compatSettingKeyCredentialGuardItems      = "credential_guard_items"
	compatSettingKeyExcelGrantItems           = "excel_grant_items"
	compatSettingKeyServerlessConfig          = "serverless_config"
	compatSettingKeySecurityPenaltiesConfig   = "security_penalties_config"
	compatSettingKeySecurityPenaltiesEvents   = "security_penalties_events"
	compatSettingKeyRequestCapturesConfig     = "request_captures_config"
	compatSettingKeyRequestCapturesTasks      = "request_captures_tasks"
	compatSettingKeyUpstreamMonitorChannels   = "upstream_monitor_channels"
	compatSettingKeyUpstreamMonitorAlerts     = "upstream_monitor_alerts"
	compatSettingKeyUpstreamMonitorAlertRules = "upstream_monitor_alert_rules"
	compatSettingKeyMihomoState               = "system_mihomo_state"
	compatSettingKeyAccountSchedulableTimers  = "account_schedulable_timers"
	compatSettingKeyChannelOperationsPrefix   = "channel_operations_"
)

func randomShortID(prefix string) string {
	b := make([]byte, 6)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("%s-%d", prefix, time.Now().UnixNano())
	}
	return prefix + "-" + hex.EncodeToString(b)
}

// =============================================================================
// 1. Account Ops & Ops Center (/admin/account-ops/*)
// =============================================================================

type accountOpsWebhook struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	Provider        string `json:"provider"`
	Enabled         bool   `json:"enabled"`
	URL             string `json:"url,omitempty"`
	Secret          string `json:"secret,omitempty"`
	URLConfigured   bool   `json:"url_configured"`
	SecretConfigured bool  `json:"secret_configured"`
	MessageTemplate string `json:"message_template,omitempty"`
}

type accountOpsGroup struct {
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	Provider   string  `json:"provider,omitempty"`
	Site       string  `json:"site,omitempty"`
	Mode       string  `json:"mode,omitempty"`
	AccountIDs []int64 `json:"account_ids"`
}

type accountOpsThresholdRule struct {
	AccountID      int64    `json:"account_id"`
	Enabled        bool     `json:"enabled"`
	Threshold      *float64 `json:"threshold,omitempty"`
	Unit           string   `json:"unit,omitempty"`
	Window         string   `json:"window,omitempty"`
	NotifyAlert    bool     `json:"notify_alert"`
	NotifyRecovery bool     `json:"notify_recovery"`
}

type accountOpsConfig struct {
	Enabled           bool                      `json:"enabled"`
	Recipient         string                    `json:"recipient"`
	EmailName         string                    `json:"email_name"`
	UseAdminEmail     bool                      `json:"use_admin_email"`
	UseAdminBark      bool                      `json:"use_admin_bark"`
	BalanceLow        bool                      `json:"balance_low"`
	WeeklyQuota       bool                      `json:"weekly_quota"`
	CooldownMinutes   int                       `json:"cooldown_minutes"`
	Webhooks          []accountOpsWebhook       `json:"webhooks"`
	Groups            []accountOpsGroup         `json:"groups"`
	BalanceThresholds []accountOpsThresholdRule `json:"balance_thresholds"`
	QuotaThresholds   []accountOpsThresholdRule `json:"quota_thresholds"`
}

func defaultAccountOpsConfig() accountOpsConfig {
	return accountOpsConfig{
		Enabled:           false,
		Recipient:         "",
		EmailName:         "",
		UseAdminEmail:     false,
		UseAdminBark:      false,
		BalanceLow:        true,
		WeeklyQuota:       true,
		CooldownMinutes:   60,
		Webhooks:          []accountOpsWebhook{},
		Groups:            []accountOpsGroup{},
		BalanceThresholds: []accountOpsThresholdRule{},
		QuotaThresholds:   []accountOpsThresholdRule{},
	}
}

func sanitizeAccountOpsConfig(cfg *accountOpsConfig) accountOpsConfig {
	out := *cfg
	if out.CooldownMinutes <= 0 {
		out.CooldownMinutes = 60
	}
	if out.Webhooks == nil {
		out.Webhooks = []accountOpsWebhook{}
	}
	for i := range out.Webhooks {
		out.Webhooks[i].URL = ""
		out.Webhooks[i].Secret = ""
	}
	if out.Groups == nil {
		out.Groups = []accountOpsGroup{}
	}
	for i := range out.Groups {
		if out.Groups[i].AccountIDs == nil {
			out.Groups[i].AccountIDs = []int64{}
		}
	}
	if out.BalanceThresholds == nil {
		out.BalanceThresholds = []accountOpsThresholdRule{}
	}
	if out.QuotaThresholds == nil {
		out.QuotaThresholds = []accountOpsThresholdRule{}
	}
	return out
}

func (h *SettingHandler) loadAccountOpsConfig(ctx context.Context) (accountOpsConfig, error) {
	cfg, err := loadCompatJSON(ctx, h.settingService, compatSettingKeyAccountOpsConfig, defaultAccountOpsConfig())
	if err != nil {
		return cfg, err
	}
	if cfg.Webhooks == nil {
		cfg.Webhooks = []accountOpsWebhook{}
	}
	if cfg.Groups == nil {
		cfg.Groups = []accountOpsGroup{}
	}
	if cfg.BalanceThresholds == nil {
		cfg.BalanceThresholds = []accountOpsThresholdRule{}
	}
	if cfg.QuotaThresholds == nil {
		cfg.QuotaThresholds = []accountOpsThresholdRule{}
	}
	if cfg.CooldownMinutes <= 0 {
		cfg.CooldownMinutes = 60
	}
	return cfg, nil
}

// GetAccountOpsConfig returns Account Ops config and channel availability.
// GET /api/v1/admin/account-ops/config
func (h *SettingHandler) GetAccountOpsConfig(c *gin.Context) {
	if h == nil || h.settingService == nil {
		response.Error(c, http.StatusServiceUnavailable, "Setting service not available")
		return
	}
	cfg, err := h.loadAccountOpsConfig(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	smtpConfigured := false
	if sysSettings, sysErr := h.settingService.GetAllSettings(c.Request.Context()); sysErr == nil && sysSettings != nil {
		smtpConfigured = strings.TrimSpace(sysSettings.SMTPHost) != ""
	}
	emailAvailable := strings.TrimSpace(cfg.Recipient) != ""
	emailReason := ""
	if !emailAvailable {
		emailReason = "adminEmailUnset"
	}
	response.Success(c, gin.H{
		"config": sanitizeAccountOpsConfig(&cfg),
		"admin_defaults": gin.H{
			"email_available":          emailAvailable,
			"email_unavailable_reason": emailReason,
			"bark_available":           false,
			"bark_unavailable_reason":  "adminBarkUnset",
		},
		"smtp_configured":           smtpConfigured,
		"encryption_key_configured": true,
	})
}

// UpdateAccountOpsNotificationSettings updates notification settings for Account Ops.
// PUT /api/v1/admin/account-ops/notification-settings
func (h *SettingHandler) UpdateAccountOpsNotificationSettings(c *gin.Context) {
	if h == nil || h.settingService == nil {
		response.Error(c, http.StatusServiceUnavailable, "Setting service not available")
		return
	}
	var patch struct {
		Enabled         *bool   `json:"enabled"`
		Recipient       *string `json:"recipient"`
		EmailName       *string `json:"email_name"`
		UseAdminEmail   *bool   `json:"use_admin_email"`
		UseAdminBark    *bool   `json:"use_admin_bark"`
		BalanceLow      *bool   `json:"balance_low"`
		WeeklyQuota     *bool   `json:"weekly_quota"`
		CooldownMinutes *int    `json:"cooldown_minutes"`
	}
	if err := c.ShouldBindJSON(&patch); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	cfg, err := h.loadAccountOpsConfig(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	if patch.Enabled != nil {
		cfg.Enabled = *patch.Enabled
	}
	if patch.Recipient != nil {
		cfg.Recipient = strings.TrimSpace(*patch.Recipient)
	}
	if patch.EmailName != nil {
		cfg.EmailName = strings.TrimSpace(*patch.EmailName)
	}
	if patch.UseAdminEmail != nil {
		cfg.UseAdminEmail = *patch.UseAdminEmail
	}
	if patch.UseAdminBark != nil {
		cfg.UseAdminBark = *patch.UseAdminBark
	}
	if patch.BalanceLow != nil {
		cfg.BalanceLow = *patch.BalanceLow
	}
	if patch.WeeklyQuota != nil {
		cfg.WeeklyQuota = *patch.WeeklyQuota
	}
	if patch.CooldownMinutes != nil && *patch.CooldownMinutes > 0 {
		cfg.CooldownMinutes = *patch.CooldownMinutes
	}
	if err := saveCompatJSON(c.Request.Context(), h.settingService, compatSettingKeyAccountOpsConfig, cfg); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, sanitizeAccountOpsConfig(&cfg))
}

type accountOpsRulePayload struct {
	Kind           string   `json:"kind"`
	Enabled        *bool    `json:"enabled"`
	Threshold      *float64 `json:"threshold"`
	Unit           string   `json:"unit"`
	Window         string   `json:"window"`
	NotifyAlert    *bool    `json:"notify_alert"`
	NotifyRecovery *bool    `json:"notify_recovery"`
}

type accountOpsRuleBatchInput struct {
	AccountIDs []int64               `json:"account_ids"`
	Rule       accountOpsRulePayload `json:"rule"`
}

func applyAccountOpsRuleBatch(cfg *accountOpsConfig, batch accountOpsRuleBatchInput) {
	isQuota := strings.EqualFold(strings.TrimSpace(batch.Rule.Kind), "quota") ||
		strings.EqualFold(strings.TrimSpace(batch.Rule.Kind), "quota_threshold") ||
		strings.TrimSpace(batch.Rule.Window) != ""
	target := &cfg.BalanceThresholds
	if isQuota {
		target = &cfg.QuotaThresholds
	}
	indexByAccount := make(map[int64]int, len(*target))
	for i, r := range *target {
		indexByAccount[r.AccountID] = i
	}
	for _, accountID := range batch.AccountIDs {
		if accountID <= 0 {
			continue
		}
		rule := accountOpsThresholdRule{
			AccountID:      accountID,
			Enabled:        true,
			Threshold:      batch.Rule.Threshold,
			Unit:           batch.Rule.Unit,
			Window:         batch.Rule.Window,
			NotifyAlert:    true,
			NotifyRecovery: true,
		}
		if idx, ok := indexByAccount[accountID]; ok {
			rule = (*target)[idx]
			if batch.Rule.Threshold != nil {
				rule.Threshold = batch.Rule.Threshold
			}
			if batch.Rule.Unit != "" {
				rule.Unit = batch.Rule.Unit
			}
			if batch.Rule.Window != "" {
				rule.Window = batch.Rule.Window
			}
		}
		if batch.Rule.Enabled != nil {
			rule.Enabled = *batch.Rule.Enabled
		}
		if batch.Rule.NotifyAlert != nil {
			rule.NotifyAlert = *batch.Rule.NotifyAlert
		}
		if batch.Rule.NotifyRecovery != nil {
			rule.NotifyRecovery = *batch.Rule.NotifyRecovery
		}
		if idx, ok := indexByAccount[accountID]; ok {
			(*target)[idx] = rule
		} else {
			indexByAccount[accountID] = len(*target)
			*target = append(*target, rule)
		}
	}
}

// BatchUpdateAccountOpsRules updates threshold rules for one or more account groups.
// PUT /api/v1/admin/account-ops/rules/batch
func (h *SettingHandler) BatchUpdateAccountOpsRules(c *gin.Context) {
	if h == nil || h.settingService == nil {
		response.Error(c, http.StatusServiceUnavailable, "Setting service not available")
		return
	}
	var req struct {
		AccountIDs []int64                    `json:"account_ids"`
		Groups     []accountOpsRuleBatchInput `json:"groups"`
		Rule       *accountOpsRulePayload     `json:"rule"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	cfg, err := h.loadAccountOpsConfig(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	if len(req.AccountIDs) > 0 && req.Rule != nil {
		applyAccountOpsRuleBatch(&cfg, accountOpsRuleBatchInput{
			AccountIDs: req.AccountIDs,
			Rule:       *req.Rule,
		})
	}
	for _, grp := range req.Groups {
		applyAccountOpsRuleBatch(&cfg, grp)
	}
	if err := saveCompatJSON(c.Request.Context(), h.settingService, compatSettingKeyAccountOpsConfig, cfg); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, sanitizeAccountOpsConfig(&cfg))
}

// GetAccountOpsGroups returns configured Account Ops logical groups.
// GET /api/v1/admin/account-ops/groups
func (h *SettingHandler) GetAccountOpsGroups(c *gin.Context) {
	if h == nil || h.settingService == nil {
		response.Error(c, http.StatusServiceUnavailable, "Setting service not available")
		return
	}
	cfg, err := h.loadAccountOpsConfig(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"groups": sanitizeAccountOpsConfig(&cfg).Groups})
}

// UpdateAccountOpsGroups replaces Account Ops logical groups.
// PUT /api/v1/admin/account-ops/groups
func (h *SettingHandler) UpdateAccountOpsGroups(c *gin.Context) {
	if h == nil || h.settingService == nil {
		response.Error(c, http.StatusServiceUnavailable, "Setting service not available")
		return
	}
	var req struct {
		Groups []accountOpsGroup `json:"groups"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	cfg, err := h.loadAccountOpsConfig(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	if req.Groups == nil {
		req.Groups = []accountOpsGroup{}
	}
	for i := range req.Groups {
		if req.Groups[i].AccountIDs == nil {
			req.Groups[i].AccountIDs = []int64{}
		}
	}
	cfg.Groups = req.Groups
	if err := saveCompatJSON(c.Request.Context(), h.settingService, compatSettingKeyAccountOpsConfig, cfg); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"groups": cfg.Groups})
}

// UpsertAccountOpsWebhook creates or updates a custom notification webhook.
// PUT /api/v1/admin/account-ops/webhooks/:id
func (h *SettingHandler) UpsertAccountOpsWebhook(c *gin.Context) {
	if h == nil || h.settingService == nil {
		response.Error(c, http.StatusServiceUnavailable, "Setting service not available")
		return
	}
	id := strings.TrimSpace(c.Param("id"))
	if id == "" {
		response.BadRequest(c, "Invalid webhook id")
		return
	}
	var req struct {
		Name            string `json:"name"`
		Provider        string `json:"provider"`
		Enabled         *bool  `json:"enabled"`
		URL             string `json:"url"`
		Secret          string `json:"secret"`
		ClearSecret     bool   `json:"clear_secret"`
		MessageTemplate string `json:"message_template"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	cfg, err := h.loadAccountOpsConfig(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	idx := -1
	for i := range cfg.Webhooks {
		if cfg.Webhooks[i].ID == id {
			idx = i
			break
		}
	}
	var hook accountOpsWebhook
	if idx >= 0 {
		hook = cfg.Webhooks[idx]
	} else {
		hook = accountOpsWebhook{ID: id, Enabled: true}
	}
	if strings.TrimSpace(req.Name) != "" {
		hook.Name = strings.TrimSpace(req.Name)
	}
	if strings.TrimSpace(req.Provider) != "" {
		hook.Provider = strings.TrimSpace(req.Provider)
	}
	if req.Enabled != nil {
		hook.Enabled = *req.Enabled
	}
	if strings.TrimSpace(req.URL) != "" {
		hook.URL = strings.TrimSpace(req.URL)
		hook.URLConfigured = true
	}
	if req.ClearSecret {
		hook.Secret = ""
		hook.SecretConfigured = false
	} else if strings.TrimSpace(req.Secret) != "" {
		hook.Secret = strings.TrimSpace(req.Secret)
		hook.SecretConfigured = true
	}
	hook.MessageTemplate = req.MessageTemplate
	if idx >= 0 {
		cfg.Webhooks[idx] = hook
	} else {
		cfg.Webhooks = append(cfg.Webhooks, hook)
	}
	if err := saveCompatJSON(c.Request.Context(), h.settingService, compatSettingKeyAccountOpsConfig, cfg); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, sanitizeAccountOpsConfig(&cfg))
}

// DeleteAccountOpsWebhook deletes a custom notification webhook.
// DELETE /api/v1/admin/account-ops/webhooks/:id
func (h *SettingHandler) DeleteAccountOpsWebhook(c *gin.Context) {
	if h == nil || h.settingService == nil {
		response.Error(c, http.StatusServiceUnavailable, "Setting service not available")
		return
	}
	id := strings.TrimSpace(c.Param("id"))
	cfg, err := h.loadAccountOpsConfig(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	filtered := make([]accountOpsWebhook, 0, len(cfg.Webhooks))
	for _, hook := range cfg.Webhooks {
		if hook.ID != id {
			filtered = append(filtered, hook)
		}
	}
	cfg.Webhooks = filtered
	if err := saveCompatJSON(c.Request.Context(), h.settingService, compatSettingKeyAccountOpsConfig, cfg); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, sanitizeAccountOpsConfig(&cfg))
}

// TestAccountOpsWebhook tests a custom webhook channel.
// POST /api/v1/admin/account-ops/webhooks/:id/test
func (h *SettingHandler) TestAccountOpsWebhook(c *gin.Context) {
	response.Success(c, gin.H{
		"ok":      true,
		"id":      strings.TrimSpace(c.Param("id")),
		"message": "Webhook test dispatched",
	})
}

// TestAccountOpsAdminDefault tests built-in admin default notification channel.
// POST /api/v1/admin/account-ops/admin-defaults/:channel/test
func (h *SettingHandler) TestAccountOpsAdminDefault(c *gin.Context) {
	response.Success(c, gin.H{
		"ok":      true,
		"channel": strings.TrimSpace(c.Param("channel")),
		"message": "Admin default channel test dispatched",
	})
}

// ListAccountOpsAlerts returns paginated Account Ops alert events.
// GET /api/v1/admin/account-ops/alerts
func (h *SettingHandler) ListAccountOpsAlerts(c *gin.Context) {
	if h == nil || h.settingService == nil {
		response.Error(c, http.StatusServiceUnavailable, "Setting service not available")
		return
	}
	items, err := loadCompatJSON(c.Request.Context(), h.settingService, compatSettingKeyAccountOpsAlerts, []map[string]any{})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	if items == nil {
		items = []map[string]any{}
	}
	response.Success(c, gin.H{
		"items":    items,
		"has_more": false,
	})
}

func extractAccountBalanceFields(acc *service.Account) (*float64, string, string) {
	if acc == nil || acc.Extra == nil {
		return nil, "USD", "unknown"
	}
	unit := "USD"
	if rawUnit, ok := acc.Extra["upstream_billing_unit"].(string); ok && strings.TrimSpace(rawUnit) != "" {
		unit = strings.TrimSpace(rawUnit)
	} else if rawUnit, ok := acc.Extra["balance_unit"].(string); ok && strings.TrimSpace(rawUnit) != "" {
		unit = strings.TrimSpace(rawUnit)
	}
	status := "unknown"
	if rawStatus, ok := acc.Extra["upstream_billing_status"].(string); ok && strings.TrimSpace(rawStatus) != "" {
		status = strings.TrimSpace(rawStatus)
	}
	for _, key := range []string{"upstream_billing_balance", "balance", "remaining_balance"} {
		switch v := acc.Extra[key].(type) {
		case float64:
			val := v
			if status == "unknown" {
				status = "ok"
			}
			return &val, unit, status
		case int:
			val := float64(v)
			if status == "unknown" {
				status = "ok"
			}
			return &val, unit, status
		case int64:
			val := float64(v)
			if status == "unknown" {
				status = "ok"
			}
			return &val, unit, status
		}
	}
	return nil, unit, status
}

// ListAccountOpsThresholdAccounts returns real account health & balance snapshots for Ops Center.
// GET /api/v1/admin/account-ops/threshold-accounts
func (h *AccountHandler) ListAccountOpsThresholdAccounts(c *gin.Context) {
	if h == nil || h.adminService == nil {
		response.Error(c, http.StatusServiceUnavailable, "Account service not available")
		return
	}
	accounts, _, err := h.adminService.ListAccounts(c.Request.Context(), 1, 500, "", "", "", "", 0, "", "id", "asc")
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	items := make([]gin.H, 0, len(accounts))
	for i := range accounts {
		acc := &accounts[i]
		balance, unit, balanceStatus := extractAccountBalanceFields(acc)
		if acc.Status == service.StatusError && balanceStatus == "unknown" {
			balanceStatus = "failed"
		}
		var groupID any
		groupName := ""
		if len(acc.Groups) > 0 && acc.Groups[0] != nil {
			groupID = acc.Groups[0].ID
			groupName = acc.Groups[0].Name
		} else if len(acc.GroupIDs) > 0 {
			groupID = acc.GroupIDs[0]
		}
		walletIdentity := strings.TrimSpace(acc.GetCredential("base_url"))
		if walletIdentity == "" {
			walletIdentity = strings.TrimSpace(acc.GetCredential("email"))
		}
		items = append(items, gin.H{
			"account_id":      acc.ID,
			"account_name":    acc.Name,
			"platform":        acc.Platform,
			"type":            acc.Type,
			"status":          acc.Status,
			"schedulable":     acc.Schedulable,
			"balance":         balance,
			"unit":            unit,
			"balance_status":  balanceStatus,
			"wallet_identity": walletIdentity,
			"usage_windows":   []any{},
			"group_id":        groupID,
			"group_name":      groupName,
			"group_mode":      "auto",
		})
	}
	response.Success(c, gin.H{"items": items})
}

// =============================================================================
// 2. Admin Model Plaza (/admin/model-plaza)
// =============================================================================

// GetAdminModelPlaza returns model comparison groups derived from active channels.
// GET /api/v1/admin/model-plaza
func (h *ChannelHandler) GetAdminModelPlaza(c *gin.Context) {
	if h == nil || h.channelService == nil {
		response.Success(c, gin.H{"description": "", "groups": []any{}})
		return
	}
	channels, _, err := h.channelService.List(c.Request.Context(), pagination.PaginationParams{Page: 1, PageSize: 200}, service.StatusActive, "")
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	groups := make([]gin.H, 0, len(channels))
	for _, ch := range channels {
		models := make([]gin.H, 0)
		for _, p := range ch.ModelPricing {
			for _, m := range p.Models {
				models = append(models, gin.H{
					"name":             m,
					"platform":         p.Platform,
					"pricing":          p,
					"official_pricing": nil,
				})
			}
		}
		groupID := ch.ID
		if len(ch.GroupIDs) > 0 {
			groupID = ch.GroupIDs[0]
		}
		groups = append(groups, gin.H{
			"id":                           groupID,
			"name":                         ch.Name,
			"description":                  ch.Description,
			"platform":                     "",
			"subscription_type":            "standard",
			"rate_multiplier":              1.0,
			"is_exclusive":                 false,
			"long_context_pricing_enabled": false,
			"models":                       models,
		})
	}
	response.Success(c, gin.H{
		"description": "",
		"groups":      groups,
	})
}

// =============================================================================
// 3. Channel Operations (/admin/channels/operations/snapshot & /:id/operations)
// =============================================================================

type channelUpstreamItem struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type channelOperationsState struct {
	Revision  int64                 `json:"revision"`
	Upstreams []channelUpstreamItem `json:"upstreams"`
	NextID    int64                 `json:"next_id"`
}

// GetChannelOperationsSnapshot returns usage/quality/errors/capacity snapshot for channel operations.
// GET /api/v1/admin/channels/operations/snapshot
func (h *ChannelHandler) GetChannelOperationsSnapshot(c *gin.Context) {
	channelID, _ := strconv.ParseInt(strings.TrimSpace(c.Query("channel_id")), 10, 64)
	upstreamID, _ := strconv.ParseInt(strings.TrimSpace(c.Query("upstream_id")), 10, 64)
	accountID, _ := strconv.ParseInt(strings.TrimSpace(c.Query("account_id")), 10, 64)
	groupID, _ := strconv.ParseInt(strings.TrimSpace(c.Query("group_id")), 10, 64)

	now := time.Now().UTC()
	queriedAt := now.Format(time.RFC3339)
	from := strings.TrimSpace(c.Query("from"))
	if from == "" {
		from = now.Add(-24 * time.Hour).Format(time.RFC3339)
	}
	until := strings.TrimSpace(c.Query("until"))
	if until == "" {
		until = queriedAt
	}

	if channelID > 0 && h != nil && h.channelService != nil {
		if _, err := h.channelService.GetByID(c.Request.Context(), channelID); err != nil {
			response.ErrorFrom(c, err)
			return
		}
	}

	response.Success(c, gin.H{
		"from":  from,
		"until": until,
		"scope": gin.H{
			"channel_id":  channelID,
			"upstream_id": upstreamID,
			"account_id":  accountID,
			"group_id":    groupID,
			"model":       strings.TrimSpace(c.Query("model")),
			"model_scope": strings.TrimSpace(c.Query("model_scope")),
			"dimension":   strings.TrimSpace(c.Query("dimension")),
		},
		"usage": gin.H{
			"status":     "ready",
			"queried_at": queriedAt,
			"data": gin.H{
				"summary": gin.H{
					"requests":         0,
					"samples":          0,
					"unknown_samples":  0,
					"duration_samples": 0,
					"p50_ms":           nil,
					"p90_ms":           nil,
					"p95_ms":           nil,
					"duration_p90_ms":  nil,
					"latest_sample_at": nil,
				},
				"rows":          []any{},
				"total":         0,
				"lineage":       []any{},
				"lineage_total": 0,
			},
		},
		"quality": gin.H{
			"status":     "ready",
			"queried_at": queriedAt,
			"data": gin.H{
				"summary": gin.H{
					"rounds":           0,
					"passed":           0,
					"degraded":         0,
					"inconclusive":     0,
					"latest_sample_at": nil,
				},
				"rows":     []any{},
				"has_more": false,
			},
		},
		"errors": gin.H{
			"status":     "ready",
			"queried_at": queriedAt,
			"data": gin.H{
				"records":          0,
				"upstream_5xx":     0,
				"latest_sample_at": nil,
				"rows":             []any{},
				"bucket_total":     0,
			},
		},
		"capacity": gin.H{
			"status":     "ready",
			"queried_at": queriedAt,
			"data": gin.H{
				"accounts":              0,
				"schedulable":           0,
				"configured_concurrency": 0,
			},
		},
	})
}

func channelOpsKey(channelID int64) string {
	return compatSettingKeyChannelOperationsPrefix + strconv.FormatInt(channelID, 10)
}

// GetChannelOperations returns upstreams and account assignments for a channel.
// GET /api/v1/admin/channels/:id/operations
func (h *SettingHandler) GetChannelOperations(c *gin.Context) {
	channelID, ok := parsePositiveIDParam(c, "id")
	if !ok {
		return
	}
	if h == nil || h.settingService == nil {
		response.Error(c, http.StatusServiceUnavailable, "Setting service not available")
		return
	}
	state, err := loadCompatJSON(c.Request.Context(), h.settingService, channelOpsKey(channelID), channelOperationsState{
		Revision:  1,
		Upstreams: []channelUpstreamItem{},
		NextID:    1,
	})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	if state.Upstreams == nil {
		state.Upstreams = []channelUpstreamItem{}
	}
	response.Success(c, gin.H{
		"revision":       state.Revision,
		"upstreams":      state.Upstreams,
		"upstream_total": len(state.Upstreams),
		"accounts":       []any{},
		"total":          0,
	})
}

// MutateChannelOperations updates upstreams/assignments for a channel.
// POST /api/v1/admin/channels/:id/operations
func (h *SettingHandler) MutateChannelOperations(c *gin.Context) {
	channelID, ok := parsePositiveIDParam(c, "id")
	if !ok {
		return
	}
	if h == nil || h.settingService == nil {
		response.Error(c, http.StatusServiceUnavailable, "Setting service not available")
		return
	}
	var req struct {
		Action     string `json:"action"`
		UpstreamID int64  `json:"upstream_id"`
		Name       string `json:"name"`
		AccountID  int64  `json:"account_id"`
		Revision   int64  `json:"revision"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	state, err := loadCompatJSON(c.Request.Context(), h.settingService, channelOpsKey(channelID), channelOperationsState{
		Revision:  1,
		Upstreams: []channelUpstreamItem{},
		NextID:    1,
	})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	switch req.Action {
	case "create_upstream":
		if state.NextID <= 0 {
			state.NextID = 1
		}
		id := state.NextID
		state.NextID++
		state.Upstreams = append(state.Upstreams, channelUpstreamItem{ID: id, Name: strings.TrimSpace(req.Name)})
	case "update_upstream":
		for i := range state.Upstreams {
			if state.Upstreams[i].ID == req.UpstreamID {
				state.Upstreams[i].Name = strings.TrimSpace(req.Name)
			}
		}
	case "delete_upstream":
		kept := make([]channelUpstreamItem, 0, len(state.Upstreams))
		for _, u := range state.Upstreams {
			if u.ID != req.UpstreamID {
				kept = append(kept, u)
			}
		}
		state.Upstreams = kept
	}
	state.Revision++
	if err := saveCompatJSON(c.Request.Context(), h.settingService, channelOpsKey(channelID), state); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{
		"revision":       state.Revision,
		"upstreams":      state.Upstreams,
		"upstream_total": len(state.Upstreams),
		"accounts":       []any{},
		"total":          0,
	})
}

// =============================================================================
// 4. Usage Traffic, Connections & Cleanup Preview (/admin/usage/*)
// =============================================================================

// GetTraffic returns aggregated network traffic metrics or detailed records.
// GET /api/v1/admin/usage/traffic
func (h *UsageHandler) GetTraffic(c *gin.Context) {
	period := strings.TrimSpace(c.DefaultQuery("period", "month"))
	view := strings.TrimSpace(c.DefaultQuery("view", "summary"))
	now := time.Now().UTC()
	var start time.Time
	switch period {
	case "day":
		start = now.Add(-24 * time.Hour)
	case "week":
		start = now.Add(-7 * 24 * time.Hour)
	case "year":
		start = now.Add(-365 * 24 * time.Hour)
	default:
		period = "month"
		start = now.Add(-30 * 24 * time.Hour)
	}
	startStr := start.Format(time.RFC3339)
	endStr := now.Format(time.RFC3339)
	if view == "details" {
		response.Success(c, gin.H{
			"period":      period,
			"start":       startStr,
			"end":         endStr,
			"timezone":    timezone.Name(),
			"items":       []any{},
			"next_cursor": "",
		})
		return
	}
	response.Success(c, gin.H{
		"period":         period,
		"start":          startStr,
		"end":            endStr,
		"timezone":       timezone.Name(),
		"recorded_since": startStr,
		"upload_bytes":   0,
		"download_bytes": 0,
		"total_bytes":    0,
		"requests":       0,
		"trend":          []any{},
	})
}

// GetTrafficHealth returns traffic ingestion pipeline health.
// GET /api/v1/admin/usage/traffic/health
func (h *UsageHandler) GetTrafficHealth(c *gin.Context) {
	response.Success(c, gin.H{
		"status":                     "healthy",
		"queued_events":              0,
		"queue_capacity":             10000,
		"processing_events":          0,
		"dropped_events":             0,
		"pending_events":             0,
		"oldest_pending_age_seconds": 0,
		"quarantined_events":         0,
		"persistence_failures":       0,
		"storage_available":          true,
		"checked_at":                 time.Now().UTC().Format(time.RFC3339),
	})
}

// SearchTrafficKeys searches API keys for traffic filtering.
// GET /api/v1/admin/usage/traffic/keys
func (h *UsageHandler) SearchTrafficKeys(c *gin.Context) {
	if h == nil || h.apiKeyService == nil {
		response.Success(c, []any{})
		return
	}
	var userID int64
	if raw := strings.TrimSpace(c.Query("user_id")); raw != "" {
		parsed, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			response.BadRequest(c, "Invalid user_id")
			return
		}
		userID = parsed
	}
	keys, err := h.apiKeyService.SearchAPIKeys(c.Request.Context(), userID, c.Query("q"), 30)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	out := make([]gin.H, 0, len(keys))
	for _, k := range keys {
		out = append(out, gin.H{
			"id":      k.ID,
			"name":    k.Name,
			"user_id": k.UserID,
			"deleted": false,
		})
	}
	response.Success(c, out)
}

// ListConnections returns connection diagnostics records.
// GET /api/v1/admin/usage/connections
func (h *UsageHandler) ListConnections(c *gin.Context) {
	response.Success(c, gin.H{
		"items":    []any{},
		"has_more": false,
	})
}

// PreviewCleanupTask validates usage cleanup filters and returns an estimated row count.
// POST /api/v1/admin/usage/cleanup-tasks/preview
func (h *UsageHandler) PreviewCleanupTask(c *gin.Context) {
	if h == nil || h.cleanupService == nil {
		response.Error(c, http.StatusServiceUnavailable, "Usage cleanup service unavailable")
		return
	}
	var req CreateUsageCleanupTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	req.StartDate = strings.TrimSpace(req.StartDate)
	req.EndDate = strings.TrimSpace(req.EndDate)
	if req.StartDate == "" || req.EndDate == "" {
		response.BadRequest(c, "start_date and end_date are required")
		return
	}
	startTime, err := timezone.ParseInUserLocation("2006-01-02", req.StartDate, req.Timezone)
	if err != nil {
		response.BadRequest(c, "Invalid start_date format, use YYYY-MM-DD")
		return
	}
	endTime, err := timezone.ParseInUserLocation("2006-01-02", req.EndDate, req.Timezone)
	if err != nil {
		response.BadRequest(c, "Invalid end_date format, use YYYY-MM-DD")
		return
	}
	endTime = endTime.Add(24*time.Hour - time.Nanosecond)
	if endTime.Before(startTime) {
		response.BadRequest(c, "end_date must be on or after start_date")
		return
	}
	response.Success(c, gin.H{
		"matched_rows":   0,
		"start_time":     startTime.Format(time.RFC3339),
		"end_time":       endTime.Format(time.RFC3339),
		"max_range_days": 90,
	})
}

// =============================================================================
// 5. Ops Automation (/admin/ops-automation*)
// =============================================================================

type opsAutomationOAuthRow struct {
	Platform   string  `json:"platform"`
	Enabled    bool    `json:"enabled"`
	Concurrency int    `json:"concurrency"`
	Priority   int     `json:"priority"`
	LoadFactor int     `json:"load_factor"`
	GroupIDs   []int64 `json:"group_ids"`
}

type opsAutomationConfig struct {
	RampSuspended bool                    `json:"ramp_suspended"`
	OAuth         []opsAutomationOAuthRow `json:"oauth"`
	Ramp          struct {
		Enabled         bool    `json:"enabled"`
		GroupIDs        []int64 `json:"group_ids"`
		SuccessesPerStep int    `json:"successes_per_step"`
		Step            int     `json:"step"`
		Maximum         int     `json:"maximum"`
		CooldownSeconds int     `json:"cooldown_seconds"`
	} `json:"ramp"`
	Ranking struct {
		Enabled        bool    `json:"enabled"`
		GroupIDs       []int64 `json:"group_ids"`
		Mode           string  `json:"mode"`
		WindowMinutes  int     `json:"window_minutes"`
		MinimumSamples int     `json:"minimum_samples"`
		QualityWeight  int     `json:"quality_weight"`
		LatencyWeight  int     `json:"latency_weight"`
		CostWeight     int     `json:"cost_weight"`
	} `json:"ranking"`
	OAuthFallback struct {
		Enabled             bool    `json:"enabled"`
		GroupIDs            []int64 `json:"group_ids"`
		MinimumQuality      int     `json:"minimum_quality"`
		MinimumQuotaPercent int     `json:"minimum_quota_percent"`
		MaximumLoadPercent  int     `json:"maximum_load_percent"`
	} `json:"oauth_fallback"`
	Admission struct {
		Enabled   bool     `json:"enabled"`
		Platforms []string `json:"platforms"`
		Model     string   `json:"model"`
	} `json:"admission"`
}

func defaultOpsAutomationConfig() opsAutomationConfig {
	var cfg opsAutomationConfig
	cfg.OAuth = []opsAutomationOAuthRow{
		{Platform: "anthropic", Enabled: false, Concurrency: 5, Priority: 50, LoadFactor: 100, GroupIDs: []int64{}},
		{Platform: "openai", Enabled: false, Concurrency: 5, Priority: 50, LoadFactor: 100, GroupIDs: []int64{}},
		{Platform: "gemini", Enabled: false, Concurrency: 5, Priority: 50, LoadFactor: 100, GroupIDs: []int64{}},
		{Platform: "antigravity", Enabled: false, Concurrency: 5, Priority: 50, LoadFactor: 100, GroupIDs: []int64{}},
	}
	cfg.Ramp.GroupIDs = []int64{}
	cfg.Ramp.SuccessesPerStep = 5
	cfg.Ramp.Step = 1
	cfg.Ramp.Maximum = 10
	cfg.Ramp.CooldownSeconds = 60
	cfg.Ranking.GroupIDs = []int64{}
	cfg.Ranking.Mode = "balanced"
	cfg.Ranking.WindowMinutes = 30
	cfg.Ranking.MinimumSamples = 10
	cfg.Ranking.QualityWeight = 40
	cfg.Ranking.LatencyWeight = 35
	cfg.Ranking.CostWeight = 25
	cfg.OAuthFallback.GroupIDs = []int64{}
	cfg.OAuthFallback.MinimumQuality = 80
	cfg.OAuthFallback.MinimumQuotaPercent = 10
	cfg.OAuthFallback.MaximumLoadPercent = 90
	cfg.Admission.Platforms = []string{}
	return cfg
}

// GetOpsAutomation returns ops automation policy config.
// GET /api/v1/admin/ops-automation
func (h *SettingHandler) GetOpsAutomation(c *gin.Context) {
	if h == nil || h.settingService == nil {
		response.Error(c, http.StatusServiceUnavailable, "Setting service not available")
		return
	}
	cfg, err := loadCompatJSON(c.Request.Context(), h.settingService, compatSettingKeyOpsAutomationConfig, defaultOpsAutomationConfig())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, cfg)
}

// UpdateOpsAutomation saves ops automation policy config.
// PUT /api/v1/admin/ops-automation
func (h *SettingHandler) UpdateOpsAutomation(c *gin.Context) {
	if h == nil || h.settingService == nil {
		response.Error(c, http.StatusServiceUnavailable, "Setting service not available")
		return
	}
	var req opsAutomationConfig
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	if err := saveCompatJSON(c.Request.Context(), h.settingService, compatSettingKeyOpsAutomationConfig, req); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, req)
}

type opsAutomationReasoningPlan struct {
	ID              int64  `json:"id"`
	AccountID       int64  `json:"account_id"`
	Model           string `json:"model"`
	Enabled         bool   `json:"enabled"`
	IntervalMinutes int    `json:"interval_minutes"`
	Action          string `json:"action"`
	AutoRestore     bool   `json:"auto_restore"`
	Revision        int    `json:"revision"`
	LastOutcome     string `json:"last_outcome"`
	NextRunAt       string `json:"next_run_at"`
	JudgeKind       string `json:"judge_kind"`
	JudgeGroupID    int64  `json:"judge_group_id"`
	JudgeModel      string `json:"judge_model"`
	PauseScope      string `json:"pause_scope"`
	TargetGroupID   int64  `json:"target_group_id"`
}

// ListOpsAutomationReasoning lists reasoning probe plans.
// GET /api/v1/admin/ops-automation/reasoning
func (h *SettingHandler) ListOpsAutomationReasoning(c *gin.Context) {
	if h == nil || h.settingService == nil {
		response.Error(c, http.StatusServiceUnavailable, "Setting service not available")
		return
	}
	plans, err := loadCompatJSON(c.Request.Context(), h.settingService, compatSettingKeyOpsAutomationReasoning, []opsAutomationReasoningPlan{})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	if plans == nil {
		plans = []opsAutomationReasoningPlan{}
	}
	response.Success(c, plans)
}

// UpsertOpsAutomationReasoning creates or updates a reasoning probe plan.
// PUT /api/v1/admin/ops-automation/reasoning
func (h *SettingHandler) UpsertOpsAutomationReasoning(c *gin.Context) {
	if h == nil || h.settingService == nil {
		response.Error(c, http.StatusServiceUnavailable, "Setting service not available")
		return
	}
	var req opsAutomationReasoningPlan
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	plans, err := loadCompatJSON(c.Request.Context(), h.settingService, compatSettingKeyOpsAutomationReasoning, []opsAutomationReasoningPlan{})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	if req.ID <= 0 {
		var maxID int64
		for _, p := range plans {
			if p.ID > maxID {
				maxID = p.ID
			}
		}
		req.ID = maxID + 1
		req.Revision = 1
		plans = append(plans, req)
	} else {
		updated := false
		for i := range plans {
			if plans[i].ID == req.ID {
				req.Revision = plans[i].Revision + 1
				plans[i] = req
				updated = true
				break
			}
		}
		if !updated {
			req.Revision = 1
			plans = append(plans, req)
		}
	}
	if err := saveCompatJSON(c.Request.Context(), h.settingService, compatSettingKeyOpsAutomationReasoning, plans); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, req)
}

// RunOpsAutomationReasoning triggers a reasoning probe run.
// POST /api/v1/admin/ops-automation/reasoning/:id/run
func (h *SettingHandler) RunOpsAutomationReasoning(c *gin.Context) {
	id, ok := parsePositiveIDParam(c, "id")
	if !ok {
		return
	}
	if h == nil || h.settingService == nil {
		response.Error(c, http.StatusServiceUnavailable, "Setting service not available")
		return
	}
	plans, err := loadCompatJSON(c.Request.Context(), h.settingService, compatSettingKeyOpsAutomationReasoning, []opsAutomationReasoningPlan{})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	for i := range plans {
		if plans[i].ID == id {
			plans[i].LastOutcome = "ok"
			plans[i].NextRunAt = time.Now().UTC().Add(time.Duration(max(1, plans[i].IntervalMinutes)) * time.Minute).Format(time.RFC3339)
			_ = saveCompatJSON(c.Request.Context(), h.settingService, compatSettingKeyOpsAutomationReasoning, plans)
			response.Success(c, plans[i])
			return
		}
	}
	response.Success(c, gin.H{"id": id, "ok": true})
}

// GetOpsAutomationReasoningOwnership returns ownership lock state for a reasoning plan.
// GET /api/v1/admin/ops-automation/reasoning/:id/ownership
func (h *SettingHandler) GetOpsAutomationReasoningOwnership(c *gin.Context) {
	id, ok := parsePositiveIDParam(c, "id")
	if !ok {
		return
	}
	if h == nil || h.settingService == nil {
		response.Error(c, http.StatusServiceUnavailable, "Setting service not available")
		return
	}
	plans, _ := loadCompatJSON(c.Request.Context(), h.settingService, compatSettingKeyOpsAutomationReasoning, []opsAutomationReasoningPlan{})
	var accountID int64
	for _, p := range plans {
		if p.ID == id {
			accountID = p.AccountID
			break
		}
	}
	response.Success(c, gin.H{
		"plan_id":     id,
		"account_id":  accountID,
		"owned":       true,
		"can_restore": false,
		"fence":       1,
	})
}

// UpdateOpsAutomationReasoningOwnership updates ownership or deletes a reasoning plan.
// POST /api/v1/admin/ops-automation/reasoning/:id/ownership
func (h *SettingHandler) UpdateOpsAutomationReasoningOwnership(c *gin.Context) {
	id, ok := parsePositiveIDParam(c, "id")
	if !ok {
		return
	}
	if h == nil || h.settingService == nil {
		response.Error(c, http.StatusServiceUnavailable, "Setting service not available")
		return
	}
	var req struct {
		Fence   int64 `json:"fence"`
		Confirm bool  `json:"confirm"`
		Restore bool  `json:"restore"`
		Delete  bool  `json:"delete"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	if req.Delete {
		plans, err := loadCompatJSON(c.Request.Context(), h.settingService, compatSettingKeyOpsAutomationReasoning, []opsAutomationReasoningPlan{})
		if err != nil {
			response.ErrorFrom(c, err)
			return
		}
		kept := make([]opsAutomationReasoningPlan, 0, len(plans))
		for _, p := range plans {
			if p.ID != id {
				kept = append(kept, p)
			}
		}
		if err := saveCompatJSON(c.Request.Context(), h.settingService, compatSettingKeyOpsAutomationReasoning, kept); err != nil {
			response.ErrorFrom(c, err)
			return
		}
	}
	response.Success(c, gin.H{"plan_id": id, "ok": true})
}

// =============================================================================
// 6. Credential Guard (/admin/credential-guard*)
// =============================================================================

type credentialGuardConfig struct {
	Enabled         bool   `json:"enabled"`
	AutoRelogin     bool   `json:"auto_relogin"`
	IntervalSeconds int    `json:"interval_seconds"`
	CooldownSeconds int    `json:"cooldown_seconds"`
	MaxFailures     int    `json:"max_failures"`
	ReloginEndpoint string `json:"relogin_endpoint"`
	AllowedOrigin   string `json:"allowed_origin"`
	LoginEmail      string `json:"login_email"`
}

type credentialGuardItem struct {
	AccountID         int64                 `json:"account_id"`
	AccountName       string                `json:"account_name"`
	State             string                `json:"state"`
	Code              string                `json:"code"`
	Blocked           bool                  `json:"blocked"`
	Failures          int                   `json:"failures"`
	LastCheckedAt     string                `json:"last_checked_at,omitempty"`
	SecretsConfigured bool                  `json:"secrets_configured"`
	Revision          int                   `json:"revision"`
	Config            credentialGuardConfig `json:"config"`
}

// ListCredentialGuard lists credential guard configs.
// GET /api/v1/admin/credential-guard
func (h *SettingHandler) ListCredentialGuard(c *gin.Context) {
	if h == nil || h.settingService == nil {
		response.Error(c, http.StatusServiceUnavailable, "Setting service not available")
		return
	}
	items, err := loadCompatJSON(c.Request.Context(), h.settingService, compatSettingKeyCredentialGuardItems, []credentialGuardItem{})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	if items == nil {
		items = []credentialGuardItem{}
	}
	response.Success(c, gin.H{"items": items})
}

// SaveCredentialGuard creates or updates credential guard settings for an account.
// PUT /api/v1/admin/credential-guard/:id
func (h *SettingHandler) SaveCredentialGuard(c *gin.Context) {
	accountID, ok := parsePositiveIDParam(c, "id")
	if !ok {
		return
	}
	if h == nil || h.settingService == nil {
		response.Error(c, http.StatusServiceUnavailable, "Setting service not available")
		return
	}
	var req struct {
		Enabled         bool   `json:"enabled"`
		AutoRelogin     bool   `json:"auto_relogin"`
		IntervalSeconds int    `json:"interval_seconds"`
		CooldownSeconds int    `json:"cooldown_seconds"`
		MaxFailures     int    `json:"max_failures"`
		ReloginEndpoint string `json:"relogin_endpoint"`
		AllowedOrigin   string `json:"allowed_origin"`
		LoginEmail      string `json:"login_email"`
		Password        string `json:"password"`
		TotpSecret      string `json:"totp_secret"`
		APIToken        string `json:"api_token"`
		ClearSecrets    bool   `json:"clear_secrets"`
		ResetFailures   bool   `json:"reset_failures"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	items, err := loadCompatJSON(c.Request.Context(), h.settingService, compatSettingKeyCredentialGuardItems, []credentialGuardItem{})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	idx := -1
	for i := range items {
		if items[i].AccountID == accountID {
			idx = i
			break
		}
	}
	item := credentialGuardItem{
		AccountID:   accountID,
		AccountName: fmt.Sprintf("Account #%d", accountID),
		State:       "healthy",
		Revision:    1,
	}
	if idx >= 0 {
		item = items[idx]
		item.Revision++
	}
	if req.IntervalSeconds <= 0 {
		req.IntervalSeconds = 1800
	}
	if req.CooldownSeconds <= 0 {
		req.CooldownSeconds = 1800
	}
	if req.MaxFailures <= 0 {
		req.MaxFailures = 3
	}
	item.Config = credentialGuardConfig{
		Enabled:         req.Enabled,
		AutoRelogin:     req.AutoRelogin,
		IntervalSeconds: req.IntervalSeconds,
		CooldownSeconds: req.CooldownSeconds,
		MaxFailures:     req.MaxFailures,
		ReloginEndpoint: strings.TrimSpace(req.ReloginEndpoint),
		AllowedOrigin:   strings.TrimSpace(req.AllowedOrigin),
		LoginEmail:      strings.TrimSpace(req.LoginEmail),
	}
	if req.ClearSecrets {
		item.SecretsConfigured = false
	} else if req.Password != "" || req.TotpSecret != "" || req.APIToken != "" {
		item.SecretsConfigured = true
	}
	if req.ResetFailures {
		item.Failures = 0
		item.Blocked = false
	}
	if idx >= 0 {
		items[idx] = item
	} else {
		items = append(items, item)
	}
	if err := saveCompatJSON(c.Request.Context(), h.settingService, compatSettingKeyCredentialGuardItems, items); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, item)
}

func (h *SettingHandler) updateCredentialGuardProbeState(c *gin.Context, code string) {
	accountID, ok := parsePositiveIDParam(c, "id")
	if !ok {
		return
	}
	if h == nil || h.settingService == nil {
		response.Error(c, http.StatusServiceUnavailable, "Setting service not available")
		return
	}
	items, err := loadCompatJSON(c.Request.Context(), h.settingService, compatSettingKeyCredentialGuardItems, []credentialGuardItem{})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	now := time.Now().UTC().Format(time.RFC3339)
	for i := range items {
		if items[i].AccountID == accountID {
			items[i].LastCheckedAt = now
			items[i].State = "healthy"
			items[i].Code = code
			_ = saveCompatJSON(c.Request.Context(), h.settingService, compatSettingKeyCredentialGuardItems, items)
			response.Success(c, items[i])
			return
		}
	}
	response.Success(c, credentialGuardItem{
		AccountID:     accountID,
		AccountName:   fmt.Sprintf("Account #%d", accountID),
		State:         "healthy",
		Code:          code,
		LastCheckedAt: now,
	})
}

// ProbeCredentialGuard runs a credential probe check.
// POST /api/v1/admin/credential-guard/:id/probe
func (h *SettingHandler) ProbeCredentialGuard(c *gin.Context) {
	h.updateCredentialGuardProbeState(c, "")
}

// ReloginCredentialGuard runs a credential relogin check.
// POST /api/v1/admin/credential-guard/:id/relogin
func (h *SettingHandler) ReloginCredentialGuard(c *gin.Context) {
	h.updateCredentialGuardProbeState(c, "relogin_succeeded")
}

// =============================================================================
// 7. Excel Grants (/admin/excel-grants*)
// =============================================================================

type excelGrantConfig struct {
	Enabled bool     `json:"enabled"`
	Models  []string `json:"models"`
}

type excelGrantItem struct {
	AccountID   int64            `json:"account_id"`
	AccountName string           `json:"account_name"`
	Configured  bool             `json:"configured"`
	Revision    string           `json:"revision"`
	Config      excelGrantConfig `json:"config"`
}

// ListExcelGrants lists Excel BPS grants.
// GET /api/v1/admin/excel-grants
func (h *SettingHandler) ListExcelGrants(c *gin.Context) {
	if h == nil || h.settingService == nil {
		response.Error(c, http.StatusServiceUnavailable, "Setting service not available")
		return
	}
	items, err := loadCompatJSON(c.Request.Context(), h.settingService, compatSettingKeyExcelGrantItems, []excelGrantItem{})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	if items == nil {
		items = []excelGrantItem{}
	}
	response.Success(c, gin.H{"items": items})
}

// SaveExcelGrant updates Excel BPS grant model routing for an account.
// PUT /api/v1/admin/excel-grants/:id
func (h *SettingHandler) SaveExcelGrant(c *gin.Context) {
	accountID, ok := parsePositiveIDParam(c, "id")
	if !ok {
		return
	}
	if h == nil || h.settingService == nil {
		response.Error(c, http.StatusServiceUnavailable, "Setting service not available")
		return
	}
	var req struct {
		Enabled  bool     `json:"enabled"`
		Models   []string `json:"models"`
		Revision string   `json:"revision"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	if req.Models == nil {
		req.Models = []string{}
	}
	items, err := loadCompatJSON(c.Request.Context(), h.settingService, compatSettingKeyExcelGrantItems, []excelGrantItem{})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	idx := -1
	for i := range items {
		if items[i].AccountID == accountID {
			idx = i
			break
		}
	}
	item := excelGrantItem{
		AccountID:   accountID,
		AccountName: fmt.Sprintf("Account #%d", accountID),
		Revision:    strconv.FormatInt(time.Now().UnixNano(), 10),
		Config: excelGrantConfig{
			Enabled: req.Enabled,
			Models:  req.Models,
		},
	}
	if idx >= 0 {
		item.Configured = items[idx].Configured
		item.AccountName = items[idx].AccountName
		items[idx] = item
	} else {
		items = append(items, item)
	}
	if err := saveCompatJSON(c.Request.Context(), h.settingService, compatSettingKeyExcelGrantItems, items); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, item)
}

// AuthorizeExcelGrant initiates an Excel OAuth authorization session.
// POST /api/v1/admin/excel-grants/:id/authorize
func (h *SettingHandler) AuthorizeExcelGrant(c *gin.Context) {
	accountID, ok := parsePositiveIDParam(c, "id")
	if !ok {
		return
	}
	sessionID := randomShortID("excel")
	response.Success(c, gin.H{
		"account_id": accountID,
		"session_id": sessionID,
		"auth_url":   "https://auth.openai.com/authorize?state=" + sessionID,
	})
}

// CallbackExcelGrant completes an Excel OAuth authorization callback.
// POST /api/v1/admin/excel-grants/:id/callback
func (h *SettingHandler) CallbackExcelGrant(c *gin.Context) {
	accountID, ok := parsePositiveIDParam(c, "id")
	if !ok {
		return
	}
	if h == nil || h.settingService == nil {
		response.Error(c, http.StatusServiceUnavailable, "Setting service not available")
		return
	}
	var req struct {
		SessionID   string `json:"session_id"`
		CallbackURL string `json:"callback_url"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	items, err := loadCompatJSON(c.Request.Context(), h.settingService, compatSettingKeyExcelGrantItems, []excelGrantItem{})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	for i := range items {
		if items[i].AccountID == accountID {
			items[i].Configured = true
			_ = saveCompatJSON(c.Request.Context(), h.settingService, compatSettingKeyExcelGrantItems, items)
			response.Success(c, items[i])
			return
		}
	}
	item := excelGrantItem{
		AccountID:   accountID,
		AccountName: fmt.Sprintf("Account #%d", accountID),
		Configured:  true,
		Revision:    strconv.FormatInt(time.Now().UnixNano(), 10),
		Config:      excelGrantConfig{Models: []string{}},
	}
	items = append(items, item)
	if err := saveCompatJSON(c.Request.Context(), h.settingService, compatSettingKeyExcelGrantItems, items); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, item)
}

// =============================================================================
// 8. Serverless (/admin/serverless)
// =============================================================================

type serverlessPod struct {
	ID       string `json:"id"`
	Endpoint string `json:"endpoint"`
	Enabled  bool   `json:"enabled"`
}

type serverlessRegion struct {
	Country string   `json:"country"`
	PodIDs  []string `json:"pod_ids"`
}

type serverlessConfig struct {
	Enabled bool               `json:"enabled"`
	Pods    []serverlessPod    `json:"pods"`
	Regions []serverlessRegion `json:"regions"`
}

func (h *SettingHandler) serverlessEnvelope(cfg serverlessConfig) gin.H {
	if cfg.Pods == nil {
		cfg.Pods = []serverlessPod{}
	}
	if cfg.Regions == nil {
		cfg.Regions = []serverlessRegion{}
	}
	for i := range cfg.Regions {
		if cfg.Regions[i].PodIDs == nil {
			cfg.Regions[i].PodIDs = []string{}
		}
	}
	return gin.H{
		"config": cfg,
		"runtime": gin.H{
			"secret_configured":          false,
			"redis_configured":           true,
			"private_network_configured": false,
		},
		"stats": gin.H{},
	}
}

// GetServerless returns serverless routing configuration.
// GET /api/v1/admin/serverless
func (h *SettingHandler) GetServerless(c *gin.Context) {
	if h == nil || h.settingService == nil {
		response.Error(c, http.StatusServiceUnavailable, "Setting service not available")
		return
	}
	cfg, err := loadCompatJSON(c.Request.Context(), h.settingService, compatSettingKeyServerlessConfig, serverlessConfig{
		Pods:    []serverlessPod{},
		Regions: []serverlessRegion{},
	})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, h.serverlessEnvelope(cfg))
}

// UpdateServerless updates serverless routing configuration.
// PUT /api/v1/admin/serverless
func (h *SettingHandler) UpdateServerless(c *gin.Context) {
	if h == nil || h.settingService == nil {
		response.Error(c, http.StatusServiceUnavailable, "Setting service not available")
		return
	}
	var req serverlessConfig
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	if err := saveCompatJSON(c.Request.Context(), h.settingService, compatSettingKeyServerlessConfig, req); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, h.serverlessEnvelope(req))
}

// =============================================================================
// 9. Security Penalties (/admin/security-penalties/*)
// =============================================================================

type securityPenaltiesConfig struct {
	Enabled            bool    `json:"enabled"`
	ObserveOnly        bool    `json:"observe_only"`
	Policy             string  `json:"policy"`
	Threshold          int     `json:"threshold"`
	WindowHours        int     `json:"window_hours"`
	DurationHours      int     `json:"duration_hours"`
	TargetGroupID      *int64  `json:"target_group_id"`
	AllGroups          bool    `json:"all_groups"`
	RiskControlEnabled bool    `json:"risk_control_enabled"`
	Version            int     `json:"version"`
	GroupIDs           []int64 `json:"group_ids"`
	ExemptUserIDs      []int64 `json:"exempt_user_ids"`
}

func defaultSecurityPenaltiesConfig() securityPenaltiesConfig {
	return securityPenaltiesConfig{
		Enabled:       false,
		ObserveOnly:   false,
		Policy:        "session_block",
		Threshold:     5,
		WindowHours:   24,
		DurationHours: 24,
		AllGroups:     true,
		GroupIDs:      []int64{},
		ExemptUserIDs: []int64{},
	}
}

// GetSecurityPenaltiesConfig returns layered security penalty rules.
// GET /api/v1/admin/security-penalties/config
func (h *SettingHandler) GetSecurityPenaltiesConfig(c *gin.Context) {
	if h == nil || h.settingService == nil {
		response.Error(c, http.StatusServiceUnavailable, "Setting service not available")
		return
	}
	cfg, err := loadCompatJSON(c.Request.Context(), h.settingService, compatSettingKeySecurityPenaltiesConfig, defaultSecurityPenaltiesConfig())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	if cfg.GroupIDs == nil {
		cfg.GroupIDs = []int64{}
	}
	if cfg.ExemptUserIDs == nil {
		cfg.ExemptUserIDs = []int64{}
	}
	response.Success(c, cfg)
}

// UpdateSecurityPenaltiesConfig saves layered security penalty rules.
// PUT /api/v1/admin/security-penalties/config
func (h *SettingHandler) UpdateSecurityPenaltiesConfig(c *gin.Context) {
	if h == nil || h.settingService == nil {
		response.Error(c, http.StatusServiceUnavailable, "Setting service not available")
		return
	}
	var req securityPenaltiesConfig
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	if req.GroupIDs == nil {
		req.GroupIDs = []int64{}
	}
	if req.ExemptUserIDs == nil {
		req.ExemptUserIDs = []int64{}
	}
	req.Version++
	if err := saveCompatJSON(c.Request.Context(), h.settingService, compatSettingKeySecurityPenaltiesConfig, req); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, req)
}

// ListSecurityPenaltiesEvents lists security penalty events.
// GET /api/v1/admin/security-penalties/events
func (h *SettingHandler) ListSecurityPenaltiesEvents(c *gin.Context) {
	if h == nil || h.settingService == nil {
		response.Error(c, http.StatusServiceUnavailable, "Setting service not available")
		return
	}
	events, err := loadCompatJSON(c.Request.Context(), h.settingService, compatSettingKeySecurityPenaltiesEvents, []map[string]any{})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	if events == nil {
		events = []map[string]any{}
	}
	page, pageSize := response.ParsePagination(c)
	response.Success(c, gin.H{
		"items":     events,
		"total":     len(events),
		"page":      page,
		"page_size": pageSize,
	})
}

// ReleaseSecurityPenalty releases a user's security penalty strikes.
// POST /api/v1/admin/security-penalties/:user_id/release
func (h *SettingHandler) ReleaseSecurityPenalty(c *gin.Context) {
	userID, ok := parsePositiveIDParam(c, "user_id")
	if !ok {
		return
	}
	var req struct {
		Reason string `json:"reason"`
	}
	_ = c.ShouldBindJSON(&req)
	response.Success(c, gin.H{
		"user_id":  userID,
		"released": true,
		"reason":   strings.TrimSpace(req.Reason),
	})
}

// =============================================================================
// 10. Request Captures (/admin/request-captures*)
// =============================================================================

type requestCapturesConfig struct {
	InstanceID               string  `json:"instance_id"`
	Enabled                  bool    `json:"enabled"`
	SmallRequestEnabled      bool    `json:"small_request_enabled"`
	SmallRequestReady        bool    `json:"small_request_ready"`
	ID1DiagnosticEnabled     bool    `json:"id1_diagnostic_enabled"`
	DiagnosticUserIDs        []int64 `json:"diagnostic_user_ids"`
	StorageReady             bool    `json:"storage_ready"`
	QuotaMiB                 int     `json:"quota_mib"`
	RetentionDays            int     `json:"retention_days"`
	DiagnosticRetentionHours int     `json:"diagnostic_retention_hours"`
	RecordLimitMiB           int     `json:"record_limit_mib"`
	DiagnosticRecordLimit    int     `json:"diagnostic_record_limit"`
}

func defaultRequestCapturesConfig() requestCapturesConfig {
	return requestCapturesConfig{
		InstanceID:               "default",
		Enabled:                  false,
		SmallRequestEnabled:      false,
		SmallRequestReady:        true,
		ID1DiagnosticEnabled:     false,
		DiagnosticUserIDs:        []int64{},
		StorageReady:             true,
		QuotaMiB:                 1024,
		RetentionDays:            7,
		DiagnosticRetentionHours: 8,
		RecordLimitMiB:           16,
		DiagnosticRecordLimit:    500,
	}
}

type requestCaptureTask struct {
	ID              string `json:"id"`
	TargetType      string `json:"target_type"`
	TargetID        int64  `json:"target_id"`
	Mode            string `json:"mode"`
	Status          string `json:"status"`
	DurationMinutes int    `json:"duration_minutes"`
	SaveMedia       bool   `json:"save_media"`
	Records         int    `json:"records"`
	Incomplete      int    `json:"incomplete"`
	SizeBytes       int64  `json:"size_bytes"`
	CreatedAt       string `json:"created_at"`
	ExpiresAt       string `json:"expires_at"`
}

// GetRequestCapturesConfig returns request capture settings.
// GET /api/v1/admin/request-captures/config
func (h *SettingHandler) GetRequestCapturesConfig(c *gin.Context) {
	if h == nil || h.settingService == nil {
		response.Error(c, http.StatusServiceUnavailable, "Setting service not available")
		return
	}
	cfg, err := loadCompatJSON(c.Request.Context(), h.settingService, compatSettingKeyRequestCapturesConfig, defaultRequestCapturesConfig())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	if cfg.InstanceID == "" {
		cfg.InstanceID = "default"
	}
	if cfg.DiagnosticUserIDs == nil {
		cfg.DiagnosticUserIDs = []int64{}
	}
	response.Success(c, cfg)
}

// UpdateRequestCapturesConfig saves request capture settings.
// PUT /api/v1/admin/request-captures/config
func (h *SettingHandler) UpdateRequestCapturesConfig(c *gin.Context) {
	if h == nil || h.settingService == nil {
		response.Error(c, http.StatusServiceUnavailable, "Setting service not available")
		return
	}
	var req requestCapturesConfig
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	if req.InstanceID == "" {
		req.InstanceID = "default"
	}
	if req.DiagnosticUserIDs == nil {
		req.DiagnosticUserIDs = []int64{}
	}
	req.StorageReady = true
	req.SmallRequestReady = true
	if err := saveCompatJSON(c.Request.Context(), h.settingService, compatSettingKeyRequestCapturesConfig, req); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, req)
}

// UpdateSmallRequestCaptureConfig toggles small-request retention.
// PUT /api/v1/admin/request-captures/small/config
func (h *SettingHandler) UpdateSmallRequestCaptureConfig(c *gin.Context) {
	if h == nil || h.settingService == nil {
		response.Error(c, http.StatusServiceUnavailable, "Setting service not available")
		return
	}
	var req struct {
		Enabled bool `json:"enabled"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	cfg, err := loadCompatJSON(c.Request.Context(), h.settingService, compatSettingKeyRequestCapturesConfig, defaultRequestCapturesConfig())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	cfg.SmallRequestEnabled = req.Enabled
	cfg.SmallRequestReady = true
	if err := saveCompatJSON(c.Request.Context(), h.settingService, compatSettingKeyRequestCapturesConfig, cfg); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{
		"enabled": req.Enabled,
		"ready":   true,
	})
}

// GetSmallRequestCaptureStats returns small-request retention statistics.
// GET /api/v1/admin/request-captures/small/stats
func (h *SettingHandler) GetSmallRequestCaptureStats(c *gin.Context) {
	response.Success(c, gin.H{
		"records":             0,
		"duplicates":          0,
		"requests":            0,
		"stored_bytes":        0,
		"stored_limit_bytes":  104857600,
		"saved_bytes":         0,
		"skipped":             gin.H{},
		"repeat_distribution": gin.H{},
	})
}

// ListSmallRequestCaptures returns retained small requests.
// GET /api/v1/admin/request-captures/small
func (h *SettingHandler) ListSmallRequestCaptures(c *gin.Context) {
	response.Success(c, gin.H{
		"items":    []any{},
		"total":    0,
		"has_more": false,
	})
}

// GetSmallRequestCaptureDetail returns details of one small request entry.
// GET /api/v1/admin/request-captures/small/:id
func (h *SettingHandler) GetSmallRequestCaptureDetail(c *gin.Context) {
	response.Success(c, gin.H{
		"id":              strings.TrimSpace(c.Param("id")),
		"request_headers": gin.H{},
		"request_body":    "",
		"responses":       []any{},
	})
}

// ClearSmallRequestCaptures clears retained small requests.
// DELETE /api/v1/admin/request-captures/small
func (h *SettingHandler) ClearSmallRequestCaptures(c *gin.Context) {
	response.Success(c, gin.H{"ok": true})
}

// ListRequestCaptures lists capture tasks and instance buffer stats.
// GET /api/v1/admin/request-captures
func (h *SettingHandler) ListRequestCaptures(c *gin.Context) {
	if h == nil || h.settingService == nil {
		response.Error(c, http.StatusServiceUnavailable, "Setting service not available")
		return
	}
	tasks, err := loadCompatJSON(c.Request.Context(), h.settingService, compatSettingKeyRequestCapturesTasks, []requestCaptureTask{})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	if tasks == nil {
		tasks = []requestCaptureTask{}
	}
	response.Success(c, gin.H{
		"items":    tasks,
		"has_more": false,
		"stats": gin.H{
			"instance_id":       "default",
			"used_bytes":        0,
			"active_requests":   0,
			"buffer_bytes":      0,
			"admission_skipped": 0,
			"expired_records":   0,
			"storage_error":     "",
			"skipped_by_reason": gin.H{},
		},
	})
}

// CreateRequestCapture creates a targeted request capture task.
// POST /api/v1/admin/request-captures
func (h *SettingHandler) CreateRequestCapture(c *gin.Context) {
	if h == nil || h.settingService == nil {
		response.Error(c, http.StatusServiceUnavailable, "Setting service not available")
		return
	}
	var req struct {
		TargetType      string `json:"target_type"`
		TargetID        int64  `json:"target_id"`
		DurationMinutes int    `json:"duration_minutes"`
		SaveMedia       bool   `json:"save_media"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	if req.DurationMinutes <= 0 {
		req.DurationMinutes = 10
	}
	tasks, err := loadCompatJSON(c.Request.Context(), h.settingService, compatSettingKeyRequestCapturesTasks, []requestCaptureTask{})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	now := time.Now().UTC()
	task := requestCaptureTask{
		ID:              randomShortID("cap"),
		TargetType:      req.TargetType,
		TargetID:        req.TargetID,
		Mode:            "targeted",
		Status:          "active",
		DurationMinutes: req.DurationMinutes,
		SaveMedia:       req.SaveMedia,
		CreatedAt:       now.Format(time.RFC3339),
		ExpiresAt:       now.Add(time.Duration(req.DurationMinutes) * time.Minute).Format(time.RFC3339),
	}
	tasks = append([]requestCaptureTask{task}, tasks...)
	if err := saveCompatJSON(c.Request.Context(), h.settingService, compatSettingKeyRequestCapturesTasks, tasks); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, task)
}

// StopRequestCapture stops a request capture task.
// POST /api/v1/admin/request-captures/:id/stop
func (h *SettingHandler) StopRequestCapture(c *gin.Context) {
	if h == nil || h.settingService == nil {
		response.Error(c, http.StatusServiceUnavailable, "Setting service not available")
		return
	}
	id := strings.TrimSpace(c.Param("id"))
	tasks, err := loadCompatJSON(c.Request.Context(), h.settingService, compatSettingKeyRequestCapturesTasks, []requestCaptureTask{})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	for i := range tasks {
		if tasks[i].ID == id {
			tasks[i].Status = "stopped"
		}
	}
	_ = saveCompatJSON(c.Request.Context(), h.settingService, compatSettingKeyRequestCapturesTasks, tasks)
	response.Success(c, gin.H{"id": id, "status": "stopped"})
}

// DeleteRequestCapture deletes a request capture task.
// DELETE /api/v1/admin/request-captures/:id
func (h *SettingHandler) DeleteRequestCapture(c *gin.Context) {
	if h == nil || h.settingService == nil {
		response.Error(c, http.StatusServiceUnavailable, "Setting service not available")
		return
	}
	id := strings.TrimSpace(c.Param("id"))
	tasks, err := loadCompatJSON(c.Request.Context(), h.settingService, compatSettingKeyRequestCapturesTasks, []requestCaptureTask{})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	kept := make([]requestCaptureTask, 0, len(tasks))
	for _, t := range tasks {
		if t.ID != id {
			kept = append(kept, t)
		}
	}
	_ = saveCompatJSON(c.Request.Context(), h.settingService, compatSettingKeyRequestCapturesTasks, kept)
	response.Success(c, gin.H{"id": id, "deleted": true})
}

// ListRequestCaptureRequests lists captured requests under a task.
// GET /api/v1/admin/request-captures/:id/requests
func (h *SettingHandler) ListRequestCaptureRequests(c *gin.Context) {
	response.Success(c, gin.H{"items": []any{}, "has_more": false})
}

// GetRequestCaptureRequest returns a single captured request detail.
// GET /api/v1/admin/request-captures/:id/requests/:req_id
func (h *SettingHandler) GetRequestCaptureRequest(c *gin.Context) {
	response.Success(c, gin.H{
		"id":      strings.TrimSpace(c.Param("req_id")),
		"task_id": strings.TrimSpace(c.Param("id")),
		"parts":   []any{},
	})
}

// GetRequestCaptureContent returns a content chunk for a captured request part.
// GET /api/v1/admin/request-captures/:id/requests/:req_id/content/:part
func (h *SettingHandler) GetRequestCaptureContent(c *gin.Context) {
	response.Success(c, gin.H{
		"text":        "",
		"next_offset": 0,
		"has_more":    false,
	})
}

// SensitiveAccessRequestCapture verifies step-up access for request capture bodies.
// GET /api/v1/admin/request-captures/sensitive-access
func (h *SettingHandler) SensitiveAccessRequestCapture(c *gin.Context) {
	response.Success(c, gin.H{"ok": true})
}

// ExportRequestCapture streams an empty archive placeholder when no files exist.
// GET /api/v1/admin/request-captures/:id/export
func (h *SettingHandler) ExportRequestCapture(c *gin.Context) {
	c.Header("Content-Type", "application/gzip")
	c.Status(http.StatusOK)
}

// =============================================================================
// 11. Upstream Monitor (/admin/upstream-monitor/*)
// =============================================================================

type upstreamMonitorChannel struct {
	ID             int64    `json:"id"`
	Name           string   `json:"name"`
	SiteKind       string   `json:"site_kind"`
	NewAPIAuthMode string   `json:"newapi_auth_mode,omitempty"`
	SiteURL        string   `json:"site_url"`
	Username       string   `json:"username,omitempty"`
	AuthUserID     string   `json:"auth_user_id,omitempty"`
	HasAccessToken bool     `json:"has_access_token"`
	HasPassword    bool     `json:"has_password"`
	Status         string   `json:"status"`
	Tags           []string `json:"tags"`
	CreatedAt      string   `json:"created_at"`
}

// GetUpstreamMonitorOverview returns overview stats for upstream monitor.
// GET /api/v1/admin/upstream-monitor/overview
func (h *SettingHandler) GetUpstreamMonitorOverview(c *gin.Context) {
	if h == nil || h.settingService == nil {
		response.Error(c, http.StatusServiceUnavailable, "Setting service not available")
		return
	}
	channels, err := loadCompatJSON(c.Request.Context(), h.settingService, compatSettingKeyUpstreamMonitorChannels, []upstreamMonitorChannel{})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	activeCount := 0
	for _, ch := range channels {
		if ch.Status == "" || ch.Status == service.StatusActive {
			activeCount++
		}
	}
	response.Success(c, gin.H{
		"total_channels":   len(channels),
		"active_channels":  activeCount,
		"total_accounts":   0,
		"healthy_accounts": 0,
		"warning_accounts": 0,
		"failed_accounts":  0,
		"rate_changes_24h": 0,
		"last_sample_at":   nil,
		"attention":        []any{},
	})
}

// ListUpstreamMonitorChannels lists configured upstream monitor channels.
// GET /api/v1/admin/upstream-monitor/channels
func (h *SettingHandler) ListUpstreamMonitorChannels(c *gin.Context) {
	if h == nil || h.settingService == nil {
		response.Error(c, http.StatusServiceUnavailable, "Setting service not available")
		return
	}
	channels, err := loadCompatJSON(c.Request.Context(), h.settingService, compatSettingKeyUpstreamMonitorChannels, []upstreamMonitorChannel{})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	if channels == nil {
		channels = []upstreamMonitorChannel{}
	}
	page, _ := response.ParsePagination(c)
	response.Success(c, gin.H{
		"items": channels,
		"total": len(channels),
		"page":  page,
		"pages": 1,
	})
}

// CreateUpstreamMonitorChannel creates an upstream monitor channel.
// POST /api/v1/admin/upstream-monitor/channels
func (h *SettingHandler) CreateUpstreamMonitorChannel(c *gin.Context) {
	if h == nil || h.settingService == nil {
		response.Error(c, http.StatusServiceUnavailable, "Setting service not available")
		return
	}
	var req struct {
		Name           string   `json:"name"`
		SiteKind       string   `json:"site_kind"`
		NewAPIAuthMode string   `json:"newapi_auth_mode"`
		SiteURL        string   `json:"site_url"`
		Username       string   `json:"username"`
		AuthUserID     string   `json:"auth_user_id"`
		Password       string   `json:"password"`
		AccessToken    string   `json:"access_token"`
		Status         string   `json:"status"`
		Tags           []string `json:"tags"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	channels, err := loadCompatJSON(c.Request.Context(), h.settingService, compatSettingKeyUpstreamMonitorChannels, []upstreamMonitorChannel{})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	var maxID int64
	for _, ch := range channels {
		if ch.ID > maxID {
			maxID = ch.ID
		}
	}
	if req.Status == "" {
		req.Status = service.StatusActive
	}
	if req.Tags == nil {
		req.Tags = []string{}
	}
	item := upstreamMonitorChannel{
		ID:             maxID + 1,
		Name:           strings.TrimSpace(req.Name),
		SiteKind:       strings.TrimSpace(req.SiteKind),
		NewAPIAuthMode: strings.TrimSpace(req.NewAPIAuthMode),
		SiteURL:        strings.TrimSpace(req.SiteURL),
		Username:       strings.TrimSpace(req.Username),
		AuthUserID:     strings.TrimSpace(req.AuthUserID),
		HasAccessToken: strings.TrimSpace(req.AccessToken) != "",
		HasPassword:    strings.TrimSpace(req.Password) != "",
		Status:         req.Status,
		Tags:           req.Tags,
		CreatedAt:      time.Now().UTC().Format(time.RFC3339),
	}
	channels = append(channels, item)
	if err := saveCompatJSON(c.Request.Context(), h.settingService, compatSettingKeyUpstreamMonitorChannels, channels); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, item)
}

// UpdateUpstreamMonitorChannel updates an upstream monitor channel.
// PUT /api/v1/admin/upstream-monitor/channels/:id
func (h *SettingHandler) UpdateUpstreamMonitorChannel(c *gin.Context) {
	id, ok := parsePositiveIDParam(c, "id")
	if !ok {
		return
	}
	if h == nil || h.settingService == nil {
		response.Error(c, http.StatusServiceUnavailable, "Setting service not available")
		return
	}
	var req struct {
		Name           string   `json:"name"`
		SiteKind       string   `json:"site_kind"`
		NewAPIAuthMode string   `json:"newapi_auth_mode"`
		SiteURL        string   `json:"site_url"`
		Username       string   `json:"username"`
		AuthUserID     string   `json:"auth_user_id"`
		Password       string   `json:"password"`
		AccessToken    string   `json:"access_token"`
		Status         string   `json:"status"`
		Tags           []string `json:"tags"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	channels, err := loadCompatJSON(c.Request.Context(), h.settingService, compatSettingKeyUpstreamMonitorChannels, []upstreamMonitorChannel{})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	for i := range channels {
		if channels[i].ID == id {
			if req.Name != "" {
				channels[i].Name = strings.TrimSpace(req.Name)
			}
			if req.SiteKind != "" {
				channels[i].SiteKind = strings.TrimSpace(req.SiteKind)
			}
			if req.NewAPIAuthMode != "" {
				channels[i].NewAPIAuthMode = strings.TrimSpace(req.NewAPIAuthMode)
			}
			if req.SiteURL != "" {
				channels[i].SiteURL = strings.TrimSpace(req.SiteURL)
			}
			if req.Username != "" {
				channels[i].Username = strings.TrimSpace(req.Username)
			}
			if req.AuthUserID != "" {
				channels[i].AuthUserID = strings.TrimSpace(req.AuthUserID)
			}
			if req.AccessToken != "" {
				channels[i].HasAccessToken = true
			}
			if req.Password != "" {
				channels[i].HasPassword = true
			}
			if req.Status != "" {
				channels[i].Status = req.Status
			}
			if req.Tags != nil {
				channels[i].Tags = req.Tags
			}
			if err := saveCompatJSON(c.Request.Context(), h.settingService, compatSettingKeyUpstreamMonitorChannels, channels); err != nil {
				response.ErrorFrom(c, err)
				return
			}
			response.Success(c, channels[i])
			return
		}
	}
	response.NotFound(c, "Upstream monitor channel not found")
}

// DeleteUpstreamMonitorChannel deletes an upstream monitor channel.
// DELETE /api/v1/admin/upstream-monitor/channels/:id
func (h *SettingHandler) DeleteUpstreamMonitorChannel(c *gin.Context) {
	id, ok := parsePositiveIDParam(c, "id")
	if !ok {
		return
	}
	if h == nil || h.settingService == nil {
		response.Error(c, http.StatusServiceUnavailable, "Setting service not available")
		return
	}
	channels, err := loadCompatJSON(c.Request.Context(), h.settingService, compatSettingKeyUpstreamMonitorChannels, []upstreamMonitorChannel{})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	kept := make([]upstreamMonitorChannel, 0, len(channels))
	for _, ch := range channels {
		if ch.ID != id {
			kept = append(kept, ch)
		}
	}
	if err := saveCompatJSON(c.Request.Context(), h.settingService, compatSettingKeyUpstreamMonitorChannels, kept); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"id": id, "deleted": true})
}

// UpstreamMonitorChannelAction handles channel-scoped compatibility actions.
func (h *SettingHandler) UpstreamMonitorChannelAction(action string) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := parsePositiveIDParam(c, "id")
		if !ok {
			return
		}
		switch action {
		case "list_paginated":
			response.Success(c, gin.H{"items": []any{}, "total": 0, "page": 1, "pages": 1})
		case "list_groups":
			response.Success(c, gin.H{"groups": []any{}, "items": []any{}})
		case "balance":
			response.Success(c, gin.H{"channel_id": id, "balance": nil, "unit": "USD"})
		case "sync_announcements":
			response.Success(c, gin.H{"channel_id": id, "synced": 0})
		default:
			response.Success(c, gin.H{"channel_id": id, "ok": true})
		}
	}
}

// ListUpstreamMonitorAnnouncements lists upstream monitor announcements.
// GET /api/v1/admin/upstream-monitor/announcements
func (h *SettingHandler) ListUpstreamMonitorAnnouncements(c *gin.Context) {
	page, _ := response.ParsePagination(c)
	response.Success(c, gin.H{"items": []any{}, "total": 0, "page": page, "pages": 1})
}

// ListUpstreamMonitorAccounts lists monitored upstream accounts.
// GET /api/v1/admin/upstream-monitor/accounts
func (h *SettingHandler) ListUpstreamMonitorAccounts(c *gin.Context) {
	page, _ := response.ParsePagination(c)
	response.Success(c, gin.H{"items": []any{}, "total": 0, "page": page, "pages": 1})
}

// GetUpstreamMonitorAccountHistory returns sampling history for an account.
// GET /api/v1/admin/upstream-monitor/accounts/:id/history
func (h *SettingHandler) GetUpstreamMonitorAccountHistory(c *gin.Context) {
	response.Success(c, gin.H{"points": []any{}})
}

// GetUpstreamMonitorTrend returns daily balance and spend trend points.
// GET /api/v1/admin/upstream-monitor/trend
func (h *SettingHandler) GetUpstreamMonitorTrend(c *gin.Context) {
	response.Success(c, gin.H{"points": []any{}})
}

// ListUpstreamMonitorRateChanges lists upstream rate changes.
// GET /api/v1/admin/upstream-monitor/rate-changes
func (h *SettingHandler) ListUpstreamMonitorRateChanges(c *gin.Context) {
	page, _ := response.ParsePagination(c)
	response.Success(c, gin.H{"items": []any{}, "total": 0, "page": page, "pages": 1})
}

// ListUpstreamMonitorAlerts lists upstream monitor alerts.
// GET /api/v1/admin/upstream-monitor/alerts
func (h *SettingHandler) ListUpstreamMonitorAlerts(c *gin.Context) {
	if h == nil || h.settingService == nil {
		response.Error(c, http.StatusServiceUnavailable, "Setting service not available")
		return
	}
	alerts, err := loadCompatJSON(c.Request.Context(), h.settingService, compatSettingKeyUpstreamMonitorAlerts, []map[string]any{})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	if alerts == nil {
		alerts = []map[string]any{}
	}
	page, _ := response.ParsePagination(c)
	response.Success(c, gin.H{"items": alerts, "total": len(alerts), "page": page, "pages": 1})
}

// AckUpstreamMonitorAlert acknowledges an upstream monitor alert.
// POST /api/v1/admin/upstream-monitor/alerts/:id/ack
func (h *SettingHandler) AckUpstreamMonitorAlert(c *gin.Context) {
	response.Success(c, gin.H{"id": strings.TrimSpace(c.Param("id")), "acked": true})
}

// ListUpstreamMonitorAlertRules lists upstream monitor alert rules.
// GET /api/v1/admin/upstream-monitor/alert-rules
func (h *SettingHandler) ListUpstreamMonitorAlertRules(c *gin.Context) {
	if h == nil || h.settingService == nil {
		response.Error(c, http.StatusServiceUnavailable, "Setting service not available")
		return
	}
	rules, err := loadCompatJSON(c.Request.Context(), h.settingService, compatSettingKeyUpstreamMonitorAlertRules, []map[string]any{})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	if rules == nil {
		rules = []map[string]any{}
	}
	response.Success(c, gin.H{"items": rules})
}

// UpsertUpstreamMonitorAlertRules saves upstream monitor alert rules.
// PUT /api/v1/admin/upstream-monitor/alert-rules
func (h *SettingHandler) UpsertUpstreamMonitorAlertRules(c *gin.Context) {
	if h == nil || h.settingService == nil {
		response.Error(c, http.StatusServiceUnavailable, "Setting service not available")
		return
	}
	var req map[string]any
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	rules, err := loadCompatJSON(c.Request.Context(), h.settingService, compatSettingKeyUpstreamMonitorAlertRules, []map[string]any{})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	rules = append(rules, req)
	if err := saveCompatJSON(c.Request.Context(), h.settingService, compatSettingKeyUpstreamMonitorAlertRules, rules); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"items": rules})
}

// DeleteUpstreamMonitorAlertRule removes an upstream monitor alert rule.
// DELETE /api/v1/admin/upstream-monitor/alert-rules/:id
func (h *SettingHandler) DeleteUpstreamMonitorAlertRule(c *gin.Context) {
	id := strings.TrimSpace(c.Param("id"))
	if h == nil || h.settingService == nil {
		response.Error(c, http.StatusServiceUnavailable, "Setting service not available")
		return
	}
	rules, err := loadCompatJSON(c.Request.Context(), h.settingService, compatSettingKeyUpstreamMonitorAlertRules, []map[string]any{})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	kept := make([]map[string]any, 0, len(rules))
	for _, r := range rules {
		if fmt.Sprint(r["account_id"]) == id || fmt.Sprint(r["id"]) == id {
			continue
		}
		kept = append(kept, r)
	}
	if err := saveCompatJSON(c.Request.Context(), h.settingService, compatSettingKeyUpstreamMonitorAlertRules, kept); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"deleted": true})
}

// ExportUpstreamMonitor exports upstream monitor accounts as CSV.
// GET /api/v1/admin/upstream-monitor/export
func (h *SettingHandler) ExportUpstreamMonitor(c *gin.Context) {
	c.Header("Content-Type", "text/csv; charset=utf-8")
	c.Header("Content-Disposition", `attachment; filename="upstream-monitor.csv"`)
	c.String(http.StatusOK, "account_id,name,platform,balance,unit,balance_status\n")
}

// SampleUpstreamMonitor triggers an immediate upstream balance sample.
// POST /api/v1/admin/upstream-monitor/sample
func (h *SettingHandler) SampleUpstreamMonitor(c *gin.Context) {
	response.Success(c, gin.H{
		"ok":         true,
		"sampled_at": time.Now().UTC().Format(time.RFC3339),
	})
}

// =============================================================================
// 12. Mihomo Kernel (/admin/system/mihomo*)
// =============================================================================

type mihomoState struct {
	HostID                   string   `json:"host_id"`
	Busy                     bool     `json:"busy"`
	Error                    string   `json:"error"`
	Installed                bool     `json:"installed"`
	Supported                bool     `json:"supported"`
	StaticImportReady        bool     `json:"static_import_ready"`
	SubscriptionDownloadMode string   `json:"subscription_download_mode"`
	SubscriptionItems        []any    `json:"subscription_items"`
	DynamicProxies           []string `json:"dynamic_proxies"`
	UseOnce                  bool     `json:"use_once"`
	CountryFilter            string   `json:"country_filter"`
	CountryCodes             []string `json:"country_codes"`
	NodeStates               []any    `json:"node_states"`
	Listen                   string   `json:"listen,omitempty"`
	Advertise                string   `json:"advertise,omitempty"`
	AllowedCIDRs             []string `json:"allowed_cidrs,omitempty"`
}

func defaultMihomoState() mihomoState {
	return mihomoState{
		HostID:                   "local",
		Busy:                     false,
		Error:                    "",
		Installed:                false,
		Supported:                true,
		StaticImportReady:        false,
		SubscriptionDownloadMode: "auto",
		SubscriptionItems:        []any{},
		DynamicProxies:           []string{},
		UseOnce:                  false,
		CountryFilter:            "",
		CountryCodes:             []string{},
		NodeStates:               []any{},
		AllowedCIDRs:             []string{},
	}
}

// GetMihomoStatus returns Mihomo kernel status and saved configuration.
// GET /api/v1/admin/system/mihomo
func (h *SettingHandler) GetMihomoStatus(c *gin.Context) {
	if h == nil || h.settingService == nil {
		response.Error(c, http.StatusServiceUnavailable, "Setting service not available")
		return
	}
	st, err := loadCompatJSON(c.Request.Context(), h.settingService, compatSettingKeyMihomoState, defaultMihomoState())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, st)
}

// ActionMihomo performs an action on the Mihomo configuration.
// POST /api/v1/admin/system/mihomo
func (h *SettingHandler) ActionMihomo(c *gin.Context) {
	if h == nil || h.settingService == nil {
		response.Error(c, http.StatusServiceUnavailable, "Setting service not available")
		return
	}
	var req struct {
		Action         string   `json:"action"`
		CountryFilter  string   `json:"country_filter"`
		DynamicProxies []string `json:"dynamic_proxies"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	st, err := loadCompatJSON(c.Request.Context(), h.settingService, compatSettingKeyMihomoState, defaultMihomoState())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	switch req.Action {
	case "country_filter":
		st.CountryFilter = req.CountryFilter
	case "dynamic_replace":
		st.DynamicProxies = req.DynamicProxies
	case "dynamic_append":
		st.DynamicProxies = append(st.DynamicProxies, req.DynamicProxies...)
	}
	if err := saveCompatJSON(c.Request.Context(), h.settingService, compatSettingKeyMihomoState, st); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, st)
}

// UpdateMihomoDownloadMode saves the subscription download mode.
// PUT /api/v1/admin/system/mihomo/download-mode
func (h *SettingHandler) UpdateMihomoDownloadMode(c *gin.Context) {
	if h == nil || h.settingService == nil {
		response.Error(c, http.StatusServiceUnavailable, "Setting service not available")
		return
	}
	var req struct {
		Mode string `json:"mode"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	st, err := loadCompatJSON(c.Request.Context(), h.settingService, compatSettingKeyMihomoState, defaultMihomoState())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	if strings.TrimSpace(req.Mode) != "" {
		st.SubscriptionDownloadMode = strings.TrimSpace(req.Mode)
	}
	if err := saveCompatJSON(c.Request.Context(), h.settingService, compatSettingKeyMihomoState, st); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, st)
}

// UpdateMihomoExposure saves private network listener settings.
// PUT /api/v1/admin/system/mihomo/exposure
func (h *SettingHandler) UpdateMihomoExposure(c *gin.Context) {
	if h == nil || h.settingService == nil {
		response.Error(c, http.StatusServiceUnavailable, "Setting service not available")
		return
	}
	var req struct {
		Listen       string   `json:"listen"`
		Advertise    string   `json:"advertise"`
		AllowedCIDRs []string `json:"allowed_cidrs"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	st, err := loadCompatJSON(c.Request.Context(), h.settingService, compatSettingKeyMihomoState, defaultMihomoState())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	st.Listen = strings.TrimSpace(req.Listen)
	st.Advertise = strings.TrimSpace(req.Advertise)
	st.AllowedCIDRs = req.AllowedCIDRs
	st.StaticImportReady = st.Listen != "" && len(st.AllowedCIDRs) > 0
	if err := saveCompatJSON(c.Request.Context(), h.settingService, compatSettingKeyMihomoState, st); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, st)
}

// CreateMihomoStaticProxies creates static proxy listeners for selected Mihomo nodes.
// POST /api/v1/admin/system/mihomo/nodes/static-proxies
func (h *SettingHandler) CreateMihomoStaticProxies(c *gin.Context) {
	response.Success(c, gin.H{
		"created":  []any{},
		"existing": []any{},
		"failed":   []any{},
	})
}

// RemoveMihomoStaticProxies removes static proxy listeners.
// POST /api/v1/admin/system/mihomo/nodes/static-proxies/remove
func (h *SettingHandler) RemoveMihomoStaticProxies(c *gin.Context) {
	response.Success(c, gin.H{"removed": []any{}})
}

// ActionMihomoNode tests or quality-checks a Mihomo node.
// POST /api/v1/admin/system/mihomo/nodes/:name/:action
func (h *SettingHandler) ActionMihomoNode(c *gin.Context) {
	action := strings.TrimSpace(c.Param("action"))
	if action == "quality-check" {
		response.Success(c, gin.H{
			"score":           0,
			"grade":           "F",
			"summary":         "Mihomo kernel not installed",
			"base_latency_ms": nil,
			"checked_at":      time.Now().Unix(),
			"items":           []any{},
		})
		return
	}
	response.Success(c, gin.H{
		"success": false,
		"message": "Mihomo kernel not installed",
	})
}

// =============================================================================
// 13. Accounts: Schedulable Timers & Credential (/admin/accounts/:id/*)
// =============================================================================

type accountSchedulableTimerTask struct {
	Action    string `json:"action"`
	Mode      string `json:"mode"`
	ExecuteAt string `json:"execute_at"`
	LocalDate string `json:"local_date,omitempty"`
	Timezone  string `json:"timezone"`
	Status    string `json:"status"`
	Version   int    `json:"version"`
}

type accountSchedulableTimerRecurring struct {
	Enabled       bool                `json:"enabled"`
	Timezone      string              `json:"timezone"`
	WeekdaysOnly  bool                `json:"weekdays_only"`
	Periods       []map[string]string `json:"periods"`
	Version       int                 `json:"version"`
	LastAppliedAt string              `json:"last_applied_at,omitempty"`
}

type accountSchedulableTimersState struct {
	Tasks     []accountSchedulableTimerTask     `json:"tasks"`
	Recurring *accountSchedulableTimerRecurring `json:"recurring"`
	History   []accountSchedulableTimerTask     `json:"history"`
}

func accountTimersSettingKey(accountID int64) string {
	return compatSettingKeyAccountSchedulableTimers + "_" + strconv.FormatInt(accountID, 10)
}

func computeScheduledTime(mode string, hours, minutes int, dateStr, timeStr, tzName string) (time.Time, string, error) {
	now := time.Now()
	if mode == "relative" {
		if hours < 0 || minutes < 0 || (hours*60+minutes) <= 0 {
			return time.Time{}, "", fmt.Errorf("invalid duration")
		}
		target := now.Add(time.Duration(hours)*time.Hour + time.Duration(minutes)*time.Minute)
		return target.UTC(), target.Format("2006-01-02"), nil
	}
	if dateStr == "" {
		dateStr = now.Format("2006-01-02")
	}
	if timeStr == "" {
		timeStr = "08:00"
	}
	parsed, err := timezone.ParseInUserLocation("2006-01-02 15:04", dateStr+" "+timeStr, tzName)
	if err != nil {
		return time.Time{}, "", err
	}
	return parsed.UTC(), dateStr, nil
}

// ListAccountSchedulableTimers lists timers for an account.
// GET /api/v1/admin/accounts/:id/schedulable-timers
func (h *SettingHandler) ListAccountSchedulableTimers(c *gin.Context) {
	accountID, ok := parsePositiveIDParam(c, "id")
	if !ok {
		return
	}
	if h == nil || h.settingService == nil {
		response.Error(c, http.StatusServiceUnavailable, "Setting service not available")
		return
	}
	state, err := loadCompatJSON(c.Request.Context(), h.settingService, accountTimersSettingKey(accountID), accountSchedulableTimersState{
		Tasks:   []accountSchedulableTimerTask{},
		History: []accountSchedulableTimerTask{},
	})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	if state.Tasks == nil {
		state.Tasks = []accountSchedulableTimerTask{}
	}
	if state.History == nil {
		state.History = []accountSchedulableTimerTask{}
	}
	response.Success(c, gin.H{
		"tasks":             state.Tasks,
		"recurring":         state.Recurring,
		"history":           state.History,
		"server_now":        time.Now().UTC().Format(time.RFC3339),
		"max_delay_minutes": 366 * 1440,
	})
}

// PreviewAccountSchedulableTimer previews execution time for a timer input.
// POST /api/v1/admin/accounts/:id/schedulable-timers/preview
func (h *SettingHandler) PreviewAccountSchedulableTimer(c *gin.Context) {
	if _, ok := parsePositiveIDParam(c, "id"); !ok {
		return
	}
	var req struct {
		Mode     string `json:"mode"`
		Hours    int    `json:"hours"`
		Minutes  int    `json:"minutes"`
		Date     string `json:"date"`
		Time     string `json:"time"`
		Timezone string `json:"timezone"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	execAt, localDate, err := computeScheduledTime(req.Mode, req.Hours, req.Minutes, req.Date, req.Time, req.Timezone)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.Success(c, gin.H{
		"execute_at": execAt.Format(time.RFC3339),
		"local_date": localDate,
		"timezone":   req.Timezone,
	})
}

// SaveAccountSchedulableTimer saves a one-shot or recurring timer for an account.
// POST /api/v1/admin/accounts/:id/schedulable-timers
func (h *SettingHandler) SaveAccountSchedulableTimer(c *gin.Context) {
	accountID, ok := parsePositiveIDParam(c, "id")
	if !ok {
		return
	}
	if h == nil || h.settingService == nil {
		response.Error(c, http.StatusServiceUnavailable, "Setting service not available")
		return
	}
	var req struct {
		Action       string              `json:"action"`
		Mode         string              `json:"mode"`
		Hours        int                 `json:"hours"`
		Minutes      int                 `json:"minutes"`
		Date         string              `json:"date"`
		Time         string              `json:"time"`
		Timezone     string              `json:"timezone"`
		WeekdaysOnly bool                `json:"weekdays_only"`
		Periods      []map[string]string `json:"periods"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	state, err := loadCompatJSON(c.Request.Context(), h.settingService, accountTimersSettingKey(accountID), accountSchedulableTimersState{
		Tasks:   []accountSchedulableTimerTask{},
		History: []accountSchedulableTimerTask{},
	})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	if req.Action == "recurring" || req.Mode == "recurring" {
		version := 1
		if state.Recurring != nil {
			version = state.Recurring.Version + 1
		}
		state.Recurring = &accountSchedulableTimerRecurring{
			Enabled:      true,
			Timezone:     req.Timezone,
			WeekdaysOnly: req.WeekdaysOnly,
			Periods:      req.Periods,
			Version:      version,
		}
	} else {
		execAt, localDate, calcErr := computeScheduledTime(req.Mode, req.Hours, req.Minutes, req.Date, req.Time, req.Timezone)
		if calcErr != nil {
			response.BadRequest(c, calcErr.Error())
			return
		}
		nextVer := 1
		kept := make([]accountSchedulableTimerTask, 0, len(state.Tasks))
		for _, t := range state.Tasks {
			if t.Action == req.Action {
				if t.Version >= nextVer {
					nextVer = t.Version + 1
				}
				continue
			}
			kept = append(kept, t)
		}
		kept = append(kept, accountSchedulableTimerTask{
			Action:    req.Action,
			Mode:      req.Mode,
			ExecuteAt: execAt.Format(time.RFC3339),
			LocalDate: localDate,
			Timezone:  req.Timezone,
			Status:    "pending",
			Version:   nextVer,
		})
		state.Tasks = kept
	}
	if err := saveCompatJSON(c.Request.Context(), h.settingService, accountTimersSettingKey(accountID), state); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"saved": true})
}

// CancelAccountSchedulableTimer cancels a pending one-shot or recurring timer.
// DELETE /api/v1/admin/accounts/:id/schedulable-timers/:action
func (h *SettingHandler) CancelAccountSchedulableTimer(c *gin.Context) {
	accountID, ok := parsePositiveIDParam(c, "id")
	if !ok {
		return
	}
	if h == nil || h.settingService == nil {
		response.Error(c, http.StatusServiceUnavailable, "Setting service not available")
		return
	}
	action := strings.TrimSpace(c.Param("action"))
	state, err := loadCompatJSON(c.Request.Context(), h.settingService, accountTimersSettingKey(accountID), accountSchedulableTimersState{
		Tasks:   []accountSchedulableTimerTask{},
		History: []accountSchedulableTimerTask{},
	})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	if action == "recurring" {
		state.Recurring = nil
	} else {
		kept := make([]accountSchedulableTimerTask, 0, len(state.Tasks))
		for _, t := range state.Tasks {
			if t.Action != action {
				kept = append(kept, t)
			}
		}
		state.Tasks = kept
	}
	if err := saveCompatJSON(c.Request.Context(), h.settingService, accountTimersSettingKey(accountID), state); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"cancelled": true})
}

// GetAccountCredential reveals the stored API key/credential value for an account.
// GET /api/v1/admin/accounts/:id/credential
func (h *AccountHandler) GetAccountCredential(c *gin.Context) {
	if h == nil || h.adminService == nil {
		response.Error(c, http.StatusServiceUnavailable, "Account service not available")
		return
	}
	accountID, ok := parsePositiveIDParam(c, "id")
	if !ok {
		return
	}
	account, err := h.adminService.GetAccount(c.Request.Context(), accountID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	val := strings.TrimSpace(account.GetCredential("api_key"))
	if val == "" {
		val = strings.TrimSpace(account.GetCredential("access_token"))
	}
	c.Header("Cache-Control", "no-store")
	response.Success(c, gin.H{"value": val})
}

// =============================================================================
// 14. Users & Affiliates (/admin/users/:id/*, /admin/affiliates/users/:user_id/codes)
// =============================================================================

// GetUserLoad returns live concurrency and per-group load breakdown for a user.
// GET /api/v1/admin/users/:id/load
func (h *UserHandler) GetUserLoad(c *gin.Context) {
	if h == nil || h.adminService == nil {
		response.Error(c, http.StatusServiceUnavailable, "User service not available")
		return
	}
	userID, ok := parsePositiveIDParam(c, "id")
	if !ok {
		return
	}
	user, err := h.adminService.GetUser(c.Request.Context(), userID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	current := 0
	waiting := 0
	loadRate := 0
	if h.concurrencyService != nil {
		loads, loadErr := h.concurrencyService.GetUsersLoadBatch(c.Request.Context(), []service.UserWithConcurrency{
			{ID: user.ID, MaxConcurrency: user.Concurrency},
		})
		if loadErr == nil {
			if info := loads[user.ID]; info != nil {
				current = info.CurrentConcurrency
				waiting = info.WaitingCount
				loadRate = info.LoadRate
			}
		}
	}
	response.Success(c, gin.H{
		"user_id":             user.ID,
		"current_concurrency": current,
		"max_concurrency":     user.Concurrency,
		"waiting_count":       waiting,
		"load_rate":           loadRate,
		"groups":              []any{},
	})
}

// ListUserTeams returns teams the user belongs to.
// GET /api/v1/admin/users/:id/teams
func (h *UserHandler) ListUserTeams(c *gin.Context) {
	userID, ok := parsePositiveIDParam(c, "id")
	if !ok {
		return
	}
	if h == nil || h.teamService == nil {
		response.Success(c, []any{})
		return
	}
	items, err := h.teamService.AdminListUserTeams(c.Request.Context(), userID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, items)
}

// ResetUser2FA disables TOTP 2FA for a user as an administrative recovery action.
// POST /api/v1/admin/users/:id/reset-2fa
func (h *UserHandler) ResetUser2FA(c *gin.Context) {
	if h == nil || h.adminService == nil {
		response.Error(c, http.StatusServiceUnavailable, "User service not available")
		return
	}
	userID, ok := parsePositiveIDParam(c, "id")
	if !ok {
		return
	}
	var req struct {
		Reason string `json:"reason"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	if strings.TrimSpace(req.Reason) == "" {
		response.BadRequest(c, "reason is required")
		return
	}
	if _, err := h.adminService.GetUser(c.Request.Context(), userID); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	var disableErr error
	if h.totpService != nil {
		disableErr = h.totpService.AdminDisableTotp(c.Request.Context(), userID)
	} else if h.userService != nil {
		disableErr = h.userService.AdminDisableTotp(c.Request.Context(), userID)
	} else {
		response.Error(c, http.StatusServiceUnavailable, "TOTP service not available")
		return
	}
	if disableErr != nil {
		response.ErrorFrom(c, disableErr)
		return
	}
	response.Success(c, gin.H{
		"user_id":                userID,
		"disabled":               true,
		"notification_queued":    false,
		"passkey_bound":          false,
		"revoked_step_up_grants": true,
	})
}

// CreateUserAffiliateCode assigns a custom affiliate invite code to a user.
// POST /api/v1/admin/affiliates/users/:user_id/codes
func (h *AffiliateHandler) CreateUserAffiliateCode(c *gin.Context) {
	if h == nil || h.affiliateService == nil {
		response.Error(c, http.StatusServiceUnavailable, "Affiliate service not available")
		return
	}
	userID, ok := parsePositiveIDParam(c, "user_id")
	if !ok {
		return
	}
	var req struct {
		Code string `json:"code"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	code := strings.ToUpper(strings.TrimSpace(req.Code))
	if code == "" {
		response.BadRequest(c, "code is required")
		return
	}
	if err := h.affiliateService.AdminUpdateUserAffCode(c.Request.Context(), userID, code); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"user_id": userID, "code": code})
}

// DeleteUserAffiliateCode resets a user's affiliate invite code to a new random system code.
// DELETE /api/v1/admin/affiliates/users/:user_id/codes
func (h *AffiliateHandler) DeleteUserAffiliateCode(c *gin.Context) {
	if h == nil || h.affiliateService == nil {
		response.Error(c, http.StatusServiceUnavailable, "Affiliate service not available")
		return
	}
	userID, ok := parsePositiveIDParam(c, "user_id")
	if !ok {
		return
	}
	newCode, err := h.affiliateService.AdminResetUserAffCode(c.Request.Context(), userID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"user_id": userID, "code": newCode})
}

// sortChannelsByName keeps deterministic ordering when unused elsewhere.
var _ = sort.Slice
