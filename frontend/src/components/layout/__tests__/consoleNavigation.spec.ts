import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount, RouterLinkStub } from '@vue/test-utils'
import { nextTick, reactive } from 'vue'
import { adminRoutes } from '@/router/adminRoutes'
import AppSidebar from '../AppSidebar.vue'
import ConsoleNavigationSearch from '../ConsoleNavigationSearch.vue'

const settings = reactive({
  payment_enabled: true,
  teams_enabled: true,
  subscription_enabled: true,
  model_plaza_enabled: true,
  risk_control_enabled: true,
  affiliate_enabled: true,
  plugin_management_enabled: true,
  mcp_enabled: true,
  available_channels_enabled: true,
  custom_menu_items: [{ id: 'owner', visibility: 'admin', label: 'Owner' }, { id: 'custom', label: 'Custom' }]
})
const app = reactive({
  publicSettingsLoaded: false, backendModeEnabled: false,
  sidebarCollapsed: false, mobileOpen: false,
  setSidebarCollapsed(collapsed: boolean) { this.sidebarCollapsed = collapsed },
  cachedPublicSettings: settings, siteLogo: '', siteName: 'Example'
})
const auth = reactive({ isAdmin: false, isSimpleMode: false, isAuthenticated: true, user: { id: 1 } })
const route = reactive({ path: '/dashboard' })
const tour = { selector: '' }
const push = vi.fn()
vi.mock('@/stores/app', () => ({ useAppStore: () => app }))
vi.mock('@/stores', () => ({
  useAppStore: () => app, useAuthStore: () => auth,
  useOnboardingStore: () => ({ isCurrentStep: (selector: string) => tour.selector === selector }),
  useAdminSettingsStore: () => ({ customMenuItems: [], fetch: vi.fn() })
}))
vi.mock('vue-router', () => ({ useRoute: () => route, useRouter: () => ({ push }) }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))
vi.mock('@/composables/useBatchImageAccess', () => ({
  useBatchImageAccess: () => ({ canUseBatchImage: { value: false }, refreshBatchImageAccess: vi.fn() })
}))
vi.mock('@/components/common/VersionBadge.vue', () => ({ default: { template: '<span />' } }))
vi.mock('../SidebarBilling.vue', () => ({ default: { name: 'SidebarBilling', template: '<div data-billing />', props: ['purchaseLabel'] } }))
vi.mock('../UserMenu.vue', () => ({ default: { template: '<div />' } }))

enableAutoUnmount(afterEach)
function render() {
  const wrapper = mount(AppSidebar, { global: { stubs: { RouterLink: RouterLinkStub } } })
  const palette = wrapper.getComponent(ConsoleNavigationSearch)
  return {
    wrapper,
    // Only menu and footer destinations; the brand and logo are shortcuts to the dashboard.
    sidebar: () => wrapper.findAllComponents(RouterLinkStub)
      .filter(link => link.classes().includes('nav-link'))
      .map(link => link.props('to')),
    palette: () => palette.props('links').map(item => item.path),
    actions: () => palette.props('actions').map(item => item.path)
  }
}

beforeEach(() => {
  sessionStorage.clear()
  tour.selector = ''
  settings.risk_control_enabled = true
  app.publicSettingsLoaded = app.backendModeEnabled = app.sidebarCollapsed = false
  settings.teams_enabled = settings.payment_enabled = settings.subscription_enabled = true
  auth.isAdmin = auth.isSimpleMode = false
  route.path = '/dashboard'
  push.mockReset()
})

describe('full admin navigation', () => {
  beforeEach(() => {
    auth.isAdmin = true
    app.publicSettingsLoaded = true
    route.path = '/admin/dashboard'
  })

  it('opens the four admin categories by default and follows personal routes and the keys tour', async () => {
    const { wrapper } = render()
    const sections = wrapper.findAll('button[data-section]')
    expect(sections.map(button => button.attributes('data-section'))).toEqual([
      'admin-overview', 'admin-resources', 'admin-commerce', 'admin-system', 'personal'
    ])
    expect(sections.map(button => button.attributes('aria-expanded'))).toEqual(['true', 'true', 'true', 'true', 'false'])
    const personal = wrapper.get('[data-section="personal"]')
    const keys = wrapper.get('[data-tour="sidebar-my-keys"]')
    expect(keys.element.closest('[inert]')).not.toBeNull()
    route.path = '/keys'
    await nextTick()
    expect(personal.attributes('aria-expanded')).toBe('true')
    expect(keys.element.closest('[inert]')).toBeNull()
    await personal.trigger('click')
    expect(personal.attributes('aria-expanded')).toBe('false')
    expect(personal.find('.section-dot').exists()).toBe(true)
    // Driver.js marks a new active element without changing the route or a Vue ref.
    tour.selector = '[data-tour="sidebar-my-keys"]'
    keys.element.classList.add('driver-active-element')
    await flushPromises()
    expect(personal.attributes('aria-expanded')).toBe('true')
    tour.selector = ''
    keys.element.classList.remove('driver-active-element')
    await flushPromises()
    expect(personal.attributes('aria-expanded')).toBe('false')
  })

  it('toggles groups and follows nested routes unless manually overridden in this session', async () => {
    const { wrapper } = render()
    const channels = wrapper.get('[data-group="/admin/channels"]')
    expect(channels.attributes('aria-expanded')).toBe('false')
    await channels.trigger('click')
    expect(channels.attributes('aria-expanded')).toBe('true')
    const network = wrapper.get('[data-group="admin-network-tools"]')
    const resources = wrapper.get('[data-section="admin-resources"]')
    expect(network.attributes('aria-expanded')).toBe('false')
    route.path = '/admin/mihomo/nodes'
    await nextTick()
    expect(network.attributes('aria-expanded')).toBe('true')
    expect(resources.attributes('aria-expanded')).toBe('true')
    const nodes = wrapper.get('[aria-label="adminConsole.nodes"]')
    expect(nodes.classes()).toContain('current')
    expect(nodes.element.closest('[inert]')).toBeNull()
    expect(wrapper.get('[aria-label="adminConsole.mihomo"]').classes()).not.toContain('current')
    await network.trigger('click')
    expect(nodes.element.closest('[inert]')).not.toBeNull()
    await resources.trigger('click')
    expect(resources.find('.section-dot').exists()).toBe(true)
    wrapper.unmount()
    const restored = render().wrapper
    expect(restored.get('[data-section="admin-resources"]').attributes('aria-expanded')).toBe('false')
    expect(restored.get('[data-group="admin-network-tools"]').attributes('aria-expanded')).toBe('false')
    expect(restored.get('[data-group="/admin/channels"]').attributes('aria-expanded')).toBe('true')
  })

  it('keeps a single copy of every destination in both the menu and the command palette', () => {
    const { wrapper, sidebar, palette } = render()
    const native = wrapper.findAll('nav a[href]').map(link => link.attributes('href'))
    const menu = [...sidebar(), ...native]
    expect(new Set(menu).size).toBe(menu.length)
    expect(new Set(palette()).size).toBe(palette().length)
    expect(new Set(palette())).toEqual(new Set(menu))
  })

  it('keeps every visible admin route mounted and searchable even when all categories are closed', async () => {
    const { wrapper, sidebar, palette } = render()
    for (const section of wrapper.findAll('[data-section][aria-expanded="true"]')) await section.trigger('click')
    expect(wrapper.findAll('.section-accordion[inert]')).toHaveLength(5)
    const paths = adminRoutes.filter(record => !record.redirect && !record.meta?.hideInMenu)
      .map(record => record.path.replace(/\/:id\(\\d\+\)\?$/, ''))
    for (const links of [sidebar(), palette()]) {
      expect(links).toEqual(expect.arrayContaining(paths))
    }
  })

  it('places new static admin routes in configuration while skipping hidden and detail pages', () => {
    const meta = { requiresAdmin: true, titleKey: 'adminConsole.future' }
    const component = { template: '<div />' }
    const count = adminRoutes.length
    adminRoutes.push(
      { path: '/admin/future', component, meta },
      { path: '/admin/future/:slug', component, meta },
      { path: '/admin/hidden', component, meta: { ...meta, hideInMenu: true } }
    )
    try {
      const { wrapper, sidebar, palette } = render()
      const config = wrapper.get('[data-group="admin-config"]').element.nextElementSibling
      expect(config?.querySelector('[aria-label="adminConsole.future"]')).not.toBeNull()
      for (const links of [sidebar(), palette()]) {
        expect(links).toContain('/admin/future')
        expect(links).not.toContain('/admin/future/:slug')
        expect(links).not.toContain('/admin/hidden')
      }
    } finally {
      adminRoutes.splice(count)
    }
  })

  it('keeps disabled routes out of the fallback while leaving other security tools available', async () => {
    const { sidebar, palette } = render()
    settings.teams_enabled = settings.risk_control_enabled = false
    await nextTick()
    for (const links of [sidebar(), palette()]) {
      expect(links).not.toContain('/admin/teams')
      expect(links).not.toContain('/admin/risk-control/records')
      expect(links).not.toContain('/admin/prompt-audit')
      expect(links).toContain('/admin/credential-guard')
    }
  })

  it('preserves onboarding targets on their original routes, including nested promotions', () => {
    const { wrapper } = render()
    const targets = {
      '#sidebar-channel-manage': '/admin/accounts',
      '#sidebar-group-manage': '/admin/groups',
      '#sidebar-wallet': '/admin/redeem',
      '[data-tour="sidebar-my-keys"]': '/keys'
    }
    for (const [selector, path] of Object.entries(targets)) {
      expect(wrapper.getComponent(selector).props('to')).toBe(path)
    }
  })

  it('condenses personal routes into one active rail button and opens them on click', async () => {
    app.sidebarCollapsed = true
    route.path = '/keys'
    const { wrapper, sidebar, palette } = render()
    const button = wrapper.get('button[aria-label="nav.myAccount"]')
    expect(button.classes()).toContain('current')
    expect(sidebar()).not.toContain('/keys')
    expect(palette()).toContain('/keys')
    await button.trigger('click')
    expect(wrapper.get('[data-section="personal"]').attributes('aria-expanded')).toBe('true')
    expect(sidebar()).toContain('/keys')
  })
})

describe('permitted navigation', () => {
  it('requires explicit loaded payment settings in the sidebar, billing summary and search', async () => {
    const { wrapper, sidebar, palette } = render()
    await flushPromises()
    for (const enabled of [false, true, false]) {
      if (app.publicSettingsLoaded) settings.payment_enabled = enabled
      await nextTick()
      for (const links of [sidebar(), palette()]) {
        expect(links.includes('/purchase')).toBe(enabled)
        expect(links.includes('/orders')).toBe(enabled)
        expect(links).toContain('/usage')
      }
      expect(wrapper.find('[data-billing]').exists()).toBe(true)
      expect(wrapper.findComponent({ name: 'SidebarBilling' }).props('purchaseLabel')).toBe(enabled ? 'nav.recharge' : undefined)
      app.publicSettingsLoaded = true
    }
    app.sidebarCollapsed = true
    await nextTick()
    expect(wrapper.find('[data-billing]').exists()).toBe(false)
  })

  it('keeps personal quick actions and native canvas under the same access checks as the menu', async () => {
    const { wrapper, sidebar, palette, actions } = render()
    expect(wrapper.get('a[href="/canvas/"]').attributes('href')).toBe('/canvas/')
    expect(actions()).toEqual(['/keys?create=1', '/docs?page=agent-setup'])
    for (const links of [sidebar(), palette()]) {
      expect(links).toContain('/model-plaza?embedded=1')
      expect(links).toContain('/teams')
      expect(links).toContain('/tickets')
      expect(links).toContain('/custom/custom')
      expect(links).not.toContain('/custom/owner')
      expect(links.some(path => String(path).startsWith('/admin/'))).toBe(false)
    }
    settings.teams_enabled = false
    await nextTick()
    expect(palette()).not.toContain('/teams')
    app.backendModeEnabled = true
    await nextTick()
    expect(palette()).toEqual([])
    expect(actions()).toEqual([])
  })

  it('links the admin ticket list from the sidebar and search while viewing a ticket', () => {
    auth.isAdmin = true
    route.path = '/admin/tickets/42'
    const { wrapper, sidebar, palette } = render()
    for (const links of [sidebar(), palette()]) {
      expect(links.filter(path => String(path).startsWith('/admin/tickets'))).toEqual(['/admin/tickets'])
      expect(links).toContain('/tickets')
    }
    expect(wrapper.get('[aria-label="adminConsole.tickets"]').classes()).toContain('current')
    expect(wrapper.getComponent(ConsoleNavigationSearch).props('links')).toContainEqual(
      expect.objectContaining({ path: '/admin/tickets', label: 'adminConsole.tickets' })
    )
  })

  it('gates administrative subscriptions and personal billing independently', async () => {
    auth.isAdmin = true
    route.path = '/admin/dashboard'
    const { wrapper, sidebar, palette, actions } = render()
    expect(wrapper.find('[data-billing]').exists()).toBe(false)
    expect(actions()).toEqual([])
    for (const simple of [false, true]) {
      auth.isSimpleMode = simple
      for (const enabled of [false, true]) {
        settings.subscription_enabled = enabled
        await nextTick()
        for (const links of [sidebar(), palette()]) {
          expect(links.includes('/admin/subscriptions')).toBe(!simple && enabled)
        }
      }
    }
  })

  it('filters by keywords and uses Enter for the active result', async () => {
    const { wrapper } = render()
    await wrapper.get('button.search-trigger').trigger('click')
    await nextTick()
    const input = document.querySelector<HTMLInputElement>('[role=combobox]')!
    expect(document.activeElement).toBe(input)
    input.value = 'magpie setup'
    input.dispatchEvent(new Event('input'))
    await nextTick()
    input.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter' }))
    expect(push).toHaveBeenCalledWith('/docs?page=agent-setup')
  })
})
