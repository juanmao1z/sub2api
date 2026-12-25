import { apiClient as api } from '@/api/client'
import { formatDateTimeToMinute as date } from '@/utils/format'
import {
  account, action, alerts, deletion, edit, enabled, list, name, number, platform, secret,
  section, segment, state, summary, text, threshold, toggle, unit,
  type Field, type Items, type Page, type Text
} from './forms'

const root = '/admin/account-ops'
type Group = { id: string; name: string; account_ids: number[] }
type Hook = { id: string; name: string; provider: string; enabled: boolean; url_configured: boolean; secret_configured: boolean; message_template?: string }
type Rule = { account_id: number; enabled: boolean; threshold?: number; unit?: string; window?: string; notify_alert: boolean; notify_recovery: boolean }
type Config = {
  enabled: boolean; recipient: string; email_name: string; use_admin_email: boolean
  balance_low: boolean; weekly_quota: boolean; cooldown_minutes: number
  webhooks: Hook[]; groups: Group[]; balance_thresholds: Rule[]; quota_thresholds: Rule[]
}
type Account = { account_id: number; account_name: string; platform: string; group_name: string; status: string; balance?: number; unit: string; balance_status: string; schedulable: boolean }
type Alert = { account_id: number; account_name: string; kind: string; phase: string; state: string; first_seen: string }
const groupName: Text = ['分组', 'Group']
const provider: Text = ['服务商', 'Provider']
const ids: Text = ['账号 ID 列表', 'Account IDs']
const notify: Text = ['告警通知', 'Notify on alert']
const recover: Text = ['恢复通知', 'Notify on recovery']
const windowLabel: Text = ['统计窗口', 'Window']

export async function accountPage(path: string, signal: AbortSignal): Promise<Page> {
  if (path === 'account-ops/records') {
    const { data } = await api.get<Items<Alert>>(`${root}/alerts`, { signal })
    return {
      note: ['显示已保存的告警及恢复记录。', 'Review recorded alerts and recoveries.'],
      sections: [section(alerts, [account, name, ['类型', 'Type'], ['阶段', 'Phase'], state, ['首次出现', 'First seen']],
        data.items.map(a => ({ cells: [a.account_id, a.account_name, a.kind, a.phase, a.state, date(a.first_seen)] })))]
    }
  }
  const { data: { config: cfg, smtp_configured } } = await api.get<{ config: Config; smtp_configured: boolean }>(`${root}/config`, { signal })
  if (path === 'account-ops/channels') {
    const recipient: Text = ['收件人', 'Recipient']
    const cooldown: Text = ['冷却时间（分钟）', 'Cooldown (min)']
    const hookAction = (hook?: Hook) => action(hook ? edit : ['添加 Webhook', 'Add webhook'], [
      text('name', name, hook?.name), text('provider', provider, hook?.provider), toggle('enabled', enabled, hook?.enabled ?? true),
      secret('url', ['Webhook URL', 'Webhook URL'], !hook?.url_configured), secret('secret', ['签名密钥', 'Signing secret'])
    ], v => api.put(`${root}/webhooks/${segment(hook?.id ?? crypto.randomUUID())}`, { ...v, message_template: hook?.message_template }),
    ['网址和密钥留空则保留原值。', 'Leave the URL and secret blank to keep their current values.'])
    return {
      note: ['可保存邮件和 Webhook 配置。当前服务不提供试发功能。', 'Save email and webhook settings. Test delivery is unavailable.'],
      sections: [
        summary(['通知偏好', 'Notification preferences'], [[enabled, cfg.enabled], [['已配置 SMTP', 'SMTP configured'], smtp_configured], [recipient, cfg.recipient], [cooldown, cfg.cooldown_minutes]],
          action(edit, [toggle('enabled', enabled, cfg.enabled), { ...text('recipient', recipient, cfg.recipient, false), type: 'email' },
            text('email_name', ['邮件名称', 'Email name'], cfg.email_name, false), toggle('use_admin_email', ['使用管理员邮箱', 'Use admin email'], cfg.use_admin_email),
            toggle('balance_low', ['余额不足', 'Low balance'], cfg.balance_low), toggle('weekly_quota', ['周额度', 'Weekly quota'], cfg.weekly_quota),
            number('cooldown_minutes', cooldown, cfg.cooldown_minutes)], v => api.put(`${root}/notification-settings`, v))),
        section(['Webhook', 'Webhooks'], [name, provider, enabled, ['已配置网址', 'URL set'], ['已配置签名', 'Secret set']],
          cfg.webhooks.map(h => ({ cells: [h.name, h.provider, h.enabled, h.url_configured, h.secret_configured],
            actions: [hookAction(h), deletion(() => api.delete(`${root}/webhooks/${segment(h.id)}`), h.name)] })), hookAction())
      ]
    }
  }
  if (path === 'account-ops/rules') {
    const rules = (quota: boolean, items: Rule[]) => {
      const ruleAction = (rule?: Rule) => {
        const fields: Field[] = [list('account_ids', ids, rule ? [rule.account_id] : [], true, true), toggle('enabled', enabled, rule?.enabled ?? true),
          { ...number('threshold', threshold, rule?.threshold, 0, quota ? 100 : undefined), type: 'decimal' },
          quota ? text('window', windowLabel, rule?.window || 'any') : text('unit', unit, rule?.unit || 'USD'),
          toggle('notify_alert', notify, rule?.notify_alert ?? true), toggle('notify_recovery', recover, rule?.notify_recovery ?? true)]
        return action(rule ? edit : ['批量设置', 'Set thresholds'], fields,
          ({ account_ids, ...values }) => api.put(`${root}/rules/batch`, { account_ids, rule: { ...values, kind: quota ? 'quota' : 'balance' } }),
          ['将更新列表中所有账号的同类规则。', 'This replaces the matching rule for each listed account.'])
      }
      return section(quota ? ['额度阈值（%）', 'Quota thresholds (%)'] : ['余额阈值', 'Balance thresholds'],
        [account, enabled, threshold, quota ? windowLabel : unit, notify, recover],
        items.map(r => ({ cells: [r.account_id, r.enabled, r.threshold, quota ? r.window : r.unit, r.notify_alert, r.notify_recovery], actions: [ruleAction(r)] })), ruleAction())
    }
    return { note: ['按账号设置余额与额度阈值。通知渠道可单独配置。', 'Set balance and quota thresholds by account. Manage delivery channels separately.'],
      sections: [rules(false, cfg.balance_thresholds), rules(true, cfg.quota_thresholds)] }
  }
  const { data } = await api.get<Items<Account>>(`${root}/threshold-accounts`, { signal })
  const groups = cfg.groups
  const saveGroups = (groups: Group[]) => api.put(`${root}/groups`, { groups })
  const groupAction = (g?: Group) => action(g ? edit : ['添加分组', 'Add group'], [text('name', name, g?.name), list('account_ids', ids, g?.account_ids, true, true)], v => {
    const group = { ...g, id: g?.id ?? crypto.randomUUID(), name: String(v.name), account_ids: v.account_ids as number[] }
    return saveGroups(g ? groups.map(item => item === g ? group : item) : [...groups, group])
  })
  return {
    note: ['显示前 500 个账号的已记录余额与调度状态。', 'Recorded balances and scheduling status for the first 500 accounts.'],
    sections: [
      summary(['监控配置', 'Monitoring settings'], [[['通知启用', 'Notifications enabled'], cfg.enabled], [['账号数', 'Accounts'], data.items.length], [['余额规则', 'Balance rules'], cfg.balance_thresholds.length], [['额度规则', 'Quota rules'], cfg.quota_thresholds.length]]),
      section(['账号概览', 'Accounts'], [account, name, platform, groupName, state, ['可调度', 'Schedulable'], ['余额', 'Balance'], unit, ['余额状态', 'Balance status']],
        data.items.map(a => ({ cells: [a.account_id, a.account_name, a.platform, a.group_name, a.status, a.schedulable, a.balance, a.unit, a.balance_status] }))),
      section(['运维分组', 'Operations groups'], [name, ids], groups.map(g => ({ cells: [g.name, g.account_ids.join(', ')],
        actions: [groupAction(g), deletion(() => saveGroups(groups.filter(item => item !== g)), g.name)] })), groupAction())
    ]
  }
}
