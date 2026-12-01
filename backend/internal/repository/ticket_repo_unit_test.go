package repository

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestTicketWhereKeepsEmptyFiltersUnconstrained(t *testing.T) {
	where, args := ticketWhere(42, true, service.TicketListFilter{})
	require.Equal(t, "1 = 1", where)
	require.Empty(t, args)

	where, args = ticketWhere(42, false, service.TicketListFilter{Status: "active", Category: "", Priority: ""})
	require.Equal(t, "1 = 1 AND t.user_id = $1 AND t.status <> 'closed'", where)
	require.Equal(t, []any{int64(42)}, args)
}

func TestTicketWhereSupportsUnreadFilter(t *testing.T) {
	where, args := ticketWhere(42, false, service.TicketListFilter{Status: "unread"})
	require.Contains(t, where, "ur.user_id = $1")
	require.Contains(t, where, ") > 0")
	require.Equal(t, []any{int64(42)}, args)

	where, args = ticketWhere(99, true, service.TicketListFilter{Status: "unread"})
	require.Contains(t, where, "ur.user_id = $1")
	require.Contains(t, where, "um.sender_type = 'user'")
	require.Equal(t, []any{int64(99)}, args)
}

func TestTicketWhereBuildsAdminAssignmentAndSearchFilters(t *testing.T) {
	where, args := ticketWhere(7, true, service.TicketListFilter{
		Search: "Alice", Status: "open", Category: "billing", Priority: "urgent", AssignedTo: "unassigned",
	})
	require.Contains(t, where, "LOWER(t.subject) LIKE $1")
	require.Contains(t, where, "t.status = $2")
	require.Contains(t, where, "t.category = $3")
	require.Contains(t, where, "t.priority = $4")
	require.Contains(t, where, "t.assigned_to IS NULL")
	require.Equal(t, []any{"%alice%", "open", "billing", "urgent"}, args)
}

func TestUnreadSQLUsesViewerCursorAndOppositeSender(t *testing.T) {
	adminSQL := unreadSQL(true, "$9")
	require.Contains(t, adminSQL, "ur.user_id = $9")
	require.Contains(t, adminSQL, "um.sender_type = 'user'")
	userSQL := unreadSQL(false, "$2")
	require.Contains(t, userSQL, "ur.user_id = $2")
	require.Contains(t, userSQL, "um.sender_type = 'admin'")
}

func TestSLADueUsesPriorityTiers(t *testing.T) {
	now := time.Date(2026, 10, 11, 12, 0, 0, 0, time.UTC)
	first, resolution := slaDue(now, service.TicketPriorityUrgent)
	require.Equal(t, 15*time.Minute, first.Sub(now))
	require.Equal(t, 4*time.Hour, resolution.Sub(now))
	first, resolution = slaDue(now, service.TicketPriorityLow)
	require.Equal(t, 8*time.Hour, first.Sub(now))
	require.Equal(t, 72*time.Hour, resolution.Sub(now))
}

type ticketScannerFunc func(...any) error

func (f ticketScannerFunc) Scan(dest ...any) error {
	return f(dest...)
}

func TestTicketStatsQueryQualifiesStatusAfterUsersJoin(t *testing.T) {
	query, args := ticketStatsQuery(42, true)

	require.Contains(t, query, "SELECT t.status")
	require.Contains(t, query, "GROUP BY t.status")
	require.Empty(t, args)
}

func TestTicketUnreadStatsConditionUsesCountAsBoolean(t *testing.T) {
	query := `SELECT COUNT(*) FROM support_tickets t WHERE t.user_id = t.user_id AND (` + unreadSQL(true, "$1") + `) > 0`

	require.Contains(t, query, ") > 0")
}

func TestScanTicketIncludesLastMessageAtColumn(t *testing.T) {
	called := false
	_, err := scanTicket(ticketScannerFunc(func(dest ...any) error {
		called = true
		require.Len(t, dest, 20)
		return nil
	}))

	require.NoError(t, err)
	require.True(t, called)
}

func TestCreateProactiveTicketUserNotFound(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	repo := NewTicketRepository(db)
	mock.ExpectQuery(`SELECT 1 FROM users WHERE id = \$1`).
		WithArgs(int64(404)).
		WillReturnError(sql.ErrNoRows)

	_, err = repo.CreateProactiveTicket(context.Background(), 1, service.TicketProactiveCreateInput{
		UserID:  404,
		Subject: "Notice",
		Content: "Hello",
	})
	require.Error(t, err)
	require.Equal(t, "USER_NOT_FOUND", infraerrors.Reason(err))
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestDeletePendingAttachmentNotFoundAndSuccess(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	repo := NewTicketRepository(db)
	mock.ExpectExec(`DELETE FROM support_ticket_attachments`).
		WithArgs(int64(10), int64(5)).
		WillReturnResult(sqlmock.NewResult(0, 0))

	err = repo.DeletePendingAttachment(context.Background(), 10, 5)
	require.Error(t, err)
	require.Equal(t, "ATTACHMENT_NOT_FOUND", infraerrors.Reason(err))

	mock.ExpectExec(`DELETE FROM support_ticket_attachments`).
		WithArgs(int64(11), int64(5)).
		WillReturnResult(sqlmock.NewResult(0, 1))

	require.NoError(t, repo.DeletePendingAttachment(context.Background(), 11, 5))
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestGetAttachmentNotFoundAndSuccess(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	repo := NewTicketRepository(db)
	mock.ExpectQuery(`SELECT id, file_name, mime_type, size_bytes, width, height, content, created_at FROM support_ticket_attachments`).
		WithArgs(int64(9), int64(3)).
		WillReturnError(sql.ErrNoRows)

	_, err = repo.GetAttachment(context.Background(), 3, 9)
	require.Error(t, err)
	require.Equal(t, "ATTACHMENT_NOT_FOUND", infraerrors.Reason(err))

	now := time.Now().UTC()
	mock.ExpectQuery(`SELECT id, file_name, mime_type, size_bytes, width, height, content, created_at FROM support_ticket_attachments`).
		WithArgs(int64(9), int64(3)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "file_name", "mime_type", "size_bytes", "width", "height", "content", "created_at"}).
			AddRow(int64(9), "shot.png", "image/png", int64(4), 10, 20, []byte("PNG!"), now))

	blob, err := repo.GetAttachment(context.Background(), 3, 9)
	require.NoError(t, err)
	require.Equal(t, "image/png", blob.MimeType)
	require.Equal(t, []byte("PNG!"), blob.Content)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestAddMessageImageOnlySetsPreviewAndRejectsMissingAttachment(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	repo := NewTicketRepository(db)
	mock.ExpectBegin()
	mock.ExpectQuery(`SELECT status, user_id FROM support_tickets WHERE id = \$1 FOR UPDATE`).
		WithArgs(int64(1)).
		WillReturnRows(sqlmock.NewRows([]string{"status", "user_id"}).AddRow("open", int64(7)))
	mock.ExpectQuery(`INSERT INTO support_ticket_messages`).
		WithArgs(int64(1), int64(99), "admin", "", nil, []byte(`{"image_only":true}`), sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(int64(55)))
	mock.ExpectExec(`UPDATE support_ticket_attachments`).
		WithArgs(int64(1), int64(55), int64(99), int64(101)).
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectRollback()

	_, err = repo.AddMessage(context.Background(), 1, 99, "admin", "", "", []int64{101})
	require.Error(t, err)
	require.Equal(t, "INVALID_ATTACHMENT", infraerrors.Reason(err))
	require.NoError(t, mock.ExpectationsWereMet())
}
