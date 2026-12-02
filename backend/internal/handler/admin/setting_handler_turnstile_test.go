package admin

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func putAdminSettingsForTurnstileTest(t *testing.T, handler *SettingHandler, body map[string]any) *httptest.ResponseRecorder {
	t.Helper()
	rawBody, err := json.Marshal(body)
	require.NoError(t, err)

	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodPut, "/api/v1/admin/settings", bytes.NewReader(rawBody))
	c.Request.Header.Set("Content-Type", "application/json")
	handler.UpdateSettings(c)
	return rec
}

func TestSettingHandler_UpdateSettings_TurnstilePartialEnablePreservesStoredSiteKey(t *testing.T) {
	gin.SetMode(gin.TestMode)
	const storedSiteKey = "0x4AAAAAADWySWSlE9b3GUUR"
	const storedSecretKey = "0x4AAAAAADWySecretKey123456789012345"

	repo := &settingHandlerRepoStub{
		values: map[string]string{
			service.SettingKeyTurnstileEnabled:   "false",
			service.SettingKeyTurnstileSiteKey:   storedSiteKey,
			service.SettingKeyTurnstileSecretKey: storedSecretKey,
		},
	}
	svc := service.NewSettingService(repo, &config.Config{Default: config.DefaultConfig{UserConcurrency: 5}})
	handler := NewSettingHandler(svc, nil, nil, nil, nil, nil, nil)

	rec := putAdminSettingsForTurnstileTest(t, handler, map[string]any{
		"turnstile_enabled": true,
	})

	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Equal(t, "true", repo.values[service.SettingKeyTurnstileEnabled])
	require.Equal(t, storedSiteKey, repo.values[service.SettingKeyTurnstileSiteKey])
	require.Equal(t, storedSecretKey, repo.values[service.SettingKeyTurnstileSecretKey])
}

func TestSettingHandler_UpdateSettings_TurnstileExplicitEmptySiteKeyRejected(t *testing.T) {
	gin.SetMode(gin.TestMode)
	const storedSiteKey = "0x4AAAAAADWySWSlE9b3GUUR"
	const storedSecretKey = "0x4AAAAAADWySecretKey123456789012345"

	t.Run("explicit empty site key while enabling turnstile", func(t *testing.T) {
		repo := &settingHandlerRepoStub{
			values: map[string]string{
				service.SettingKeyTurnstileEnabled:   "false",
				service.SettingKeyTurnstileSiteKey:   storedSiteKey,
				service.SettingKeyTurnstileSecretKey: storedSecretKey,
			},
		}
		svc := service.NewSettingService(repo, &config.Config{Default: config.DefaultConfig{UserConcurrency: 5}})
		handler := NewSettingHandler(svc, nil, nil, nil, nil, nil, nil)

		rec := putAdminSettingsForTurnstileTest(t, handler, map[string]any{
			"turnstile_enabled":  true,
			"turnstile_site_key": "",
		})

		require.Equal(t, http.StatusBadRequest, rec.Code)
		require.Contains(t, rec.Body.String(), "Turnstile Site Key is required when enabled")
	})

	t.Run("explicit empty site key while turnstile already enabled", func(t *testing.T) {
		repo := &settingHandlerRepoStub{
			values: map[string]string{
				service.SettingKeyTurnstileEnabled:   "true",
				service.SettingKeyTurnstileSiteKey:   storedSiteKey,
				service.SettingKeyTurnstileSecretKey: storedSecretKey,
			},
		}
		svc := service.NewSettingService(repo, &config.Config{Default: config.DefaultConfig{UserConcurrency: 5}})
		handler := NewSettingHandler(svc, nil, nil, nil, nil, nil, nil)

		rec := putAdminSettingsForTurnstileTest(t, handler, map[string]any{
			"turnstile_site_key": "",
		})

		require.Equal(t, http.StatusBadRequest, rec.Code)
		require.Contains(t, rec.Body.String(), "Turnstile Site Key is required when enabled")
	})
}

func TestSettingHandler_UpdateSettings_TurnstilePreservedOnUnrelatedPartialUpdate(t *testing.T) {
	gin.SetMode(gin.TestMode)
	const storedSiteKey = "0x4AAAAAADWySWSlE9b3GUUR"
	const storedSecretKey = "0x4AAAAAADWySecretKey123456789012345"

	repo := &settingHandlerRepoStub{
		values: map[string]string{
			service.SettingKeyTurnstileEnabled:   "true",
			service.SettingKeyTurnstileSiteKey:   storedSiteKey,
			service.SettingKeyTurnstileSecretKey: storedSecretKey,
		},
	}
	svc := service.NewSettingService(repo, &config.Config{Default: config.DefaultConfig{UserConcurrency: 5}})
	handler := NewSettingHandler(svc, nil, nil, nil, nil, nil, nil)

	rec := putAdminSettingsForTurnstileTest(t, handler, map[string]any{
		"site_name": "Zhouz API",
	})

	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Equal(t, "Zhouz API", repo.values[service.SettingKeySiteName])
	require.Equal(t, "true", repo.values[service.SettingKeyTurnstileEnabled])
	require.Equal(t, storedSiteKey, repo.values[service.SettingKeyTurnstileSiteKey])
	require.Equal(t, storedSecretKey, repo.values[service.SettingKeyTurnstileSecretKey])
}
