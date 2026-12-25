import { sanitizeUrl } from '@/utils/url'

export const DEFAULT_LOGO = '/logo.png?v=20260715'

export function resolveSiteLogo(value: string | null | undefined): string {
  const raw = value?.trim() || ''
  const safe = sanitizeUrl(raw, { allowRelative: true, allowDataUrl: true })
  if (!safe || /\.svg(?:$|[?#])/i.test(safe)) return DEFAULT_LOGO
  return safe
}

export function updateFavicon(logoUrl: string): void {
  const sanitizedLogoUrl = resolveSiteLogo(logoUrl)
  let link = document.querySelector<HTMLLinkElement>('link[rel="icon"]')
  if (!link) {
    link = document.createElement('link')
    link.rel = 'icon'
    document.head.appendChild(link)
  }

  link.type = 'image/png'
  link.href = sanitizedLogoUrl
}
