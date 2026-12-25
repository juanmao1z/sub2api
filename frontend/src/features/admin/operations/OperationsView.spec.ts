import { reactive } from 'vue'
import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { createI18n } from 'vue-i18n'
import OperationsView from './OperationsView.vue'
import { list, parse, text } from './forms'

const api = vi.hoisted(() => ({ get: vi.fn(), put: vi.fn(), post: vi.fn(), delete: vi.fn() }))
const route = reactive({ path: '' })
vi.mock('@/api/client', () => ({ apiClient: api }))
vi.mock('@/utils/format', () => ({ formatDateTimeToMinute: (value: string) => value }))
vi.mock('vue-router', () => ({ useRoute: () => route }))
vi.mock('@/components/layout/AppLayout.vue', () => ({ default: { template: '<main><slot /></main>' } }))
vi.mock('@/components/common/BaseDialog.vue', () => ({ default: { props: ['show'], template: '<dialog v-if="show"><slot /><slot name="footer" /></dialog>' } }))
const render = async (path: string) => {
  route.path = `/admin/${path}`
  const wrapper = mount(OperationsView, { global: {
    plugins: [createI18n({ legacy: false, locale: 'en' })],
    stubs: { RouterLink: { template: '<a><slot /></a>' } }
  } })
  await flushPromises()
  return wrapper
}
const fixtures: Record<string, unknown> = {
  'account-ops/config': { config: { groups: [], webhooks: [{ id: 'web', name: 'team', url: 'private', secret: 'private' }], balance_thresholds: [], quota_thresholds: [] } },
  'account-ops/threshold-accounts': { items: [{ account_id: 42, account_name: 'team', balance: 0, wallet_identity: 'private' }] },
  'credential-guard': { items: [{ account_id: 9, config: { login_email: 'private', relogin_endpoint: 'private', password: 'private' } }] },
  'ops-automation': { oauth: [], ranking: {}, ramp: {}, oauth_fallback: {}, admission: {} },
  'ops-automation/reasoning': [],
  'serverless': { config: { pods: [{ id: 'pod1', endpoint: 'private' }], regions: [] } },
  'security-penalties/config': { version: 10, threshold: 4, group_ids: [1], exempt_user_ids: [3], window_hours: 12, duration_hours: 24, all_groups: true },
  'request-captures': { items: [{ id: 'cap1', target_type: 'account', target_id: 1, status: 'active', content: 'private' }] },
  'request-captures/config': { small_request_enabled: false, instance_id: 'local' },
  'upstream-monitor/channels': { items: [{ id: 1, name: 'channel', site_url: 'private', password: 'private' }] },
  'system/mihomo': { dynamic_proxies: ['private'], subscription_items: ['private'], error: 'private', node_states: [] }
}
beforeEach(() => {
  vi.resetAllMocks()
  api.get.mockImplementation(async (url: string) => ({ data: fixtures[url.slice('/admin/'.length)] ?? { items: [] } }))
})

describe('admin operations', () => {
  it.each([
    ['account-ops', 'Accounts'], ['account-ops/channels', 'Webhooks'], ['account-ops/records', 'Alerts'], ['account-ops/rules', 'Balance thresholds'],
    ['ops-automation', 'Reasoning plans'], ['credential-guard', 'Guard policies'], ['excel-grants', 'Model routing'], ['serverless', 'Pods'],
    ['security-penalties', 'Penalty settings'], ['request-captures', 'Task records'], ['request-captures/settings', 'Storage settings'],
    ['request-captures/small', 'Small request retention'], ['upstream-monitor', 'Channel overview'], ['mihomo', 'Mihomo settings'],
    ['mihomo/dynamic', 'Dynamic proxies'], ['mihomo/kernel', 'Private listener'], ['mihomo/nodes', 'Saved nodes']
  ])('loads %s without exposing internal fields', async (path, heading) => {
    const wrapper = await render(path)
    expect(wrapper.findAll('h2').map(h => h.text())).toContain(heading)
    expect(wrapper.html()).not.toMatch(/>private<|value="private"/)
    expect(api.get.mock.calls.every(([url]) => !/sensitive-access|small\/stats|\/requests|\/ownership|\/balance|\/export|\/probe|\/authorize/.test(url))).toBe(true)
    expect(api.post).not.toHaveBeenCalled()
    wrapper.unmount()
  })
  it('submits an explicit batch of account IDs and a numeric threshold', async () => {
    const w = await render('account-ops/rules')
    await w.get('section button').trigger('click')
    await w.get('[name=account_ids]').setValue('42, 42, 7')
    await w.get('[name=threshold]').setValue('0.25')
    await w.get('form').trigger('submit')
    await flushPromises()
    expect(api.put).toHaveBeenCalledWith('/admin/account-ops/rules/batch', {
      account_ids: [42, 7], rule: { kind: 'balance', enabled: true, threshold: 0.25, unit: 'USD', notify_alert: true, notify_recovery: true }
    })
    w.unmount()
  })
  it('saves the small-request preference independently of global capture settings', async () => {
    const w = await render('request-captures/small')
    await w.get('section button').trigger('click')
    await w.get('[name=enabled]').setValue(true)
    await w.get('form').trigger('submit')
    await flushPromises()
    expect(api.put).toHaveBeenCalledWith('/admin/request-captures/small/config', { enabled: true })
    w.unmount()
  })
  it('preserves penalty version and unrelated groups on configuration changes', async () => {
    const w = await render('security-penalties')
    await w.get('section button').trigger('click')
    await w.get('[name=threshold]').setValue('5')
    await w.get('form').trigger('submit')
    await flushPromises()
    expect(api.put).toHaveBeenCalledWith('/admin/security-penalties/config', expect.objectContaining({ threshold: 5, version: 10, group_ids: [1], exempt_user_ids: [3] }))
    expect(api.post).not.toHaveBeenCalled()
    w.unmount()
  })
  it.each(['credential-guard', 'account-ops/channels', 'serverless', 'upstream-monitor'])('never pre-fills secret fields on %s', async path => {
    const w = await render(path)
    await w.get('td button').trigger('click')
    expect(w.get('form').findAll('input').some(input => input.element.value.includes('private'))).toBe(false)
    expect(w.get('form').findAll('input[type=password]').every(input => input.element.value === '')).toBe(true)
    expect(w.get('form').findAll('[name=password], [name=api_token], [name=totp_secret]')).toHaveLength(0)
    w.unmount()
  })
  it('clears sensitive inputs after a failed save', async () => {
    const w = await render('mihomo/dynamic')
    api.post.mockRejectedValueOnce(new Error('private'))
    await w.get('section button').trigger('click')
    await w.get('[name=proxies]').setValue('private')
    await w.get('form').trigger('submit')
    await flushPromises()
    expect(w.get<HTMLInputElement>('[name=proxies]').element.value).toBe('')
    expect(w.get('[role=alert]').text()).not.toContain('private')
    w.unmount()
  })
  it('does not render backend error details or discard unsaved changes', async () => {
    const w = await render('request-captures/small')
    api.put.mockRejectedValueOnce(new Error('private'))
    await w.get('section button').trigger('click')
    await w.get('[name=enabled]').setValue(true)
    await w.get('form').trigger('submit')
    await flushPromises()
    expect(w.get('[role=alert]').text()).not.toContain('private')
    expect(w.get<HTMLInputElement>('[name=enabled]').element.checked).toBe(true)
    expect(api.get).toHaveBeenCalledTimes(1)
    w.unmount()
  })
  it('aborts a stale read when moving between pages', async () => {
    let resolve!: (value: unknown) => void
    api.get.mockImplementationOnce(() => new Promise(r => { resolve = r }))
    const w = await render('account-ops/records')
    route.path = '/admin/mihomo/kernel'
    await flushPromises()
    expect(api.get.mock.calls[0][1].signal.aborted).toBe(true)
    resolve({ data: { items: [] } })
    await flushPromises()
    expect(w.get('h2').text()).toBe('Private listener')
    w.unmount()
  })
  it('rejects invalid IDs and embedded endpoint credentials', () => {
    const ids = list('ids', ['ID', 'ID'], [], true, true)
    for (const v of ['0', '-1', '1.1', '1, invalid', '9007199254740992', ',']) expect(() => parse(ids, v)).toThrow()
    const endpoint = text('endpoint', ['URL', 'URL'])
    for (const v of ['https://a:b@example.org', 'https://example.org/?key=value', 'file:///endpoint']) expect(() => parse(endpoint, v)).toThrow()
  })
})
