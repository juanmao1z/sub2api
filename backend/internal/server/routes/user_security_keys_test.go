//go:build unit

package routes

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/handler"
	"github.com/Wei-Shaw/sub2api/internal/handler/dto"
	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type userRouteUserRepoStub struct {
	user *service.User
}

func (s *userRouteUserRepoStub) Create(context.Context, *service.User) error { return nil }
func (s *userRouteUserRepoStub) CreateWithEmailAliasGuard(context.Context, *service.User) error {
	return nil
}
func (s *userRouteUserRepoStub) GetByID(context.Context, int64) (*service.User, error) {
	clone := *s.user
	return &clone, nil
}
func (s *userRouteUserRepoStub) GetByEmail(context.Context, string) (*service.User, error) {
	return nil, service.ErrUserNotFound
}
func (s *userRouteUserRepoStub) GetFirstAdmin(context.Context) (*service.User, error) {
	return nil, service.ErrUserNotFound
}
func (s *userRouteUserRepoStub) Update(context.Context, *service.User, service.UserUpdateFields) error {
	return nil
}
func (s *userRouteUserRepoStub) Delete(context.Context, int64) error { return nil }
func (s *userRouteUserRepoStub) GetUserAvatar(context.Context, int64) (*service.UserAvatar, error) {
	return nil, nil
}
func (s *userRouteUserRepoStub) UpsertUserAvatar(context.Context, int64, service.UpsertUserAvatarInput) (*service.UserAvatar, error) {
	return nil, nil
}
func (s *userRouteUserRepoStub) DeleteUserAvatar(context.Context, int64) error { return nil }
func (s *userRouteUserRepoStub) List(context.Context, pagination.PaginationParams) ([]service.User, *pagination.PaginationResult, error) {
	return nil, nil, nil
}
func (s *userRouteUserRepoStub) ListWithFilters(context.Context, pagination.PaginationParams, service.UserListFilters) ([]service.User, *pagination.PaginationResult, error) {
	return nil, nil, nil
}
func (s *userRouteUserRepoStub) UpdateBalance(context.Context, int64, float64) error { return nil }
func (s *userRouteUserRepoStub) DeductBalance(context.Context, int64, float64) error { return nil }
func (s *userRouteUserRepoStub) UpdateConcurrency(context.Context, int64, int) error { return nil }
func (s *userRouteUserRepoStub) BatchSetConcurrency(context.Context, []int64, int) (int, error) {
	return 0, nil
}
func (s *userRouteUserRepoStub) AdjustBalance(context.Context, int64, float64) (service.BalanceChange, error) {
	return service.BalanceChange{}, nil
}
func (s *userRouteUserRepoStub) SetBalance(context.Context, int64, float64) (service.BalanceChange, error) {
	return service.BalanceChange{}, nil
}
func (s *userRouteUserRepoStub) BatchAddConcurrency(context.Context, []int64, int) (int, error) {
	return 0, nil
}
func (s *userRouteUserRepoStub) BatchUpdateLimits(context.Context, []int64, *int, *int) (int, error) {
	return 0, nil
}
func (s *userRouteUserRepoStub) ExistsByEmail(context.Context, string) (bool, error) {
	return false, nil
}
func (s *userRouteUserRepoStub) ExistsByEmailAlias(context.Context, string) (bool, error) {
	return false, nil
}
func (s *userRouteUserRepoStub) RemoveGroupFromAllowedGroups(context.Context, int64) (int64, error) {
	return 0, nil
}
func (s *userRouteUserRepoStub) AddGroupToAllowedGroups(context.Context, int64, int64) error {
	return nil
}
func (s *userRouteUserRepoStub) GetLatestUsedAtByUserIDs(context.Context, []int64) (map[int64]*time.Time, error) {
	return map[int64]*time.Time{}, nil
}
func (s *userRouteUserRepoStub) GetLatestUsedAtByUserID(context.Context, int64) (*time.Time, error) {
	return nil, nil
}
func (s *userRouteUserRepoStub) UpdateUserLastActiveAt(context.Context, int64, time.Time) error {
	return nil
}
func (s *userRouteUserRepoStub) RemoveGroupFromUserAllowedGroups(context.Context, int64, int64) error {
	return nil
}
func (s *userRouteUserRepoStub) ListUserAuthIdentities(context.Context, int64) ([]service.UserAuthIdentityRecord, error) {
	return nil, nil
}
func (s *userRouteUserRepoStub) UnbindUserAuthProvider(context.Context, int64, string) error {
	return nil
}
func (s *userRouteUserRepoStub) UpdateTotpSecret(context.Context, int64, *string) error { return nil }
func (s *userRouteUserRepoStub) EnableTotp(context.Context, int64) error                { return nil }
func (s *userRouteUserRepoStub) DisableTotp(context.Context, int64) error               { return nil }
func (s *userRouteUserRepoStub) GetByIDIncludeDeleted(ctx context.Context, id int64) (*service.User, error) {
	return s.GetByID(ctx, id)
}

type userRouteAPIKeyRepoStub struct {
	key *service.APIKey
}

func (s *userRouteAPIKeyRepoStub) Create(context.Context, *service.APIKey) error { return nil }
func (s *userRouteAPIKeyRepoStub) GetByID(_ context.Context, id int64) (*service.APIKey, error) {
	if s.key == nil || s.key.ID != id {
		return nil, service.ErrAPIKeyNotFound
	}
	clone := *s.key
	return &clone, nil
}
func (s *userRouteAPIKeyRepoStub) GetKeyAndOwnerID(context.Context, int64) (string, int64, error) {
	return "", 0, service.ErrAPIKeyNotFound
}
func (s *userRouteAPIKeyRepoStub) GetByKey(context.Context, string) (*service.APIKey, error) {
	return nil, service.ErrAPIKeyNotFound
}
func (s *userRouteAPIKeyRepoStub) GetByKeyForAuth(context.Context, string) (*service.APIKey, error) {
	return nil, service.ErrAPIKeyNotFound
}
func (s *userRouteAPIKeyRepoStub) Update(_ context.Context, key *service.APIKey, _ service.APIKeyUpdateFields) error {
	clone := *key
	s.key = &clone
	return nil
}
func (s *userRouteAPIKeyRepoStub) Delete(context.Context, int64) error          { return nil }
func (s *userRouteAPIKeyRepoStub) DeleteWithAudit(context.Context, int64) error { return nil }
func (s *userRouteAPIKeyRepoStub) ListByUserID(context.Context, int64, pagination.PaginationParams, service.APIKeyListFilters) ([]service.APIKey, *pagination.PaginationResult, error) {
	return nil, nil, nil
}
func (s *userRouteAPIKeyRepoStub) VerifyOwnership(context.Context, int64, []int64) ([]int64, error) {
	return nil, nil
}
func (s *userRouteAPIKeyRepoStub) CountByUserID(context.Context, int64) (int64, error) { return 0, nil }
func (s *userRouteAPIKeyRepoStub) ExistsByKey(context.Context, string) (bool, error)  { return false, nil }
func (s *userRouteAPIKeyRepoStub) ListByGroupID(context.Context, int64, pagination.PaginationParams) ([]service.APIKey, *pagination.PaginationResult, error) {
	return nil, nil, nil
}
func (s *userRouteAPIKeyRepoStub) SearchAPIKeys(context.Context, int64, string, int) ([]service.APIKey, error) {
	return nil, nil
}
func (s *userRouteAPIKeyRepoStub) ClearGroupIDByGroupID(context.Context, int64) (int64, error) {
	return 0, nil
}
func (s *userRouteAPIKeyRepoStub) UpdateGroupIDByUserAndGroup(context.Context, int64, int64, int64) (int64, error) {
	return 0, nil
}
func (s *userRouteAPIKeyRepoStub) CountByGroupID(context.Context, int64) (int64, error) { return 0, nil }
func (s *userRouteAPIKeyRepoStub) ListKeysByUserID(context.Context, int64) ([]string, error) {
	return nil, nil
}
func (s *userRouteAPIKeyRepoStub) ListKeysByGroupID(context.Context, int64) ([]string, error) {
	return nil, nil
}
func (s *userRouteAPIKeyRepoStub) IncrementQuotaUsed(context.Context, int64, float64) (float64, error) {
	return 0, nil
}
func (s *userRouteAPIKeyRepoStub) UpdateLastUsed(context.Context, int64, time.Time) error { return nil }
func (s *userRouteAPIKeyRepoStub) IncrementRateLimitUsage(context.Context, int64, float64) error {
	return nil
}
func (s *userRouteAPIKeyRepoStub) ResetRateLimitWindows(context.Context, int64) error { return nil }
func (s *userRouteAPIKeyRepoStub) GetRateLimitData(context.Context, int64) (*service.APIKeyRateLimitData, error) {
	return nil, nil
}

func TestUserRoutes_SecurityVerificationFactorsAndKeyRotation(t *testing.T) {
	gin.SetMode(gin.TestMode)

	userRepo := &userRouteUserRepoStub{
		user: &service.User{
			ID:           7,
			Email:        "canvas@example.com",
			PasswordHash: "hashed",
			TotpEnabled:  true,
			Status:       service.StatusActive,
		},
	}
	apiKeyRepo := &userRouteAPIKeyRepoStub{
		key: &service.APIKey{
			ID:     15,
			UserID: 7,
			Key:    "sk-old-canvas-key",
			Name:   "Infinite Canvas",
			Status: service.StatusActive,
		},
	}

	userSvc := service.NewUserService(userRepo, nil, nil, nil)
	apiKeySvc := service.NewAPIKeyService(apiKeyRepo, userRepo, nil, nil, nil, nil, &config.Config{})

	r := gin.New()
	jwtAuth := middleware.JWTAuthMiddleware(func(c *gin.Context) {
		c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: 7})
		c.Set(string(middleware.ContextKeyUserRole), service.RoleUser)
		c.Next()
	})
	auditLog := middleware.AuditLogMiddleware(func(c *gin.Context) { c.Next() })

	RegisterUserRoutes(r.Group("/api/v1"), &handler.Handlers{
		User:   handler.NewUserHandler(userSvc, nil, nil, nil, nil, nil),
		APIKey: handler.NewAPIKeyHandler(apiKeySvc),
	}, jwtAuth, auditLog, nil, nil)

	// 1. GET /api/v1/user/security/verification-factors must not 404
	w1 := httptest.NewRecorder()
	r.ServeHTTP(w1, httptest.NewRequest(http.MethodGet, "/api/v1/user/security/verification-factors", nil))
	require.Equal(t, http.StatusOK, w1.Code)

	var vfResp struct {
		Code int                                         `json:"code"`
		Data handler.SecurityVerificationFactorsResponse `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w1.Body.Bytes(), &vfResp))
	require.Equal(t, []string{"totp", "password"}, vfResp.Data.AvailableMethods)
	require.False(t, vfResp.Data.Required)

	// 2. PUT /api/v1/keys/:id with regenerate_key:true rotates key
	w2 := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPut, "/api/v1/keys/15", bytes.NewBufferString(`{"regenerate_key":true}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w2, req)
	require.Equal(t, http.StatusOK, w2.Code)

	var keyResp struct {
		Code int        `json:"code"`
		Data dto.APIKey `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w2.Body.Bytes(), &keyResp))
	require.NotEmpty(t, keyResp.Data.Key)
	require.NotEqual(t, "sk-old-canvas-key", keyResp.Data.Key)
}
