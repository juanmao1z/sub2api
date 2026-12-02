//go:build unit

package routes

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/handler"
	adminhandler "github.com/Wei-Shaw/sub2api/internal/handler/admin"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type routeTeamRepoStub struct{}

func (s *routeTeamRepoStub) ListUserTeams(context.Context, int64) ([]service.TeamSummary, error) {
	bal := 40.0
	return []service.TeamSummary{{ID: 1, Name: "Core", OwnerUserID: 10, Status: "active", Balance: &bal, MyRole: "owner", MyStatus: "active", MemberCount: 1, MaxMembers: 20, MaxAPIKeys: 50}}, nil
}
func (s *routeTeamRepoStub) CreateTeam(_ context.Context, ownerID int64, in service.CreateTeamInput) (*service.TeamSummary, error) {
	bal := 0.0
	return &service.TeamSummary{ID: 9, Name: in.Name, OwnerUserID: ownerID, Status: "active", Balance: &bal, MyRole: "owner", MyStatus: "active"}, nil
}
func (s *routeTeamRepoStub) GetTeamForUser(_ context.Context, teamID, _ int64) (*service.TeamSummary, error) {
	bal := 40.0
	return &service.TeamSummary{ID: teamID, Name: "Core", OwnerUserID: 10, Status: "active", Balance: &bal, MyRole: "owner", MyStatus: "active", MaxMembers: 20, MaxAPIKeys: 50}, nil
}
func (s *routeTeamRepoStub) UpdateTeam(_ context.Context, teamID int64, in service.UpdateTeamInput) (*service.Team, error) {
	name := "Core"
	if in.Name != nil {
		name = *in.Name
	}
	return &service.Team{ID: teamID, Name: name, Status: "active", OwnerUserID: 10}, nil
}
func (s *routeTeamRepoStub) DissolveTeam(_ context.Context, teamID, _ int64) (*service.TeamDissolveResult, []string, error) {
	return &service.TeamDissolveResult{TeamID: teamID, RefundedAmount: 40.0}, nil, nil
}
func (s *routeTeamRepoStub) DepositToTeam(_ context.Context, teamID, actorID int64, amount float64, refID, note string) (*service.TeamWalletLedgerEntry, error) {
	return &service.TeamWalletLedgerEntry{ID: 1, TeamID: teamID, ActorUserID: actorID, Action: "deposit", EntryType: "deposit", Amount: amount, TeamBalanceAfter: 40 + amount, RefID: refID, Note: note}, nil
}
func (s *routeTeamRepoStub) WithdrawFromTeam(_ context.Context, teamID, actorID int64, amount float64, refID, note string) (*service.TeamWalletLedgerEntry, error) {
	return &service.TeamWalletLedgerEntry{ID: 2, TeamID: teamID, ActorUserID: actorID, Action: "withdraw", EntryType: "withdraw", Amount: -amount, TeamBalanceAfter: 40 - amount, RefID: refID, Note: note}, nil
}
func (s *routeTeamRepoStub) AdjustTeamBalance(_ context.Context, teamID, actorID int64, amount float64, refID, note string) (*service.TeamWalletLedgerEntry, error) {
	return &service.TeamWalletLedgerEntry{ID: 3, TeamID: teamID, ActorUserID: actorID, Action: "admin_adjust", EntryType: "admin_adjust", Amount: amount, TeamBalanceAfter: 40 + amount, RefID: refID, Note: note}, nil
}
func (s *routeTeamRepoStub) ListWalletLedger(context.Context, int64, int, int) ([]service.TeamWalletLedgerEntry, int64, error) {
	return []service.TeamWalletLedgerEntry{}, 0, nil
}
func (s *routeTeamRepoStub) ListMembers(context.Context, int64) ([]service.TeamMember, error) {
	return []service.TeamMember{{ID: 1, TeamID: 1, UserID: 10, Username: "owner", Role: "owner", Status: "active"}}, nil
}
func (s *routeTeamRepoStub) GetMember(_ context.Context, teamID, userID int64) (*service.TeamMember, error) {
	role := "member"
	if userID == 10 {
		role = "owner"
	}
	return &service.TeamMember{ID: 1, TeamID: teamID, UserID: userID, Role: role, Status: "active"}, nil
}
func (s *routeTeamRepoStub) UpdateMember(_ context.Context, teamID, userID int64, _ service.UpdateTeamMemberInput) (*service.TeamMember, error) {
	return &service.TeamMember{ID: 1, TeamID: teamID, UserID: userID, Role: "admin", Status: "active"}, nil
}
func (s *routeTeamRepoStub) ResetMemberQuota(_ context.Context, teamID, userID int64) (*service.TeamMember, error) {
	return &service.TeamMember{ID: 1, TeamID: teamID, UserID: userID, Role: "member", Status: "active", QuotaUsed: 0}, nil
}
func (s *routeTeamRepoStub) RemoveMember(context.Context, int64, int64) ([]string, error) {
	return nil, nil
}
func (s *routeTeamRepoStub) TransferOwnership(context.Context, int64, int64, int64) error { return nil }
func (s *routeTeamRepoStub) ListMyInvitations(context.Context, int64, string) ([]service.TeamInvitation, error) {
	return []service.TeamInvitation{}, nil
}
func (s *routeTeamRepoStub) GetInvitationPreview(_ context.Context, token string, viewerID int64) (*service.TeamInvitationPreview, error) {
	return &service.TeamInvitationPreview{
		TeamID:     1,
		TeamName:   "Core",
		TeamStatus: "active",
		Role:       "member",
		Valid:      token == "tok_ok",
		AlreadyMember: viewerID == 10,
	}, nil
}
func (s *routeTeamRepoStub) AcceptInvitationByToken(context.Context, string, int64, string) (*service.TeamInvitationAcceptResult, error) {
	return &service.TeamInvitationAcceptResult{TeamID: 1, Role: "member"}, nil
}
func (s *routeTeamRepoStub) AcceptInvitationByID(context.Context, int64, int64, string) (*service.TeamInvitationAcceptResult, error) {
	return &service.TeamInvitationAcceptResult{TeamID: 1, Role: "member"}, nil
}
func (s *routeTeamRepoStub) DeclineInvitation(context.Context, int64, int64, string) error { return nil }
func (s *routeTeamRepoStub) ListTeamInvitations(context.Context, int64, int, int) ([]service.TeamInvitation, int64, error) {
	return []service.TeamInvitation{}, 0, nil
}
func (s *routeTeamRepoStub) CreateInvitation(_ context.Context, teamID, inviterID int64, in service.CreateTeamInvitationInput, token string, expiresAt time.Time) (*service.TeamInvitation, error) {
	return &service.TeamInvitation{ID: 5, TeamID: teamID, InviterUserID: inviterID, InviteType: in.InviteType, Role: in.Role, Token: token, TokenPrefix: token[:10], MaxUses: *in.MaxUses, Status: "pending", ExpiresAt: expiresAt}, nil
}
func (s *routeTeamRepoStub) RevokeInvitation(context.Context, int64, int64) error { return nil }
func (s *routeTeamRepoStub) ListTeamUsage(context.Context, int64, service.TeamUsageFilter) ([]service.TeamUsageLog, int64, error) {
	return []service.TeamUsageLog{}, 0, nil
}
func (s *routeTeamRepoStub) GetTeamUsageSummary(context.Context, int64, *time.Time, *time.Time) (*service.TeamUsageSummary, error) {
	return &service.TeamUsageSummary{Members: []service.TeamMemberUsage{}}, nil
}
func (s *routeTeamRepoStub) ListTeamAPIKeys(context.Context, int64, service.TeamAPIKeyFilter) ([]service.TeamAPIKey, int64, error) {
	return []service.TeamAPIKey{}, 0, nil
}
func (s *routeTeamRepoStub) GetTeamAPIKey(_ context.Context, teamID, keyID int64) (*service.TeamAPIKey, error) {
	return &service.TeamAPIKey{ID: keyID, TeamID: teamID, UserID: 10, Name: "k", Key: "sk-old", KeyMasked: "sk-old****", Status: "active"}, nil
}
func (s *routeTeamRepoStub) CreateTeamAPIKey(_ context.Context, teamID, creatorID int64, secret string, in service.CreateTeamAPIKeyInput) (*service.TeamAPIKey, error) {
	return &service.TeamAPIKey{ID: 77, TeamID: teamID, UserID: creatorID, Name: in.Name, Key: secret, KeyMasked: service.MaskTeamAPIKey(secret), Status: "active"}, nil
}
func (s *routeTeamRepoStub) UpdateTeamAPIKey(_ context.Context, teamID, keyID int64, newSecret *string, in service.UpdateTeamAPIKeyInput) (*service.TeamAPIKey, string, error) {
	sec := "sk-old"
	if newSecret != nil {
		sec = *newSecret
	}
	return &service.TeamAPIKey{ID: keyID, TeamID: teamID, UserID: 10, Name: "k", Key: sec, KeyMasked: service.MaskTeamAPIKey(sec), Status: "active"}, "sk-old", nil
}
func (s *routeTeamRepoStub) DeleteTeamAPIKey(context.Context, int64, int64) (string, error) {
	return "sk-old", nil
}
func (s *routeTeamRepoStub) AdminListTeams(context.Context, service.AdminTeamListFilter) ([]service.AdminTeamListItem, int64, error) {
	return []service.AdminTeamListItem{{ID: 1, Name: "Core", OwnerUserID: 10, Status: "active"}}, 1, nil
}
func (s *routeTeamRepoStub) AdminGetTeamDetail(_ context.Context, teamID int64) (*service.AdminTeamDetail, error) {
	return &service.AdminTeamDetail{Team: service.Team{ID: teamID, Name: "Core", OwnerUserID: 10, Status: "active"}, Members: []service.TeamMember{}}, nil
}
func (s *routeTeamRepoStub) AdminSetTeamStatus(_ context.Context, teamID int64, status string) (*service.Team, error) {
	return &service.Team{ID: teamID, Name: "Core", OwnerUserID: 10, Status: status}, nil
}
func (s *routeTeamRepoStub) AdminListUserTeams(context.Context, int64) ([]service.AdminUserTeamMembership, error) {
	return []service.AdminUserTeamMembership{{TeamID: 1, TeamName: "Core", Role: "owner", Status: "active", TeamStatus: "active", Balance: 40}}, nil
}

func TestTeamRoutes_RegisterUserAndAdminWithoutGinPanic(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	v1 := r.Group("/api/v1")

	teamSvc := service.NewTeamService(&routeTeamRepoStub{}, nil, nil, nil, nil, nil, nil, nil, nil)
	adminUserHandler := adminhandler.NewUserHandler(nil, nil, nil, nil, nil, nil, nil)
	adminUserHandler.SetTeamService(teamSvc)

	h := &handler.Handlers{
		User:             &handler.UserHandler{},
		APIKey:           &handler.APIKeyHandler{},
		Usage:            &handler.UsageHandler{},
		Redeem:           &handler.RedeemHandler{},
		Subscription:     &handler.SubscriptionHandler{},
		Announcement:     &handler.AnnouncementHandler{},
		ChannelMonitor:   &handler.ChannelMonitorUserHandler{},
		ChannelMonitorV2: &handler.ChannelMonitorV2Handler{},
		Totp:             &handler.TotpHandler{},
		Passkey:          &handler.PasskeyHandler{},
		AvailableChannel: &handler.AvailableChannelHandler{},
		Ticket:           &handler.TicketHandler{},
		Team:             handler.NewTeamHandler(teamSvc),
		Admin: &handler.AdminHandlers{
			Dashboard:              &adminhandler.DashboardHandler{},
			User:                   adminUserHandler,
			Group:                  &adminhandler.GroupHandler{},
			Account:                &adminhandler.AccountHandler{},
			Announcement:           &adminhandler.AnnouncementHandler{},
			DataManagement:         &adminhandler.DataManagementHandler{},
			Backup:                 &adminhandler.BackupHandler{},
			OAuth:                  &adminhandler.OAuthHandler{},
			OpenAIOAuth:            &adminhandler.OpenAIOAuthHandler{},
			GeminiOAuth:            &adminhandler.GeminiOAuthHandler{},
			AntigravityOAuth:       &adminhandler.AntigravityOAuthHandler{},
			GrokOAuth:              &adminhandler.GrokOAuthHandler{},
			CNProvider:             &adminhandler.CNProviderHandler{},
			Proxy:                  &adminhandler.ProxyHandler{},
			Redeem:                 &adminhandler.RedeemHandler{},
			Promo:                  &adminhandler.PromoHandler{},
			Setting:                &adminhandler.SettingHandler{},
			Ops:                    &adminhandler.OpsHandler{},
			System:                 &adminhandler.SystemHandler{},
			Subscription:           &adminhandler.SubscriptionHandler{},
			Usage:                  &adminhandler.UsageHandler{},
			UserAttribute:          &adminhandler.UserAttributeHandler{},
			ErrorPassthrough:       &adminhandler.ErrorPassthroughHandler{},
			TLSFingerprintProfile:  &adminhandler.TLSFingerprintProfileHandler{},
			Plugin:                 &adminhandler.PluginHandler{},
			APIKey:                 &adminhandler.AdminAPIKeyHandler{},
			ScheduledTest:          &adminhandler.ScheduledTestHandler{},
			Channel:                &adminhandler.ChannelHandler{},
			ChannelMonitor:         &adminhandler.ChannelMonitorHandler{},
			ChannelMonitorTemplate: &adminhandler.ChannelMonitorRequestTemplateHandler{},
			ContentModeration:      &adminhandler.ContentModerationHandler{},
			Affiliate:              &adminhandler.AffiliateHandler{},
			Compliance:             &adminhandler.ComplianceHandler{},
			AuditLog:               &adminhandler.AuditLogHandler{},
			Ticket:                 &adminhandler.TicketHandler{},
			Team:                   adminhandler.NewTeamHandler(teamSvc),
		},
	}

	auth := func(defaultUserID int64, role string) gin.HandlerFunc {
		return func(c *gin.Context) {
			uid := defaultUserID
			if raw := c.GetHeader("X-Test-User-ID"); raw != "" {
				if parsed, err := strconv.ParseInt(raw, 10, 64); err == nil && parsed > 0 {
					uid = parsed
				}
			}
			c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: uid})
			c.Set(string(middleware.ContextKeyUserRole), role)
			c.Next()
		}
	}
	noop := func(c *gin.Context) { c.Next() }

	require.NotPanics(t, func() {
		RegisterUserRoutes(v1, h, middleware.JWTAuthMiddleware(auth(10, service.RoleUser)), middleware.AuditLogMiddleware(noop), nil, nil)
		RegisterAdminRoutes(v1, h, middleware.AdminAuthMiddleware(auth(99, service.RoleAdmin)), middleware.AuditLogMiddleware(noop), middleware.StepUpAuthMiddleware(noop), nil, nil)
	})

	cases := []struct {
		method string
		path   string
		body   string
		auth   bool
		userID string
	}{
		// Public / optional auth preview
		{http.MethodGet, "/api/v1/teams/invitations/preview?token=tok_ok", "", false, ""},
		{http.MethodGet, "/api/v1/teams/invitations/preview?token=tok_ok", "", true, ""},
		// User team routes
		{http.MethodGet, "/api/v1/teams", "", true, ""},
		{http.MethodPost, "/api/v1/teams", `{"name":"Beta"}`, true, ""},
		{http.MethodGet, "/api/v1/teams/invitations/mine", "", true, ""},
		{http.MethodPost, "/api/v1/teams/invitations/accept", `{"token":"tok_ok"}`, true, ""},
		{http.MethodPost, "/api/v1/teams/invitations/5/accept", "", true, ""},
		{http.MethodPost, "/api/v1/teams/invitations/5/decline", "", true, ""},
		{http.MethodGet, "/api/v1/teams/1", "", true, ""},
		{http.MethodPatch, "/api/v1/teams/1", `{"name":"Core2"}`, true, ""},
		{http.MethodPost, "/api/v1/teams/1/wallet/deposit", `{"amount":10}`, true, ""},
		{http.MethodPost, "/api/v1/teams/1/wallet/withdraw", `{"amount":5}`, true, ""},
		{http.MethodGet, "/api/v1/teams/1/wallet/ledger", "", true, ""},
		{http.MethodGet, "/api/v1/teams/1/members", "", true, ""},
		{http.MethodPatch, "/api/v1/teams/1/members/11", `{"role":"admin"}`, true, ""},
		{http.MethodPost, "/api/v1/teams/1/members/11/reset-quota", "", true, ""},
		{http.MethodDelete, "/api/v1/teams/1/members/11", "", true, ""},
		{http.MethodPost, "/api/v1/teams/1/leave", "", true, "11"},
		{http.MethodPost, "/api/v1/teams/1/transfer-ownership", `{"target_user_id":11}`, true, ""},
		{http.MethodGet, "/api/v1/teams/1/invitations", "", true, ""},
		{http.MethodPost, "/api/v1/teams/1/invitations", `{"invite_type":"link","role":"member"}`, true, ""},
		{http.MethodDelete, "/api/v1/teams/1/invitations/5", "", true, ""},
		{http.MethodGet, "/api/v1/teams/1/usage", "", true, ""},
		{http.MethodGet, "/api/v1/teams/1/usage/summary", "", true, ""},
		{http.MethodGet, "/api/v1/teams/1/usage/members", "", true, ""},
		{http.MethodGet, "/api/v1/teams/1/api-keys", "", true, ""},
		{http.MethodPost, "/api/v1/teams/1/api-keys", `{"name":"Key1"}`, true, ""},
		{http.MethodPut, "/api/v1/teams/1/api-keys/77", `{"regenerate_key":true}`, true, ""},
		{http.MethodDelete, "/api/v1/teams/1/api-keys/77", "", true, ""},
		{http.MethodDelete, "/api/v1/teams/1", `{}`, true, ""},
		// Admin team routes
		{http.MethodGet, "/api/v1/admin/teams", "", true, ""},
		{http.MethodGet, "/api/v1/admin/teams/1", "", true, ""},
		{http.MethodPut, "/api/v1/admin/teams/1", `{"name":"Core"}`, true, ""},
		{http.MethodPost, "/api/v1/admin/teams/1/status", `{"status":"disabled"}`, true, ""},
		{http.MethodPost, "/api/v1/admin/teams/1/balance", `{"amount":25}`, true, ""},
		{http.MethodGet, "/api/v1/admin/teams/1/members", "", true, ""},
		{http.MethodDelete, "/api/v1/admin/teams/1/members/11", "", true, ""},
		{http.MethodGet, "/api/v1/admin/teams/1/usage", "", true, ""},
		{http.MethodGet, "/api/v1/admin/teams/1/usage/summary", "", true, ""},
		{http.MethodGet, "/api/v1/admin/teams/1/ledger", "", true, ""},
		{http.MethodDelete, "/api/v1/admin/teams/1", "", true, ""},
		{http.MethodGet, "/api/v1/admin/users/10/teams", "", true, ""},
	}

	for _, tc := range cases {
		rec := httptest.NewRecorder()
		var bodyReader *bytes.Reader
		if tc.body != "" {
			bodyReader = bytes.NewReader([]byte(tc.body))
		} else {
			bodyReader = bytes.NewReader(nil)
		}
		req := httptest.NewRequest(tc.method, tc.path, bodyReader)
		if tc.body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		if tc.auth {
			req.Header.Set("Authorization", "Bearer test")
		}
		if tc.userID != "" {
			req.Header.Set("X-Test-User-ID", tc.userID)
		}
		r.ServeHTTP(rec, req)
		require.Equal(t, http.StatusOK, rec.Code, "route=%s %s body=%s", tc.method, tc.path, rec.Body.String())
		var env map[string]any
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &env))
		require.EqualValues(t, 0, env["code"], "route=%s %s", tc.method, tc.path)
	}
}
