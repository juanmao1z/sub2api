export type TeamStatus = 'active' | 'disabled' | 'suspended' | 'dissolved'
export type TeamMutableStatus = Exclude<TeamStatus, 'dissolved'>
export type TeamRole = 'owner' | 'admin' | 'member'
export type TeamMemberStatus = 'active' | 'suspended'
export type TeamLedgerAction = 'deposit' | 'withdraw' | 'admin_adjust' | 'dissolve_refund'

export interface Team {
  id: number
  name: string
  description: string
  owner_user_id: number
  status: TeamStatus
  balance: number
  frozen_balance: number
  max_members: number
  max_api_keys: number
  daily_limit_usd: number | null
  monthly_limit_usd: number | null
  allow_member_key_creation: boolean
  daily_usage_usd: number
  monthly_usage_usd: number
  created_at: string
  updated_at: string
  deleted_at: string | null
}

export interface TeamSummary {
  id: number
  name: string
  description: string
  owner_user_id: number
  status: TeamStatus
  balance?: number
  frozen_balance?: number
  max_members: number
  max_api_keys: number
  daily_limit_usd: number | null
  monthly_limit_usd: number | null
  allow_member_key_creation: boolean
  daily_usage_usd: number
  monthly_usage_usd: number
  member_count: number
  api_key_count: number
  my_role: TeamRole
  my_status: TeamMemberStatus
  my_quota_limit: number
  my_quota_used: number
  created_at: string
  updated_at: string
  deleted_at?: string
}

export interface TeamMember {
  id: number
  team_id: number
  user_id: number
  username: string
  email: string
  role: TeamRole
  status: TeamMemberStatus
  quota_limit: number
  quota_used: number
  joined_at: string
  updated_at: string
}

export interface TeamInvitation {
  id: number
  team_id: number
  team_name?: string
  inviter_user_id: number
  inviter_name: string
  invite_type: 'direct' | 'link'
  invitee_email: string
  invitee_user_id?: number
  role: TeamRole
  quota_limit: number
  token?: string
  token_prefix: string
  max_uses: number
  used_count: number
  status: 'pending' | 'accepted' | 'declined' | 'revoked' | 'expired'
  expires_at: string
  created_at: string
  updated_at: string
}

export interface TeamInvitationPreview {
  team_id: number
  team_name: string
  team_description: string
  team_status: TeamStatus
  inviter_name: string
  role: TeamRole
  expires_at: string
  valid: boolean
  invalid_reason?: string
  already_member: boolean
}

export interface TeamInvitationAcceptResult {
  team_id: number
  role: TeamRole
}

export interface TeamWalletLedgerEntry {
  id: number
  team_id: number
  actor_user_id: number
  actor_username: string
  actor_email: string
  action: TeamLedgerAction
  entry_type: TeamLedgerAction
  amount: number
  team_balance_after: number
  ref_id: string
  note: string
  created_at: string
}

export interface TeamAPIKeyUser {
  id: number
  username: string
  email: string
}

export interface TeamAPIKeyGroup {
  id: number
  name: string
  platform: string
  subscription_type: string
  rate_multiplier: number
  allow_messages_dispatch: boolean
}

export interface TeamAPIKey {
  id: number
  team_id: number
  user_id: number
  name: string
  key?: string
  key_masked: string
  group_id: number | null
  status: string
  ip_whitelist: string[]
  ip_blacklist: string[]
  quota: number
  quota_used: number
  concurrency_limit: number
  rate_limit_5h: number
  rate_limit_1d: number
  rate_limit_7d: number
  expires_at: string | null
  last_used_at: string | null
  risk_disabled: boolean
  created_at: string
  updated_at: string
  user?: TeamAPIKeyUser
  group?: TeamAPIKeyGroup
}

export interface TeamUsageAPIKeyRef {
  id: number
  name: string
}

export interface TeamUsageLog {
  id: number
  user_id: number
  api_key_id: number
  model: string
  input_tokens: number
  output_tokens: number
  cache_creation_tokens: number
  cache_read_tokens: number
  total_cost: number
  actual_cost: number
  created_at: string
  user?: TeamAPIKeyUser
  api_key?: TeamUsageAPIKeyRef
}

export interface TeamMemberUsage {
  user_id: number
  username: string
  email: string
  role: TeamRole
  requests: number
  input_tokens: number
  output_tokens: number
  cache_tokens: number
  total_cost: number
  actual_cost: number
}

export interface TeamUsageSummary {
  requests: number
  input_tokens: number
  output_tokens: number
  cache_tokens: number
  total_cost: number
  actual_cost: number
  members: TeamMemberUsage[]
}

export interface AdminTeamListItem {
  id: number
  name: string
  description: string
  owner_user_id: number
  owner_username: string
  owner_email: string
  status: TeamStatus
  balance: number
  frozen_balance: number
  max_members: number
  max_api_keys: number
  daily_limit_usd: number | null
  monthly_limit_usd: number | null
  allow_member_key_creation: boolean
  member_count: number
  api_key_count: number
  daily_usage_usd: number
  monthly_usage_usd: number
  created_at: string
  updated_at: string
  deleted_at: string | null
}

export interface AdminTeamDetail {
  team: Team
  owner_username: string
  owner_email: string
  member_count: number
  api_key_count: number
  members: TeamMember[]
}

export interface AdminUserTeamMembership {
  team_id: number
  team_name: string
  role: TeamRole
  status: TeamMemberStatus
  team_status: TeamStatus
  quota_used: number
  quota_limit: number
  balance: number
}

export interface TeamDissolveResult {
  team_id: number
  refunded_amount: number
}

export interface TeamPageParams {
  page?: number
  page_size?: number
}

export interface TeamDateRange {
  start_date?: string
  end_date?: string
}

export interface TeamUsageParams extends TeamPageParams, TeamDateRange {
  user_id?: number
  model?: string
}

export interface TeamAPIKeyParams extends TeamPageParams {
  search?: string
  status?: string
  group_id?: number
}

export interface AdminTeamListParams extends TeamPageParams {
  search?: string
  status?: TeamStatus
  include_deleted?: boolean
}

export type TeamVerificationInput =
  | { method: 'password'; password: string }
  | { method: 'totp'; totp_code: string }
  | { method: 'passkey'; passkey_session_token: string }

export interface TeamConfirmation {
  password?: string
  verification?: TeamVerificationInput
}

export interface CreateTeamRequest {
  name: string
  description?: string
  max_members?: number
  max_api_keys?: number
  daily_limit_usd?: number
  monthly_limit_usd?: number
  allow_member_key_creation?: boolean
}

export interface UpdateTeamRequest extends Partial<CreateTeamRequest> {
  status?: TeamMutableStatus
  clear_daily_limit?: boolean
  clear_monthly_limit?: boolean
}

export interface TeamWalletRequest {
  amount: number
  ref_id?: string
  note?: string
}

export interface UpdateTeamMemberRequest {
  role?: 'admin' | 'member'
  status?: TeamMemberStatus
  quota_limit?: number
}

export interface CreateTeamInvitationRequest {
  invite_type: TeamInvitation['invite_type']
  invitee_email?: string
  role?: 'admin' | 'member'
  quota_limit?: number
  max_uses?: number
  expires_in_hours?: number
}

export interface CreateTeamAPIKeyRequest {
  name: string
  group_id?: number | null
  quota?: number
  concurrency_limit?: number
  rate_limit_5h?: number
  rate_limit_1d?: number
  rate_limit_7d?: number
  expires_in_days?: number
  ip_whitelist?: string[]
  ip_blacklist?: string[]
  verification?: TeamVerificationInput
}

export interface UpdateTeamAPIKeyRequest extends Partial<Omit<CreateTeamAPIKeyRequest, 'expires_in_days'>> {
  status?: 'active' | 'inactive'
  regenerate_key?: boolean
}
