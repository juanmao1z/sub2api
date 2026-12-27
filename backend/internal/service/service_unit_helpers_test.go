//go:build unit

package service

import (
	"context"
	"maps"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/xai"
)

type resetAccountStub struct{ account *Account }

func (s resetAccountStub) GetByID(context.Context, int64) (*Account, error) { return s.account, nil }

type resetTokenStub struct{}

func (resetTokenStub) GetAccessToken(context.Context, *Account) (string, error) {
	return "synthetic-token", nil
}

func grokChatBridgeTestAccount(id int64) *Account {
	return &Account{
		ID:          id,
		Name:        "grok-cache-bridge",
		Platform:    PlatformGrok,
		Type:        AccountTypeOAuth,
		Status:      StatusActive,
		Schedulable: true,
		Concurrency: 1,
		Credentials: map[string]any{
			"access_token":  "access-token",
			"refresh_token": "refresh-token",
			"expires_at":    time.Now().Add(2 * time.Hour).UTC().Format(time.RFC3339),
			"base_url":      xai.DefaultCLIBaseURL,
		},
	}
}

type settingUpdateRepoStub struct {
	SettingRepository
	updates map[string]string
}

func (s *settingUpdateRepoStub) SetMultiple(_ context.Context, settings map[string]string) error {
	s.updates = maps.Clone(settings)
	return nil
}
