import { mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import UsageDistributionTableCard from '../UsageDistributionTableCard.vue'
import UsageMetricsStrip from '../UsageMetricsStrip.vue'
import UsageSpendHero from '../UsageSpendHero.vue'
import type { TrendDataPoint, UsageStatsResponse } from '@/types'

vi.mock('vue-i18n', async importOriginal => ({
  ...await importOriginal<typeof import('vue-i18n')>(),
  useI18n: () => ({ t: (key: string) => key }),
}))
vi.mock('vue-chartjs', () => ({
  Bar: { name: 'SpendBar', props: ['data', 'options'], template: '<canvas />' },
}))

const stats: UsageStatsResponse = {
  total_requests: 1_234,
  total_input_tokens: 2_000_000,
  total_output_tokens: 8_000_000,
  total_cache_tokens: 2_345_678,
  total_cache_read_tokens: 2_345_000,
  total_cache_creation_tokens: 678,
  total_tokens: 12_345_678,
  total_cost: 110,
  total_actual_cost: 98.9123,
  average_duration_ms: 1234,
}
const point: TrendDataPoint = {
  date: '2026-05-08T23:00:00-07:00',
  input_tokens: 2_000_000,
  output_tokens: 8_000_000,
  cache_read_tokens: 2_345_000,
  cache_creation_tokens: 678,
  total_tokens: 12_345_678,
  requests: 1234,
  actual_cost: 98.9123,
  cost: 110,
}
const hero = {
  stats, trend: [point], dark: false, loading: false, granularity: 'hour' as const,
  startDate: '2026-05-08', endDate: '2026-05-09',
}

describe('UsageSpendHero', () => {
  it('uses actual spend, original report timestamps and the monochrome theme palette', async () => {
    const wrapper = mount(UsageSpendHero, { props: hero, slots: { range: '<button>Choose dates</button>' } })
    expect(wrapper.text()).toContain('$98.91')
    expect(wrapper.text()).not.toContain('$110')
    expect(wrapper.text()).toContain('2026-05-08 — 2026-05-09')
    expect(wrapper.text()).toContain('Choose dates')
    expect(wrapper.get('dl').text()).toContain(stats.total_tokens.toLocaleString())
    expect(wrapper.get('dl').text()).toContain(stats.total_requests.toLocaleString())
    const bar = wrapper.getComponent({ name: 'SpendBar' })
    expect(bar.props('data').labels).toEqual(['05-08 23:00'])
    expect(bar.props('data').datasets).toMatchObject([{
      data: [98.9123], backgroundColor: '#262626', hoverBackgroundColor: '#111111',
      maxBarThickness: 9, borderSkipped: 'bottom', barPercentage: 0.55, categoryPercentage: 0.72,
    }])
    const options = bar.props('options')
    expect(options.scales.x.grid.display).toBe(false)
    expect(options.scales.x.ticks.maxTicksLimit).toBe(6)
    expect(options.scales.y.ticks.callback(0)).toBe('$0.00')
    expect(options.scales.y.ticks.callback(10)).toBe('$10')
    expect(options.plugins.tooltip.callbacks.label({ dataIndex: 0 })).toEqual([
      'usage.actualCost: $98.91', 'dashboard.tokens: 12.35M', `dashboard.requests: ${point.requests.toLocaleString()}`,
    ])
    const strokes = () => wrapper.findAll('path[vector-effect]').map(path => path.attributes('stroke'))
    expect(strokes()).toEqual(['#e11d48', '#64748b'])
    await wrapper.get('input[value="day"]').setValue()
    expect(wrapper.emitted('update:granularity')).toEqual([['day']])
    await wrapper.setProps({ dark: true, granularity: 'day' })
    expect(bar.props('data').labels).toEqual(['05-08'])
    expect(bar.props('data').datasets[0]).toMatchObject({ backgroundColor: '#e5e5e7', hoverBackgroundColor: '#ffffff' })
    expect(strokes()).toEqual(['#f472b6', '#94a3b8'])
    wrapper.unmount()
  })

  it('honors reduced motion, handles a lone zero bucket, and avoids stale data while refreshing', async () => {
    const matchMedia = window.matchMedia
    const media = vi.spyOn(window, 'matchMedia').mockImplementation(query => ({
      ...matchMedia(query), matches: query === '(prefers-reduced-motion: reduce)',
    }))
    const wrapper = mount(UsageSpendHero, { props: {
      ...hero, trend: [{ ...point, total_tokens: 0, requests: 0 }],
    } })
    try {
      expect(wrapper.getComponent({ name: 'SpendBar' }).props('options').animation).toBe(false)
      expect(wrapper.findAll('linearGradient')).toHaveLength(2)
      for (const path of wrapper.findAll('path')) expect(path.attributes('d')).not.toMatch(/NaN|Infinity/)
      await wrapper.setProps({ loading: true, stats: null })
      expect(wrapper.find('canvas').exists()).toBe(false)
      expect(wrapper.find('path[vector-effect]').exists()).toBe(false)
      expect(wrapper.text()).not.toContain('$98.91')
      await wrapper.setProps({ loading: false, trend: [] })
      expect(wrapper.text()).toContain('dashboard.noDataAvailable')
    } finally {
      media.mockRestore()
      wrapper.unmount()
    }
  })
})

describe('UsageDistributionTableCard', () => {
  it('sorts without mutating the report and emits group IDs after keyboard sorting', async () => {
    const rows = [
      { ...point, group_name: 'Big cost', group_id: 7, total_tokens: 10 },
      { ...point, group_name: 'Big token', group_id: 12, actual_cost: 1 },
    ]
    const wrapper = mount(UsageDistributionTableCard, { attachTo: document.body, props: { rows, title: 'Groups', loading: false } })
    const tabs = wrapper.findAll('[role=tab]')
    expect(wrapper.get('tbody tr').text()).toContain('Big token')
    expect(rows[0].group_id).toBe(7)
    await tabs[0].trigger('keydown.right')
    expect(tabs[1].attributes('aria-selected')).toBe('true')
    expect(document.activeElement).toBe(tabs[1].element)
    expect(wrapper.get('tbody tr').text()).toContain('Big cost')
    await wrapper.get('tbody button').trigger('click')
    expect(wrapper.emitted('select')).toEqual([[7]])
    await tabs[0].trigger('click')
    expect(wrapper.get('tbody tr').text()).toContain('Big token')
    wrapper.unmount()
  })

  it('renders endpoints as read-only rows and distinguishes loading from empty', async () => {
    const wrapper = mount(UsageDistributionTableCard, { props: {
      rows: [{ ...point, endpoint: '/v1/messages' }], title: 'Endpoints', loading: false,
    } })
    await wrapper.get('tbody tr').trigger('click')
    expect(wrapper.emitted('select')).toBeUndefined()
    expect(wrapper.find('tbody button').exists()).toBe(false)
    await wrapper.setProps({ loading: true })
    expect(wrapper.get('[role=tabpanel]').attributes('aria-busy')).toBe('true')
    expect(wrapper.find('table').exists()).toBe(false)
    await wrapper.setProps({ rows: [], loading: false })
    expect(wrapper.text()).toContain('dashboard.noDataAvailable')
    wrapper.unmount()
  })
})

describe('UsageMetricsStrip', () => {
  it('preserves four-decimal costs and shows the cache breakdown on demand', async () => {
    const wrapper = mount(UsageMetricsStrip, { props: { stats }, global: { stubs: { teleport: true } } })
    expect(wrapper.findAll('dt')).toHaveLength(4)
    expect(wrapper.text()).toContain('$98.9123')
    expect(wrapper.get('s').text()).toBe('$110.0000')
    expect(wrapper.text()).toContain('1.23s')
    await wrapper.get('button[aria-label="usage.cacheBreakdown"]').trigger('click')
    const tooltip = wrapper.get('[role=tooltip]')
    expect(tooltip.attributes('style')).not.toContain('display: none')
    expect(tooltip.text()).toContain(stats.total_cache_read_tokens.toLocaleString())
    expect(tooltip.text()).toContain('678')
    await wrapper.setProps({ stats: { ...stats, average_duration_ms: 876 } })
    expect(wrapper.text()).toContain('876ms')
    wrapper.unmount()
  })
})
