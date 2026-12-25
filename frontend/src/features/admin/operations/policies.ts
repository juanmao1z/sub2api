import { apiClient as api } from '@/api/client'
import { formatDateTimeToMinute as date } from '@/utils/format'
import {
  action, account, created, deletion, edit, enabled, list, name, number, revision,
  section, segment, select, state, summary, text, threshold, toggle,
  type Field, type Items, type Page, type Text
} from './forms'

type Guard = {
  account_id: number; account_name: string; revision: number; blocked: boolean; failures: number
  config: { enabled: boolean; interval_seconds: number; cooldown_seconds: number; max_failures: number; auto_relogin: boolean; allowed_origin: string; relogin_endpoint: string; login_email: string }
}
type Grant = { account_id: number; account_name: string; revision: string; config: { enabled: boolean; models: string[] } }
const add: Text = ['新增配置', 'Add configuration']
const interval: Text = ['检测间隔（秒）', 'Interval (s)']
const models: Text = ['模型', 'Models']

export async function guardPage(signal: AbortSignal): Promise<Page> {
  const root = '/admin/credential-guard'
  const { data: { items } } = await api.get<Items<Guard>>(root, { signal })
  const configure = (row?: Guard) => {
    const cfg = row?.config
    const fields: Field[] = row ? [] : [number('account_id', account)]
    fields.push(toggle('enabled', enabled, cfg?.enabled), number('interval_seconds', interval, cfg?.interval_seconds ?? 1800),
      number('cooldown_seconds', ['冷却时间（秒）', 'Cooldown (s)'], cfg?.cooldown_seconds ?? 1800),
      number('max_failures', ['失败上限', 'Failure limit'], cfg?.max_failures ?? 3))
    if (row) fields.push(toggle('reset_failures', ['重置失败计数及阻止标记', 'Reset failures and blocked flag']))
    return action(row ? edit : add, fields, async ({ account_id, ...v }) => {
      if (!row && items.some(item => item.account_id === account_id)) throw new Error('Duplicate')
      const id = row?.account_id ?? Number(account_id)
      return api.put(`${root}/${id}`, { auto_relogin: cfg?.auto_relogin, allowed_origin: cfg?.allowed_origin,
        relogin_endpoint: cfg?.relogin_endpoint, login_email: cfg?.login_email, ...v })
    })
  }
  return {
    note: ['仅保存守护策略与失败计数。当前服务不执行凭证探测或重新登录。', 'Only policies and failure counters are stored. Credential probes and sign-in are unavailable.'],
    sections: [section(['守护策略', 'Guard policies'], [account, name, enabled, interval, ['失败次数', 'Failures'], ['阻止标记', 'Blocked flag'], revision],
      items.map(r => ({ cells: [r.account_id, r.account_name, r.config.enabled, r.config.interval_seconds, r.failures, r.blocked, r.revision], actions: [configure(r)] })), configure())]
  }
}

export async function grantsPage(signal: AbortSignal): Promise<Page> {
  const root = '/admin/excel-grants'
  const { data: { items } } = await api.get<Items<Grant>>(root, { signal })
  const configure = (row?: Grant) => {
    const fields: Field[] = row ? [] : [number('account_id', account)]
    fields.push(toggle('enabled', enabled, row?.config.enabled), list('models', models, row?.config.models))
    return action(row ? edit : add, fields, async ({ account_id, ...v }) => {
      if (!row && items.some(item => item.account_id === account_id)) throw new Error('Duplicate')
      const id = row?.account_id ?? Number(account_id)
      return api.put(`${root}/${id}`, { ...v, revision: row?.revision })
    })
  }
  return {
    note: ['管理 Excel 模型路由。保存配置不会发起 OAuth 授权。', 'Manage Excel model routing. Saving does not initiate OAuth authorization.'],
    sections: [section(['模型路由', 'Model routing'], [account, name, enabled, models, revision],
      items.map(r => ({ cells: [r.account_id, r.account_name, r.config.enabled, r.config.models?.join(', '), r.revision], actions: [configure(r)] })), configure())]
  }
}

type Penalties = {
  version: number; enabled: boolean; observe_only: boolean; policy: string; threshold: number
  window_hours: number; duration_hours: number; target_group_id?: number; all_groups: boolean; group_ids: number[]; exempt_user_ids: number[]
}
type PenaltyEvent = { created_at: string; user_id: number; count: number; request_id: string }
export async function penaltyPage(signal: AbortSignal): Promise<Page> {
  const root = '/admin/security-penalties'
  const [{ data: cfg }, { data: events }] = await Promise.all([
    api.get<Penalties>(`${root}/config`, { signal }), api.get<Items<PenaltyEvent>>(`${root}/events`, { signal })
  ])
  const observe: Text = ['仅观察', 'Observe only']
  const policy: Text = ['策略', 'Policy']
  const duration: Text = ['持续时间（小时）', 'Duration (h)']
  const windowHours: Text = ['统计窗口（小时）', 'Window (h)']
  return {
    note: ['保存处罚策略并查看已有事件。当前服务不支持手动解除处罚。', 'Save penalty policies and review recorded events. Manual release is unavailable.'],
    sections: [
      summary(['处罚策略', 'Penalty settings'], [[enabled, cfg.enabled], [observe, cfg.observe_only], [policy, cfg.policy], [threshold, cfg.threshold], [windowHours, cfg.window_hours], [duration, cfg.duration_hours], [revision, cfg.version]],
        action(edit, [toggle('enabled', enabled, cfg.enabled), toggle('observe_only', observe, cfg.observe_only),
          select('policy', policy, ['session_block', 'user_block', 'session_route_then_block'], cfg.policy),
          number('threshold', threshold, cfg.threshold), number('window_hours', windowHours, cfg.window_hours), number('duration_hours', duration, cfg.duration_hours),
          text('target_group_id', ['路由目标组 ID', 'Routing group ID'], String(cfg.target_group_id ?? ''), false),
          toggle('all_groups', ['全部分组', 'All groups'], cfg.all_groups), list('group_ids', ['分组 ID', 'Group IDs'], cfg.group_ids, true),
          list('exempt_user_ids', ['豁免用户 ID', 'Exempt user IDs'], cfg.exempt_user_ids, true)
        ], async v => {
          const target = v.target_group_id ? Number(v.target_group_id) : null
          if ((target !== null && (!Number.isSafeInteger(target) || target <= 0)) || (!target && v.policy === 'session_route_then_block') || (!v.all_groups && !(v.group_ids as number[]).length)) throw new Error('Invalid group')
          return api.put(`${root}/config`, { ...cfg, ...v, target_group_id: target })
        }, ['路由策略需指定目标组；关闭全部分组后请列出适用分组。', 'Routing requires a target group. Specify group IDs when not targeting all groups.'])),
      section(['处罚记录', 'Events'], [created, ['用户 ID', 'User ID'], ['累计次数', 'Strikes'], ['请求 ID', 'Request ID']],
        events.items.map(e => ({ cells: [date(e.created_at), e.user_id, e.count, e.request_id] })))
    ]
  }
}

type Capture = { id: string; target_id: number; target_type: string; status: string; duration_minutes: number; created_at: string; expires_at: string }
type CaptureConfig = { enabled: boolean; instance_id: string; small_request_enabled: boolean; quota_mib: number; retention_days: number; record_limit_mib: number; diagnostic_retention_hours: number; diagnostic_record_limit: number }
const captures = '/admin/request-captures'
export async function capturePage(path: string, signal: AbortSignal): Promise<Page> {
  if (path === 'request-captures') {
    const { data } = await api.get<Items<Capture>>(captures, { signal })
    const type: Text = ['目标类型', 'Target type']
    const target: Text = ['目标 ID', 'Target ID']
    const minutes: Text = ['时长（分钟）', 'Duration (min)']
    return {
      note: ['仅管理任务记录和状态。当前服务不采集、展示或导出请求内容。', 'Manage task records and status only. Request content collection, viewing and export are unavailable.'],
      sections: [section(['任务记录', 'Task records'], [type, target, state, minutes, created, ['到期时间', 'Expires']],
        data.items.map(t => ({ cells: [t.target_type, t.target_id, t.status, t.duration_minutes, date(t.created_at), date(t.expires_at)],
          actions: [
            ...(t.status === 'active' ? [action(['标记停止', 'Mark stopped'], [], () => api.post(`${captures}/${segment(t.id)}/stop`), ['将此任务记录标记为已停止？', 'Mark this task record as stopped?'])] : []),
            deletion(() => api.delete(`${captures}/${segment(t.id)}`), `${t.target_type} #${t.target_id}`)
          ] })),
        action(['新增任务记录', 'Add task record'], [select('target_type', type, ['user', 'account', 'group']), number('target_id', target), number('duration_minutes', minutes, 10)],
          v => api.post(captures, { ...v, save_media: false })))]
    }
  }
  const { data: cfg } = await api.get<CaptureConfig>(`${captures}/config`, { signal })
  const instance: Text = ['实例', 'Instance']
  if (path === 'request-captures/small') {
    return {
      note: ['仅保存小请求保留偏好。当前服务不提供请求列表和存储统计。', 'Only retention preferences are stored. Records and storage statistics are unavailable.'],
      sections: [summary(['小请求保留', 'Small request retention'], [[instance, cfg.instance_id], [enabled, cfg.small_request_enabled]],
        action(edit, [toggle('enabled', enabled, cfg.small_request_enabled)], v => api.put(`${captures}/small/config`, v)))]
    }
  }
  const quota: Text = ['容量（MiB）', 'Quota (MiB)']
  const retention: Text = ['保留天数', 'Retention (days)']
  const limit: Text = ['单条上限（MiB）', 'Record limit (MiB)']
  return {
    note: ['设置存储配额和保留期限。保存配置不会开始采集。', 'Configure storage and retention. Saving does not start collection.'],
    sections: [summary(['存储设置', 'Storage settings'], [[instance, cfg.instance_id], [enabled, cfg.enabled], [quota, cfg.quota_mib], [retention, cfg.retention_days], [limit, cfg.record_limit_mib]],
      action(edit, [toggle('enabled', enabled, cfg.enabled), number('quota_mib', quota, cfg.quota_mib), number('retention_days', retention, cfg.retention_days),
        number('record_limit_mib', limit, cfg.record_limit_mib), number('diagnostic_retention_hours', ['诊断保留时间（小时）', 'Diagnostic retention (h)'], cfg.diagnostic_retention_hours),
        number('diagnostic_record_limit', ['诊断记录上限', 'Diagnostic record limit'], cfg.diagnostic_record_limit)],
      v => api.put(`${captures}/config`, { ...cfg, ...v })))]
  }
}
