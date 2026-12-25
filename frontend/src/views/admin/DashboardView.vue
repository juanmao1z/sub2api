<template>
  <AppLayout>
    <template #badges>
      <span class="usage-dates inline-flex shrink-0 items-center gap-1.5 whitespace-nowrap text-[13px] tabular-nums text-[var(--ui-text-muted)] sm:text-sm">
        <Icon name="calendar" size="sm" aria-hidden="true" />
        {{ startDate }} / {{ endDate }}
      </span>
    </template>
    <template #actions>
      <button type="button" class="btn btn-secondary h-9 gap-1.5 whitespace-nowrap rounded-lg px-2.5 text-xs sm:px-3 sm:text-sm"
        :disabled="chartsLoading" :title="t('common.refresh')" @click="loadDashboardStats">
        <Icon name="refresh" size="sm" aria-hidden="true" :class="{ 'animate-spin': chartsLoading }" />
        <span class="sr-only md:not-sr-only">{{ t('common.refresh') }}</span>
      </button>
      <RouterLink class="btn btn-secondary h-9 whitespace-nowrap rounded-lg px-2.5 text-xs sm:px-3 sm:text-sm" to="/admin/ops-center">
        {{ t('adminConsole.opsCenter') }}
      </RouterLink>
    </template>

    <div class="signal-admin-dashboard space-y-4">
      <UsageSpendHero
        :stats="chartsLoading ? null : rangeStats" :trend="trendData" :loading="chartsLoading" :dark="dark"
        :start-date="startDate" :end-date="endDate" :granularity="granularity"
        @update:granularity="changeGranularity"
      >
        <template #range>
          <DateRangePicker v-model:start-date="startDate" v-model:end-date="endDate"
            center-range @change="onDateRangeChange" />
        </template>
      </UsageSpendHero>

      <div class="usage-charts grid grid-cols-1 gap-4 lg:grid-cols-2">
        <AdminModelDistributionCard
          :model-stats="modelStats" :loading="chartsLoading" :start-date="startDate" :end-date="endDate"
        />
        <UsageDistributionTableCard
          :title="t('admin.dashboard.groupDistribution')" :rows="groupStats" :loading="chartsLoading" @select="goToGroupUsage"
        />
        <AdminSpendingRankingCard
          :ranking-items="rankingItems" :ranking-total-actual-cost="rankingTotalActualCost"
          :ranking-total-requests="rankingTotalRequests" :ranking-total-tokens="rankingTotalTokens"
          :loading="rankingLoading" :error="rankingError" @ranking-click="goToUserUsage"
        />
        <TokenUsageTrend :key="String(dark)" class="usage-token-trend" :trend-data="trendData" :loading="chartsLoading" />
      </div>

      <AdminDashboardMetricsStrip v-if="stats" :stats="stats" />
      <section v-else class="flex flex-wrap items-center gap-3 rounded-2xl border border-[var(--ui-border)] bg-[var(--ui-bg)] p-4 text-sm text-[var(--ui-text-muted)]" role="status">
        <LoadingSpinner v-if="chartsLoading" />
        <template v-else>
          <p>{{ t('admin.dashboard.noDataAvailable') }}</p>
          <button type="button" class="btn btn-secondary" @click="loadDashboardStats">{{ t('adminConsole.refresh') }}</button>
        </template>
      </section>

      <!-- User Usage Trend (Full Width) -->
      <section class="rounded-2xl border border-[var(--ui-border)] bg-[var(--ui-bg)] p-4 sm:p-5">
        <div class="mb-4 flex flex-wrap items-center justify-between gap-3">
          <h3 class="text-sm font-semibold text-[var(--ui-text-highlighted)]">{{ t('admin.dashboard.recentUsage') }} (Top 12)</h3>
          <div role="group" :aria-label="t('admin.dashboard.recentUsage')"
            class="inline-flex rounded-full bg-[var(--ui-bg-muted)] p-0.5 ring-1 ring-inset ring-[var(--ui-border)]">
            <button v-for="metric in (['tokens', 'actual_cost'] as const)" :key="metric" type="button"
              class="whitespace-nowrap rounded-full px-2.5 py-2 text-xs font-medium text-[var(--ui-text-muted)] transition-colors hover:text-[var(--ui-text-highlighted)] aria-pressed:bg-[var(--ui-bg)] aria-pressed:text-[var(--ui-text-highlighted)] aria-pressed:shadow-sm aria-pressed:ring-1 aria-pressed:ring-[var(--ui-border)] sm:px-3"
              :aria-pressed="userTrendMetric === metric" @click="setUserTrendMetric(metric)">
              {{ t(metric === 'tokens' ? 'admin.dashboard.tokens' : 'admin.dashboard.actualSpending') }}
            </button>
          </div>
        </div>
        <div class="relative h-64 min-w-0" :aria-busy="userTrendLoading">
          <div v-if="userTrendLoading" class="flex h-full items-center justify-center">
            <LoadingSpinner size="md" />
          </div>
          <Line v-else-if="userTrendChartData" :key="String(dark)" :data="userTrendChartData" :options="lineOptions"
            :aria-label="t('admin.dashboard.userUsageTrend')" />
          <div v-else class="flex h-full items-center justify-center text-sm text-[var(--ui-text-muted)]">
            {{ t('admin.dashboard.noDataAvailable') }}
          </div>
        </div>
      </section>

      <!-- Quick Actions -->
      <section class="rounded-2xl border border-[var(--ui-border)] bg-[var(--ui-bg)] p-4 sm:p-5">
        <h2 class="mb-3 text-sm font-semibold text-[var(--ui-text-highlighted)]">{{ t('admin.dashboard.quickActions') }}</h2>
        <div class="grid grid-cols-1 gap-3" :class="{ 'md:grid-cols-2': canUseBatchImage }">
          <button v-if="canUseBatchImage" type="button" class="quick-action group" @click="router.push('/batch-image')">
            <span class="quick-action-icon"><Icon name="sparkles" size="md" :stroke-width="2" /></span>
            <span class="min-w-0 flex-1">
              <span class="block text-sm font-medium text-[var(--ui-text-highlighted)]">{{ t('admin.dashboard.batchImage') }}</span>
              <span class="block text-xs text-[var(--ui-text-muted)]">{{ t('admin.dashboard.batchImageDesc') }}</span>
            </span>
            <Icon name="chevronRight" size="sm" class="text-[var(--ui-text-muted)] group-hover:text-[var(--ui-text-highlighted)]" />
          </button>
          <button type="button" class="quick-action group" @click="router.push('/admin/groups')">
            <span class="quick-action-icon"><Icon name="grid" size="md" :stroke-width="2" /></span>
            <span class="min-w-0 flex-1">
              <span class="block text-sm font-medium text-[var(--ui-text-highlighted)]">{{ t('admin.dashboard.groupPricing') }}</span>
              <span class="block text-xs text-[var(--ui-text-muted)]">{{ t('admin.dashboard.groupPricingDesc') }}</span>
            </span>
            <Icon name="chevronRight" size="sm" class="text-[var(--ui-text-muted)] group-hover:text-[var(--ui-text-highlighted)]" />
          </button>
        </div>
      </section>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useMutationObserver } from '@vueuse/core'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { Line } from 'vue-chartjs'
import {
  CategoryScale, Chart as ChartJS, Filler, Legend, LinearScale, LineElement, PointElement, Tooltip,
  type ChartOptions
} from 'chart.js'
import { adminAPI } from '@/api/admin'
import { useAppStore } from '@/stores/app'
import { useBatchImageAccess } from '@/composables/useBatchImageAccess'
import AppLayout from '@/components/layout/AppLayout.vue'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import Icon from '@/components/icons/Icon.vue'
import DateRangePicker from '@/components/common/DateRangePicker.vue'
import TokenUsageTrend from '@/components/charts/TokenUsageTrend.vue'
import UsageSpendHero from '@/components/user/usage/UsageSpendHero.vue'
import UsageDistributionTableCard from '@/components/user/usage/UsageDistributionTableCard.vue'
import AdminDashboardMetricsStrip, {
  formatCost, formatTokens, toFiniteNumber
} from '@/components/admin/dashboard/AdminDashboardMetricsStrip.vue'
import AdminModelDistributionCard from '@/components/admin/dashboard/AdminModelDistributionCard.vue'
import AdminSpendingRankingCard from '@/components/admin/dashboard/AdminSpendingRankingCard.vue'
import { rangeGranularity, type PickerRange } from '@/features/user/analytics/range'
import { formatDateLocalInput } from '@/utils/format'
import type {
  DashboardStats, GroupStat, ModelStat, TrendDataPoint, UsageStatsResponse,
  UserSpendingRankingItem, UserUsageTrendPoint
} from '@/types'

// Register Chart.js components
ChartJS.register(CategoryScale, LinearScale, PointElement, LineElement, Tooltip, Legend, Filler)

const { t } = useI18n()
const appStore = useAppStore()
const router = useRouter()
const { canUseBatchImage, refreshBatchImageAccess } = useBatchImageAccess()
const stats = ref<DashboardStats | null>(null)
const chartsLoading = ref(false)
const userTrendLoading = ref(false)
const rankingLoading = ref(false)
const rankingError = ref(false)

// Chart data
const trendData = ref<TrendDataPoint[]>([])
const modelStats = ref<ModelStat[]>([])
const groupStats = ref<GroupStat[]>([])
const userTrend = ref<UserUsageTrendPoint[]>([])
const userTrendMetric = ref<'tokens' | 'actual_cost'>('tokens')
const rankingItems = ref<UserSpendingRankingItem[]>([])
const rankingTotalActualCost = ref(0)
const rankingTotalRequests = ref(0)
const rankingTotalTokens = ref(0)
let chartLoadSeq = 0
let usersTrendLoadSeq = 0
let rankingLoadSeq = 0
const rankingLimit = 12

// Date range: preserve the admin dashboard's last-24-hours default in local time.
const now = new Date()
const startDate = ref(formatDateLocalInput(new Date(now.getTime() - 86_400_000)))
const endDate = ref(formatDateLocalInput(now))
const granularity = ref<'day' | 'hour'>('hour')

// TokenUsageTrend reads its canvas palette at mount; refresh it when the app theme changes.
const root = document.documentElement
const dark = ref(root.classList.contains('dark'))
useMutationObserver(root, () => { dark.value = root.classList.contains('dark') }, { attributeFilter: ['class'] })

// The snapshot KPIs are global. Only the trend buckets describe the selected range.
const rangeStats = computed<UsageStatsResponse | null>(() => {
  if (chartsLoading.value && !trendData.value.length) return null
  const sum = (key: Exclude<keyof TrendDataPoint, 'date'>) =>
    trendData.value.reduce((total, point) => total + toFiniteNumber(point[key]), 0)
  const creation = sum('cache_creation_tokens')
  const read = sum('cache_read_tokens')
  return {
    total_actual_cost: sum('actual_cost'),
    total_cost: sum('cost'),
    total_tokens: sum('total_tokens'),
    total_requests: sum('requests'),
    total_input_tokens: sum('input_tokens'),
    total_output_tokens: sum('output_tokens'),
    total_cache_creation_tokens: creation,
    total_cache_read_tokens: read,
    total_cache_tokens: creation + read,
    average_duration_ms: toFiniteNumber(stats.value?.average_duration_ms)
  }
})

const formatUserTrendValue = (value: number): string =>
  userTrendMetric.value === 'tokens' ? formatTokens(value) : `$${formatCost(value)}`

// Keep the original report timezone rather than shifting buckets in the browser.
function bucketLabel(date: string) {
  const match = /^\d{4}-(\d{2}-\d{2})(?:[T ](\d{2}:\d{2}))?/.exec(date)
  if (!match) return date
  return granularity.value === 'hour' && match[2] ? `${match[1]} ${match[2]}` : match[1]
}

// Line chart options (for user trend chart)
const lineOptions = computed<ChartOptions<'line'>>(() => {
  const ticks = { color: dark.value ? '#9e9ea4' : '#71717a', font: { size: 11 }, padding: 6 }
  const grid = { color: dark.value ? '#2a2a2e' : '#eeeeef', drawTicks: false }
  return {
    responsive: true,
    maintainAspectRatio: false,
    interaction: { intersect: false, mode: 'index' },
    plugins: {
      legend: {
        position: 'top',
        labels: { ...ticks, usePointStyle: true, pointStyle: 'circle', padding: 15 }
      },
      tooltip: {
        itemSort: (a, b) => toFiniteNumber(b.raw) - toFiniteNumber(a.raw),
        callbacks: {
          label: context => `${context.dataset.label}: ${formatUserTrendValue(Number(context.raw))}`
        }
      }
    },
    scales: {
      x: { grid, border: { display: false }, ticks: { ...ticks, maxTicksLimit: 6, maxRotation: 0 } },
      y: {
        grid, border: { display: false },
        ticks: { ...ticks, maxTicksLimit: 6, callback: value => formatUserTrendValue(Number(value)) }
      }
    }
  }
})

// User trend chart data
const userTrendChartData = computed(() => {
  if (!userTrend.value?.length) return null

  const getDisplayName = (point: UserUsageTrendPoint): string => {
    const username = typeof point.username === 'string' && point.username.trim()
    const email = typeof point.email === 'string' && point.email.trim()
    return username || email || `${t('admin.dashboard.spendingRankingUser')} #${point.user_id}`
  }

  // Group by user_id to avoid merging different users with the same display name
  const userGroups = new Map<number, { name: string; data: Map<string, number> }>()
  const allDates = new Set<string>()

  userTrend.value.forEach((point) => {
    allDates.add(point.date)
    const key = point.user_id
    if (!userGroups.has(key)) {
      userGroups.set(key, { name: getDisplayName(point), data: new Map() })
    }
    userGroups.get(key)!.data.set(point.date, toFiniteNumber(point[userTrendMetric.value]))
  })

  const sortedDates = Array.from(allDates).sort()
  const colors = [
    '#3b82f6',
    '#10b981',
    '#f59e0b',
    '#ef4444',
    '#8b5cf6',
    '#ec4899',
    '#14b8a6',
    '#f97316',
    '#6366f1',
    '#84cc16',
    '#06b6d4',
    '#a855f7'
  ]

  const datasets = Array.from(userGroups.values()).map((group, idx) => ({
    label: group.name,
    data: sortedDates.map((date) => group.data.get(date) || 0),
    borderColor: colors[idx % colors.length],
    backgroundColor: `${colors[idx % colors.length]}20`,
    fill: false,
    tension: 0.3
  }))

  return {
    labels: sortedDates.map(bucketLabel),
    datasets
  }
})

const goToUserUsage = (item: UserSpendingRankingItem) => {
  void router.push({
    path: '/admin/usage',
    query: {
      user_id: String(item.user_id),
      start_date: startDate.value,
      end_date: endDate.value
    }
  })
}

function goToGroupUsage(value: string | number) {
  void router.push({
    path: '/admin/usage',
    query: { group_id: String(value), start_date: startDate.value, end_date: endDate.value }
  })
}

// Date range change handler
function onDateRangeChange(range: PickerRange) {
  startDate.value = range.startDate
  endDate.value = range.endDate
  granularity.value = rangeGranularity(range.startDate, range.endDate)
  void loadChartData()
}

function changeGranularity(unit: 'day' | 'hour') {
  if (granularity.value === unit) return
  granularity.value = unit
  void loadChartData()
}

function rows<T extends object>(data: T[] | null | undefined): T[] {
  return Array.isArray(data) ? data.filter(item => item && typeof item === 'object' && !Array.isArray(item)) : []
}

// Load data
const loadDashboardSnapshot = async (includeStats: boolean) => {
  const currentSeq = ++chartLoadSeq
  chartsLoading.value = true
  try {
    const response = await adminAPI.dashboard.getSnapshotV2({
      start_date: startDate.value,
      end_date: endDate.value,
      granularity: granularity.value,
      include_stats: includeStats,
      include_trend: true,
      include_model_stats: true,
      include_group_stats: true,
      include_users_trend: false
    })
    if (currentSeq !== chartLoadSeq) return
    if (includeStats) {
      stats.value = response?.stats && typeof response.stats === 'object' && !Array.isArray(response.stats)
        ? response.stats : null
    }
    // Shared charts and tables expect numbers for sparklines, tooltips and sorting.
    trendData.value = rows(response?.trend).filter(item => typeof item.date === 'string').map(item => ({
      date: item.date,
      requests: toFiniteNumber(item.requests),
      input_tokens: toFiniteNumber(item.input_tokens),
      output_tokens: toFiniteNumber(item.output_tokens),
      cache_creation_tokens: toFiniteNumber(item.cache_creation_tokens),
      cache_read_tokens: toFiniteNumber(item.cache_read_tokens),
      total_tokens: toFiniteNumber(item.total_tokens),
      cost: toFiniteNumber(item.cost),
      actual_cost: toFiniteNumber(item.actual_cost)
    }))
    modelStats.value = rows(response?.models).filter(item => typeof item.model === 'string')
    groupStats.value = rows(response?.groups).filter(item => Number.isSafeInteger(item.group_id)).map(item => ({
      ...item,
      requests: toFiniteNumber(item.requests),
      total_tokens: toFiniteNumber(item.total_tokens),
      actual_cost: toFiniteNumber(item.actual_cost),
      cost: toFiniteNumber(item.cost)
    }))
  } catch (error) {
    if (currentSeq !== chartLoadSeq) return
    trendData.value = []
    modelStats.value = []
    groupStats.value = []
    appStore.showError(t('admin.dashboard.failedToLoad'))
    console.error('Error loading dashboard snapshot:', error)
  } finally {
    if (currentSeq === chartLoadSeq) chartsLoading.value = false
  }
}

const setUserTrendMetric = (metric: 'tokens' | 'actual_cost') => {
  if (userTrendMetric.value === metric) return
  userTrendMetric.value = metric
  userTrend.value = []
  void loadUsersTrend()
}

const loadUsersTrend = async () => {
  const currentSeq = ++usersTrendLoadSeq
  userTrendLoading.value = true
  try {
    const response = await adminAPI.dashboard.getUserUsageTrend({
      start_date: startDate.value,
      end_date: endDate.value,
      granularity: granularity.value,
      limit: 12,
      metric: userTrendMetric.value
    })
    if (currentSeq !== usersTrendLoadSeq) return
    userTrend.value = rows(response?.trend).filter(item => typeof item.date === 'string' && Number.isSafeInteger(item.user_id))
  } catch (error) {
    if (currentSeq !== usersTrendLoadSeq) return
    console.error('Error loading users trend:', error)
    userTrend.value = []
  } finally {
    if (currentSeq === usersTrendLoadSeq) {
      userTrendLoading.value = false
    }
  }
}

const loadUserSpendingRanking = async () => {
  const currentSeq = ++rankingLoadSeq
  rankingLoading.value = true
  rankingError.value = false
  try {
    const response = await adminAPI.dashboard.getUserSpendingRanking({
      start_date: startDate.value,
      end_date: endDate.value,
      limit: rankingLimit
    })
    if (currentSeq !== rankingLoadSeq) return
    rankingItems.value = rows(response?.ranking).filter(item => Number.isSafeInteger(item.user_id))
    rankingTotalActualCost.value = toFiniteNumber(response?.total_actual_cost)
    rankingTotalRequests.value = toFiniteNumber(response?.total_requests)
    rankingTotalTokens.value = toFiniteNumber(response?.total_tokens)
  } catch (error) {
    if (currentSeq !== rankingLoadSeq) return
    console.error('Error loading user spending ranking:', error)
    rankingItems.value = []
    rankingTotalActualCost.value = 0
    rankingTotalRequests.value = 0
    rankingTotalTokens.value = 0
    rankingError.value = true
  } finally {
    if (currentSeq === rankingLoadSeq) {
      rankingLoading.value = false
    }
  }
}

const loadDashboardStats = async () => {
  await Promise.all([
    loadDashboardSnapshot(true),
    loadUsersTrend(),
    loadUserSpendingRanking()
  ])
}

const loadChartData = async () => {
  await Promise.all([
    loadDashboardSnapshot(!stats.value),
    loadUsersTrend(),
    loadUserSpendingRanking()
  ])
}

onMounted(() => {
  void refreshBatchImageAccess()
  void loadDashboardStats()
})
</script>

<style scoped>
@media (max-width: 359px) {
  .usage-dates { font-size: 12px; gap: .25rem; }
}
.signal-admin-dashboard .usage-charts .usage-token-trend {
  min-width: 0;
  padding-bottom: 0;
  border: 1px solid var(--ui-border);
  border-radius: var(--radius-dialog);
  background: var(--ui-bg);
  box-shadow: none;
}
.usage-token-trend :deep(.h-48) { position: relative; height: 13rem; }
.signal-admin-dashboard :deep(canvas) { max-width: 100%; }
.quick-action {
  @apply flex items-center gap-3 rounded-xl p-3 text-left transition-colors hover:bg-[var(--ui-bg-accented)];
  background-color: color-mix(in srgb, var(--ui-bg-muted) 60%, transparent);
}
.quick-action-icon {
  @apply flex h-10 w-10 shrink-0 items-center justify-center rounded-lg bg-[var(--ui-bg)] text-[var(--ui-text-highlighted)] ring-1 ring-[var(--ui-border)];
}
</style>
