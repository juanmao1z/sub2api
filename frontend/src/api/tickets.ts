import { apiClient } from './client'
import type {
  AdminCreateTicketRequest, AdminTicketListParams, AdminTicketReplyRequest, AdminUpdateTicketRequest,
  CreateTicketRequest, TicketAttachment, TicketDetail, TicketListParams, TicketPage,
  TicketReplyRequest, TicketStats, UpdateTicketRequest
} from '@/types/tickets'

export const MAX_TICKET_ATTACHMENTS = 4
export const MAX_TICKET_ATTACHMENT_BYTES = 5 * 1024 * 1024

function checkAttachments(ids?: number[]) {
  if (ids && ids.length > MAX_TICKET_ATTACHMENTS) {
    throw new RangeError('A ticket message may contain at most 4 images')
  }
}

// Both audiences share message, cursor and attachment semantics, but not write permissions.
function ticketClient<
  List extends TicketListParams,
  Create extends CreateTicketRequest | AdminCreateTicketRequest,
  Reply extends AdminTicketReplyRequest,
  Update extends AdminUpdateTicketRequest
>(base: '/tickets' | '/admin/tickets') {
  return {
    async list(params?: List) {
      return (await apiClient.get<TicketPage>(base, { params })).data
    },
    async stats() {
      return (await apiClient.get<TicketStats>(`${base}/stats`)).data
    },
    async create(body: Create) {
      checkAttachments(body.attachment_ids)
      return (await apiClient.post<TicketDetail>(base, body)).data
    },
    async getById(id: number, beforeId?: number) {
      return (await apiClient.get<TicketDetail>(`${base}/${id}`, { params: { before_id: beforeId } })).data
    },
    async update(id: number, body: Update) {
      return (await apiClient.patch<TicketDetail>(`${base}/${id}`, body)).data
    },
    async reply(id: number, body: Reply) {
      checkAttachments(body.attachment_ids)
      return (await apiClient.post<TicketDetail>(`${base}/${id}/replies`, body)).data
    },
    async markRead(id: number, lastMessageId: number) {
      return (await apiClient.post<{ ticket_id: number; last_message_id: number }>(
        `${base}/${id}/read`, { last_message_id: lastMessageId }
      )).data
    },
    async uploadAttachment(file: File) {
      if (file.size > MAX_TICKET_ATTACHMENT_BYTES) throw new RangeError('Ticket image exceeds 5 MiB')
      const form = new FormData()
      form.append('file', file)
      return (await apiClient.post<TicketAttachment>(`${base}/attachments`, form, {
        headers: { 'Content-Type': 'multipart/form-data' }
      })).data
    },
    async deletePendingAttachment(attachmentId: number) {
      return (await apiClient.delete<{ deleted: boolean }>(`${base}/attachments/${attachmentId}`)).data
    },
    async getAttachment(id: number, attachmentId: number) {
      return (await apiClient.get<Blob>(`${base}/${id}/attachments/${attachmentId}`, {
        responseType: 'blob'
      })).data
    }
  }
}

export const ticketsAPI = ticketClient<
  TicketListParams, CreateTicketRequest, TicketReplyRequest, UpdateTicketRequest
>('/tickets')

export const adminTicketsAPI = ticketClient<
  AdminTicketListParams, AdminCreateTicketRequest, AdminTicketReplyRequest, AdminUpdateTicketRequest
>('/admin/tickets')

export default ticketsAPI
