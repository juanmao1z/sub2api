import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { calendarRange, rangeGranularity } from '@/features/user/analytics/range'
import DashboardView from '../DashboardView.vue'
import DateRangePicker from '@/components/common/DateRangePicker.vue'

const api = vi.hoisted(() => ({
  getDashboardSnapshotV2: vi.fn(), query: vi.fn(),
  fetchStats: vi.fn(), refresh: vi.fn(), refreshUser: vi.fn(),
}))
vi.mock('vue-i18n', async importOriginal => ({
  ...await importOriginal<typeof import('vue-i18n')>(),
  useI18n: () => ({ t: (key: string) => key }),
}))
vi.mock('@/stores/auth', () => ({ useAuthStore: () => ({ isSimpleMode: false, refreshUser: api.refreshUser }) }))
vi.mock('@/stores/dashboardStats', () => ({ useDashboardStatsStore: () => ({ stats: null, fetchStats: api.fetchStats, refresh: api.refresh }) }))
vi.mock('@/api/usage', () => ({ usageAPI: api }))
vi.mock('@/api/user', () => ({ getMyPlatformQuotas: () => Promise.resolve({ platform_quotas: [] }) }))
vi.mock('@/components/layout/AppLayout.vue', () => ({ default: { template: '<div><slot /></div>' } }))
vi.mock('@/components/charts/ModelDistributionChart.vue', () => ({ default: { template: '<div />' } }))
vi.mock('@/composables/useBatchImageAccess', () => ({ useBatchImageAccess: () => ({ canUseBatchImage: false, refreshBatchImageAccess: vi.fn() }) }))

function render() {
  return mount(DashboardView, { global: { stubs: {
    DateRangePicker: true, Select: true, Icon: true, RouterLink: true, UserDashboardRecentUsage: true,
    UserDashboardCharts: true,
  } } })
}

beforeEach(() => {
  vi.clearAllMocks()
  api.getDashboardSnapshotV2.mockResolvedValue({ trend: [], models: [] })
  api.query.mockResolvedValue({ items: [] })
  api.refreshUser.mockResolvedValue({})
})

describe('user dashboard', () => {
  it('keeps rolling intent distinct from manual dates even when dates coincide', async () => {
    const wrapper = render()
    await flushPromises()
    const picker = wrapper.getComponent(DateRangePicker)
    expect(picker.props('preset')).toBe('last24Hours')
    expect(picker.props('centerRange')).toBe(true)
    const { startDate, endDate } = picker.props()
    picker.vm.$emit('change', { startDate, endDate, preset: null })
    await flushPromises()
    expect(picker.props('preset')).toBeNull()
    picker.vm.$emit('change', { startDate, endDate, preset: 'last24Hours' })
    await flushPromises()
    for (const call of [api.query, api.getDashboardSnapshotV2]) {
      const params = call.mock.calls.map(([value]) => value)
      expect(params).toHaveLength(3)
      for (const index of [0, 2]) {
        expect(params[index].window).toBe('24h')
        expect(params[index]).not.toHaveProperty('start_date')
        expect(params[index]).not.toHaveProperty('end_date')
      }
      expect(params[1]).not.toHaveProperty('window')
      expect(params[1]).toMatchObject({ start_date: startDate, end_date: endDate })
    }
    wrapper.unmount()
  })

  it('refreshes the shared spending cache and uses native canvas navigation', async () => {
    const wrapper = render()
    await flushPromises()
    expect(wrapper.get('a[href="/canvas/"]').exists()).toBe(true)
    expect(wrapper.findAll('.signal-summary-grid article')).toHaveLength(8)
    expect(api.fetchStats).toHaveBeenCalledOnce()
    await wrapper.get('button[aria-label="userConsole.refreshDashboard"]').trigger('click')
    await flushPromises()
    expect(api.refresh).toHaveBeenCalledOnce()
    expect(api.refreshUser).toHaveBeenCalledOnce()
    expect(api.query).toHaveBeenCalledTimes(2)
    wrapper.unmount()
  })

  it('uses calendar dates across year and daylight saving boundaries', () => {
    expect(calendarRange(new Date(2026, 0, 1, 0, 10))).toEqual({ start: '2025-12-31', end: '2026-01-01' })
    expect(rangeGranularity('2026-11-01', '2026-11-02')).toBe('hour')
    expect(rangeGranularity('2026-03-07', '2026-03-09')).toBe('day')
  })
})
