import { createMemoryHistory, createRouter } from 'vue-router'
import { describe, expect, it, vi } from 'vitest'
import { userRoutes } from '@/router/userRoutes'

const settings = vi.hoisted(() => ({
  publicSettingsLoaded: false, cachedPublicSettings: { teams_enabled: false }, fetchPublicSettings: vi.fn(),
}))
vi.mock('@/stores/app', () => ({ useAppStore: () => settings }))

const router = createRouter({
  history: createMemoryHistory(),
  routes: [...userRoutes, { path: '/dashboard', component: { template: '<div />' } }],
})

describe('user console route extensions', () => {
  it('requires auth for personal records and permits guest invitation previews', () => {
    for (const path of ['/tickets', '/tickets/123', '/teams', '/teams/123', '/security']) {
      expect(router.resolve(path).meta.requiresAuth).toBe(true)
    }
    expect(router.resolve('/tickets/123').params.id).toBe('123')
    expect(router.resolve('/teams/invite/abc-1').meta.requiresAuth).toBe(false)
    expect(userRoutes.some(route => route.path === '/traffic')).toBe(false)
  })

  it('checks public settings before loading a disabled team workspace', async () => {
    await router.push('/teams/123')
    expect(settings.fetchPublicSettings).toHaveBeenCalledOnce()
    expect(router.currentRoute.value.path).toBe('/dashboard')
  })
})
