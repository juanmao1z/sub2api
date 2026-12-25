import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { createI18n } from 'vue-i18n'
import { apiClient } from '@/api/client'
import type { MonitorCoverage, MonitorMatrixRow } from '@/api/channelMonitorV2'
import en from '@/i18n/locales/en/channelMonitorV2'
import ChannelSignalBoard from '../ChannelSignalBoard.vue'
import GroupWatchNotifications from '../GroupWatchNotifications.vue'

vi.mock('@/stores/app', () => ({ useAppStore: () => ({ showError: vi.fn() }) }))
vi.mock('@/api/client', () => ({ apiClient: { get: vi.fn(), put: vi.fn(), delete: vi.fn(), post: vi.fn() } }))
const global = {
  plugins: [createI18n({ legacy: false, locale: 'en', messages: { en: { ...en, common: { loading: 'Loading', refresh: 'Refresh' } } } })],
  stubs: { BaseDialog: { props: ['show'], template: '<div v-if="show"><slot/><slot name="footer"/></div>' } },
}
function board(count: number, watchEnabled = false, quality?: boolean) {
  const metrics = { request_count: 0, error_rate: .05, cache_rate: .2, ttft: { p50_ms: 412 }, rpm: 400 }
  const health = { overall: 'healthy', error_rate: 'healthy', cache: 'warning', ttft: 'healthy' }
  const row = {
    group_id: 31, group_name: 'Group 31', quality_enabled: quality, platform: 'openai', metrics, health,
    buckets: Array.from({ length: count }, (_, index) => ({
      bucket_start: new Date(2026, 0, 1, index).toISOString(),
      metrics: { ...metrics, error_rate: .9 }, health: { ...health, overall: 'critical' },
    })),
  } as MonitorMatrixRow
  return mount(ChannelSignalBoard, {
    global,
    props: {
      rows: [row], coverage: { computed_at: '2026-01-02', data_through: '2026-01-02' } as MonitorCoverage,
      healthMode: 'overall', showThroughput: false, watchEnabled,
    },
  })
}
afterEach(() => vi.resetAllMocks())

describe('Channel signal board', () => {
  it.each([18, 24, 14, 30])('keeps all %i real buckets and uses window-level metrics with redacted request counts', async count => {
    const wrapper = board(count)
    expect(wrapper.findAll('.v3-bar-slot')).toHaveLength(count)
    expect(wrapper.get('.channel-signal-card__meta [data-health]').attributes('data-health')).toBe('healthy')
    expect(wrapper.get('.channel-signal-card__metrics').text()).toContain('95.0%')
    const bucket = wrapper.get('.v3-bar-slot')
    expect(bucket.attributes('data-state')).toBe('critical')
    await bucket.trigger('mouseenter')
    expect(wrapper.get('[role="tooltip"]').text()).toContain('10.0%')
    expect(wrapper.get('[role="tooltip"]').text()).not.toContain('RPM')
    expect(wrapper.find('.group-watch-bell').exists()).toBe(false)
    expect(apiClient.get).not.toHaveBeenCalled()
    wrapper.unmount()
  })

  it('toggles server-owned subscriptions and does not query explicitly disabled quality history', async () => {
    vi.mocked(apiClient.get).mockResolvedValue({ data: { group_ids: [] } })
    vi.mocked(apiClient.put).mockResolvedValue({ data: { group_ids: [31] } })
    vi.mocked(apiClient.delete).mockResolvedValue({ data: { group_ids: [] } })
    const wrapper = board(18, true, false)
    await flushPromises()
    expect(apiClient.get).toHaveBeenCalledTimes(1)
    expect(apiClient.get).toHaveBeenCalledWith('/group-watch/subscriptions', expect.anything())
    const bell = wrapper.get('.group-watch-bell')
    await bell.trigger('click')
    await flushPromises()
    expect(apiClient.put).toHaveBeenCalledWith('/group-watch/subscriptions/31')
    expect(bell.attributes('aria-pressed')).toBe('true')
    await bell.trigger('click')
    await flushPromises()
    expect(apiClient.delete).toHaveBeenCalledWith('/group-watch/subscriptions/31')
    expect(bell.attributes('aria-pressed')).toBe('false')
    wrapper.unmount()
  })

  it('renders group-scoped quality events and treats response text as plain text', async () => {
    vi.mocked(apiClient.get).mockImplementation(async url => ({ data: url.endsWith('/artwork')
      ? { response_text: '<b>sample</b>' }
      : url.endsWith('subscriptions') ? { group_ids: [] }
        : { events: [{ id: 9, status: 'degraded', created_at: '2026-01-01' }] } }))
    const wrapper = board(18, true, true)
    await flushPromises()
    expect(apiClient.get).toHaveBeenCalledWith('/channel-monitor-v2/quality-events', expect.objectContaining({ params: { group_id: 31, limit: 30 } }))
    await wrapper.get('.quality-history-chip').trigger('click')
    await flushPromises()
    expect(apiClient.get).toHaveBeenCalledWith('/channel-monitor-v2/quality-events/9/artwork', expect.objectContaining({ params: { group_id: 31 } }))
    expect(wrapper.get('pre').text()).toBe('<b>sample</b>')
    wrapper.unmount()
  })

  it('opens the real notification list on demand and sends single and batch reads', async () => {
    vi.mocked(apiClient.get).mockImplementation(async url => ({ data: url.endsWith('/summary')
      ? { total: 1, unread: 1 } : [{ id: 18, title: 'Notice', content: 'Alert', created_at: '2026-01-01' }] }))
    const wrapper = mount(GroupWatchNotifications, { global })
    await flushPromises()
    expect(apiClient.get).toHaveBeenCalledTimes(1)
    await wrapper.get('.group-watch-notifications').trigger('click')
    await flushPromises()
    expect(apiClient.get).toHaveBeenCalledWith('/group-watch/notifications', expect.anything())
    await wrapper.get('li button').trigger('click')
    await flushPromises()
    expect(apiClient.post).toHaveBeenCalledWith('/group-watch/notifications/18/read')
    await wrapper.get('.btn-secondary').trigger('click')
    await flushPromises()
    expect(apiClient.post).toHaveBeenCalledWith('/group-watch/notifications/read-all')
    wrapper.unmount()
  })
})
