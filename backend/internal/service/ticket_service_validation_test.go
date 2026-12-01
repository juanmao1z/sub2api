package service

import (
	"bytes"
	"context"
	"encoding/binary"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"strings"
	"testing"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/stretchr/testify/require"
)

func TestValidateTicketStatusTransition(t *testing.T) {
	for _, tc := range []struct {
		name    string
		from    string
		to      string
		wantErr bool
	}{
		{name: "open to in progress", from: TicketStatusOpen, to: TicketStatusInProgress},
		{name: "waiting to resolved", from: TicketStatusWaitingUser, to: TicketStatusResolved},
		{name: "closed reopen", from: TicketStatusClosed, to: TicketStatusOpen},
		{name: "closed to resolved", from: TicketStatusClosed, to: TicketStatusResolved},
		{name: "resolved to waiting", from: TicketStatusResolved, to: TicketStatusWaitingUser},
		{name: "unknown status rejected", from: TicketStatusClosed, to: "unknown", wantErr: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.wantErr, ValidateTicketStatusTransition(tc.from, tc.to) != nil)
		})
	}
}

func TestTicketUpdateRoleRestrictions(t *testing.T) {
	repo := &ticketValidationRepository{}
	svc := NewTicketService(repo)

	_, err := svc.Update(context.Background(), 1, 10, false, TicketUpdateInput{Status: ticketPtrString(TicketStatusResolved)})
	require.Error(t, err)
	require.Equal(t, "TICKET_STATUS_FORBIDDEN", infraerrors.Reason(err))

	_, err = svc.Update(context.Background(), 1, 10, false, TicketUpdateInput{Status: ticketPtrString(TicketStatusClosed)})
	require.NoError(t, err)

	_, err = svc.Update(context.Background(), 1, 1, true, TicketUpdateInput{Status: ticketPtrString(TicketStatusWaitingUser)})
	require.NoError(t, err)
}

func TestTicketReplyValidationAndAttachments(t *testing.T) {
	repo := &ticketValidationRepository{}
	svc := NewTicketService(repo)

	_, err := svc.Reply(context.Background(), 1, 1, false, "reply", string(make([]rune, 101)), nil)
	require.Error(t, err)

	_, err = svc.Reply(context.Background(), 1, 1, false, "", "", nil)
	require.Error(t, err)
	require.Equal(t, "INVALID_MESSAGE", infraerrors.Reason(err))

	_, err = svc.Reply(context.Background(), 1, 1, false, "", "", []int64{0})
	require.Error(t, err)
	require.Equal(t, "INVALID_ATTACHMENT", infraerrors.Reason(err))

	_, err = svc.Reply(context.Background(), 1, 1, false, "", "", []int64{1, 2, 3, 4, 5})
	require.Error(t, err)
	require.Equal(t, "TOO_MANY_ATTACHMENTS", infraerrors.Reason(err))

	// Duplicate attachment IDs deduplicated cleanly; empty content allowed when attachments > 0.
	_, err = svc.Reply(context.Background(), 1, 1, false, "   ", "", []int64{7, 8, 7})
	require.NoError(t, err)
	require.Equal(t, []int64{7, 8}, repo.lastAddAttachments)
	require.Equal(t, "", repo.lastAddBody)
}

func TestTicketCreateOptionalContactAndImageOnly(t *testing.T) {
	repo := &ticketValidationRepository{}
	svc := NewTicketService(repo)

	_, err := svc.Create(context.Background(), 5, TicketCreateInput{
		Subject:       "Billing issue",
		Content:       "",
		Category:      TicketCategoryBilling,
		AttachmentIDs: []int64{11},
	})
	require.NoError(t, err)
	require.Equal(t, []int64{11}, repo.lastCreateInput.AttachmentIDs)
}

func TestTicketProactiveCreateValidation(t *testing.T) {
	repo := &ticketValidationRepository{}
	svc := NewTicketService(repo)

	_, err := svc.ProactiveCreate(context.Background(), 99, TicketProactiveCreateInput{
		UserID:  0,
		Content: "hello",
	})
	require.Error(t, err)
	require.Equal(t, "INVALID_USER", infraerrors.Reason(err))

	_, err = svc.ProactiveCreate(context.Background(), 99, TicketProactiveCreateInput{
		UserID: 42,
	})
	require.Error(t, err)
	require.Equal(t, "INVALID_MESSAGE", infraerrors.Reason(err))

	_, err = svc.ProactiveCreate(context.Background(), 99, TicketProactiveCreateInput{
		UserID:        42,
		AttachmentIDs: []int64{5},
	})
	require.NoError(t, err)
	require.Equal(t, "客服消息", repo.lastProactiveInput.Subject)

	longText := strings.Repeat("你", 50)
	_, err = svc.ProactiveCreate(context.Background(), 99, TicketProactiveCreateInput{
		UserID:  42,
		Content: longText,
	})
	require.NoError(t, err)
	require.Equal(t, strings.Repeat("你", 40), repo.lastProactiveInput.Subject)
}

func TestTicketUploadAttachmentValidation(t *testing.T) {
	repo := &ticketValidationRepository{}
	svc := NewTicketService(repo)

	for _, tc := range []struct {
		name     string
		fileName string
		data     []byte
		wantMime string
		wantW    int
		wantH    int
	}{
		{name: "png", fileName: `C:\fakepath\shot.png`, data: encodePNG(t, 12, 8), wantMime: "image/png", wantW: 12, wantH: 8},
		{name: "jpeg", fileName: "photo.jpg", data: encodeJPEG(t, 16, 10), wantMime: "image/jpeg", wantW: 16, wantH: 10},
		{name: "gif", fileName: "anim.gif", data: encodeGIF(t, 6, 9), wantMime: "image/gif", wantW: 6, wantH: 9},
		{name: "webp vp8l", fileName: "lossless.webp", data: makeVP8LWebP(24, 18), wantMime: "image/webp", wantW: 24, wantH: 18},
		{name: "webp vp8", fileName: "lossy.webp", data: makeVP8WebP(32, 20), wantMime: "image/webp", wantW: 32, wantH: 20},
		{name: "webp vp8x", fileName: "extended.webp", data: makeVP8XWebP(40, 30), wantMime: "image/webp", wantW: 40, wantH: 30},
	} {
		t.Run(tc.name, func(t *testing.T) {
			att, err := svc.UploadAttachment(context.Background(), 7, false, tc.fileName, tc.data)
			require.NoError(t, err)
			require.Equal(t, tc.wantMime, att.MimeType)
			require.Equal(t, tc.wantW, att.Width)
			require.Equal(t, tc.wantH, att.Height)
			require.NotContains(t, att.FileName, "\\")
		})
	}

	_, err := svc.UploadAttachment(context.Background(), 7, false, "evil.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg"></svg>`))
	require.Error(t, err)
	require.Equal(t, "INVALID_IMAGE", infraerrors.Reason(err))

	_, err = svc.UploadAttachment(context.Background(), 7, false, "page.html", []byte(`<html><body>hi</body></html>`))
	require.Error(t, err)
	require.Equal(t, "INVALID_IMAGE", infraerrors.Reason(err))

	_, err = svc.UploadAttachment(context.Background(), 7, false, "empty.png", nil)
	require.Error(t, err)
	require.Equal(t, "INVALID_IMAGE", infraerrors.Reason(err))

	oversize := make([]byte, MaxTicketAttachmentBytes+1)
	_, err = svc.UploadAttachment(context.Background(), 7, false, "big.png", oversize)
	require.Error(t, err)
	require.Equal(t, "IMAGE_TOO_LARGE", infraerrors.Reason(err))
}

func TestTicketGetAttachmentChecksVisibilityFirst(t *testing.T) {
	repo := &ticketValidationRepository{getTicketErr: infraerrors.NotFound("NOT_FOUND", "ticket not found")}
	svc := NewTicketService(repo)
	_, err := svc.GetAttachment(context.Background(), 99, 1, 10, false)
	require.Error(t, err)
	require.Equal(t, "NOT_FOUND", infraerrors.Reason(err))
	require.False(t, repo.getAttachmentCalled)
}

func ticketPtrString(s string) *string { return &s }

func encodePNG(t *testing.T, w, h int) []byte {
	t.Helper()
	var buf bytes.Buffer
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	img.Set(0, 0, color.RGBA{R: 255, A: 255})
	require.NoError(t, png.Encode(&buf, img))
	return buf.Bytes()
}

func encodeJPEG(t *testing.T, w, h int) []byte {
	t.Helper()
	var buf bytes.Buffer
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	require.NoError(t, jpeg.Encode(&buf, img, nil))
	return buf.Bytes()
}

func encodeGIF(t *testing.T, w, h int) []byte {
	t.Helper()
	var buf bytes.Buffer
	img := image.NewPaletted(image.Rect(0, 0, w, h), color.Palette{color.Black, color.White})
	require.NoError(t, gif.Encode(&buf, img, nil))
	return buf.Bytes()
}

func makeVP8LWebP(w, h int) []byte {
	payload := make([]byte, 5)
	payload[0] = 0x2f
	bits := uint32((w-1)&0x3fff) | (uint32((h-1)&0x3fff) << 14)
	binary.LittleEndian.PutUint32(payload[1:5], bits)
	return wrapWebPChunk("VP8L", payload)
}

func makeVP8WebP(w, h int) []byte {
	payload := make([]byte, 10)
	payload[3] = 0x9d
	payload[4] = 0x01
	payload[5] = 0x2a
	binary.LittleEndian.PutUint16(payload[6:8], uint16(w))
	binary.LittleEndian.PutUint16(payload[8:10], uint16(h))
	return wrapWebPChunk("VP8 ", payload)
}

func makeVP8XWebP(w, h int) []byte {
	payload := make([]byte, 10)
	wm1 := w - 1
	hm1 := h - 1
	payload[4] = byte(wm1)
	payload[5] = byte(wm1 >> 8)
	payload[6] = byte(wm1 >> 16)
	payload[7] = byte(hm1)
	payload[8] = byte(hm1 >> 8)
	payload[9] = byte(hm1 >> 16)
	return wrapWebPChunk("VP8X", payload)
}

func wrapWebPChunk(chunkID string, payload []byte) []byte {
	var buf bytes.Buffer
	buf.WriteString("RIFF")
	_ = binary.Write(&buf, binary.LittleEndian, uint32(4+8+len(payload)))
	buf.WriteString("WEBP")
	buf.WriteString(chunkID)
	_ = binary.Write(&buf, binary.LittleEndian, uint32(len(payload)))
	buf.Write(payload)
	if len(payload)%2 == 1 {
		buf.WriteByte(0)
	}
	return buf.Bytes()
}

type ticketValidationRepository struct {
	getTicketErr        error
	getAttachmentCalled bool
	lastAddBody         string
	lastAddAttachments  []int64
	lastCreateInput     TicketCreateInput
	lastProactiveInput  TicketProactiveCreateInput
}

func (r *ticketValidationRepository) CreateTicket(_ context.Context, _ int64, in TicketCreateInput) (Ticket, error) {
	r.lastCreateInput = in
	return Ticket{ID: 1}, nil
}
func (r *ticketValidationRepository) CreateProactiveTicket(_ context.Context, _ int64, in TicketProactiveCreateInput) (TicketDetail, error) {
	r.lastProactiveInput = in
	return TicketDetail{Ticket: Ticket{ID: 2, UserID: in.UserID, Subject: in.Subject}}, nil
}
func (*ticketValidationRepository) ListTickets(context.Context, int64, bool, TicketListFilter) (TicketPage, error) {
	return TicketPage{}, nil
}
func (*ticketValidationRepository) Stats(context.Context, int64, bool) (TicketStats, error) {
	return TicketStats{}, nil
}
func (r *ticketValidationRepository) GetTicket(context.Context, int64, int64, bool, int64) (TicketDetail, error) {
	if r.getTicketErr != nil {
		return TicketDetail{}, r.getTicketErr
	}
	return TicketDetail{Ticket: Ticket{ID: 1}}, nil
}
func (r *ticketValidationRepository) AddMessage(_ context.Context, _, _ int64, _, body, _ string, attachmentIDs []int64) (TicketDetail, error) {
	r.lastAddBody = body
	r.lastAddAttachments = attachmentIDs
	return TicketDetail{Ticket: Ticket{ID: 1}}, nil
}
func (*ticketValidationRepository) UpdateTicket(context.Context, int64, int64, bool, TicketUpdateInput) (TicketDetail, error) {
	return TicketDetail{Ticket: Ticket{ID: 1}}, nil
}
func (*ticketValidationRepository) MarkRead(context.Context, int64, int64, int64) error { return nil }
func (*ticketValidationRepository) CreateAttachment(_ context.Context, _ int64, _, fileName, mimeType string, sizeBytes int64, width, height int, _ []byte) (TicketAttachment, error) {
	return TicketAttachment{
		ID:        1,
		FileName:  fileName,
		MimeType:  mimeType,
		SizeBytes: sizeBytes,
		Width:     width,
		Height:    height,
		CreatedAt: time.Now(),
	}, nil
}
func (*ticketValidationRepository) DeletePendingAttachment(context.Context, int64, int64) error {
	return nil
}
func (r *ticketValidationRepository) GetAttachment(context.Context, int64, int64) (TicketAttachmentBlob, error) {
	r.getAttachmentCalled = true
	return TicketAttachmentBlob{}, nil
}
