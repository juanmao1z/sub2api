-- Team Management schema: teams, members, invitations, wallet ledger, and team-scoped API keys.

CREATE TABLE IF NOT EXISTS teams (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    owner_user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    status VARCHAR(20) NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'disabled', 'suspended', 'dissolved')),
    balance DECIMAL(20, 8) NOT NULL DEFAULT 0,
    frozen_balance DECIMAL(20, 8) NOT NULL DEFAULT 0,
    max_members INT NOT NULL DEFAULT 20,
    max_api_keys INT NOT NULL DEFAULT 50,
    daily_limit_usd DECIMAL(20, 8) NULL,
    monthly_limit_usd DECIMAL(20, 8) NULL,
    allow_member_key_creation BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMPTZ NULL
);

CREATE INDEX IF NOT EXISTS teams_owner_idx ON teams (owner_user_id);
CREATE INDEX IF NOT EXISTS teams_status_idx ON teams (status) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS teams_deleted_idx ON teams (deleted_at);

CREATE TABLE IF NOT EXISTS team_members (
    id BIGSERIAL PRIMARY KEY,
    team_id BIGINT NOT NULL REFERENCES teams(id) ON DELETE CASCADE,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role VARCHAR(20) NOT NULL DEFAULT 'member' CHECK (role IN ('owner', 'admin', 'member')),
    status VARCHAR(20) NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'suspended')),
    quota_limit DECIMAL(20, 8) NOT NULL DEFAULT 0,
    quota_used DECIMAL(20, 8) NOT NULL DEFAULT 0,
    joined_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (team_id, user_id)
);

CREATE INDEX IF NOT EXISTS team_members_user_idx ON team_members (user_id);
CREATE INDEX IF NOT EXISTS team_members_team_status_idx ON team_members (team_id, status);

CREATE TABLE IF NOT EXISTS team_invitations (
    id BIGSERIAL PRIMARY KEY,
    team_id BIGINT NOT NULL REFERENCES teams(id) ON DELETE CASCADE,
    inviter_user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    invite_type VARCHAR(20) NOT NULL CHECK (invite_type IN ('direct', 'link')),
    invitee_email VARCHAR(255) NOT NULL DEFAULT '',
    invitee_user_id BIGINT NULL REFERENCES users(id) ON DELETE SET NULL,
    role VARCHAR(20) NOT NULL DEFAULT 'member' CHECK (role IN ('admin', 'member')),
    quota_limit DECIMAL(20, 8) NOT NULL DEFAULT 0,
    token VARCHAR(128) NOT NULL UNIQUE,
    max_uses INT NOT NULL DEFAULT 1,
    used_count INT NOT NULL DEFAULT 0,
    status VARCHAR(20) NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'accepted', 'declined', 'revoked', 'expired')),
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS team_invitations_team_status_idx ON team_invitations (team_id, status, created_at DESC);
CREATE INDEX IF NOT EXISTS team_invitations_invitee_email_idx ON team_invitations (LOWER(invitee_email), status);
CREATE INDEX IF NOT EXISTS team_invitations_invitee_user_idx ON team_invitations (invitee_user_id, status);

CREATE TABLE IF NOT EXISTS team_wallet_ledger (
    id BIGSERIAL PRIMARY KEY,
    team_id BIGINT NOT NULL REFERENCES teams(id) ON DELETE CASCADE,
    actor_user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    entry_type VARCHAR(32) NOT NULL,
    amount DECIMAL(20, 8) NOT NULL,
    team_balance_after DECIMAL(20, 8) NOT NULL,
    ref_id VARCHAR(128) NOT NULL DEFAULT '',
    note TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS team_wallet_ledger_team_created_idx ON team_wallet_ledger (team_id, created_at DESC, id DESC);
CREATE UNIQUE INDEX IF NOT EXISTS team_wallet_ledger_ref_idx ON team_wallet_ledger (team_id, entry_type, ref_id) WHERE ref_id <> '';

CREATE TABLE IF NOT EXISTS team_api_keys (
    team_id BIGINT NOT NULL REFERENCES teams(id) ON DELETE CASCADE,
    api_key_id BIGINT NOT NULL UNIQUE REFERENCES api_keys(id) ON DELETE CASCADE,
    creator_user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (team_id, api_key_id)
);

CREATE INDEX IF NOT EXISTS team_api_keys_creator_idx ON team_api_keys (team_id, creator_user_id);
