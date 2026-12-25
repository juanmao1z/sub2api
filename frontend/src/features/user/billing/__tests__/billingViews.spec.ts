import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount, RouterLinkStub } from '@vue/test-utils'
import RechargeMethodNav from '@/components/payment/RechargeMethodNav.vue'
import OrderTable from '@/components/payment/OrderTable.vue'
import SubscriptionsView from '@/views/user/SubscriptionsView.vue'
import type { PaymentOrder } from '@/types/payment'

const { settings, push, getMySubscriptions } = vi.hoisted(() => ({
  settings: { publicSettingsLoaded: false, cachedPublicSettings: { payment_enabled: false } },
  push: vi.fn(),
  getMySubscriptions: vi.fn(),
}))
vi.mock('@/stores/app', () => ({ useAppStore: () => settings }))
vi.mock('@/components/layout/AppLayout.vue', () => ({ default: { template: '<main><slot /></main>' } }))
vi.mock('@/components/common/DataTable.vue', () => ({ default: { template: '<table />' } }))
vi.mock('@/api/subscriptions', () => ({ default: { getMySubscriptions } }))
vi.mock('vue-router', async importOriginal => ({
  ...await importOriginal<typeof import('vue-router')>(),
  useRouter: () => ({ push }),
}))
vi.mock('vue-i18n', async importOriginal => ({
  ...await importOriginal<typeof import('vue-i18n')>(),
  useI18n: () => ({ t: (key: string) => key, locale: { value: 'en' } }),
}))

enableAutoUnmount(afterEach)

beforeEach(() => {
  vi.clearAllMocks()
  getMySubscriptions.mockResolvedValue([
    { id: 5, group_id: 4, status: 'active', group: { name: 'Starter', platform: 'openai' } },
    { id: 9, group_id: 9, status: 'expired', group: { name: 'Expired', platform: 'openai' } },
  ])
})

describe('billing surfaces', () => {
  it('links to the two recharge modes and indicates the current one', () => {
    const wrapper = mount(RechargeMethodNav, {
      props: { current: 'redeem' },
      global: { stubs: { RouterLink: RouterLinkStub, Icon: true } },
    })
    const links = wrapper.findAllComponents(RouterLinkStub)
    expect(links.map(link => link.props('to'))).toEqual(['/purchase', '/redeem'])
    expect(links[1].attributes('aria-current')).toBe('page')
  })

  it.each([[false, true], [true, false], [true, true]])('shows subscriptions, gates renewal (loaded=%s, enabled=%s)', async (loaded, enabled) => {
    settings.publicSettingsLoaded = loaded
    settings.cachedPublicSettings.payment_enabled = enabled
    const wrapper = mount(SubscriptionsView)
    await flushPromises()
    expect(wrapper.text()).toContain('Starter')
    expect(wrapper.text()).toContain('Expired')
    const buttons = wrapper.findAll('button')
    expect(buttons).toHaveLength(loaded && enabled ? 1 : 0)
    if (buttons.length) {
      await buttons[0].trigger('click')
      expect(push).toHaveBeenCalledWith({ path: '/purchase', query: { tab: 'subscription', group: '4' } })
    }
  })

  it('renders a mobile card with distinct credited and paid currencies and keeps its order action', async () => {
    const order: PaymentOrder = {
      id: 21, user_id: 1, amount: 50, pay_amount: 300, currency: 'CNY', fee_rate: 0,
      payment_type: 'alipay', out_trade_no: 'sub2_21', status: 'PENDING', order_type: 'balance',
      created_at: '2026-01-05T01:00:00Z', expires_at: '2026-01-05T02:00:00Z', refund_amount: 0,
    }
    const wrapper = mount(OrderTable, {
      props: { loading: false, mobileCards: true, orders: [order] },
      slots: { actions: '<template #actions="{ row }"><button>Cancel {{ row.id }}</button></template>' },
    })
    const card = wrapper.get('article')
    expect(card.text()).toContain('¥300.00')
    expect(card.text()).toContain('$50.00')
    expect(card.get('button').text()).toBe('Cancel 21')
    await wrapper.setProps({ mobileCards: false })
    expect(wrapper.find('article').exists()).toBe(false)
  })
})
