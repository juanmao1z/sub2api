import { apiClient as api } from '@/api/client'
import { formatDateTimeToMinute as date } from '@/utils/format'
import {
  action, account, alerts, created, deletion, edit, enabled, list, name, number,
  secret, section, segment, select, state, summary, text, threshold, toggle, unit,
  type Items, type Page, type Text, type Values
} from './forms'

type Channel = { id: number; name: string; site_kind: string; status: string; tags: string[]; created_at: string }
type Rule = { account_id: number; threshold: number; unit: string; enabled: boolean }
type Alert = { account_id: number; created_at: string; status: string; kind: string }
export async function upstreamPage(signal: AbortSignal): Promise<Page> {
  const root = '/admin/upstream-monitor'
  const [{ data: overview }, { data: channels }, { data: rules }, { data: events }] = await Promise.all([
    api.get<{ total_channels: number; active_channels: number }>(`${root}/overview`, { signal }),
    api.get<Items<Channel>>(`${root}/channels`, { signal }), api.get<Items<Rule>>(`${root}/alert-rules`, { signal }),
    api.get<Items<Alert>>(`${root}/alerts`, { signal })
  ])
  const site: Text = ['站点类型', 'Site type']
  const tags: Text = ['标签', 'Tags']
  const configure = (c?: Channel) => action(c ? edit : ['添加渠道', 'Add channel'], [
    text('name', name, c?.name), select('site_kind', site, ['sub2api', 'newapi'], c?.site_kind),
    secret('site_url', ['站点 URL', 'Site URL'], !c), select('status', state, ['active', 'disabled'], c?.status), list('tags', tags, c?.tags)
  ], v => c ? api.put(`${root}/channels/${segment(c.id)}`, v) : api.post(`${root}/channels`, v),
  ['请填写不含凭据和查询参数的 HTTP(S) 地址，编辑时留空可保留原值。', 'Enter an HTTP(S) URL without credentials or query parameters. Leave blank when editing to keep the current URL.'])
  return {
    note: ['可维护渠道和告警规则。当前服务不提供实时采样、远程登录或账务操作。', 'Manage channels and alert rules. Live sampling, remote login and billing are unavailable.'],
    sections: [
      summary(['渠道概览', 'Channel overview'], [[['渠道总数', 'Total channels'], overview.total_channels], [['已启用', 'Enabled'], overview.active_channels], [['规则数', 'Rules'], rules.items.length]]),
      section(['渠道', 'Channels'], [name, site, state, tags, created], channels.items.map(c => ({
        cells: [c.name, c.site_kind, c.status, c.tags?.join(', '), date(c.created_at)],
        actions: [configure(c), deletion(() => api.delete(`${root}/channels/${segment(c.id)}`), c.name)]
      })), configure()),
      section(['告警规则', 'Alert rules'], [account, enabled, threshold, unit], rules.items.map(r => ({
        cells: [r.account_id, r.enabled, r.threshold, r.unit],
        actions: r.account_id ? [deletion(() => api.delete(`${root}/alert-rules/${segment(r.account_id)}`), `#${r.account_id}`)] : []
      })), action(['添加规则', 'Add rule'], [number('account_id', account), toggle('enabled', enabled),
        { ...number('threshold', threshold, undefined, 0), type: 'decimal' }, text('unit', unit, 'USD'),
        number('rate_min_pct', ['倍率变动（%）', 'Rate change (%)'], 10, 0), number('usage_min_pct', ['用量变动（%）', 'Usage change (%)'], 20, 0), number('expire_days', ['到期提醒（天）', 'Expiry notice (days)'], 7)
      ], async v => {
        if (rules.items.some(r => r.account_id === v.account_id)) throw new Error('Duplicate')
        return api.put(`${root}/alert-rules`, v)
      })),
      section(alerts, [account, ['类型', 'Type'], state, created], events.items.map(e => ({ cells: [e.account_id, e.kind, e.status, date(e.created_at)] })))
    ]
  }
}

type Pod = { id: string; endpoint: string; enabled: boolean }
type Region = { country: string; pod_ids: string[] }
type Routing = { enabled: boolean; pods: Pod[]; regions: Region[] }
export async function serverlessPage(signal: AbortSignal): Promise<Page> {
  const root = '/admin/serverless'
  const { data: { config: cfg } } = await api.get<{ config: Routing }>(root, { signal })
  const save = (v: Partial<Routing>) => api.put(root, { ...cfg, ...v })
  const podId: Text = ['容器 ID', 'Pod ID']
  const country: Text = ['国家或地区', 'Country or region']
  const targets: Text = ['目标容器 ID', 'Target pod IDs']
  const pod = (p?: Pod) => action(p ? edit : ['添加容器', 'Add pod'], [
    ...(p ? [] : [text('id', podId)]), secret('endpoint', ['服务地址', 'Endpoint'], !p), toggle('enabled', enabled, p?.enabled)
  ], async v => {
    if (!p && cfg.pods.some(item => item.id === v.id)) throw new Error('Duplicate')
    const updated = { id: p?.id ?? String(v.id), endpoint: String(v.endpoint || p?.endpoint), enabled: !!v.enabled }
    return save({ pods: p ? cfg.pods.map(item => item === p ? updated : item) : [...cfg.pods, updated] })
  }, ['仅填写不含凭据和查询参数的 HTTP(S) 地址，留空保留原值。', 'Use an HTTP(S) endpoint without credentials or query parameters. Leave blank to keep the existing endpoint.'])
  const region = (r?: Region) => action(r ? edit : ['添加区域', 'Add region'], [text('country', country, r?.country), list('pod_ids', targets, r?.pod_ids, false, true)], async v => {
    const updated = { country: String(v.country).toUpperCase(), pod_ids: v.pod_ids as string[] }
    if (cfg.regions.some(item => item !== r && item.country.toUpperCase() === updated.country) || updated.pod_ids.some(id => !cfg.pods.some(p => p.id === id))) throw new Error('Invalid mapping')
    return save({ regions: r ? cfg.regions.map(item => item === r ? updated : item) : [...cfg.regions, updated] })
  })
  return {
    note: ['先添加容器，再按地区配置路由。当前服务仅保存配置，不报告运行状态。', 'Add pods before mapping regions. The service stores routing settings only, without live runtime status.'],
    sections: [
      summary(['区域路由', 'Regional routing'], [[enabled, cfg.enabled], [['容器数', 'Pods'], cfg.pods.length], [['区域数', 'Regions'], cfg.regions.length]],
        action(edit, [toggle('enabled', enabled, cfg.enabled)], v => save({ enabled: !!v.enabled }))),
      section(['容器', 'Pods'], [podId, enabled, ['已配置地址', 'Endpoint set']], cfg.pods.map(p => ({
        cells: [p.id, p.enabled, !!p.endpoint], actions: [pod(p), ...(cfg.regions.some(r => r.pod_ids.includes(p.id)) ? [] : [deletion(() => save({ pods: cfg.pods.filter(item => p !== item) }), p.id)])]
      })), pod()),
      section(['区域映射', 'Region mappings'], [country, targets], cfg.regions.map(r => ({
        cells: [r.country, r.pod_ids.join(', ')], actions: [region(r), deletion(() => save({ regions: cfg.regions.filter(item => r !== item) }), r.country)]
      })), ...(cfg.pods.length ? [region()] : []))
    ]
  }
}

type Kernel = {
  host_id: string; subscription_items: unknown[]; dynamic_proxies: string[]; country_filter: string; country_codes: string[]
  subscription_download_mode: string; node_states: { name?: string; country_code?: string }[]
  listen?: string; advertise?: string; allowed_cidrs?: string[]
}
export async function mihomoPage(path: string, signal: AbortSignal): Promise<Page> {
  const root = '/admin/system/mihomo'
  const { data: cfg } = await api.get<Kernel>(root, { signal })
  const nodeCount: Text = ['节点数', 'Nodes']
  const dynamic: Text = ['动态代理数', 'Dynamic proxies']
  const mode: Text = ['订阅下载模式', 'Subscription download mode']
  const host: Text = ['主机', 'Host']
  const count = cfg.dynamic_proxies?.length ?? 0
  if (path === 'mihomo/dynamic') {
    const proxies = (replace: boolean) => action(replace ? ['替换列表', 'Replace list'] : ['追加代理', 'Append proxies'],
      [secret('proxies', ['代理地址（用英文逗号分隔）', 'Proxy addresses (comma separated)'], true)], async (v: Values) => {
        const values = String(v.proxies).split(/[,，]/).map(s => s.trim()).filter(Boolean)
        if (!values.length) throw new Error('Invalid address')
        return api.post(root, { action: replace ? 'dynamic_replace' : 'dynamic_append', dynamic_proxies: values })
      }, replace ? ['将覆盖全部动态代理。', 'This replaces every dynamic proxy.'] : undefined)
    const clear = action(['清空列表', 'Clear list'], [], () => api.post(root, { action: 'dynamic_replace', dynamic_proxies: [] }),
      ['确认清空全部动态代理？此操作无法撤销。', 'Clear every dynamic proxy? This cannot be undone.'])
    return { note: ['仅显示已保存的代理数量。修改列表不会测试连通性。', 'Only the saved count is visible. Updating the list does not test connectivity.'],
      sections: [summary(['动态代理', 'Dynamic proxies'], [[host, cfg.host_id], [dynamic, count]], proxies(false), proxies(true), ...(count ? [clear] : []))] }
  }
  if (path === 'mihomo/nodes') {
    const filter: Text = ['地区过滤', 'Country filter']
    return { note: ['可维护地区过滤条件。当前服务不提供节点测速或静态代理导入。', 'Manage country filters. Node tests and static proxy imports are unavailable.'],
      sections: [summary(['节点筛选', 'Node filters'], [[filter, cfg.country_filter], [['地区代码', 'Country codes'], cfg.country_codes?.join(', ')]],
        action(edit, [text('country_filter', filter, cfg.country_filter, false)], v => api.post(root, { action: 'country_filter', ...v }))),
      section(['已保存节点', 'Saved nodes'], [name, ['地区代码', 'Country code']], (cfg.node_states ?? []).map(n => ({ cells: [n?.name, n?.country_code] })))] }
  }
  if (path === 'mihomo/kernel') {
    const listen: Text = ['监听地址', 'Listen address']
    const advertise: Text = ['通告地址', 'Advertised address']
    const allowed: Text = ['允许的 CIDR', 'Allowed CIDRs']
    return { note: ['仅保存私网监听设置。内核安装和启动由部署环境管理。', 'Only private listener settings are saved. Installation and startup are managed by the deployment.'],
      sections: [summary(['私网监听', 'Private listener'], [[host, cfg.host_id], [listen, cfg.listen], [advertise, cfg.advertise], [allowed, cfg.allowed_cidrs?.join(', ')]],
        action(edit, [text('listen', listen, cfg.listen, false), text('advertise', advertise, cfg.advertise, false), list('allowed_cidrs', allowed, cfg.allowed_cidrs)],
          v => api.put(`${root}/exposure`, v), ['请仅允许受信任的私网地址。', 'Allow trusted private networks only.']))] }
  }
  return { note: ['查看已保存的订阅与代理配置。这里不显示实时内核状态。', 'Review saved subscription and proxy settings. Live kernel status is unavailable.'],
    sections: [summary(['Mihomo 配置', 'Mihomo settings'], [[host, cfg.host_id], [['订阅数', 'Subscriptions'], cfg.subscription_items?.length ?? 0], [dynamic, count], [nodeCount, cfg.node_states?.length ?? 0], [mode, cfg.subscription_download_mode]],
      action(edit, [select('mode', mode, ['auto', 'proxy', 'direct'], cfg.subscription_download_mode)], v => api.put(`${root}/download-mode`, v)))] }
}
