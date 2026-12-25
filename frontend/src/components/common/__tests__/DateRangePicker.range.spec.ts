import { enableAutoUnmount, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { nextTick, ref } from 'vue'
import DateRangePicker from '../DateRangePicker.vue'

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key, locale: ref('en') }) }))
enableAutoUnmount(afterEach)
beforeEach(() => {
  vi.useFakeTimers()
  vi.setSystemTime(new Date(2026, 8, 13, 12))
})
afterEach(() => {
  vi.restoreAllMocks()
  vi.useRealTimers()
})
const bounds = { startDate: '2026-09-12', endDate: '2026-09-13' }

describe('DateRangePicker committed window', () => {
  it('never infers rolling from initial, external or manual calendar dates', async () => {
    const wrapper = mount(DateRangePicker, { props: { ...bounds, centerRange: true } })
    const trigger = wrapper.get('.date-picker-trigger')
    expect(trigger.text()).not.toContain('dates.last24Hours')
    await wrapper.setProps({ startDate: bounds.endDate })
    await wrapper.setProps(bounds)
    expect(trigger.text()).not.toContain('dates.last24Hours')
    await trigger.trigger('click')
    await wrapper.findAll('.date-picker-preset')[2].trigger('click')
    const input = wrapper.findAll('input')[0]
    await input.setValue('2026-09-10')
    await input.setValue(bounds.startDate)
    await wrapper.get('.date-picker-apply').trigger('click')
    expect(wrapper.emitted('change')).toEqual([[{ ...bounds, preset: null }]])
    expect(trigger.text()).not.toContain('dates.last24Hours')
  })

  it('keeps the committed label while drafting and restores a rolling selection after cancellation', async () => {
    const wrapper = mount(DateRangePicker, { props: { ...bounds, startDate: bounds.endDate } })
    const trigger = wrapper.get('.date-picker-trigger')
    await trigger.trigger('click')
    await wrapper.findAll('.date-picker-preset')[2].trigger('click')
    expect(trigger.text()).toContain('dates.today')
    await wrapper.get('.date-picker-apply').trigger('click')
    await wrapper.setProps(bounds)
    await trigger.trigger('click')
    await wrapper.findAll('.date-picker-preset')[4].trigger('click')
    await wrapper.get('.date-picker-cancel').trigger('click')
    expect(trigger.text()).toContain('dates.last24Hours')
    await trigger.trigger('click')
    expect(wrapper.findAll('input').map(el => el.element.value)).toEqual(Object.values(bounds))
    expect(wrapper.get('[aria-pressed="true"]').text()).toBe('dates.last24Hours')
    expect(wrapper.emitted('change')).toHaveLength(1)
  })

  it('replaces an initial rolling preset when the parent mirrors newly chosen calendar dates', async () => {
    const wrapper = mount(DateRangePicker, { props: { ...bounds, preset: 'last24Hours' } })
    const trigger = wrapper.get('.date-picker-trigger')
    await trigger.trigger('click')
    await wrapper.findAll('.date-picker-preset')[0].trigger('click')
    await wrapper.get('.date-picker-apply').trigger('click')
    await wrapper.setProps({ startDate: bounds.endDate })
    expect(trigger.text()).toBe('dates.today')
  })

  it('uses inclusive calendar bounds and labels even with an explicit rolling preset', async () => {
    const wrapper = mount(DateRangePicker, { props: { ...bounds, calendarDays: true, preset: 'last24Hours' } })
    expect(wrapper.get('.date-picker-trigger').text()).toContain('Sep 12 – Sep 13')
    await wrapper.get('.date-picker-trigger').trigger('click')
    expect(wrapper.text()).not.toContain('dates.last24Hours')
    await wrapper.findAll('.date-picker-preset')[2].trigger('click')
    await wrapper.get('.date-picker-apply').trigger('click')
    expect(wrapper.emitted('change')).toEqual([[{ ...bounds, preset: null }]])
  })

  it('uses a teleported dialog and returns focus to the trigger below 640px', async () => {
    const media = window.matchMedia('(min-width: 640px)')
    vi.spyOn(window, 'matchMedia').mockReturnValue({ ...media, matches: false })
    const wrapper = mount(DateRangePicker, { props: bounds, attachTo: document.body })
    const trigger = wrapper.get<HTMLButtonElement>('.date-picker-trigger')
    trigger.element.focus()
    await trigger.trigger('click')
    await nextTick()
    expect(document.querySelector('[role="dialog"] .date-picker-content')).not.toBeNull()
    expect(document.body.classList.contains('modal-open')).toBe(true)
    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }))
    await nextTick()
    expect(trigger.attributes('aria-expanded')).toBe('false')
    expect(document.activeElement).toBe(trigger.element)
    expect(document.body.classList.contains('modal-open')).toBe(false)
  })
})
