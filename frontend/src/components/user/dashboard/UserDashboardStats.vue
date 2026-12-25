<template>
  <section class="signal-summary-grid tabular-nums" :class="{ simple: isSimple, pending: loading }" :aria-busy="loading" :data-testid="loading ? 'dashboard-skeleton' : undefined" :aria-label="t('dashboard.title')">
    <article v-for="item in summary" :key="item.title" :style="{ '--tone': `var(--ui-${item.tone})` }">
      <h2><span><Icon :name="item.icon" size="sm" /></span>{{ item.title }}</h2>
      <MetricValue :value="item.value" :format="item.format" />
      <dl>
        <div v-for="[label, value] in item.rows" :key="label">
          <dt>{{ label }}</dt><dd>{{ value }}</dd>
        </div>
      </dl>
    </article>
  </section>
  <slot />
  <details v-if="!isSimple && platformCards.length > 0" class="card p-4 tabular-nums">
    <summary class="cursor-pointer text-sm font-semibold">
      {{ t('dashboard.platformBreakdown') }}
      <span class="float-right text-xs font-normal text-[var(--ui-text-muted)]">{{ t('dashboard.platformCount', { count: platformCount }) }}</span>
    </summary>
    <div class="mt-4 grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-4">
      <div
        v-for="item in platformCards"
        :key="item.platform"
        data-testid="platform-card"
        :data-platform="item.platform"
        :class="[
          'rounded-lg border p-3',
          item.isOther
            ? 'border-dashed border-gray-300 bg-gray-50 dark:border-dark-500 dark:bg-dark-700/30'
            : 'border-gray-200 dark:border-dark-600'
        ]"
      >
        <div class="flex items-center justify-between">
          <span class="text-sm font-semibold text-gray-900 dark:text-white">
            {{ item.isOther ? t('dashboard.platformOther') : platformLabel(item.platform) }}
          </span>
          <span class="font-mono text-sm text-purple-600 dark:text-purple-400" :title="t('dashboard.actual')">
            ${{ formatCost(item.total_actual_cost) }}
          </span>
        </div>
        <div class="mt-2 space-y-1 text-xs">
          <div class="flex items-center justify-between">
            <span class="text-gray-500 dark:text-gray-400">{{ t('dashboard.todayCost') }}</span>
            <span class="font-mono text-gray-900 dark:text-white">${{ formatCost(item.today_actual_cost) }}</span>
          </div>
          <div class="flex items-center justify-between">
            <span class="text-gray-500 dark:text-gray-400">{{ t('dashboard.requests') }}</span>
            <span class="font-mono text-gray-700 dark:text-gray-300">
              {{ item.total_requests > 0 ? formatNumber(item.total_requests) : '-' }}
            </span>
          </div>
          <div class="flex items-center justify-between">
            <span class="text-gray-500 dark:text-gray-400">{{ t('dashboard.tokens') }}</span>
            <span class="font-mono text-gray-700 dark:text-gray-300">
              {{ item.total_tokens > 0 ? formatTokens(item.total_tokens) : '-' }}
            </span>
          </div>
        </div>

        <!-- Quota 区：仅当 quota 配置存在、非 __other__ 且至少有一个窗口配了 limit 时显示 -->
        <div v-if="hasAnyLimit(item.quota) && !item.isOther" class="mt-3 space-y-1.5 border-t border-gray-200 pt-2 dark:border-dark-700">
          <p class="text-[10px] uppercase tracking-wide text-gray-400">
            {{ t('dashboard.platformQuota.title') }}
          </p>
          <template v-for="w in (['daily', 'weekly', 'monthly'] as const)" :key="w">
            <div v-if="quotaVal(item.quota, `${w}_limit_usd`) != null" class="space-y-0.5">
              <!-- limit=0：完全禁用 -->
              <template v-if="(quotaVal(item.quota, `${w}_limit_usd`) as number) === 0">
                <div class="flex items-center justify-between text-xs">
                  <span class="text-gray-600 dark:text-gray-300">{{ t(`dashboard.platformQuota.${w}`) }}</span>
                  <span class="font-mono text-red-500">{{ t('dashboard.platformQuota.disabled') }}</span>
                </div>
                <div class="h-1.5 w-full overflow-hidden rounded-full bg-gray-200 dark:bg-dark-700">
                  <div class="h-full w-full rounded-full bg-red-500" />
                </div>
              </template>
              <!-- limit>0：正常用量进度条 -->
              <template v-else>
                <div class="flex items-center justify-between text-xs">
                  <span class="text-gray-600 dark:text-gray-300">{{ t(`dashboard.platformQuota.${w}`) }}</span>
                  <span class="font-mono text-gray-700 dark:text-gray-200">
                    ${{ formatUsd((quotaVal(item.quota, `${w}_usage_usd`) as number) ?? 0) }} / ${{ formatUsd(quotaVal(item.quota, `${w}_limit_usd`) as number) }}
                  </span>
                </div>
                <div class="h-1.5 w-full overflow-hidden rounded-full bg-gray-200 dark:bg-dark-700">
                  <div
                    class="h-full rounded-full transition-all"
                    :class="quotaBarClass(calcPercent((quotaVal(item.quota, `${w}_usage_usd`) as number) ?? 0, quotaVal(item.quota, `${w}_limit_usd`) as number))"
                    :style="{ width: calcPercent((quotaVal(item.quota, `${w}_usage_usd`) as number) ?? 0, quotaVal(item.quota, `${w}_limit_usd`) as number) + '%' }"
                  />
                </div>
                <p v-if="quotaVal(item.quota, `${w}_window_resets_at`)" class="text-[10px] text-gray-400">
                  {{ t('dashboard.platformQuota.resetsAt', { time: formatResetTime(quotaVal(item.quota, `${w}_window_resets_at`) as string) }) }}
                </p>
              </template>
            </div>
          </template>
        </div>
      </div>
    </div>
  </details>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import MetricValue from './MetricValue.vue'
import { formatCostFixed as formatCost, formatTokensK as formatTokens, formatNumberLocaleString as formatNumber } from '@/utils/format'
import type { PlatformDashboardStats, UserDashboardStats as UserStatsType } from '@/api/usage'
import type { PlatformQuotaItem } from '@/types'

interface FusedPlatformCard {
  platform: string
  total_actual_cost: number
  today_actual_cost: number
  total_requests: number
  total_tokens: number
  isOther?: boolean
  quota?: PlatformQuotaItem
}

const props = defineProps<{
  stats: UserStatsType | null
  loading?: boolean
  balance: number
  isSimple: boolean
  platformQuotas?: PlatformQuotaItem[] | null
}>()
const { t } = useI18n()

const PLATFORM_LABELS: Record<string, string> = {
  anthropic: 'Claude',
  openai: 'OpenAI',
  gemini: 'Gemini',
  antigravity: 'Antigravity',
  grok: 'Grok',
  kimi: 'Kimi',
  zhipu: 'Zhipu GLM',
  deepseek: 'DeepSeek',
  minimax: 'MiniMax',
  typesafe: 'TypeSafe / Jev',
}

const platformLabel = (p: string) => PLATFORM_LABELS[p] ?? p

// 处理"各平台之和 < 总值"的差值：后端按平台聚合时过滤了无法归属平台的行
// （group 与 account 都缺 platform）。这里把差值作为"其他"卡片显式展示，
// 避免 Row 1 总值与 Row 3 平台拆分加总对不上、用户困惑。
const OTHER_THRESHOLD = 0.0001
const platformCards = computed<FusedPlatformCard[]>(() => {
  // 建立 by_platform Map
  const byPlat = new Map<string, PlatformDashboardStats>()
  for (const item of props.stats?.by_platform ?? []) byPlat.set(item.platform, item)

  // 建立 quota Map。三档全空的记录不产生卡片，挂到卡片上也不渲染配额区。
  const byQuota = new Map<string, PlatformQuotaItem>()
  for (const q of props.platformQuotas ?? []) byQuota.set(q.platform, q)

  // 卡片集合 = 有用量的平台 ∪ 至少配置了一档限额的平台。
  // 三档全空的限额记录等价于不限额，不单独产生卡片。
  // 后端 by_platform / quota 接口均不会返回 platform='__other__'，
  // 无需显式排除；__other__ 由下方差值补差逻辑单独追加。
  const platforms = new Set<string>(byPlat.keys())
  for (const [platform, q] of byQuota) {
    if (hasAnyLimit(q)) platforms.add(platform)
  }

  const PLATFORM_ORDER = ['anthropic', 'openai', 'gemini', 'antigravity', 'grok', 'typesafe']
  const cards: FusedPlatformCard[] = []

  for (const p of platforms) {
    const stat = byPlat.get(p)
    cards.push({
      platform: p,
      total_actual_cost: numeric(stat?.total_actual_cost) ?? 0,
      today_actual_cost: numeric(stat?.today_actual_cost) ?? 0,
      total_requests: numeric(stat?.total_requests) ?? 0,
      total_tokens: numeric(stat?.total_tokens) ?? 0,
      quota: byQuota.get(p),
    })
  }

  // 排序：按 PLATFORM_ORDER，未知平台按名称排序
  cards.sort((a, b) => {
    const ai = PLATFORM_ORDER.indexOf(a.platform)
    const bi = PLATFORM_ORDER.indexOf(b.platform)
    if (ai === -1 && bi === -1) return a.platform.localeCompare(b.platform)
    if (ai === -1) return 1
    if (bi === -1) return -1
    return ai - bi
  })

  // __other__ 补差逻辑：只对 by_platform 有 usage 数据的总和计算
  const total = props.stats?.total_actual_cost ?? 0
  const today = props.stats?.today_actual_cost ?? 0
  const sumTotal = cards.reduce((s, c) => s + c.total_actual_cost, 0)
  const sumToday = cards.reduce((s, c) => s + c.today_actual_cost, 0)
  const diffTotal = Math.max(0, total - sumTotal)
  const diffToday = Math.max(0, today - sumToday)

  if (diffTotal > OTHER_THRESHOLD || diffToday > OTHER_THRESHOLD) {
    cards.push({
      platform: '__other__',
      total_actual_cost: diffTotal,
      today_actual_cost: diffToday,
      total_requests: 0,
      total_tokens: 0,
      isOther: true,
    })
  }

  return cards
})

// 标题右侧的平台计数 = 实际渲染的平台卡片数，不含"其他"差额卡。
const platformCount = computed(() => platformCards.value.filter((c) => !c.isOther).length)

// Quota helpers

type QuotaWindow = 'daily' | 'weekly' | 'monthly'
type QuotaField = `${QuotaWindow}_limit_usd` | `${QuotaWindow}_usage_usd` | `${QuotaWindow}_window_resets_at`

function quotaVal(q: PlatformQuotaItem | undefined, key: QuotaField): PlatformQuotaItem[QuotaField] {
  return q?.[key]
}

function hasAnyLimit(q: PlatformQuotaItem | undefined): boolean {
  if (!q) return false
  return q.daily_limit_usd != null || q.weekly_limit_usd != null || q.monthly_limit_usd != null
}

function calcPercent(usage: number, limit: number): number {
  if (!limit || limit <= 0) return 0
  return Math.min(100, Math.max(0, Math.round((usage / limit) * 100)))
}

function quotaBarClass(p: number): string {
  if (p >= 95) return 'bg-red-500'
  if (p >= 75) return 'bg-amber-500'
  return 'bg-green-500'
}

// 与 formatBalance 一致使用 Intl.NumberFormat 做半偶舍入，避免 toFixed 在不同 JS 引擎
// 下偶发截断而非四舍五入（与后端展示精度不一致）。
const usdFormatter = new Intl.NumberFormat('en-US', {
  minimumFractionDigits: 2,
  maximumFractionDigits: 2,
})
function formatUsd(n: number): string {
  if (!Number.isFinite(n)) return '0.00'
  return usdFormatter.format(n)
}

function formatResetTime(iso: string | null | undefined): string {
  if (!iso) return ''
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return iso
  return d.toLocaleString(undefined, {
    month: 'numeric',
    day: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
    hour12: false,
  })
}

const formatBalance = (n: number) => `$${formatUsd(n)}`
const formatInteger = (n: number) => formatNumber(Math.round(n))
const formatTokenCount = (n: number) => formatTokens(Math.round(n))
const formatRPM = (n: number) => `${formatTokenCount(n)} RPM`
function formatDuration(ms: number) {
  const duration = Number(ms)
  if (!Number.isFinite(duration)) return '—'
  return duration >= 1000 ? `${(duration / 1000).toFixed(2)}s` : `${duration.toFixed(0)}ms`
}
function numeric(n?: number) {
  return n != null && Number.isFinite(Number(n)) ? Number(n) : undefined
}
interface Metric {
  title: string
  icon: InstanceType<typeof Icon>['$props']['name']
  tone: 'info' | 'success' | 'warning' | 'error'
  value?: number
  format: (n: number) => string
  rows: [string, string][]
}

const summary = computed<Metric[]>(() => {
  const s = props.stats
  const money = (n?: number) => numeric(n) == null ? '—' : `$${formatCost(Number(n))}`
  const count = (n?: number) => numeric(n) == null ? '—' : formatNumber(Number(n))
  const tokens = (n?: number) => numeric(n) == null ? '—' : formatTokens(Number(n))
  function tokenCard(period: 'today' | 'total'): Metric {
    return {
      title: period === 'today' ? t('dashboard.todayTokens') : t('dashboard.totalTokens'),
      icon: period === 'today' ? 'cube' : 'database', tone: period === 'today' ? 'warning' : 'info',
      value: s?.[`${period}_tokens`], format: formatTokenCount,
      rows: [
        [t('dashboard.input'), tokens(s?.[`${period}_input_tokens`])],
        [t('dashboard.output'), tokens(s?.[`${period}_output_tokens`])],
        [t('dashboard.cache'), s ? tokens(Number(s[`${period}_cache_creation_tokens`] ?? 0) + Number(s[`${period}_cache_read_tokens`] ?? 0)) : '—'],
      ],
    }
  }
  const items: Metric[] = [
    { title: t('dashboard.apiKeys'), icon: 'key', tone: 'info', value: s?.total_api_keys, format: formatInteger, rows: [[t('common.active'), count(s?.active_api_keys)]] },
    { title: t('dashboard.todayRequests'), icon: 'chart', tone: 'success', value: s?.today_requests, format: formatInteger, rows: [[t('common.total'), count(s?.total_requests)]] },
    { title: t('dashboard.todayCost'), icon: 'dollar', tone: 'warning', value: s?.today_actual_cost, format: money, rows: [[t('dashboard.standard'), money(s?.today_cost)]] },
    tokenCard('today'), tokenCard('total'),
    { title: t('dashboard.performance'), icon: 'bolt', tone: 'success', value: s?.rpm, format: formatRPM, rows: [['TPM', tokens(s?.tpm)]] },
    { title: t('dashboard.avgResponse'), icon: 'clock', tone: 'error', value: s?.average_duration_ms, format: formatDuration, rows: [] },
  ]
  if (!props.isSimple) items.unshift({
    title: t('dashboard.balance'), icon: 'creditCard', tone: 'success', value: props.balance, format: formatBalance,
    rows: [[`${t('userConsole.recentTotal')} / ${t('dashboard.actual')}`, money(s?.total_actual_cost)], [t('dashboard.standard'), money(s?.total_cost)]],
  })
  // Normalize numeric strings before interpolation in MetricValue.
  return items.map(item => ({ ...item, value: numeric(item.value) }))
})
</script>

<style scoped>
.signal-summary-grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 12px; }
article {
  container-type: inline-size; padding: 12px; min-width: 0; background: var(--ui-bg);
  border-radius: var(--radius-card); box-shadow: inset 0 0 0 1px var(--ui-border);
  transition: background-color var(--motion-dur-fast), box-shadow var(--motion-dur-fast);
}
article:hover { background: var(--ui-bg-muted); box-shadow: inset 0 0 0 1px var(--tone); }
h2 { display: flex; align-items: center; gap: 8px; font-size: 12px; font-weight: 500; }
h2 > span { color: var(--tone); padding: 4px; border-radius: var(--radius-chip); background: color-mix(in oklab, var(--tone) 11%, transparent); }
strong { display: block; margin-block: 8px; color: var(--ui-text-highlighted); font-size: clamp(15px, 11cqi, 24px); line-height: 1.25; font-weight: 600; letter-spacing: -.02em; overflow-wrap: anywhere; }
dl { display: flex; flex-wrap: wrap; column-gap: 12px; font-size: 11px; line-height: 18px; color: var(--ui-text-muted); }
dl > div { display: flex; justify-content: space-between; gap: 6px; flex-wrap: wrap; }
dl:not(:has(> :nth-child(3))) > div, dl > div:nth-child(3) { width: 100%; }
dd { color: var(--ui-text); overflow-wrap: anywhere; }
.long-value { font-size: clamp(13px, 9.5cqi, 24px); }
.pending :is(h2, strong, dl) { color: transparent; background: var(--ui-bg-muted); border-radius: var(--radius-chip); width: 65%; }
.pending :is(h2, dl) > * { visibility: hidden; }
.pending dl { width: 90%; }
.simple > article:last-child { grid-column: span 2; }
@media (min-width: 1024px) {
  .signal-summary-grid { grid-template-columns: repeat(4, minmax(0, 1fr)); gap: 1px; background: var(--ui-border); border: 1px solid var(--ui-border); border-radius: var(--radius-card); overflow: hidden; }
  article:not(:hover) { border-radius: 0; box-shadow: none; }
  article:hover { border-radius: 0; }
}
</style>


