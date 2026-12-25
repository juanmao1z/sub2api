import { describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { Line } from 'vue-chartjs'
import type { TrendDataPoint, UsageStatsResponse } from '@/types'
import UserDashboardCharts from '../UserDashboardCharts.vue'

// The component contract is the series supplied to Chart.js; jsdom has no canvas renderer.
vi.mock('vue-chartjs', () => ({ Line: { name: 'LinePlot', props: ['data', 'options'], template: '<div />' } }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))
const point: TrendDataPoint = {
  date: '2026-04-10', requests: 1, input_tokens: 5, output_tokens: 2, cache_creation_tokens: 2,
  cache_read_tokens: 3, total_tokens: 12, cost: 0.007, actual_cost: 0.0035,
}
const global = { stubs: { Line: true } }

describe('dashboard and usage plots', () => {
  it('uses concise X-axis labels without shifting date or hour buckets', () => {
    const trend = ['2026-12-23T20:02:50.550Z', '2026-12-24 01:00:00', '2026-12-25'].map(date => ({ ...point, date }))
    const wrapper = mount(UserDashboardCharts, { props: { trend, loading: false }, global })
    expect(wrapper.getComponent(Line).props('data').labels).toEqual(['12-23 20:02', '12-24 01:00', '12-25'])
    wrapper.unmount()
  })

  it('switches between total and four token series without requesting another report', async () => {
    const wrapper = mount(UserDashboardCharts, { props: { trend: [point], loading: false }, global })
    const datasets = () => wrapper.getComponent(Line).props('data').datasets
    expect(datasets().map(s => s.data)).toEqual([[12]])
    await wrapper.get('button[aria-pressed="false"]').trigger('click')
    expect(datasets().map(s => s.data)).toEqual([[5], [2], [2], [3]])
    await wrapper.findAll('button')[0].trigger('click')
    expect(datasets()).toHaveLength(1)
    wrapper.unmount()
  })

  it('shows actual and standard spend totals from stats, not the trend or stale data', async () => {
    const stats = { total_actual_cost: 0.065, total_cost: 0.13 } as UsageStatsResponse
    const wrapper = mount(UserDashboardCharts, { props: { trend: [point], loading: false, spend: true, stats }, global })
    expect(wrapper.getComponent(Line).props('data').datasets.map(s => s.data)).toEqual([[0.0035], [0.007]])
    expect(wrapper.findAll('dd').map(el => el.text())).toEqual(['$0.0650', '$0.1300'])
    await wrapper.setProps({ stats: null })
    expect(wrapper.findAll('dd').map(el => el.text())).toEqual(['—', '—'])
    wrapper.unmount()
  })
})
