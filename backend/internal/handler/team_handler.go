package handler

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/pkg/timezone"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

type TeamHandler struct {
	teamService *service.TeamService
}

func NewTeamHandler(teamService *service.TeamService) *TeamHandler {
	return &TeamHandler{teamService: teamService}
}

func (h *TeamHandler) ensureService(c *gin.Context) bool {
	if h == nil || h.teamService == nil {
		response.Error(c, http.StatusServiceUnavailable, "Team service not available")
		return false
	}
	return true
}

func parseTeamDateBounds(c *gin.Context) (*time.Time, *time.Time, bool) {
	var startPtr, endPtr *time.Time
	if raw := strings.TrimSpace(c.Query("start_date")); raw != "" {
		t, err := timezone.ParseInLocation("2006-01-02", raw)
		if err != nil {
			response.BadRequest(c, "Invalid start_date format, expected YYYY-MM-DD")
			return nil, nil, false
		}
		startPtr = &t
	}
	if raw := strings.TrimSpace(c.Query("end_date")); raw != "" {
		t, err := timezone.ParseInLocation("2006-01-02", raw)
		if err != nil {
			response.BadRequest(c, "Invalid end_date format, expected YYYY-MM-DD")
			return nil, nil, false
		}
		end := t.AddDate(0, 0, 1)
		endPtr = &end
	}
	if startPtr != nil && endPtr != nil && !endPtr.After(*startPtr) {
		response.BadRequest(c, "end_date must not be earlier than start_date")
		return nil, nil, false
	}
	return startPtr, endPtr, true
}

// ListMyTeams handles GET /api/v1/teams
func (h *TeamHandler) ListMyTeams(c *gin.Context) {
	if !h.ensureService(c) {
		return
	}
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	items, err := h.teamService.ListMyTeams(c.Request.Context(), subject.UserID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, items)
}

type createTeamRequest struct {
	Name                   string   `json:"name" binding:"required"`
	Description            string   `json:"description"`
	MaxMembers             *int     `json:"max_members"`
	MaxAPIKeys             *int     `json:"max_api_keys"`
	DailyLimitUSD          *float64 `json:"daily_limit_usd"`
	MonthlyLimitUSD        *float64 `json:"monthly_limit_usd"`
	AllowMemberKeyCreation *bool    `json:"allow_member_key_creation"`
}

// Create handles POST /api/v1/teams
func (h *TeamHandler) Create(c *gin.Context) {
	if !h.ensureService(c) {
		return
	}
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	var req createTeamRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	created, err := h.teamService.CreateTeam(c.Request.Context(), subject.UserID, service.CreateTeamInput{
		Name:                   req.Name,
		Description:            req.Description,
		MaxMembers:             req.MaxMembers,
		MaxAPIKeys:             req.MaxAPIKeys,
		DailyLimitUSD:          req.DailyLimitUSD,
		MonthlyLimitUSD:        req.MonthlyLimitUSD,
		AllowMemberKeyCreation: req.AllowMemberKeyCreation,
	})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, created)
}

// GetDetail handles GET /api/v1/teams/:id
func (h *TeamHandler) GetDetail(c *gin.Context) {
	if !h.ensureService(c) {
		return
	}
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	teamID, ok := parsePositiveIDParam(c, "id", "team ID")
	if !ok {
		return
	}
	detail, err := h.teamService.GetTeamDetail(c.Request.Context(), teamID, subject.UserID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, detail)
}

type updateTeamRequest struct {
	Name                   *string  `json:"name"`
	Description            *string  `json:"description"`
	Status                 *string  `json:"status"`
	MaxMembers             *int     `json:"max_members"`
	MaxAPIKeys             *int     `json:"max_api_keys"`
	DailyLimitUSD          *float64 `json:"daily_limit_usd"`
	ClearDailyLimit        bool     `json:"clear_daily_limit"`
	MonthlyLimitUSD        *float64 `json:"monthly_limit_usd"`
	ClearMonthlyLimit      bool     `json:"clear_monthly_limit"`
	AllowMemberKeyCreation *bool    `json:"allow_member_key_creation"`
}

// Update handles PATCH /api/v1/teams/:id
func (h *TeamHandler) Update(c *gin.Context) {
	if !h.ensureService(c) {
		return
	}
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	teamID, ok := parsePositiveIDParam(c, "id", "team ID")
	if !ok {
		return
	}
	var req updateTeamRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	updated, err := h.teamService.UpdateTeam(c.Request.Context(), teamID, subject.UserID, service.UpdateTeamInput{
		Name:                   req.Name,
		Description:            req.Description,
		Status:                 req.Status,
		MaxMembers:             req.MaxMembers,
		MaxAPIKeys:             req.MaxAPIKeys,
		DailyLimitUSD:          req.DailyLimitUSD,
		ClearDailyLimit:        req.ClearDailyLimit,
		MonthlyLimitUSD:        req.MonthlyLimitUSD,
		ClearMonthlyLimit:      req.ClearMonthlyLimit,
		AllowMemberKeyCreation: req.AllowMemberKeyCreation,
	})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, updated)
}

type teamVerifyRequest struct {
	Password     string                         `json:"password"`
	Verification *service.TeamVerificationInput `json:"verification"`
}

// Dissolve handles DELETE /api/v1/teams/:id
func (h *TeamHandler) Dissolve(c *gin.Context) {
	if !h.ensureService(c) {
		return
	}
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	teamID, ok := parsePositiveIDParam(c, "id", "team ID")
	if !ok {
		return
	}
	var req teamVerifyRequest
	_ = c.ShouldBindJSON(&req)
	res, err := h.teamService.DissolveTeam(c.Request.Context(), teamID, subject.UserID, req.Password, req.Verification)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, res)
}

type teamWalletDepositRequest struct {
	Amount float64 `json:"amount" binding:"required"`
	RefID  string  `json:"ref_id"`
	Note   string  `json:"note"`
}

// Deposit handles POST /api/v1/teams/:id/wallet/deposit
func (h *TeamHandler) Deposit(c *gin.Context) {
	if !h.ensureService(c) {
		return
	}
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	teamID, ok := parsePositiveIDParam(c, "id", "team ID")
	if !ok {
		return
	}
	var req teamWalletDepositRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	entry, err := h.teamService.Deposit(c.Request.Context(), teamID, subject.UserID, req.Amount, req.RefID, req.Note)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, entry)
}

type teamWalletWithdrawRequest struct {
	Amount       float64                        `json:"amount" binding:"required"`
	RefID        string                         `json:"ref_id"`
	Note         string                         `json:"note"`
	Password     string                         `json:"password"`
	Verification *service.TeamVerificationInput `json:"verification"`
}

// Withdraw handles POST /api/v1/teams/:id/wallet/withdraw
func (h *TeamHandler) Withdraw(c *gin.Context) {
	if !h.ensureService(c) {
		return
	}
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	teamID, ok := parsePositiveIDParam(c, "id", "team ID")
	if !ok {
		return
	}
	var req teamWalletWithdrawRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	entry, err := h.teamService.Withdraw(c.Request.Context(), teamID, subject.UserID, req.Amount, req.RefID, req.Note, req.Password, req.Verification)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, entry)
}

// ListLedger handles GET /api/v1/teams/:id/wallet/ledger
func (h *TeamHandler) ListLedger(c *gin.Context) {
	if !h.ensureService(c) {
		return
	}
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	teamID, ok := parsePositiveIDParam(c, "id", "team ID")
	if !ok {
		return
	}
	page, pageSize := response.ParsePagination(c)
	items, total, err := h.teamService.ListLedger(c.Request.Context(), teamID, subject.UserID, page, pageSize)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Paginated(c, items, total, page, pageSize)
}

// ListMembers handles GET /api/v1/teams/:id/members
func (h *TeamHandler) ListMembers(c *gin.Context) {
	if !h.ensureService(c) {
		return
	}
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	teamID, ok := parsePositiveIDParam(c, "id", "team ID")
	if !ok {
		return
	}
	items, err := h.teamService.ListMembers(c.Request.Context(), teamID, subject.UserID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, items)
}

type updateTeamMemberRequest struct {
	Role       *string  `json:"role"`
	Status     *string  `json:"status"`
	QuotaLimit *float64 `json:"quota_limit"`
}

// UpdateMember handles PATCH /api/v1/teams/:id/members/:userId
func (h *TeamHandler) UpdateMember(c *gin.Context) {
	if !h.ensureService(c) {
		return
	}
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	teamID, ok := parsePositiveIDParam(c, "id", "team ID")
	if !ok {
		return
	}
	targetUserID, ok := parsePositiveIDParam(c, "userId", "user ID")
	if !ok {
		return
	}
	var req updateTeamMemberRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	updated, err := h.teamService.UpdateMember(c.Request.Context(), teamID, subject.UserID, targetUserID, service.UpdateTeamMemberInput{
		Role:       req.Role,
		Status:     req.Status,
		QuotaLimit: req.QuotaLimit,
	})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, updated)
}

// ResetMemberQuota handles POST /api/v1/teams/:id/members/:userId/reset-quota
func (h *TeamHandler) ResetMemberQuota(c *gin.Context) {
	if !h.ensureService(c) {
		return
	}
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	teamID, ok := parsePositiveIDParam(c, "id", "team ID")
	if !ok {
		return
	}
	targetUserID, ok := parsePositiveIDParam(c, "userId", "user ID")
	if !ok {
		return
	}
	updated, err := h.teamService.ResetMemberQuota(c.Request.Context(), teamID, subject.UserID, targetUserID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, updated)
}

// RemoveMember handles DELETE /api/v1/teams/:id/members/:userId
func (h *TeamHandler) RemoveMember(c *gin.Context) {
	if !h.ensureService(c) {
		return
	}
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	teamID, ok := parsePositiveIDParam(c, "id", "team ID")
	if !ok {
		return
	}
	targetUserID, ok := parsePositiveIDParam(c, "userId", "user ID")
	if !ok {
		return
	}
	if err := h.teamService.RemoveMember(c.Request.Context(), teamID, subject.UserID, targetUserID); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"message": "Member removed"})
}

// Leave handles POST /api/v1/teams/:id/leave
func (h *TeamHandler) Leave(c *gin.Context) {
	if !h.ensureService(c) {
		return
	}
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	teamID, ok := parsePositiveIDParam(c, "id", "team ID")
	if !ok {
		return
	}
	if err := h.teamService.LeaveTeam(c.Request.Context(), teamID, subject.UserID); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"message": "Left team"})
}

type transferOwnershipRequest struct {
	TargetUserID int64                          `json:"target_user_id" binding:"required"`
	Password     string                         `json:"password"`
	Verification *service.TeamVerificationInput `json:"verification"`
}

// TransferOwnership handles POST /api/v1/teams/:id/transfer-ownership
func (h *TeamHandler) TransferOwnership(c *gin.Context) {
	if !h.ensureService(c) {
		return
	}
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	teamID, ok := parsePositiveIDParam(c, "id", "team ID")
	if !ok {
		return
	}
	var req transferOwnershipRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	if err := h.teamService.TransferOwnership(c.Request.Context(), teamID, subject.UserID, req.TargetUserID, req.Password, req.Verification); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"message": "Ownership transferred"})
}

// ListMyInvitations handles GET /api/v1/teams/invitations/mine
func (h *TeamHandler) ListMyInvitations(c *gin.Context) {
	if !h.ensureService(c) {
		return
	}
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	items, err := h.teamService.ListMyInvitations(c.Request.Context(), subject.UserID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, items)
}

// PreviewInvitation handles GET /api/v1/teams/invitations/preview?token=...
func (h *TeamHandler) PreviewInvitation(c *gin.Context) {
	if !h.ensureService(c) {
		return
	}
	var viewerUserID int64
	if subject, ok := middleware.GetAuthSubjectFromContext(c); ok {
		viewerUserID = subject.UserID
	}
	token := strings.TrimSpace(c.Query("token"))
	preview, err := h.teamService.GetInvitationPreview(c.Request.Context(), token, viewerUserID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, preview)
}

type acceptInviteByTokenRequest struct {
	Token string `json:"token" binding:"required"`
}

// AcceptInvitationByToken handles POST /api/v1/teams/invitations/accept
func (h *TeamHandler) AcceptInvitationByToken(c *gin.Context) {
	if !h.ensureService(c) {
		return
	}
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	var req acceptInviteByTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	res, err := h.teamService.AcceptInvitationByToken(c.Request.Context(), req.Token, subject.UserID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, res)
}

// AcceptInvitationByID handles POST /api/v1/teams/invitations/:inviteId/accept
func (h *TeamHandler) AcceptInvitationByID(c *gin.Context) {
	if !h.ensureService(c) {
		return
	}
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	inviteID, ok := parsePositiveIDParam(c, "inviteId", "invitation ID")
	if !ok {
		return
	}
	res, err := h.teamService.AcceptInvitationByID(c.Request.Context(), inviteID, subject.UserID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, res)
}

// DeclineInvitation handles POST /api/v1/teams/invitations/:inviteId/decline
func (h *TeamHandler) DeclineInvitation(c *gin.Context) {
	if !h.ensureService(c) {
		return
	}
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	inviteID, ok := parsePositiveIDParam(c, "inviteId", "invitation ID")
	if !ok {
		return
	}
	if err := h.teamService.DeclineInvitation(c.Request.Context(), inviteID, subject.UserID); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"message": "Invitation declined"})
}

// ListInvitations handles GET /api/v1/teams/:id/invitations
func (h *TeamHandler) ListInvitations(c *gin.Context) {
	if !h.ensureService(c) {
		return
	}
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	teamID, ok := parsePositiveIDParam(c, "id", "team ID")
	if !ok {
		return
	}
	page, pageSize := response.ParsePagination(c)
	items, total, err := h.teamService.ListTeamInvitations(c.Request.Context(), teamID, subject.UserID, page, pageSize)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Paginated(c, items, total, page, pageSize)
}

type createTeamInvitationRequest struct {
	InviteType     string   `json:"invite_type" binding:"required"`
	InviteeEmail   string   `json:"invitee_email"`
	Role           string   `json:"role"`
	QuotaLimit     *float64 `json:"quota_limit"`
	MaxUses        *int     `json:"max_uses"`
	ExpiresInHours *int     `json:"expires_in_hours"`
}

// CreateInvitation handles POST /api/v1/teams/:id/invitations
func (h *TeamHandler) CreateInvitation(c *gin.Context) {
	if !h.ensureService(c) {
		return
	}
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	teamID, ok := parsePositiveIDParam(c, "id", "team ID")
	if !ok {
		return
	}
	var req createTeamInvitationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	created, err := h.teamService.CreateInvitation(c.Request.Context(), teamID, subject.UserID, service.CreateTeamInvitationInput{
		InviteType:     req.InviteType,
		InviteeEmail:   req.InviteeEmail,
		Role:           req.Role,
		QuotaLimit:     req.QuotaLimit,
		MaxUses:        req.MaxUses,
		ExpiresInHours: req.ExpiresInHours,
	})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, created)
}

// RevokeInvitation handles DELETE /api/v1/teams/:id/invitations/:inviteId
func (h *TeamHandler) RevokeInvitation(c *gin.Context) {
	if !h.ensureService(c) {
		return
	}
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	teamID, ok := parsePositiveIDParam(c, "id", "team ID")
	if !ok {
		return
	}
	inviteID, ok := parsePositiveIDParam(c, "inviteId", "invitation ID")
	if !ok {
		return
	}
	if err := h.teamService.RevokeInvitation(c.Request.Context(), teamID, subject.UserID, inviteID); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"message": "Invitation revoked"})
}

// ListUsage handles GET /api/v1/teams/:id/usage
func (h *TeamHandler) ListUsage(c *gin.Context) {
	if !h.ensureService(c) {
		return
	}
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	teamID, ok := parsePositiveIDParam(c, "id", "team ID")
	if !ok {
		return
	}
	startDate, endDate, ok := parseTeamDateBounds(c)
	if !ok {
		return
	}
	page, pageSize := response.ParsePagination(c)
	var filterUserID *int64
	if rawUID := strings.TrimSpace(c.Query("user_id")); rawUID != "" {
		uid, err := strconv.ParseInt(rawUID, 10, 64)
		if err != nil || uid <= 0 {
			response.BadRequest(c, "Invalid user_id")
			return
		}
		filterUserID = &uid
	}
	items, total, err := h.teamService.ListTeamUsage(c.Request.Context(), teamID, subject.UserID, service.TeamUsageFilter{
		Page:      page,
		PageSize:  pageSize,
		StartDate: startDate,
		EndDate:   endDate,
		UserID:    filterUserID,
		Model:     strings.TrimSpace(c.Query("model")),
	})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Paginated(c, items, total, page, pageSize)
}

// GetUsageSummary handles GET /api/v1/teams/:id/usage/summary
func (h *TeamHandler) GetUsageSummary(c *gin.Context) {
	if !h.ensureService(c) {
		return
	}
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	teamID, ok := parsePositiveIDParam(c, "id", "team ID")
	if !ok {
		return
	}
	startDate, endDate, ok := parseTeamDateBounds(c)
	if !ok {
		return
	}
	summary, err := h.teamService.GetTeamUsageSummary(c.Request.Context(), teamID, subject.UserID, startDate, endDate)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, summary)
}

// GetMemberUsageBreakdown handles GET /api/v1/teams/:id/usage/members
func (h *TeamHandler) GetMemberUsageBreakdown(c *gin.Context) {
	if !h.ensureService(c) {
		return
	}
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	teamID, ok := parsePositiveIDParam(c, "id", "team ID")
	if !ok {
		return
	}
	startDate, endDate, ok := parseTeamDateBounds(c)
	if !ok {
		return
	}
	summary, err := h.teamService.GetTeamUsageSummary(c.Request.Context(), teamID, subject.UserID, startDate, endDate)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, summary.Members)
}

// ListAPIKeys handles GET /api/v1/teams/:id/api-keys
func (h *TeamHandler) ListAPIKeys(c *gin.Context) {
	if !h.ensureService(c) {
		return
	}
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	teamID, ok := parsePositiveIDParam(c, "id", "team ID")
	if !ok {
		return
	}
	page, pageSize := response.ParsePagination(c)
	var groupID *int64
	if rawGID := strings.TrimSpace(c.Query("group_id")); rawGID != "" {
		gid, err := strconv.ParseInt(rawGID, 10, 64)
		if err != nil || gid <= 0 {
			response.BadRequest(c, "Invalid group_id")
			return
		}
		groupID = &gid
	}
	items, total, err := h.teamService.ListTeamAPIKeys(c.Request.Context(), teamID, subject.UserID, service.TeamAPIKeyFilter{
		Page:     page,
		PageSize: pageSize,
		Search:   strings.TrimSpace(c.Query("search")),
		Status:   strings.TrimSpace(c.Query("status")),
		GroupID:  groupID,
	})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Paginated(c, items, total, page, pageSize)
}

type createTeamAPIKeyRequest struct {
	Name             string                         `json:"name" binding:"required"`
	GroupID          *int64                         `json:"group_id"`
	Quota            float64                        `json:"quota"`
	ConcurrencyLimit int                            `json:"concurrency_limit"`
	RateLimit5h      float64                        `json:"rate_limit_5h"`
	RateLimit1d      float64                        `json:"rate_limit_1d"`
	RateLimit7d      float64                        `json:"rate_limit_7d"`
	ExpiresInDays    *int                           `json:"expires_in_days"`
	IPWhitelist      []string                       `json:"ip_whitelist"`
	IPBlacklist      []string                       `json:"ip_blacklist"`
	Verification     *service.TeamVerificationInput `json:"verification"`
}

// CreateAPIKey handles POST /api/v1/teams/:id/api-keys
func (h *TeamHandler) CreateAPIKey(c *gin.Context) {
	if !h.ensureService(c) {
		return
	}
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	teamID, ok := parsePositiveIDParam(c, "id", "team ID")
	if !ok {
		return
	}
	var req createTeamAPIKeyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	created, err := h.teamService.CreateTeamAPIKey(c.Request.Context(), teamID, subject.UserID, service.CreateTeamAPIKeyInput{
		Name:             req.Name,
		GroupID:          req.GroupID,
		Quota:            req.Quota,
		ConcurrencyLimit: req.ConcurrencyLimit,
		RateLimit5h:      req.RateLimit5h,
		RateLimit1d:      req.RateLimit1d,
		RateLimit7d:      req.RateLimit7d,
		ExpiresInDays:    req.ExpiresInDays,
		IPWhitelist:      req.IPWhitelist,
		IPBlacklist:      req.IPBlacklist,
		Verification:     req.Verification,
	})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, created)
}

type updateTeamAPIKeyRequest struct {
	Name             *string                        `json:"name"`
	GroupID          *int64                         `json:"group_id"`
	Status           *string                        `json:"status"`
	Quota            *float64                       `json:"quota"`
	ConcurrencyLimit *int                           `json:"concurrency_limit"`
	RateLimit5h      *float64                       `json:"rate_limit_5h"`
	RateLimit1d      *float64                       `json:"rate_limit_1d"`
	RateLimit7d      *float64                       `json:"rate_limit_7d"`
	IPWhitelist      *[]string                      `json:"ip_whitelist"`
	IPBlacklist      *[]string                      `json:"ip_blacklist"`
	RegenerateKey    bool                           `json:"regenerate_key"`
	Verification     *service.TeamVerificationInput `json:"verification"`
}

// UpdateAPIKey handles PUT /api/v1/teams/:id/api-keys/:keyId
func (h *TeamHandler) UpdateAPIKey(c *gin.Context) {
	if !h.ensureService(c) {
		return
	}
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	teamID, ok := parsePositiveIDParam(c, "id", "team ID")
	if !ok {
		return
	}
	keyID, ok := parsePositiveIDParam(c, "keyId", "key ID")
	if !ok {
		return
	}
	var req updateTeamAPIKeyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	updated, err := h.teamService.UpdateTeamAPIKey(c.Request.Context(), teamID, subject.UserID, keyID, service.UpdateTeamAPIKeyInput{
		Name:             req.Name,
		GroupID:          req.GroupID,
		Status:           req.Status,
		Quota:            req.Quota,
		ConcurrencyLimit: req.ConcurrencyLimit,
		RateLimit5h:      req.RateLimit5h,
		RateLimit1d:      req.RateLimit1d,
		RateLimit7d:      req.RateLimit7d,
		IPWhitelist:      req.IPWhitelist,
		IPBlacklist:      req.IPBlacklist,
		RegenerateKey:    req.RegenerateKey,
		Verification:     req.Verification,
	})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, updated)
}

// DeleteAPIKey handles DELETE /api/v1/teams/:id/api-keys/:keyId
func (h *TeamHandler) DeleteAPIKey(c *gin.Context) {
	if !h.ensureService(c) {
		return
	}
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	teamID, ok := parsePositiveIDParam(c, "id", "team ID")
	if !ok {
		return
	}
	keyID, ok := parsePositiveIDParam(c, "keyId", "key ID")
	if !ok {
		return
	}
	if err := h.teamService.DeleteTeamAPIKey(c.Request.Context(), teamID, subject.UserID, keyID); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"message": "API key deleted"})
}
