//go:build unit

package service

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLeaderboardRewardRefreshCheckSQLAcceptsV2AndV3Markers(t *testing.T) {
	require.Contains(t, leaderboardRewardRefreshCheckSQL, "'tokens-v2:Asia/Shanghai'")
	require.Contains(t, leaderboardRewardRefreshCheckSQL, "'tokens-v3:Asia/Shanghai'")
	require.Contains(t, leaderboardRewardRefreshCheckSQL, "message IN")
}

func TestNormalizeLeaderboardRewardRatePercent(t *testing.T) {
	rate, err := normalizeLeaderboardRewardRatePercent("10")
	require.NoError(t, err)
	require.Equal(t, "10.00", rate)

	rate, err = normalizeLeaderboardRewardRatePercent("12.5")
	require.NoError(t, err)
	require.Equal(t, "12.50", rate)

	_, err = normalizeLeaderboardRewardRatePercent("0")
	require.Error(t, err)
	_, err = normalizeLeaderboardRewardRatePercent("100.01")
	require.Error(t, err)
}
