import { describe, it, expect, vi, beforeEach } from 'vitest'
import { createRouter, createMemoryHistory } from 'vue-router'
import { adminRoutes } from '@/router/adminRoutes'
import { apiClient } from '@/api/client'
import { consoleAPI } from '@/api/admin/console'
import en from '@/i18n/locales/en/adminConsole'
import zh from '@/i18n/locales/zh/adminConsole'

vi.mock('@/api/client', () => ({ apiClient: { get: vi.fn(), post: vi.fn(), put: vi.fn() } }))

const router = createRouter({ history: createMemoryHistory(), routes: adminRoutes })
beforeEach(() => vi.clearAllMocks())

describe('admin console routes', () => {
  it('gates every view and pairs both locale labels', () => {
    for (const route of adminRoutes.filter(r => r.component)) {
      expect(route.meta).toMatchObject({ requiresAuth: true, requiresAdmin: true })
      const label = route.meta?.titleKey?.split('.')[1] as keyof typeof en
      expect(en[label]).toBeTruthy()
      expect(zh[label]).toBeTruthy()
    }
    expect(adminRoutes.every(r => r.path.startsWith('/admin/'))).toBe(true)
    expect(new Set(adminRoutes.map(r => r.path)).size).toBe(adminRoutes.length)
  })
  it('resolves numeric ticket detail and applies the risk feature gate', () => {
    expect(router.resolve('/admin/tickets').name).toEqual(router.resolve('/admin/tickets/123').name)
    expect(router.resolve('/admin/tickets/123').params.id).toBe('123')
    for (const suffix of ['keys', 'settings', 'records']) {
      expect(router.resolve(`/admin/risk-control/${suffix}`).meta.requiresRiskControl).toBe(true)
    }
  })
})

describe('admin API boundaries', () => {
  it('rejects broad or unconfirmed restriction removals and sends an exact ID', async () => {
    const row = { id: 'A', network: '192.0.2.0/24', source: 'login_failures', state: 'blocked', can_release: true, version: 1 }
    await expect(consoleAPI.release({ ...row, can_release: false }, 'reason')).rejects.toThrow()
    await expect(consoleAPI.release(row, ' ')).rejects.toThrow()
    expect(apiClient.post).not.toHaveBeenCalled()
    await consoleAPI.release(row, ' checked ')
    expect(apiClient.post).toHaveBeenCalledWith('/admin/settings/ip-audit/release', expect.objectContaining({ id: 'A', reason: 'checked', confirm: true }))
    expect(vi.mocked(apiClient.post).mock.calls[0][1]).not.toHaveProperty('network')
  })
  it('uses only admin traffic paths and does not surface synthetic health as live', async () => {
    vi.mocked(apiClient.get).mockResolvedValueOnce({ data: { period: 'week' } }).mockResolvedValueOnce({ data: { status: 'healthy', checked_at: 'then' } }).mockResolvedValueOnce({ data: [] })
    expect(await consoleAPI.traffic('week')).toEqual({ period: 'week', checked: 'then' })
    await consoleAPI.keys('test', 9)
    expect(vi.mocked(apiClient.get).mock.calls.map(c => c[0])).toEqual(['/admin/usage/traffic', '/admin/usage/traffic/health', '/admin/usage/traffic/keys'])
  })
  it('round-trips channel revisions and explicit disabled quality overrides', async () => {
    vi.mocked(apiClient.post).mockResolvedValueOnce({ data: { revision: 6, upstreams: [] } })
    const change = { action: 'delete_upstream', upstream_id: 17 } as const
    expect((await consoleAPI.changeChannel(23, 5, change)).revision).toBe(6)
    expect(apiClient.post).toHaveBeenCalledWith('/admin/channels/23/operations', { ...change, revision: 5 })
    await consoleAPI.updateQuality(14, false)
    expect(apiClient.put).toHaveBeenCalledWith('/admin/quality-check/groups/14', { enabled: false })
  })
})
