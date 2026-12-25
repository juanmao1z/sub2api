import { beforeEach, describe, it, expect, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { reactive } from 'vue'
import { ticketsAPI } from '@/api/tickets'
import TicketsView from '@/views/user/TicketsView.vue'
import TicketComposer from '../TicketComposer.vue'
import TicketImage from '../TicketImage.vue'

const route = reactive({ params: { id: '' } })
vi.mock('vue-router', () => ({ useRoute: () => route, useRouter: () => ({ push: vi.fn() }) }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ locale: { value: 'en' } }) }))
vi.mock('@/utils/format', () => ({ formatDateTimeToMinute: (value: string) => value }))
vi.mock('@/components/layout/AppLayout.vue', () => ({ default: { template: '<main><slot /></main>' } }))
vi.mock('@/components/common/BaseDialog.vue', () => ({ default: { template: '<div />' } }))
vi.mock('@/api/tickets', () => ({
  MAX_TICKET_ATTACHMENTS: 4, MAX_TICKET_ATTACHMENT_BYTES: 5242880,
  ticketsAPI: {
    list: vi.fn(), stats: vi.fn(), getById: vi.fn(), update: vi.fn(), markRead: vi.fn(), create: vi.fn(), reply: vi.fn(),
    uploadAttachment: vi.fn(), deletePendingAttachment: vi.fn(), getAttachment: vi.fn()
  }
}))

const detail = (id: number, status = 'open') => ({
  ticket: { id, subject: `Issue ${id}`, category: 'other', priority: 'normal', status, unread_count: 1, last_message_id: 12 },
  messages: [{ id: 12, content: 'Latest' }], has_more: true
})
const mountPage = () => mount(TicketsView, { global: { stubs: { RouterLink: true } } })
beforeEach(() => {
  vi.resetAllMocks()
  route.params.id = ''
  vi.mocked(ticketsAPI.stats).mockResolvedValue({ total: 10, unread: 3, closed: 4, can_create: true } as never)
  vi.mocked(ticketsAPI.list).mockResolvedValue({ items: [], pages: 1 } as never)
  vi.mocked(ticketsAPI.getById).mockImplementation(async id => detail(id) as never)
})

describe('Ticket inbox', () => {
  it('shows counts including resolved in active, and queries the selected status', async () => {
    const wrapper = mountPage()
    await flushPromises()
    const tabs = wrapper.findAll('nav button')
    expect(tabs.map(tab => tab.get('span').text())).toEqual(['10', '3', '6', '4'])
    await tabs[2].trigger('click')
    expect(ticketsAPI.list).toHaveBeenLastCalledWith(expect.objectContaining({ status: 'active', page: 1 }))
    wrapper.unmount()
  })

  it('ignores stale messages and only marks the visible ticket as read', async () => {
    let finish!: (value: never) => void
    vi.mocked(ticketsAPI.getById).mockReturnValueOnce(new Promise(resolve => { finish = resolve }))
    route.params.id = '5'
    const wrapper = mountPage()
    route.params.id = '6'
    await flushPromises()
    finish(detail(5) as never)
    await flushPromises()
    expect(wrapper.get('h3').text()).toBe('Issue 6')
    expect(ticketsAPI.markRead).toHaveBeenCalledTimes(1)
    expect(ticketsAPI.markRead).toHaveBeenCalledWith(6, 12)
    wrapper.unmount()
  })

  it('uses message cursors and sends only close/reopen patches', async () => {
    route.params.id = '5'
    const wrapper = mountPage()
    await flushPromises()
    vi.mocked(ticketsAPI.getById).mockResolvedValueOnce({ messages: [{ id: 8, content: 'Earlier' }], has_more: false } as never)
    await wrapper.get('.thread button').trigger('click')
    await flushPromises()
    expect(ticketsAPI.getById).toHaveBeenLastCalledWith(5, 12)
    expect(wrapper.findAll('.bubble').map(item => item.text())).toEqual(['Earlier', 'Latest'])
    vi.mocked(ticketsAPI.update).mockResolvedValueOnce(detail(5, 'closed') as never).mockResolvedValueOnce(detail(5) as never)
    await wrapper.get('.tickets-detail header button').trigger('click')
    await flushPromises()
    expect(wrapper.find('textarea').exists()).toBe(false)
    await wrapper.get('.tickets-detail header button').trigger('click')
    await flushPromises()
    expect(ticketsAPI.update).toHaveBeenNthCalledWith(1, 5, { status: 'closed' })
    expect(ticketsAPI.update).toHaveBeenNthCalledWith(2, 5, { status: 'open' })
    wrapper.unmount()
  })

  it('rejects oversized, non-image, and excess files; deletes only pending uploads', async () => {
    const wrapper = mount(TicketComposer, { props: { ticketId: 2 } })
    const input = wrapper.get('input[type=file]')
    async function select(files: File[]) {
      Object.defineProperty(input.element, 'files', { configurable: true, value: files })
      await input.trigger('change')
      await flushPromises()
    }
    const image = new File(['a'], 'a.png', { type: 'image/png' })
    await select([new File(['a'], 'a.exe')])
    await select(Array(5).fill(image))
    await select([new File([new Uint8Array(5242881)], 'a.png', { type: 'image/png' })])
    expect(ticketsAPI.uploadAttachment).not.toHaveBeenCalled()
    vi.mocked(ticketsAPI.uploadAttachment).mockResolvedValue({ id: 44, file_name: 'a.png' } as never)
    vi.mocked(ticketsAPI.deletePendingAttachment).mockResolvedValue({ deleted: true })
    await select([image])
    await wrapper.get('button[aria-label="Remove a.png"]').trigger('click')
    await flushPromises()
    expect(ticketsAPI.deletePendingAttachment).toHaveBeenCalledWith(44)
    await select([image])
    vi.mocked(ticketsAPI.reply).mockResolvedValue(detail(2) as never)
    await wrapper.get('form').trigger('submit')
    await flushPromises()
    expect(ticketsAPI.reply).toHaveBeenCalledWith(2, expect.objectContaining({ attachment_ids: [44], content: '' }))
    wrapper.unmount()
    expect(ticketsAPI.deletePendingAttachment).toHaveBeenCalledTimes(1)
  })

  it('uses the authenticated attachment client and releases object URLs', async () => {
    const createObjectURL = vi.fn(() => 'blob:ticket-attachment')
    const revokeObjectURL = vi.fn()
    vi.stubGlobal('URL', { createObjectURL, revokeObjectURL })
    try {
      const blob = new Blob(['image'], { type: 'image/png' })
      vi.mocked(ticketsAPI.getAttachment).mockResolvedValue(blob)
      const wrapper = mount(TicketImage, { props: { ticketId: 12, file: { id: 15, file_name: 'info.png', size_bytes: 1200 } as never } })
      await wrapper.get('button').trigger('click')
      await flushPromises()
      expect(ticketsAPI.getAttachment).toHaveBeenCalledWith(12, 15)
      expect(createObjectURL).toHaveBeenCalledWith(blob)
      wrapper.unmount()
      expect(revokeObjectURL).toHaveBeenCalledWith('blob:ticket-attachment')
    } finally { vi.unstubAllGlobals() }
  })

  it('retries an unchanged creation with its original client ID', async () => {
    const wrapper = mount(TicketComposer)
    await wrapper.get('[name=subject]').setValue('Topic')
    await wrapper.get('textarea').setValue('Question')
    vi.mocked(ticketsAPI.create).mockRejectedValueOnce(new Error('Offline')).mockResolvedValueOnce(detail(1) as never)
    await wrapper.get('form').trigger('submit')
    await flushPromises()
    expect(wrapper.get('[role=alert]').text()).toBe('Offline')
    await wrapper.get('form').trigger('submit')
    await flushPromises()
    const calls = vi.mocked(ticketsAPI.create).mock.calls
    expect(calls[0][0]).toEqual(expect.objectContaining({ subject: 'Topic', content: 'Question', client_id: expect.any(String) }))
    expect(calls[1]).toEqual(calls[0])
    expect(wrapper.emitted('sent')).toHaveLength(1)
    wrapper.unmount()
  })
})
