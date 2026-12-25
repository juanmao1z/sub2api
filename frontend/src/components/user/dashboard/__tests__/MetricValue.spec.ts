import { afterEach, describe, it, expect, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { nextTick } from 'vue'
import MetricValue from '../MetricValue.vue'

afterEach(() => { vi.unstubAllGlobals(); vi.restoreAllMocks() })

describe('dashboard metric motion', () => {
  it('resumes from the visible value and lands on the exact target', async () => {
    vi.stubGlobal('matchMedia', () => ({ matches: false }))
    let next!: FrameRequestCallback
    vi.stubGlobal('requestAnimationFrame', (fn: FrameRequestCallback) => { next = fn; return 1 })
    const cancel = vi.fn()
    vi.stubGlobal('cancelAnimationFrame', cancel)
    vi.spyOn(performance, 'now').mockReturnValue(100)
    const view = mount(MetricValue, { props: { value: 0, format: String } })
    await view.setProps({ value: 100 })
    next(280)
    await nextTick()
    expect(view.text()).toBe('87.5')
    await view.setProps({ value: 0.0001 })
    expect(cancel).toHaveBeenCalled()
    next(99)
    await nextTick()
    expect(view.text()).toBe('87.5')
    next(500)
    await nextTick()
    expect(view.text()).toBe('0.0001')
    view.unmount()
  })

  it('skips animation when reduced motion is requested', async () => {
    vi.stubGlobal('matchMedia', () => ({ matches: true }))
    const view = mount(MetricValue, { props: { value: 12, format: String } })
    await view.setProps({ value: 4 })
    expect(view.text()).toBe('4')
    view.unmount()
  })
})
