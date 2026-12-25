import { enableAutoUnmount, mount } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import Toast from '../Toast.vue'

const hideToast = vi.fn()
vi.mock('@/stores/app', () => ({
  useAppStore: () => ({
    hideToast,
    toasts: [
      { id: 'one', type: 'success', message: 'Saved', duration: 3200 },
      { id: 'two', type: 'warning', title: 'Warning', message: 'Review' }
    ]
  })
}))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))
enableAutoUnmount(afterEach)

describe('Toast', () => {
  it('preserves duration, semantic icons and independent dismissal', async () => {
    const wrapper = mount(Toast, { global: { stubs: { teleport: true } } })
    expect(wrapper.get('[aria-live="polite"]').text()).toContain('Saved')
    expect(wrapper.findAll('.toast-progress')).toHaveLength(1)
    expect(wrapper.get('.toast-progress').attributes('style')).toContain('3200ms')
    const icons = wrapper.findAll('.toast-icon')
    expect(icons[0].attributes('style')).toContain('--ui-success')
    expect(icons[1].attributes('style')).toContain('--ui-warning')
    await wrapper.findAll('button')[1].trigger('click')
    expect(hideToast).toHaveBeenCalledWith('two')
  })
})
