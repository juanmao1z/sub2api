import { flushPromises, mount } from '@vue/test-utils'
import { createMemoryHistory, createRouter } from 'vue-router'
import { describe, expect, it, vi } from 'vitest'
import KeysView from '@/views/user/KeysView.vue'
import RotateKeysDialog from './RotateKeysDialog.vue'
import { keysAPI, teamsAPI, authAPI } from '@/api'

vi.mock('@/components/layout/AppLayout.vue', () => ({ default: { name: 'AppLayout' } }))
vi.mock('vue-i18n', async () => ({ ...await vi.importActual('vue-i18n'), useI18n: () => ({ t: (key: string) => key, locale: { value: 'en' } }) }))
vi.mock('@/stores/app', () => ({ useAppStore: () => ({ showError: vi.fn() }) }))
vi.mock('@/stores/onboarding', () => ({ useOnboardingStore: () => ({ isCurrentStep: () => false }) }))
vi.mock('@/composables/useClipboard', () => ({ useClipboard: () => ({ copyToClipboard: vi.fn() }) }))
vi.mock('@/api', () => ({
  teamsAPI: { list: vi.fn().mockResolvedValue([{ id: 7, name: 'Team A', api_key_count: 1, max_api_keys: 10 }]) },
  keysAPI: {
    list: vi.fn().mockResolvedValue({ items: [{ id: 11, name: 'Test', key: 'sk-example-test-fixture', status: 'active', created_at: '2026-05-01T12:00:00Z', current_concurrency: 1 }], total: 1, pages: 1 }),
    overview: vi.fn().mockResolvedValue({ total: 1, active: 1, items: [{ id: 11, cost_24h: 2 }] }),
    getTwoFactorPolicy: vi.fn().mockResolvedValue({ feature_enabled: true, totp_enabled: false }),
    getRotationGate: vi.fn().mockResolvedValue({ pending_key_count: 1 }),
    concurrency: vi.fn().mockResolvedValue([{ id: 11, current_concurrency: 3 }]),
    batchRotate: vi.fn(),
  },
  authAPI: { getPublicSettings: vi.fn().mockResolvedValue({ api_base_url: '/api', teams_enabled: false }) },
  userGroupsAPI: { getAvailable: vi.fn().mockResolvedValue([]), getUserGroupRates: vi.fn().mockResolvedValue({}) },
  usageAPI: { getDashboardApiKeysUsage: vi.fn().mockResolvedValue({ stats: {} }) },
}))

const BaseDialog = { props: ['show'], template: '<div v-if="show"><slot /><slot name="footer" /></div>' }

describe('key workspace', () => {
  it('consumes create=1 on initial and same-page navigation and keeps all other query data', async () => {
    const router = createRouter({ history: createMemoryHistory(), routes: [{ path: '/:any(.*)', component: KeysView }] })
    await router.push('/keys?create=1&keep=1#list')
    const wrapper = mount(KeysView, { global: { plugins: [router], stubs: {
      AppLayout: { template: '<div><slot name="badges"/><slot/></div>' },
      TablePageLayout: { template: '<div><slot name="actions"/><slot name="filters"/><slot name="table"/></div>' },
      BaseDialog, ConfirmDialog: true, GroupBadge: true, GroupOptionItem: true,
      Icon: true, DataTable: true, SearchInput: true, Select: true, Pagination: true,
      UseKeyModal: true, BulkEditKeysModal: true, EndpointPopover: true, Teleport: true,
    } } })
    await flushPromises()
    expect(router.currentRoute.value.fullPath).toBe('/keys?keep=1#list')
    expect(wrapper.find('#key-form').exists()).toBe(true)
    expect(wrapper.getComponent({ name: 'DataTable' }).props('columns')).toHaveLength(10) // plus selection
    expect(wrapper.getComponent({ name: 'DataTable' }).props('data')[0].current_concurrency).toBe(3)
    expect(wrapper.getComponent({ name: 'EndpointPopover' }).props('customEndpoints')).toEqual([])
    expect(wrapper.get('[data-test="keys-rotation-count"]').text()).toContain('1')
    await wrapper.get('[data-test="two-factor-suggestion"] button').trigger('click')
    expect(wrapper.find('[data-test="two-factor-suggestion"]').exists()).toBe(false)
    await wrapper.get('#key-form input[type="text"]').setValue('Not submitted')
    await router.push('/keys?create=1&again=2')
    await flushPromises()
    expect(router.currentRoute.value.fullPath).toBe('/keys?again=2')
    expect((wrapper.get('#key-form input[type="text"]').element as HTMLInputElement).value).toBe('')
    wrapper.unmount()
  })

  it.each([true, false])('renders the responsive table and only loads team keys on demand (desktop: %s)', async desktop => {
    const media = window.matchMedia('(min-width: 768px)')
    const spy = vi.spyOn(window, 'matchMedia').mockReturnValue({ ...media, matches: desktop })
    const router = createRouter({ history: createMemoryHistory(), routes: [{ path: '/:any(.*)', component: KeysView }] })
    await router.push('/keys')
    vi.mocked(authAPI.getPublicSettings).mockResolvedValueOnce({ teams_enabled: true } as Awaited<ReturnType<typeof authAPI.getPublicSettings>>)
    vi.mocked(teamsAPI.list).mockClear()
    const wrapper = mount(KeysView, { global: { plugins: [router], stubs: {
      AppLayout: { template: '<div><slot name="badges"/><slot/></div>' },
      BaseDialog, ConfirmDialog: true, GroupBadge: true, GroupOptionItem: true, Icon: true,
      SearchInput: true, Select: true, Pagination: true, UseKeyModal: true, BulkEditKeysModal: true, Teleport: true,
    } } })
    try {
      await flushPromises()
      expect(wrapper.findAll('thead th')).toHaveLength(desktop ? 11 : 0)
      expect(wrapper.find('[data-field="overview"]').exists()).toBe(!desktop)
      expect(wrapper.text()).toContain('$2.0000')
      expect(wrapper.text()).not.toContain('sk-example-test-fixture')
      expect(teamsAPI.list).not.toHaveBeenCalled()
      await wrapper.get('button.key-guide').trigger('click')
      await flushPromises()
      expect(wrapper.get('a[href="/teams/7?tab=keys"]').text()).toContain('Team A')
    } finally {
      wrapper.unmount()
      spy.mockRestore()
    }
  })

  it('waits for confirmation, reports partial failures and only emits successful IDs', async () => {
    vi.mocked(keysAPI.batchRotate).mockResolvedValue({ succeeded_count: 1, failed_count: 1, results: [
      { id: 3, status: 'ok', key: 'sk-example-test-fixture' },
      { id: 4, status: 'failed', error_code: 'ROTATE_FAILED' },
    ] })
    const wrapper = mount(RotateKeysDialog, { props: { rows: [{ id: 3, name: 'A' }, { id: 4, name: 'B' }] }, global: { stubs: { BaseDialog } } })
    expect(keysAPI.batchRotate).not.toHaveBeenCalled()
    await wrapper.get('.btn-primary').trigger('click')
    await flushPromises()
    expect(keysAPI.batchRotate).toHaveBeenCalledWith([3, 4])
    expect(wrapper.emitted('rotated')).toEqual([[[3]]])
    expect(wrapper.text()).toContain('ROTATE_FAILED')
    expect(wrapper.text()).not.toContain('sk-example-test-fixture')
    wrapper.unmount()
  })
})
