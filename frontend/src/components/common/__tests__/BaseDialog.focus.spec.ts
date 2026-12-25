import { afterEach, describe, expect, it } from 'vitest'
import { enableAutoUnmount, mount } from '@vue/test-utils'
import { nextTick } from 'vue'
import BaseDialog from '../BaseDialog.vue'

enableAutoUnmount(afterEach)
const tab = (shiftKey = false) => document.dispatchEvent(new KeyboardEvent('keydown', {
  key: 'Tab', shiftKey, cancelable: true
}))

describe('BaseDialog focus management', () => {
  it('wraps visible controls only and restores focus when nested dialogs close', async () => {
    const opener = document.body.appendChild(document.createElement('button'))
    opener.focus()
    const parent = mount(BaseDialog, {
      props: { show: true, title: 'Search', headerless: true, width: 'wide' },
      slots: { default: '<button disabled></button><input autofocus><button id="last">End</button><button hidden></button>' }
    })
    await nextTick()
    const first = document.querySelector('input')!
    const last = document.querySelector('#last')!
    expect(document.activeElement).toBe(first)
    expect(tab(true)).toBe(false)
    expect(document.activeElement).toBe(last)
    expect(tab()).toBe(false)
    expect(document.activeElement).toBe(first)
    const child = mount(BaseDialog, { props: { show: true, title: 'Progress', showCloseButton: false } })
    await nextTick()
    const panels = document.querySelectorAll('.modal-content')
    expect(document.activeElement).toBe(panels[1])
    expect(tab()).toBe(false)
    child.unmount()
    expect(document.activeElement).toBe(first)
    await parent.setProps({ show: false })
    expect(document.activeElement).toBe(opener)
    opener.remove()
  })

  it('respects explicit stacking and Escape already handled by a nested popover', () => {
    const upper = mount(BaseDialog, { props: { show: true, title: 'A', zIndex: 80 } })
    const lower = mount(BaseDialog, { props: { show: true, title: 'B' } })
    const consumed = new KeyboardEvent('keydown', { key: 'Escape', cancelable: true })
    consumed.preventDefault()
    document.dispatchEvent(consumed)
    expect(upper.emitted('close')).toBeUndefined()
    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }))
    expect(upper.emitted('close')).toHaveLength(1)
    expect(lower.emitted('close')).toBeUndefined()
  })
})
