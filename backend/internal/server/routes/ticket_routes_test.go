//go:build unit

package routes

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/handler"
	adminhandler "github.com/Wei-Shaw/sub2api/internal/handler/admin"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type routeTicketRepoStub struct {
	lastViewerID int64
	lastAdmin    bool
	attachments  map[int64]service.TicketAttachmentBlob
}

func newRouteTicketRepoStub() *routeTicketRepoStub {
	return &routeTicketRepoStub{
		attachments: map[int64]service.TicketAttachmentBlob{},
	}
}

func (s *routeTicketRepoStub) CreateTicket(_ context.Context, userID int64, in service.TicketCreateInput) (service.Ticket, error) {
	return service.Ticket{ID: 1, UserID: userID, Subject: in.Subject, Status: service.TicketStatusOpen}, nil
}

func (s *routeTicketRepoStub) CreateProactiveTicket(_ context.Context, adminID int64, in service.TicketProactiveCreateInput) (service.TicketDetail, error) {
	s.lastViewerID = adminID
	s.lastAdmin = true
	return service.TicketDetail{
		Ticket: service.Ticket{ID: 77, UserID: in.UserID, Subject: in.Subject, Status: service.TicketStatusWaitingUser},
	}, nil
}

func (s *routeTicketRepoStub) ListTickets(context.Context, int64, bool, service.TicketListFilter) (service.TicketPage, error) {
	return service.TicketPage{Items: []service.Ticket{}, Page: 1, PageSize: 20, Pages: 1}, nil
}

func (s *routeTicketRepoStub) Stats(context.Context, int64, bool) (service.TicketStats, error) {
	return service.TicketStats{CanCreate: true, DailyLimit: 10}, nil
}

func (s *routeTicketRepoStub) GetTicket(_ context.Context, id, viewerID int64, admin bool, _ int64) (service.TicketDetail, error) {
	s.lastViewerID = viewerID
	s.lastAdmin = admin
	return service.TicketDetail{Ticket: service.Ticket{ID: id, UserID: 10, Subject: "Test"}}, nil
}

func (s *routeTicketRepoStub) AddMessage(_ context.Context, id, senderID int64, role, body, _ string, _ []int64) (service.TicketDetail, error) {
	s.lastViewerID = senderID
	s.lastAdmin = role == "admin"
	return service.TicketDetail{
		Ticket: service.Ticket{ID: id, UserID: 10, Subject: "Test"},
		Messages: []service.TicketMessage{
			{ID: 100, TicketID: id, Kind: "message", AuthorRole: role, Content: body},
		},
	}, nil
}

func (s *routeTicketRepoStub) UpdateTicket(_ context.Context, id, _ int64, _ bool, in service.TicketUpdateInput) (service.TicketDetail, error) {
	status := service.TicketStatusOpen
	if in.Status != nil {
		status = *in.Status
	}
	return service.TicketDetail{Ticket: service.Ticket{ID: id, UserID: 10, Status: status}}, nil
}

func (s *routeTicketRepoStub) MarkRead(context.Context, int64, int64, int64) error { return nil }

func (s *routeTicketRepoStub) CreateAttachment(_ context.Context, _ int64, _, fileName, mimeType string, sizeBytes int64, width, height int, content []byte) (service.TicketAttachment, error) {
	att := service.TicketAttachment{
		ID:        12,
		FileName:  fileName,
		MimeType:  mimeType,
		SizeBytes: sizeBytes,
		Width:     width,
		Height:    height,
		CreatedAt: time.Now().UTC(),
	}
	s.attachments[12] = service.TicketAttachmentBlob{TicketAttachment: att, Content: content}
	return att, nil
}

func (s *routeTicketRepoStub) DeletePendingAttachment(_ context.Context, attachmentID, _ int64) error {
	if _, ok := s.attachments[attachmentID]; !ok {
		return infraerrors.NotFound("ATTACHMENT_NOT_FOUND", "pending attachment not found")
	}
	delete(s.attachments, attachmentID)
	return nil
}

func (s *routeTicketRepoStub) GetAttachment(_ context.Context, _ int64, attachmentID int64) (service.TicketAttachmentBlob, error) {
	blob, ok := s.attachments[attachmentID]
	if !ok {
		return service.TicketAttachmentBlob{}, infraerrors.NotFound("ATTACHMENT_NOT_FOUND", "attachment not found")
	}
	return blob, nil
}

func newTicketRoutesTestRouter(t *testing.T, repo *routeTicketRepoStub) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)

	ticketSvc := service.NewTicketService(repo)
	h := &handler.Handlers{
		Ticket: handler.NewTicketHandler(ticketSvc),
		Admin: &handler.AdminHandlers{
			Ticket: adminhandler.NewTicketHandler(ticketSvc),
		},
	}

	r := gin.New()
	v1 := r.Group("/api/v1")
	auth := func(userID int64, role string) gin.HandlerFunc {
		return func(c *gin.Context) {
			c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: userID})
			c.Set(string(middleware.ContextKeyUserRole), role)
			c.Next()
		}
	}
	noop := func(c *gin.Context) { c.Next() }

	require.NotPanics(t, func() {
		RegisterUserRoutes(v1, h, middleware.JWTAuthMiddleware(auth(10, service.RoleUser)), middleware.AuditLogMiddleware(noop), nil, nil)
		RegisterAdminRoutes(v1, h, middleware.AdminAuthMiddleware(auth(99, service.RoleAdmin)), middleware.AuditLogMiddleware(noop), middleware.StepUpAuthMiddleware(noop), nil, nil)
	})
	return r
}

func TestTicketRoutesRegisterAndServeWithoutGinConflicts(t *testing.T) {
	repo := newRouteTicketRepoStub()
	r := newTicketRoutesTestRouter(t, repo)

	// Upload PNG attachment on user route
	pngBytes := makeTestPNG(t)
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	fw, err := mw.CreateFormFile("file", "screenshot.png")
	require.NoError(t, err)
	_, err = fw.Write(pngBytes)
	require.NoError(t, err)
	require.NoError(t, mw.Close())

	req := httptest.NewRequest(http.MethodPost, "/api/v1/tickets/attachments", &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	require.Equal(t, http.StatusCreated, w.Code)
	require.Contains(t, w.Body.String(), `"mime_type":"image/png"`)

	// Fetch attachment blob on user route
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/tickets/3/attachments/12", nil))
	require.Equal(t, http.StatusOK, w.Code)
	require.Equal(t, "nosniff", w.Header().Get("X-Content-Type-Options"))
	require.Equal(t, "private, max-age=3600", w.Header().Get("Cache-Control"))
	require.Equal(t, pngBytes, w.Body.Bytes())

	// Delete pending attachment on user route
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodDelete, "/api/v1/tickets/attachments/12", nil))
	require.Equal(t, http.StatusOK, w.Code)

	// Admin proactive create + attachment upload + reply
	var adminBody bytes.Buffer
	mw2 := multipart.NewWriter(&adminBody)
	fw2, err := mw2.CreateFormFile("file", "admin.png")
	require.NoError(t, err)
	_, err = fw2.Write(pngBytes)
	require.NoError(t, err)
	require.NoError(t, mw2.Close())

	req = httptest.NewRequest(http.MethodPost, "/api/v1/admin/tickets/attachments", &adminBody)
	req.Header.Set("Content-Type", mw2.FormDataContentType())
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	require.Equal(t, http.StatusCreated, w.Code)

	payload, _ := json.Marshal(map[string]any{
		"user_id":        10,
		"subject":        "",
		"content":        "Proactive notice",
		"attachment_ids": []int64{12},
	})
	req = httptest.NewRequest(http.MethodPost, "/api/v1/admin/tickets", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	require.Equal(t, http.StatusCreated, w.Code)
	require.Contains(t, w.Body.String(), `"id":77`)

	// Admin reply with attachment_ids
	replyPayload, _ := json.Marshal(map[string]any{
		"content":        "",
		"attachment_ids": []int64{12},
	})
	req = httptest.NewRequest(http.MethodPost, "/api/v1/admin/tickets/77/replies", bytes.NewReader(replyPayload))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)

	// Removed legacy routes & subsite stubs must not exist (404)
	for _, removed := range []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/api/v1/user/subsite-application"},
		{http.MethodGet, "/api/v1/subsite-admin/overview"},
		{http.MethodPost, "/api/v1/admin/tickets/1/internal-notes"},
		{http.MethodPut, "/api/v1/admin/tickets/1/tags"},
	} {
		w = httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(removed.method, removed.path, nil))
		require.Equal(t, http.StatusNotFound, w.Code, "expected 404 for removed route %s %s", removed.method, removed.path)
	}
}

func makeTestPNG(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	img.Set(0, 0, color.RGBA{R: 10, G: 20, B: 30, A: 255})
	require.NoError(t, png.Encode(&buf, img))
	return buf.Bytes()
}
