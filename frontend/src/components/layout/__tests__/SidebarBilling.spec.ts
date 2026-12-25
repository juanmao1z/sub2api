import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, mount } from '@vue/test-utils'
import { nextTick, reactive } from 'vue'
import { createPinia, setActivePinia } from 'pinia'
import { useDashboardStatsStore } from '@/stores/dashboardStats'
import SidebarBilling from '../SidebarBilling.vue'

const auth = reactive({ isAuthenticated: true, user: { id: 9, balance: 42.5 } })
const load = vi.fn()
vi.mock('@/stores/auth', () => ({ useAuthStore: () => auth }))
vi.mock('@/api/usage', () => ({ getDashboardStats: () => load() }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))

enableAutoUnmount(afterEach)
beforeEach(() => {
  setActivePinia(createPinia())
  load.mockReset()
})

const render = () => mount(SidebarBilling, {
  global: { stubs: { RouterLink: { template: '<a :href="to"><slot /></a>', props: ['to'] } } }
})

describe('sidebar billing', () => {
  it('shares the dashboard request, shows actual spending, and omits unavailable purchasing', async () => {
    load.mockResolvedValueOnce({ today_cost: 52, today_actual_cost: 1.875 })
    const dashboard = useDashboardStatsStore()
    const request = dashboard.fetchStats()
    const wrapper = render()
    expect(wrapper.get('dl').attributes('aria-busy')).toBe('true')
    await request
    expect(load).toHaveBeenCalledTimes(1)
    expect(wrapper.get('dl').attributes('aria-busy')).toBe('false')
    expect(wrapper.text()).toContain('$42.5000')
    expect(wrapper.text()).toContain('$1.8750')
    expect(wrapper.find('[href="/usage"]').exists()).toBe(true)
    expect(wrapper.find('[href="/purchase"]').exists()).toBe(false)
    await wrapper.setProps({ purchaseLabel: 'Top up' })
    expect(wrapper.get('[href="/purchase"]').text()).toBe('Top up')
  })

  it('never substitutes zero for unavailable usage, and permits retry', async () => {
    load.mockRejectedValueOnce(new Error('offline')).mockResolvedValueOnce({ today_actual_cost: 0 })
    const wrapper = render()
    const dashboard = useDashboardStatsStore()
    await dashboard.fetchStats()
    expect(wrapper.text()).toContain('—')
    await wrapper.get('button').trigger('click')
    await dashboard.fetchStats()
    await nextTick()
    expect(wrapper.text()).toContain('$0.0000')
    expect(load).toHaveBeenCalledTimes(2)
  })
})
