import { buildCcSwitchImportDeeplink, CC_SWITCH_USAGE_SCRIPT, GROK_CC_SWITCH_MODEL, OPENAI_CC_SWITCH_CODEX_MODEL } from '@/utils/ccswitchImport'

export type Device = 'desktop' | 'mobile'
export const protocols = ['chat', 'anthropic', 'gemini'] as const
export type Protocol = typeof protocols[number]
export const agentFilters = ['all', 'ccswitch', 'terminal', 'ide', 'desktop'] as const
export type AgentFilter = typeof agentFilters[number]

// Only import combinations handled by the shared gateway configuration builder.
const imports = {
  'claude-code': { platform: 'anthropic', clientType: 'claude' },
  codex: { platform: 'openai', clientType: 'codex-http' },
  'gemini-cli': { platform: 'gemini', clientType: 'gemini' },
  'grok-build': { platform: 'grok', clientType: 'claude' }
} as const

export interface Agent {
  id: string
  name: string
  vendor: string
  categories: AgentFilter[]
  protocol: string
  root?: boolean
  ccs?: typeof imports[keyof typeof imports]
}

export const agents: Agent[] = [
  { id: 'claude-code', name: 'Claude Code', vendor: 'Anthropic', categories: ['terminal', 'ide'], protocol: 'Anthropic Messages', root: true, ccs: imports['claude-code'] },
  { id: 'codex', name: 'Codex', vendor: 'OpenAI', categories: ['terminal', 'ide'], protocol: 'OpenAI Responses', ccs: imports.codex },
  { id: 'gemini-cli', name: 'Gemini CLI', vendor: 'Google', categories: ['terminal'], protocol: 'Gemini', root: true, ccs: imports['gemini-cli'] },
  { id: 'grok-build', name: 'Grok Build', vendor: 'xAI', categories: ['terminal'], protocol: 'OpenAI Responses', ccs: imports['grok-build'] },
  { id: 'opencode', name: 'OpenCode', vendor: 'OpenCode', categories: ['terminal', 'desktop'], protocol: 'OpenAI' },
  { id: 'claude-desktop', name: 'Claude Desktop', vendor: 'Anthropic', categories: ['desktop'], protocol: 'Anthropic Messages', root: true },
  { id: 'openclaw', name: 'OpenClaw', vendor: 'OpenClaw', categories: ['terminal', 'desktop'], protocol: 'OpenAI' },
  { id: 'ccswitch-ecosystem', name: 'Hermes / Pi / Kimi', vendor: 'CLI', categories: ['terminal'], protocol: 'OpenAI' },
  { id: 'cursor', name: 'Cursor', vendor: 'Cursor', categories: ['ide'], protocol: 'OpenAI' },
  { id: 'vscode', name: 'VS Code', vendor: 'Cline / Roo Code', categories: ['ide'], protocol: 'OpenAI' }
]

export const mobileApps = [
  { id: 'chatbox', name: 'Chatbox', os: 'iOS · Android', url: 'https://chatboxai.app/' },
  { id: 'kelivo', name: 'Kelivo', os: 'iOS · Android · HarmonyOS', url: 'https://kelivo.psycheas.top/guide' },
  { id: 'rikkahub', name: 'RikkaHub', os: 'Android', url: 'https://rikka-ai.com/download' },
  { id: 'cherry-studio-mobile', name: 'Cherry Studio Mobile', os: 'iOS · Android', url: 'https://www.cherry-ai.com/download' }
]

export function agentsFor(filter: AgentFilter) {
  return agents.filter(agent => filter === 'all' || (filter === 'ccswitch' ? agent.ccs : agent.categories.includes(filter)))
}

export function resolveGuide(device: unknown, id: unknown, narrow: boolean) {
  const selected = typeof id === 'string' ? id.trim().toLowerCase() : ''
  const agent = agents.find(item => item.id === selected)
  const app = mobileApps.find(item => item.id === selected)
  // A legacy /agent-setup/:agent link has no device, so a known client takes precedence over viewport width.
  const mobile = !!app || (!agent && (device === 'mobile' || (device !== 'desktop' && narrow)))
  return { mobile, app, agent }
}

export function guideLink(device: Device, agent?: string) {
  return { path: '/docs', query: { page: 'agent-setup', device, ...(agent && { agent }) } }
}

export function gatewayOrigin(input: string): string {
  try {
    const url = new URL(input)
    if (['http:', 'https:'].includes(url.protocol) && !url.username && !url.password) return url.origin
  } catch { /* Unconfigured sites use their own origin. */ }
  return window.location.origin
}

export function mobileEndpoint(origin: string, appId: string, protocol: Protocol): string {
  if (protocol !== 'gemini') return `${origin}/v1`
  return appId === 'chatbox' ? origin : `${origin}/v1beta`
}

// These helpers intentionally have no key argument. Import provider metadata only.
export function magpieLink(origin: string, name: string) {
  const website = window.location.origin
  const id = name.toLowerCase().replace(/[^a-z0-9]+/g, '-').replace(/^-|-$/g, '') || new URL(origin).hostname
  const params = new URLSearchParams({
    name, id, chat: `${origin}/v1`, responses: `${origin}/v1`, anthropic: origin,
    gemini: `${origin}/v1beta`, website, keys: `${website}/keys`
  })
  return `magpie://import?${params}`
}

export function ccSwitchLink(origin: string, name: string, agent: Agent, websocket = false) {
  if (!agent.ccs) return undefined
  const link = new URL(buildCcSwitchImportDeeplink({
    platform: agent.ccs.platform,
    clientType: agent.id === 'codex' && websocket ? 'codex-websocket' : agent.ccs.clientType,
    baseUrl: origin, providerName: name, apiKey: '', usageScript: CC_SWITCH_USAGE_SCRIPT
  }))
  link.searchParams.delete('apiKey')
  return link.href
}

export function manualConfig(agent: Agent, origin: string) {
  switch (agent.id) {
    case 'claude-code': return `export ANTHROPIC_BASE_URL="${origin}"\nexport ANTHROPIC_AUTH_TOKEN="$API_KEY"\nclaude`
    case 'codex': return `# ~/.codex/config.toml\nmodel_provider = "gateway"\nmodel = "${OPENAI_CC_SWITCH_CODEX_MODEL}"\n\n[model_providers.gateway]\nname = "Gateway"\nbase_url = "${origin}/v1"\nwire_api = "responses"\nenv_key = "API_KEY"`
    case 'gemini-cli': return `export GOOGLE_GEMINI_BASE_URL="${origin}"\nexport GEMINI_API_KEY="$API_KEY"\ngemini`
    case 'grok-build': return `[endpoints]\nmodels_base_url = "${origin}/v1"\n\n[auth]\npreferred_method = "api_key"\n\n[models]\ndefault = "${GROK_CC_SWITCH_MODEL}"`
    default: return ''
  }
}
