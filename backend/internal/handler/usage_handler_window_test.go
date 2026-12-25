package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/usagestats"
	middleware2 "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type usageWindowCall struct {
	start, end time.Time
	filters    usagestats.UsageLogFilters
}

type usageWindowRepo struct {
	userUsageRepoCapture
	trend, models, groups usageWindowCall
}

func (r *usageWindowRepo) GetUsageTrendWithUsageFilters(_ context.Context, start, end time.Time, _ string, filters usagestats.UsageLogFilters) ([]usagestats.TrendDataPoint, error) {
	r.trend = usageWindowCall{start, end, filters}
	return nil, nil
}

func (r *usageWindowRepo) GetModelStatsWithUsageFiltersBySource(_ context.Context, start, end time.Time, filters usagestats.UsageLogFilters, _ string) ([]usagestats.ModelStat, error) {
	r.models = usageWindowCall{start, end, filters}
	return nil, nil
}

func (r *usageWindowRepo) GetGroupStatsWithUsageFilters(_ context.Context, start, end time.Time, filters usagestats.UsageLogFilters) ([]usagestats.GroupStat, error) {
	r.groups = usageWindowCall{start, end, filters}
	return nil, nil
}

func newUsageWindowRouter(repo *usageWindowRepo) *gin.Engine {
	gin.SetMode(gin.TestMode)
	keys := &dailyUsageAPIKeyRepoStub{keys: map[int64]*service.APIKey{
		7: {ID: 7, UserID: 42},
		8: {ID: 8, UserID: 99},
	}}
	h := NewUsageHandler(service.NewUsageService(repo, nil, nil, nil), service.NewAPIKeyService(keys, nil, nil, nil, nil, nil, nil), nil, nil, nil)
	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set(string(middleware2.ContextKeyUser), middleware2.AuthSubject{UserID: 42})
	})
	router.GET("/usage", h.List)
	router.GET("/usage/dashboard/snapshot-v2", h.DashboardSnapshotV2)
	return router
}

func TestUserUsageWindow24h(t *testing.T) {
	for _, path := range []string{"/usage", "/usage/dashboard/snapshot-v2"} {
		t.Run(path, func(t *testing.T) {
			repo := &usageWindowRepo{}
			router := newUsageWindowRouter(repo)
			req := httptest.NewRequest(http.MethodGet, path+"?window=24h&timezone=Asia/Shanghai&api_key_id=7&group_id=9&model=test&billing_mode=token&include_group_stats=true&granularity=hour", nil)
			rec := httptest.NewRecorder()
			before := time.Now()
			router.ServeHTTP(rec, req)
			after := time.Now()
			require.Equal(t, http.StatusOK, rec.Code)
			require.Contains(t, rec.Header().Get("Cache-Control"), "no-store")

			filters := repo.listFilters
			if path != "/usage" {
				filters = repo.trend.filters
				require.Equal(t, repo.trend, repo.models)
				require.Equal(t, repo.trend, repo.groups)
				require.Equal(t, &repo.trend.start, filters.StartTime)
				require.Equal(t, &repo.trend.end, filters.EndTime)
				var body struct {
					Data struct {
						Start string `json:"start_date"`
						End   string `json:"end_date"`
					} `json:"data"`
				}
				require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
				require.Equal(t, repo.trend.start.Format(time.DateOnly), body.Data.Start)
				require.Equal(t, repo.trend.end.Format(time.DateOnly), body.Data.End)
			}
			require.Equal(t, int64(42), filters.UserID)
			require.Equal(t, int64(7), filters.APIKeyID)
			require.Equal(t, int64(9), filters.GroupID)
			require.Equal(t, "test", filters.Model)
			require.Equal(t, usagestats.ModelSourceRequested, filters.ModelFilterSource)
			require.Equal(t, "token", filters.BillingMode)
			require.NotNil(t, filters.StartTime)
			require.NotNil(t, filters.EndTime)
			require.Equal(t, "Asia/Shanghai", filters.EndTime.Location().String())
			require.WithinRange(t, *filters.EndTime, before, after)
			require.Equal(t, filters.EndTime.Add(-24*time.Hour), *filters.StartTime)
		})
	}
}

func TestUserUsageWindowRejectsInvalidQueries(t *testing.T) {
	for _, path := range []string{"/usage", "/usage/dashboard/snapshot-v2"} {
		repo := &usageWindowRepo{}
		router := newUsageWindowRouter(repo)
		for query, status := range map[string]int{
			"window=7d":                        http.StatusBadRequest,
			"window=":                          http.StatusBadRequest,
			"window=24h&window=48h":            http.StatusBadRequest,
			"window=24h&start_date=2026-03-08": http.StatusBadRequest,
			"window=24h&end_date=2026-03-08":   http.StatusBadRequest,
			"window=24h&api_key_id=8":          http.StatusForbidden,
		} {
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path+"?"+query, nil))
			require.Equal(t, status, rec.Code, "%s?%s", path, query)
		}
		require.Zero(t, repo.listFilters)
		require.Zero(t, repo.trend)
	}
}

func TestUserUsageWindowCalendarRegression(t *testing.T) {
	repo := &usageWindowRepo{}
	router := newUsageWindowRouter(repo)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/usage", nil))
	require.Equal(t, http.StatusOK, rec.Code)
	require.Nil(t, repo.listFilters.StartTime)
	require.Nil(t, repo.listFilters.EndTime)

	// The local calendar day is only 23 hours at the start of daylight saving time.
	query := "?start_date=2026-03-08&end_date=2026-03-08&timezone=America/New_York"
	for _, path := range []string{"/usage", "/usage/dashboard/snapshot-v2"} {
		rec = httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path+query, nil))
		require.Equal(t, http.StatusOK, rec.Code)
	}
	require.Equal(t, "2026-03-08T00:00:00-05:00", repo.trend.start.Format(time.RFC3339))
	require.Equal(t, "2026-03-09T00:00:00-04:00", repo.trend.end.Format(time.RFC3339))
	require.Equal(t, &repo.trend.start, repo.listFilters.StartTime)
	require.Equal(t, &repo.trend.end, repo.listFilters.EndTime)
	require.Contains(t, rec.Body.String(), `"end_date":"2026-03-08"`)
}
