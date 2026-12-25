import { apiClient as api } from '@/api/client'
import {
  account, action, deletion, edit, enabled, list, number, platform, revision,
  section, segment, select, summary, text, toggle, type Page, type Text
} from './forms'

type Base = { enabled: boolean; group_ids: number[] }
type Policy = {
  ramp_suspended: boolean
  oauth: (Base & { platform: string; concurrency: number; priority: number; load_factor: number })[]
  ramp: Base & { successes_per_step: number; step: number; maximum: number; cooldown_seconds: number }
  ranking: Base & { mode: string; window_minutes: number; minimum_samples: number; quality_weight: number; latency_weight: number; cost_weight: number }
  oauth_fallback: Base & { minimum_quality: number; minimum_quota_percent: number; maximum_load_percent: number }
  admission: { enabled: boolean; platforms: string[]; model: string }
}
type Plan = { id: number; account_id: number; model: string; enabled: boolean; interval_minutes: number; action: string; revision: number }
const model: Text = ['模型', 'Model']
const minutes: Text = ['间隔（分钟）', 'Interval (min)']
const outcome: Text = ['策略', 'Policy']
const concurrency: Text = ['并发数', 'Concurrency']
const priority: Text = ['优先级', 'Priority']
const factor: Text = ['负载系数', 'Load factor']
const groups: Text = ['分组 ID', 'Group IDs']
const step: Text = ['步长', 'Step']
const maximum: Text = ['上限', 'Maximum']
const suspended: Text = ['暂停提升', 'Suspend ramp']
const mode: Text = ['排序模式', 'Ranking mode']
const samples: Text = ['最少样本', 'Minimum samples']
const windowMinutes: Text = ['时间窗口（分钟）', 'Window (min)']
const quality: Text = ['最低质量', 'Minimum quality']
const quota: Text = ['最低额度（%）', 'Minimum quota (%)']
const load: Text = ['最高负载（%）', 'Maximum load (%)']
const base = (cfg: Base) => [toggle('enabled', enabled, cfg.enabled), list('group_ids', groups, cfg.group_ids, true)]

export async function automationPage(signal: AbortSignal): Promise<Page> {
  const root = '/admin/ops-automation'
  const [{ data: cfg }, { data: plans }] = await Promise.all([
    api.get<Policy>(root, { signal }), api.get<Plan[]>(`${root}/reasoning`, { signal })
  ])
  const { ramp, ranking, admission, oauth_fallback: fallback } = cfg
  const save = (patch: object) => api.put(root, { ...cfg, ...patch })
  const plan = (p?: Plan) => action(p ? edit : ['添加计划', 'Add plan'], [number('account_id', account, p?.account_id),
    text('model', model, p?.model), toggle('enabled', enabled, p?.enabled), number('interval_minutes', minutes, p?.interval_minutes ?? 60),
    select('action', outcome, ['observe', 'pause'], p?.action)], v => api.put(`${root}/reasoning`, { judge_kind: 'local', pause_scope: 'model', ...p, ...v }))
  return {
    note: ['保存调度策略和推理检查计划。当前服务不执行检查或变更账号状态。', 'Save scheduling policies and reasoning plans. The service does not run checks or change account state.'],
    sections: [
      section(['OAuth 平台策略', 'OAuth platform policies'], [platform, enabled, concurrency, priority, factor, groups],
        (cfg.oauth ?? []).map(row => ({ cells: [row.platform, row.enabled, row.concurrency, row.priority, row.load_factor, row.group_ids?.join(', ')],
          actions: [action(edit, [...base(row), number('concurrency', concurrency, row.concurrency), number('priority', priority, row.priority, 0),
            number('load_factor', factor, row.load_factor)], v => save({ oauth: cfg.oauth.map(o => o === row ? { ...o, ...v } : o) }))] }))),
      summary(['并发提升', 'Concurrency ramp'], [[enabled, ramp.enabled], [suspended, cfg.ramp_suspended], [step, ramp.step], [maximum, ramp.maximum]],
        action(edit, [...base(ramp), toggle('ramp_suspended', suspended, cfg.ramp_suspended), number('successes_per_step', ['每步成功次数', 'Successes per step'], ramp.successes_per_step),
          number('step', step, ramp.step), number('maximum', maximum, ramp.maximum), number('cooldown_seconds', ['冷却时间（秒）', 'Cooldown (s)'], ramp.cooldown_seconds, 0)],
        ({ ramp_suspended, ...v }) => save({ ramp_suspended, ramp: { ...ramp, ...v } }))),
      summary(['账号排序', 'Account ranking'], [[enabled, ranking.enabled], [mode, ranking.mode], [windowMinutes, ranking.window_minutes], [samples, ranking.minimum_samples]],
        action(edit, [...base(ranking), select('mode', mode, ['experience', 'balanced', 'cost', 'custom'], ranking.mode),
          number('window_minutes', windowMinutes, ranking.window_minutes), number('minimum_samples', samples, ranking.minimum_samples),
          number('quality_weight', ['质量权重', 'Quality weight'], ranking.quality_weight, 0, 100), number('latency_weight', ['延迟权重', 'Latency weight'], ranking.latency_weight, 0, 100),
          number('cost_weight', ['成本权重', 'Cost weight'], ranking.cost_weight, 0, 100)], v => save({ ranking: { ...ranking, ...v } }))),
      summary(['OAuth 回退', 'OAuth fallback'], [[enabled, fallback.enabled], [quality, fallback.minimum_quality], [quota, fallback.minimum_quota_percent], [load, fallback.maximum_load_percent]],
        action(edit, [...base(fallback), number('minimum_quality', quality, fallback.minimum_quality, 0, 100), number('minimum_quota_percent', quota, fallback.minimum_quota_percent, 0, 100),
          number('maximum_load_percent', load, fallback.maximum_load_percent, 0, 100)], v => save({ oauth_fallback: { ...fallback, ...v } }))),
      summary(['准入策略', 'Admission'], [[enabled, admission.enabled], [platform, admission.platforms?.join(', ')], [model, admission.model]],
        action(edit, [toggle('enabled', enabled, admission.enabled), list('platforms', platform, admission.platforms), text('model', model, admission.model, false)], v => save({ admission: { ...admission, ...v } }))),
      section(['推理检查计划', 'Reasoning plans'], [account, model, enabled, minutes, outcome, revision], plans.map(p => ({
        cells: [p.account_id, p.model, p.enabled, p.interval_minutes, p.action, p.revision],
        actions: [plan(p), deletion(() => api.post(`${root}/reasoning/${segment(p.id)}/ownership`, { confirm: true, delete: true }), `#${p.id}`)]
      })), plan())
    ]
  }
}
