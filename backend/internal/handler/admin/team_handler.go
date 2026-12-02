package admin

import (
	"net/http"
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

func parseAdminTeamDateBounds(c *gin.Context) (*time.Time, *time.Time, bool) {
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

// List handles GET /api/v1/admin/teams
func (h *TeamHandler) List(c *gin.Context) {
	if !h.ensureService(c) {
		return
	}
	page, pageSize := response.ParsePagination(c)
	includeDeleted := strings.EqualFold(strings.TrimSpace(c.Query("include_deleted")), "true") || strings.TrimSpace(c.Query("include_deleted")) == "1"
	items, total, err := h.teamService.AdminListTeams(c.Request.Context(), service.AdminTeamListFilter{
		Page:           page,
		PageSize:       pageSize,
		Search:         strings.TrimSpace(c.Query("search")),
		Status:         strings.TrimSpace(c.Query("status")),
		IncludeDeleted: includeDeleted,
	})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Paginated(c, items, total, page, pageSize)
}

// GetByID handles GET /api/v1/admin/teams/:id
func (h *TeamHandler) GetByID(c *gin.Context) {
	if !h.ensureService(c) {
		return
	}
	teamID, ok := parsePositiveIDParam(c, "id")
	if !ok {
		return
	}
	detail, err := h.teamService.AdminGetTeamDetail(c.Request.Context(), teamID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, detail)
}

type adminUpdateTeamRequest struct {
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

// Update handles PUT /api/v1/admin/teams/:id
func (h *TeamHandler) Update(c *gin.Context) {
	if !h.ensureService(c) {
		return
	}
	teamID, ok := parsePositiveIDParam(c, "id")
	if !ok {
		return
	}
	var req adminUpdateTeamRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	updated, err := h.teamService.AdminUpdateTeam(c.Request.Context(), teamID, service.UpdateTeamInput{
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

type adminSetTeamStatusRequest struct {
	Status string `json:"status" binding:"required"`
}

// SetStatus handles POST /api/v1/admin/teams/:id/status
func (h *TeamHandler) SetStatus(c *gin.Context) {
	if !h.ensureService(c) {
		return
	}
	teamID, ok := parsePositiveIDParam(c, "id")
	if !ok {
		return
	}
	var req adminSetTeamStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	updated, err := h.teamService.AdminSetTeamStatus(c.Request.Context(), teamID, req.Status)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, updated)
}

type adminAdjustTeamBalanceRequest struct {
	Amount float64 `json:"amount" binding:"required"`
	RefID  string  `json:"ref_id"`
	Note   string  `json:"note"`
}

// AdjustBalance handles POST /api/v1/admin/teams/:id/balance
func (h *TeamHandler) AdjustBalance(c *gin.Context) {
	if !h.ensureService(c) {
		return
	}
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	teamID, ok := parsePositiveIDParam(c, "id")
	if !ok {
		return
	}
	var req adminAdjustTeamBalanceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	entry, err := h.teamService.AdminAdjustBalance(c.Request.Context(), teamID, subject.UserID, req.Amount, req.RefID, req.Note)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, entry)
}

// ListMembers handles GET /api/v1/admin/teams/:id/members
func (h *TeamHandler) ListMembers(c *gin.Context) {
	if !h.ensureService(c) {
		return
	}
	teamID, ok := parsePositiveIDParam(c, "id")
	if !ok {
		return
	}
	items, err := h.teamService.AdminListMembers(c.Request.Context(), teamID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, items)
}

// RemoveMember handles DELETE /api/v1/admin/teams/:id/members/:userId
func (h *TeamHandler) RemoveMember(c *gin.Context) {
	if !h.ensureService(c) {
		return
	}
	teamID, ok := parsePositiveIDParam(c, "id")
	if !ok {
		return
	}
	targetUserID, ok := parsePositiveIDParam(c, "userId")
	if !ok {
		return
	}
	if err := h.teamService.AdminRemoveMember(c.Request.Context(), teamID, targetUserID); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"message": "Member removed"})
}

// ListUsage handles GET /api/v1/admin/teams/:id/usage
func (h *TeamHandler) ListUsage(c *gin.Context) {
	if !h.ensureService(c) {
		return
	}
	teamID, ok := parsePositiveIDParam(c, "id")
	if !ok {
		return
	}
	startDate, endDate, ok := parseAdminTeamDateBounds(c)
	if !ok {
		return
	}
	page, pageSize := response.ParsePagination(c)
	items, total, err := h.teamService.AdminListUsage(c.Request.Context(), teamID, service.TeamUsageFilter{
		Page:      page,
		PageSize:  pageSize,
		StartDate: startDate,
		EndDate:   endDate,
	})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Paginated(c, items, total, page, pageSize)
}

// GetUsageSummary handles GET /api/v1/admin/teams/:id/usage/summary
func (h *TeamHandler) GetUsageSummary(c *gin.Context) {
	if !h.ensureService(c) {
		return
	}
	teamID, ok := parsePositiveIDParam(c, "id")
	if !ok {
		return
	}
	startDate, endDate, ok := parseAdminTeamDateBounds(c)
	if !ok {
		return
	}
	summary, err := h.teamService.AdminGetUsageSummary(c.Request.Context(), teamID, startDate, endDate)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, summary)
}

// ListLedger handles GET /api/v1/admin/teams/:id/ledger
func (h *TeamHandler) ListLedger(c *gin.Context) {
	if !h.ensureService(c) {
		return
	}
	teamID, ok := parsePositiveIDParam(c, "id")
	if !ok {
		return
	}
	page, pageSize := response.ParsePagination(c)
	items, total, err := h.teamService.AdminListLedger(c.Request.Context(), teamID, page, pageSize)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Paginated(c, items, total, page, pageSize)
}

// Dissolve handles DELETE /api/v1/admin/teams/:id
func (h *TeamHandler) Dissolve(c *gin.Context) {
	if !h.ensureService(c) {
		return
	}
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	teamID, ok := parsePositiveIDParam(c, "id")
	if !ok {
		return
	}
	res, err := h.teamService.AdminDissolveTeam(c.Request.Context(), teamID, subject.UserID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, res)
}
