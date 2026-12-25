import { enableAutoUnmount, flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import TicketsView from '@/views/admin/TicketsView.vue'
import TeamsView from '@/views/admin/TeamsView.vue'
import TicketThread from '../TicketThread.vue'
import TicketComposer from '../TicketComposer.vue'
import TeamDetail from '../TeamDetail.vue'
import TeamRecords from '../TeamRecords.vue'
import TeamSettings from '../TeamSettings.vue'

const { tickets, teams, app, push } = vi.hoisted(() => ({
  tickets: {
    list: vi.fn(), stats: vi.fn(), create: vi.fn(), update: vi.fn(), reply: vi.fn(), getById: vi.fn(),
    markRead: vi.fn(), uploadAttachment: vi.fn(), deletePendingAttachment: vi.fn(), getAttachment: vi.fn()
  },
  teams: {
    list: vi.fn(), getById: vi.fn(), listUserTeams: vi.fn(), update: vi.fn(), setStatus: vi.fn(), removeMember: vi.fn(),
    adjustBalance: vi.fn(), dissolve: vi.fn(), listUsage: vi.fn(), listLedger: vi.fn(), getUsageSummary: vi.fn()
  },
  app: { showError: vi.fn(), showSuccess: vi.fn() }, push: vi.fn()
}))
vi.mock('vue-router', () => ({ useRoute: () => ({ params: {} }), useRouter: () => ({ push }) }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ locale: { value: 'en' } }) }))
vi.mock('@/stores/app', () => ({ useAppStore: () => app }))
vi.mock('@/api/tickets', () => ({ adminTicketsAPI: tickets, MAX_TICKET_ATTACHMENTS: 4, MAX_TICKET_ATTACHMENT_BYTES: 5242880 }))
vi.mock('@/api/teams', () => ({ adminTeamsAPI: teams }))
vi.mock('@/components/layout/AppLayout.vue', () => ({ default: { template: '<main><slot /></main>' } }))
vi.mock('@/components/common/BaseDialog.vue', () => ({ default: {
  props: ['show', 'title'], template: '<section v-if="show" role="dialog" :aria-label="title"><slot /></section>'
} }))

const ticket = { id: 5, user_id: 8, status: 'open', category: 'billing', priority: 'normal', subject: 'Issue', last_message_id: 33, unread_count: 1 }
const detail = { ticket, messages: [{ id: 33, kind: 'message', author_role: 'user', content: 'Latest' }], has_more: true }
const team = {
  id: 11, name: 'Support', description: '', owner_user_id: 13, balance: 10, frozen_balance: 0, status: 'active',
  max_members: 15, max_api_keys: 8, daily_limit_usd: 3, monthly_limit_usd: null, allow_member_key_creation: true
} as const
const members = ['owner', 'member'].map((role, i) => ({ id: i, user_id: 13 + i, status: 'active', role, quota_used: 0 }))
const button = (wrapper: VueWrapper, text: string) => wrapper.findAll('button').find(node => node.text() === text)!
enableAutoUnmount(afterEach)
beforeEach(() => {
  vi.resetAllMocks()
  tickets.list.mockResolvedValue({ items: [ticket], total: 1, pages: 1 })
  tickets.stats.mockResolvedValue({ total: 9, closed: 2, unread: 3 })
  tickets.getById.mockResolvedValue(detail)
  tickets.update.mockResolvedValue(detail)
  tickets.deletePendingAttachment.mockResolvedValue({ deleted: true })
  teams.getById.mockResolvedValue({ team, members })
  teams.listLedger.mockResolvedValue({ items: [], total: 0 })
})

describe('admin tickets', () => {
  it('counts every non-closed status as active and sends numeric owner filters', async () => {
    const view = mount(TicketsView)
    await flushPromises()
    expect(view.findAll('.tabs .chip').map(node => node.text())).toEqual(['9', '7', '3', '2'])
    await view.findAll('.tabs button')[1].trigger('click')
    await view.get('select[aria-label="Assignee"]').setValue('id')
    await view.get('input[type="number"]').setValue('42')
    await view.get('form').trigger('submit')
    expect(tickets.list).toHaveBeenLastCalledWith(expect.objectContaining({ status: 'active', assigned_to: 42, page: 1 }))
    await flushPromises()
    await view.get('.ticket-row').trigger('click')
    expect(push).toHaveBeenCalledWith('/admin/tickets/5')
  })

  it('creates a proactive ticket with an uploaded image; rejects invalid counts and sizes', async () => {
    const view = mount(TicketComposer)
    const picker = view.get('input[type=file]')
    const image = new File(['test'], 'test.png', { type: 'image/png' })
    const upload = async (files: File[]) => {
      Object.defineProperty(picker.element, 'files', { configurable: true, value: files })
      await picker.trigger('change')
      await flushPromises()
    }
    await upload(Array(5).fill(image))
    await upload([new File([new Uint8Array(5242881)], 'big.png', { type: 'image/png' })])
    expect(tickets.uploadAttachment).not.toHaveBeenCalled()
    tickets.uploadAttachment.mockResolvedValue({ id: 21, file_name: 'test.png' })
    tickets.create.mockResolvedValue(detail)
    await upload([image])
    await view.get('input[type=number]').setValue('8')
    await view.get('textarea').setValue(' Hello ')
    await view.get('form').trigger('submit')
    await flushPromises()
    expect(tickets.create).toHaveBeenCalledWith({ user_id: 8, content: 'Hello', attachment_ids: [21] })
    expect(view.emitted('sent')).toHaveLength(1)
    view.unmount()
    expect(tickets.deletePendingAttachment).not.toHaveBeenCalled()
  })

  it('cleans up abandoned images and preserves the reply id on retry', async () => {
    const view = mount(TicketComposer, { props: { ticketId: 5 } })
    tickets.reply.mockRejectedValueOnce(new Error('timeout')).mockResolvedValueOnce(detail)
    await view.get('textarea').setValue('response')
    await view.get('form').trigger('submit')
    await flushPromises()
    await view.get('form').trigger('submit')
    await flushPromises()
    expect(tickets.reply.mock.calls[0][1].client_id).toBeTruthy()
    expect(tickets.reply.mock.calls[1]).toEqual(tickets.reply.mock.calls[0])
    const picker = view.get('input[type=file]')
    Object.defineProperty(picker.element, 'files', { value: [new File(['a'], 'a.png', { type: 'image/png' })] })
    tickets.uploadAttachment.mockResolvedValue({ id: 91, file_name: 'a.png' })
    await picker.trigger('change')
    await flushPromises()
    view.unmount()
    expect(tickets.deletePendingAttachment).toHaveBeenCalledWith(91)
  })

  it('marks the latest message, pages backward and patches only changed attributes', async () => {
    const view = mount(TicketThread, { props: { id: 5 } })
    await flushPromises()
    expect(tickets.markRead).toHaveBeenCalledWith(5, 33)
    tickets.getById.mockResolvedValueOnce({ ...detail, messages: [{ ...detail.messages[0], id: 2, content: 'Earlier' }] })
    await button(view, 'Load earlier messages').trigger('click')
    await flushPromises()
    expect(tickets.getById).toHaveBeenLastCalledWith(5, 33)
    expect(view.findAll('.bubble').map(node => node.text())).toEqual(['Earlier', 'Latest'])
    await button(view, 'Manage').trigger('click')
    const form = view.get('[role=dialog] form')
    await form.get('input').setValue('16')
    await form.findAll('select')[1].setValue('api')
    await form.findAll('select')[2].setValue('urgent')
    await form.trigger('submit')
    expect(tickets.update).toHaveBeenCalledWith(5, { assigned_to: 16, category: 'api', priority: 'urgent' })
  })

  it('clears an existing assignment and prevents replies on closed tickets', async () => {
    tickets.getById.mockResolvedValueOnce({ ...detail, ticket: { ...ticket, assigned_to: 42, status: 'closed' } })
    const view = mount(TicketThread, { props: { id: 5 } })
    await flushPromises()
    expect(view.find('textarea').exists()).toBe(false)
    await button(view, 'Manage').trigger('click')
    await button(view, 'Unassigned').trigger('click')
    await view.get('[role=dialog] form').trigger('submit')
    expect(tickets.update).toHaveBeenCalledWith(5, { clear_owner: true })
  })
})

describe('admin teams', () => {
  it('includes deleted records for the dissolved filter; ignores stale list results', async () => {
    let resolve!: (value: unknown) => void
    teams.list.mockReturnValueOnce(new Promise(done => { resolve = done })).mockResolvedValueOnce({ items: [], total: 0 })
    const view = mount(TeamsView)
    await view.get('select').setValue('dissolved')
    await view.get('form').trigger('submit')
    await flushPromises()
    resolve({ items: [{ ...team, daily_usage_usd: 0, monthly_usage_usd: 0 }], total: 1 })
    await flushPromises()
    expect(teams.list).toHaveBeenLastCalledWith(expect.objectContaining({ status: 'dissolved', include_deleted: true }))
    expect(view.text()).not.toContain('Support')
  })

  it('separates explicit zero from clearing a spend cap', async () => {
    const view = mount(TeamSettings, { props: { team: team as never, readonly: false } })
    const fields = view.findAll('input[type=number]')
    await fields[2].setValue('')
    await fields[3].setValue('0')
    await view.get('form').trigger('submit')
    const [id, body] = teams.update.mock.calls[0]
    expect(id).toBe(11)
    expect(body).toMatchObject({ clear_daily_limit: true, monthly_limit_usd: 0 })
    expect(body).not.toHaveProperty('daily_limit_usd')
    expect(body).not.toHaveProperty('clear_monthly_limit')
  })

  it('protects owners and uses member user IDs when removing', async () => {
    const view = mount(TeamDetail, { props: { id: 11 } })
    await flushPromises()
    expect(view.findAll('tbody button')).toHaveLength(1)
    await button(view, 'Remove').trigger('click')
    expect(teams.removeMember).not.toHaveBeenCalled()
    await view.get('form').trigger('submit')
    expect(teams.removeMember).toHaveBeenCalledWith(11, 14)
  })

  it('guards against overdrafts and reuses the reference on adjustment retries', async () => {
    const view = mount(TeamDetail, { props: { id: 11 } })
    teams.adjustBalance.mockRejectedValueOnce(new Error('timeout')).mockResolvedValueOnce({ team_balance_after: 6 })
    await flushPromises()
    await button(view, 'Adjust balance').trigger('click')
    const form = view.get('form')
    await form.get('input').setValue('-11')
    await form.trigger('submit')
    expect(teams.adjustBalance).not.toHaveBeenCalled()
    await form.get('input').setValue('-4')
    await form.trigger('submit')
    await flushPromises()
    await form.trigger('submit')
    await flushPromises()
    expect(teams.adjustBalance.mock.calls[0][1]).toMatchObject({ amount: -4, ref_id: expect.any(String) })
    expect(teams.adjustBalance.mock.calls[0]).toEqual(teams.adjustBalance.mock.calls[1])
    expect(teams.listLedger).toHaveBeenCalledWith(11, { page: 1, page_size: 10 })
  })

  it('applies the same date range to summary and paginated logs', async () => {
    teams.getUsageSummary.mockResolvedValue({ actual_cost: 2 })
    teams.listUsage.mockResolvedValue({ items: [], total: 0 })
    const view = mount(TeamRecords, { props: { id: 11, kind: 'usage' } })
    await flushPromises()
    await view.findAll('input')[0].setValue('2026-10-03')
    await view.findAll('input')[1].setValue('2026-10-07')
    await view.get('form').trigger('submit')
    const range = { start_date: '2026-10-03', end_date: '2026-10-07' }
    expect(teams.getUsageSummary).toHaveBeenLastCalledWith(11, range)
    expect(teams.listUsage).toHaveBeenLastCalledWith(11, { ...range, page: 1, page_size: 10 })
  })
})
