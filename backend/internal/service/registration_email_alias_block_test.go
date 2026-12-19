//go:build unit

package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRegistrationEmailAliasBlock(t *testing.T) {
	ctx := context.Background()
	repo := &userRepoStub{nextID: 9}
	svc := newAuthService(repo, map[string]string{
		SettingKeyRegistrationEnabled:                "true",
		SettingKeyRegistrationEmailAliasBlockEnabled: "true",
		SettingKeyRegistrationEmailSuffixWhitelist:   `["@gmail.com","@qq.com","@163.com"]`,
	}, nil, nil)
	public, err := svc.settingService.GetPublicSettings(ctx)
	require.NoError(t, err)
	require.True(t, public.RegistrationEmailAliasBlockEnabled)
	for _, email := range []string{"user+tag@qq.com", "f.oo@GMAIL.COM", "first.last@googlemail.com", "name@163.com."} {
		t.Run(email, func(t *testing.T) {
			_, _, err := svc.Register(ctx, email, "password")
			require.ErrorIs(t, err, ErrRegistrationEmailAlias)
			require.ErrorIs(t, svc.SendVerifyCode(ctx, email), ErrRegistrationEmailAlias)
			_, err = svc.SendVerifyCodeAsync(ctx, email)
			require.ErrorIs(t, err, ErrRegistrationEmailAlias)
		})
	}
	_, err = svc.createEmailOAuthUser(ctx, "fi.rst@gmail.com", "", "google", "", "")
	require.ErrorIs(t, err, ErrRegistrationEmailAlias)
	require.Empty(t, repo.created)
	require.NoError(t, svc.validateRegistrationEmailQuota(ctx, "user@gmail.com"))
	require.Error(t, svc.validateRegistrationEmailQuota(ctx, "user@example.org"))
	_, user, err := svc.Register(ctx, "first.last@163.com", "password")
	require.NoError(t, err)
	require.Equal(t, "first.last@163.com", user.Email)
}

func TestRegistrationEmailAliasBlockOptIn(t *testing.T) {
	for _, setting := range []string{"", "false"} {
		values := map[string]string{SettingKeyRegistrationEnabled: "true"}
		if setting != "" {
			values[SettingKeyRegistrationEmailAliasBlockEnabled] = setting
		}
		svc := newAuthService(&userRepoStub{nextID: 9}, values, nil, nil)
		_, user, err := svc.Register(context.Background(), "first.last+tag@gmail.com", "password")
		require.NoError(t, err)
		require.Equal(t, "first.last+tag@gmail.com", user.Email)
	}
}
