<template>
  <section class="card signal-charts" :class="{ 'usage-spend-hero': spend }" :aria-busy="loading">
    <header>
      <div>
        <h2>{{ spend ? t('userConsole.spendTrend') : t('dashboard.tokenUsageTrend') }}</h2>
        <strong v-if="!spend" class="tabular-nums">{{ loading ? '—' : total.toLocaleString() }}</strong>
      </div>
      <div v-if="!spend" class="signal-chart-mode" role="group" :aria-label="t('dashboard.tokenUsageTrend')">
        <button type="button" :aria-pressed="!details" @click="details = false">{{ t('userConsole.totalUsage') }}</button>
        <button type="button" :aria-pressed="details" @click="details = true">{{ t('usage.tokenDetails') }}</button>
      </div>
      <slot />
    </header>
    <div class="chart-body">
      <div class="plot">
        <LoadingSpinner v-if="loading" />
        <Line v-else-if="trend.length" :data="data" :options="options" :aria-label="spend ? t('userConsole.spendTrend') : t('dashboard.tokenUsageTrend')" />
        <span v-else>{{ t('dashboard.noDataAvailable') }}</span>
      </div>
      <dl v-if="spend" class="tabular-nums">
        <div v-for="item in series" :key="item.key">
          <dt><i :style="{ borderColor: item.color }" />{{ item.label }}</dt>
          <dd>{{ money(item.key === 'actual_cost' ? stats?.total_actual_cost : stats?.total_cost) }}</dd>
        </div>
      </dl>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, ref, onMounted, onUnmounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { Line } from 'vue-chartjs'
import { Chart as ChartJS, CategoryScale, LinearScale, PointElement, LineElement, Tooltip, Legend, Filler, type ChartOptions } from 'chart.js'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import type { TrendDataPoint, UsageStatsResponse } from '@/types'

ChartJS.register(CategoryScale, LinearScale, PointElement, LineElement, Tooltip, Legend, Filler)
const props = defineProps<{
  loading: boolean
  trend: TrendDataPoint[]
  spend?: boolean
  stats?: UsageStatsResponse | null
}>()
const { t } = useI18n()
const details = ref(false)
const dark = ref(document.documentElement.classList.contains('dark'))
const observer = new MutationObserver(() => { dark.value = document.documentElement.classList.contains('dark') })
onMounted(() => observer.observe(document.documentElement, { attributes: true, attributeFilter: ['class'] }))
onUnmounted(() => observer.disconnect())

const total = computed(() => props.trend.reduce((sum, point) => sum + point.total_tokens, 0))
const money = (n?: number) => n != null && Number.isFinite(n) ? `$${n.toFixed(4)}` : '—'
const muted = computed(() => dark.value ? '#9e9ea4' : '#71717a')
const accent = computed(() => dark.value ? '#7ab8e8' : '#2f63cf')
interface Series { key: Exclude<keyof TrendDataPoint, 'date'>; label: string; color: string }
const series = computed<Series[]>(() => {
  if (props.spend) return [
    { key: 'actual_cost', label: t('dashboard.actual'), color: accent.value },
    { key: 'cost', label: t('dashboard.standard'), color: muted.value },
  ]
  if (!details.value) return [{ key: 'total_tokens', label: t('userConsole.totalUsage'), color: accent.value }]
  return [
    { key: 'input_tokens', label: t('dashboard.input'), color: accent.value },
    { key: 'output_tokens', label: t('dashboard.output'), color: dark.value ? '#5cc494' : '#247650' },
    { key: 'cache_creation_tokens', label: t('usage.cacheCreationTokensLabel'), color: dark.value ? '#e0b35c' : '#995a19' },
    { key: 'cache_read_tokens', label: t('usage.cacheReadTokensLabel'), color: dark.value ? '#c4b5fd' : '#7c3aed' },
  ]
})
// Keep the original report timezone rather than shifting buckets in the browser.
function bucketLabel(date: string) {
  const match = /^\d{4}-(\d{2}-\d{2})(?:[T ](\d{2}:\d{2}))?/.exec(date)
  return match ? [match[1], match[2]].filter(Boolean).join(' ') : date
}
const data = computed(() => ({
  labels: props.trend.map(point => bucketLabel(point.date)),
  datasets: series.value.map(({ key, color, label }) => ({
    label, data: props.trend.map(point => point[key]), borderColor: color,
    backgroundColor: `${color}18`, fill: !props.spend, borderWidth: 2,
    borderDash: key === 'cost' ? [4, 4] : [], pointRadius: props.trend.length < 2 ? 3 : 0,
    pointHoverRadius: 4, tension: 0.36, cubicInterpolationMode: 'monotone' as const,
  })),
}))
const options = computed<ChartOptions<'line'>>(() => ({
  responsive: true, maintainAspectRatio: false, animation: false,
  interaction: { mode: 'index', intersect: false },
  plugins: {
    legend: { display: details.value, position: 'bottom', labels: { usePointStyle: true, boxWidth: 8, boxHeight: 8, color: muted.value } },
    tooltip: { callbacks: { label: point => `${point.dataset.label}: ${props.spend ? money(point.parsed.y ?? undefined) : point.formattedValue}` } },
  },
  scales: {
    x: { grid: { display: false }, ticks: { color: muted.value, maxRotation: 0, maxTicksLimit: 6 } },
    y: {
      beginAtZero: true, border: { display: false }, grid: { color: dark.value ? '#2a2a2e' : '#e5e5e5' },
      ticks: { color: muted.value, maxTicksLimit: 5, callback: value => props.spend ? `$${value}` : Number(value).toLocaleString(undefined, { notation: 'compact' }) },
    },
  },
}))
</script>

<style scoped>
.signal-charts { padding: 16px; overflow: visible; }
header { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 12px; margin-bottom: 16px; }
h2, .plot, dt { font-size: 12px; color: var(--ui-text-muted); }
strong, dd { color: var(--ui-text-highlighted); font-size: 24px; font-weight: 600; letter-spacing: -.025em; overflow-wrap: anywhere; }
.signal-chart-mode { display: flex; padding: 3px; background: var(--ui-bg-muted); border-radius: var(--radius-pill); }
button { border-radius: var(--radius-pill); padding: 6px 12px; color: var(--ui-text-muted); font-size: 12px; font-weight: 500; }
button[aria-pressed=true] { background: var(--ui-bg); box-shadow: 0 0 0 1px var(--ui-border); color: var(--ui-text-highlighted); }
.chart-body { display: grid; gap: 16px; }
.plot { position: relative; min-width: 0; height: 260px; display: grid; place-items: center; }
.plot canvas { position: absolute; inset: 0; }
.usage-spend-hero .plot { height: 174px; }
dl { display: grid; gap: 8px; grid-template-columns: repeat(2, minmax(0, 1fr)); }
dl > div { background: var(--ui-bg-muted); padding: 12px; border-radius: var(--radius-control); }
dd { font-size: 19px; }
dt { display: flex; gap: 8px; align-items: center; }
i { width: 14px; border-top: 2px solid; }
dl > div + div i { border-top-style: dashed; }
@media (min-width: 1024px) {
  .usage-spend-hero .chart-body { grid-template-columns: minmax(0, 1fr) 220px; }
  dl { grid-template-columns: 1fr; }
}
</style>
