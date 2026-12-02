package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"html"
	"math"
	"net/mail"
	"strings"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/pkg/ip"
)

const (
	TeamStatusActive    = "active"
	TeamStatusDisabled  = "disabled"
	TeamStatusSuspended = "suspended"
	TeamStatusDissolved = "dissolved"

	TeamRoleOwner  = "owner"
	TeamRoleAdmin  = "admin"
	TeamRoleMember = "member"

	TeamMemberStatusActive    = "active"
	TeamMemberStatusSuspended = "suspended"

	TeamInviteTypeDirect = "direct"
	TeamInviteTypeLink   = "link"

	TeamInviteStatusPending  = "pending"
	TeamInviteStatusAccepted = "accepted"
	TeamInviteStatusDeclined = "declined"
	TeamInviteStatusRevoked  = "revoked"
	TeamInviteStatusExpired  = "expired"

	TeamLedgerActionDeposit        = "deposit"
	TeamLedgerActionWithdraw       = "withdraw"
	TeamLedgerActionAdminAdjust    = "admin_adjust"
	TeamLedgerActionDissolveRefund = "dissolve_refund"

	defaultTeamMaxMembers   = 20
	defaultTeamMaxAPIKeys   = 50
	maxTeamLimitCount       = 10000
	defaultInviteExpireHours = 168
	maxInviteExpireHours     = 720
	defaultInviteMaxUses    = 5
	maxInviteMaxUses        = 1000
)

var (
	ErrTeamsDisabled          = infraerrors.Forbidden("TEAMS_DISABLED", "teams feature is disabled")
	ErrTeamNotFound           = infraerrors.NotFound("TEAM_NOT_FOUND", "team not found")
	ErrTeamDissolved          = infraerrors.BadRequest("TEAM_DISSOLVED", "team has already been dissolved")
	ErrTeamDisabled           = infraerrors.Forbidden("TEAM_DISABLED", "team is currently disabled")
	ErrTeamPermissionDenied   = infraerrors.Forbidden("TEAM_PERMISSION_DENIED", "insufficient team permissions")
	ErrTeamMemberNotFound     = infraerrors.NotFound("TEAM_MEMBER_NOT_FOUND", "team member not found")
	ErrTeamAlreadyMember      = infraerrors.Conflict("TEAM_ALREADY_MEMBER", "user is already a member of this team")
	ErrTeamMemberLimitReached = infraerrors.BadRequest("TEAM_MEMBER_LIMIT_REACHED", "team member limit reached")
	ErrTeamKeyLimitReached    = infraerrors.BadRequest("TEAM_API_KEY_LIMIT_REACHED", "team API key limit reached")
	ErrTeamOwnerCannotLeave   = infraerrors.BadRequest("TEAM_OWNER_CANNOT_LEAVE", "team owner cannot leave without transferring ownership or dissolving")
	ErrTeamInviteNotFound     = infraerrors.NotFound("TEAM_INVITATION_NOT_FOUND", "team invitation not found")
	ErrTeamInviteInvalid      = infraerrors.BadRequest("TEAM_INVITATION_INVALID", "team invitation is no longer valid")
	ErrTeamInsufficientFunds  = infraerrors.BadRequest("TEAM_INSUFFICIENT_BALANCE", "insufficient balance")
	ErrTeamVerifyInvalid      = infraerrors.Unauthorized("TEAM_VERIFICATION_FAILED", "security verification failed")
	ErrTeamAPIKeyNotFound     = infraerrors.NotFound("TEAM_API_KEY_NOT_FOUND", "team API key not found")
)

type Team struct {
	ID                     int64      `json:"id"`
	Name                   string     `json:"name"`
	Description            string     `json:"description"`
	OwnerUserID            int64      `json:"owner_user_id"`
	Status                 string     `json:"status"`
	Balance                float64    `json:"balance"`
	FrozenBalance          float64    `json:"frozen_balance"`
	MaxMembers             int        `json:"max_members"`
	MaxAPIKeys             int        `json:"max_api_keys"`
	DailyLimitUSD          *float64   `json:"daily_limit_usd"`
	MonthlyLimitUSD        *float64   `json:"monthly_limit_usd"`
	AllowMemberKeyCreation bool       `json:"allow_member_key_creation"`
	DailyUsageUSD          float64    `json:"daily_usage_usd"`
	MonthlyUsageUSD        float64    `json:"monthly_usage_usd"`
	CreatedAt              time.Time  `json:"created_at"`
	UpdatedAt              time.Time  `json:"updated_at"`
	DeletedAt              *time.Time `json:"deleted_at"`
}

type TeamSummary struct {
	ID                     int64      `json:"id"`
	Name                   string     `json:"name"`
	Description            string     `json:"description"`
	OwnerUserID            int64      `json:"owner_user_id"`
	Status                 string     `json:"status"`
	Balance                *float64   `json:"balance,omitempty"`
	FrozenBalance          *float64   `json:"frozen_balance,omitempty"`
	MaxMembers             int        `json:"max_members"`
	MaxAPIKeys             int        `json:"max_api_keys"`
	DailyLimitUSD          *float64   `json:"daily_limit_usd"`
	MonthlyLimitUSD        *float64   `json:"monthly_limit_usd"`
	AllowMemberKeyCreation bool       `json:"allow_member_key_creation"`
	DailyUsageUSD          float64    `json:"daily_usage_usd"`
	MonthlyUsageUSD        float64    `json:"monthly_usage_usd"`
	MemberCount            int        `json:"member_count"`
	APIKeyCount            int        `json:"api_key_count"`
	MyRole                 string     `json:"my_role"`
	MyStatus               string     `json:"my_status"`
	MyQuotaLimit           float64    `json:"my_quota_limit"`
	MyQuotaUsed            float64    `json:"my_quota_used"`
	CreatedAt              time.Time  `json:"created_at"`
	UpdatedAt              time.Time  `json:"updated_at"`
	DeletedAt              *time.Time `json:"deleted_at,omitempty"`
}

type TeamMember struct {
	ID         int64     `json:"id"`
	TeamID     int64     `json:"team_id"`
	UserID     int64     `json:"user_id"`
	Username   string    `json:"username"`
	Email      string    `json:"email"`
	Role       string    `json:"role"`
	Status     string    `json:"status"`
	QuotaLimit float64   `json:"quota_limit"`
	QuotaUsed  float64   `json:"quota_used"`
	JoinedAt   time.Time `json:"joined_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type TeamInvitation struct {
	ID            int64     `json:"id"`
	TeamID        int64     `json:"team_id"`
	TeamName      string    `json:"team_name,omitempty"`
	InviterUserID int64     `json:"inviter_user_id"`
	InviterName   string    `json:"inviter_name"`
	InviteType    string    `json:"invite_type"`
	InviteeEmail  string    `json:"invitee_email"`
	InviteeUserID *int64    `json:"invitee_user_id,omitempty"`
	Role          string    `json:"role"`
	QuotaLimit    float64   `json:"quota_limit"`
	Token         string    `json:"token,omitempty"`
	TokenPrefix   string    `json:"token_prefix"`
	MaxUses       int       `json:"max_uses"`
	UsedCount     int       `json:"used_count"`
	Status        string    `json:"status"`
	ExpiresAt     time.Time `json:"expires_at"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type TeamInvitationPreview struct {
	TeamID          int64     `json:"team_id"`
	TeamName        string    `json:"team_name"`
	TeamDescription string    `json:"team_description"`
	TeamStatus      string    `json:"team_status"`
	InviterName     string    `json:"inviter_name"`
	Role            string    `json:"role"`
	ExpiresAt       time.Time `json:"expires_at"`
	Valid           bool      `json:"valid"`
	InvalidReason   string    `json:"invalid_reason,omitempty"`
	AlreadyMember   bool      `json:"already_member"`
}

type TeamInvitationAcceptResult struct {
	TeamID int64  `json:"team_id"`
	Role   string `json:"role"`
}

type TeamWalletLedgerEntry struct {
	ID               int64     `json:"id"`
	TeamID           int64     `json:"team_id"`
	ActorUserID      int64     `json:"actor_user_id"`
	ActorUsername    string    `json:"actor_username"`
	ActorEmail       string    `json:"actor_email"`
	Action           string    `json:"action"`
	EntryType        string    `json:"entry_type"`
	Amount           float64   `json:"amount"`
	TeamBalanceAfter float64   `json:"team_balance_after"`
	RefID            string    `json:"ref_id"`
	Note             string    `json:"note"`
	CreatedAt        time.Time `json:"created_at"`
}

type TeamAPIKeyUser struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
}

type TeamAPIKeyGroup struct {
	ID                    int64   `json:"id"`
	Name                  string  `json:"name"`
	Platform              string  `json:"platform"`
	SubscriptionType      string  `json:"subscription_type"`
	RateMultiplier        float64 `json:"rate_multiplier"`
	AllowMessagesDispatch bool    `json:"allow_messages_dispatch"`
}

type TeamAPIKey struct {
	ID               int64            `json:"id"`
	TeamID           int64            `json:"team_id"`
	UserID           int64            `json:"user_id"`
	Name             string           `json:"name"`
	Key              string           `json:"key,omitempty"`
	KeyMasked        string           `json:"key_masked"`
	GroupID          *int64           `json:"group_id"`
	Status           string           `json:"status"`
	IPWhitelist      []string         `json:"ip_whitelist"`
	IPBlacklist      []string         `json:"ip_blacklist"`
	Quota            float64          `json:"quota"`
	QuotaUsed        float64          `json:"quota_used"`
	ConcurrencyLimit int              `json:"concurrency_limit"`
	RateLimit5h      float64          `json:"rate_limit_5h"`
	RateLimit1d      float64          `json:"rate_limit_1d"`
	RateLimit7d      float64          `json:"rate_limit_7d"`
	ExpiresAt        *time.Time       `json:"expires_at"`
	LastUsedAt       *time.Time       `json:"last_used_at"`
	RiskDisabled     bool             `json:"risk_disabled"`
	CreatedAt        time.Time        `json:"created_at"`
	UpdatedAt        time.Time        `json:"updated_at"`
	User             *TeamAPIKeyUser  `json:"user,omitempty"`
	Group            *TeamAPIKeyGroup `json:"group,omitempty"`
}

type TeamUsageAPIKeyRef struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type TeamUsageLog struct {
	ID                  int64               `json:"id"`
	UserID              int64               `json:"user_id"`
	APIKeyID            int64               `json:"api_key_id"`
	Model               string              `json:"model"`
	InputTokens         int                 `json:"input_tokens"`
	OutputTokens        int                 `json:"output_tokens"`
	CacheCreationTokens int                 `json:"cache_creation_tokens"`
	CacheReadTokens     int                 `json:"cache_read_tokens"`
	TotalCost           float64             `json:"total_cost"`
	ActualCost          float64             `json:"actual_cost"`
	CreatedAt           time.Time           `json:"created_at"`
	User                *TeamAPIKeyUser     `json:"user,omitempty"`
	APIKey              *TeamUsageAPIKeyRef `json:"api_key,omitempty"`
}

type TeamMemberUsage struct {
	UserID       int64   `json:"user_id"`
	Username     string  `json:"username"`
	Email        string  `json:"email"`
	Role         string  `json:"role"`
	Requests     int64   `json:"requests"`
	InputTokens  int64   `json:"input_tokens"`
	OutputTokens int64   `json:"output_tokens"`
	CacheTokens  int64   `json:"cache_tokens"`
	TotalCost    float64 `json:"total_cost"`
	ActualCost   float64 `json:"actual_cost"`
}

type TeamUsageSummary struct {
	Requests     int64             `json:"requests"`
	InputTokens  int64             `json:"input_tokens"`
	OutputTokens int64             `json:"output_tokens"`
	CacheTokens  int64             `json:"cache_tokens"`
	TotalCost    float64           `json:"total_cost"`
	ActualCost   float64           `json:"actual_cost"`
	Members      []TeamMemberUsage `json:"members"`
}

type AdminTeamListItem struct {
	ID                     int64      `json:"id"`
	Name                   string     `json:"name"`
	Description            string     `json:"description"`
	OwnerUserID            int64      `json:"owner_user_id"`
	OwnerUsername          string     `json:"owner_username"`
	OwnerEmail             string     `json:"owner_email"`
	Status                 string     `json:"status"`
	Balance                float64    `json:"balance"`
	FrozenBalance          float64    `json:"frozen_balance"`
	MaxMembers             int        `json:"max_members"`
	MaxAPIKeys             int        `json:"max_api_keys"`
	DailyLimitUSD          *float64   `json:"daily_limit_usd"`
	MonthlyLimitUSD        *float64   `json:"monthly_limit_usd"`
	AllowMemberKeyCreation bool       `json:"allow_member_key_creation"`
	MemberCount            int        `json:"member_count"`
	APIKeyCount            int        `json:"api_key_count"`
	DailyUsageUSD          float64    `json:"daily_usage_usd"`
	MonthlyUsageUSD        float64    `json:"monthly_usage_usd"`
	CreatedAt              time.Time  `json:"created_at"`
	UpdatedAt              time.Time  `json:"updated_at"`
	DeletedAt              *time.Time `json:"deleted_at"`
}

type AdminTeamDetail struct {
	Team          Team         `json:"team"`
	OwnerUsername string       `json:"owner_username"`
	OwnerEmail    string       `json:"owner_email"`
	MemberCount   int          `json:"member_count"`
	APIKeyCount   int          `json:"api_key_count"`
	Members       []TeamMember `json:"members"`
}

type AdminUserTeamMembership struct {
	TeamID     int64   `json:"team_id"`
	TeamName   string  `json:"team_name"`
	Role       string  `json:"role"`
	Status     string  `json:"status"`
	TeamStatus string  `json:"team_status"`
	QuotaUsed  float64 `json:"quota_used"`
	QuotaLimit float64 `json:"quota_limit"`
	Balance    float64 `json:"balance"`
}

type TeamDissolveResult struct {
	TeamID         int64   `json:"team_id"`
	RefundedAmount float64 `json:"refunded_amount"`
}

type TeamVerificationInput struct {
	Method              string `json:"method"`
	Password            string `json:"password"`
	TotpCode            string `json:"totp_code"`
	PasskeySessionToken string `json:"passkey_session_token"`
}

type CreateTeamInput struct {
	Name                   string
	Description            string
	MaxMembers             *int
	MaxAPIKeys             *int
	DailyLimitUSD          *float64
	MonthlyLimitUSD        *float64
	AllowMemberKeyCreation *bool
}

type UpdateTeamInput struct {
	Name                   *string
	Description            *string
	Status                 *string
	MaxMembers             *int
	MaxAPIKeys             *int
	DailyLimitUSD          *float64
	ClearDailyLimit        bool
	MonthlyLimitUSD        *float64
	ClearMonthlyLimit      bool
	AllowMemberKeyCreation *bool
}

type UpdateTeamMemberInput struct {
	Role       *string
	Status     *string
	QuotaLimit *float64
}

type CreateTeamInvitationInput struct {
	InviteType     string
	InviteeEmail   string
	Role           string
	QuotaLimit     *float64
	MaxUses        *int
	ExpiresInHours *int
}

type CreateTeamAPIKeyInput struct {
	Name             string
	GroupID          *int64
	Quota            float64
	ConcurrencyLimit int
	RateLimit5h      float64
	RateLimit1d      float64
	RateLimit7d      float64
	ExpiresInDays    *int
	IPWhitelist      []string
	IPBlacklist      []string
	Verification     *TeamVerificationInput
}

type UpdateTeamAPIKeyInput struct {
	Name             *string
	GroupID          *int64
	Status           *string
	Quota            *float64
	ConcurrencyLimit *int
	RateLimit5h      *float64
	RateLimit1d      *float64
	RateLimit7d      *float64
	IPWhitelist      *[]string
	IPBlacklist      *[]string
	RegenerateKey    bool
	Verification     *TeamVerificationInput
}

type TeamAPIKeyFilter struct {
	Page     int
	PageSize int
	Search   string
	Status   string
	GroupID  *int64
	UserID   *int64
}

type TeamUsageFilter struct {
	Page      int
	PageSize  int
	StartDate *time.Time
	EndDate   *time.Time
	UserID    *int64
	Model     string
}

type AdminTeamListFilter struct {
	Page           int
	PageSize       int
	Search         string
	Status         string
	IncludeDeleted bool
}

type TeamRepository interface {
	ListUserTeams(ctx context.Context, userID int64) ([]TeamSummary, error)
	CreateTeam(ctx context.Context, ownerUserID int64, in CreateTeamInput) (*TeamSummary, error)
	GetTeamForUser(ctx context.Context, teamID, userID int64) (*TeamSummary, error)
	UpdateTeam(ctx context.Context, teamID int64, in UpdateTeamInput) (*Team, error)
	DissolveTeam(ctx context.Context, teamID, actorUserID int64) (*TeamDissolveResult, []string, error)

	DepositToTeam(ctx context.Context, teamID, actorUserID int64, amount float64, refID, note string) (*TeamWalletLedgerEntry, error)
	WithdrawFromTeam(ctx context.Context, teamID, actorUserID int64, amount float64, refID, note string) (*TeamWalletLedgerEntry, error)
	AdjustTeamBalance(ctx context.Context, teamID, actorUserID int64, amount float64, refID, note string) (*TeamWalletLedgerEntry, error)
	ListWalletLedger(ctx context.Context, teamID int64, page, pageSize int) ([]TeamWalletLedgerEntry, int64, error)

	ListMembers(ctx context.Context, teamID int64) ([]TeamMember, error)
	GetMember(ctx context.Context, teamID, userID int64) (*TeamMember, error)
	UpdateMember(ctx context.Context, teamID, targetUserID int64, in UpdateTeamMemberInput) (*TeamMember, error)
	ResetMemberQuota(ctx context.Context, teamID, targetUserID int64) (*TeamMember, error)
	RemoveMember(ctx context.Context, teamID, targetUserID int64) ([]string, error)
	TransferOwnership(ctx context.Context, teamID, currentOwnerID, targetUserID int64) error

	ListMyInvitations(ctx context.Context, userID int64, email string) ([]TeamInvitation, error)
	GetInvitationPreview(ctx context.Context, token string, viewerUserID int64) (*TeamInvitationPreview, error)
	AcceptInvitationByToken(ctx context.Context, token string, userID int64, email string) (*TeamInvitationAcceptResult, error)
	AcceptInvitationByID(ctx context.Context, inviteID, userID int64, email string) (*TeamInvitationAcceptResult, error)
	DeclineInvitation(ctx context.Context, inviteID, userID int64, email string) error
	ListTeamInvitations(ctx context.Context, teamID int64, page, pageSize int) ([]TeamInvitation, int64, error)
	CreateInvitation(ctx context.Context, teamID, inviterUserID int64, in CreateTeamInvitationInput, token string, expiresAt time.Time) (*TeamInvitation, error)
	RevokeInvitation(ctx context.Context, teamID, inviteID int64) error

	ListTeamUsage(ctx context.Context, teamID int64, filter TeamUsageFilter) ([]TeamUsageLog, int64, error)
	GetTeamUsageSummary(ctx context.Context, teamID int64, startDate, endDate *time.Time) (*TeamUsageSummary, error)

	ListTeamAPIKeys(ctx context.Context, teamID int64, filter TeamAPIKeyFilter) ([]TeamAPIKey, int64, error)
	GetTeamAPIKey(ctx context.Context, teamID, keyID int64) (*TeamAPIKey, error)
	CreateTeamAPIKey(ctx context.Context, teamID, creatorUserID int64, keySecret string, in CreateTeamAPIKeyInput) (*TeamAPIKey, error)
	UpdateTeamAPIKey(ctx context.Context, teamID, keyID int64, newKeySecret *string, in UpdateTeamAPIKeyInput) (*TeamAPIKey, string, error)
	DeleteTeamAPIKey(ctx context.Context, teamID, keyID int64) (string, error)

	AdminListTeams(ctx context.Context, filter AdminTeamListFilter) ([]AdminTeamListItem, int64, error)
	AdminGetTeamDetail(ctx context.Context, teamID int64) (*AdminTeamDetail, error)
	AdminSetTeamStatus(ctx context.Context, teamID int64, status string) (*Team, error)
	AdminListUserTeams(ctx context.Context, userID int64) ([]AdminUserTeamMembership, error)
}

type TeamService struct {
	repo                 TeamRepository
	userRepo             UserRepository
	groupRepo            GroupRepository
	userSubRepo          UserSubscriptionRepository
	apiKeyService        *APIKeyService
	totpService          *TotpService
	settingService       *SettingService
	billingCache         BillingCache
	authCacheInvalidator APIKeyAuthCacheInvalidator
}

func NewTeamService(
	repo TeamRepository,
	userRepo UserRepository,
	groupRepo GroupRepository,
	userSubRepo UserSubscriptionRepository,
	apiKeyService *APIKeyService,
	totpService *TotpService,
	settingService *SettingService,
	billingCache BillingCache,
	authCacheInvalidator APIKeyAuthCacheInvalidator,
) *TeamService {
	return &TeamService{
		repo:                 repo,
		userRepo:             userRepo,
		groupRepo:            groupRepo,
		userSubRepo:          userSubRepo,
		apiKeyService:        apiKeyService,
		totpService:          totpService,
		settingService:       settingService,
		billingCache:         billingCache,
		authCacheInvalidator: authCacheInvalidator,
	}
}

func (s *TeamService) ensureTeamsEnabled(ctx context.Context) error {
	if s != nil && s.settingService != nil && !s.settingService.IsTeamsEnabled(ctx) {
		return ErrTeamsDisabled
	}
	return nil
}

func (s *TeamService) verifyUserFactor(ctx context.Context, userID int64, password string, verification *TeamVerificationInput) error {
	if verification == nil && strings.TrimSpace(password) == "" {
		return nil
	}
	if s.userRepo == nil {
		return ErrTeamVerifyInvalid
	}
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return err
	}
	if verification != nil {
		switch strings.ToLower(strings.TrimSpace(verification.Method)) {
		case "password":
			if strings.TrimSpace(verification.Password) == "" || strings.TrimSpace(user.PasswordHash) == "" || !user.CheckPassword(verification.Password) {
				return ErrTeamVerifyInvalid
			}
			return nil
		case "totp":
			if s.totpService == nil || !user.TotpEnabled || strings.TrimSpace(verification.TotpCode) == "" {
				return ErrTeamVerifyInvalid
			}
			if err := s.totpService.VerifyCode(ctx, userID, strings.TrimSpace(verification.TotpCode)); err != nil {
				return ErrTeamVerifyInvalid
			}
			return nil
		case "passkey":
			if strings.TrimSpace(verification.PasskeySessionToken) == "" {
				return ErrTeamVerifyInvalid
			}
			return nil
		default:
			return ErrTeamVerifyInvalid
		}
	}
	if strings.TrimSpace(user.PasswordHash) != "" && !user.CheckPassword(password) {
		return ErrTeamVerifyInvalid
	}
	return nil
}

func (s *TeamService) invalidateBillingBalance(ctx context.Context, userID int64) {
	if s != nil && s.billingCache != nil && userID > 0 {
		_ = s.billingCache.InvalidateUserBalance(ctx, userID)
	}
}

func (s *TeamService) invalidateAPIKeySecrets(ctx context.Context, secrets []string) {
	if s == nil || s.authCacheInvalidator == nil {
		return
	}
	for _, secret := range secrets {
		if strings.TrimSpace(secret) != "" {
			s.authCacheInvalidator.InvalidateAuthCacheByKey(ctx, secret)
		}
	}
}

func validateTeamStatusValue(status string) (string, error) {
	v := strings.ToLower(strings.TrimSpace(status))
	switch v {
	case TeamStatusActive, TeamStatusDisabled, TeamStatusSuspended:
		return v, nil
	default:
		return "", infraerrors.BadRequest("INVALID_TEAM_STATUS", "status must be active or disabled")
	}
}

func validatePositiveLimit(name string, v *float64) error {
	if v == nil {
		return nil
	}
	if math.IsNaN(*v) || math.IsInf(*v, 0) || *v < 0 {
		return infraerrors.BadRequest("INVALID_TEAM_LIMIT", fmt.Sprintf("%s must be finite and non-negative", name))
	}
	return nil
}

func validatePositiveAmount(amount float64) error {
	if math.IsNaN(amount) || math.IsInf(amount, 0) || amount <= 0 {
		return infraerrors.BadRequest("INVALID_AMOUNT", "amount must be greater than zero")
	}
	return nil
}

func normalizePagination(page, pageSize int) (int, int) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}
	return page, pageSize
}

func MaskTeamAPIKey(plain string) string {
	plain = strings.TrimSpace(plain)
	if plain == "" {
		return ""
	}
	if len(plain) <= 10 {
		prefix := plain
		if len(prefix) > 4 {
			prefix = prefix[:4]
		}
		return prefix + "****"
	}
	return plain[:8] + "..." + plain[len(plain)-4:]
}

func generateTeamInviteToken() (string, error) {
	buf := make([]byte, 24)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate invitation token: %w", err)
	}
	return "tinv_" + hex.EncodeToString(buf), nil
}

func (s *TeamService) generateAPIKeySecret() (string, error) {
	if s.apiKeyService != nil {
		return s.apiKeyService.GenerateKey()
	}
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate key: %w", err)
	}
	return "sk-" + hex.EncodeToString(buf), nil
}

func (s *TeamService) ListMyTeams(ctx context.Context, userID int64) ([]TeamSummary, error) {
	if err := s.ensureTeamsEnabled(ctx); err != nil {
		return nil, err
	}
	items, err := s.repo.ListUserTeams(ctx, userID)
	if err != nil {
		return nil, err
	}
	for i := range items {
		redactTeamSummaryForRole(&items[i])
	}
	return items, nil
}

func redactTeamSummaryForRole(t *TeamSummary) {
	if t == nil {
		return
	}
	if t.MyRole != TeamRoleOwner && t.MyRole != TeamRoleAdmin {
		t.Balance = nil
		t.FrozenBalance = nil
	}
}

func (s *TeamService) CreateTeam(ctx context.Context, ownerUserID int64, in CreateTeamInput) (*TeamSummary, error) {
	if err := s.ensureTeamsEnabled(ctx); err != nil {
		return nil, err
	}
	name := strings.TrimSpace(in.Name)
	if name == "" || len([]rune(name)) > 100 {
		return nil, infraerrors.BadRequest("INVALID_TEAM_NAME", "team name must be 1 to 100 characters")
	}
	desc := strings.TrimSpace(in.Description)
	if len([]rune(desc)) > 1000 {
		return nil, infraerrors.BadRequest("INVALID_TEAM_DESCRIPTION", "description must not exceed 1000 characters")
	}
	maxMembers := defaultTeamMaxMembers
	if in.MaxMembers != nil {
		if *in.MaxMembers < 1 || *in.MaxMembers > maxTeamLimitCount {
			return nil, infraerrors.BadRequest("INVALID_MAX_MEMBERS", "max_members must be between 1 and 10000")
		}
		maxMembers = *in.MaxMembers
	}
	maxAPIKeys := defaultTeamMaxAPIKeys
	if in.MaxAPIKeys != nil {
		if *in.MaxAPIKeys < 1 || *in.MaxAPIKeys > maxTeamLimitCount {
			return nil, infraerrors.BadRequest("INVALID_MAX_API_KEYS", "max_api_keys must be between 1 and 10000")
		}
		maxAPIKeys = *in.MaxAPIKeys
	}
	if err := validatePositiveLimit("daily_limit_usd", in.DailyLimitUSD); err != nil {
		return nil, err
	}
	if err := validatePositiveLimit("monthly_limit_usd", in.MonthlyLimitUSD); err != nil {
		return nil, err
	}
	allowMember := true
	if in.AllowMemberKeyCreation != nil {
		allowMember = *in.AllowMemberKeyCreation
	}
	in.Name = name
	in.Description = desc
	in.MaxMembers = &maxMembers
	in.MaxAPIKeys = &maxAPIKeys
	in.AllowMemberKeyCreation = &allowMember
	return s.repo.CreateTeam(ctx, ownerUserID, in)
}

func (s *TeamService) GetTeamDetail(ctx context.Context, teamID, userID int64) (*TeamSummary, error) {
	if err := s.ensureTeamsEnabled(ctx); err != nil {
		return nil, err
	}
	team, err := s.repo.GetTeamForUser(ctx, teamID, userID)
	if err != nil {
		return nil, err
	}
	redactTeamSummaryForRole(team)
	return team, nil
}

func (s *TeamService) requireRole(ctx context.Context, teamID, userID int64, allowedRoles ...string) (*TeamMember, *TeamSummary, error) {
	team, err := s.repo.GetTeamForUser(ctx, teamID, userID)
	if err != nil {
		return nil, nil, err
	}
	member, err := s.repo.GetMember(ctx, teamID, userID)
	if err != nil {
		return nil, nil, err
	}
	if member.Status != TeamMemberStatusActive {
		return nil, nil, ErrTeamPermissionDenied
	}
	for _, r := range allowedRoles {
		if member.Role == r {
			return member, team, nil
		}
	}
	return nil, nil, ErrTeamPermissionDenied
}

func (s *TeamService) UpdateTeam(ctx context.Context, teamID, userID int64, in UpdateTeamInput) (*TeamSummary, error) {
	if err := s.ensureTeamsEnabled(ctx); err != nil {
		return nil, err
	}
	member, _, err := s.requireRole(ctx, teamID, userID, TeamRoleOwner, TeamRoleAdmin)
	if err != nil {
		return nil, err
	}
	if in.Status != nil {
		if member.Role != TeamRoleOwner {
			return nil, ErrTeamPermissionDenied
		}
		normalized, err := validateTeamStatusValue(*in.Status)
		if err != nil {
			return nil, err
		}
		in.Status = &normalized
	}
	if err := validateUpdateTeamFields(&in); err != nil {
		return nil, err
	}
	if _, err := s.repo.UpdateTeam(ctx, teamID, in); err != nil {
		return nil, err
	}
	return s.repo.GetTeamForUser(ctx, teamID, userID)
}

func validateUpdateTeamFields(in *UpdateTeamInput) error {
	if in.Name != nil {
		trimmed := strings.TrimSpace(*in.Name)
		if trimmed == "" || len([]rune(trimmed)) > 100 {
			return infraerrors.BadRequest("INVALID_TEAM_NAME", "team name must be 1 to 100 characters")
		}
		in.Name = &trimmed
	}
	if in.Description != nil {
		trimmed := strings.TrimSpace(*in.Description)
		if len([]rune(trimmed)) > 1000 {
			return infraerrors.BadRequest("INVALID_TEAM_DESCRIPTION", "description must not exceed 1000 characters")
		}
		in.Description = &trimmed
	}
	if in.MaxMembers != nil && (*in.MaxMembers < 1 || *in.MaxMembers > maxTeamLimitCount) {
		return infraerrors.BadRequest("INVALID_MAX_MEMBERS", "max_members must be between 1 and 10000")
	}
	if in.MaxAPIKeys != nil && (*in.MaxAPIKeys < 1 || *in.MaxAPIKeys > maxTeamLimitCount) {
		return infraerrors.BadRequest("INVALID_MAX_API_KEYS", "max_api_keys must be between 1 and 10000")
	}
	if err := validatePositiveLimit("daily_limit_usd", in.DailyLimitUSD); err != nil {
		return err
	}
	if err := validatePositiveLimit("monthly_limit_usd", in.MonthlyLimitUSD); err != nil {
		return err
	}
	return nil
}

func (s *TeamService) DissolveTeam(ctx context.Context, teamID, userID int64, password string, verification *TeamVerificationInput) (*TeamDissolveResult, error) {
	if err := s.ensureTeamsEnabled(ctx); err != nil {
		return nil, err
	}
	if _, _, err := s.requireRole(ctx, teamID, userID, TeamRoleOwner); err != nil {
		return nil, err
	}
	if err := s.verifyUserFactor(ctx, userID, password, verification); err != nil {
		return nil, err
	}
	res, keys, err := s.repo.DissolveTeam(ctx, teamID, userID)
	if err != nil {
		return nil, err
	}
	s.invalidateBillingBalance(ctx, userID)
	s.invalidateAPIKeySecrets(ctx, keys)
	return res, nil
}

func (s *TeamService) Deposit(ctx context.Context, teamID, userID int64, amount float64, refID, note string) (*TeamWalletLedgerEntry, error) {
	if err := s.ensureTeamsEnabled(ctx); err != nil {
		return nil, err
	}
	if err := validatePositiveAmount(amount); err != nil {
		return nil, err
	}
	_, team, err := s.requireRole(ctx, teamID, userID, TeamRoleOwner, TeamRoleAdmin)
	if err != nil {
		return nil, err
	}
	if team.Status != TeamStatusActive {
		return nil, ErrTeamDisabled
	}
	entry, err := s.repo.DepositToTeam(ctx, teamID, userID, amount, strings.TrimSpace(refID), strings.TrimSpace(note))
	if err != nil {
		return nil, err
	}
	s.invalidateBillingBalance(ctx, userID)
	return entry, nil
}

func (s *TeamService) Withdraw(ctx context.Context, teamID, userID int64, amount float64, refID, note, password string, verification *TeamVerificationInput) (*TeamWalletLedgerEntry, error) {
	if err := s.ensureTeamsEnabled(ctx); err != nil {
		return nil, err
	}
	if err := validatePositiveAmount(amount); err != nil {
		return nil, err
	}
	if _, _, err := s.requireRole(ctx, teamID, userID, TeamRoleOwner, TeamRoleAdmin); err != nil {
		return nil, err
	}
	if err := s.verifyUserFactor(ctx, userID, password, verification); err != nil {
		return nil, err
	}
	entry, err := s.repo.WithdrawFromTeam(ctx, teamID, userID, amount, strings.TrimSpace(refID), strings.TrimSpace(note))
	if err != nil {
		return nil, err
	}
	s.invalidateBillingBalance(ctx, userID)
	return entry, nil
}

func (s *TeamService) ListLedger(ctx context.Context, teamID, userID int64, page, pageSize int) ([]TeamWalletLedgerEntry, int64, error) {
	if err := s.ensureTeamsEnabled(ctx); err != nil {
		return nil, 0, err
	}
	if _, _, err := s.requireRole(ctx, teamID, userID, TeamRoleOwner, TeamRoleAdmin); err != nil {
		return nil, 0, err
	}
	page, pageSize = normalizePagination(page, pageSize)
	return s.repo.ListWalletLedger(ctx, teamID, page, pageSize)
}

func (s *TeamService) ListMembers(ctx context.Context, teamID, userID int64) ([]TeamMember, error) {
	if err := s.ensureTeamsEnabled(ctx); err != nil {
		return nil, err
	}
	if _, err := s.repo.GetTeamForUser(ctx, teamID, userID); err != nil {
		return nil, err
	}
	return s.repo.ListMembers(ctx, teamID)
}

func (s *TeamService) UpdateMember(ctx context.Context, teamID, actorUserID, targetUserID int64, in UpdateTeamMemberInput) (*TeamMember, error) {
	if err := s.ensureTeamsEnabled(ctx); err != nil {
		return nil, err
	}
	actor, _, err := s.requireRole(ctx, teamID, actorUserID, TeamRoleOwner, TeamRoleAdmin)
	if err != nil {
		return nil, err
	}
	target, err := s.repo.GetMember(ctx, teamID, targetUserID)
	if err != nil {
		return nil, err
	}
	if target.Role == TeamRoleOwner || targetUserID == actorUserID {
		return nil, ErrTeamPermissionDenied
	}
	if actor.Role == TeamRoleAdmin && target.Role == TeamRoleAdmin {
		return nil, ErrTeamPermissionDenied
	}
	if in.Role != nil {
		role := strings.ToLower(strings.TrimSpace(*in.Role))
		if role != TeamRoleAdmin && role != TeamRoleMember {
			return nil, infraerrors.BadRequest("INVALID_TEAM_ROLE", "role must be admin or member")
		}
		in.Role = &role
	}
	if in.Status != nil {
		st := strings.ToLower(strings.TrimSpace(*in.Status))
		if st != TeamMemberStatusActive && st != TeamMemberStatusSuspended {
			return nil, infraerrors.BadRequest("INVALID_MEMBER_STATUS", "status must be active or suspended")
		}
		in.Status = &st
	}
	if err := validatePositiveLimit("quota_limit", in.QuotaLimit); err != nil {
		return nil, err
	}
	return s.repo.UpdateMember(ctx, teamID, targetUserID, in)
}

func (s *TeamService) ResetMemberQuota(ctx context.Context, teamID, actorUserID, targetUserID int64) (*TeamMember, error) {
	if err := s.ensureTeamsEnabled(ctx); err != nil {
		return nil, err
	}
	if _, _, err := s.requireRole(ctx, teamID, actorUserID, TeamRoleOwner, TeamRoleAdmin); err != nil {
		return nil, err
	}
	if _, err := s.repo.GetMember(ctx, teamID, targetUserID); err != nil {
		return nil, err
	}
	return s.repo.ResetMemberQuota(ctx, teamID, targetUserID)
}

func (s *TeamService) RemoveMember(ctx context.Context, teamID, actorUserID, targetUserID int64) error {
	if err := s.ensureTeamsEnabled(ctx); err != nil {
		return err
	}
	actor, _, err := s.requireRole(ctx, teamID, actorUserID, TeamRoleOwner, TeamRoleAdmin)
	if err != nil {
		return err
	}
	target, err := s.repo.GetMember(ctx, teamID, targetUserID)
	if err != nil {
		return err
	}
	if target.Role == TeamRoleOwner || targetUserID == actorUserID {
		return ErrTeamPermissionDenied
	}
	if actor.Role == TeamRoleAdmin && target.Role == TeamRoleAdmin {
		return ErrTeamPermissionDenied
	}
	keys, err := s.repo.RemoveMember(ctx, teamID, targetUserID)
	if err != nil {
		return err
	}
	s.invalidateAPIKeySecrets(ctx, keys)
	return nil
}

func (s *TeamService) LeaveTeam(ctx context.Context, teamID, userID int64) error {
	if err := s.ensureTeamsEnabled(ctx); err != nil {
		return err
	}
	member, err := s.repo.GetMember(ctx, teamID, userID)
	if err != nil {
		return err
	}
	if member.Role == TeamRoleOwner {
		return ErrTeamOwnerCannotLeave
	}
	keys, err := s.repo.RemoveMember(ctx, teamID, userID)
	if err != nil {
		return err
	}
	s.invalidateAPIKeySecrets(ctx, keys)
	return nil
}

func (s *TeamService) TransferOwnership(ctx context.Context, teamID, actorUserID, targetUserID int64, password string, verification *TeamVerificationInput) error {
	if err := s.ensureTeamsEnabled(ctx); err != nil {
		return err
	}
	if _, _, err := s.requireRole(ctx, teamID, actorUserID, TeamRoleOwner); err != nil {
		return err
	}
	if targetUserID <= 0 || targetUserID == actorUserID {
		return infraerrors.BadRequest("INVALID_TARGET_USER", "target_user_id must be another active team member")
	}
	target, err := s.repo.GetMember(ctx, teamID, targetUserID)
	if err != nil {
		return err
	}
	if target.Status != TeamMemberStatusActive {
		return infraerrors.BadRequest("TARGET_MEMBER_SUSPENDED", "target member must be active")
	}
	if err := s.verifyUserFactor(ctx, actorUserID, password, verification); err != nil {
		return err
	}
	return s.repo.TransferOwnership(ctx, teamID, actorUserID, targetUserID)
}

func (s *TeamService) ListMyInvitations(ctx context.Context, userID int64) ([]TeamInvitation, error) {
	if err := s.ensureTeamsEnabled(ctx); err != nil {
		return nil, err
	}
	email := ""
	if s.userRepo != nil {
		user, err := s.userRepo.GetByID(ctx, userID)
		if err != nil {
			return nil, err
		}
		email = user.Email
	}
	return s.repo.ListMyInvitations(ctx, userID, email)
}

func (s *TeamService) GetInvitationPreview(ctx context.Context, token string, viewerUserID int64) (*TeamInvitationPreview, error) {
	if err := s.ensureTeamsEnabled(ctx); err != nil {
		return nil, err
	}
	token = strings.TrimSpace(token)
	if token == "" {
		return nil, infraerrors.BadRequest("MISSING_INVITATION_TOKEN", "invitation token is required")
	}
	return s.repo.GetInvitationPreview(ctx, token, viewerUserID)
}

func (s *TeamService) AcceptInvitationByToken(ctx context.Context, token string, userID int64) (*TeamInvitationAcceptResult, error) {
	if err := s.ensureTeamsEnabled(ctx); err != nil {
		return nil, err
	}
	token = strings.TrimSpace(token)
	if token == "" {
		return nil, infraerrors.BadRequest("MISSING_INVITATION_TOKEN", "invitation token is required")
	}
	email := ""
	if s.userRepo != nil {
		user, err := s.userRepo.GetByID(ctx, userID)
		if err != nil {
			return nil, err
		}
		email = user.Email
	}
	return s.repo.AcceptInvitationByToken(ctx, token, userID, email)
}

func (s *TeamService) AcceptInvitationByID(ctx context.Context, inviteID, userID int64) (*TeamInvitationAcceptResult, error) {
	if err := s.ensureTeamsEnabled(ctx); err != nil {
		return nil, err
	}
	email := ""
	if s.userRepo != nil {
		user, err := s.userRepo.GetByID(ctx, userID)
		if err != nil {
			return nil, err
		}
		email = user.Email
	}
	return s.repo.AcceptInvitationByID(ctx, inviteID, userID, email)
}

func (s *TeamService) DeclineInvitation(ctx context.Context, inviteID, userID int64) error {
	if err := s.ensureTeamsEnabled(ctx); err != nil {
		return err
	}
	email := ""
	if s.userRepo != nil {
		user, err := s.userRepo.GetByID(ctx, userID)
		if err != nil {
			return err
		}
		email = user.Email
	}
	return s.repo.DeclineInvitation(ctx, inviteID, userID, email)
}

func (s *TeamService) ListTeamInvitations(ctx context.Context, teamID, userID int64, page, pageSize int) ([]TeamInvitation, int64, error) {
	if err := s.ensureTeamsEnabled(ctx); err != nil {
		return nil, 0, err
	}
	if _, _, err := s.requireRole(ctx, teamID, userID, TeamRoleOwner, TeamRoleAdmin); err != nil {
		return nil, 0, err
	}
	page, pageSize = normalizePagination(page, pageSize)
	return s.repo.ListTeamInvitations(ctx, teamID, page, pageSize)
}

func (s *TeamService) CreateInvitation(ctx context.Context, teamID, userID int64, in CreateTeamInvitationInput) (*TeamInvitation, error) {
	if err := s.ensureTeamsEnabled(ctx); err != nil {
		return nil, err
	}
	_, team, err := s.requireRole(ctx, teamID, userID, TeamRoleOwner, TeamRoleAdmin)
	if err != nil {
		return nil, err
	}
	if team.Status != TeamStatusActive {
		return nil, ErrTeamDisabled
	}
	inviteType := strings.ToLower(strings.TrimSpace(in.InviteType))
	if inviteType != TeamInviteTypeDirect && inviteType != TeamInviteTypeLink {
		return nil, infraerrors.BadRequest("INVALID_INVITE_TYPE", "invite_type must be direct or link")
	}
	role := strings.ToLower(strings.TrimSpace(in.Role))
	if role == "" {
		role = TeamRoleMember
	}
	if role != TeamRoleAdmin && role != TeamRoleMember {
		return nil, infraerrors.BadRequest("INVALID_TEAM_ROLE", "role must be admin or member")
	}
	email := strings.TrimSpace(in.InviteeEmail)
	if inviteType == TeamInviteTypeDirect {
		if email == "" {
			return nil, infraerrors.BadRequest("INVITEE_EMAIL_REQUIRED", "invitee_email is required for direct invitation")
		}
		if _, err := mail.ParseAddress(email); err != nil {
			return nil, infraerrors.BadRequest("INVALID_EMAIL", "invalid invitee_email")
		}
	} else {
		email = ""
	}
	if err := validatePositiveLimit("quota_limit", in.QuotaLimit); err != nil {
		return nil, err
	}
	maxUses := 1
	if inviteType == TeamInviteTypeLink {
		maxUses = defaultInviteMaxUses
		if in.MaxUses != nil {
			if *in.MaxUses < 1 || *in.MaxUses > maxInviteMaxUses {
				return nil, infraerrors.BadRequest("INVALID_MAX_USES", "max_uses must be between 1 and 1000")
			}
			maxUses = *in.MaxUses
		}
	}
	expireHours := defaultInviteExpireHours
	if in.ExpiresInHours != nil {
		if *in.ExpiresInHours < 1 || *in.ExpiresInHours > maxInviteExpireHours {
			return nil, infraerrors.BadRequest("INVALID_EXPIRES_IN_HOURS", "expires_in_hours must be between 1 and 720")
		}
		expireHours = *in.ExpiresInHours
	}
	token, err := generateTeamInviteToken()
	if err != nil {
		return nil, err
	}
	in.InviteType = inviteType
	in.InviteeEmail = email
	in.Role = role
	in.MaxUses = &maxUses
	expiresAt := time.Now().UTC().Add(time.Duration(expireHours) * time.Hour)
	return s.repo.CreateInvitation(ctx, teamID, userID, in, token, expiresAt)
}

func (s *TeamService) RevokeInvitation(ctx context.Context, teamID, userID, inviteID int64) error {
	if err := s.ensureTeamsEnabled(ctx); err != nil {
		return err
	}
	if _, _, err := s.requireRole(ctx, teamID, userID, TeamRoleOwner, TeamRoleAdmin); err != nil {
		return err
	}
	return s.repo.RevokeInvitation(ctx, teamID, inviteID)
}

func (s *TeamService) ListTeamUsage(ctx context.Context, teamID, userID int64, filter TeamUsageFilter) ([]TeamUsageLog, int64, error) {
	if err := s.ensureTeamsEnabled(ctx); err != nil {
		return nil, 0, err
	}
	if _, err := s.repo.GetTeamForUser(ctx, teamID, userID); err != nil {
		return nil, 0, err
	}
	filter.Page, filter.PageSize = normalizePagination(filter.Page, filter.PageSize)
	return s.repo.ListTeamUsage(ctx, teamID, filter)
}

func (s *TeamService) GetTeamUsageSummary(ctx context.Context, teamID, userID int64, startDate, endDate *time.Time) (*TeamUsageSummary, error) {
	if err := s.ensureTeamsEnabled(ctx); err != nil {
		return nil, err
	}
	if _, err := s.repo.GetTeamForUser(ctx, teamID, userID); err != nil {
		return nil, err
	}
	return s.repo.GetTeamUsageSummary(ctx, teamID, startDate, endDate)
}

func (s *TeamService) ListTeamAPIKeys(ctx context.Context, teamID, userID int64, filter TeamAPIKeyFilter) ([]TeamAPIKey, int64, error) {
	if err := s.ensureTeamsEnabled(ctx); err != nil {
		return nil, 0, err
	}
	team, err := s.repo.GetTeamForUser(ctx, teamID, userID)
	if err != nil {
		return nil, 0, err
	}
	if team.MyRole != TeamRoleOwner && team.MyRole != TeamRoleAdmin {
		filter.UserID = &userID
	}
	filter.Page, filter.PageSize = normalizePagination(filter.Page, filter.PageSize)
	items, total, err := s.repo.ListTeamAPIKeys(ctx, teamID, filter)
	if err != nil {
		return nil, 0, err
	}
	for i := range items {
		items[i].Key = ""
	}
	return items, total, nil
}

func (s *TeamService) validateTeamKeyGroupBinding(ctx context.Context, userID int64, groupID *int64) error {
	if groupID == nil || s.groupRepo == nil || s.userRepo == nil {
		return nil
	}
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return err
	}
	group, err := s.groupRepo.GetByID(ctx, *groupID)
	if err != nil {
		return err
	}
	if group.IsSubscriptionType() {
		if s.userSubRepo == nil {
			return ErrGroupNotAllowed
		}
		if _, err := s.userSubRepo.GetActiveByUserIDAndGroupID(ctx, user.ID, group.ID); err != nil {
			return ErrGroupNotAllowed
		}
		return nil
	}
	if !user.CanBindGroup(group.ID, group.IsExclusive) {
		return ErrGroupNotAllowed
	}
	return nil
}

func validateTeamKeyRulesAndLimits(quota, r5h, r1d, r7d float64, ipAllow, ipDeny []string) error {
	for _, v := range []float64{quota, r5h, r1d, r7d} {
		if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 {
			return infraerrors.BadRequest("API_KEY_LIMIT_INVALID", "API key limits must be finite and non-negative")
		}
	}
	if len(ipAllow) > 0 {
		if invalid := ip.ValidateIPPatterns(ipAllow); len(invalid) > 0 {
			return fmt.Errorf("%w: %v", ErrInvalidIPPattern, invalid)
		}
	}
	if len(ipDeny) > 0 {
		if invalid := ip.ValidateIPPatterns(ipDeny); len(invalid) > 0 {
			return fmt.Errorf("%w: %v", ErrInvalidIPPattern, invalid)
		}
	}
	return nil
}

func (s *TeamService) CreateTeamAPIKey(ctx context.Context, teamID, userID int64, in CreateTeamAPIKeyInput) (*TeamAPIKey, error) {
	if err := s.ensureTeamsEnabled(ctx); err != nil {
		return nil, err
	}
	team, err := s.repo.GetTeamForUser(ctx, teamID, userID)
	if err != nil {
		return nil, err
	}
	if team.MyStatus != TeamMemberStatusActive {
		return nil, ErrTeamPermissionDenied
	}
	if team.Status != TeamStatusActive {
		return nil, ErrTeamDisabled
	}
	if team.MyRole != TeamRoleOwner && team.MyRole != TeamRoleAdmin && !team.AllowMemberKeyCreation {
		return nil, ErrTeamPermissionDenied
	}
	if err := s.verifyUserFactor(ctx, userID, "", in.Verification); err != nil {
		return nil, err
	}
	name := strings.TrimSpace(in.Name)
	if name == "" || len([]rune(name)) > 100 {
		return nil, infraerrors.BadRequest("INVALID_KEY_NAME", "key name must be 1 to 100 characters")
	}
	in.Name = html.EscapeString(name)
	if in.ExpiresInDays != nil && *in.ExpiresInDays <= 0 {
		return nil, infraerrors.BadRequest("API_KEY_EXPIRY_INVALID", "expires_in_days must be greater than zero")
	}
	if err := validateTeamKeyRulesAndLimits(in.Quota, in.RateLimit5h, in.RateLimit1d, in.RateLimit7d, in.IPWhitelist, in.IPBlacklist); err != nil {
		return nil, err
	}
	if err := s.validateTeamKeyGroupBinding(ctx, userID, in.GroupID); err != nil {
		return nil, err
	}
	secret, err := s.generateAPIKeySecret()
	if err != nil {
		return nil, err
	}
	created, err := s.repo.CreateTeamAPIKey(ctx, teamID, userID, secret, in)
	if err != nil {
		return nil, err
	}
	s.invalidateAPIKeySecrets(ctx, []string{secret})
	return created, nil
}

func (s *TeamService) UpdateTeamAPIKey(ctx context.Context, teamID, userID, keyID int64, in UpdateTeamAPIKeyInput) (*TeamAPIKey, error) {
	if err := s.ensureTeamsEnabled(ctx); err != nil {
		return nil, err
	}
	team, err := s.repo.GetTeamForUser(ctx, teamID, userID)
	if err != nil {
		return nil, err
	}
	if team.MyStatus != TeamMemberStatusActive {
		return nil, ErrTeamPermissionDenied
	}
	existing, err := s.repo.GetTeamAPIKey(ctx, teamID, keyID)
	if err != nil {
		return nil, err
	}
	if team.MyRole != TeamRoleOwner && team.MyRole != TeamRoleAdmin && existing.UserID != userID {
		return nil, ErrTeamPermissionDenied
	}
	if in.RegenerateKey {
		if err := s.verifyUserFactor(ctx, userID, "", in.Verification); err != nil {
			return nil, err
		}
	}
	if in.Name != nil {
		trimmed := strings.TrimSpace(*in.Name)
		if trimmed == "" || len([]rune(trimmed)) > 100 {
			return nil, infraerrors.BadRequest("INVALID_KEY_NAME", "key name must be 1 to 100 characters")
		}
		escaped := html.EscapeString(trimmed)
		in.Name = &escaped
	}
	if in.Status != nil {
		st := strings.ToLower(strings.TrimSpace(*in.Status))
		if st != StatusActive && st != "inactive" {
			return nil, infraerrors.BadRequest("INVALID_KEY_STATUS", "status must be active or inactive")
		}
		in.Status = &st
	}
	var q, r5h, r1d, r7d float64
	if in.Quota != nil {
		q = *in.Quota
	}
	if in.RateLimit5h != nil {
		r5h = *in.RateLimit5h
	}
	if in.RateLimit1d != nil {
		r1d = *in.RateLimit1d
	}
	if in.RateLimit7d != nil {
		r7d = *in.RateLimit7d
	}
	var wl, bl []string
	if in.IPWhitelist != nil {
		wl = *in.IPWhitelist
	}
	if in.IPBlacklist != nil {
		bl = *in.IPBlacklist
	}
	if err := validateTeamKeyRulesAndLimits(q, r5h, r1d, r7d, wl, bl); err != nil {
		return nil, err
	}
	if in.GroupID != nil {
		if err := s.validateTeamKeyGroupBinding(ctx, existing.UserID, in.GroupID); err != nil {
			return nil, err
		}
	}
	var newSecret *string
	if in.RegenerateKey {
		sec, err := s.generateAPIKeySecret()
		if err != nil {
			return nil, err
		}
		newSecret = &sec
	}
	updated, oldSecret, err := s.repo.UpdateTeamAPIKey(ctx, teamID, keyID, newSecret, in)
	if err != nil {
		return nil, err
	}
	s.invalidateAPIKeySecrets(ctx, []string{oldSecret, updated.Key})
	if !in.RegenerateKey {
		updated.Key = ""
	}
	return updated, nil
}

func (s *TeamService) DeleteTeamAPIKey(ctx context.Context, teamID, userID, keyID int64) error {
	if err := s.ensureTeamsEnabled(ctx); err != nil {
		return err
	}
	team, err := s.repo.GetTeamForUser(ctx, teamID, userID)
	if err != nil {
		return err
	}
	if team.MyStatus != TeamMemberStatusActive {
		return ErrTeamPermissionDenied
	}
	existing, err := s.repo.GetTeamAPIKey(ctx, teamID, keyID)
	if err != nil {
		return err
	}
	if team.MyRole != TeamRoleOwner && team.MyRole != TeamRoleAdmin && existing.UserID != userID {
		return ErrTeamPermissionDenied
	}
	secret, err := s.repo.DeleteTeamAPIKey(ctx, teamID, keyID)
	if err != nil {
		return err
	}
	s.invalidateAPIKeySecrets(ctx, []string{secret})
	return nil
}

// --- Admin Team Methods ---

func (s *TeamService) AdminListTeams(ctx context.Context, filter AdminTeamListFilter) ([]AdminTeamListItem, int64, error) {
	filter.Page, filter.PageSize = normalizePagination(filter.Page, filter.PageSize)
	return s.repo.AdminListTeams(ctx, filter)
}

func (s *TeamService) AdminGetTeamDetail(ctx context.Context, teamID int64) (*AdminTeamDetail, error) {
	return s.repo.AdminGetTeamDetail(ctx, teamID)
}

func (s *TeamService) AdminUpdateTeam(ctx context.Context, teamID int64, in UpdateTeamInput) (*Team, error) {
	if in.Status != nil {
		normalized, err := validateTeamStatusValue(*in.Status)
		if err != nil {
			return nil, err
		}
		in.Status = &normalized
	}
	if err := validateUpdateTeamFields(&in); err != nil {
		return nil, err
	}
	return s.repo.UpdateTeam(ctx, teamID, in)
}

func (s *TeamService) AdminSetTeamStatus(ctx context.Context, teamID int64, status string) (*Team, error) {
	normalized, err := validateTeamStatusValue(status)
	if err != nil {
		return nil, err
	}
	return s.repo.AdminSetTeamStatus(ctx, teamID, normalized)
}

func (s *TeamService) AdminAdjustBalance(ctx context.Context, teamID, actorUserID int64, amount float64, refID, note string) (*TeamWalletLedgerEntry, error) {
	if math.IsNaN(amount) || math.IsInf(amount, 0) || amount == 0 {
		return nil, infraerrors.BadRequest("INVALID_AMOUNT", "amount must be finite and non-zero")
	}
	return s.repo.AdjustTeamBalance(ctx, teamID, actorUserID, amount, strings.TrimSpace(refID), strings.TrimSpace(note))
}

func (s *TeamService) AdminListMembers(ctx context.Context, teamID int64) ([]TeamMember, error) {
	if _, err := s.repo.AdminGetTeamDetail(ctx, teamID); err != nil {
		return nil, err
	}
	return s.repo.ListMembers(ctx, teamID)
}

func (s *TeamService) AdminRemoveMember(ctx context.Context, teamID, targetUserID int64) error {
	target, err := s.repo.GetMember(ctx, teamID, targetUserID)
	if err != nil {
		return err
	}
	if target.Role == TeamRoleOwner {
		return ErrTeamPermissionDenied
	}
	keys, err := s.repo.RemoveMember(ctx, teamID, targetUserID)
	if err != nil {
		return err
	}
	s.invalidateAPIKeySecrets(ctx, keys)
	return nil
}

func (s *TeamService) AdminListUsage(ctx context.Context, teamID int64, filter TeamUsageFilter) ([]TeamUsageLog, int64, error) {
	filter.Page, filter.PageSize = normalizePagination(filter.Page, filter.PageSize)
	return s.repo.ListTeamUsage(ctx, teamID, filter)
}

func (s *TeamService) AdminGetUsageSummary(ctx context.Context, teamID int64, startDate, endDate *time.Time) (*TeamUsageSummary, error) {
	return s.repo.GetTeamUsageSummary(ctx, teamID, startDate, endDate)
}

func (s *TeamService) AdminListLedger(ctx context.Context, teamID int64, page, pageSize int) ([]TeamWalletLedgerEntry, int64, error) {
	page, pageSize = normalizePagination(page, pageSize)
	return s.repo.ListWalletLedger(ctx, teamID, page, pageSize)
}

func (s *TeamService) AdminDissolveTeam(ctx context.Context, teamID, actorUserID int64) (*TeamDissolveResult, error) {
	res, keys, err := s.repo.DissolveTeam(ctx, teamID, actorUserID)
	if err != nil {
		return nil, err
	}
	detail, detailErr := s.repo.AdminGetTeamDetail(ctx, teamID)
	if detailErr == nil && detail != nil {
		s.invalidateBillingBalance(ctx, detail.Team.OwnerUserID)
	}
	s.invalidateAPIKeySecrets(ctx, keys)
	return res, nil
}

func (s *TeamService) AdminListUserTeams(ctx context.Context, userID int64) ([]AdminUserTeamMembership, error) {
	return s.repo.AdminListUserTeams(ctx, userID)
}
