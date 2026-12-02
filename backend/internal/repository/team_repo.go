package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/pkg/timezone"
	"github.com/Wei-Shaw/sub2api/internal/service"
)

type TeamRepository struct {
	db *sql.DB
}

func NewTeamRepository(db *sql.DB) *TeamRepository {
	return &TeamRepository{db: db}
}

func teamUsageWindowBounds() (time.Time, time.Time) {
	now := timezone.Now()
	dayStart := timezone.StartOfDay(now)
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	return dayStart, monthStart
}

func scanNullableFloat(ns sql.NullFloat64) *float64 {
	if !ns.Valid {
		return nil
	}
	v := ns.Float64
	return &v
}

func scanNullableTime(nt sql.NullTime) *time.Time {
	if !nt.Valid {
		return nil
	}
	v := nt.Time
	return &v
}

func scanNullableInt64(ni sql.NullInt64) *int64 {
	if !ni.Valid {
		return nil
	}
	v := ni.Int64
	return &v
}

func parseStringSliceJSON(raw sql.NullString) []string {
	if !raw.Valid || strings.TrimSpace(raw.String) == "" {
		return []string{}
	}
	var out []string
	if err := json.Unmarshal([]byte(raw.String), &out); err != nil || out == nil {
		return []string{}
	}
	return out
}

func marshalStringSliceJSON(items []string) any {
	if len(items) == 0 {
		return nil
	}
	b, err := json.Marshal(items)
	if err != nil {
		return nil
	}
	return string(b)
}

func invitationTokenPrefix(token string) string {
	if len(token) <= 10 {
		return token
	}
	return token[:10]
}

func (r *TeamRepository) ListUserTeams(ctx context.Context, userID int64) ([]service.TeamSummary, error) {
	dayStart, monthStart := teamUsageWindowBounds()
	rows, err := r.db.QueryContext(ctx, `
		SELECT
			t.id, t.name, t.description, t.owner_user_id, t.status,
			t.balance, t.frozen_balance, t.max_members, t.max_api_keys,
			t.daily_limit_usd, t.monthly_limit_usd, t.allow_member_key_creation,
			t.created_at, t.updated_at,
			tm.role, tm.status, tm.quota_limit, tm.quota_used,
			(SELECT COUNT(*) FROM team_members tm2 WHERE tm2.team_id = t.id) AS member_count,
			(SELECT COUNT(*) FROM team_api_keys tak JOIN api_keys ak ON ak.id = tak.api_key_id WHERE tak.team_id = t.id AND ak.deleted_at IS NULL) AS api_key_count,
			COALESCE((SELECT SUM(ul.actual_cost) FROM usage_logs ul JOIN team_api_keys tak ON tak.api_key_id = ul.api_key_id WHERE tak.team_id = t.id AND ul.created_at >= $2), 0) AS daily_usage_usd,
			COALESCE((SELECT SUM(ul.actual_cost) FROM usage_logs ul JOIN team_api_keys tak ON tak.api_key_id = ul.api_key_id WHERE tak.team_id = t.id AND ul.created_at >= $3), 0) AS monthly_usage_usd
		FROM teams t
		JOIN team_members tm ON tm.team_id = t.id
		WHERE tm.user_id = $1 AND t.deleted_at IS NULL
		ORDER BY t.created_at DESC, t.id DESC`,
		userID, dayStart, monthStart,
	)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	items := make([]service.TeamSummary, 0)
	for rows.Next() {
		var item service.TeamSummary
		var balance, frozenBalance float64
		var dailyLimit, monthlyLimit sql.NullFloat64
		if err := rows.Scan(
			&item.ID, &item.Name, &item.Description, &item.OwnerUserID, &item.Status,
			&balance, &frozenBalance, &item.MaxMembers, &item.MaxAPIKeys,
			&dailyLimit, &monthlyLimit, &item.AllowMemberKeyCreation,
			&item.CreatedAt, &item.UpdatedAt,
			&item.MyRole, &item.MyStatus, &item.MyQuotaLimit, &item.MyQuotaUsed,
			&item.MemberCount, &item.APIKeyCount,
			&item.DailyUsageUSD, &item.MonthlyUsageUSD,
		); err != nil {
			return nil, err
		}
		item.Balance = &balance
		item.FrozenBalance = &frozenBalance
		item.DailyLimitUSD = scanNullableFloat(dailyLimit)
		item.MonthlyLimitUSD = scanNullableFloat(monthlyLimit)
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *TeamRepository) CreateTeam(ctx context.Context, ownerUserID int64, in service.CreateTeamInput) (*service.TeamSummary, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	now := time.Now().UTC()
	var teamID int64
	err = tx.QueryRowContext(ctx, `
		INSERT INTO teams (
			name, description, owner_user_id, status, balance, frozen_balance,
			max_members, max_api_keys, daily_limit_usd, monthly_limit_usd,
			allow_member_key_creation, created_at, updated_at
		) VALUES ($1, $2, $3, 'active', 0, 0, $4, $5, $6, $7, $8, $9, $9)
		RETURNING id`,
		in.Name, in.Description, ownerUserID, *in.MaxMembers, *in.MaxAPIKeys,
		in.DailyLimitUSD, in.MonthlyLimitUSD, *in.AllowMemberKeyCreation, now,
	).Scan(&teamID)
	if err != nil {
		return nil, err
	}

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO team_members (team_id, user_id, role, status, quota_limit, quota_used, joined_at, updated_at)
		VALUES ($1, $2, 'owner', 'active', 0, 0, $3, $3)`,
		teamID, ownerUserID, now,
	); err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return r.GetTeamForUser(ctx, teamID, ownerUserID)
}

func (r *TeamRepository) GetTeamForUser(ctx context.Context, teamID, userID int64) (*service.TeamSummary, error) {
	dayStart, monthStart := teamUsageWindowBounds()
	var item service.TeamSummary
	var balance, frozenBalance float64
	var dailyLimit, monthlyLimit sql.NullFloat64
	err := r.db.QueryRowContext(ctx, `
		SELECT
			t.id, t.name, t.description, t.owner_user_id, t.status,
			t.balance, t.frozen_balance, t.max_members, t.max_api_keys,
			t.daily_limit_usd, t.monthly_limit_usd, t.allow_member_key_creation,
			t.created_at, t.updated_at,
			tm.role, tm.status, tm.quota_limit, tm.quota_used,
			(SELECT COUNT(*) FROM team_members tm2 WHERE tm2.team_id = t.id) AS member_count,
			(SELECT COUNT(*) FROM team_api_keys tak JOIN api_keys ak ON ak.id = tak.api_key_id WHERE tak.team_id = t.id AND ak.deleted_at IS NULL) AS api_key_count,
			COALESCE((SELECT SUM(ul.actual_cost) FROM usage_logs ul JOIN team_api_keys tak ON tak.api_key_id = ul.api_key_id WHERE tak.team_id = t.id AND ul.created_at >= $3), 0) AS daily_usage_usd,
			COALESCE((SELECT SUM(ul.actual_cost) FROM usage_logs ul JOIN team_api_keys tak ON tak.api_key_id = ul.api_key_id WHERE tak.team_id = t.id AND ul.created_at >= $4), 0) AS monthly_usage_usd
		FROM teams t
		JOIN team_members tm ON tm.team_id = t.id
		WHERE t.id = $1 AND tm.user_id = $2 AND t.deleted_at IS NULL`,
		teamID, userID, dayStart, monthStart,
	).Scan(
		&item.ID, &item.Name, &item.Description, &item.OwnerUserID, &item.Status,
		&balance, &frozenBalance, &item.MaxMembers, &item.MaxAPIKeys,
		&dailyLimit, &monthlyLimit, &item.AllowMemberKeyCreation,
		&item.CreatedAt, &item.UpdatedAt,
		&item.MyRole, &item.MyStatus, &item.MyQuotaLimit, &item.MyQuotaUsed,
		&item.MemberCount, &item.APIKeyCount,
		&item.DailyUsageUSD, &item.MonthlyUsageUSD,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, service.ErrTeamNotFound
		}
		return nil, err
	}
	item.Balance = &balance
	item.FrozenBalance = &frozenBalance
	item.DailyLimitUSD = scanNullableFloat(dailyLimit)
	item.MonthlyLimitUSD = scanNullableFloat(monthlyLimit)
	return &item, nil
}

func (r *TeamRepository) getTeamRow(ctx context.Context, teamID int64) (*service.Team, error) {
	dayStart, monthStart := teamUsageWindowBounds()
	var t service.Team
	var dailyLimit, monthlyLimit sql.NullFloat64
	var deletedAt sql.NullTime
	err := r.db.QueryRowContext(ctx, `
		SELECT
			t.id, t.name, t.description, t.owner_user_id, t.status,
			t.balance, t.frozen_balance, t.max_members, t.max_api_keys,
			t.daily_limit_usd, t.monthly_limit_usd, t.allow_member_key_creation,
			t.created_at, t.updated_at, t.deleted_at,
			COALESCE((SELECT SUM(ul.actual_cost) FROM usage_logs ul JOIN team_api_keys tak ON tak.api_key_id = ul.api_key_id WHERE tak.team_id = t.id AND ul.created_at >= $2), 0),
			COALESCE((SELECT SUM(ul.actual_cost) FROM usage_logs ul JOIN team_api_keys tak ON tak.api_key_id = ul.api_key_id WHERE tak.team_id = t.id AND ul.created_at >= $3), 0)
		FROM teams t
		WHERE t.id = $1`,
		teamID, dayStart, monthStart,
	).Scan(
		&t.ID, &t.Name, &t.Description, &t.OwnerUserID, &t.Status,
		&t.Balance, &t.FrozenBalance, &t.MaxMembers, &t.MaxAPIKeys,
		&dailyLimit, &monthlyLimit, &t.AllowMemberKeyCreation,
		&t.CreatedAt, &t.UpdatedAt, &deletedAt,
		&t.DailyUsageUSD, &t.MonthlyUsageUSD,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, service.ErrTeamNotFound
		}
		return nil, err
	}
	t.DailyLimitUSD = scanNullableFloat(dailyLimit)
	t.MonthlyLimitUSD = scanNullableFloat(monthlyLimit)
	t.DeletedAt = scanNullableTime(deletedAt)
	return &t, nil
}

func (r *TeamRepository) UpdateTeam(ctx context.Context, teamID int64, in service.UpdateTeamInput) (*service.Team, error) {
	sets := make([]string, 0, 10)
	args := make([]any, 0, 11)
	addSet := func(col string, val any) {
		args = append(args, val)
		sets = append(sets, fmt.Sprintf("%s = $%d", col, len(args)))
	}
	if in.Name != nil {
		addSet("name", *in.Name)
	}
	if in.Description != nil {
		addSet("description", *in.Description)
	}
	if in.Status != nil {
		addSet("status", *in.Status)
	}
	if in.MaxMembers != nil {
		addSet("max_members", *in.MaxMembers)
	}
	if in.MaxAPIKeys != nil {
		addSet("max_api_keys", *in.MaxAPIKeys)
	}
	if in.ClearDailyLimit {
		sets = append(sets, "daily_limit_usd = NULL")
	} else if in.DailyLimitUSD != nil {
		addSet("daily_limit_usd", *in.DailyLimitUSD)
	}
	if in.ClearMonthlyLimit {
		sets = append(sets, "monthly_limit_usd = NULL")
	} else if in.MonthlyLimitUSD != nil {
		addSet("monthly_limit_usd", *in.MonthlyLimitUSD)
	}
	if in.AllowMemberKeyCreation != nil {
		addSet("allow_member_key_creation", *in.AllowMemberKeyCreation)
	}
	if len(sets) > 0 {
		addSet("updated_at", time.Now().UTC())
		args = append(args, teamID)
		query := fmt.Sprintf(`UPDATE teams SET %s WHERE id = $%d AND deleted_at IS NULL`, strings.Join(sets, ", "), len(args))
		res, err := r.db.ExecContext(ctx, query, args...)
		if err != nil {
			return nil, err
		}
		affected, err := res.RowsAffected()
		if err != nil {
			return nil, err
		}
		if affected == 0 {
			existing, getErr := r.getTeamRow(ctx, teamID)
			if getErr != nil {
				return nil, getErr
			}
			if existing.DeletedAt != nil {
				return nil, service.ErrTeamDissolved
			}
			return nil, service.ErrTeamNotFound
		}
	}
	return r.getTeamRow(ctx, teamID)
}

func (r *TeamRepository) DissolveTeam(ctx context.Context, teamID, actorUserID int64) (*service.TeamDissolveResult, []string, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = tx.Rollback() }()

	var ownerID int64
	var balance float64
	var deletedAt sql.NullTime
	err = tx.QueryRowContext(ctx, `
		SELECT owner_user_id, balance, deleted_at
		FROM teams
		WHERE id = $1
		FOR UPDATE`, teamID,
	).Scan(&ownerID, &balance, &deletedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil, service.ErrTeamNotFound
		}
		return nil, nil, err
	}
	if deletedAt.Valid {
		return nil, nil, service.ErrTeamDissolved
	}

	now := time.Now().UTC()
	if balance > 0 {
		if _, err := tx.ExecContext(ctx, `
			UPDATE users SET balance = balance + $1, updated_at = $2
			WHERE id = $3 AND deleted_at IS NULL`,
			balance, now, ownerID,
		); err != nil {
			return nil, nil, err
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO team_wallet_ledger (team_id, actor_user_id, entry_type, amount, team_balance_after, ref_id, note, created_at)
			VALUES ($1, $2, $3, $4, 0, '', $5, $6)`,
			teamID, actorUserID, service.TeamLedgerActionDissolveRefund, -balance, "Team dissolved balance refund", now,
		); err != nil {
			return nil, nil, err
		}
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE teams
		SET status = 'dissolved', balance = 0, frozen_balance = 0, deleted_at = $2, updated_at = $2
		WHERE id = $1`, teamID, now,
	); err != nil {
		return nil, nil, err
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE team_invitations
		SET status = 'revoked', updated_at = $2
		WHERE team_id = $1 AND status = 'pending'`, teamID, now,
	); err != nil {
		return nil, nil, err
	}

	secrets, err := tombstoneTeamKeysTx(ctx, tx, teamID, nil, now)
	if err != nil {
		return nil, nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, nil, err
	}
	return &service.TeamDissolveResult{
		TeamID:         teamID,
		RefundedAmount: balance,
	}, secrets, nil
}

func tombstoneTeamKeysTx(ctx context.Context, tx *sql.Tx, teamID int64, creatorUserID *int64, now time.Time) ([]string, error) {
	query := `
		SELECT ak.id, ak.key
		FROM team_api_keys tak
		JOIN api_keys ak ON ak.id = tak.api_key_id
		WHERE tak.team_id = $1 AND ak.deleted_at IS NULL`
	args := []any{teamID}
	if creatorUserID != nil {
		query += ` AND tak.creator_user_id = $2`
		args = append(args, *creatorUserID)
	}
	rows, err := tx.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	type keyRef struct {
		id  int64
		key string
	}
	var refs []keyRef
	for rows.Next() {
		var ref keyRef
		if err := rows.Scan(&ref.id, &ref.key); err != nil {
			_ = rows.Close()
			return nil, err
		}
		refs = append(refs, ref)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return nil, err
	}
	_ = rows.Close()

	secrets := make([]string, 0, len(refs))
	for _, ref := range refs {
		tombstone := fmt.Sprintf("__deleted__%d__%d", ref.id, now.UnixNano())
		if _, err := tx.ExecContext(ctx, `
			UPDATE api_keys
			SET key = $1, status = 'disabled', deleted_at = $2, updated_at = $2
			WHERE id = $3 AND deleted_at IS NULL`,
			tombstone, now, ref.id,
		); err != nil {
			return nil, err
		}
		secrets = append(secrets, ref.key)
	}
	return secrets, nil
}

func (r *TeamRepository) findLedgerByRefTx(ctx context.Context, tx *sql.Tx, teamID int64, entryType, refID string) (*service.TeamWalletLedgerEntry, error) {
	if refID == "" {
		return nil, nil
	}
	var entry service.TeamWalletLedgerEntry
	err := tx.QueryRowContext(ctx, `
		SELECT l.id, l.team_id, l.actor_user_id, COALESCE(u.username, ''), COALESCE(u.email, ''),
			l.entry_type, l.amount, l.team_balance_after, l.ref_id, l.note, l.created_at
		FROM team_wallet_ledger l
		LEFT JOIN users u ON u.id = l.actor_user_id
		WHERE l.team_id = $1 AND l.entry_type = $2 AND l.ref_id = $3
		LIMIT 1`,
		teamID, entryType, refID,
	).Scan(
		&entry.ID, &entry.TeamID, &entry.ActorUserID, &entry.ActorUsername, &entry.ActorEmail,
		&entry.EntryType, &entry.Amount, &entry.TeamBalanceAfter, &entry.RefID, &entry.Note, &entry.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	entry.Action = entry.EntryType
	return &entry, nil
}

func (r *TeamRepository) insertLedgerTx(ctx context.Context, tx *sql.Tx, teamID, actorUserID int64, entryType string, amount, balanceAfter float64, refID, note string, now time.Time) (*service.TeamWalletLedgerEntry, error) {
	var id int64
	if err := tx.QueryRowContext(ctx, `
		INSERT INTO team_wallet_ledger (team_id, actor_user_id, entry_type, amount, team_balance_after, ref_id, note, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id`,
		teamID, actorUserID, entryType, amount, balanceAfter, refID, note, now,
	).Scan(&id); err != nil {
		return nil, err
	}
	var username, email string
	_ = tx.QueryRowContext(ctx, `SELECT COALESCE(username, ''), COALESCE(email, '') FROM users WHERE id = $1`, actorUserID).Scan(&username, &email)
	return &service.TeamWalletLedgerEntry{
		ID:               id,
		TeamID:           teamID,
		ActorUserID:      actorUserID,
		ActorUsername:    username,
		ActorEmail:       email,
		Action:           entryType,
		EntryType:        entryType,
		Amount:           amount,
		TeamBalanceAfter: balanceAfter,
		RefID:            refID,
		Note:             note,
		CreatedAt:        now,
	}, nil
}

func (r *TeamRepository) DepositToTeam(ctx context.Context, teamID, actorUserID int64, amount float64, refID, note string) (*service.TeamWalletLedgerEntry, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	if existing, err := r.findLedgerByRefTx(ctx, tx, teamID, service.TeamLedgerActionDeposit, refID); err != nil {
		return nil, err
	} else if existing != nil {
		return existing, nil
	}

	var status string
	var balance float64
	var deletedAt sql.NullTime
	if err := tx.QueryRowContext(ctx, `SELECT status, balance, deleted_at FROM teams WHERE id = $1 FOR UPDATE`, teamID).Scan(&status, &balance, &deletedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, service.ErrTeamNotFound
		}
		return nil, err
	}
	if deletedAt.Valid {
		return nil, service.ErrTeamDissolved
	}
	if status != service.TeamStatusActive {
		return nil, service.ErrTeamDisabled
	}

	var userBalance float64
	if err := tx.QueryRowContext(ctx, `SELECT balance FROM users WHERE id = $1 AND deleted_at IS NULL FOR UPDATE`, actorUserID).Scan(&userBalance); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, service.ErrUserNotFound
		}
		return nil, err
	}
	if userBalance < amount {
		return nil, service.ErrTeamInsufficientFunds
	}

	now := time.Now().UTC()
	if _, err := tx.ExecContext(ctx, `UPDATE users SET balance = balance - $1, updated_at = $2 WHERE id = $3`, amount, now, actorUserID); err != nil {
		return nil, err
	}
	newBalance := balance + amount
	if _, err := tx.ExecContext(ctx, `UPDATE teams SET balance = $1, updated_at = $2 WHERE id = $3`, newBalance, now, teamID); err != nil {
		return nil, err
	}
	entry, err := r.insertLedgerTx(ctx, tx, teamID, actorUserID, service.TeamLedgerActionDeposit, amount, newBalance, refID, note, now)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return entry, nil
}

func (r *TeamRepository) WithdrawFromTeam(ctx context.Context, teamID, actorUserID int64, amount float64, refID, note string) (*service.TeamWalletLedgerEntry, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	if existing, err := r.findLedgerByRefTx(ctx, tx, teamID, service.TeamLedgerActionWithdraw, refID); err != nil {
		return nil, err
	} else if existing != nil {
		return existing, nil
	}

	var balance, frozen float64
	var deletedAt sql.NullTime
	if err := tx.QueryRowContext(ctx, `SELECT balance, frozen_balance, deleted_at FROM teams WHERE id = $1 FOR UPDATE`, teamID).Scan(&balance, &frozen, &deletedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, service.ErrTeamNotFound
		}
		return nil, err
	}
	if deletedAt.Valid {
		return nil, service.ErrTeamDissolved
	}
	available := balance - frozen
	if available < amount {
		return nil, service.ErrTeamInsufficientFunds
	}

	now := time.Now().UTC()
	newBalance := balance - amount
	if _, err := tx.ExecContext(ctx, `UPDATE teams SET balance = $1, updated_at = $2 WHERE id = $3`, newBalance, now, teamID); err != nil {
		return nil, err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE users SET balance = balance + $1, updated_at = $2 WHERE id = $3 AND deleted_at IS NULL`, amount, now, actorUserID); err != nil {
		return nil, err
	}
	entry, err := r.insertLedgerTx(ctx, tx, teamID, actorUserID, service.TeamLedgerActionWithdraw, -amount, newBalance, refID, note, now)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return entry, nil
}

func (r *TeamRepository) AdjustTeamBalance(ctx context.Context, teamID, actorUserID int64, amount float64, refID, note string) (*service.TeamWalletLedgerEntry, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	if existing, err := r.findLedgerByRefTx(ctx, tx, teamID, service.TeamLedgerActionAdminAdjust, refID); err != nil {
		return nil, err
	} else if existing != nil {
		return existing, nil
	}

	var balance float64
	var deletedAt sql.NullTime
	if err := tx.QueryRowContext(ctx, `SELECT balance, deleted_at FROM teams WHERE id = $1 FOR UPDATE`, teamID).Scan(&balance, &deletedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, service.ErrTeamNotFound
		}
		return nil, err
	}
	if deletedAt.Valid {
		return nil, service.ErrTeamDissolved
	}
	newBalance := balance + amount
	if newBalance < 0 {
		return nil, service.ErrTeamInsufficientFunds
	}

	now := time.Now().UTC()
	if _, err := tx.ExecContext(ctx, `UPDATE teams SET balance = $1, updated_at = $2 WHERE id = $3`, newBalance, now, teamID); err != nil {
		return nil, err
	}
	entry, err := r.insertLedgerTx(ctx, tx, teamID, actorUserID, service.TeamLedgerActionAdminAdjust, amount, newBalance, refID, note, now)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return entry, nil
}

func (r *TeamRepository) ListWalletLedger(ctx context.Context, teamID int64, page, pageSize int) ([]service.TeamWalletLedgerEntry, int64, error) {
	var total int64
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM team_wallet_ledger WHERE team_id = $1`, teamID).Scan(&total); err != nil {
		return nil, 0, err
	}
	offset := (page - 1) * pageSize
	rows, err := r.db.QueryContext(ctx, `
		SELECT l.id, l.team_id, l.actor_user_id, COALESCE(u.username, ''), COALESCE(u.email, ''),
			l.entry_type, l.amount, l.team_balance_after, l.ref_id, l.note, l.created_at
		FROM team_wallet_ledger l
		LEFT JOIN users u ON u.id = l.actor_user_id
		WHERE l.team_id = $1
		ORDER BY l.created_at DESC, l.id DESC
		LIMIT $2 OFFSET $3`,
		teamID, pageSize, offset,
	)
	if err != nil {
		return nil, 0, err
	}
	defer func() { _ = rows.Close() }()

	items := make([]service.TeamWalletLedgerEntry, 0)
	for rows.Next() {
		var entry service.TeamWalletLedgerEntry
		if err := rows.Scan(
			&entry.ID, &entry.TeamID, &entry.ActorUserID, &entry.ActorUsername, &entry.ActorEmail,
			&entry.EntryType, &entry.Amount, &entry.TeamBalanceAfter, &entry.RefID, &entry.Note, &entry.CreatedAt,
		); err != nil {
			return nil, 0, err
		}
		entry.Action = entry.EntryType
		items = append(items, entry)
	}
	return items, total, rows.Err()
}

func (r *TeamRepository) ListMembers(ctx context.Context, teamID int64) ([]service.TeamMember, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT tm.id, tm.team_id, tm.user_id, COALESCE(u.username, ''), COALESCE(u.email, ''),
			tm.role, tm.status, tm.quota_limit, tm.quota_used, tm.joined_at, tm.updated_at
		FROM team_members tm
		LEFT JOIN users u ON u.id = tm.user_id
		WHERE tm.team_id = $1
		ORDER BY CASE tm.role WHEN 'owner' THEN 0 WHEN 'admin' THEN 1 ELSE 2 END, tm.joined_at ASC, tm.id ASC`,
		teamID,
	)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	items := make([]service.TeamMember, 0)
	for rows.Next() {
		var m service.TeamMember
		if err := rows.Scan(
			&m.ID, &m.TeamID, &m.UserID, &m.Username, &m.Email,
			&m.Role, &m.Status, &m.QuotaLimit, &m.QuotaUsed, &m.JoinedAt, &m.UpdatedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, m)
	}
	return items, rows.Err()
}

func (r *TeamRepository) GetMember(ctx context.Context, teamID, userID int64) (*service.TeamMember, error) {
	var m service.TeamMember
	err := r.db.QueryRowContext(ctx, `
		SELECT tm.id, tm.team_id, tm.user_id, COALESCE(u.username, ''), COALESCE(u.email, ''),
			tm.role, tm.status, tm.quota_limit, tm.quota_used, tm.joined_at, tm.updated_at
		FROM team_members tm
		LEFT JOIN users u ON u.id = tm.user_id
		WHERE tm.team_id = $1 AND tm.user_id = $2`,
		teamID, userID,
	).Scan(
		&m.ID, &m.TeamID, &m.UserID, &m.Username, &m.Email,
		&m.Role, &m.Status, &m.QuotaLimit, &m.QuotaUsed, &m.JoinedAt, &m.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, service.ErrTeamMemberNotFound
		}
		return nil, err
	}
	return &m, nil
}

func (r *TeamRepository) UpdateMember(ctx context.Context, teamID, targetUserID int64, in service.UpdateTeamMemberInput) (*service.TeamMember, error) {
	sets := make([]string, 0, 4)
	args := make([]any, 0, 6)
	addSet := func(col string, val any) {
		args = append(args, val)
		sets = append(sets, fmt.Sprintf("%s = $%d", col, len(args)))
	}
	if in.Role != nil {
		addSet("role", *in.Role)
	}
	if in.Status != nil {
		addSet("status", *in.Status)
	}
	if in.QuotaLimit != nil {
		addSet("quota_limit", *in.QuotaLimit)
	}
	if len(sets) > 0 {
		addSet("updated_at", time.Now().UTC())
		args = append(args, teamID, targetUserID)
		query := fmt.Sprintf(`UPDATE team_members SET %s WHERE team_id = $%d AND user_id = $%d`, strings.Join(sets, ", "), len(args)-1, len(args))
		res, err := r.db.ExecContext(ctx, query, args...)
		if err != nil {
			return nil, err
		}
		n, err := res.RowsAffected()
		if err != nil {
			return nil, err
		}
		if n == 0 {
			return nil, service.ErrTeamMemberNotFound
		}
	}
	return r.GetMember(ctx, teamID, targetUserID)
}

func (r *TeamRepository) ResetMemberQuota(ctx context.Context, teamID, targetUserID int64) (*service.TeamMember, error) {
	res, err := r.db.ExecContext(ctx, `
		UPDATE team_members SET quota_used = 0, updated_at = $3
		WHERE team_id = $1 AND user_id = $2`,
		teamID, targetUserID, time.Now().UTC(),
	)
	if err != nil {
		return nil, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return nil, err
	}
	if n == 0 {
		return nil, service.ErrTeamMemberNotFound
	}
	return r.GetMember(ctx, teamID, targetUserID)
}

func (r *TeamRepository) RemoveMember(ctx context.Context, teamID, targetUserID int64) ([]string, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	res, err := tx.ExecContext(ctx, `DELETE FROM team_members WHERE team_id = $1 AND user_id = $2`, teamID, targetUserID)
	if err != nil {
		return nil, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return nil, err
	}
	if n == 0 {
		return nil, service.ErrTeamMemberNotFound
	}
	now := time.Now().UTC()
	secrets, err := tombstoneTeamKeysTx(ctx, tx, teamID, &targetUserID, now)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return secrets, nil
}

func (r *TeamRepository) TransferOwnership(ctx context.Context, teamID, currentOwnerID, targetUserID int64) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	var ownerID int64
	var deletedAt sql.NullTime
	if err := tx.QueryRowContext(ctx, `SELECT owner_user_id, deleted_at FROM teams WHERE id = $1 FOR UPDATE`, teamID).Scan(&ownerID, &deletedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return service.ErrTeamNotFound
		}
		return err
	}
	if deletedAt.Valid {
		return service.ErrTeamDissolved
	}
	if ownerID != currentOwnerID {
		return service.ErrTeamPermissionDenied
	}
	now := time.Now().UTC()
	if _, err := tx.ExecContext(ctx, `UPDATE teams SET owner_user_id = $1, updated_at = $2 WHERE id = $3`, targetUserID, now, teamID); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE team_members SET role = 'admin', updated_at = $1 WHERE team_id = $2 AND user_id = $3`, now, teamID, currentOwnerID); err != nil {
		return err
	}
	res, err := tx.ExecContext(ctx, `UPDATE team_members SET role = 'owner', updated_at = $1 WHERE team_id = $2 AND user_id = $3`, now, teamID, targetUserID)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return service.ErrTeamMemberNotFound
	}
	return tx.Commit()
}

func (r *TeamRepository) ListMyInvitations(ctx context.Context, userID int64, email string) ([]service.TeamInvitation, error) {
	now := time.Now().UTC()
	rows, err := r.db.QueryContext(ctx, `
		SELECT
			i.id, i.team_id, t.name, i.inviter_user_id,
			COALESCE(NULLIF(u.username, ''), u.email, ''),
			i.invite_type, i.invitee_email, i.invitee_user_id, i.role, i.quota_limit,
			i.token, i.max_uses, i.used_count, i.status, i.expires_at, i.created_at, i.updated_at
		FROM team_invitations i
		JOIN teams t ON t.id = i.team_id
		LEFT JOIN users u ON u.id = i.inviter_user_id
		WHERE t.deleted_at IS NULL
		  AND t.status = 'active'
		  AND i.status = 'pending'
		  AND i.expires_at > $1
		  AND (i.invitee_user_id = $2 OR ($3 <> '' AND LOWER(i.invitee_email) = LOWER($3)))
		ORDER BY i.created_at DESC, i.id DESC`,
		now, userID, strings.TrimSpace(email),
	)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	items := make([]service.TeamInvitation, 0)
	for rows.Next() {
		var inv service.TeamInvitation
		var inviteeUserID sql.NullInt64
		var token string
		if err := rows.Scan(
			&inv.ID, &inv.TeamID, &inv.TeamName, &inv.InviterUserID,
			&inv.InviterName, &inv.InviteType, &inv.InviteeEmail, &inviteeUserID,
			&inv.Role, &inv.QuotaLimit, &token, &inv.MaxUses, &inv.UsedCount,
			&inv.Status, &inv.ExpiresAt, &inv.CreatedAt, &inv.UpdatedAt,
		); err != nil {
			return nil, err
		}
		inv.InviteeUserID = scanNullableInt64(inviteeUserID)
		inv.TokenPrefix = invitationTokenPrefix(token)
		items = append(items, inv)
	}
	return items, rows.Err()
}

func (r *TeamRepository) GetInvitationPreview(ctx context.Context, token string, viewerUserID int64) (*service.TeamInvitationPreview, error) {
	var preview service.TeamInvitationPreview
	var status string
	var maxUses, usedCount int
	var teamDeleted sql.NullTime
	err := r.db.QueryRowContext(ctx, `
		SELECT
			t.id, t.name, t.description, t.status, t.deleted_at,
			COALESCE(NULLIF(u.username, ''), u.email, ''),
			i.role, i.expires_at, i.status, i.max_uses, i.used_count
		FROM team_invitations i
		JOIN teams t ON t.id = i.team_id
		LEFT JOIN users u ON u.id = i.inviter_user_id
		WHERE i.token = $1`,
		token,
	).Scan(
		&preview.TeamID, &preview.TeamName, &preview.TeamDescription, &preview.TeamStatus, &teamDeleted,
		&preview.InviterName, &preview.Role, &preview.ExpiresAt, &status, &maxUses, &usedCount,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, service.ErrTeamInviteNotFound
		}
		return nil, err
	}

	if viewerUserID > 0 {
		var exists int
		if err := r.db.QueryRowContext(ctx, `SELECT 1 FROM team_members WHERE team_id = $1 AND user_id = $2`, preview.TeamID, viewerUserID).Scan(&exists); err == nil {
			preview.AlreadyMember = true
		}
	}

	now := time.Now().UTC()
	preview.Valid = true
	switch {
	case teamDeleted.Valid || preview.TeamStatus == service.TeamStatusDissolved:
		preview.Valid = false
		preview.InvalidReason = "Team has been dissolved"
	case preview.TeamStatus != service.TeamStatusActive:
		preview.Valid = false
		preview.InvalidReason = "Team is currently disabled"
	case status != service.TeamInviteStatusPending:
		preview.Valid = false
		preview.InvalidReason = "Invitation is " + status
	case !preview.ExpiresAt.After(now):
		preview.Valid = false
		preview.InvalidReason = "Invitation has expired"
	case usedCount >= maxUses:
		preview.Valid = false
		preview.InvalidReason = "Invitation has reached its maximum uses"
	}
	return &preview, nil
}

func (r *TeamRepository) acceptInvitationTx(ctx context.Context, whereClause string, arg any, userID int64, email string) (*service.TeamInvitationAcceptResult, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	var invID, teamID int64
	var inviteType, inviteeEmail, role, status string
	var inviteeUserID sql.NullInt64
	var quotaLimit float64
	var maxUses, usedCount int
	var expiresAt time.Time
	query := fmt.Sprintf(`
		SELECT id, team_id, invite_type, invitee_email, invitee_user_id, role, quota_limit, max_uses, used_count, status, expires_at
		FROM team_invitations
		WHERE %s
		FOR UPDATE`, whereClause)
	if err := tx.QueryRowContext(ctx, query, arg).Scan(
		&invID, &teamID, &inviteType, &inviteeEmail, &inviteeUserID, &role, &quotaLimit, &maxUses, &usedCount, &status, &expiresAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, service.ErrTeamInviteNotFound
		}
		return nil, err
	}

	now := time.Now().UTC()
	if status != service.TeamInviteStatusPending || !expiresAt.After(now) || usedCount >= maxUses {
		return nil, service.ErrTeamInviteInvalid
	}
	if inviteType == service.TeamInviteTypeDirect {
		matchesUser := inviteeUserID.Valid && inviteeUserID.Int64 == userID
		matchesEmail := inviteeEmail != "" && email != "" && strings.EqualFold(inviteeEmail, email)
		if !matchesUser && !matchesEmail {
			return nil, service.ErrTeamPermissionDenied
		}
	}

	var teamStatus string
	var maxMembers int
	var teamDeleted sql.NullTime
	if err := tx.QueryRowContext(ctx, `SELECT status, max_members, deleted_at FROM teams WHERE id = $1 FOR UPDATE`, teamID).Scan(&teamStatus, &maxMembers, &teamDeleted); err != nil {
		return nil, err
	}
	if teamDeleted.Valid {
		return nil, service.ErrTeamDissolved
	}
	if teamStatus != service.TeamStatusActive {
		return nil, service.ErrTeamDisabled
	}

	var existingMember int
	if err := tx.QueryRowContext(ctx, `SELECT 1 FROM team_members WHERE team_id = $1 AND user_id = $2`, teamID, userID).Scan(&existingMember); err == nil {
		return nil, service.ErrTeamAlreadyMember
	} else if !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}

	var memberCount int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM team_members WHERE team_id = $1`, teamID).Scan(&memberCount); err != nil {
		return nil, err
	}
	if memberCount >= maxMembers {
		return nil, service.ErrTeamMemberLimitReached
	}

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO team_members (team_id, user_id, role, status, quota_limit, quota_used, joined_at, updated_at)
		VALUES ($1, $2, $3, 'active', $4, 0, $5, $5)`,
		teamID, userID, role, quotaLimit, now,
	); err != nil {
		return nil, err
	}

	newUsed := usedCount + 1
	newStatus := status
	if inviteType == service.TeamInviteTypeDirect || newUsed >= maxUses {
		newStatus = service.TeamInviteStatusAccepted
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE team_invitations SET used_count = $1, status = $2, updated_at = $3 WHERE id = $4`,
		newUsed, newStatus, now, invID,
	); err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return &service.TeamInvitationAcceptResult{TeamID: teamID, Role: role}, nil
}

func (r *TeamRepository) AcceptInvitationByToken(ctx context.Context, token string, userID int64, email string) (*service.TeamInvitationAcceptResult, error) {
	return r.acceptInvitationTx(ctx, "token = $1", token, userID, email)
}

func (r *TeamRepository) AcceptInvitationByID(ctx context.Context, inviteID, userID int64, email string) (*service.TeamInvitationAcceptResult, error) {
	return r.acceptInvitationTx(ctx, "id = $1", inviteID, userID, email)
}

func (r *TeamRepository) DeclineInvitation(ctx context.Context, inviteID, userID int64, email string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	var inviteType, inviteeEmail, status string
	var inviteeUserID sql.NullInt64
	if err := tx.QueryRowContext(ctx, `
		SELECT invite_type, invitee_email, invitee_user_id, status
		FROM team_invitations WHERE id = $1 FOR UPDATE`, inviteID,
	).Scan(&inviteType, &inviteeEmail, &inviteeUserID, &status); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return service.ErrTeamInviteNotFound
		}
		return err
	}
	if inviteType != service.TeamInviteTypeDirect {
		return service.ErrTeamInviteInvalid
	}
	matchesUser := inviteeUserID.Valid && inviteeUserID.Int64 == userID
	matchesEmail := inviteeEmail != "" && email != "" && strings.EqualFold(inviteeEmail, email)
	if !matchesUser && !matchesEmail {
		return service.ErrTeamPermissionDenied
	}
	if status != service.TeamInviteStatusPending {
		return service.ErrTeamInviteInvalid
	}
	if _, err := tx.ExecContext(ctx, `UPDATE team_invitations SET status = 'declined', updated_at = $1 WHERE id = $2`, time.Now().UTC(), inviteID); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *TeamRepository) ListTeamInvitations(ctx context.Context, teamID int64, page, pageSize int) ([]service.TeamInvitation, int64, error) {
	var total int64
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM team_invitations WHERE team_id = $1`, teamID).Scan(&total); err != nil {
		return nil, 0, err
	}
	offset := (page - 1) * pageSize
	rows, err := r.db.QueryContext(ctx, `
		SELECT
			i.id, i.team_id, i.inviter_user_id, COALESCE(NULLIF(u.username, ''), u.email, ''),
			i.invite_type, i.invitee_email, i.invitee_user_id, i.role, i.quota_limit,
			i.token, i.max_uses, i.used_count, i.status, i.expires_at, i.created_at, i.updated_at
		FROM team_invitations i
		LEFT JOIN users u ON u.id = i.inviter_user_id
		WHERE i.team_id = $1
		ORDER BY i.created_at DESC, i.id DESC
		LIMIT $2 OFFSET $3`,
		teamID, pageSize, offset,
	)
	if err != nil {
		return nil, 0, err
	}
	defer func() { _ = rows.Close() }()

	items := make([]service.TeamInvitation, 0)
	for rows.Next() {
		var inv service.TeamInvitation
		var inviteeUserID sql.NullInt64
		var token string
		if err := rows.Scan(
			&inv.ID, &inv.TeamID, &inv.InviterUserID, &inv.InviterName,
			&inv.InviteType, &inv.InviteeEmail, &inviteeUserID, &inv.Role, &inv.QuotaLimit,
			&token, &inv.MaxUses, &inv.UsedCount, &inv.Status, &inv.ExpiresAt, &inv.CreatedAt, &inv.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		inv.InviteeUserID = scanNullableInt64(inviteeUserID)
		inv.TokenPrefix = invitationTokenPrefix(token)
		items = append(items, inv)
	}
	return items, total, rows.Err()
}

func (r *TeamRepository) CreateInvitation(ctx context.Context, teamID, inviterUserID int64, in service.CreateTeamInvitationInput, token string, expiresAt time.Time) (*service.TeamInvitation, error) {
	var inviteeUserID sql.NullInt64
	if in.InviteType == service.TeamInviteTypeDirect && in.InviteeEmail != "" {
		var uid int64
		err := r.db.QueryRowContext(ctx, `SELECT id FROM users WHERE LOWER(email) = LOWER($1) AND deleted_at IS NULL LIMIT 1`, in.InviteeEmail).Scan(&uid)
		if err == nil {
			var existing int
			if err := r.db.QueryRowContext(ctx, `SELECT 1 FROM team_members WHERE team_id = $1 AND user_id = $2`, teamID, uid).Scan(&existing); err == nil {
				return nil, service.ErrTeamAlreadyMember
			}
			inviteeUserID = sql.NullInt64{Int64: uid, Valid: true}
		}
	}

	quotaLimit := 0.0
	if in.QuotaLimit != nil {
		quotaLimit = *in.QuotaLimit
	}
	now := time.Now().UTC()
	var id int64
	if err := r.db.QueryRowContext(ctx, `
		INSERT INTO team_invitations (
			team_id, inviter_user_id, invite_type, invitee_email, invitee_user_id,
			role, quota_limit, token, max_uses, used_count, status, expires_at, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, 0, 'pending', $10, $11, $11)
		RETURNING id`,
		teamID, inviterUserID, in.InviteType, in.InviteeEmail, inviteeUserID,
		in.Role, quotaLimit, token, *in.MaxUses, expiresAt, now,
	).Scan(&id); err != nil {
		return nil, err
	}

	var inviterName string
	_ = r.db.QueryRowContext(ctx, `SELECT COALESCE(NULLIF(username, ''), email, '') FROM users WHERE id = $1`, inviterUserID).Scan(&inviterName)

	return &service.TeamInvitation{
		ID:            id,
		TeamID:        teamID,
		InviterUserID: inviterUserID,
		InviterName:   inviterName,
		InviteType:    in.InviteType,
		InviteeEmail:  in.InviteeEmail,
		InviteeUserID: scanNullableInt64(inviteeUserID),
		Role:          in.Role,
		QuotaLimit:    quotaLimit,
		Token:         token,
		TokenPrefix:   invitationTokenPrefix(token),
		MaxUses:       *in.MaxUses,
		UsedCount:     0,
		Status:        service.TeamInviteStatusPending,
		ExpiresAt:     expiresAt,
		CreatedAt:     now,
		UpdatedAt:     now,
	}, nil
}

func (r *TeamRepository) RevokeInvitation(ctx context.Context, teamID, inviteID int64) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE team_invitations SET status = 'revoked', updated_at = $3
		WHERE id = $1 AND team_id = $2 AND status = 'pending'`,
		inviteID, teamID, time.Now().UTC(),
	)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return service.ErrTeamInviteNotFound
	}
	return nil
}

func buildTeamUsageWhere(teamID int64, startDate, endDate *time.Time, userID *int64, model string) (string, []any) {
	clauses := []string{"tak.team_id = $1"}
	args := []any{teamID}
	if startDate != nil {
		args = append(args, *startDate)
		clauses = append(clauses, fmt.Sprintf("ul.created_at >= $%d", len(args)))
	}
	if endDate != nil {
		args = append(args, *endDate)
		clauses = append(clauses, fmt.Sprintf("ul.created_at < $%d", len(args)))
	}
	if userID != nil {
		args = append(args, *userID)
		clauses = append(clauses, fmt.Sprintf("ul.user_id = $%d", len(args)))
	}
	if strings.TrimSpace(model) != "" {
		args = append(args, strings.TrimSpace(model))
		clauses = append(clauses, fmt.Sprintf("ul.model = $%d", len(args)))
	}
	return strings.Join(clauses, " AND "), args
}

func (r *TeamRepository) ListTeamUsage(ctx context.Context, teamID int64, filter service.TeamUsageFilter) ([]service.TeamUsageLog, int64, error) {
	where, args := buildTeamUsageWhere(teamID, filter.StartDate, filter.EndDate, filter.UserID, filter.Model)
	var total int64
	countQuery := fmt.Sprintf(`
		SELECT COUNT(*)
		FROM usage_logs ul
		JOIN team_api_keys tak ON tak.api_key_id = ul.api_key_id
		WHERE %s`, where)
	if err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	offset := (filter.Page - 1) * filter.PageSize
	argsWithPage := append(append([]any{}, args...), filter.PageSize, offset)
	query := fmt.Sprintf(`
		SELECT
			ul.id, ul.user_id, ul.api_key_id, ul.model,
			ul.input_tokens, ul.output_tokens, ul.cache_creation_tokens, ul.cache_read_tokens,
			ul.total_cost, ul.actual_cost, ul.created_at,
			COALESCE(u.username, ''), COALESCE(u.email, ''),
			COALESCE(ak.name, '')
		FROM usage_logs ul
		JOIN team_api_keys tak ON tak.api_key_id = ul.api_key_id
		LEFT JOIN users u ON u.id = ul.user_id
		LEFT JOIN api_keys ak ON ak.id = ul.api_key_id
		WHERE %s
		ORDER BY ul.created_at DESC, ul.id DESC
		LIMIT $%d OFFSET $%d`,
		where, len(args)+1, len(args)+2,
	)
	rows, err := r.db.QueryContext(ctx, query, argsWithPage...)
	if err != nil {
		return nil, 0, err
	}
	defer func() { _ = rows.Close() }()

	items := make([]service.TeamUsageLog, 0)
	for rows.Next() {
		var item service.TeamUsageLog
		var username, email, keyName string
		if err := rows.Scan(
			&item.ID, &item.UserID, &item.APIKeyID, &item.Model,
			&item.InputTokens, &item.OutputTokens, &item.CacheCreationTokens, &item.CacheReadTokens,
			&item.TotalCost, &item.ActualCost, &item.CreatedAt,
			&username, &email, &keyName,
		); err != nil {
			return nil, 0, err
		}
		item.User = &service.TeamAPIKeyUser{ID: item.UserID, Username: username, Email: email}
		item.APIKey = &service.TeamUsageAPIKeyRef{ID: item.APIKeyID, Name: keyName}
		items = append(items, item)
	}
	return items, total, rows.Err()
}

func (r *TeamRepository) GetTeamUsageSummary(ctx context.Context, teamID int64, startDate, endDate *time.Time) (*service.TeamUsageSummary, error) {
	where, args := buildTeamUsageWhere(teamID, startDate, endDate, nil, "")
	var summary service.TeamUsageSummary
	summaryQuery := fmt.Sprintf(`
		SELECT
			COUNT(*),
			COALESCE(SUM(ul.input_tokens), 0),
			COALESCE(SUM(ul.output_tokens), 0),
			COALESCE(SUM(ul.cache_creation_tokens + ul.cache_read_tokens), 0),
			COALESCE(SUM(ul.total_cost), 0),
			COALESCE(SUM(ul.actual_cost), 0)
		FROM usage_logs ul
		JOIN team_api_keys tak ON tak.api_key_id = ul.api_key_id
		WHERE %s`, where)
	if err := r.db.QueryRowContext(ctx, summaryQuery, args...).Scan(
		&summary.Requests, &summary.InputTokens, &summary.OutputTokens,
		&summary.CacheTokens, &summary.TotalCost, &summary.ActualCost,
	); err != nil {
		return nil, err
	}

	membersQuery := fmt.Sprintf(`
		SELECT
			ul.user_id,
			COALESCE(u.username, ''),
			COALESCE(u.email, ''),
			COALESCE(tm.role, 'member'),
			COUNT(*),
			COALESCE(SUM(ul.input_tokens), 0),
			COALESCE(SUM(ul.output_tokens), 0),
			COALESCE(SUM(ul.cache_creation_tokens + ul.cache_read_tokens), 0),
			COALESCE(SUM(ul.total_cost), 0),
			COALESCE(SUM(ul.actual_cost), 0)
		FROM usage_logs ul
		JOIN team_api_keys tak ON tak.api_key_id = ul.api_key_id
		LEFT JOIN users u ON u.id = ul.user_id
		LEFT JOIN team_members tm ON tm.team_id = tak.team_id AND tm.user_id = ul.user_id
		WHERE %s
		GROUP BY ul.user_id, u.username, u.email, tm.role
		ORDER BY COALESCE(SUM(ul.actual_cost), 0) DESC, ul.user_id ASC`, where)
	rows, err := r.db.QueryContext(ctx, membersQuery, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	summary.Members = make([]service.TeamMemberUsage, 0)
	for rows.Next() {
		var m service.TeamMemberUsage
		if err := rows.Scan(
			&m.UserID, &m.Username, &m.Email, &m.Role,
			&m.Requests, &m.InputTokens, &m.OutputTokens,
			&m.CacheTokens, &m.TotalCost, &m.ActualCost,
		); err != nil {
			return nil, err
		}
		summary.Members = append(summary.Members, m)
	}
	return &summary, rows.Err()
}

func (r *TeamRepository) ListTeamAPIKeys(ctx context.Context, teamID int64, filter service.TeamAPIKeyFilter) ([]service.TeamAPIKey, int64, error) {
	clauses := []string{"tak.team_id = $1", "ak.deleted_at IS NULL"}
	args := []any{teamID}
	if strings.TrimSpace(filter.Search) != "" {
		args = append(args, "%"+strings.TrimSpace(filter.Search)+"%")
		clauses = append(clauses, fmt.Sprintf("ak.name ILIKE $%d", len(args)))
	}
	if strings.TrimSpace(filter.Status) != "" {
		args = append(args, strings.TrimSpace(filter.Status))
		clauses = append(clauses, fmt.Sprintf("ak.status = $%d", len(args)))
	}
	if filter.GroupID != nil {
		args = append(args, *filter.GroupID)
		clauses = append(clauses, fmt.Sprintf("ak.group_id = $%d", len(args)))
	}
	if filter.UserID != nil {
		args = append(args, *filter.UserID)
		clauses = append(clauses, fmt.Sprintf("tak.creator_user_id = $%d", len(args)))
	}
	where := strings.Join(clauses, " AND ")

	var total int64
	if err := r.db.QueryRowContext(ctx, fmt.Sprintf(`
		SELECT COUNT(*)
		FROM team_api_keys tak
		JOIN api_keys ak ON ak.id = tak.api_key_id
		WHERE %s`, where), args...,
	).Scan(&total); err != nil {
		return nil, 0, err
	}

	offset := (filter.Page - 1) * filter.PageSize
	argsWithPage := append(append([]any{}, args...), filter.PageSize, offset)
	query := fmt.Sprintf(`
		SELECT
			ak.id, tak.team_id, ak.user_id, ak.name, ak.key, ak.group_id, ak.status,
			ak.ip_whitelist::text, ak.ip_blacklist::text,
			ak.quota, ak.quota_used, ak.rate_limit_5h, ak.rate_limit_1d, ak.rate_limit_7d,
			ak.expires_at, ak.last_used_at, ak.created_at, ak.updated_at,
			COALESCE(u.username, ''), COALESCE(u.email, ''),
			g.id, g.name, g.platform, g.subscription_type, g.rate_multiplier, g.allow_messages_dispatch
		FROM team_api_keys tak
		JOIN api_keys ak ON ak.id = tak.api_key_id
		LEFT JOIN users u ON u.id = ak.user_id
		LEFT JOIN groups g ON g.id = ak.group_id
		WHERE %s
		ORDER BY ak.created_at DESC, ak.id DESC
		LIMIT $%d OFFSET $%d`,
		where, len(args)+1, len(args)+2,
	)
	rows, err := r.db.QueryContext(ctx, query, argsWithPage...)
	if err != nil {
		return nil, 0, err
	}
	defer func() { _ = rows.Close() }()

	items := make([]service.TeamAPIKey, 0)
	for rows.Next() {
		item, err := scanTeamAPIKeyRow(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, *item)
	}
	return items, total, rows.Err()
}

type teamRowScanner interface {
	Scan(dest ...any) error
}

func scanTeamAPIKeyRow(scanner teamRowScanner) (*service.TeamAPIKey, error) {
	var item service.TeamAPIKey
	var rawKey string
	var groupID, gID sql.NullInt64
	var ipAllow, ipDeny sql.NullString
	var expiresAt, lastUsedAt sql.NullTime
	var username, email string
	var gName, gPlatform, gSubType sql.NullString
	var gRate sql.NullFloat64
	var gDispatch sql.NullBool
	if err := scanner.Scan(
		&item.ID, &item.TeamID, &item.UserID, &item.Name, &rawKey, &groupID, &item.Status,
		&ipAllow, &ipDeny,
		&item.Quota, &item.QuotaUsed, &item.RateLimit5h, &item.RateLimit1d, &item.RateLimit7d,
		&expiresAt, &lastUsedAt, &item.CreatedAt, &item.UpdatedAt,
		&username, &email,
		&gID, &gName, &gPlatform, &gSubType, &gRate, &gDispatch,
	); err != nil {
		return nil, err
	}
	item.Key = rawKey
	item.KeyMasked = service.MaskTeamAPIKey(rawKey)
	item.GroupID = scanNullableInt64(groupID)
	item.IPWhitelist = parseStringSliceJSON(ipAllow)
	item.IPBlacklist = parseStringSliceJSON(ipDeny)
	item.ExpiresAt = scanNullableTime(expiresAt)
	item.LastUsedAt = scanNullableTime(lastUsedAt)
	item.User = &service.TeamAPIKeyUser{ID: item.UserID, Username: username, Email: email}
	if gID.Valid {
		item.Group = &service.TeamAPIKeyGroup{
			ID:                    gID.Int64,
			Name:                  gName.String,
			Platform:              gPlatform.String,
			SubscriptionType:      gSubType.String,
			RateMultiplier:        gRate.Float64,
			AllowMessagesDispatch: gDispatch.Bool,
		}
	}
	return &item, nil
}

func (r *TeamRepository) GetTeamAPIKey(ctx context.Context, teamID, keyID int64) (*service.TeamAPIKey, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT
			ak.id, tak.team_id, ak.user_id, ak.name, ak.key, ak.group_id, ak.status,
			ak.ip_whitelist::text, ak.ip_blacklist::text,
			ak.quota, ak.quota_used, ak.rate_limit_5h, ak.rate_limit_1d, ak.rate_limit_7d,
			ak.expires_at, ak.last_used_at, ak.created_at, ak.updated_at,
			COALESCE(u.username, ''), COALESCE(u.email, ''),
			g.id, g.name, g.platform, g.subscription_type, g.rate_multiplier, g.allow_messages_dispatch
		FROM team_api_keys tak
		JOIN api_keys ak ON ak.id = tak.api_key_id
		LEFT JOIN users u ON u.id = ak.user_id
		LEFT JOIN groups g ON g.id = ak.group_id
		WHERE tak.team_id = $1 AND tak.api_key_id = $2 AND ak.deleted_at IS NULL`,
		teamID, keyID,
	)
	item, err := scanTeamAPIKeyRow(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, service.ErrTeamAPIKeyNotFound
		}
		return nil, err
	}
	return item, nil
}

func (r *TeamRepository) CreateTeamAPIKey(ctx context.Context, teamID, creatorUserID int64, keySecret string, in service.CreateTeamAPIKeyInput) (*service.TeamAPIKey, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	var status string
	var maxKeys int
	var deletedAt sql.NullTime
	if err := tx.QueryRowContext(ctx, `SELECT status, max_api_keys, deleted_at FROM teams WHERE id = $1 FOR UPDATE`, teamID).Scan(&status, &maxKeys, &deletedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, service.ErrTeamNotFound
		}
		return nil, err
	}
	if deletedAt.Valid {
		return nil, service.ErrTeamDissolved
	}
	if status != service.TeamStatusActive {
		return nil, service.ErrTeamDisabled
	}

	var currentCount int
	if err := tx.QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM team_api_keys tak
		JOIN api_keys ak ON ak.id = tak.api_key_id
		WHERE tak.team_id = $1 AND ak.deleted_at IS NULL`, teamID,
	).Scan(&currentCount); err != nil {
		return nil, err
	}
	if currentCount >= maxKeys {
		return nil, service.ErrTeamKeyLimitReached
	}

	now := time.Now().UTC()
	var expiresAt *time.Time
	if in.ExpiresInDays != nil && *in.ExpiresInDays > 0 {
		t := now.AddDate(0, 0, *in.ExpiresInDays)
		expiresAt = &t
	}

	var keyID int64
	if err := tx.QueryRowContext(ctx, `
		INSERT INTO api_keys (
			user_id, key, name, group_id, status, ip_whitelist, ip_blacklist,
			quota, quota_used, expires_at, rate_limit_5h, rate_limit_1d, rate_limit_7d,
			created_at, updated_at
		) VALUES ($1, $2, $3, $4, 'active', $5, $6, $7, 0, $8, $9, $10, $11, $12, $12)
		RETURNING id`,
		creatorUserID, keySecret, in.Name, in.GroupID,
		marshalStringSliceJSON(in.IPWhitelist), marshalStringSliceJSON(in.IPBlacklist),
		in.Quota, expiresAt, in.RateLimit5h, in.RateLimit1d, in.RateLimit7d, now,
	).Scan(&keyID); err != nil {
		return nil, err
	}

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO team_api_keys (team_id, api_key_id, creator_user_id, created_at)
		VALUES ($1, $2, $3, $4)`,
		teamID, keyID, creatorUserID, now,
	); err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	created, err := r.GetTeamAPIKey(ctx, teamID, keyID)
	if err != nil {
		return nil, err
	}
	created.ConcurrencyLimit = in.ConcurrencyLimit
	return created, nil
}

func (r *TeamRepository) UpdateTeamAPIKey(ctx context.Context, teamID, keyID int64, newKeySecret *string, in service.UpdateTeamAPIKeyInput) (*service.TeamAPIKey, string, error) {
	existing, err := r.GetTeamAPIKey(ctx, teamID, keyID)
	if err != nil {
		return nil, "", err
	}
	oldSecret := existing.Key

	sets := make([]string, 0, 10)
	args := make([]any, 0, 11)
	addSet := func(col string, val any) {
		args = append(args, val)
		sets = append(sets, fmt.Sprintf("%s = $%d", col, len(args)))
	}
	if newKeySecret != nil {
		addSet("key", *newKeySecret)
	}
	if in.Name != nil {
		addSet("name", *in.Name)
	}
	if in.GroupID != nil {
		addSet("group_id", *in.GroupID)
	}
	if in.Status != nil {
		addSet("status", *in.Status)
	}
	if in.Quota != nil {
		addSet("quota", *in.Quota)
		if existing.Status == service.StatusAPIKeyQuotaExhausted && (*in.Quota <= 0 || *in.Quota > existing.QuotaUsed) && in.Status == nil {
			addSet("status", service.StatusActive)
		}
	}
	if in.RateLimit5h != nil {
		addSet("rate_limit_5h", *in.RateLimit5h)
	}
	if in.RateLimit1d != nil {
		addSet("rate_limit_1d", *in.RateLimit1d)
	}
	if in.RateLimit7d != nil {
		addSet("rate_limit_7d", *in.RateLimit7d)
	}
	if in.IPWhitelist != nil {
		addSet("ip_whitelist", marshalStringSliceJSON(*in.IPWhitelist))
	}
	if in.IPBlacklist != nil {
		addSet("ip_blacklist", marshalStringSliceJSON(*in.IPBlacklist))
	}

	if len(sets) > 0 {
		addSet("updated_at", time.Now().UTC())
		args = append(args, keyID)
		if _, err := r.db.ExecContext(ctx, fmt.Sprintf(`UPDATE api_keys SET %s WHERE id = $%d AND deleted_at IS NULL`, strings.Join(sets, ", "), len(args)), args...); err != nil {
			return nil, "", err
		}
	}

	updated, err := r.GetTeamAPIKey(ctx, teamID, keyID)
	if err != nil {
		return nil, "", err
	}
	if in.ConcurrencyLimit != nil {
		updated.ConcurrencyLimit = *in.ConcurrencyLimit
	}
	return updated, oldSecret, nil
}

func (r *TeamRepository) DeleteTeamAPIKey(ctx context.Context, teamID, keyID int64) (string, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return "", err
	}
	defer func() { _ = tx.Rollback() }()

	var rawKey string
	if err := tx.QueryRowContext(ctx, `
		SELECT ak.key
		FROM team_api_keys tak
		JOIN api_keys ak ON ak.id = tak.api_key_id
		WHERE tak.team_id = $1 AND tak.api_key_id = $2 AND ak.deleted_at IS NULL
		FOR UPDATE`, teamID, keyID,
	).Scan(&rawKey); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", service.ErrTeamAPIKeyNotFound
		}
		return "", err
	}

	now := time.Now().UTC()
	tombstone := fmt.Sprintf("__deleted__%d__%d", keyID, now.UnixNano())
	if _, err := tx.ExecContext(ctx, `
		UPDATE api_keys SET key = $1, status = 'disabled', deleted_at = $2, updated_at = $2
		WHERE id = $3 AND deleted_at IS NULL`,
		tombstone, now, keyID,
	); err != nil {
		return "", err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM team_api_keys WHERE team_id = $1 AND api_key_id = $2`, teamID, keyID); err != nil {
		return "", err
	}
	if err := tx.Commit(); err != nil {
		return "", err
	}
	return rawKey, nil
}

func (r *TeamRepository) AdminListTeams(ctx context.Context, filter service.AdminTeamListFilter) ([]service.AdminTeamListItem, int64, error) {
	clauses := make([]string, 0, 3)
	args := make([]any, 0, 5)
	if !filter.IncludeDeleted {
		clauses = append(clauses, "t.deleted_at IS NULL")
	}
	if strings.TrimSpace(filter.Status) != "" {
		args = append(args, strings.TrimSpace(filter.Status))
		clauses = append(clauses, fmt.Sprintf("t.status = $%d", len(args)))
	}
	if s := strings.TrimSpace(filter.Search); s != "" {
		if idVal, err := strconv.ParseInt(s, 10, 64); err == nil && idVal > 0 {
			args = append(args, idVal, "%"+s+"%")
			clauses = append(clauses, fmt.Sprintf("(t.id = $%d OR t.name ILIKE $%d OR COALESCE(u.username, '') ILIKE $%d OR COALESCE(u.email, '') ILIKE $%d)", len(args)-1, len(args), len(args), len(args)))
		} else {
			args = append(args, "%"+s+"%")
			clauses = append(clauses, fmt.Sprintf("(t.name ILIKE $%d OR COALESCE(u.username, '') ILIKE $%d OR COALESCE(u.email, '') ILIKE $%d)", len(args), len(args), len(args)))
		}
	}
	where := "1=1"
	if len(clauses) > 0 {
		where = strings.Join(clauses, " AND ")
	}

	var total int64
	if err := r.db.QueryRowContext(ctx, fmt.Sprintf(`
		SELECT COUNT(*)
		FROM teams t
		LEFT JOIN users u ON u.id = t.owner_user_id
		WHERE %s`, where), args...,
	).Scan(&total); err != nil {
		return nil, 0, err
	}

	dayStart, monthStart := teamUsageWindowBounds()
	offset := (filter.Page - 1) * filter.PageSize
	argsWithWindows := append(append([]any{}, args...), dayStart, monthStart, filter.PageSize, offset)
	dayParam := len(args) + 1
	monthParam := len(args) + 2
	limitParam := len(args) + 3
	offsetParam := len(args) + 4

	query := fmt.Sprintf(`
		SELECT
			t.id, t.name, t.description, t.owner_user_id,
			COALESCE(u.username, ''), COALESCE(u.email, ''),
			t.status, t.balance, t.frozen_balance, t.max_members, t.max_api_keys,
			t.daily_limit_usd, t.monthly_limit_usd, t.allow_member_key_creation,
			(SELECT COUNT(*) FROM team_members tm WHERE tm.team_id = t.id) AS member_count,
			(SELECT COUNT(*) FROM team_api_keys tak JOIN api_keys ak ON ak.id = tak.api_key_id WHERE tak.team_id = t.id AND ak.deleted_at IS NULL) AS api_key_count,
			COALESCE((SELECT SUM(ul.actual_cost) FROM usage_logs ul JOIN team_api_keys tak ON tak.api_key_id = ul.api_key_id WHERE tak.team_id = t.id AND ul.created_at >= $%d), 0),
			COALESCE((SELECT SUM(ul.actual_cost) FROM usage_logs ul JOIN team_api_keys tak ON tak.api_key_id = ul.api_key_id WHERE tak.team_id = t.id AND ul.created_at >= $%d), 0),
			t.created_at, t.updated_at, t.deleted_at
		FROM teams t
		LEFT JOIN users u ON u.id = t.owner_user_id
		WHERE %s
		ORDER BY t.created_at DESC, t.id DESC
		LIMIT $%d OFFSET $%d`,
		dayParam, monthParam, where, limitParam, offsetParam,
	)
	rows, err := r.db.QueryContext(ctx, query, argsWithWindows...)
	if err != nil {
		return nil, 0, err
	}
	defer func() { _ = rows.Close() }()

	items := make([]service.AdminTeamListItem, 0)
	for rows.Next() {
		var item service.AdminTeamListItem
		var dailyLimit, monthlyLimit sql.NullFloat64
		var deletedAt sql.NullTime
		if err := rows.Scan(
			&item.ID, &item.Name, &item.Description, &item.OwnerUserID,
			&item.OwnerUsername, &item.OwnerEmail,
			&item.Status, &item.Balance, &item.FrozenBalance, &item.MaxMembers, &item.MaxAPIKeys,
			&dailyLimit, &monthlyLimit, &item.AllowMemberKeyCreation,
			&item.MemberCount, &item.APIKeyCount,
			&item.DailyUsageUSD, &item.MonthlyUsageUSD,
			&item.CreatedAt, &item.UpdatedAt, &deletedAt,
		); err != nil {
			return nil, 0, err
		}
		item.DailyLimitUSD = scanNullableFloat(dailyLimit)
		item.MonthlyLimitUSD = scanNullableFloat(monthlyLimit)
		item.DeletedAt = scanNullableTime(deletedAt)
		items = append(items, item)
	}
	return items, total, rows.Err()
}

func (r *TeamRepository) AdminGetTeamDetail(ctx context.Context, teamID int64) (*service.AdminTeamDetail, error) {
	team, err := r.getTeamRow(ctx, teamID)
	if err != nil {
		return nil, err
	}
	var ownerUsername, ownerEmail string
	_ = r.db.QueryRowContext(ctx, `SELECT COALESCE(username, ''), COALESCE(email, '') FROM users WHERE id = $1`, team.OwnerUserID).Scan(&ownerUsername, &ownerEmail)

	var apiKeyCount int
	if err := r.db.QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM team_api_keys tak
		JOIN api_keys ak ON ak.id = tak.api_key_id
		WHERE tak.team_id = $1 AND ak.deleted_at IS NULL`, teamID,
	).Scan(&apiKeyCount); err != nil {
		return nil, err
	}

	members, err := r.ListMembers(ctx, teamID)
	if err != nil {
		return nil, err
	}

	return &service.AdminTeamDetail{
		Team:          *team,
		OwnerUsername: ownerUsername,
		OwnerEmail:    ownerEmail,
		MemberCount:   len(members),
		APIKeyCount:   apiKeyCount,
		Members:       members,
	}, nil
}

func (r *TeamRepository) AdminSetTeamStatus(ctx context.Context, teamID int64, status string) (*service.Team, error) {
	res, err := r.db.ExecContext(ctx, `
		UPDATE teams SET status = $1, updated_at = $2
		WHERE id = $3 AND deleted_at IS NULL`,
		status, time.Now().UTC(), teamID,
	)
	if err != nil {
		return nil, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return nil, err
	}
	if n == 0 {
		existing, getErr := r.getTeamRow(ctx, teamID)
		if getErr != nil {
			return nil, getErr
		}
		if existing.DeletedAt != nil {
			return nil, service.ErrTeamDissolved
		}
		return nil, service.ErrTeamNotFound
	}
	return r.getTeamRow(ctx, teamID)
}

func (r *TeamRepository) AdminListUserTeams(ctx context.Context, userID int64) ([]service.AdminUserTeamMembership, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT t.id, t.name, tm.role, tm.status, t.status, tm.quota_used, tm.quota_limit, t.balance
		FROM team_members tm
		JOIN teams t ON t.id = tm.team_id
		WHERE tm.user_id = $1 AND t.deleted_at IS NULL
		ORDER BY tm.joined_at DESC, t.id DESC`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	items := make([]service.AdminUserTeamMembership, 0)
	for rows.Next() {
		var m service.AdminUserTeamMembership
		if err := rows.Scan(
			&m.TeamID, &m.TeamName, &m.Role, &m.Status, &m.TeamStatus,
			&m.QuotaUsed, &m.QuotaLimit, &m.Balance,
		); err != nil {
			return nil, err
		}
		items = append(items, m)
	}
	return items, rows.Err()
}

var _ service.TeamRepository = (*TeamRepository)(nil)
var _ = infraerrors.BadRequest
