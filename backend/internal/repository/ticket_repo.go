package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"math"
	"strconv"
	"strings"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/service"
)

type TicketRepository struct {
	db *sql.DB
}

func NewTicketRepository(db *sql.DB) *TicketRepository {
	return &TicketRepository{db: db}
}

func (r *TicketRepository) CreateTicket(ctx context.Context, userID int64, in service.TicketCreateInput) (service.Ticket, error) {
	now := time.Now().UTC()
	clientID := strings.TrimSpace(in.ClientID)
	var clientValue any
	if clientID != "" {
		clientValue = clientID
	}
	firstResponseDue, resolutionDue := slaDue(now, in.Priority)
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return service.Ticket{}, err
	}
	defer tx.Rollback()

	var ticketID int64
	var lastMessageID int64
	insertQuery := `
		INSERT INTO support_tickets
			(user_id, subject, description, contact, category, priority, status, order_id, client_id, first_response_due_at, resolution_due_at, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,'open',$7,$8,$9,$10,$11,$11)`
	if clientID != "" {
		insertQuery += ` ON CONFLICT (user_id, client_id) WHERE client_id IS NOT NULL DO UPDATE SET updated_at = support_tickets.updated_at`
	}
	insertQuery += ` RETURNING id, COALESCE(last_message_id, 0)`
	if err := tx.QueryRowContext(ctx, insertQuery,
		userID, in.Subject, in.Content, in.Contact, in.Category, in.Priority, in.OrderID, clientValue,
		firstResponseDue, resolutionDue, now,
	).Scan(&ticketID, &lastMessageID); err != nil {
		return service.Ticket{}, err
	}
	if lastMessageID == 0 {
		preview, eventData := messagePreviewAndEventData(in.Content, in.AttachmentIDs)
		if err := tx.QueryRowContext(ctx, `
			INSERT INTO support_ticket_messages (ticket_id, sender_id, sender_type, kind, body, event_data, created_at)
			VALUES ($1,$2,'user','message',$3,$4,$5) RETURNING id`, ticketID, userID, in.Content, eventData, now).Scan(&lastMessageID); err != nil {
			return service.Ticket{}, err
		}
		if err := bindTicketAttachmentsTx(ctx, tx, userID, ticketID, lastMessageID, in.AttachmentIDs); err != nil {
			return service.Ticket{}, err
		}
		if _, err := tx.ExecContext(ctx, `
			UPDATE support_tickets
			SET last_message_id = $2, last_message_preview = LEFT($3, 240), updated_at = $4
			WHERE id = $1`, ticketID, lastMessageID, preview, now); err != nil {
			return service.Ticket{}, err
		}
		if err := upsertTicketReadTx(ctx, tx, ticketID, userID, lastMessageID); err != nil {
			return service.Ticket{}, err
		}
	}
	if err := tx.Commit(); err != nil {
		return service.Ticket{}, err
	}
	detail, err := r.GetTicket(ctx, ticketID, userID, false, 0)
	return detail.Ticket, err
}

func (r *TicketRepository) CreateProactiveTicket(ctx context.Context, adminID int64, in service.TicketProactiveCreateInput) (service.TicketDetail, error) {
	var exists int
	if err := r.db.QueryRowContext(ctx, `SELECT 1 FROM users WHERE id = $1`, in.UserID).Scan(&exists); err != nil {
		if err == sql.ErrNoRows {
			return service.TicketDetail{}, infraerrors.NotFound("USER_NOT_FOUND", "user not found")
		}
		return service.TicketDetail{}, err
	}

	now := time.Now().UTC()
	firstResponseDue, resolutionDue := slaDue(now, service.TicketPriorityNormal)
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return service.TicketDetail{}, err
	}
	defer tx.Rollback()

	var ticketID int64
	if err := tx.QueryRowContext(ctx, `
		INSERT INTO support_tickets
			(user_id, subject, description, contact, category, priority, status, first_response_due_at, resolution_due_at, first_response_at, created_at, updated_at)
		VALUES ($1,$2,$3,'','other','normal','waiting_user',$4,$5,$6,$6,$6)
		RETURNING id`,
		in.UserID, in.Subject, in.Content, firstResponseDue, resolutionDue, now,
	).Scan(&ticketID); err != nil {
		return service.TicketDetail{}, err
	}

	preview, eventData := messagePreviewAndEventData(in.Content, in.AttachmentIDs)
	var messageID int64
	if err := tx.QueryRowContext(ctx, `
		INSERT INTO support_ticket_messages (ticket_id, sender_id, sender_type, kind, body, event_data, created_at)
		VALUES ($1,$2,'admin','message',$3,$4,$5) RETURNING id`,
		ticketID, adminID, in.Content, eventData, now,
	).Scan(&messageID); err != nil {
		return service.TicketDetail{}, err
	}
	if err := bindTicketAttachmentsTx(ctx, tx, adminID, ticketID, messageID, in.AttachmentIDs); err != nil {
		return service.TicketDetail{}, err
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE support_tickets
		SET last_message_id = $2, last_message_preview = LEFT($3, 240), updated_at = $4
		WHERE id = $1`, ticketID, messageID, preview, now); err != nil {
		return service.TicketDetail{}, err
	}
	if err := upsertTicketReadTx(ctx, tx, ticketID, adminID, messageID); err != nil {
		return service.TicketDetail{}, err
	}
	if err := tx.Commit(); err != nil {
		return service.TicketDetail{}, err
	}
	return r.GetTicket(ctx, ticketID, adminID, true, 0)
}

func (r *TicketRepository) ListTickets(ctx context.Context, viewerID int64, admin bool, filter service.TicketListFilter) (service.TicketPage, error) {
	where, args := ticketWhere(viewerID, admin, filter)
	var total int64
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM support_tickets t JOIN users u ON u.id = t.user_id WHERE `+where, args...).Scan(&total); err != nil {
		return service.TicketPage{}, err
	}
	offset := (filter.Page - 1) * filter.PageSize
	queryArgs := append([]any(nil), args...)
	unreadPlaceholder := "$1"
	if admin {
		unreadPlaceholder = "$" + strconv.Itoa(len(queryArgs)+1)
		queryArgs = append(queryArgs, viewerID)
	}
	query := `
		SELECT t.id, t.user_id, t.subject, t.description, t.contact, t.category, t.priority, t.status, t.order_id,
			t.assigned_to, t.first_response_due_at, t.resolution_due_at, COALESCE(t.last_message_id, 0),
			t.last_message_preview, COALESCE((SELECT lm.created_at FROM support_ticket_messages lm WHERE lm.id = t.last_message_id), t.updated_at), ` + unreadSQL(admin, unreadPlaceholder) + `,
			COALESCE(u.username, ''), u.email, t.created_at, t.updated_at
		FROM support_tickets t
		JOIN users u ON u.id = t.user_id
		WHERE ` + where + `
		ORDER BY CASE t.priority WHEN 'urgent' THEN 0 WHEN 'high' THEN 1 WHEN 'normal' THEN 2 ELSE 3 END,
			t.updated_at DESC, t.id DESC
		LIMIT $` + strconv.Itoa(len(queryArgs)+1) + ` OFFSET $` + strconv.Itoa(len(queryArgs)+2)
	queryArgs = append(queryArgs, filter.PageSize, offset)
	rows, err := r.db.QueryContext(ctx, query, queryArgs...)
	if err != nil {
		return service.TicketPage{}, err
	}
	defer rows.Close()
	items := make([]service.Ticket, 0, filter.PageSize)
	for rows.Next() {
		item, err := scanTicket(rows)
		if err != nil {
			return service.TicketPage{}, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return service.TicketPage{}, err
	}
	pages := int(math.Ceil(float64(total) / float64(filter.PageSize)))
	if pages < 1 {
		pages = 1
	}
	return service.TicketPage{Items: items, Total: total, Page: filter.Page, PageSize: filter.PageSize, Pages: pages}, nil
}

func ticketStatsQuery(viewerID int64, admin bool) (string, []any) {
	where, args := ticketWhere(viewerID, admin, service.TicketListFilter{})
	return `SELECT t.status, COUNT(*) FROM support_tickets t JOIN users u ON u.id = t.user_id WHERE ` + where + ` GROUP BY t.status`, args
}

func (r *TicketRepository) Stats(ctx context.Context, viewerID int64, admin bool) (service.TicketStats, error) {
	query, args := ticketStatsQuery(viewerID, admin)
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return service.TicketStats{}, err
	}
	defer rows.Close()
	stats := service.TicketStats{CanCreate: true, DailyLimit: 10}
	for rows.Next() {
		var status string
		var count int64
		if err := rows.Scan(&status, &count); err != nil {
			return service.TicketStats{}, err
		}
		stats.Total += count
		switch status {
		case service.TicketStatusOpen:
			stats.Open = count
		case service.TicketStatusInProgress:
			stats.InProgress = count
		case service.TicketStatusWaitingUser:
			stats.WaitingUser = count
		case service.TicketStatusResolved:
			stats.Resolved = count
		case service.TicketStatusClosed:
			stats.Closed = count
		}
	}
	if err := rows.Err(); err != nil {
		return service.TicketStats{}, err
	}
	unreadArgs := []any{viewerID}
	unreadWhere := `t.user_id = t.user_id`
	if !admin {
		unreadWhere = `t.user_id = $1`
	}
	unreadQuery := `SELECT COUNT(*) FROM support_tickets t WHERE ` + unreadWhere + ` AND (` + unreadSQL(admin, "$1") + `) > 0`
	if err := r.db.QueryRowContext(ctx, unreadQuery, unreadArgs...).Scan(&stats.Unread); err != nil {
		return service.TicketStats{}, err
	}
	if !admin {
		var used int64
		if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM support_tickets WHERE user_id = $1 AND created_at >= CURRENT_TIMESTAMP - INTERVAL '24 hours'`, viewerID).Scan(&used); err != nil {
			return service.TicketStats{}, err
		}
		stats.DailyUsed = used
		stats.CanCreate = used < stats.DailyLimit
		if !stats.CanCreate {
			if err := r.db.QueryRowContext(ctx, `SELECT MIN(created_at + INTERVAL '24 hours') FROM support_tickets WHERE user_id = $1 AND created_at >= CURRENT_TIMESTAMP - INTERVAL '24 hours'`, viewerID).Scan(&stats.NextCreateAt); err != nil {
				return service.TicketStats{}, err
			}
		}
	}
	return stats, nil
}

func (r *TicketRepository) GetTicket(ctx context.Context, id, viewerID int64, admin bool, beforeID int64) (service.TicketDetail, error) {
	where := `t.id = $1`
	args := []any{id, viewerID}
	if !admin {
		where += ` AND t.user_id = $2`
	}
	query := `
		SELECT t.id, t.user_id, t.subject, t.description, t.contact, t.category, t.priority, t.status, t.order_id,
			t.assigned_to, t.first_response_due_at, t.resolution_due_at, COALESCE(t.last_message_id, 0),
			t.last_message_preview, COALESCE((SELECT lm.created_at FROM support_ticket_messages lm WHERE lm.id = t.last_message_id), t.updated_at), ` + unreadSQL(admin, "$2") + `,
			COALESCE(u.username, ''), u.email, t.created_at, t.updated_at
		FROM support_tickets t JOIN users u ON u.id = t.user_id WHERE ` + where
	var detail service.TicketDetail
	ticket, err := scanTicket(r.db.QueryRowContext(ctx, query, args...))
	if err == sql.ErrNoRows {
		return service.TicketDetail{}, notFoundTicket()
	}
	if err != nil {
		return service.TicketDetail{}, err
	}
	detail.Ticket = ticket
	if beforeID < 0 {
		return detail, nil
	}
	if admin {
		detail.Requester, err = r.requester(ctx, ticket.UserID)
		if err != nil {
			return service.TicketDetail{}, err
		}
	}
	messages, hasMore, err := r.messages(ctx, id, beforeID)
	if err != nil {
		return service.TicketDetail{}, err
	}
	detail.Messages = messages
	detail.HasMore = hasMore
	return detail, nil
}

func (r *TicketRepository) AddMessage(ctx context.Context, id, senderID int64, role, body, clientID string, attachmentIDs []int64) (service.TicketDetail, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return service.TicketDetail{}, err
	}
	defer tx.Rollback()
	var status string
	var userID int64
	if err := tx.QueryRowContext(ctx, `SELECT status, user_id FROM support_tickets WHERE id = $1 FOR UPDATE`, id).Scan(&status, &userID); err != nil {
		if err == sql.ErrNoRows {
			return service.TicketDetail{}, notFoundTicket()
		}
		return service.TicketDetail{}, err
	}
	clientID = strings.TrimSpace(clientID)
	if clientID != "" {
		var existingMessageID int64
		lookupErr := tx.QueryRowContext(ctx, `SELECT id FROM support_ticket_messages WHERE ticket_id = $1 AND sender_id = $2 AND client_id = $3`, id, senderID, clientID).Scan(&existingMessageID)
		if lookupErr == nil {
			if err := tx.Commit(); err != nil {
				return service.TicketDetail{}, err
			}
			return r.GetTicket(ctx, id, senderID, role == "admin", 0)
		}
		if lookupErr != sql.ErrNoRows {
			return service.TicketDetail{}, lookupErr
		}
	}
	if status == service.TicketStatusClosed {
		return service.TicketDetail{}, infraerrors.BadRequest("TICKET_CLOSED", "closed tickets cannot accept replies")
	}
	now := time.Now().UTC()
	nextStatus := service.TicketStatusOpen
	if role == "admin" {
		nextStatus = service.TicketStatusWaitingUser
	}
	var clientValue any
	if clientID != "" {
		clientValue = clientID
	}
	preview, eventData := messagePreviewAndEventData(body, attachmentIDs)
	var messageID int64
	if err := tx.QueryRowContext(ctx, `
		INSERT INTO support_ticket_messages (ticket_id, sender_id, sender_type, kind, body, client_id, event_data, created_at)
		VALUES ($1,$2,$3,'message',$4,$5,$6,$7) RETURNING id`,
		id, senderID, role, body, clientValue, eventData, now,
	).Scan(&messageID); err != nil {
		return service.TicketDetail{}, err
	}
	if err := bindTicketAttachmentsTx(ctx, tx, senderID, id, messageID, attachmentIDs); err != nil {
		return service.TicketDetail{}, err
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE support_tickets
		SET status = $2,
			first_response_at = CASE WHEN $3 = 'admin' AND first_response_at IS NULL THEN $4 ELSE first_response_at END,
			resolved_at = NULL,
			closed_at = NULL,
			last_message_id = $5,
			last_message_preview = LEFT($6, 240),
			updated_at = $4
		WHERE id = $1`, id, nextStatus, role, now, messageID, preview); err != nil {
		return service.TicketDetail{}, err
	}
	if err := upsertTicketReadTx(ctx, tx, id, senderID, messageID); err != nil {
		return service.TicketDetail{}, err
	}
	if err := tx.Commit(); err != nil {
		return service.TicketDetail{}, err
	}
	return r.GetTicket(ctx, id, senderID, role == "admin", 0)
}

func (r *TicketRepository) UpdateTicket(ctx context.Context, id, actorID int64, admin bool, in service.TicketUpdateInput) (service.TicketDetail, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return service.TicketDetail{}, err
	}
	defer tx.Rollback()
	var userID int64
	var oldStatus, oldPriority, oldCategory string
	var oldAssigned sql.NullInt64
	query := `SELECT user_id, status, priority, category, assigned_to FROM support_tickets WHERE id = $1`
	args := []any{id}
	if !admin {
		query += ` AND user_id = $2`
		args = append(args, actorID)
	}
	if err := tx.QueryRowContext(ctx, query, args...).Scan(&userID, &oldStatus, &oldPriority, &oldCategory, &oldAssigned); err != nil {
		if err == sql.ErrNoRows {
			return service.TicketDetail{}, notFoundTicket()
		}
		return service.TicketDetail{}, err
	}
	if in.Status != nil {
		if err := service.ValidateTicketStatusTransition(oldStatus, *in.Status); err != nil {
			return service.TicketDetail{}, err
		}
	}
	sets := []string{"updated_at = CURRENT_TIMESTAMP"}
	values := []any{}
	add := func(expr string, value any) {
		values = append(values, value)
		sets = append(sets, expr+" = $"+strconv.Itoa(len(values)))
	}
	if in.Status != nil {
		add("status", *in.Status)
		if *in.Status == service.TicketStatusResolved {
			sets = append(sets, "resolved_at = CURRENT_TIMESTAMP", "closed_at = NULL")
		} else if *in.Status == service.TicketStatusClosed {
			sets = append(sets, "closed_at = CURRENT_TIMESTAMP")
		} else {
			sets = append(sets, "resolved_at = NULL", "closed_at = NULL")
		}
	}
	if in.Category != nil {
		add("category", *in.Category)
	}
	if in.Priority != nil {
		add("priority", *in.Priority)
	}
	if in.ClearOwner {
		sets = append(sets, "assigned_to = NULL")
	} else if in.AssignedTo != nil {
		add("assigned_to", *in.AssignedTo)
	}
	values = append(values, id)
	updateQuery := `UPDATE support_tickets SET ` + strings.Join(sets, ", ") + ` WHERE id = $` + strconv.Itoa(len(values))
	if _, err := tx.ExecContext(ctx, updateQuery, append(values[:len(values)-1], id)...); err != nil {
		return service.TicketDetail{}, err
	}
	if in.Status != nil && oldStatus != *in.Status {
		if err := insertEvent(ctx, tx, id, actorID, "status_changed", map[string]any{"from": oldStatus, "to": *in.Status}); err != nil {
			return service.TicketDetail{}, err
		}
	}
	if in.Priority != nil && oldPriority != *in.Priority {
		if err := insertEvent(ctx, tx, id, actorID, "priority_changed", map[string]any{"from": oldPriority, "to": *in.Priority}); err != nil {
			return service.TicketDetail{}, err
		}
	}
	if in.Category != nil && oldCategory != *in.Category {
		if err := insertEvent(ctx, tx, id, actorID, "category_changed", map[string]any{"from": oldCategory, "to": *in.Category}); err != nil {
			return service.TicketDetail{}, err
		}
	}
	oldAssignedID := int64(0)
	if oldAssigned.Valid {
		oldAssignedID = oldAssigned.Int64
	}
	newAssignedID := oldAssignedID
	if in.ClearOwner {
		newAssignedID = 0
	} else if in.AssignedTo != nil {
		newAssignedID = *in.AssignedTo
	}
	if newAssignedID != oldAssignedID {
		if err := insertEvent(ctx, tx, id, actorID, "assignment_changed", map[string]any{"from": oldAssignedID, "to": newAssignedID}); err != nil {
			return service.TicketDetail{}, err
		}
	}
	if err := tx.Commit(); err != nil {
		return service.TicketDetail{}, err
	}
	return r.GetTicket(ctx, id, actorID, admin, 0)
}

func (r *TicketRepository) MarkRead(ctx context.Context, id, userID, lastMessageID int64) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO support_ticket_reads (ticket_id, user_id, last_message_id, updated_at)
		VALUES ($1,$2,$3,CURRENT_TIMESTAMP)
		ON CONFLICT (ticket_id, user_id) DO UPDATE SET last_message_id = GREATEST(support_ticket_reads.last_message_id, EXCLUDED.last_message_id), updated_at = CURRENT_TIMESTAMP`, id, userID, lastMessageID)
	return err
}

func (r *TicketRepository) CreateAttachment(
	ctx context.Context,
	uploaderID int64,
	uploaderRole, fileName, mimeType string,
	sizeBytes int64,
	width, height int,
	content []byte,
) (service.TicketAttachment, error) {
	_, _ = r.db.ExecContext(ctx, `DELETE FROM support_ticket_attachments WHERE message_id IS NULL AND created_at < CURRENT_TIMESTAMP - INTERVAL '24 hours'`)
	var att service.TicketAttachment
	att.FileName = fileName
	att.MimeType = mimeType
	att.SizeBytes = sizeBytes
	att.Width = width
	att.Height = height
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO support_ticket_attachments (uploader_id, uploader_role, file_name, mime_type, size_bytes, width, height, content)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
		RETURNING id, created_at`,
		uploaderID, uploaderRole, fileName, mimeType, sizeBytes, width, height, content,
	).Scan(&att.ID, &att.CreatedAt)
	if err != nil {
		return service.TicketAttachment{}, err
	}
	return att, nil
}

func (r *TicketRepository) DeletePendingAttachment(ctx context.Context, attachmentID, uploaderID int64) error {
	res, err := r.db.ExecContext(ctx, `
		DELETE FROM support_ticket_attachments
		WHERE id = $1 AND uploader_id = $2 AND message_id IS NULL`, attachmentID, uploaderID)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return infraerrors.NotFound("ATTACHMENT_NOT_FOUND", "pending attachment not found")
	}
	return nil
}

func (r *TicketRepository) GetAttachment(ctx context.Context, ticketID, attachmentID int64) (service.TicketAttachmentBlob, error) {
	var blob service.TicketAttachmentBlob
	err := r.db.QueryRowContext(ctx, `
		SELECT id, file_name, mime_type, size_bytes, width, height, content, created_at
		FROM support_ticket_attachments
		WHERE id = $1 AND ticket_id = $2`, attachmentID, ticketID).Scan(
		&blob.ID, &blob.FileName, &blob.MimeType, &blob.SizeBytes, &blob.Width, &blob.Height, &blob.Content, &blob.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return service.TicketAttachmentBlob{}, infraerrors.NotFound("ATTACHMENT_NOT_FOUND", "attachment not found")
	}
	if err != nil {
		return service.TicketAttachmentBlob{}, err
	}
	return blob, nil
}

func (r *TicketRepository) messages(ctx context.Context, ticketID, beforeID int64) ([]service.TicketMessage, bool, error) {
	args := []any{ticketID}
	condition := `m.ticket_id = $1 AND (m.kind = 'message' OR (m.kind = 'event' AND m.event_type <> 'internal_note'))`
	if beforeID > 0 {
		args = append(args, beforeID)
		condition += ` AND m.id < $2`
	}
	query := `SELECT m.id, m.ticket_id, m.kind, m.sender_type, COALESCE(u.username, ''), m.body, COALESCE(m.event_type, ''), COALESCE(m.event_data, '{}'::jsonb), m.created_at FROM support_ticket_messages m LEFT JOIN users u ON u.id = m.sender_id WHERE ` + condition + ` ORDER BY m.id DESC LIMIT 51`
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, false, err
	}
	defer rows.Close()
	result := make([]service.TicketMessage, 0, 50)
	for rows.Next() {
		var message service.TicketMessage
		var raw json.RawMessage
		if err := rows.Scan(&message.ID, &message.TicketID, &message.Kind, &message.AuthorRole, &message.AuthorName, &message.Content, &message.EventType, &raw, &message.CreatedAt); err != nil {
			return nil, false, err
		}
		if len(raw) > 0 {
			_ = json.Unmarshal(raw, &message.EventData)
		}
		result = append(result, message)
	}
	if err := rows.Err(); err != nil {
		return nil, false, err
	}
	hasMore := len(result) > 50
	if hasMore {
		result = result[:50]
	}
	for i, j := 0, len(result)-1; i < j; i, j = i+1, j-1 {
		result[i], result[j] = result[j], result[i]
	}
	if len(result) > 0 {
		msgIDs := make([]int64, len(result))
		for i := range result {
			msgIDs[i] = result[i].ID
		}
		attachmentsByMsg, err := r.attachmentsByMessageIDs(ctx, ticketID, msgIDs)
		if err != nil {
			return nil, false, err
		}
		for i := range result {
			if atts := attachmentsByMsg[result[i].ID]; len(atts) > 0 {
				result[i].Attachments = atts
			}
		}
	}
	return result, hasMore, nil
}

func (r *TicketRepository) attachmentsByMessageIDs(ctx context.Context, ticketID int64, messageIDs []int64) (map[int64][]service.TicketAttachment, error) {
	if len(messageIDs) == 0 {
		return nil, nil
	}
	placeholders := make([]string, len(messageIDs))
	args := make([]any, 0, 1+len(messageIDs))
	args = append(args, ticketID)
	for i, msgID := range messageIDs {
		args = append(args, msgID)
		placeholders[i] = "$" + strconv.Itoa(len(args))
	}
	query := `
		SELECT id, message_id, file_name, mime_type, size_bytes, width, height, created_at
		FROM support_ticket_attachments
		WHERE ticket_id = $1 AND message_id IN (` + strings.Join(placeholders, ",") + `)
		ORDER BY id ASC`
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	grouped := make(map[int64][]service.TicketAttachment)
	for rows.Next() {
		var att service.TicketAttachment
		var msgID int64
		if err := rows.Scan(&att.ID, &msgID, &att.FileName, &att.MimeType, &att.SizeBytes, &att.Width, &att.Height, &att.CreatedAt); err != nil {
			return nil, err
		}
		grouped[msgID] = append(grouped[msgID], att)
	}
	return grouped, rows.Err()
}

func (r *TicketRepository) requester(ctx context.Context, userID int64) (*service.TicketRequester, error) {
	var requester service.TicketRequester
	err := r.db.QueryRowContext(ctx, `SELECT id, COALESCE(username,''), email, balance, status, created_at FROM users WHERE id = $1`, userID).Scan(&requester.ID, &requester.Username, &requester.Email, &requester.Balance, &requester.Status, &requester.CreatedAt)
	if err != nil {
		return nil, err
	}
	var todayTokens int64
	var todayCost float64
	if err := r.db.QueryRowContext(ctx, `
		SELECT COALESCE(SUM(input_tokens + output_tokens + cache_creation_tokens + cache_read_tokens), 0),
			COALESCE(SUM(actual_cost), 0)
		FROM usage_logs
		WHERE user_id = $1
			AND created_at >= (date_trunc('day', CURRENT_TIMESTAMP AT TIME ZONE 'Asia/Shanghai') AT TIME ZONE 'Asia/Shanghai')`,
		userID,
	).Scan(&todayTokens, &todayCost); err == nil {
		requester.UsageStatsAvailable = true
		requester.TodayTokens = todayTokens
		requester.TodayCost = todayCost
	}
	var recharged14d float64
	if err := r.db.QueryRowContext(ctx, `
		SELECT COALESCE(SUM(amount), 0)
		FROM payment_orders
		WHERE user_id = $1
			AND LOWER(status) IN ('paid', 'completed', 'recharging')
			AND COALESCE(paid_at, created_at) >= CURRENT_TIMESTAMP - INTERVAL '14 days'`,
		userID,
	).Scan(&recharged14d); err == nil {
		requester.RechargeStatsAvailable = true
		requester.Recharged14d = recharged14d
	}
	return &requester, nil
}

func messagePreviewAndEventData(body string, attachmentIDs []int64) (string, any) {
	if body == "" && len(attachmentIDs) > 0 {
		return "[图片]", []byte(`{"image_only":true}`)
	}
	return body, nil
}

func bindTicketAttachmentsTx(ctx context.Context, tx *sql.Tx, uploaderID, ticketID, messageID int64, attachmentIDs []int64) error {
	if len(attachmentIDs) == 0 {
		return nil
	}
	placeholders := make([]string, len(attachmentIDs))
	args := make([]any, 0, 3+len(attachmentIDs))
	args = append(args, ticketID, messageID, uploaderID)
	for i, attID := range attachmentIDs {
		args = append(args, attID)
		placeholders[i] = "$" + strconv.Itoa(len(args))
	}
	query := `
		UPDATE support_ticket_attachments
		SET ticket_id = $1, message_id = $2
		WHERE uploader_id = $3 AND message_id IS NULL AND id IN (` + strings.Join(placeholders, ",") + `)`
	res, err := tx.ExecContext(ctx, query, args...)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected != int64(len(attachmentIDs)) {
		return infraerrors.BadRequest("INVALID_ATTACHMENT", "one or more attachments are invalid or already used")
	}
	return nil
}

func upsertTicketReadTx(ctx context.Context, tx *sql.Tx, ticketID, userID, lastMessageID int64) error {
	_, err := tx.ExecContext(ctx, `
		INSERT INTO support_ticket_reads (ticket_id, user_id, last_message_id, updated_at)
		VALUES ($1,$2,$3,CURRENT_TIMESTAMP)
		ON CONFLICT (ticket_id, user_id) DO UPDATE SET last_message_id = GREATEST(support_ticket_reads.last_message_id, EXCLUDED.last_message_id), updated_at = CURRENT_TIMESTAMP`,
		ticketID, userID, lastMessageID,
	)
	return err
}

func ticketWhere(viewerID int64, admin bool, filter service.TicketListFilter) (string, []any) {
	conditions := []string{"1 = 1"}
	args := make([]any, 0, 8)
	if !admin {
		args = append(args, viewerID)
		conditions = append(conditions, `t.user_id = $`+strconv.Itoa(len(args)))
	}
	if value := strings.TrimSpace(filter.Search); value != "" {
		args = append(args, "%"+strings.ToLower(value)+"%")
		placeholder := "$" + strconv.Itoa(len(args))
		conditions = append(conditions, `(LOWER(t.subject) LIKE `+placeholder+` OR LOWER(t.description) LIKE `+placeholder+` OR LOWER(COALESCE(u.username,'')) LIKE `+placeholder+` OR LOWER(u.email) LIKE `+placeholder+`)`)
	}
	for _, pair := range [][2]string{{"t.status", filter.Status}, {"t.category", filter.Category}, {"t.priority", filter.Priority}} {
		value := strings.TrimSpace(pair[1])
		if value == "" {
			continue
		}
		if pair[0] == "t.status" && value == "active" {
			conditions = append(conditions, `t.status <> 'closed'`)
			continue
		}
		if pair[0] == "t.status" && value == "unread" {
			placeholder := "$1"
			if admin {
				args = append(args, viewerID)
				placeholder = "$" + strconv.Itoa(len(args))
			}
			conditions = append(conditions, `(`+unreadSQL(admin, placeholder)+`) > 0`)
			continue
		}
		args = append(args, value)
		conditions = append(conditions, pair[0]+` = $`+strconv.Itoa(len(args)))
	}
	if admin && filter.AssignedTo != "" && filter.AssignedTo != "all" {
		if filter.AssignedTo == "unassigned" {
			conditions = append(conditions, `t.assigned_to IS NULL`)
		} else if id, err := strconv.ParseInt(filter.AssignedTo, 10, 64); err == nil && id > 0 {
			args = append(args, id)
			conditions = append(conditions, `t.assigned_to = $`+strconv.Itoa(len(args)))
		}
	}
	return strings.Join(conditions, " AND "), args
}

func unreadSQL(admin bool, viewerPlaceholder string) string {
	role := "admin"
	if admin {
		role = "user"
	}
	return `(SELECT COUNT(*) FROM support_ticket_messages um LEFT JOIN support_ticket_reads ur ON ur.ticket_id = t.id AND ur.user_id = ` + viewerPlaceholder + ` WHERE um.ticket_id = t.id AND um.id > COALESCE(ur.last_message_id, 0) AND um.kind = 'message' AND um.sender_type = '` + role + `')`
}

func scanTicket(scanner interface{ Scan(...any) error }) (service.Ticket, error) {
	var ticket service.Ticket
	err := scanner.Scan(
		&ticket.ID, &ticket.UserID, &ticket.Subject, &ticket.Description, &ticket.Contact, &ticket.Category, &ticket.Priority,
		&ticket.Status, &ticket.OrderID, &ticket.AssignedTo, &ticket.FirstResponseDueAt, &ticket.ResolutionDueAt,
		&ticket.LastMessageID, &ticket.LastMessagePreview, &ticket.LastMessageAt, &ticket.UnreadCount, &ticket.UserName, &ticket.UserEmail,
		&ticket.CreatedAt, &ticket.UpdatedAt,
	)
	return ticket, err
}

func slaDue(now time.Time, priority string) (time.Time, time.Time) {
	switch priority {
	case service.TicketPriorityUrgent:
		return now.Add(15 * time.Minute), now.Add(4 * time.Hour)
	case service.TicketPriorityHigh:
		return now.Add(time.Hour), now.Add(8 * time.Hour)
	case service.TicketPriorityLow:
		return now.Add(8 * time.Hour), now.Add(72 * time.Hour)
	default:
		return now.Add(4 * time.Hour), now.Add(24 * time.Hour)
	}
}

func insertEvent(ctx context.Context, tx *sql.Tx, ticketID, actorID int64, eventType string, data map[string]any) error {
	encoded, err := json.Marshal(data)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO support_ticket_messages (ticket_id, sender_id, sender_type, kind, body, event_type, event_data) VALUES ($1,$2,'system','event',$3,$4,$5)`, ticketID, actorID, eventType, eventType, encoded)
	return err
}

func notFoundTicket() error {
	return infraerrors.NotFound("NOT_FOUND", "ticket not found")
}
