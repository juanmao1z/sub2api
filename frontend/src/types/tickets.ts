export type TicketCategory = 'billing' | 'api' | 'account' | 'other'
export type TicketPriority = 'low' | 'normal' | 'high' | 'urgent'
export type TicketStatus = 'open' | 'in_progress' | 'waiting_user' | 'resolved' | 'closed'

export interface Ticket {
  id: number
  user_id: number
  subject: string
  description: string
  contact: string
  category: TicketCategory
  priority: TicketPriority
  status: TicketStatus
  order_id?: number
  assigned_to?: number
  first_response_due_at?: string
  resolution_due_at?: string
  last_message_id: number
  last_message_preview: string
  last_message_at: string
  unread_count: number
  user_name?: string
  user_email?: string
  created_at: string
  updated_at: string
}

export interface TicketAttachment {
  id: number
  file_name: string
  mime_type: string
  size_bytes: number
  width: number
  height: number
  created_at: string
}

export interface TicketMessage {
  id: number
  ticket_id: number
  kind: 'message' | 'event'
  author_role: 'user' | 'admin' | 'system'
  author_name?: string
  content: string
  attachments?: TicketAttachment[]
  event_type?: string
  event_data?: Record<string, unknown>
  created_at: string
}

export interface TicketRequester {
  id: number
  username: string
  email: string
  balance: number
  status: string
  created_at: string
  usage_stats_available: boolean
  today_tokens: number
  today_cost: number
  recharge_stats_available: boolean
  recharged_14d: number
}

export interface TicketDetail {
  ticket: Ticket
  messages: TicketMessage[]
  has_more: boolean
  requester?: TicketRequester
}

export interface TicketPage {
  items: Ticket[]
  total: number
  page: number
  page_size: number
  pages: number
}

export interface TicketStats {
  total: number
  open: number
  in_progress: number
  waiting_user: number
  resolved: number
  closed: number
  unread: number
  can_create: boolean
  balance_insufficient: boolean
  daily_used: number
  daily_limit: number
  next_create_at?: string
}

export interface TicketListParams {
  page?: number
  page_size?: number
  search?: string
  status?: TicketStatus | 'active' | 'unread'
  category?: TicketCategory
  priority?: TicketPriority
}

export interface AdminTicketListParams extends TicketListParams {
  assigned_to?: 'all' | 'unassigned' | number
}

interface TicketContent {
  content: string
  attachment_ids?: number[]
}

export interface CreateTicketRequest extends TicketContent {
  subject: string
  client_id?: string
  contact?: string
  category?: TicketCategory
  priority?: TicketPriority
  order_id?: number
}

export interface AdminCreateTicketRequest extends TicketContent {
  user_id: number
  subject?: string
}

export interface UpdateTicketRequest {
  status: 'open' | 'closed'
}

export interface AdminUpdateTicketRequest {
  status?: TicketStatus
  category?: TicketCategory
  priority?: TicketPriority
  assigned_to?: number
  clear_owner?: boolean
}

export interface TicketReplyRequest extends TicketContent {
  client_id?: string
  status?: UpdateTicketRequest['status']
}

export interface AdminTicketReplyRequest extends TicketContent {
  client_id?: string
  status?: TicketStatus
}
