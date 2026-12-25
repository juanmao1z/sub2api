import { beforeEach, describe, expect, it, vi } from 'vitest'
import { reactive } from 'vue'
import { mount, flushPromises } from '@vue/test-utils'
import { teamsAPI } from '@/api/teams'
import TeamsView from '@/views/user/TeamsView.vue'
import TeamDetailView from '@/views/user/TeamDetailView.vue'
import TeamInviteView from '@/views/user/TeamInviteView.vue'
import TeamWallet from '../TeamWallet.vue'
import TeamForm from '../TeamForm.vue'
import TeamKeys from '../TeamKeys.vue'
import type { TeamSummary } from '@/types/teams'

const app = reactive({ publicSettingsLoaded: true, cachedPublicSettings: { teams_enabled: true }, showError: vi.fn(), showSuccess: vi.fn(), fetchPublicSettings: vi.fn() })
const auth = reactive({ isAuthenticated: true, user: { id: 2, balance: 5 }, refreshUser: vi.fn(async () => {}) })
const route = reactive({ query: { tab: '' }, params: { id: '9', token: 'invite' }, path: '/teams/invite/invite' })
const router = { push: vi.fn(), replace: vi.fn() }
const options = { global: { stubs: { RouterLink: { template: '<a><slot /></a>' } } } }
vi.mock('vue-router', () => ({ useRoute: () => route, useRouter: () => router }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ locale: { value: 'en' } }) }))
vi.mock('@/stores/app', () => ({ useAppStore: () => app }))
vi.mock('@/stores/auth', () => ({ useAuthStore: () => auth }))
vi.mock('@/composables/useClipboard', () => ({ useClipboard: () => ({ copyToClipboard: vi.fn() }) }))
vi.mock('@/utils/format', () => ({ formatDateTimeToMinute: (s: string) => s }))
vi.mock('@/components/layout/AppLayout.vue', () => ({ default: { template: '<main><slot /></main>' } }))
vi.mock('@/components/layout/AuthLayout.vue', () => ({ default: { template: '<aside><slot /></aside>' } }))
vi.mock('@/components/common/BaseDialog.vue', () => ({ default: { props: ['show'], template: '<div v-if="show"><slot /></div>' } }))
vi.mock('@/components/common/Pagination.vue', () => ({ default: { template: '<div />' } }))
vi.mock('@/components/common/DateRangePicker.vue', () => ({ default: { template: '<div />' } }))
vi.mock('@/api/groups', () => ({ userGroupsAPI: { getAvailable: vi.fn(async () => []) } }))
vi.mock('@/api/teams', () => ({ teamsAPI: {
  list: vi.fn(), listMyInvitations: vi.fn(), getById: vi.fn(), listMembers: vi.fn(), previewInvitation: vi.fn(), acceptInvitationByToken: vi.fn(),
  listLedger: vi.fn(), listApiKeys: vi.fn(), deposit: vi.fn(), withdraw: vi.fn(), create: vi.fn(), update: vi.fn()
} }))
const team = { id: 9, name: 'Studio', status: 'active', my_role: 'member', my_status: 'active', my_quota_used: 1.25, max_members: 15, max_api_keys: 20, allow_member_key_creation: false } as TeamSummary
beforeEach(() => {
  vi.clearAllMocks()
  app.publicSettingsLoaded = true
  app.cachedPublicSettings.teams_enabled = true
  auth.isAuthenticated = true
  route.params.id = '9'
  route.query.tab = ''
  vi.mocked(teamsAPI.list).mockResolvedValue([team])
  vi.mocked(teamsAPI.listMyInvitations).mockResolvedValue([])
  vi.mocked(teamsAPI.getById).mockResolvedValue(team)
  vi.mocked(teamsAPI.listMembers).mockResolvedValue([])
  vi.mocked(teamsAPI.listApiKeys).mockResolvedValue({ items: [] } as never)
  vi.mocked(teamsAPI.listLedger).mockResolvedValue({ items: [] } as never)
})

describe('Team workspace', () => {
  it('waits for settings and makes no team or invitation requests when disabled', async () => {
    app.publicSettingsLoaded = false
    const wrapper = mount(TeamsView, options)
    await flushPromises()
    expect(app.fetchPublicSettings).toHaveBeenCalledOnce()
    app.cachedPublicSettings.teams_enabled = false
    app.publicSettingsLoaded = true
    await flushPromises()
    expect(teamsAPI.list).not.toHaveBeenCalled()
    expect(teamsAPI.listMyInvitations).not.toHaveBeenCalled()
    app.cachedPublicSettings.teams_enabled = true
    await flushPromises()
    expect(wrapper.text()).toContain('Studio')
    expect(wrapper.text()).toContain('$1.2500')
    expect(wrapper.text()).not.toContain('Team balance')
    wrapper.unmount()
  })

  it('shows only the preview for guests and requires an explicit join after authentication', async () => {
    auth.isAuthenticated = false
    vi.mocked(teamsAPI.previewInvitation).mockResolvedValue({ team_name: 'Studio', role: 'member', valid: true } as never)
    vi.mocked(teamsAPI.acceptInvitationByToken).mockResolvedValue({ team_id: 9, role: 'member' })
    const wrapper = mount(TeamInviteView, options)
    await flushPromises()
    expect(wrapper.get('aside a').text()).toBe('Sign in to join')
    expect(teamsAPI.acceptInvitationByToken).not.toHaveBeenCalled()
    auth.isAuthenticated = true
    await flushPromises()
    await wrapper.get('main button').trigger('click')
    await flushPromises()
    expect(teamsAPI.acceptInvitationByToken).toHaveBeenCalledWith('invite')
    expect(router.replace).toHaveBeenCalledWith('/teams/9')
    wrapper.unmount()
  })

  it('discards stale team responses and hides management tabs from members', async () => {
    let resolve!: (v: TeamSummary) => void
    vi.mocked(teamsAPI.getById).mockReturnValueOnce(new Promise(r => { resolve = r }))
      .mockResolvedValueOnce({ ...team, id: 12, name: 'Research' })
    const wrapper = mount(TeamDetailView, options)
    route.params.id = '12'
    await flushPromises()
    resolve({ ...team, my_role: 'owner' })
    await flushPromises()
    expect(wrapper.get('h2').text()).toBe('Research')
    expect(wrapper.get('nav').text()).not.toContain('Wallet')
    expect(wrapper.get('nav').text()).not.toContain('Invitations')
    expect(teamsAPI.listMembers).toHaveBeenCalledWith(12)
    expect(teamsAPI.listMembers).toHaveBeenCalledTimes(1)
    await wrapper.findAll('nav button')[1].trigger('click')
    await flushPromises()
    expect(teamsAPI.listApiKeys).toHaveBeenCalledWith(12, expect.any(Object))
    expect(wrapper.text()).not.toContain('Create key')
    wrapper.unmount()
  })

  it('honors key deep links and ignores restricted wallet tabs for members', async () => {
    route.query.tab = 'keys'
    const wrapper = mount(TeamDetailView, options)
    await flushPromises()
    expect(teamsAPI.listApiKeys).toHaveBeenCalledWith(9, expect.any(Object))
    route.query.tab = 'wallet'
    await flushPromises()
    expect(teamsAPI.listLedger).not.toHaveBeenCalled()
    expect(teamsAPI.listMembers).toHaveBeenCalledWith(9)
    wrapper.unmount()
  })

  it('sends explicit limit clearing and preserves a zero spend limit', async () => {
    const wrapper = mount(TeamForm, { props: { team: { ...team, my_role: 'owner', daily_limit_usd: 25, monthly_limit_usd: 100 } } })
    const fields = wrapper.findAll('input[type="number"]')
    await fields[2].setValue('')
    await fields[3].setValue('0')
    await wrapper.get('form').trigger('submit')
    expect(teamsAPI.update).toHaveBeenCalledWith(9, expect.objectContaining({ clear_daily_limit: true, clear_monthly_limit: false, monthly_limit_usd: 0 }))
    wrapper.unmount()
  })

  it('reuses the same wallet reference on retry and refreshes the personal balance after success', async () => {
    vi.mocked(teamsAPI.deposit).mockRejectedValueOnce(new Error('offline')).mockResolvedValueOnce({} as never)
    const wrapper = mount(TeamWallet, { props: { team: { ...team, my_role: 'admin' } } })
    await wrapper.get('button').trigger('click')
    await wrapper.get('input[type="number"]').setValue('2.50')
    await wrapper.get('form').trigger('submit')
    await flushPromises()
    await wrapper.get('form').trigger('submit')
    await flushPromises()
    const calls = vi.mocked(teamsAPI.deposit).mock.calls
    expect(calls[0]).toEqual([9, expect.objectContaining({ amount: 2.5, ref_id: expect.any(String) })])
    expect(calls[0]).toEqual(calls[1])
    expect(auth.refreshUser).toHaveBeenCalledOnce()
    wrapper.unmount()
  })

  it('hides key creation when a member cannot create team keys and masks secrets in lists', async () => {
    vi.mocked(teamsAPI.listApiKeys).mockResolvedValue({ items: [{ id: 8, key: 'private', key_masked: 'public-mask', status: 'active', quota_used: 1 }] } as never)
    const wrapper = mount(TeamKeys, { props: { team } })
    await flushPromises()
    expect(wrapper.text()).toContain('public-mask')
    expect(wrapper.text()).not.toContain('private')
    expect(wrapper.text()).not.toContain('Create key')
    await wrapper.setProps({ team: { ...team, allow_member_key_creation: true } })
    expect(wrapper.text()).toContain('Create key')
    wrapper.unmount()
  })
})
