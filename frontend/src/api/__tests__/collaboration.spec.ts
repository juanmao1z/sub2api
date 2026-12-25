import { beforeEach, describe, expect, it, vi } from 'vitest'
import { teamsAPI, adminTeamsAPI } from '../teams'
import { ticketsAPI, adminTicketsAPI } from '../tickets'

const http = vi.hoisted(() => ({
  get: vi.fn(), post: vi.fn(), put: vi.fn(), patch: vi.fn(), delete: vi.fn()
}))
vi.mock('../client', () => ({ apiClient: http }))

beforeEach(() => {
  for (const method of Object.values(http)) method.mockReset().mockResolvedValue({ data: {} })
})

describe('team contracts', () => {
  it('keeps token preview, token acceptance and invitation ID actions distinct', async () => {
    const token = 'abc+xyz'
    http.get.mockResolvedValueOnce({ data: { team_id: 7, valid: true } })
    expect(await teamsAPI.previewInvitation(token)).toEqual({ team_id: 7, valid: true })
    await teamsAPI.listMyInvitations()
    await teamsAPI.acceptInvitationByToken(token)
    await teamsAPI.acceptInvitationById(2)
    await teamsAPI.declineInvitation(3)
    expect(http.get.mock.calls).toEqual([
      ['/teams/invitations/preview', { params: { token } }], ['/teams/invitations/mine']
    ])
    expect(http.post.mock.calls).toEqual([
      ['/teams/invitations/accept', { token }], ['/teams/invitations/2/accept'], ['/teams/invitations/3/decline']
    ])
  })

  it('uses member user IDs, key IDs and DELETE body verification', async () => {
    const verification = { method: 'totp', totp_code: '123456' } as const
    await teamsAPI.updateMember(7, 2, { quota_limit: 0 })
    await teamsAPI.resetMemberQuota(7, 2)
    await teamsAPI.updateApiKey(7, 3, { regenerate_key: true, verification })
    await teamsAPI.dissolve(7, { verification })
    expect(http.patch).toHaveBeenCalledWith('/teams/7/members/2', { quota_limit: 0 })
    expect(http.post).toHaveBeenCalledWith('/teams/7/members/2/reset-quota')
    expect(http.put).toHaveBeenCalledWith('/teams/7/api-keys/3', { regenerate_key: true, verification })
    expect(http.delete).toHaveBeenCalledWith('/teams/7', { data: { verification } })
  })

  it('keeps admin edits and ledger paths separate from user operations', async () => {
    const changes = { clear_daily_limit: true }
    const params = { page: 2 }
    await teamsAPI.update(7, changes)
    await adminTeamsAPI.update(7, changes)
    await teamsAPI.listLedger(7, params)
    await adminTeamsAPI.listLedger(7, params)
    await adminTeamsAPI.listUserTeams(5)
    expect(http.patch).toHaveBeenCalledWith('/teams/7', changes)
    expect(http.put).toHaveBeenCalledWith('/admin/teams/7', changes)
    expect(http.get.mock.calls).toEqual([
      ['/teams/7/wallet/ledger', { params }], ['/admin/teams/7/ledger', { params }], ['/admin/users/5/teams']
    ])
  })
})

describe('ticket contracts', () => {
  it('sends scoped filters, proactive creation and owner changes to admin endpoints', async () => {
    await adminTicketsAPI.list({ status: 'active', assigned_to: 'unassigned' })
    await adminTicketsAPI.create({ user_id: 8, content: 'Check settings' })
    const changes = { category: 'api', priority: 'urgent', assigned_to: 9 } as const
    await adminTicketsAPI.update(4, changes)
    await adminTicketsAPI.update(4, { clear_owner: true })
    expect(http.get).toHaveBeenCalledWith('/admin/tickets', { params: { status: 'active', assigned_to: 'unassigned' } })
    expect(http.post).toHaveBeenCalledWith('/admin/tickets', { user_id: 8, content: 'Check settings' })
    expect(http.patch.mock.calls).toEqual([['/admin/tickets/4', changes], ['/admin/tickets/4', { clear_owner: true }]])
  })

  it.each([['/tickets', ticketsAPI], ['/admin/tickets', adminTicketsAPI]] as const)(
    'paginates messages, replies, marks read and transfers images under %s', async (base, api) => {
      const file = new File(['image'], 'test.png', { type: 'image/png' })
      await api.stats()
      await api.getById(9, 80)
      await api.uploadAttachment(file)
      await api.deletePendingAttachment(8)
      const reply = { content: '', attachment_ids: [1, 2, 3, 4], client_id: 'unique' }
      await api.reply(9, reply)
      await api.markRead(9, 81)
      http.get.mockResolvedValueOnce({ data: file })
      expect(await api.getAttachment(9, 3)).toBe(file)
      expect(http.get.mock.calls).toEqual([
        [`${base}/stats`], [`${base}/9`, { params: { before_id: 80 } }],
        [`${base}/9/attachments/3`, { responseType: 'blob' }]
      ])
      expect(http.post.mock.calls[0][1].get('file')).toBe(file)
      expect(http.post.mock.calls).toEqual([
        [`${base}/attachments`, expect.any(FormData), { headers: { 'Content-Type': 'multipart/form-data' } }],
        [`${base}/9/replies`, reply], [`${base}/9/read`, { last_message_id: 81 }]
      ])
      expect(http.delete).toHaveBeenCalledWith(`${base}/attachments/8`)
    }
  )

  it('rejects more than 4 images or a file larger than 5 MiB before sending', async () => {
    const message = { content: '', attachment_ids: [1, 2, 3, 4, 5] }
    await expect(ticketsAPI.create({ ...message, subject: 'test' })).rejects.toThrow(RangeError)
    await expect(adminTicketsAPI.reply(1, message)).rejects.toThrow(RangeError)
    const file = new File([new Uint8Array(5 * 1024 * 1024 + 1)], 'large.png')
    await expect(ticketsAPI.uploadAttachment(file)).rejects.toThrow(RangeError)
    expect(http.post).not.toHaveBeenCalled()
  })
})
