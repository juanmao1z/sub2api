import { apiClient } from './client'

export interface WatchNotification {
  id: number
  title: string
  content: string
  created_at: string
  read_at?: string | null
}

interface SubscriptionUpdate {
  group_id: number
  subscribed: boolean
  group_ids: number[]
}

export const groupWatchAPI = {
  async subscriptions(signal?: AbortSignal) {
    const { data } = await apiClient.get<{ group_ids: number[] }>('/group-watch/subscriptions', { signal })
    return data.group_ids
  },
  async setSubscribed(groupId: number, subscribe: boolean) {
    const url = `/group-watch/subscriptions/${groupId}`
    const { data } = subscribe
      ? await apiClient.put<SubscriptionUpdate>(url)
      : await apiClient.delete<SubscriptionUpdate>(url)
    return data.group_ids
  },
  async summary(signal?: AbortSignal) {
    const { data } = await apiClient.get<{ total: number; unread: number }>('/group-watch/notifications/summary', { signal })
    return data
  },
  async notifications(signal?: AbortSignal) {
    const { data } = await apiClient.get<WatchNotification[]>('/group-watch/notifications', { params: { limit: 30 }, signal })
    return data
  },
  async markRead(id: number) {
    await apiClient.post(`/group-watch/notifications/${id}/read`)
  },
  async markAllRead() {
    await apiClient.post('/group-watch/notifications/read-all')
  },
}
