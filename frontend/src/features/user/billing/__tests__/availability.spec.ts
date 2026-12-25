import { describe, expect, it } from 'vitest'
import { canUsePayments, isOnlineMethod } from '../availability'

describe('billing availability', () => {
  it('requires both loaded settings and explicit enablement', () => {
    expect(canUsePayments({ publicSettingsLoaded: true, cachedPublicSettings: undefined })).toBe(false)
    for (const publicSettingsLoaded of [false, true]) {
      for (const enabled of [false, true]) {
        expect(canUsePayments({ publicSettingsLoaded, cachedPublicSettings: { payment_enabled: enabled } }))
          .toBe(publicSettingsLoaded && enabled)
      }
    }
  })

  it('checks the site-specific payment name as well as the provider ID', () => {
    expect(isOnlineMethod('ldc', 'LDC Pay')).toBe(true)
    expect(isOnlineMethod('stripe')).toBe(true)
    expect(isOnlineMethod('usdt_trc20')).toBe(false)
    expect(isOnlineMethod('custom', 'USDT-TRC20')).toBe(false)
    expect(isOnlineMethod('custom', '加密货币')).toBe(false)
  })
})
