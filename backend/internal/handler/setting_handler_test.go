//go:build unit

package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/handler/dto"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type settingHandlerRepoStub struct {
	values map[string]string
}

func (s *settingHandlerRepoStub) Get(context.Context, string) (*service.Setting, error) {
	return nil, service.ErrSettingNotFound
}
func (s *settingHandlerRepoStub) GetValue(context.Context, string) (string, error) {
	return "", service.ErrSettingNotFound
}
func (s *settingHandlerRepoStub) Set(context.Context, string, string) error { return nil }
func (s *settingHandlerRepoStub) GetMultiple(_ context.Context, keys []string) (map[string]string, error) {
	out := make(map[string]string, len(keys))
	for _, k := range keys {
		if v, ok := s.values[k]; ok {
			out[k] = v
		}
	}
	return out, nil
}
func (s *settingHandlerRepoStub) SetMultiple(context.Context, map[string]string) error { return nil }
func (s *settingHandlerRepoStub) GetAll(context.Context) (map[string]string, error) {
	return map[string]string{}, nil
}
func (s *settingHandlerRepoStub) Delete(context.Context, string) error { return nil }

func jsonTagNames(t reflect.Type) []string {
	var names []string
	for i := 0; i < t.NumField(); i++ {
		tag := t.Field(i).Tag.Get("json")
		if tag == "" || tag == "-" {
			continue
		}
		name := strings.Split(tag, ",")[0]
		if name != "" {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	return names
}

func TestPublicSettingsAndInjectionPayloadJSONKeyParity(t *testing.T) {
	dtoKeys := jsonTagNames(reflect.TypeOf(dto.PublicSettings{}))
	injKeys := jsonTagNames(reflect.TypeOf(service.PublicSettingsInjectionPayload{}))
	require.Equal(t, dtoKeys, injKeys)
}

func TestSettingHandler_GetPublicSettings_IncludesV2419Fields(t *testing.T) {
	gin.SetMode(gin.TestMode)

	repo := &settingHandlerRepoStub{
		values: map[string]string{
			service.SettingKeyForceEmailOnThirdPartySignup: "true",
		},
	}
	svc := service.NewSettingService(repo, &config.Config{})
	h := NewSettingHandler(svc, "v2.4.19-test")

	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/settings/public", nil)

	h.GetPublicSettings(c)

	require.Equal(t, http.StatusOK, recorder.Code)

	var resp struct {
		Code int                `json:"code"`
		Data dto.PublicSettings `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &resp))
	require.Equal(t, 0, resp.Code)
	require.True(t, resp.Data.ForceEmailOnThirdPartySignup)
	require.Equal(t, "black", resp.Data.ThemePrimary)
	require.Equal(t, "neutral", resp.Data.ThemeNeutral)
	require.Equal(t, 0.5, resp.Data.ThemeRadius)
	require.Equal(t, "system", resp.Data.ThemeFont)
	require.Equal(t, "light", resp.Data.ThemeDefaultMode)
	require.False(t, resp.Data.CryptoEnabled)
	require.False(t, resp.Data.TeamsEnabled)
	require.False(t, resp.Data.SubsiteSelfApplyEnabled)
	require.False(t, resp.Data.RegistrationEmailAliasBlockEnabled)
	require.False(t, resp.Data.ServiceQuotaEnabled)
}
