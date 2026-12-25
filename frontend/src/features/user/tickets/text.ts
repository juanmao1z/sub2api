import { useI18n } from 'vue-i18n'
import type { TicketCategory, TicketPriority, TicketStatus } from '@/types/tickets'

export const categories: TicketCategory[] = ['billing', 'api', 'account', 'other']
export const priorities: TicketPriority[] = ['low', 'normal', 'high', 'urgent']

const labels: Record<TicketCategory | TicketPriority | TicketStatus, [string, string]> = {
  billing: ['账单与充值', 'Billing'], api: ['API 接入', 'API'], account: ['账号', 'Account'], other: ['其他', 'Other'],
  low: ['低', 'Low'], normal: ['普通', 'Normal'], high: ['高', 'High'], urgent: ['紧急', 'Urgent'],
  open: ['待处理', 'Open'], in_progress: ['处理中', 'In progress'], waiting_user: ['待回复', 'Awaiting your reply'],
  resolved: ['已解决', 'Resolved'], closed: ['已关闭', 'Closed']
}

export function useTicketText() {
  const { locale } = useI18n()
  const text = (zh: string, en: string) => locale.value.startsWith('zh') ? zh : en
  const label = (value: keyof typeof labels) => labels[value] ? text(...labels[value]) : value
  const errorText = (error: unknown) => {
    if (error && typeof error === 'object' && 'message' in error && typeof error.message === 'string' && error.message) {
      return error.message
    }
    return text('请求失败，请重试', 'Request failed. Please try again.')
  }
  return { text, label, errorText }
}
