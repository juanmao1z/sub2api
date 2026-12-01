//go:build unit

package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/handler/dto"
	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	middleware2 "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type apiKeyHandlerRepoStub struct {
	key           *service.APIKey
	updatedFields []service.APIKeyUpdateFields
}

func (s *apiKeyHandlerRepoStub) Create(context.Context, *service.APIKey) error { return nil }
func (s *apiKeyHandlerRepoStub) GetByID(_ context.Context, id int64) (*service.APIKey, error) {
	if s.key == nil || s.key.ID != id {
		return nil, service.ErrAPIKeyNotFound
	}
	clone := *s.key
	return &clone, nil
}
func (s *apiKeyHandlerRepoStub) GetKeyAndOwnerID(context.Context, int64) (string, int64, error) {
	return "", 0, service.ErrAPIKeyNotFound
}
func (s *apiKeyHandlerRepoStub) GetByKey(context.Context, string) (*service.APIKey, error) {
	return nil, service.ErrAPIKeyNotFound
}
func (s *apiKeyHandlerRepoStub) GetByKeyForAuth(context.Context, string) (*service.APIKey, error) {
	return nil, service.ErrAPIKeyNotFound
}
func (s *apiKeyHandlerRepoStub) Update(_ context.Context, key *service.APIKey, fields service.APIKeyUpdateFields) error {
	s.updatedFields = append(s.updatedFields, fields)
	clone := *key
	clone.UpdatedAt = time.Now().UTC()
	s.key = &clone
	key.UpdatedAt = clone.UpdatedAt
	return nil
}
func (s *apiKeyHandlerRepoStub) Delete(context.Context, int64) error          { return nil }
func (s *apiKeyHandlerRepoStub) DeleteWithAudit(context.Context, int64) error { return nil }
func (s *apiKeyHandlerRepoStub) ListByUserID(context.Context, int64, pagination.PaginationParams, service.APIKeyListFilters) ([]service.APIKey, *pagination.PaginationResult, error) {
	return nil, nil, nil
}
func (s *apiKeyHandlerRepoStub) VerifyOwnership(context.Context, int64, []int64) ([]int64, error) {
	return nil, nil
}
func (s *apiKeyHandlerRepoStub) CountByUserID(context.Context, int64) (int64, error) { return 0, nil }
func (s *apiKeyHandlerRepoStub) ExistsByKey(context.Context, string) (bool, error)  { return false, nil }
func (s *apiKeyHandlerRepoStub) ListByGroupID(context.Context, int64, pagination.PaginationParams) ([]service.APIKey, *pagination.PaginationResult, error) {
	return nil, nil, nil
}
func (s *apiKeyHandlerRepoStub) SearchAPIKeys(context.Context, int64, string, int) ([]service.APIKey, error) {
	return nil, nil
}
func (s *apiKeyHandlerRepoStub) ClearGroupIDByGroupID(context.Context, int64) (int64, error) {
	return 0, nil
}
func (s *apiKeyHandlerRepoStub) UpdateGroupIDByUserAndGroup(context.Context, int64, int64, int64) (int64, error) {
	return 0, nil
}
func (s *apiKeyHandlerRepoStub) CountByGroupID(context.Context, int64) (int64, error) { return 0, nil }
func (s *apiKeyHandlerRepoStub) ListKeysByUserID(context.Context, int64) ([]string, error) {
	return nil, nil
}
func (s *apiKeyHandlerRepoStub) ListKeysByGroupID(context.Context, int64) ([]string, error) {
	return nil, nil
}
func (s *apiKeyHandlerRepoStub) IncrementQuotaUsed(context.Context, int64, float64) (float64, error) {
	return 0, nil
}
func (s *apiKeyHandlerRepoStub) UpdateLastUsed(context.Context, int64, time.Time) error { return nil }
func (s *apiKeyHandlerRepoStub) IncrementRateLimitUsage(context.Context, int64, float64) error {
	return nil
}
func (s *apiKeyHandlerRepoStub) ResetRateLimitWindows(context.Context, int64) error { return nil }
func (s *apiKeyHandlerRepoStub) GetRateLimitData(context.Context, int64) (*service.APIKeyRateLimitData, error) {
	return nil, nil
}

type apiKeyHandlerCacheStub struct {
	deletedAuthKeys []string
}

func (s *apiKeyHandlerCacheStub) GetCreateAttemptCount(context.Context, int64) (int, error) {
	return 0, nil
}
func (s *apiKeyHandlerCacheStub) IncrementCreateAttemptCount(context.Context, int64) error {
	return nil
}
func (s *apiKeyHandlerCacheStub) IncrementCreateCount(context.Context, int64, time.Duration) (int64, error) {
	return 0, nil
}
func (s *apiKeyHandlerCacheStub) IncrementDailyUsage(context.Context, string) error { return nil }
func (s *apiKeyHandlerCacheStub) SetDailyUsageExpiry(context.Context, string, time.Duration) error {
	return nil
}
func (s *apiKeyHandlerCacheStub) GetAuthCache(context.Context, string) (*service.APIKeyAuthCacheEntry, error) {
	return nil, nil
}
func (s *apiKeyHandlerCacheStub) SetAuthCache(context.Context, string, *service.APIKeyAuthCacheEntry, time.Duration) error {
	return nil
}
func (s *apiKeyHandlerCacheStub) DeleteAuthCache(_ context.Context, key string) error {
	s.deletedAuthKeys = append(s.deletedAuthKeys, key)
	return nil
}
func (s *apiKeyHandlerCacheStub) PublishAuthCacheInvalidation(context.Context, string) error {
	return nil
}
func (s *apiKeyHandlerCacheStub) SubscribeAuthCacheInvalidation(context.Context, func(string)) error {
	return nil
}

func TestAPIKeyHandler_Update_RegenerateKey(t *testing.T) {
	gin.SetMode(gin.TestMode)

	oldKey := "sk-original-secret-0001"
	repo := &apiKeyHandlerRepoStub{
		key: &service.APIKey{
			ID:     99,
			UserID: 7,
			Key:    oldKey,
			Name:   "canvas-key",
			Status: service.StatusActive,
		},
	}
	cache := &apiKeyHandlerCacheStub{}
	cfg := &config.Config{}
	cfg.Default.APIKeyPrefix = "sk-"
	svc := service.NewAPIKeyService(repo, nil, nil, nil, nil, cache, cfg)
	h := NewAPIKeyHandler(svc)

	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Params = gin.Params{{Key: "id", Value: "99"}}
	c.Request = httptest.NewRequest(http.MethodPut, "/api/v1/keys/99", bytes.NewBufferString(`{"regenerate_key":true}`))
	c.Request.Header.Set("Content-Type", "application/json")
	c.Set(string(middleware2.ContextKeyUser), middleware2.AuthSubject{UserID: 7})

	h.Update(c)

	require.Equal(t, http.StatusOK, recorder.Code)

	var resp struct {
		Code int        `json:"code"`
		Data dto.APIKey `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &resp))
	require.Equal(t, 0, resp.Code)
	require.Equal(t, int64(99), resp.Data.ID)
	require.NotEmpty(t, resp.Data.Key)
	require.NotEqual(t, oldKey, resp.Data.Key)
	require.True(t, strings.HasPrefix(resp.Data.Key, "sk-"))
	require.Equal(t, resp.Data.Key, repo.key.Key)
	require.Len(t, repo.updatedFields, 1)
	require.True(t, repo.updatedFields[0].Key)
	require.GreaterOrEqual(t, len(cache.deletedAuthKeys), 2)
}
