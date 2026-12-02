package migrations

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTeamManagementMigrationContract(t *testing.T) {
	content, err := FS.ReadFile("254_team_management.sql")
	require.NoError(t, err)
	sql := strings.Join(strings.Fields(string(content)), " ")
	for _, fragment := range []string{
		"CREATE TABLE IF NOT EXISTS teams",
		"CREATE TABLE IF NOT EXISTS team_members",
		"CREATE TABLE IF NOT EXISTS team_invitations",
		"CREATE TABLE IF NOT EXISTS team_wallet_ledger",
		"CREATE TABLE IF NOT EXISTS team_api_keys",
		"CHECK (status IN ('active', 'disabled', 'suspended', 'dissolved'))",
		"CHECK (role IN ('owner', 'admin', 'member'))",
		"CHECK (invite_type IN ('direct', 'link'))",
		"CHECK (status IN ('pending', 'accepted', 'declined', 'revoked', 'expired'))",
		"UNIQUE (team_id, user_id)",
		"token VARCHAR(128) NOT NULL UNIQUE",
		"team_wallet_ledger_ref_idx",
		"PRIMARY KEY (team_id, api_key_id)",
	} {
		require.Contains(t, sql, fragment)
	}
}
