//go:build unit

package service

import (
	"context"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/stretchr/testify/require"
)

type teamRepoStub struct {
	teams       map[int64]*TeamSummary
	members     map[int64]map[int64]*TeamMember
	ledger      []TeamWalletLedgerEntry
	invitations []TeamInvitation
	apiKeys     map[int64]*TeamAPIKey
	userTeams   []AdminUserTeamMembership
	dissolvedID int64
	lastRemoved struct {
		teamID int64
		userID int64
	}
	lastTransfer struct {
		teamID int64
		from   int64
		to     int64
	}
}

func newTeamRepoStub() *teamRepoStub {
	bal := 100.0
	frozen := 0.0
	return &teamRepoStub{
		teams: map[int64]*TeamSummary{
			1: {
				ID:                     1,
				Name:                   "Alpha",
				OwnerUserID:            10,
				Status:                 TeamStatusActive,
				Balance:                &bal,
				FrozenBalance:          &frozen,
				MaxMembers:             20,
				MaxAPIKeys:             50,
				AllowMemberKeyCreation: true,
				MemberCount:            2,
				APIKeyCount:            1,
				MyRole:                 TeamRoleOwner,
				MyStatus:               TeamMemberStatusActive,
			},
		},
		members: map[int64]map[int64]*TeamMember{
			1: {
				10: {ID: 1, TeamID: 1, UserID: 10, Username: "owner", Email: "owner@example.com", Role: TeamRoleOwner, Status: TeamMemberStatusActive},
				11: {ID: 2, TeamID: 1, UserID: 11, Username: "bob", Email: "bob@example.com", Role: TeamRoleMember, Status: TeamMemberStatusActive, QuotaLimit: 50, QuotaUsed: 12},
			},
		},
		apiKeys: map[int64]*TeamAPIKey{
			100: {ID: 100, TeamID: 1, UserID: 11, Name: "bob-key", Key: "sk-secret1234567890", KeyMasked: "sk-secre...7890", Status: StatusActive},
		},
	}
}

func (s *teamRepoStub) ListUserTeams(_ context.Context, userID int64) ([]TeamSummary, error) {
	var out []TeamSummary
	for tid, mMap := range s.members {
		if m, ok := mMap[userID]; ok {
			t := *s.teams[tid]
			t.MyRole = m.Role
			t.MyStatus = m.Status
			t.MyQuotaLimit = m.QuotaLimit
			t.MyQuotaUsed = m.QuotaUsed
			out = append(out, t)
		}
	}
	return out, nil
}

func (s *teamRepoStub) CreateTeam(_ context.Context, ownerUserID int64, in CreateTeamInput) (*TeamSummary, error) {
	bal := 0.0
	frozen := 0.0
	t := &TeamSummary{
		ID:                     2,
		Name:                   in.Name,
		Description:            in.Description,
		OwnerUserID:            ownerUserID,
		Status:                 TeamStatusActive,
		Balance:                &bal,
		FrozenBalance:          &frozen,
		MaxMembers:             *in.MaxMembers,
		MaxAPIKeys:             *in.MaxAPIKeys,
		AllowMemberKeyCreation: *in.AllowMemberKeyCreation,
		MemberCount:            1,
		MyRole:                 TeamRoleOwner,
		MyStatus:               TeamMemberStatusActive,
	}
	s.teams[2] = t
	return t, nil
}

func (s *teamRepoStub) GetTeamForUser(_ context.Context, teamID, userID int64) (*TeamSummary, error) {
	t, ok := s.teams[teamID]
	if !ok {
		return nil, ErrTeamNotFound
	}
	m, ok := s.members[teamID][userID]
	if !ok {
		return nil, ErrTeamNotFound
	}
	cp := *t
	cp.MyRole = m.Role
	cp.MyStatus = m.Status
	cp.MyQuotaLimit = m.QuotaLimit
	cp.MyQuotaUsed = m.QuotaUsed
	return &cp, nil
}

func (s *teamRepoStub) UpdateTeam(_ context.Context, teamID int64, in UpdateTeamInput) (*Team, error) {
	t := s.teams[teamID]
	if in.Name != nil {
		t.Name = *in.Name
	}
	if in.Status != nil {
		t.Status = *in.Status
	}
	return &Team{ID: t.ID, Name: t.Name, Status: t.Status, OwnerUserID: t.OwnerUserID}, nil
}

func (s *teamRepoStub) DissolveTeam(_ context.Context, teamID, _ int64) (*TeamDissolveResult, []string, error) {
	s.dissolvedID = teamID
	return &TeamDissolveResult{TeamID: teamID, RefundedAmount: 100.0}, []string{"sk-secret1234567890"}, nil
}

func (s *teamRepoStub) DepositToTeam(_ context.Context, teamID, actorUserID int64, amount float64, refID, note string) (*TeamWalletLedgerEntry, error) {
	entry := TeamWalletLedgerEntry{ID: 1, TeamID: teamID, ActorUserID: actorUserID, Action: TeamLedgerActionDeposit, EntryType: TeamLedgerActionDeposit, Amount: amount, TeamBalanceAfter: 100 + amount, RefID: refID, Note: note}
	s.ledger = append(s.ledger, entry)
	return &entry, nil
}

func (s *teamRepoStub) WithdrawFromTeam(_ context.Context, teamID, actorUserID int64, amount float64, refID, note string) (*TeamWalletLedgerEntry, error) {
	entry := TeamWalletLedgerEntry{ID: 2, TeamID: teamID, ActorUserID: actorUserID, Action: TeamLedgerActionWithdraw, EntryType: TeamLedgerActionWithdraw, Amount: -amount, TeamBalanceAfter: 100 - amount, RefID: refID, Note: note}
	s.ledger = append(s.ledger, entry)
	return &entry, nil
}

func (s *teamRepoStub) AdjustTeamBalance(_ context.Context, teamID, actorUserID int64, amount float64, refID, note string) (*TeamWalletLedgerEntry, error) {
	entry := TeamWalletLedgerEntry{ID: 3, TeamID: teamID, ActorUserID: actorUserID, Action: TeamLedgerActionAdminAdjust, EntryType: TeamLedgerActionAdminAdjust, Amount: amount, TeamBalanceAfter: 100 + amount, RefID: refID, Note: note}
	return &entry, nil
}

func (s *teamRepoStub) ListWalletLedger(_ context.Context, _ int64, _, _ int) ([]TeamWalletLedgerEntry, int64, error) {
	return s.ledger, int64(len(s.ledger)), nil
}

func (s *teamRepoStub) ListMembers(_ context.Context, teamID int64) ([]TeamMember, error) {
	var out []TeamMember
	for _, m := range s.members[teamID] {
		out = append(out, *m)
	}
	return out, nil
}

func (s *teamRepoStub) GetMember(_ context.Context, teamID, userID int64) (*TeamMember, error) {
	m, ok := s.members[teamID][userID]
	if !ok {
		return nil, ErrTeamMemberNotFound
	}
	cp := *m
	return &cp, nil
}

func (s *teamRepoStub) UpdateMember(_ context.Context, teamID, targetUserID int64, in UpdateTeamMemberInput) (*TeamMember, error) {
	m := s.members[teamID][targetUserID]
	if in.Role != nil {
		m.Role = *in.Role
	}
	if in.Status != nil {
		m.Status = *in.Status
	}
	if in.QuotaLimit != nil {
		m.QuotaLimit = *in.QuotaLimit
	}
	return m, nil
}

func (s *teamRepoStub) ResetMemberQuota(_ context.Context, teamID, targetUserID int64) (*TeamMember, error) {
	m := s.members[teamID][targetUserID]
	m.QuotaUsed = 0
	return m, nil
}

func (s *teamRepoStub) RemoveMember(_ context.Context, teamID, targetUserID int64) ([]string, error) {
	s.lastRemoved.teamID = teamID
	s.lastRemoved.userID = targetUserID
	delete(s.members[teamID], targetUserID)
	return []string{"sk-secret1234567890"}, nil
}

func (s *teamRepoStub) TransferOwnership(_ context.Context, teamID, currentOwnerID, targetUserID int64) error {
	s.lastTransfer.teamID = teamID
	s.lastTransfer.from = currentOwnerID
	s.lastTransfer.to = targetUserID
	return nil
}

func (s *teamRepoStub) ListMyInvitations(_ context.Context, _ int64, _ string) ([]TeamInvitation, error) {
	return s.invitations, nil
}

func (s *teamRepoStub) GetInvitationPreview(_ context.Context, token string, _ int64) (*TeamInvitationPreview, error) {
	return &TeamInvitationPreview{TeamID: 1, TeamName: "Alpha", TeamStatus: TeamStatusActive, Role: TeamRoleMember, Valid: token == "valid"}, nil
}

func (s *teamRepoStub) AcceptInvitationByToken(_ context.Context, _ string, _ int64, _ string) (*TeamInvitationAcceptResult, error) {
	return &TeamInvitationAcceptResult{TeamID: 1, Role: TeamRoleMember}, nil
}

func (s *teamRepoStub) AcceptInvitationByID(_ context.Context, _ int64, _ int64, _ string) (*TeamInvitationAcceptResult, error) {
	return &TeamInvitationAcceptResult{TeamID: 1, Role: TeamRoleMember}, nil
}

func (s *teamRepoStub) DeclineInvitation(_ context.Context, _, _ int64, _ string) error { return nil }

func (s *teamRepoStub) ListTeamInvitations(_ context.Context, _ int64, _, _ int) ([]TeamInvitation, int64, error) {
	return s.invitations, int64(len(s.invitations)), nil
}

func (s *teamRepoStub) CreateInvitation(_ context.Context, teamID, inviterUserID int64, in CreateTeamInvitationInput, token string, expiresAt time.Time) (*TeamInvitation, error) {
	inv := TeamInvitation{
		ID:            10,
		TeamID:        teamID,
		InviterUserID: inviterUserID,
		InviteType:    in.InviteType,
		InviteeEmail:  in.InviteeEmail,
		Role:          in.Role,
		Token:         token,
		TokenPrefix:   token[:10],
		MaxUses:       *in.MaxUses,
		Status:        TeamInviteStatusPending,
		ExpiresAt:     expiresAt,
	}
	s.invitations = append(s.invitations, inv)
	return &inv, nil
}

func (s *teamRepoStub) RevokeInvitation(_ context.Context, _, _ int64) error { return nil }

func (s *teamRepoStub) ListTeamUsage(_ context.Context, _ int64, _ TeamUsageFilter) ([]TeamUsageLog, int64, error) {
	return []TeamUsageLog{}, 0, nil
}

func (s *teamRepoStub) GetTeamUsageSummary(_ context.Context, _ int64, _, _ *time.Time) (*TeamUsageSummary, error) {
	return &TeamUsageSummary{Members: []TeamMemberUsage{}}, nil
}

func (s *teamRepoStub) ListTeamAPIKeys(_ context.Context, _ int64, _ TeamAPIKeyFilter) ([]TeamAPIKey, int64, error) {
	var out []TeamAPIKey
	for _, k := range s.apiKeys {
		out = append(out, *k)
	}
	return out, int64(len(out)), nil
}

func (s *teamRepoStub) GetTeamAPIKey(_ context.Context, teamID, keyID int64) (*TeamAPIKey, error) {
	k, ok := s.apiKeys[keyID]
	if !ok || k.TeamID != teamID {
		return nil, ErrTeamAPIKeyNotFound
	}
	cp := *k
	return &cp, nil
}

func (s *teamRepoStub) CreateTeamAPIKey(_ context.Context, teamID, creatorUserID int64, keySecret string, in CreateTeamAPIKeyInput) (*TeamAPIKey, error) {
	k := &TeamAPIKey{
		ID:        101,
		TeamID:    teamID,
		UserID:    creatorUserID,
		Name:      in.Name,
		Key:       keySecret,
		KeyMasked: MaskTeamAPIKey(keySecret),
		Status:    StatusActive,
	}
	s.apiKeys[101] = k
	return k, nil
}

func (s *teamRepoStub) UpdateTeamAPIKey(_ context.Context, _ int64, keyID int64, newKeySecret *string, in UpdateTeamAPIKeyInput) (*TeamAPIKey, string, error) {
	k := s.apiKeys[keyID]
	old := k.Key
	if newKeySecret != nil {
		k.Key = *newKeySecret
		k.KeyMasked = MaskTeamAPIKey(*newKeySecret)
	}
	if in.Name != nil {
		k.Name = *in.Name
	}
	cp := *k
	return &cp, old, nil
}

func (s *teamRepoStub) DeleteTeamAPIKey(_ context.Context, _ int64, keyID int64) (string, error) {
	k := s.apiKeys[keyID]
	delete(s.apiKeys, keyID)
	return k.Key, nil
}

func (s *teamRepoStub) AdminListTeams(_ context.Context, _ AdminTeamListFilter) ([]AdminTeamListItem, int64, error) {
	return []AdminTeamListItem{}, 0, nil
}

func (s *teamRepoStub) AdminGetTeamDetail(_ context.Context, teamID int64) (*AdminTeamDetail, error) {
	t := s.teams[teamID]
	return &AdminTeamDetail{Team: Team{ID: t.ID, Name: t.Name, OwnerUserID: t.OwnerUserID, Status: t.Status}}, nil
}

func (s *teamRepoStub) AdminSetTeamStatus(_ context.Context, teamID int64, status string) (*Team, error) {
	t := s.teams[teamID]
	t.Status = status
	return &Team{ID: t.ID, Name: t.Name, Status: t.Status}, nil
}

func (s *teamRepoStub) AdminListUserTeams(_ context.Context, _ int64) ([]AdminUserTeamMembership, error) {
	return s.userTeams, nil
}

type teamInvalidatorStub struct {
	keys []string
}

func (i *teamInvalidatorStub) InvalidateAuthCacheByKey(_ context.Context, key string) {
	i.keys = append(i.keys, key)
}
func (i *teamInvalidatorStub) InvalidateAuthCacheByUserID(context.Context, int64)  {}
func (i *teamInvalidatorStub) InvalidateAuthCacheByGroupID(context.Context, int64) {}

type teamSettingRepoStub struct {
	values map[string]string
}

func (s *teamSettingRepoStub) Get(context.Context, string) (*Setting, error) {
	return nil, ErrSettingNotFound
}
func (s *teamSettingRepoStub) GetValue(_ context.Context, key string) (string, error) {
	if v, ok := s.values[key]; ok {
		return v, nil
	}
	return "", ErrSettingNotFound
}
func (s *teamSettingRepoStub) Set(context.Context, string, string) error { return nil }
func (s *teamSettingRepoStub) GetMultiple(_ context.Context, keys []string) (map[string]string, error) {
	out := make(map[string]string, len(keys))
	for _, k := range keys {
		if v, ok := s.values[k]; ok {
			out[k] = v
		}
	}
	return out, nil
}
func (s *teamSettingRepoStub) SetMultiple(context.Context, map[string]string) error { return nil }
func (s *teamSettingRepoStub) GetAll(context.Context) (map[string]string, error) {
	return s.values, nil
}
func (s *teamSettingRepoStub) Delete(context.Context, string) error { return nil }

func TestTeamService_ListMyTeams_RedactsMemberBalance(t *testing.T) {
	repo := newTeamRepoStub()
	svc := NewTeamService(repo, nil, nil, nil, nil, nil, NewSettingService(&teamSettingRepoStub{values: map[string]string{}}, &config.Config{}), nil, nil)

	ownerTeams, err := svc.ListMyTeams(context.Background(), 10)
	require.NoError(t, err)
	require.Len(t, ownerTeams, 1)
	require.NotNil(t, ownerTeams[0].Balance)

	memberTeams, err := svc.ListMyTeams(context.Background(), 11)
	require.NoError(t, err)
	require.Len(t, memberTeams, 1)
	require.Nil(t, memberTeams[0].Balance)
	require.Nil(t, memberTeams[0].FrozenBalance)
}

func TestTeamService_LeaveAndRemoveRules(t *testing.T) {
	repo := newTeamRepoStub()
	inv := &teamInvalidatorStub{}
	svc := NewTeamService(repo, nil, nil, nil, nil, nil, nil, nil, inv)

	// Owner cannot leave
	err := svc.LeaveTeam(context.Background(), 1, 10)
	require.ErrorIs(t, err, ErrTeamOwnerCannotLeave)

	// Member cannot remove owner
	err = svc.RemoveMember(context.Background(), 1, 11, 10)
	require.ErrorIs(t, err, ErrTeamPermissionDenied)

	// Member leaves and invalidates their keys
	err = svc.LeaveTeam(context.Background(), 1, 11)
	require.NoError(t, err)
	require.Equal(t, int64(11), repo.lastRemoved.userID)
	require.Equal(t, []string{"sk-secret1234567890"}, inv.keys)
}

func TestTeamService_APIKeyListOmitsRawKeyAndRotateReturnsNewSecret(t *testing.T) {
	repo := newTeamRepoStub()
	inv := &teamInvalidatorStub{}
	svc := NewTeamService(repo, nil, nil, nil, nil, nil, nil, nil, inv)

	keys, total, err := svc.ListTeamAPIKeys(context.Background(), 1, 10, TeamAPIKeyFilter{})
	require.NoError(t, err)
	require.Equal(t, int64(1), total)
	require.Empty(t, keys[0].Key)
	require.NotEmpty(t, keys[0].KeyMasked)

	rotated, err := svc.UpdateTeamAPIKey(context.Background(), 1, 10, 100, UpdateTeamAPIKeyInput{RegenerateKey: true})
	require.NoError(t, err)
	require.NotEmpty(t, rotated.Key)
	require.NotEqual(t, "sk-secret1234567890", rotated.Key)
	require.Contains(t, inv.keys, "sk-secret1234567890")
	require.Contains(t, inv.keys, rotated.Key)
}

func TestTeamService_DisabledFeatureBlocksUserEndpoints(t *testing.T) {
	repo := newTeamRepoStub()
	settings := NewSettingService(&teamSettingRepoStub{values: map[string]string{SettingKeyTeamsEnabled: "false"}}, &config.Config{})
	svc := NewTeamService(repo, nil, nil, nil, nil, nil, settings, nil, nil)

	_, err := svc.ListMyTeams(context.Background(), 10)
	require.ErrorIs(t, err, ErrTeamsDisabled)
}
