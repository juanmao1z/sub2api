import { flushPromises, mount } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import { describe, expect, it, vi } from 'vitest'
import ChannelStatusV2View from '../ChannelStatusV2View.vue'
import en from '@/i18n/locales/en/channelMonitorV2'
import { apiClient } from '@/api/client'

const replace = vi.hoisted(() => vi.fn())
vi.mock('vue-router', () => ({ useRoute: () => ({ query: {} }), useRouter: () => ({ replace }) }))
vi.mock('@/components/layout/AppLayout.vue', () => ({ default: { template: '<div><slot name="group-watch"/><slot/></div>' } }))
vi.mock('@/stores/app', () => ({ useAppStore: () => ({ showError: vi.fn() }) }))
vi.mock('@/stores/auth', () => ({ useAuthStore: () => ({ isAdmin: false }) }))
vi.mock('@/utils/featureFlags', () => ({
  isChannelMonitorV2Mode: () => true,
  isChannelMonitorThroughputHidden: () => true,
  isChannelMonitorUserRankingHidden: () => true,
}))
vi.mock('@/api/client', () => ({ apiClient: { get: vi.fn() } }))
vi.mock('@/features/channel-monitor-v2/MonitorTrendChart.vue', () => ({ default: { template: '<div/>' } }))

describe('Passive monitor window selection', () => {
  it('queries the user matrix with the chosen range and renders its actual buckets', async () => {
    const counts: Record<string, number> = { '90m': 18, '24h': 24, '7d': 14, '30d': 30 }
    const coverage = { data_through: '2026-01-31', computed_at: '2026-01-31', coverage_complete: true }
    const metrics = { ttft: { p50_ms: 213 }, cache_rate: .4, error_rate: .03 }
    const health = { overall: 'healthy', ttft: 'healthy', cache: 'healthy', error_rate: 'warning' }
    vi.mocked(apiClient.get).mockImplementation(async (url, config) => {
      if (url.endsWith('/snapshot')) return { data: { coverage, metrics, health } }
      if (url.endsWith('/matrix')) {
        const buckets = Array.from({ length: counts[config?.params.range] }, (_, index) => ({
          bucket_start: new Date(2026, 0, 1, index).toISOString(), metrics, health,
        }))
        return { data: { coverage, items: [{ group_id: 4, group_name: 'My channel', platform: 'openai', metrics, health, buckets }] } }
      }
      if (url.endsWith('/subscriptions')) return { data: { group_ids: [] } }
      return { data: { items: [] } }
    })
    const wrapper = mount(ChannelStatusV2View, {
      global: {
        plugins: [createI18n({ legacy: false, locale: 'en', messages: { en: { ...en, common: { loading: 'Loading', refresh: 'Refresh' } } } })],
        stubs: { Select: true, FilterMultiSelect: true, BaseDialog: true },
      },
    })
    await flushPromises()
    const buttons = wrapper.findAll('.channel-range-switch button')
    expect(buttons.map(button => button.text())).toEqual(Object.keys(counts))
    for (const button of buttons) {
      const range = button.text()
      await button.trigger('click')
      await flushPromises()
      expect(button.attributes('aria-pressed')).toBe('true')
      expect(apiClient.get).toHaveBeenCalledWith('/channel-monitor-v2/matrix', expect.objectContaining({
        params: expect.objectContaining({ range, group_by: 'platform_group' }),
      }))
      expect(wrapper.findAll('.v3-bar-slot')).toHaveLength(counts[range])
    }
    expect(replace).toHaveBeenLastCalledWith({ query: expect.objectContaining({ range: '30d' }) })
    expect(wrapper.findAll('[role="tab"]')).toHaveLength(2)
    expect(wrapper.text()).not.toContain('RPM')
    wrapper.unmount()
  })
})
