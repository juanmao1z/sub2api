package admin

import (
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

const maxAdminTicketUploadRequestBytes = 6 << 20

type TicketHandler struct {
	ticketService *service.TicketService
}

func NewTicketHandler(ticketService *service.TicketService) *TicketHandler {
	return &TicketHandler{ticketService: ticketService}
}

type ticketAdminProactiveCreateRequest struct {
	UserID        int64   `json:"user_id"`
	Subject       string  `json:"subject"`
	Content       string  `json:"content"`
	AttachmentIDs []int64 `json:"attachment_ids"`
}

type ticketAdminReplyRequest struct {
	Content       string  `json:"content"`
	Status        string  `json:"status"`
	ClientID      string  `json:"client_id"`
	AttachmentIDs []int64 `json:"attachment_ids"`
}

type ticketAdminUpdateRequest struct {
	Status     *string `json:"status"`
	Category   *string `json:"category"`
	Priority   *string `json:"priority"`
	AssignedTo *int64  `json:"assigned_to"`
	ClearOwner bool    `json:"clear_owner"`
}

func (h *TicketHandler) List(c *gin.Context) {
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "Admin not authenticated")
		return
	}
	page, pageSize := response.ParsePagination(c)
	result, err := h.ticketService.List(c.Request.Context(), subject.UserID, true, service.TicketListFilter{
		Page: page, PageSize: pageSize,
		Search: c.Query("search"), Status: c.Query("status"), Category: c.Query("category"), Priority: c.Query("priority"), AssignedTo: c.Query("assigned_to"),
	})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, result)
}

func (h *TicketHandler) Stats(c *gin.Context) {
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "Admin not authenticated")
		return
	}
	result, err := h.ticketService.Stats(c.Request.Context(), subject.UserID, true)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, result)
}

func (h *TicketHandler) ProactiveCreate(c *gin.Context) {
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "Admin not authenticated")
		return
	}
	var req ticketAdminProactiveCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid proactive ticket payload")
		return
	}
	result, err := h.ticketService.ProactiveCreate(c.Request.Context(), subject.UserID, service.TicketProactiveCreateInput{
		UserID:        req.UserID,
		Subject:       req.Subject,
		Content:       req.Content,
		AttachmentIDs: req.AttachmentIDs,
	})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Created(c, result)
}

func (h *TicketHandler) GetByID(c *gin.Context) {
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "Admin not authenticated")
		return
	}
	id, beforeID, ok := parseAdminTicketIDs(c)
	if !ok {
		return
	}
	result, err := h.ticketService.Detail(c.Request.Context(), id, subject.UserID, true, beforeID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, result)
}

func (h *TicketHandler) Reply(c *gin.Context) {
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "Admin not authenticated")
		return
	}
	id, _, ok := parseAdminTicketIDs(c)
	if !ok {
		return
	}
	var req ticketAdminReplyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid reply payload")
		return
	}
	result, err := h.ticketService.Reply(c.Request.Context(), id, subject.UserID, true, req.Content, req.ClientID, req.AttachmentIDs)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	if status := strings.TrimSpace(req.Status); status != "" && status != result.Ticket.Status {
		result, err = h.ticketService.Update(c.Request.Context(), id, subject.UserID, true, service.TicketUpdateInput{Status: &status})
		if err != nil {
			response.ErrorFrom(c, err)
			return
		}
	}
	response.Success(c, result)
}

func (h *TicketHandler) Update(c *gin.Context) {
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "Admin not authenticated")
		return
	}
	id, _, ok := parseAdminTicketIDs(c)
	if !ok {
		return
	}
	var req ticketAdminUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid ticket update payload")
		return
	}
	result, err := h.ticketService.Update(c.Request.Context(), id, subject.UserID, true, service.TicketUpdateInput{
		Status: req.Status, Category: req.Category, Priority: req.Priority, AssignedTo: req.AssignedTo, ClearOwner: req.ClearOwner,
	})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, result)
}

func (h *TicketHandler) MarkRead(c *gin.Context) {
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "Admin not authenticated")
		return
	}
	id, _, ok := parseAdminTicketIDs(c)
	if !ok {
		return
	}
	var req struct {
		LastMessageID int64 `json:"last_message_id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid read cursor payload")
		return
	}
	if err := h.ticketService.MarkRead(c.Request.Context(), id, subject.UserID, true, req.LastMessageID); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"ticket_id": id, "last_message_id": req.LastMessageID})
}

func (h *TicketHandler) UploadAttachment(c *gin.Context) {
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "Admin not authenticated")
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxAdminTicketUploadRequestBytes)
	fileHeader, err := c.FormFile("file")
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			response.ErrorWithDetails(c, http.StatusRequestEntityTooLarge, "image exceeds size limit", "IMAGE_TOO_LARGE", nil)
			return
		}
		response.BadRequest(c, "Invalid attachment upload")
		return
	}
	f, err := fileHeader.Open()
	if err != nil {
		response.BadRequest(c, "Failed to open uploaded file")
		return
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, service.MaxTicketAttachmentBytes+1))
	if err != nil {
		response.BadRequest(c, "Failed to read uploaded file")
		return
	}
	att, err := h.ticketService.UploadAttachment(c.Request.Context(), subject.UserID, true, fileHeader.Filename, data)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Created(c, att)
}

func (h *TicketHandler) DeletePendingAttachment(c *gin.Context) {
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "Admin not authenticated")
		return
	}
	attachmentID, ok := parsePositiveAdminTicketParam(c, "attachmentId", "Invalid attachment id")
	if !ok {
		return
	}
	if err := h.ticketService.DeletePendingAttachment(c.Request.Context(), attachmentID, subject.UserID); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"deleted": true})
}

func (h *TicketHandler) GetAttachment(c *gin.Context) {
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "Admin not authenticated")
		return
	}
	ticketID, ok := parsePositiveAdminTicketParam(c, "id", "Invalid ticket id")
	if !ok {
		return
	}
	attachmentID, ok := parsePositiveAdminTicketParam(c, "attachmentId", "Invalid attachment id")
	if !ok {
		return
	}
	blob, err := h.ticketService.GetAttachment(c.Request.Context(), ticketID, attachmentID, subject.UserID, true)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Cache-Control", "private, max-age=3600")
	c.Data(http.StatusOK, blob.MimeType, blob.Content)
}

func parsePositiveAdminTicketParam(c *gin.Context, name, msg string) (int64, bool) {
	id, err := strconv.ParseInt(strings.TrimSpace(c.Param(name)), 10, 64)
	if err != nil || id <= 0 {
		response.BadRequest(c, msg)
		return 0, false
	}
	return id, true
}

func parseAdminTicketIDs(c *gin.Context) (int64, int64, bool) {
	id, ok := parsePositiveAdminTicketParam(c, "id", "Invalid ticket id")
	if !ok {
		return 0, 0, false
	}
	beforeID := int64(0)
	if raw := strings.TrimSpace(c.Query("before_id")); raw != "" {
		var err error
		beforeID, err = strconv.ParseInt(raw, 10, 64)
		if err != nil || beforeID < 0 {
			response.BadRequest(c, "Invalid before_id")
			return 0, 0, false
		}
	}
	return id, beforeID, true
}
