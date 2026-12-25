import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import SecurityView from '../SecurityView.vue'
import AffiliateCodes from '@/features/user/account/AffiliateCodes.vue'

const api = vi.hoisted(() => ({
  getSecuritySummary: vi.fn(), getSecurityVerificationFactors: vi.fn(), getSecurityEvents: vi.fn(),
  updateAPIKeyCreateVerification: vi.fn(), createAffiliateCode: vi.fn(), deleteAffiliateCode: vi.fn(),
}))
vi.mock('@/api/user', () => ({ default: api }))
vi.mock('@/stores/app', () => ({ useAppStore: () => ({ showError: vi.fn() }) }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key, locale: { value: 'en' } }) }))
vi.mock('@/components/layout/AppLayout.vue', () => ({ default: { template: '<main><slot /></main>' } }))
vi.mock('@/utils/format', () => ({ formatDateTime: (date: string) => date }))

const options = { global: { stubs: { RouterLink: true } } }
describe('Account extensions', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    sessionStorage.clear()
    api.getSecuritySummary.mockResolvedValue({ restricted: false, states: [] })
    api.getSecurityVerificationFactors.mockResolvedValue({ available_methods: ['password'], create_verification_configurable: false })
    api.getSecurityEvents.mockResolvedValue({ total: 0, items: [] })
  })

  it('shows the backend empty state and hides unsupported verification controls', async () => {
    const wrapper = mount(SecurityView, options)
    await flushPromises()
    expect(wrapper.text()).toContain('No security records')
    expect(wrapper.text()).toContain('Password')
    expect(wrapper.find('select').exists()).toBe(false)
    expect(api.getSecurityEvents).toHaveBeenCalledWith(1, 20)
  })

  it('uses server pagination and only updates a configurable verification preference on demand', async () => {
    api.getSecurityEvents.mockResolvedValue({ total: 21, items: [{ id: 2, reason: 'Audit', count: 4, request_id: 'req-42' }] })
    api.getSecurityVerificationFactors.mockResolvedValue({ available_methods: ['totp'], create_verification_configurable: true })
    api.updateAPIKeyCreateVerification.mockResolvedValue({ available_methods: ['totp'], create_verification_configurable: true })
    const wrapper = mount(SecurityView, options)
    await flushPromises()
    expect(wrapper.text()).toContain('req-42')
    await wrapper.findAll('button').find(button => button.text() === 'Next')!.trigger('click')
    await flushPromises()
    expect(api.getSecurityEvents).toHaveBeenLastCalledWith(2, 20)
    expect(api.updateAPIKeyCreateVerification).not.toHaveBeenCalled()
    await wrapper.get('select').setValue('on')
    expect(api.updateAPIKeyCreateVerification).toHaveBeenCalledWith('on')
  })

  it('validates, creates, confirms and deletes only returned invite records', async () => {
    api.createAffiliateCode.mockResolvedValue({ id: 5, code: 'CODE5' })
    api.deleteAffiliateCode.mockResolvedValue({ deleted: true })
    const wrapper = mount(AffiliateCodes, { props: { userId: 7, activeCode: 'MAIN' } })
    await wrapper.get('input').setValue('bad!')
    await wrapper.get('form').trigger('submit')
    expect(api.createAffiliateCode).not.toHaveBeenCalled()
    await wrapper.get('input').setValue('code5')
    await wrapper.get('form').trigger('submit')
    await flushPromises()
    expect(api.createAffiliateCode).toHaveBeenCalledWith('CODE5')
    expect(wrapper.text()).toContain('CODE5')
    await wrapper.get('li button').trigger('click')
    expect(api.deleteAffiliateCode).not.toHaveBeenCalled()
    await wrapper.get('li .btn-ghost').trigger('click')
    await flushPromises()
    expect(api.deleteAffiliateCode).toHaveBeenCalledWith(5)
    expect(wrapper.emitted('changed')).toHaveLength(2)
    expect(wrapper.find('li').exists()).toBe(false)
  })
})
