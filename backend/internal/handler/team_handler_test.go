//go:build unit

package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	adminhandler "github.com/Wei-Shaw/sub2api/internal/handler/admin"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type teamHandlerRepoStub struct {
	teams     []service.AdminTeamListItem
	userTeams []service.AdminUserTeamMembership
	detail    *service.AdminTeamDetail
	summary   *service.TeamUsageSummary
	keys      []service.TeamAPIKey
}

func (s *teamHandlerRepoStub) ListUserTeams(context.Context, int64) ([]service.TeamSummary, error) {
	return []service.TeamSummary{}, nil
}
func (s *teamHandlerRepoStub) CreateTeam(context.Context, int64, service.CreateTeamInput) (*service.TeamSummary, error) {
	return &service.TeamSummary{ID: 1}, nil
}
func (s *teamHandlerRepoStub) GetTeamForUser(context.Context, int64, int64) (*service.TeamSummary, error) {
	bal := 10.0
	return &service.TeamSummary{ID: 1, Name: "Core", MyRole: service.TeamRoleOwner, MyStatus: service.TeamMemberStatusActive, Balance: &bal}, nil
}
func (s *teamHandlerRepoStub) UpdateTeam(context.Context, int64, service.UpdateTeamInput) (*service.Team, error) {
	return &service.Team{ID: 1, Name: "Core"}, nil
}
func (s *teamHandlerRepoStub) DissolveTeam(context.Context, int64, int64) (*service.TeamDissolveResult, []string, error) {
	return &service.TeamDissolveResult{TeamID: 1, RefundedAmount: 10}, nil, nil
}
func (s *teamHandlerRepoStub) DepositToTeam(context.Context, int64, int64, float64, string, string) (*service.TeamWalletLedgerEntry, error) {
	return &service.TeamWalletLedgerEntry{ID: 1}, nil
}
func (s *teamHandlerRepoStub) WithdrawFromTeam(context.Context, int64, int64, float64, string, string) (*service.TeamWalletLedgerEntry, error) {
	return &service.TeamWalletLedgerEntry{ID: 1}, nil
}
func (s *teamHandlerRepoStub) AdjustTeamBalance(context.Context, int64, int64, float64, string, string) (*service.TeamWalletLedgerEntry, error) {
	return &service.TeamWalletLedgerEntry{ID: 1}, nil
}
func (s *teamHandlerRepoStub) ListWalletLedger(context.Context, int64, int, int) ([]service.TeamWalletLedgerEntry, int64, error) {
	return []service.TeamWalletLedgerEntry{}, 0, nil
}
func (s *teamHandlerRepoStub) ListMembers(context.Context, int64) ([]service.TeamMember, error) {
	return []service.TeamMember{}, nil
}
func (s *teamHandlerRepoStub) GetMember(context.Context, int64, int64) (*service.TeamMember, error) {
	return &service.TeamMember{ID: 1, TeamID: 1, UserID: 10, Role: service.TeamRoleOwner, Status: service.TeamMemberStatusActive}, nil
}
func (s *teamHandlerRepoStub) UpdateMember(context.Context, int64, int64, service.UpdateTeamMemberInput) (*service.TeamMember, error) {
	return &service.TeamMember{ID: 1}, nil
}
func (s *teamHandlerRepoStub) ResetMemberQuota(context.Context, int64, int64) (*service.TeamMember, error) {
	return &service.TeamMember{ID: 1}, nil
}
func (s *teamHandlerRepoStub) RemoveMember(context.Context, int64, int64) ([]string, error) {
	return nil, nil
}
func (s *teamHandlerRepoStub) TransferOwnership(context.Context, int64, int64, int64) error { return nil }
func (s *teamHandlerRepoStub) ListMyInvitations(context.Context, int64, string) ([]service.TeamInvitation, error) {
	return []service.TeamInvitation{}, nil
}
func (s *teamHandlerRepoStub) GetInvitationPreview(context.Context, string, int64) (*service.TeamInvitationPreview, error) {
	return &service.TeamInvitationPreview{TeamID: 1, TeamName: "Core", Valid: true}, nil
}
func (s *teamHandlerRepoStub) AcceptInvitationByToken(context.Context, string, int64, string) (*service.TeamInvitationAcceptResult, error) {
	return &service.TeamInvitationAcceptResult{TeamID: 1, Role: "member"}, nil
}
func (s *teamHandlerRepoStub) AcceptInvitationByID(context.Context, int64, int64, string) (*service.TeamInvitationAcceptResult, error) {
	return &service.TeamInvitationAcceptResult{TeamID: 1, Role: "member"}, nil
}
func (s *teamHandlerRepoStub) DeclineInvitation(context.Context, int64, int64, string) error { return nil }
func (s *teamHandlerRepoStub) ListTeamInvitations(context.Context, int64, int, int) ([]service.TeamInvitation, int64, error) {
	return []service.TeamInvitation{}, 0, nil
}
func (s *teamHandlerRepoStub) CreateInvitation(context.Context, int64, int64, service.CreateTeamInvitationInput, string, time.Time) (*service.TeamInvitation, error) {
	return &service.TeamInvitation{ID: 1, Token: "tinv_abc", TokenPrefix: "tinv_abc"}, nil
}
func (s *teamHandlerRepoStub) RevokeInvitation(context.Context, int64, int64) error { return nil }
func (s *teamHandlerRepoStub) ListTeamUsage(context.Context, int64, service.TeamUsageFilter) ([]service.TeamUsageLog, int64, error) {
	return []service.TeamUsageLog{}, 0, nil
}
func (s *teamHandlerRepoStub) GetTeamUsageSummary(context.Context, int64, *time.Time, *time.Time) (*service.TeamUsageSummary, error) {
	return s.summary, nil
}
func (s *teamHandlerRepoStub) ListTeamAPIKeys(context.Context, int64, service.TeamAPIKeyFilter) ([]service.TeamAPIKey, int64, error) {
	return s.keys, int64(len(s.keys)), nil
}
func (s *teamHandlerRepoStub) GetTeamAPIKey(context.Context, int64, int64) (*service.TeamAPIKey, error) {
	return &s.keys[0], nil
}
func (s *teamHandlerRepoStub) CreateTeamAPIKey(context.Context, int64, int64, string, service.CreateTeamAPIKeyInput) (*service.TeamAPIKey, error) {
	return &service.TeamAPIKey{ID: 2, Name: "new", Key: "sk-new", KeyMasked: "sk-new****"}, nil
}
func (s *teamHandlerRepoStub) UpdateTeamAPIKey(context.Context, int64, int64, *string, service.UpdateTeamAPIKeyInput) (*service.TeamAPIKey, string, error) {
	return &service.TeamAPIKey{ID: 2, Name: "upd", Key: "sk-rot", KeyMasked: "sk-rot****"}, "sk-old", nil
}
func (s *teamHandlerRepoStub) DeleteTeamAPIKey(context.Context, int64, int64) (string, error) {
	return "sk-old", nil
}
func (s *teamHandlerRepoStub) AdminListTeams(context.Context, service.AdminTeamListFilter) ([]service.AdminTeamListItem, int64, error) {
	return s.teams, int64(len(s.teams)), nil
}
func (s *teamHandlerRepoStub) AdminGetTeamDetail(context.Context, int64) (*service.AdminTeamDetail, error) {
	return s.detail, nil
}
func (s *teamHandlerRepoStub) AdminSetTeamStatus(_ context.Context, id int64, status string) (*service.Team, error) {
	return &service.Team{ID: id, Name: "Core", Status: status}, nil
}
func (s *teamHandlerRepoStub) AdminListUserTeams(context.Context, int64) ([]service.AdminUserTeamMembership, error) {
	return s.userTeams, nil
}

func TestTeamHandler_UserAndAdminContracts(t *testing.T) {
	gin.SetMode(gin.TestMode)
	stub := &teamHandlerRepoStub{
		teams: []service.AdminTeamListItem{
			{ID: 1, Name: "Core", OwnerUserID: 10, OwnerUsername: "alice", Status: "active", Balance: 88.5, MemberCount: 3, APIKeyCount: 2},
		},
		userTeams: []service.AdminUserTeamMembership{
			{TeamID: 1, TeamName: "Core", Role: "owner", Status: "active", TeamStatus: "active", QuotaUsed: 1.5, QuotaLimit: 20, Balance: 88.5},
		},
		detail: &service.AdminTeamDetail{
			Team:          service.Team{ID: 1, Name: "Core", OwnerUserID: 10, Status: "active", Balance: 88.5},
			OwnerUsername: "alice",
			MemberCount:   3,
			APIKeyCount:   2,
			Members:       []service.TeamMember{},
		},
		summary: &service.TeamUsageSummary{
			Requests:   5,
			ActualCost: 1.25,
			Members: []service.TeamMemberUsage{
				{UserID: 10, Username: "alice", Role: "owner", Requests: 5, ActualCost: 1.25},
			},
		},
		keys: []service.TeamAPIKey{
			{ID: 9, TeamID: 1, UserID: 10, Name: "Prod", Key: "sk-secret", KeyMasked: "sk-secr****", Status: "active"},
		},
	}

	svc := service.NewTeamService(stub, nil, nil, nil, nil, nil, nil, nil, nil)
	userH := NewTeamHandler(svc)
	adminH := adminhandler.NewTeamHandler(svc)
	adminUserH := adminhandler.NewUserHandler(nil, nil, nil, nil, nil, nil, nil)
	adminUserH.SetTeamService(svc)

	// 1. User ListAPIKeys redacts raw key
	{
		rec := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(rec)
		c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/teams/1/api-keys", nil)
		c.Params = gin.Params{{Key: "id", Value: "1"}}
		c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: 10})
		userH.ListAPIKeys(c)
		require.Equal(t, http.StatusOK, rec.Code)
		require.NotContains(t, rec.Body.String(), "sk-secret")
		require.Contains(t, rec.Body.String(), "sk-secr****")
	}

	// 2. User ListUsage rejects inverted dates
	{
		rec := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(rec)
		c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/teams/1/usage?start_date=2026-12-05&end_date=2026-12-01", nil)
		c.Params = gin.Params{{Key: "id", Value: "1"}}
		c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: 10})
		userH.ListUsage(c)
		require.Equal(t, http.StatusBadRequest, rec.Code)
	}

	// 3. Admin GetByID returns nested team object
	{
		rec := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(rec)
		c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/admin/teams/1", nil)
		c.Params = gin.Params{{Key: "id", Value: "1"}}
		adminH.GetByID(c)
		require.Equal(t, http.StatusOK, rec.Code)
		var resp struct {
			Code int                    `json:"code"`
			Data service.AdminTeamDetail `json:"data"`
		}
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
		require.Equal(t, "Core", resp.Data.Team.Name)
		require.Equal(t, "alice", resp.Data.OwnerUsername)
		require.Equal(t, 3, resp.Data.MemberCount)
	}

	// 4. Admin ListUserTeams returns real memberships
	{
		rec := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(rec)
		c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/admin/users/10/teams", nil)
		c.Params = gin.Params{{Key: "id", Value: "10"}}
		adminUserH.ListUserTeams(c)
		require.Equal(t, http.StatusOK, rec.Code)
		var resp struct {
			Code int                               `json:"code"`
			Data []service.AdminUserTeamMembership `json:"data"`
		}
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
		require.Len(t, resp.Data, 1)
		require.Equal(t, int64(1), resp.Data[0].TeamID)
		require.Equal(t, "Core", resp.Data[0].TeamName)
	}

	// 5. Admin AdjustBalance requires non-zero amount
	{
		rec := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(rec)
		c.Request = httptest.NewRequest(http.MethodPost, "/api/v1/admin/teams/1/balance", bytes.NewReader([]byte(`{"amount":0}`)))
		c.Request.Header.Set("Content-Type", "application/json")
		c.Params = gin.Params{{Key: "id", Value: "1"}}
		c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: 99})
		adminH.AdjustBalance(c)
		require.Equal(t, http.StatusBadRequest, rec.Code)
	}
}
