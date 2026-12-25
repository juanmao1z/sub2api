import type { TicketCategory, TicketPriority, TicketStatus } from '@/types/tickets'

export const categories: TicketCategory[] = ['api', 'billing', 'account', 'other']
export const priorities: TicketPriority[] = ['low', 'normal', 'high', 'urgent']
export const statuses: TicketStatus[] = ['open', 'in_progress', 'waiting_user', 'resolved', 'closed']
