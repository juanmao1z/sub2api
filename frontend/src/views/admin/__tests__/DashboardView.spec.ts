import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'

import type { DashboardStats } from '@/types'
import AdminDashboardMetricsStrip from '@/components/admin/dashboard/AdminDashboardMetricsStrip.vue'
import AdminModelDistributionCard from '@/components/admin/dashboard/AdminModelDistributionCard.vue'
import AdminSpendingRankingCard from '@/components/admin/dashboard/AdminSpendingRankingCard.vue'
import UserBreakdownSubTable from '@/components/charts/UserBreakdownSubTable.vue'
import UsageDistributionTableCard from '@/components/user/usage/UsageDistributionTableCard.vue'
import UsageSpendHero from '@/components/user/usage/UsageSpendHero.vue'
import DashboardView from '../DashboardView.vue'

enableAutoUnmount(afterEach)

const { getSnapshotV2, getUserUsageTrend, getUserSpendingRanking, getUserBreakdown, push } = vi.hoisted(() => ({
  getSnapshotV2: vi.fn(),
  getUserUsageTrend: vi.fn(),
  getUserSpendingRanking: vi.fn(),
  getUserBreakdown: vi.fn(),
  push: vi.fn()
}))

vi.mock('vue-chartjs', () => ({
  Bar: { name: 'Bar', props: ['data', 'options'], template: '<div class="bar-chart" />' },
  Line: { name: 'Line', props: ['data', 'options'], template: '<div class="line-chart" />' }
}))

vi.mock('@/api/admin/dashboard', () => ({ getUserBreakdown }))

vi.mock('@/api/admin', () => ({
  adminAPI: {
    dashboard: {
      getSnapshotV2,
      getUserUsageTrend,
      getUserSpendingRanking
    }
  }
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => ({
    showError: vi.fn()
  })
}))

vi.mock('vue-router', () => ({
  useRouter: () => ({ push })
}))

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return {
    ...actual,
    useI18n: () => ({
      t: (key: string) => key
    })
  }
})

const formatLocalDate = (date: Date): string => {
  const year = date.getFullYear()
  const month = String(date.getMonth() + 1).padStart(2, '0')
  const day = String(date.getDate()).padStart(2, '0')
  return `${year}-${month}-${day}`
}

const createDashboardStats = (): DashboardStats => ({
  total_users: 0,
  today_new_users: 0,
  active_users: 0,
  hourly_active_users: 0,
  stats_updated_at: '',
  stats_stale: false,
  total_api_keys: 0,
  active_api_keys: 0,
  total_accounts: 0,
  normal_accounts: 0,
  error_accounts: 0,
  ratelimit_accounts: 0,
  overload_accounts: 0,
  total_requests: 0,
  total_input_tokens: 0,
  total_output_tokens: 0,
  total_cache_creation_tokens: 0,
  total_cache_read_tokens: 0,
  total_tokens: 0,
  total_cost: 0,
  total_actual_cost: 0,
  total_account_cost: 0,
  today_requests: 0,
  today_input_tokens: 0,
  today_output_tokens: 0,
  today_cache_creation_tokens: 0,
  today_cache_read_tokens: 0,
  today_tokens: 0,
  today_cost: 0,
  today_actual_cost: 0,
  today_account_cost: 0,
  average_duration_ms: 0,
  uptime: 0,
  rpm: 0,
  tpm: 0
})

function mountDashboard() {
  return mount(DashboardView, {
    global: { stubs: {
      AppLayout: { template: '<div><header><slot name="badges" /><slot name="actions" /></header><slot /></div>' },
      RouterLink: { props: ['to'], template: '<a :href="to"><slot /></a>' },
      LoadingSpinner: true, Icon: true, DateRangePicker: true, TokenUsageTrend: true
    } }
  })
}

const point = {
  date: '2026-05-08T23:00:00-07:00', requests: 2, total_tokens: 100,
  input_tokens: 40, output_tokens: 30, cache_creation_tokens: 20, cache_read_tokens: 10,
  actual_cost: 1.5, cost: 2.25
}
const user = { user_id: 7, username: 'Ada', email: 'ada@example.test', tokens: 75, requests: 4, actual_cost: 3 }

describe('admin DashboardView', () => {
  beforeEach(() => {
    setActivePinia(createPinia())

    push.mockReset()
    getUserBreakdown.mockReset().mockResolvedValue({ users: [] })
    getSnapshotV2.mockReset()
    getUserUsageTrend.mockReset()
    getUserSpendingRanking.mockReset()

    getSnapshotV2.mockResolvedValue({
      stats: createDashboardStats(),
      trend: [],
      models: []
    })
    getUserUsageTrend.mockResolvedValue({
      trend: [],
      start_date: '',
      end_date: '',
      granularity: 'hour'
    })
    getUserSpendingRanking.mockResolvedValue({
      ranking: [],
      total_actual_cost: 0,
      total_requests: 0,
      total_tokens: 0,
      start_date: '',
      end_date: ''
    })
  })

  it('keeps a retry action for missing snapshot stats and handles malformed chart lists', async () => {
    getSnapshotV2.mockResolvedValueOnce({ trend: {}, models: [null] })
    getUserUsageTrend.mockResolvedValueOnce({ trend: {} })
    getUserSpendingRanking.mockResolvedValueOnce({ ranking: [null] })
    const wrapper = mountDashboard()
    await flushPromises()
    await wrapper.get('[role="status"] button').trigger('click')
    await flushPromises()
    expect(getSnapshotV2).toHaveBeenCalledTimes(2)
    expect(wrapper.text()).toContain('admin.dashboard.apiKeys')
  })

  it('switches metrics and ignores a stale tokens response', async () => {
    let resolveTokens!: (value: any) => void
    getUserUsageTrend.mockImplementationOnce(() => new Promise(resolve => { resolveTokens = resolve }))
    getUserUsageTrend.mockResolvedValueOnce({ trend: [{ date: '2026-01-01', user_id: 2, username: 'spender', email: '', requests: 1, tokens: 10, cost: 5, actual_cost: 5 }] })
    const wrapper = mountDashboard()
    await flushPromises()
    expect(getUserUsageTrend).toHaveBeenCalledWith(expect.objectContaining({ metric: 'tokens', limit: 12 }))
    await wrapper.findAll('button').find(button => button.text() === 'admin.dashboard.actualSpending')!.trigger('click')
    expect(getUserUsageTrend).toHaveBeenCalledWith(expect.objectContaining({ metric: 'actual_cost', limit: 12 }))
    await flushPromises()
    const chart = wrapper.findComponent({ name: 'Line' })
    expect(chart.props('data').datasets[0].data).toEqual([5])
    expect(chart.props('options').scales.y.ticks.callback(5)).toBe('$5.00')
    resolveTokens({ trend: [{ date: '2026-01-01', user_id: 1, username: 'tokens', email: '', requests: 1, tokens: 100, cost: 1, actual_cost: 1 }] })
    await flushPromises()
    expect(chart.props('data').datasets[0].data).toEqual([5])
  })

  it('uses last 24 hours as default dashboard range', async () => {
    mountDashboard()
    await flushPromises()

    const now = new Date()
    const yesterday = new Date(now.getTime() - 24 * 60 * 60 * 1000)

    expect(getSnapshotV2).toHaveBeenCalledTimes(1)
    expect(getSnapshotV2).toHaveBeenCalledWith(expect.objectContaining({
      start_date: formatLocalDate(yesterday),
      end_date: formatLocalDate(now),
      granularity: 'hour'
    }))
  })

  it('sums selected buckets for the hero and reloads charts when granularity changes', async () => {
    getSnapshotV2.mockResolvedValueOnce({
      stats: { ...createDashboardStats(), total_actual_cost: 900, average_duration_ms: 640 },
      trend: [point, { ...point, date: '2026-05-09', actual_cost: '2.25' },
        { date: '2026-05-10', requests: Infinity, cost: NaN, total_tokens: 'bad' }, null]
    })
    const wrapper = mountDashboard()
    await flushPromises()
    const hero = wrapper.getComponent(UsageSpendHero)
    expect(hero.props('stats')).toEqual({
      total_actual_cost: 3.75, total_cost: 4.5, total_tokens: 200, total_requests: 4,
      total_input_tokens: 80, total_output_tokens: 60, total_cache_creation_tokens: 40,
      total_cache_read_tokens: 20, total_cache_tokens: 60, average_duration_ms: 640
    })
    expect(hero.html()).not.toMatch(/NaN|Infinity/)
    expect(wrapper.get('header a').attributes('href')).toBe('/admin/ops-center')
    expect(wrapper.get('.usage-dates').text()).toContain(`${hero.props('startDate')} / ${hero.props('endDate')}`)
    await hero.get('input[value="day"]').setValue()
    await flushPromises()
    expect(hero.emitted('update:granularity')).toEqual([['day']])
    expect(getSnapshotV2).toHaveBeenCalledTimes(2)
    expect(getSnapshotV2).toHaveBeenLastCalledWith(expect.objectContaining({ granularity: 'day', include_group_stats: true }))
    expect(getUserUsageTrend).toHaveBeenLastCalledWith(expect.objectContaining({ granularity: 'day' }))
  })

  it('discards late snapshot and ranking results after a date change during refresh', async () => {
    const wrapper = mountDashboard()
    await flushPromises()
    let resolveSnapshot!: (value: unknown) => void
    let resolveRanking!: (value: unknown) => void
    getSnapshotV2.mockImplementationOnce(() => new Promise(resolve => { resolveSnapshot = resolve }))
    getUserSpendingRanking.mockImplementationOnce(() => new Promise(resolve => { resolveRanking = resolve }))
    const refresh = wrapper.get('header button')
    const hero = wrapper.getComponent(UsageSpendHero)
    await refresh.trigger('click')
    expect(refresh.attributes('disabled')).toBeDefined()
    expect(hero.props('stats')).toBeNull()
    expect(getSnapshotV2).toHaveBeenLastCalledWith(expect.objectContaining({ include_stats: true }))
    getSnapshotV2.mockResolvedValueOnce({ trend: [point] })
    getUserSpendingRanking.mockResolvedValueOnce({ ranking: [user], total_actual_cost: 3 })
    const picker = hero.getComponent({ name: 'DateRangePicker' })
    picker.vm.$emit('change', { startDate: '2026-05-01', endDate: '2026-05-08', preset: null })
    await flushPromises()
    expect(getSnapshotV2).toHaveBeenLastCalledWith(expect.objectContaining({
      start_date: '2026-05-01', end_date: '2026-05-08', granularity: 'day', include_group_stats: true
    }))
    resolveSnapshot({ trend: [{ ...point, actual_cost: 99 }] })
    resolveRanking({ ranking: [{ ...user, username: 'old' }] })
    await flushPromises()
    expect(refresh.attributes('disabled')).toBeUndefined()
    expect(hero.props('stats')?.total_actual_cost).toBe(1.5)
    expect(wrapper.getComponent(AdminSpendingRankingCard).get('tbody button').text()).toBe('Ada')
  })

  it('redraws the trend in dark mode without shifting report timestamps or fetching again', async () => {
    const root = document.documentElement
    const wasDark = root.classList.contains('dark')
    try {
      root.classList.remove('dark')
      getUserUsageTrend.mockResolvedValue({ trend: [{ ...user, date: point.date }] })
      const wrapper = mountDashboard()
      await flushPromises()
      const line = () => wrapper.getComponent({ name: 'Line' })
      expect(line().props('data').labels).toEqual(['05-08 23:00'])
      expect(line().props('options').scales.y.grid.color).toBe('#eeeeef')
      root.classList.add('dark')
      await flushPromises()
      expect(wrapper.getComponent(UsageSpendHero).props('dark')).toBe(true)
      expect(line().props('options').scales.y.grid.color).toBe('#2a2a2e')
      expect(line().props('options').scales.x.ticks.color).toBe('#9e9ea4')
      expect(getSnapshotV2).toHaveBeenCalledTimes(1)
      await wrapper.get('input[value="day"]').setValue()
      await flushPromises()
      expect(line().props('data').labels).toEqual(['05-08'])
    } finally {
      root.classList.toggle('dark', wasDark)
    }
  })

  it('sorts a copy of the model rows and shows only the latest user breakdown', async () => {
    const models = [
      { ...point, model: 'spend', total_tokens: 50, actual_cost: 7, account_cost: 4 },
      { ...point, model: 'volume', total_tokens: 200 },
      { ...point, model: 'unknown', total_tokens: NaN, actual_cost: Infinity }
    ]
    let resolveFirst!: (value: unknown) => void
    getUserBreakdown.mockImplementationOnce(() => new Promise(resolve => { resolveFirst = resolve }))
    getUserBreakdown.mockResolvedValueOnce({ users: [null, { ...point, ...user, account_cost: 1 }] })
    const card = mount(AdminModelDistributionCard, { attachTo: document.body, props: {
      modelStats: models, startDate: '2026-05-08', endDate: '2026-05-09', loading: false
    } })
    const tabs = card.findAll('[role="tab"]')
    expect(card.findAll('thead th')).toHaveLength(6)
    expect(card.get('tbody tr').text()).toContain('volume')
    expect(models[0].model).toBe('spend')
    expect(card.text()).not.toMatch(/NaN|Infinity/)
    await tabs[0].trigger('keydown.right')
    expect(document.activeElement).toBe(tabs[1].element)
    expect(tabs[1].attributes('aria-selected')).toBe('true')
    expect(card.get('tbody tr').text()).toContain('spend')
    await card.get('tbody tr').trigger('click')
    expect(getUserBreakdown).toHaveBeenCalledWith({
      start_date: '2026-05-08', end_date: '2026-05-09', model: 'spend', model_source: 'requested'
    })
    expect(card.getComponent(UserBreakdownSubTable).props('loading')).toBe(true)
    await card.findAll('tbody button')[1].trigger('click')
    await flushPromises()
    resolveFirst({ users: [{ ...point, user_id: 14, email: 'stale@example.test' }] })
    await flushPromises()
    const breakdown = card.getComponent(UserBreakdownSubTable)
    expect(breakdown.text()).toContain(user.email)
    expect(breakdown.text()).not.toContain('stale@example.test')
    expect(breakdown.props('showAccountCost')).toBe(true)
    await card.get('[aria-expanded="true"]').trigger('click')
    expect(card.findComponent(UserBreakdownSubTable).exists()).toBe(false)
    await card.setProps({ showAccountCost: false })
    expect(card.findAll('thead th')).toHaveLength(5)
    expect(card.get('tbody tr').findAll('td')).toHaveLength(4)
  })

  it('renders ranked users and a non-clickable remainder and links to the selected user and dates', async () => {
    getUserSpendingRanking.mockResolvedValueOnce({
      ranking: [user, { ...user, user_id: 9, username: 'Lin', actual_cost: 2 }],
      total_actual_cost: 8, total_requests: 11, total_tokens: 215
    })
    const wrapper = mountDashboard()
    await flushPromises()
    const card = wrapper.getComponent(AdminSpendingRankingCard)
    const rows = card.findAll('tbody tr')
    expect(card.text()).toContain('$8.00')
    expect(rows).toHaveLength(3)
    expect(rows[0].get('button').text()).toBe('Ada')
    expect(rows[1].text()).toContain('#2')
    expect(rows[1].text()).toContain('Lin')
    expect(rows[2].text()).toContain('Σ')
    expect(rows[2].text()).toContain('admin.dashboard.spendingRankingOther')
    expect(rows[2].findAll('td').map(cell => cell.text())).toEqual(['3', '65', '$3.00'])
    await rows[2].trigger('click')
    expect(push).not.toHaveBeenCalled()
    await rows[0].get('button').trigger('click')
    expect(card.emitted('ranking-click')).toEqual([[user]])
    const { start_date, end_date } = getSnapshotV2.mock.calls[0][0]
    expect(push).toHaveBeenCalledWith({ path: '/admin/usage', query: { user_id: '7', start_date, end_date } })
  })

  it('requests group stats and forwards the selected group and report dates', async () => {
    const group = { group_id: 23, group_name: 'Research', requests: 3, total_tokens: 72, actual_cost: 1.25, cost: 2 }
    getSnapshotV2.mockResolvedValueOnce({ stats: createDashboardStats(), groups: [null, {}, group] })
    const wrapper = mountDashboard()
    await flushPromises()
    expect(getSnapshotV2).toHaveBeenCalledWith(expect.objectContaining({ include_group_stats: true, include_stats: true }))
    const card = wrapper.getComponent(UsageDistributionTableCard)
    expect(card.props('rows')).toEqual([group])
    expect(card.get('tbody button').text()).toBe('Research')
    await card.get('tbody tr').trigger('click')
    const { start_date, end_date } = getSnapshotV2.mock.calls[0][0]
    expect(push).toHaveBeenCalledWith({ path: '/admin/usage', query: { group_id: '23', start_date, end_date } })
  })

  it('keeps all eight operational metrics and strikes only the two standard costs', async () => {
    getSnapshotV2.mockResolvedValueOnce({ stats: {
      ...createDashboardStats(), total_api_keys: 12, active_api_keys: 8, total_accounts: 9, normal_accounts: 7,
      error_accounts: 2, today_requests: 67, total_requests: 142, today_new_users: 4, total_users: 91,
      today_tokens: 1500, total_tokens: 2500000, today_actual_cost: 3, today_account_cost: 2, today_cost: 5,
      total_actual_cost: 23, total_account_cost: 17, total_cost: 30, rpm: 6, tpm: 720, average_duration_ms: 1350, active_users: 35
    } })
    const wrapper = mountDashboard()
    await flushPromises()
    const strip = wrapper.getComponent(AdminDashboardMetricsStrip)
    expect(strip.findAll('dt').map(dt => dt.text())).toEqual([
      'apiKeys', 'accounts', 'todayRequests', 'users', 'todayTokens', 'totalTokens', 'performance', 'avgResponse'
    ].map(key => `admin.dashboard.${key}`))
    expect(strip.findAll('dd:first-of-type').map(dd => dd.text())).toEqual([
      '12', '9', '67', '+4', '1.50K', '2.50M', '6 RPM', '1.35s'
    ])
    expect(strip.findAll('s').map(s => s.text())).toEqual(['$5.00', '$30.00'])
    expect(strip.findAll('[title="admin.dashboard.accountCost"]').map(span => span.text())).toEqual(['$2.00', '$17.00'])
    expect(strip.text()).toContain('2 common.error')
    expect(strip.text()).toContain('720 TPM')
    expect(strip.text()).toContain('35 admin.dashboard.activeUsers')
    expect(strip.find('svg, icon-stub').exists()).toBe(false)
  })
})
