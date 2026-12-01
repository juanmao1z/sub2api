package service

import (
	"bytes"
	"context"
	"encoding/binary"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"path"
	"strings"
	"time"
	"unicode/utf8"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

const (
	TicketCategoryBilling = "billing"
	TicketCategoryAPI     = "api"
	TicketCategoryAccount = "account"
	TicketCategoryOther   = "other"

	TicketPriorityLow    = "low"
	TicketPriorityNormal = "normal"
	TicketPriorityHigh   = "high"
	TicketPriorityUrgent = "urgent"

	TicketStatusOpen        = "open"
	TicketStatusInProgress  = "in_progress"
	TicketStatusWaitingUser = "waiting_user"
	TicketStatusResolved    = "resolved"
	TicketStatusClosed      = "closed"

	MaxTicketAttachmentBytes = 5 * 1024 * 1024
	MaxTicketAttachments     = 4
)

type Ticket struct {
	ID                 int64      `json:"id"`
	UserID             int64      `json:"user_id"`
	Subject            string     `json:"subject"`
	Description        string     `json:"description"`
	Contact            string     `json:"contact"`
	Category           string     `json:"category"`
	Priority           string     `json:"priority"`
	Status             string     `json:"status"`
	OrderID            *int64     `json:"order_id,omitempty"`
	AssignedTo         *int64     `json:"assigned_to,omitempty"`
	FirstResponseDueAt *time.Time `json:"first_response_due_at,omitempty"`
	ResolutionDueAt    *time.Time `json:"resolution_due_at,omitempty"`
	LastMessageID      int64      `json:"last_message_id"`
	LastMessagePreview string     `json:"last_message_preview"`
	LastMessageAt      time.Time  `json:"last_message_at"`
	UnreadCount        int64      `json:"unread_count"`
	UserName           string     `json:"user_name,omitempty"`
	UserEmail          string     `json:"user_email,omitempty"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
}

type TicketAttachment struct {
	ID        int64     `json:"id"`
	FileName  string    `json:"file_name"`
	MimeType  string    `json:"mime_type"`
	SizeBytes int64     `json:"size_bytes"`
	Width     int       `json:"width"`
	Height    int       `json:"height"`
	CreatedAt time.Time `json:"created_at"`
}

type TicketAttachmentBlob struct {
	TicketAttachment
	Content []byte
}

type TicketMessage struct {
	ID          int64              `json:"id"`
	TicketID    int64              `json:"ticket_id"`
	Kind        string             `json:"kind"`
	AuthorRole  string             `json:"author_role"`
	AuthorName  string             `json:"author_name,omitempty"`
	Content     string             `json:"content"`
	Attachments []TicketAttachment `json:"attachments,omitempty"`
	EventType   string             `json:"event_type,omitempty"`
	EventData   map[string]any     `json:"event_data,omitempty"`
	CreatedAt   time.Time          `json:"created_at"`
}

type TicketRequester struct {
	ID                     int64     `json:"id"`
	Username               string    `json:"username"`
	Email                  string    `json:"email"`
	Balance                float64   `json:"balance"`
	Status                 string    `json:"status"`
	CreatedAt              time.Time `json:"created_at"`
	UsageStatsAvailable    bool      `json:"usage_stats_available"`
	TodayTokens            int64     `json:"today_tokens"`
	TodayCost              float64   `json:"today_cost"`
	RechargeStatsAvailable bool      `json:"recharge_stats_available"`
	Recharged14d           float64   `json:"recharged_14d"`
}

type TicketDetail struct {
	Ticket    Ticket           `json:"ticket"`
	Messages  []TicketMessage  `json:"messages"`
	HasMore   bool             `json:"has_more"`
	Requester *TicketRequester `json:"requester,omitempty"`
}

type TicketPage struct {
	Items    []Ticket `json:"items"`
	Total    int64    `json:"total"`
	Page     int      `json:"page"`
	PageSize int      `json:"page_size"`
	Pages    int      `json:"pages"`
}

type TicketStats struct {
	Total               int64      `json:"total"`
	Open                int64      `json:"open"`
	InProgress          int64      `json:"in_progress"`
	WaitingUser         int64      `json:"waiting_user"`
	Resolved            int64      `json:"resolved"`
	Closed              int64      `json:"closed"`
	Unread              int64      `json:"unread"`
	CanCreate           bool       `json:"can_create"`
	BalanceInsufficient bool       `json:"balance_insufficient"`
	DailyUsed           int64      `json:"daily_used"`
	DailyLimit          int64      `json:"daily_limit"`
	NextCreateAt        *time.Time `json:"next_create_at,omitempty"`
}

type TicketListFilter struct {
	Page       int
	PageSize   int
	Search     string
	Status     string
	Category   string
	Priority   string
	AssignedTo string
}

type TicketCreateInput struct {
	Subject       string
	Content       string
	Contact       string
	Category      string
	Priority      string
	OrderID       *int64
	ClientID      string
	AttachmentIDs []int64
}

type TicketProactiveCreateInput struct {
	UserID        int64
	Subject       string
	Content       string
	AttachmentIDs []int64
}

type TicketUpdateInput struct {
	Status     *string
	Category   *string
	Priority   *string
	AssignedTo *int64
	ClearOwner bool
}

type TicketRepository interface {
	CreateTicket(context.Context, int64, TicketCreateInput) (Ticket, error)
	CreateProactiveTicket(context.Context, int64, TicketProactiveCreateInput) (TicketDetail, error)
	ListTickets(context.Context, int64, bool, TicketListFilter) (TicketPage, error)
	Stats(context.Context, int64, bool) (TicketStats, error)
	GetTicket(context.Context, int64, int64, bool, int64) (TicketDetail, error)
	AddMessage(context.Context, int64, int64, string, string, string, []int64) (TicketDetail, error)
	UpdateTicket(context.Context, int64, int64, bool, TicketUpdateInput) (TicketDetail, error)
	MarkRead(context.Context, int64, int64, int64) error
	CreateAttachment(context.Context, int64, string, string, string, int64, int, int, []byte) (TicketAttachment, error)
	DeletePendingAttachment(context.Context, int64, int64) error
	GetAttachment(context.Context, int64, int64) (TicketAttachmentBlob, error)
}

type TicketService struct {
	repo TicketRepository
}

func NewTicketService(repo TicketRepository) *TicketService {
	return &TicketService{repo: repo}
}

func (s *TicketService) Create(ctx context.Context, userID int64, in TicketCreateInput) (TicketDetail, error) {
	in.Subject = strings.TrimSpace(in.Subject)
	in.Content = strings.TrimSpace(in.Content)
	in.Contact = strings.TrimSpace(in.Contact)
	in.ClientID = strings.TrimSpace(in.ClientID)
	in.Category = normalizeTicketCategory(in.Category)
	in.Priority = normalizeTicketPriority(in.Priority)
	attachmentIDs, err := normalizeAttachmentIDs(in.AttachmentIDs)
	if err != nil {
		return TicketDetail{}, err
	}
	in.AttachmentIDs = attachmentIDs
	if in.Subject == "" || len([]rune(in.Subject)) > 160 ||
		(in.Content == "" && len(in.AttachmentIDs) == 0) || len([]rune(in.Content)) > 10000 ||
		len([]rune(in.Contact)) > 200 || len([]rune(in.ClientID)) > 100 {
		return TicketDetail{}, infraerrors.BadRequest("INVALID_REQUEST", "ticket fields exceed the allowed limits")
	}
	if in.Category == "" {
		return TicketDetail{}, infraerrors.BadRequest("INVALID_CATEGORY", "unsupported ticket category")
	}
	if in.Priority == "" {
		return TicketDetail{}, infraerrors.BadRequest("INVALID_PRIORITY", "unsupported ticket priority")
	}
	if in.OrderID != nil && *in.OrderID <= 0 {
		return TicketDetail{}, infraerrors.BadRequest("INVALID_ORDER", "order_id must be positive")
	}
	ticket, err := s.repo.CreateTicket(ctx, userID, in)
	if err != nil {
		return TicketDetail{}, err
	}
	return s.repo.GetTicket(ctx, ticket.ID, userID, false, 0)
}

func (s *TicketService) ProactiveCreate(ctx context.Context, adminID int64, in TicketProactiveCreateInput) (TicketDetail, error) {
	if in.UserID <= 0 {
		return TicketDetail{}, infraerrors.BadRequest("INVALID_USER", "user_id must be positive")
	}
	in.Subject = strings.TrimSpace(in.Subject)
	in.Content = strings.TrimSpace(in.Content)
	attachmentIDs, err := normalizeAttachmentIDs(in.AttachmentIDs)
	if err != nil {
		return TicketDetail{}, err
	}
	in.AttachmentIDs = attachmentIDs
	if len([]rune(in.Content)) > 10000 {
		return TicketDetail{}, infraerrors.BadRequest("INVALID_MESSAGE", "message must contain at most 10000 characters")
	}
	if in.Content == "" && len(in.AttachmentIDs) == 0 {
		return TicketDetail{}, infraerrors.BadRequest("INVALID_MESSAGE", "message content or attachment is required")
	}
	if in.Subject == "" {
		in.Subject = deriveProactiveSubject(in.Content)
	}
	if len([]rune(in.Subject)) > 160 {
		return TicketDetail{}, infraerrors.BadRequest("INVALID_REQUEST", "subject exceeds 160 characters")
	}
	return s.repo.CreateProactiveTicket(ctx, adminID, in)
}

func (s *TicketService) List(ctx context.Context, userID int64, admin bool, filter TicketListFilter) (TicketPage, error) {
	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.PageSize < 1 || filter.PageSize > 100 {
		filter.PageSize = 20
	}
	if strings.TrimSpace(filter.Category) != "" {
		filter.Category = normalizeTicketCategory(filter.Category)
	}
	if strings.TrimSpace(filter.Priority) != "" {
		filter.Priority = normalizeTicketPriority(filter.Priority)
	}
	return s.repo.ListTickets(ctx, userID, admin, filter)
}

func (s *TicketService) Stats(ctx context.Context, userID int64, admin bool) (TicketStats, error) {
	return s.repo.Stats(ctx, userID, admin)
}

func (s *TicketService) Detail(ctx context.Context, id, userID int64, admin bool, beforeID int64) (TicketDetail, error) {
	if id <= 0 {
		return TicketDetail{}, infraerrors.BadRequest("INVALID_ID", "invalid ticket id")
	}
	return s.repo.GetTicket(ctx, id, userID, admin, beforeID)
}

func (s *TicketService) Reply(ctx context.Context, id, userID int64, admin bool, content, clientID string, attachmentIDs []int64) (TicketDetail, error) {
	content = strings.TrimSpace(content)
	clientID = strings.TrimSpace(clientID)
	normalizedAttachments, err := normalizeAttachmentIDs(attachmentIDs)
	if err != nil {
		return TicketDetail{}, err
	}
	if len(normalizedAttachments) == 0 {
		if content == "" || len([]rune(content)) > 10000 {
			return TicketDetail{}, infraerrors.BadRequest("INVALID_MESSAGE", "reply must contain 1-10000 characters")
		}
	} else if len([]rune(content)) > 10000 {
		return TicketDetail{}, infraerrors.BadRequest("INVALID_MESSAGE", "reply must contain at most 10000 characters")
	}
	if len([]rune(clientID)) > 100 {
		return TicketDetail{}, infraerrors.BadRequest("INVALID_CLIENT_ID", "client_id must contain at most 100 characters")
	}
	role := "user"
	if admin {
		role = "admin"
	}
	if err := s.ensureVisible(ctx, id, userID, admin); err != nil {
		return TicketDetail{}, err
	}
	return s.repo.AddMessage(ctx, id, userID, role, content, clientID, normalizedAttachments)
}

func (s *TicketService) Update(ctx context.Context, id, userID int64, admin bool, in TicketUpdateInput) (TicketDetail, error) {
	if in.Status != nil {
		status := strings.ToLower(strings.TrimSpace(*in.Status))
		if !validTicketStatus(status) {
			return TicketDetail{}, infraerrors.BadRequest("INVALID_STATUS", "unsupported ticket status")
		}
		in.Status = &status
	}
	if in.Category != nil {
		category := normalizeTicketCategory(*in.Category)
		if category == "" {
			return TicketDetail{}, infraerrors.BadRequest("INVALID_CATEGORY", "unsupported ticket category")
		}
		in.Category = &category
	}
	if in.Priority != nil {
		priority := normalizeTicketPriority(*in.Priority)
		if priority == "" {
			return TicketDetail{}, infraerrors.BadRequest("INVALID_PRIORITY", "unsupported ticket priority")
		}
		in.Priority = &priority
	}
	if !admin {
		if in.Category != nil || in.Priority != nil || in.AssignedTo != nil || in.ClearOwner {
			return TicketDetail{}, infraerrors.Forbidden("TICKET_FIELDS_FORBIDDEN", "users may only change ticket status")
		}
		if in.Status != nil && *in.Status != TicketStatusOpen && *in.Status != TicketStatusClosed {
			return TicketDetail{}, infraerrors.Forbidden("TICKET_STATUS_FORBIDDEN", "users may reopen or close their own ticket")
		}
	}
	if err := s.ensureVisible(ctx, id, userID, admin); err != nil {
		return TicketDetail{}, err
	}
	return s.repo.UpdateTicket(ctx, id, userID, admin, in)
}

func (s *TicketService) MarkRead(ctx context.Context, id, userID int64, admin bool, lastMessageID int64) error {
	if lastMessageID < 0 {
		return infraerrors.BadRequest("INVALID_MESSAGE_ID", "last_message_id must not be negative")
	}
	if err := s.ensureVisible(ctx, id, userID, admin); err != nil {
		return err
	}
	return s.repo.MarkRead(ctx, id, userID, lastMessageID)
}

func (s *TicketService) UploadAttachment(ctx context.Context, uploaderID int64, admin bool, fileName string, data []byte) (TicketAttachment, error) {
	if uploaderID <= 0 {
		return TicketAttachment{}, infraerrors.Unauthorized("UNAUTHORIZED", "uploader not authenticated")
	}
	if len(data) == 0 {
		return TicketAttachment{}, infraerrors.BadRequest("INVALID_IMAGE", "image file is empty")
	}
	if len(data) > MaxTicketAttachmentBytes {
		return TicketAttachment{}, infraerrors.BadRequest("IMAGE_TOO_LARGE", "image exceeds 5 MiB limit")
	}
	mimeType, width, height, err := inspectTicketImage(data)
	if err != nil {
		return TicketAttachment{}, err
	}
	role := "user"
	if admin {
		role = "admin"
	}
	safeName := sanitizeAttachmentFilename(fileName, mimeType)
	return s.repo.CreateAttachment(ctx, uploaderID, role, safeName, mimeType, int64(len(data)), width, height, data)
}

func (s *TicketService) DeletePendingAttachment(ctx context.Context, attachmentID, uploaderID int64) error {
	if attachmentID <= 0 {
		return infraerrors.BadRequest("INVALID_ATTACHMENT", "invalid attachment id")
	}
	if uploaderID <= 0 {
		return infraerrors.Unauthorized("UNAUTHORIZED", "uploader not authenticated")
	}
	return s.repo.DeletePendingAttachment(ctx, attachmentID, uploaderID)
}

func (s *TicketService) GetAttachment(ctx context.Context, ticketID, attachmentID, viewerID int64, admin bool) (TicketAttachmentBlob, error) {
	if ticketID <= 0 {
		return TicketAttachmentBlob{}, infraerrors.BadRequest("INVALID_ID", "invalid ticket id")
	}
	if attachmentID <= 0 {
		return TicketAttachmentBlob{}, infraerrors.BadRequest("INVALID_ATTACHMENT", "invalid attachment id")
	}
	if err := s.ensureVisible(ctx, ticketID, viewerID, admin); err != nil {
		return TicketAttachmentBlob{}, err
	}
	return s.repo.GetAttachment(ctx, ticketID, attachmentID)
}

func (s *TicketService) ensureVisible(ctx context.Context, id, userID int64, admin bool) error {
	_, err := s.repo.GetTicket(ctx, id, userID, admin, -1)
	return err
}

func normalizeAttachmentIDs(ids []int64) ([]int64, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	seen := make(map[int64]struct{}, len(ids))
	result := make([]int64, 0, len(ids))
	for _, id := range ids {
		if id <= 0 {
			return nil, infraerrors.BadRequest("INVALID_ATTACHMENT", "attachment_id must be positive")
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		result = append(result, id)
		if len(result) > MaxTicketAttachments {
			return nil, infraerrors.BadRequest("TOO_MANY_ATTACHMENTS", "at most 4 attachments are allowed per message")
		}
	}
	return result, nil
}

func deriveProactiveSubject(content string) string {
	trimmed := strings.TrimSpace(strings.ReplaceAll(strings.ReplaceAll(content, "\r\n", " "), "\n", " "))
	if trimmed == "" {
		return "客服消息"
	}
	runes := []rune(trimmed)
	if len(runes) > 40 {
		return strings.TrimSpace(string(runes[:40]))
	}
	return trimmed
}

func sanitizeAttachmentFilename(fileName, mimeType string) string {
	normalized := strings.ReplaceAll(strings.TrimSpace(fileName), "\\", "/")
	base := path.Base(normalized)
	if base == "" || base == "." || base == "/" || base == ".." {
		base = "image" + mimeExtension(mimeType)
	}
	runes := []rune(base)
	if len(runes) > 255 {
		ext := path.Ext(base)
		extRunes := []rune(ext)
		if len(extRunes) < 255 {
			stemRunes := runes[:255-len(extRunes)]
			base = string(stemRunes) + ext
		} else {
			base = string(runes[:255])
		}
	}
	// Ensure valid UTF-8 and <= 255 bytes for VARCHAR(255).
	for len(base) > 255 {
		_, size := utf8.DecodeLastRuneInString(base)
		if size <= 0 {
			break
		}
		base = base[:len(base)-size]
	}
	if base == "" {
		return "image" + mimeExtension(mimeType)
	}
	return base
}

func mimeExtension(mimeType string) string {
	switch mimeType {
	case "image/png":
		return ".png"
	case "image/jpeg":
		return ".jpg"
	case "image/gif":
		return ".gif"
	case "image/webp":
		return ".webp"
	default:
		return ".bin"
	}
}

func inspectTicketImage(data []byte) (string, int, int, error) {
	if isWebP(data) {
		w, h, ok := parseWebPDimensions(data)
		if !ok || w <= 0 || h <= 0 {
			return "", 0, 0, infraerrors.BadRequest("INVALID_IMAGE", "invalid WebP image")
		}
		return "image/webp", w, h, nil
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width <= 0 || cfg.Height <= 0 {
		return "", 0, 0, infraerrors.BadRequest("INVALID_IMAGE", "only PNG, JPEG, GIF, and WebP images are supported")
	}
	switch format {
	case "png":
		return "image/png", cfg.Width, cfg.Height, nil
	case "jpeg":
		return "image/jpeg", cfg.Width, cfg.Height, nil
	case "gif":
		return "image/gif", cfg.Width, cfg.Height, nil
	default:
		return "", 0, 0, infraerrors.BadRequest("INVALID_IMAGE", "only PNG, JPEG, GIF, and WebP images are supported")
	}
}

func isWebP(data []byte) bool {
	return len(data) >= 12 && string(data[0:4]) == "RIFF" && string(data[8:12]) == "WEBP"
}

func parseWebPDimensions(data []byte) (int, int, bool) {
	if !isWebP(data) {
		return 0, 0, false
	}
	off := 12
	for off+8 <= len(data) {
		chunkID := string(data[off : off+4])
		chunkSize := int(binary.LittleEndian.Uint32(data[off+4 : off+8]))
		payloadStart := off + 8
		if chunkSize < 0 || payloadStart+chunkSize > len(data) {
			return 0, 0, false
		}
		payload := data[payloadStart : payloadStart+chunkSize]
		switch chunkID {
		case "VP8X":
			if len(payload) < 10 {
				return 0, 0, false
			}
			w := 1 + (int(payload[4]) | int(payload[5])<<8 | int(payload[6])<<16)
			h := 1 + (int(payload[7]) | int(payload[8])<<8 | int(payload[9])<<16)
			return w, h, w > 0 && h > 0
		case "VP8 ":
			if len(payload) < 10 {
				return 0, 0, false
			}
			// Lossy VP8 key frame check + 0x9d 0x01 0x2a start code.
			if (payload[0]&0x01) != 0 || payload[3] != 0x9d || payload[4] != 0x01 || payload[5] != 0x2a {
				return 0, 0, false
			}
			w := int(binary.LittleEndian.Uint16(payload[6:8])) & 0x3fff
			h := int(binary.LittleEndian.Uint16(payload[8:10])) & 0x3fff
			return w, h, w > 0 && h > 0
		case "VP8L":
			if len(payload) < 5 || payload[0] != 0x2f {
				return 0, 0, false
			}
			bits := binary.LittleEndian.Uint32(payload[1:5])
			w := int(bits&0x3fff) + 1
			h := int((bits>>14)&0x3fff) + 1
			return w, h, w > 0 && h > 0
		}
		off = payloadStart + chunkSize + (chunkSize & 1)
	}
	return 0, 0, false
}

func normalizeTicketCategory(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	switch value {
	case "", TicketCategoryAPI:
		if value == "" {
			return TicketCategoryAPI
		}
		return value
	case TicketCategoryBilling, TicketCategoryAccount, TicketCategoryOther:
		return value
	default:
		return ""
	}
}

func normalizeTicketPriority(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	if value == "" {
		return TicketPriorityNormal
	}
	switch value {
	case TicketPriorityLow, TicketPriorityNormal, TicketPriorityHigh, TicketPriorityUrgent:
		return value
	default:
		return ""
	}
}

func validTicketStatus(value string) bool {
	switch value {
	case TicketStatusOpen, TicketStatusInProgress, TicketStatusWaitingUser, TicketStatusResolved, TicketStatusClosed:
		return true
	default:
		return false
	}
}

func ValidateTicketStatusTransition(current, next string) error {
	if !validTicketStatus(current) || !validTicketStatus(next) {
		return infraerrors.BadRequest("INVALID_STATUS_TRANSITION", "unsupported ticket status transition")
	}
	return nil
}
