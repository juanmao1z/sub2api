//go:build unit

package repository

import (
	"context"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestBuildTeamUsageWhere(t *testing.T) {
	start := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC)
	uid := int64(42)
	where, args := buildTeamUsageWhere(7, &start, &end, &uid, "gpt-5")
	require.Equal(t, "tak.team_id = $1 AND ul.created_at >= $2 AND ul.created_at < $3 AND ul.user_id = $4 AND ul.model = $5", where)
	require.Equal(t, []any{int64(7), start, end, int64(42), "gpt-5"}, args)
}

func TestTeamRepository_DepositToTeam_AtomicMove(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer func() { _ = db.Close() }()

	repo := NewTeamRepository(db)
	mock.ExpectBegin()
	mock.ExpectQuery(`SELECT l.id, l.team_id`).
		WithArgs(int64(10), "deposit", "dep_1").
		WillReturnRows(sqlmock.NewRows([]string{"id"}))
	mock.ExpectQuery(`SELECT status, balance, deleted_at FROM teams WHERE id = \$1 FOR UPDATE`).
		WithArgs(int64(10)).
		WillReturnRows(sqlmock.NewRows([]string{"status", "balance", "deleted_at"}).AddRow("active", 25.0, nil))
	mock.ExpectQuery(`SELECT balance FROM users WHERE id = \$1 AND deleted_at IS NULL FOR UPDATE`).
		WithArgs(int64(5)).
		WillReturnRows(sqlmock.NewRows([]string{"balance"}).AddRow(100.0))
	mock.ExpectExec(`UPDATE users SET balance = balance - \$1`).
		WithArgs(30.0, sqlmock.AnyArg(), int64(5)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`UPDATE teams SET balance = \$1`).
		WithArgs(55.0, sqlmock.AnyArg(), int64(10)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery(`INSERT INTO team_wallet_ledger`).
		WithArgs(int64(10), int64(5), "deposit", 30.0, 55.0, "dep_1", "topup", sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(99))
	mock.ExpectQuery(`SELECT COALESCE\(username, ''\), COALESCE\(email, ''\) FROM users`).
		WithArgs(int64(5)).
		WillReturnRows(sqlmock.NewRows([]string{"username", "email"}).AddRow("alice", "alice@example.com"))
	mock.ExpectCommit()

	entry, err := repo.DepositToTeam(context.Background(), 10, 5, 30.0, "dep_1", "topup")
	require.NoError(t, err)
	require.Equal(t, int64(99), entry.ID)
	require.Equal(t, "deposit", entry.Action)
	require.Equal(t, 55.0, entry.TeamBalanceAfter)
	require.Equal(t, "alice", entry.ActorUsername)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestTeamRepository_DepositToTeam_InsufficientUserBalance(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer func() { _ = db.Close() }()

	repo := NewTeamRepository(db)
	mock.ExpectBegin()
	mock.ExpectQuery(`SELECT l.id, l.team_id`).
		WithArgs(int64(10), "deposit", "dep_2").
		WillReturnRows(sqlmock.NewRows([]string{"id"}))
	mock.ExpectQuery(`SELECT status, balance, deleted_at FROM teams WHERE id = \$1 FOR UPDATE`).
		WithArgs(int64(10)).
		WillReturnRows(sqlmock.NewRows([]string{"status", "balance", "deleted_at"}).AddRow("active", 25.0, nil))
	mock.ExpectQuery(`SELECT balance FROM users WHERE id = \$1 AND deleted_at IS NULL FOR UPDATE`).
		WithArgs(int64(5)).
		WillReturnRows(sqlmock.NewRows([]string{"balance"}).AddRow(10.0))
	mock.ExpectRollback()

	_, err = repo.DepositToTeam(context.Background(), 10, 5, 30.0, "dep_2", "")
	require.ErrorIs(t, err, service.ErrTeamInsufficientFunds)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestTeamRepository_DissolveTeam_RefundsOwnerAndTombstonesKeys(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer func() { _ = db.Close() }()

	repo := NewTeamRepository(db)
	mock.ExpectBegin()
	mock.ExpectQuery(`SELECT owner_user_id, balance, deleted_at FROM teams WHERE id = \$1 FOR UPDATE`).
		WithArgs(int64(10)).
		WillReturnRows(sqlmock.NewRows([]string{"owner_user_id", "balance", "deleted_at"}).AddRow(int64(5), 42.5, nil))
	mock.ExpectExec(`UPDATE users SET balance = balance \+ \$1`).
		WithArgs(42.5, sqlmock.AnyArg(), int64(5)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`INSERT INTO team_wallet_ledger`).
		WithArgs(int64(10), int64(5), "dissolve_refund", -42.5, "Team dissolved balance refund", sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec(`UPDATE teams SET status = 'dissolved', balance = 0`).
		WithArgs(int64(10), sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`UPDATE team_invitations SET status = 'revoked'`).
		WithArgs(int64(10), sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery(`SELECT ak.id, ak.key FROM team_api_keys tak`).
		WithArgs(int64(10)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "key"}).AddRow(int64(77), "sk-secret123"))
	mock.ExpectExec(`UPDATE api_keys SET key = \$1, status = 'disabled', deleted_at = \$2`).
		WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), int64(77)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	res, secrets, err := repo.DissolveTeam(context.Background(), 10, 5)
	require.NoError(t, err)
	require.Equal(t, int64(10), res.TeamID)
	require.Equal(t, 42.5, res.RefundedAmount)
	require.Equal(t, []string{"sk-secret123"}, secrets)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestTeamRepository_AdminListUserTeams(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer func() { _ = db.Close() }()

	repo := NewTeamRepository(db)
	mock.ExpectQuery(`SELECT t.id, t.name, tm.role, tm.status, t.status`).
		WithArgs(int64(8)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "name", "role", "status", "team_status", "quota_used", "quota_limit", "balance"}).
			AddRow(int64(3), "Core", "admin", "active", "active", 12.5, 50.0, 120.0))

	items, err := repo.AdminListUserTeams(context.Background(), 8)
	require.NoError(t, err)
	require.Len(t, items, 1)
	require.Equal(t, int64(3), items[0].TeamID)
	require.Equal(t, "Core", items[0].TeamName)
	require.Equal(t, "admin", items[0].Role)
	require.Equal(t, 120.0, items[0].Balance)
	require.NoError(t, mock.ExpectationsWereMet())
}
