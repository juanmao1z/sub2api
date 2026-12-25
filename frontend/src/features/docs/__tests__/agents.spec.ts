import { describe, expect, it } from 'vitest'
import { agents, agentsFor, ccSwitchLink, gatewayOrigin, guideLink, magpieLink, mobileApps, mobileEndpoint, protocols, resolveGuide } from '../agents'

const origin = 'https://api.example.org:8443'

describe('Docs guide links', () => {
  it('honors explicit clients, device links and small-screen defaults', () => {
    expect(resolveGuide(undefined, undefined, true).mobile).toBe(true)
    expect(resolveGuide('desktop', undefined, true).mobile).toBe(false)
    expect(resolveGuide('mobile', undefined, false).mobile).toBe(true)
    expect(resolveGuide(undefined, 'codex', true).mobile).toBe(false)
    expect(resolveGuide(undefined, '  CHATBOX  ', false).app?.id).toBe('chatbox')
    expect(resolveGuide('', ['unrecognized'], false).app).toBeUndefined()
    expect(guideLink('mobile', 'kelivo')).toEqual({ path: '/docs', query: { page: 'agent-setup', device: 'mobile', agent: 'kelivo' } })
  })

  it('uses only http(s) origins, discarding credentials, paths and query strings', () => {
    expect(gatewayOrigin(`${origin}/v1?tracking=other#item`)).toBe(origin)
    for (const input of ['javascript:alert(1)', 'https://user:pass@host.example.org/', '', 'bad']) {
      expect(gatewayOrigin(input)).toBe(window.location.origin)
    }
  })

  it('matches the public 4 × 3 protocol matrix', () => {
    expect(mobileApps.map(app => protocols.map(id => mobileEndpoint(origin, app.id, id)))).toEqual([
      [`${origin}/v1`, `${origin}/v1`, origin],
      ...Array(3).fill([`${origin}/v1`, `${origin}/v1`, `${origin}/v1beta`])
    ])
  })

  it('allows only the documented public parameters in magpie', () => {
    const link = new URL(magpieLink(origin, '网关'))
    expect(link.protocol).toBe('magpie:')
    expect(link.host).toBe('import')
    expect(Object.fromEntries(link.searchParams)).toEqual({
      name: '网关', id: 'api.example.org', chat: `${origin}/v1`, responses: `${origin}/v1`,
      anthropic: origin, gemini: `${origin}/v1beta`, website: window.location.origin, keys: `${window.location.origin}/keys`
    })
  })

  it('generates supported CC Switch provider templates only', () => {
    const supported = agentsFor('ccswitch')
    expect(supported.map(agent => agent.id)).toEqual(['claude-code', 'codex', 'gemini-cli', 'grok-build'])
    for (const agent of agents.filter(item => !supported.includes(item))) expect(ccSwitchLink(origin, 'Gateway', agent)).toBeUndefined()
    const links = supported.map(agent => new URL(ccSwitchLink(origin, 'Gateway', agent)!))
    expect(links.map(link => link.searchParams.get('app'))).toEqual(['claude', 'codex', 'gemini', 'grokbuild'])
    for (const link of links) {
      expect(link.protocol).toBe('ccswitch:')
      expect(link.searchParams.has('apiKey')).toBe(false)
    }
    const ws = new URL(ccSwitchLink(origin, 'Gateway', supported[1], true)!)
    const config = JSON.parse(atob(ws.searchParams.get('config')!)).config
    expect(config).toContain('supports_websockets = true')
    expect(config).toContain('experimental_bearer_token = ""')
  })
})
