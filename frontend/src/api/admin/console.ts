import { apiClient } from '@/api/client'
import type { ChannelModelPricing } from './channels'

export type Policy = 'theme' | 'gateway-ip-notice' | 'key-rotation-risk-ack' | 'admin-auth-probe'
export type PolicyValues = Record<string, string | number | boolean | string[] | Record<string, unknown>[]>
export interface AuditItem {
  id: string; source: string; network?: string; check_ip?: string; state: string; user_id?: number
  version: number; can_release: boolean; reason?: string
}
export interface ChannelState { revision: number; upstreams: { id: number; name: string }[] }
export interface ModelChannel { name: string; models: { name: string; platform: string; pricing: ChannelModelPricing | null }[] }
export interface KeyResult { id: number; user_id: number; name: string }
export interface TrafficWindow { start: string; end: string; timezone: string }
export interface QualityGroup { id: number; enabled: boolean }
export type UpstreamChange =
  | { action: 'create_upstream'; name: string }
  | { action: 'update_upstream'; upstream_id: number; name: string }
  | { action: 'delete_upstream'; upstream_id: number }

export const consoleAPI = {
  async policy(section: Policy) {
    return (await apiClient.get<PolicyValues>(`/admin/settings/${section}`)).data
  },
  async savePolicy(section: Policy, values: PolicyValues) {
    return (await apiClient.put<PolicyValues>(`/admin/settings/${section}`, values)).data
  },
  async audit(params: { source: string; state: string; ip: string }) {
    return (await apiClient.get<{ items: AuditItem[]; sources: { id: string }[] }>('/admin/settings/ip-audit', { params })).data
  },
  async release(item: AuditItem, reason: string) {
    // Target the entry by ID alone. The backend otherwise also removes all matching networks.
    if (!item.can_release || !item.id || !reason.trim()) throw new Error('Invalid release request')
    const { id, source, user_id, check_ip, version } = item
    await apiClient.post('/admin/settings/ip-audit/release', { id, source, user_id, check_ip, version, reason: reason.trim(), confirm: true })
  },
  async quality() {
    return (await apiClient.get<{ items: QualityGroup[] }>('/admin/quality-check/groups')).data.items
  },
  async updateQuality(id: number, enabled: boolean) {
    await apiClient.put(`/admin/quality-check/groups/${id}`, { enabled })
  },
  async plaza() {
    return (await apiClient.get<{ groups: ModelChannel[] }>('/admin/model-plaza')).data.groups
  },
  async channel(id: number) {
    return (await apiClient.get<ChannelState>(`/admin/channels/${id}/operations`)).data
  },
  async snapshot(id: number) {
    return (await apiClient.get<{ from: string; until: string }>('/admin/channels/operations/snapshot', { params: { channel_id: id } })).data
  },
  async changeChannel(id: number, revision: number, change: UpstreamChange) {
    return (await apiClient.post<ChannelState>(`/admin/channels/${id}/operations`, { ...change, revision })).data
  },
  async traffic(period: string) {
    const [window, health] = await Promise.all([
      apiClient.get<TrafficWindow>('/admin/usage/traffic', { params: { period, view: 'summary' } }),
      apiClient.get<{ checked_at: string }>('/admin/usage/traffic/health')
    ])
    // This backend reports constant zero counts and fixed health. Show only request metadata.
    return { ...window.data, checked: health.data.checked_at }
  },
  async keys(q: string, user_id?: number) {
    return (await apiClient.get<KeyResult[]>('/admin/usage/traffic/keys', { params: { q, user_id } })).data
  },
  async connections() {
    return (await apiClient.get<{ items: unknown[] }>('/admin/usage/connections')).data.items
  }
}
