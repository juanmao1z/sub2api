import { createMemoryHistory, createRouter } from 'vue-router'
import { createI18n } from 'vue-i18n'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { nextTick } from 'vue'
import { afterEach, describe, expect, it, vi } from 'vitest'
import DocsView from '@/views/DocsView.vue'
import { docsRoutes } from '@/router/docsRoutes'
import zh from '@/i18n/locales/zh/docsAgent'
import en from '@/i18n/locales/en/docsAgent'
import commonZh from '@/i18n/locales/zh/common'
import commonEn from '@/i18n/locales/en/common'

const settings = vi.hoisted(() => ({ site_name: '', model_plaza_enabled: true, hide_ccs_import_button: false }))
const { copy, showError, showSuccess } = vi.hoisted(() => ({ copy: vi.fn(), showError: vi.fn(), showSuccess: vi.fn() }))
vi.mock('@/stores/app', () => ({ useAppStore: () => ({
  cachedPublicSettings: settings, apiBaseUrl: 'https://gateway.example.org/v1',
  siteLogo: '/old.svg', showSuccess, showError
}) }))
vi.mock('@/stores/auth', () => ({ useAuthStore: () => ({ isAuthenticated: false }) }))
vi.mock('@/composables/useClipboard', () => ({ useClipboard: () => ({ copyToClipboard: copy }) }))

enableAutoUnmount(afterEach)
afterEach(() => {
  vi.unstubAllGlobals()
  vi.restoreAllMocks()
  vi.clearAllMocks()
  document.body.innerHTML = ''
})

async function render(path = '/docs', width = 1440) {
  vi.stubGlobal('innerWidth', width)
  const router = createRouter({ history: createMemoryHistory(), routes: [
    ...docsRoutes,
    { path: '/:pathMatch(.*)*', component: { template: '<div />' } }
  ] })
  await router.push(path)
  await router.isReady()
  const i18n = createI18n({ legacy: false, locale: 'zh', messages: { zh: { ...commonZh, docsAgent: zh }, en: { ...commonEn, docsAgent: en } } })
  const view = mount(DocsView, {
    attachTo: document.body,
    global: { plugins: [i18n, router], stubs: { LocaleSwitcher: true, ThemeToggle: true, teleport: true } }
  })
  await flushPromises()
  const item = (id: string) => view.get(`[data-testid="${id}"]`)
  return { view, item, router, i18n }
}

describe('documentation', () => {
  it('serves an anonymous page with a safe logo, categorized navigation, prompt copy and translated content', async () => {
    const { view, item, i18n, router } = await render()
    expect(router.currentRoute.value.meta.requiresAuth).toBe(false)
    expect(view.get('.brand').text()).toBe(location.hostname)
    expect(view.get('.brand img').attributes('src')).toBe('/logo.png?v=20260715')
    expect(view.get('h1').text()).toBe('首次调用 API')
    expect(view.findAll('.categories a').map(link => link.text())).toEqual(Object.values(zh.categories))
    await item('docs-group-toggle-start').trigger('click')
    expect(item('docs-group-toggle-start').attributes('aria-expanded')).toBe('false')
    await view.get('.copy-prompt').trigger('click')
    expect(copy).toHaveBeenCalledWith(expect.stringContaining('https://gateway.example.org'), zh.promptCopied)
    await router.push('/docs?page=messages')
    await nextTick()
    expect(view.get('h1').text()).toBe('Anthropic Messages')
    expect(view.get('table').text()).toContain('anthropic-version')
    await item('docs-mobile-toc-toggle').trigger('click')
    expect(view.get('#docs-contents').classes()).toContain('open')
    await router.push('/docs?page=unknown')
    i18n.global.locale.value = 'en'
    await nextTick()
    expect(view.get('h1').text()).toBe('Your first API request')
  })

  it('selects a client through the keyboard search dialog', async () => {
    const { item, router, view } = await render()
    window.dispatchEvent(new KeyboardEvent('keydown', { key: 'k', ctrlKey: true }))
    await flushPromises()
    const input = item('docs-search-modal-input')
    await input.setValue('RikkaHub')
    expect(item('docs-search-result-0').text()).toContain('RikkaHub')
    await input.trigger('keydown', { key: 'ArrowDown' })
    await input.trigger('keydown', { key: 'Enter' })
    await flushPromises()
    expect(router.currentRoute.value.query).toEqual({ page: 'agent-setup', device: 'mobile', agent: 'rikkahub' })
    expect(view.get('h1').text()).toContain('RikkaHub')
    expect(view.find('[data-testid="docs-search-modal"]').exists()).toBe(false)
  })

  it('keeps the local key field separate from imports, navigation, examples and simulations', async () => {
    const { item, view, router } = await render('/docs?page=agent-setup')
    expect(view.findAll('[data-testid^="workflow-step-"]')).toHaveLength(4)
    expect(view.findAll('details')).toHaveLength(6)
    await item('workflow-step-3').trigger('click')
    expect(item('workflow-step-3').attributes('aria-pressed')).toBe('true')
    await item('agent-filter-ccswitch').trigger('click')
    expect(view.findAll('[data-testid="agent-card-grid"] a')).toHaveLength(4)
    const clipboard = { readText: vi.fn().mockResolvedValue('LOCAL_INPUT_ONLY'), writeText: vi.fn().mockResolvedValue(undefined) }
    vi.stubGlobal('navigator', { clipboard })
    const initial = view.findAll('a').map(link => link.attributes('href'))
    await item('docs-apikey-apply-btn').trigger('click')
    await flushPromises()
    const field = item('docs-apikey-paste-input').element as HTMLInputElement
    expect(field.type).toBe('password')
    expect(field.value).toBe('LOCAL_INPUT_ONLY')
    expect(view.html()).not.toContain('LOCAL_INPUT_ONLY')
    expect(view.findAll('a').map(link => link.attributes('href'))).toEqual(initial)
    expect(item('ccswitch-interactive-demo').text()).not.toContain('LOCAL_INPUT_ONLY')
    expect(router.currentRoute.value.fullPath).toBe('/docs?page=agent-setup')
    expect(clipboard.writeText).not.toHaveBeenCalled()
    await item('docs-apikey-copy-btn').trigger('click')
    expect(clipboard.writeText).toHaveBeenCalledWith('LOCAL_INPUT_ONLY')
    window.dispatchEvent(new Event('pagehide'))
    expect(field.value).toBe('')
    await router.push('/docs?page=agent-setup&agent=codex')
    await item('setup-mode-ccswitch').trigger('click')
    expect(item('agent-direct-ccs-import').attributes('href')).toContain('app=codex')
    await router.push('/docs?page=agent-setup&agent=cursor')
    await nextTick()
    expect(view.find('a[href^="ccswitch:"]').exists()).toBe(false)
    expect(view.find('[data-testid="setup-mode-ccswitch"]').exists()).toBe(false)
  })

  it('respects the site import visibility setting', async () => {
    settings.hide_ccs_import_button = true
    try {
      const { view, router } = await render('/docs?page=agent-setup')
      expect(view.find('a[href^="ccswitch:"]').exists()).toBe(false)
      expect(view.find('a[href^="magpie:"]').exists()).toBe(true)
      await router.push('/docs?page=agent-setup&agent=codex')
      await nextTick()
      expect(view.find('[data-testid="setup-mode-ccswitch"]').exists()).toBe(false)
      expect(view.find('[data-testid="agent-manual-panel"]').exists()).toBe(true)
    } finally {
      settings.hide_ccs_import_button = false
    }
  })

  it('uses the phone drawer and all 12 copy actions; never mounts desktop imports on mobile', async () => {
    const { item, view, router } = await render('/docs?page=agent-setup', 390)
    expect(view.get('h1').text()).toBe(zh.mobileTitle)
    await view.get('.menu').trigger('click')
    expect(view.get('#docs-sidebar').attributes('role')).toBe('dialog')
    window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }))
    await nextTick()
    expect(view.get('.menu').attributes('aria-expanded')).toBe('false')
    const matrix = item('mobile-base-url-matrix')
    const actions = matrix.findAll('tbody button')
    expect(actions).toHaveLength(12)
    await actions[2].trigger('click')
    expect(copy).toHaveBeenCalledWith('https://gateway.example.org')
    await actions[5].trigger('click')
    expect(copy).toHaveBeenCalledWith('https://gateway.example.org/v1beta')
    expect(view.find('a[href^="ccswitch:"], a[href^="magpie:"]').exists()).toBe(false)
    await router.push('/docs?page=agent-setup&device=mobile&agent=chatbox')
    await nextTick()
    await view.get('.protocols').findAll('button')[2].trigger('click')
    expect(view.get('.copy-row code').text()).toBe('Base URL: https://gateway.example.org')
    expect(view.find('a[href^="ccswitch:"], a[href^="magpie:"]').exists()).toBe(false)
    await view.get('.devices button').trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.query).toEqual({ page: 'agent-setup', device: 'desktop' })
    expect(view.get('h1').text()).toBe(zh.desktopTitle)
  })
})
