import { reactive, nextTick } from 'vue'
import { describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import AppHeader from '@/components/layout/AppHeader.vue'

const auth = reactive({ user: { balance: 42.5 } as { balance: number } | null, isAdmin: false, isSimpleMode: false })
vi.mock('@/stores', () => ({
  useAppStore: () => ({ docUrl: '', cachedPublicSettings: {} }),
  useAuthStore: () => auth,
  useAdminSettingsStore: () => ({}),
}))
vi.mock('vue-router', () => ({ useRoute: () => ({ name: 'Usage', meta: { title: 'Usage' } }) }))
vi.mock('vue-i18n', async importOriginal => ({
  ...await importOriginal<typeof import('vue-i18n')>(),
  useI18n: () => ({ t: (key: string) => key }),
}))
vi.mock('@/stores/app', () => ({ useAppStore: () => ({ cachedPublicSettings: { subscription_enabled: false } }) }))
vi.mock('@/components/common/AnnouncementBell.vue', () => ({ default: { template: '<div />' } }))
vi.mock('@/components/common/SubscriptionProgressMini.vue', () => ({ default: { template: '<div />' } }))
vi.mock('@/components/layout/UserMenu.vue', () => ({ default: { template: '<div />' } }))

describe('Usage header', () => {
  it('keeps dates alongside a live personal balance and hides the wallet for admin, simple mode and guests', async () => {
    const wrapper = mount(AppHeader, { slots: { badges: '<span>2026-05-08 / 2026-05-09</span>' } })
    const row = wrapper.get('.header-context')
    expect(row.text()).toContain('2026-05-08 / 2026-05-09')
    expect(row.get('.header-balance').text()).toContain('userConsole.currentBalance')
    expect(row.get('.header-balance').text()).toContain('$42.5000')
    auth.user = { balance: 0 }
    await nextTick()
    expect(row.get('.header-balance').text()).toContain('$0.0000')
    auth.isAdmin = true
    await nextTick()
    expect(row.find('.header-balance').exists()).toBe(false)
    auth.isAdmin = false
    auth.isSimpleMode = true
    await nextTick()
    expect(row.find('.header-balance').exists()).toBe(false)
    auth.isSimpleMode = false
    auth.user = null
    await nextTick()
    expect(row.find('.header-balance').exists()).toBe(false)
    expect(row.text()).toBe('2026-05-08 / 2026-05-09')
    wrapper.unmount()
  })
})
