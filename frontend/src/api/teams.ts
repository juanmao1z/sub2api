import { apiClient } from './client'
import type { PaginatedResponse } from '@/types'
import type {
  AdminTeamDetail, AdminTeamListItem, AdminTeamListParams, AdminUserTeamMembership,
  CreateTeamAPIKeyRequest, CreateTeamInvitationRequest, CreateTeamRequest,
  Team, TeamAPIKey, TeamAPIKeyParams, TeamConfirmation, TeamDateRange, TeamDissolveResult,
  TeamInvitation, TeamInvitationAcceptResult, TeamInvitationPreview, TeamMember, TeamMemberUsage,
  TeamMutableStatus, TeamPageParams, TeamSummary, TeamUsageLog, TeamUsageParams, TeamUsageSummary,
  TeamWalletLedgerEntry, TeamWalletRequest, UpdateTeamAPIKeyRequest, UpdateTeamMemberRequest, UpdateTeamRequest
} from '@/types/teams'

type Message = { message: string }

export const teamsAPI = {
  async list() {
    return (await apiClient.get<TeamSummary[]>('/teams')).data
  },
  async create(body: CreateTeamRequest) {
    return (await apiClient.post<TeamSummary>('/teams', body)).data
  },
  async getById(id: number) {
    return (await apiClient.get<TeamSummary>(`/teams/${id}`)).data
  },
  async update(id: number, body: UpdateTeamRequest) {
    return (await apiClient.patch<TeamSummary>(`/teams/${id}`, body)).data
  },
  async dissolve(id: number, confirmation: TeamConfirmation) {
    return (await apiClient.delete<TeamDissolveResult>(`/teams/${id}`, { data: confirmation })).data
  },

  async deposit(id: number, body: TeamWalletRequest) {
    return (await apiClient.post<TeamWalletLedgerEntry>(`/teams/${id}/wallet/deposit`, body)).data
  },
  async withdraw(id: number, body: TeamWalletRequest & TeamConfirmation) {
    return (await apiClient.post<TeamWalletLedgerEntry>(`/teams/${id}/wallet/withdraw`, body)).data
  },
  async listLedger(id: number, params?: TeamPageParams) {
    return (await apiClient.get<PaginatedResponse<TeamWalletLedgerEntry>>(`/teams/${id}/wallet/ledger`, { params })).data
  },

  async listMembers(id: number) {
    return (await apiClient.get<TeamMember[]>(`/teams/${id}/members`)).data
  },
  async updateMember(id: number, userId: number, body: UpdateTeamMemberRequest) {
    return (await apiClient.patch<TeamMember>(`/teams/${id}/members/${userId}`, body)).data
  },
  async resetMemberQuota(id: number, userId: number) {
    return (await apiClient.post<TeamMember>(`/teams/${id}/members/${userId}/reset-quota`)).data
  },
  async removeMember(id: number, userId: number) {
    return (await apiClient.delete<Message>(`/teams/${id}/members/${userId}`)).data
  },
  async leave(id: number) {
    return (await apiClient.post<Message>(`/teams/${id}/leave`)).data
  },
  async transferOwnership(id: number, body: TeamConfirmation & { target_user_id: number }) {
    return (await apiClient.post<Message>(`/teams/${id}/transfer-ownership`, body)).data
  },

  async previewInvitation(token: string) {
    return (await apiClient.get<TeamInvitationPreview>('/teams/invitations/preview', { params: { token } })).data
  },
  async listMyInvitations() {
    return (await apiClient.get<TeamInvitation[]>('/teams/invitations/mine')).data
  },
  async acceptInvitationByToken(token: string) {
    return (await apiClient.post<TeamInvitationAcceptResult>('/teams/invitations/accept', { token })).data
  },
  async acceptInvitationById(inviteId: number) {
    return (await apiClient.post<TeamInvitationAcceptResult>(`/teams/invitations/${inviteId}/accept`)).data
  },
  async declineInvitation(inviteId: number) {
    return (await apiClient.post<Message>(`/teams/invitations/${inviteId}/decline`)).data
  },
  async listInvitations(id: number, params?: TeamPageParams) {
    return (await apiClient.get<PaginatedResponse<TeamInvitation>>(`/teams/${id}/invitations`, { params })).data
  },
  async createInvitation(id: number, body: CreateTeamInvitationRequest) {
    return (await apiClient.post<TeamInvitation>(`/teams/${id}/invitations`, body)).data
  },
  async revokeInvitation(id: number, inviteId: number) {
    return (await apiClient.delete<Message>(`/teams/${id}/invitations/${inviteId}`)).data
  },

  async listUsage(id: number, params?: TeamUsageParams) {
    return (await apiClient.get<PaginatedResponse<TeamUsageLog>>(`/teams/${id}/usage`, { params })).data
  },
  async getUsageSummary(id: number, params?: TeamDateRange) {
    return (await apiClient.get<TeamUsageSummary>(`/teams/${id}/usage/summary`, { params })).data
  },
  async getMemberUsageBreakdown(id: number, params?: TeamDateRange) {
    return (await apiClient.get<TeamMemberUsage[]>(`/teams/${id}/usage/members`, { params })).data
  },

  async listApiKeys(id: number, params?: TeamAPIKeyParams) {
    return (await apiClient.get<PaginatedResponse<TeamAPIKey>>(`/teams/${id}/api-keys`, { params })).data
  },
  async createApiKey(id: number, body: CreateTeamAPIKeyRequest) {
    return (await apiClient.post<TeamAPIKey>(`/teams/${id}/api-keys`, body)).data
  },
  async updateApiKey(id: number, keyId: number, body: UpdateTeamAPIKeyRequest) {
    return (await apiClient.put<TeamAPIKey>(`/teams/${id}/api-keys/${keyId}`, body)).data
  },
  async deleteApiKey(id: number, keyId: number) {
    return (await apiClient.delete<Message>(`/teams/${id}/api-keys/${keyId}`)).data
  }
}

export const adminTeamsAPI = {
  async list(params?: AdminTeamListParams) {
    return (await apiClient.get<PaginatedResponse<AdminTeamListItem>>('/admin/teams', { params })).data
  },
  async getById(id: number) {
    return (await apiClient.get<AdminTeamDetail>(`/admin/teams/${id}`)).data
  },
  async update(id: number, body: UpdateTeamRequest) {
    return (await apiClient.put<Team>(`/admin/teams/${id}`, body)).data
  },
  async setStatus(id: number, status: TeamMutableStatus) {
    return (await apiClient.post<Team>(`/admin/teams/${id}/status`, { status })).data
  },
  async adjustBalance(id: number, body: TeamWalletRequest) {
    return (await apiClient.post<TeamWalletLedgerEntry>(`/admin/teams/${id}/balance`, body)).data
  },
  async listMembers(id: number) {
    return (await apiClient.get<TeamMember[]>(`/admin/teams/${id}/members`)).data
  },
  async removeMember(id: number, userId: number) {
    return (await apiClient.delete<Message>(`/admin/teams/${id}/members/${userId}`)).data
  },
  async listUsage(id: number, params?: TeamPageParams & TeamDateRange) {
    return (await apiClient.get<PaginatedResponse<TeamUsageLog>>(`/admin/teams/${id}/usage`, { params })).data
  },
  async getUsageSummary(id: number, params?: TeamDateRange) {
    return (await apiClient.get<TeamUsageSummary>(`/admin/teams/${id}/usage/summary`, { params })).data
  },
  async listLedger(id: number, params?: TeamPageParams) {
    return (await apiClient.get<PaginatedResponse<TeamWalletLedgerEntry>>(`/admin/teams/${id}/ledger`, { params })).data
  },
  async dissolve(id: number) {
    return (await apiClient.delete<TeamDissolveResult>(`/admin/teams/${id}`)).data
  },
  async listUserTeams(userId: number) {
    return (await apiClient.get<AdminUserTeamMembership[]>(`/admin/users/${userId}/teams`)).data
  }
}

export default teamsAPI
