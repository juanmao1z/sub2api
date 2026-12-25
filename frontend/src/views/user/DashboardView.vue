<template>
  <AppLayout>
    <div class="user-dashboard space-y-4">
      <div class="flex flex-wrap items-center justify-end gap-2">
        <DateRangePicker :start-date="startDate" :end-date="endDate" center-range
          :preset="rolling ? 'last24Hours' : null" @change="selectRange" />
        <div class="w-28">
          <Select v-model="granularity" :options="granularityOptions" :aria-label="t('dashboard.granularity')" @change="loadRange" />
        </div>
        <button class="btn btn-secondary" type="button" :disabled="loading || dashboard.loading"
          :title="t('userConsole.refreshDashboard')" :aria-label="t('userConsole.refreshDashboard')" @click="refreshAll">
          <Icon name="refresh" size="sm" :class="{ 'animate-spin': loading || dashboard.loading }" />
        </button>
      </div>
      <p v-if="failed || dashboard.error" class="card p-4 text-sm text-[var(--ui-error)]" role="alert">{{ t('userConsole.loadFailed') }}</p>
      <UserDashboardStats :stats="dashboard.stats" :loading="dashboard.loading && !dashboard.stats"
        :balance="auth.user?.balance ?? 0" :is-simple="auth.isSimpleMode" :platform-quotas="platformQuotas">
        <UserDashboardQuickActions />
        <UserDashboardCharts :loading="loading" :trend="trend" />
        <ModelDistributionChart v-model:metric="metric" class="signal-model-card tabular-nums"
          :model-stats="models" :loading="loading" show-metric-toggle :enable-breakdown="false" :show-account-cost="false" />
      </UserDashboardStats>
      <UserDashboardRecentUsage :data="recent" :loading="loading" />
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '@/stores/auth'
import { useDashboardStatsStore } from '@/stores/dashboardStats'
import { usageAPI, type UsageRange } from '@/api/usage'
import { getMyPlatformQuotas } from '@/api/user'
import type { UsageLog, TrendDataPoint, ModelStat, PlatformQuotaItem } from '@/types'
import { calendarRange, rangeGranularity, type PickerRange } from '@/features/user/analytics/range'
import AppLayout from '@/components/layout/AppLayout.vue'
import DateRangePicker from '@/components/common/DateRangePicker.vue'
import Select from '@/components/common/Select.vue'
import Icon from '@/components/icons/Icon.vue'
import ModelDistributionChart from '@/components/charts/ModelDistributionChart.vue'
import UserDashboardStats from '@/components/user/dashboard/UserDashboardStats.vue'
import UserDashboardCharts from '@/components/user/dashboard/UserDashboardCharts.vue'
import UserDashboardRecentUsage from '@/components/user/dashboard/UserDashboardRecentUsage.vue'
import UserDashboardQuickActions from '@/components/user/dashboard/UserDashboardQuickActions.vue'

const auth = useAuthStore()
const dashboard = useDashboardStatsStore()
const { t } = useI18n()
const loading = ref(false)
const failed = ref(false)
const trend = ref<TrendDataPoint[]>([])
const models = ref<ModelStat[]>([])
const recent = ref<UsageLog[]>([])
const platformQuotas = ref<PlatformQuotaItem[]>([])
const metric = ref<'tokens' | 'actual_cost'>('tokens')
const initial = calendarRange()
const startDate = ref(initial.start)
const endDate = ref(initial.end)
const rolling = ref(true)
const granularity = ref<'day' | 'hour'>('hour')
const granularityOptions = computed(() => [
  { value: 'hour', label: t('dashboard.hour') },
  { value: 'day', label: t('dashboard.day') },
])

function selectRange(range: PickerRange) {
  startDate.value = range.startDate
  endDate.value = range.endDate
  rolling.value = range.preset === 'last24Hours'
  granularity.value = rolling.value ? 'hour' : rangeGranularity(range.startDate, range.endDate)
  void loadRange()
}

let rangeRequest = 0
async function loadRange() {
  const request = ++rangeRequest
  loading.value = true
  failed.value = false
  const range: UsageRange = rolling.value ? { window: '24h' } : { start_date: startDate.value, end_date: endDate.value }
  const [snapshot, logs] = await Promise.allSettled([
    usageAPI.getDashboardSnapshotV2({ ...range, granularity: granularity.value, include_trend: true, include_model_stats: true, include_group_stats: false }),
    usageAPI.query({ ...range, page: 1, page_size: 5, sort_by: 'created_at', sort_order: 'desc' }),
  ])
  if (request !== rangeRequest) return
  trend.value = snapshot.status === 'fulfilled' ? snapshot.value.trend ?? [] : []
  models.value = snapshot.status === 'fulfilled' ? snapshot.value.models ?? [] : []
  recent.value = logs.status === 'fulfilled' ? logs.value.items : []
  failed.value = snapshot.status === 'rejected' || logs.status === 'rejected'
  loading.value = false
}

let quotaRequest = 0
async function loadQuotas() {
  if (auth.isSimpleMode) return
  const request = ++quotaRequest
  const result = await getMyPlatformQuotas().catch(() => null)
  if (request === quotaRequest) platformQuotas.value = result?.platform_quotas ?? []
}

function refreshAll() {
  void dashboard.refresh()
  void auth.refreshUser().catch(() => undefined)
  void loadRange()
  void loadQuotas()
}

onMounted(() => {
  void dashboard.fetchStats()
  void loadRange()
  void loadQuotas()
})
onUnmounted(() => { ++rangeRequest; ++quotaRequest })
</script>

<style scoped>
.user-dashboard :deep(.card) { background: var(--ui-bg); min-width: 0; }
.signal-model-card :deep(.inline-flex.rounded-lg), .signal-model-card :deep(button) { border-radius: var(--radius-pill); }
.signal-model-card :deep(.inline-flex.rounded-lg) { background: var(--ui-bg-muted); }
.signal-model-card :deep(.mb-4.flex) { flex-wrap: wrap; }
</style>
