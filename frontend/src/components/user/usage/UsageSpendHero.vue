<template>
  <section class="usage-spend-hero overflow-visible rounded-2xl border border-[var(--ui-border)] bg-[var(--ui-bg)] p-5 sm:p-6" :aria-label="t('userConsole.spendTrend')">
    <div class="flex flex-col gap-3 sm:flex-row sm:items-start sm:justify-between">
      <div class="shrink-0">
        <p class="text-xs font-medium text-[var(--ui-text-muted)]">{{ t('usage.totalCost') }}</p>
        <p class="mt-1 text-2xl font-bold tracking-tight text-[var(--ui-text-highlighted)] tabular-nums sm:text-[32px] sm:leading-10">
          {{ stats ? `$${stats.total_actual_cost.toFixed(2)}` : '—' }}
        </p>
        <p class="mt-1 text-xs tabular-nums text-[var(--ui-text-dimmed)]">{{ startDate }} — {{ endDate }}</p>
      </div>
      <div class="usage-range flex min-w-0 flex-wrap items-end gap-2 sm:justify-end sm:gap-4">
        <div class="min-w-0 space-y-1.5">
          <p class="text-xs font-medium text-[var(--ui-text-muted)]">{{ t('dashboard.timeRange') }}</p>
          <slot name="range" />
        </div>
        <div class="space-y-1.5">
          <p class="text-xs font-medium text-[var(--ui-text-muted)]">{{ t('dashboard.granularity') }}</p>
          <div role="radiogroup" :aria-label="t('dashboard.granularity')" class="inline-flex rounded-full bg-[var(--ui-bg-muted)] p-0.5 ring-1 ring-inset ring-[var(--ui-border)]">
            <label v-for="unit in units" :key="unit" class="cursor-pointer">
              <input type="radio" class="peer sr-only" :name="`granularity-${id}`" :value="unit"
                :checked="granularity === unit" @change="emit('update:granularity', unit)" />
              <span class="block whitespace-nowrap rounded-full px-2.5 py-2 text-xs font-medium sm:px-3 text-[var(--ui-text-muted)] transition-colors hover:text-[var(--ui-text-highlighted)] peer-checked:bg-[var(--ui-bg)] peer-checked:text-[var(--ui-text-highlighted)] peer-checked:shadow-sm peer-checked:ring-1 peer-checked:ring-[var(--ui-border)] peer-focus-visible:outline peer-focus-visible:outline-2 peer-focus-visible:outline-[var(--ui-primary)]">
                {{ t(unit === 'day' ? 'dashboard.day' : 'dashboard.hour') }}
              </span>
            </label>
          </div>
        </div>
      </div>
    </div>
    <div class="usage-spend-body mt-5 grid grid-cols-1 gap-4 lg:grid-cols-[minmax(0,1fr)_220px] xl:grid-cols-[minmax(0,1fr)_248px]">
      <div class="relative flex h-52 w-full min-w-0 items-center justify-center self-center sm:h-56" :aria-busy="loading">
        <LoadingSpinner v-if="loading" />
        <Bar v-else-if="trend.length" :data="chartData" :options="chartOptions" :aria-label="t('userConsole.spendTrend')" />
        <span v-else class="text-sm text-[var(--ui-text-muted)]">{{ t('dashboard.noDataAvailable') }}</span>
      </div>
      <dl class="grid grid-cols-2 gap-3 lg:grid-cols-1">
        <div v-for="item in sparklines" :key="item.id" class="usage-spark flex min-w-0 flex-col justify-between rounded-xl border border-[var(--ui-border)] p-4">
          <dt class="text-xs font-medium text-[var(--ui-text-muted)]">{{ item.label }}</dt>
          <dd class="mt-1 text-base font-semibold tracking-tight tabular-nums text-[var(--ui-text-highlighted)] [overflow-wrap:anywhere] sm:text-lg">
            {{ item.value?.toLocaleString() ?? '—' }}
          </dd>
          <svg aria-hidden="true" class="mt-3 h-9 w-full overflow-visible" viewBox="0 0 160 36" preserveAspectRatio="none">
            <template v-if="item.path">
              <defs>
                <linearGradient :id="item.id" x1="0" x2="0" y1="0" y2="1">
                  <stop offset="0" :stop-color="item.color" stop-opacity="0.06" />
                  <stop offset="1" :stop-color="item.color" stop-opacity="0" />
                </linearGradient>
              </defs>
              <path :d="`${item.path} L160 36 L0 36 Z`" :fill="`url(#${item.id})`" />
              <path :d="item.path" fill="none" :stroke="item.color" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round" vector-effect="non-scaling-stroke" />
            </template>
          </svg>
        </div>
      </dl>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, useId } from 'vue'
import { useI18n } from 'vue-i18n'
import { useMediaQuery } from '@vueuse/core'
import { Bar } from 'vue-chartjs'
import { BarElement, CategoryScale, Chart as ChartJS, LinearScale, Tooltip, type ChartData, type ChartOptions } from 'chart.js'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import type { TrendDataPoint, UsageStatsResponse } from '@/types'

ChartJS.register(BarElement, CategoryScale, LinearScale, Tooltip)
const units = ['day', 'hour'] as const
type Granularity = typeof units[number]
const props = defineProps<{
  stats: UsageStatsResponse | null
  trend: TrendDataPoint[]
  startDate: string
  endDate: string
  granularity: Granularity
  loading: boolean
  dark: boolean
}>()
const emit = defineEmits<{ 'update:granularity': [value: Granularity] }>()
const { t } = useI18n()
const id = useId()
const reduceMotion = useMediaQuery('(prefers-reduced-motion: reduce)')

// Keep bucket times in the report's timezone, even when the browser is in another zone.
function bucketLabel(date: string) {
  const match = /^\d{4}-(\d{2}-\d{2})(?:[T ](\d{2}:\d{2}))?/.exec(date)
  if (!match) return date
  return props.granularity === 'hour' && match[2] ? `${match[1]} ${match[2]}` : match[1]
}

const chartData = computed<ChartData<'bar'>>(() => ({
  labels: props.trend.map(point => bucketLabel(point.date)),
  datasets: [{
    label: t('usage.actualCost'),
    data: props.trend.map(point => point.actual_cost),
    backgroundColor: props.dark ? '#e5e5e7' : '#262626',
    hoverBackgroundColor: props.dark ? '#ffffff' : '#111111',
    borderRadius: { topLeft: 4, topRight: 4, bottomLeft: 0, bottomRight: 0 },
    borderSkipped: 'bottom', maxBarThickness: 9, barPercentage: 0.55, categoryPercentage: 0.72,
  }],
}))

const chartOptions = computed<ChartOptions<'bar'>>(() => {
  const ticks = { color: props.dark ? '#9e9ea4' : '#71717a', font: { size: 11 }, padding: 6 }
  return {
    responsive: true, maintainAspectRatio: false,
    animation: reduceMotion.value ? false : { duration: 200 },
    interaction: { mode: 'index', intersect: false },
    plugins: {
      legend: { display: false },
      tooltip: {
        displayColors: false,
        titleFont: { weight: 'bold' },
        callbacks: {
          title: items => items[0]?.label ?? '',
          label: ({ dataIndex }) => {
            const point = props.trend[dataIndex]
            return [
              `${t('usage.actualCost')}: $${point.actual_cost.toFixed(2)}`,
              `${t('dashboard.tokens')}: ${(point.total_tokens / 1e6).toFixed(2)}M`,
              `${t('dashboard.requests')}: ${point.requests.toLocaleString()}`,
            ]
          },
        },
      },
    },
    scales: {
      x: {
        border: { display: false }, grid: { display: false },
        ticks: { ...ticks, maxTicksLimit: 6, maxRotation: 0 },
      },
      y: {
        beginAtZero: true, border: { display: false },
        grid: { color: props.dark ? '#2a2a2e' : '#eeeeef', drawTicks: false },
        ticks: { ...ticks, maxTicksLimit: 6, callback: value => Number(value) === 0 ? '$0.00' : `$${value}` },
      },
    },
  }
})

function sparkPath(key: 'total_tokens' | 'requests') {
  if (props.loading || !props.trend.length) return ''
  const values = props.trend.map(point => point[key])
  const peak = values.reduce((max, value) => Math.max(max, value), 1)
  if (values.length === 1) values.push(values[0])
  return values.map((value, index) => {
    const x = (index * 160) / (values.length - 1)
    const y = 34 - (value / peak) * 32
    return `${index ? 'L' : 'M'}${x.toFixed(2)} ${y.toFixed(2)}`
  }).join(' ')
}

const sparklines = computed(() => [
  { id: `${id}-tokens`, label: t('usage.totalTokens'), value: props.stats?.total_tokens,
    color: props.dark ? '#f472b6' : '#e11d48', path: sparkPath('total_tokens') },
  { id: `${id}-requests`, label: t('usage.totalRequests'), value: props.stats?.total_requests,
    color: props.dark ? '#94a3b8' : '#64748b', path: sparkPath('requests') },
])
</script>

<style scoped>
.usage-spend-hero { box-shadow: var(--app-shadow-card); }
.dark .usage-spend-hero { box-shadow: none; }
.usage-spark { background: color-mix(in srgb, var(--ui-bg-muted) 55%, transparent); }
.dark .usage-spark { background: color-mix(in srgb, var(--ui-bg-elevated) 45%, transparent); }
.usage-range :deep(.date-picker-trigger) { max-width: 100%; }
.usage-range :deep(.date-picker-value) { overflow: hidden; text-overflow: ellipsis; }
@media (max-width: 639px) {
  .usage-range :deep(.date-picker-trigger) { gap: .375rem; padding-inline: .625rem; }
}
@media (pointer: coarse), (max-width: 639px) {
  .usage-range label span { padding-block: .75rem; }
}
</style>
