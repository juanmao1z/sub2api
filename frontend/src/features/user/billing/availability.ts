import type { PublicSettings } from '@/types'

/** Payment links and actions are opt-in; redeem codes remain independent. */
export function canUsePayments(app: {
  publicSettingsLoaded: boolean
  cachedPublicSettings: Pick<PublicSettings, 'payment_enabled'> | null | undefined
}): boolean {
  return app.publicSettingsLoaded === true && app.cachedPublicSettings?.payment_enabled === true
}

/** Custom providers are configured by the site, separately from built-in methods. */
export function isOnlineMethod(type: string, displayName?: string) {
  return !/crypto|usdt|泰达币|加密货币|虚拟货币/i.test(`${type} ${displayName || ''}`)
}

/** Gateway return routes can mount before the root settings request finishes. */
export async function ensurePayments(app: Parameters<typeof canUsePayments>[0] & {
  fetchPublicSettings: () => Promise<unknown>
}) {
  if (!app.publicSettingsLoaded) await app.fetchPublicSettings()
  return canUsePayments(app)
}
