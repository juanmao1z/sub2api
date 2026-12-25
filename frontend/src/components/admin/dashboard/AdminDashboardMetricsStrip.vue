<template>
  <dl class="signal-admin-metrics grid grid-cols-2 gap-3 tabular-nums sm:gap-4 lg:grid-cols-4">
    <div>
      <dt>{{ t('admin.dashboard.apiKeys') }}</dt>
      <dd>{{ formatNumber(stats.total_api_keys) }}</dd>
      <dd>{{ formatNumber(stats.active_api_keys) }} {{ t('common.active') }}</dd>
    </div>
    <div>
      <dt>{{ t('admin.dashboard.accounts') }}</dt>
      <dd>{{ formatNumber(stats.total_accounts) }}</dd>
      <dd class="flex flex-wrap gap-x-2">
        <span>{{ formatNumber(stats.normal_accounts) }} {{ t('common.active') }}</span>
        <span v-if="toFiniteNumber(stats.error_accounts) > 0" class="text-red-600 dark:text-red-400">
          {{ formatNumber(stats.error_accounts) }} {{ t('common.error') }}
        </span>
      </dd>
    </div>
    <div>
      <dt>{{ t('admin.dashboard.todayRequests') }}</dt>
      <dd>{{ formatNumber(stats.today_requests) }}</dd>
      <dd>{{ t('common.total') }}: {{ formatNumber(stats.total_requests) }}</dd>
    </div>
    <div>
      <dt>{{ t('admin.dashboard.users') }}</dt>
      <dd>+{{ formatNumber(stats.today_new_users ?? 0) }}</dd>
      <dd>{{ t('common.total') }}: {{ formatNumber(stats.total_users) }}</dd>
    </div>
    <div>
      <dt>{{ t('admin.dashboard.todayTokens') }}</dt>
      <dd>{{ formatTokens(stats.today_tokens) }}</dd>
      <dd>
        <span :title="t('admin.dashboard.actual')">${{ formatCost(stats.today_actual_cost) }}</span> ·
        <span :title="t('admin.dashboard.accountCost')">${{ formatCost(stats.today_account_cost) }}</span> ·
        <s :title="t('admin.dashboard.standard')">${{ formatCost(stats.today_cost) }}</s>
      </dd>
    </div>
    <div>
      <dt>{{ t('admin.dashboard.totalTokens') }}</dt>
      <dd>{{ formatTokens(stats.total_tokens) }}</dd>
      <dd>
        <span :title="t('admin.dashboard.actual')">${{ formatCost(stats.total_actual_cost) }}</span> ·
        <span :title="t('admin.dashboard.accountCost')">${{ formatCost(stats.total_account_cost) }}</span> ·
        <s :title="t('admin.dashboard.standard')">${{ formatCost(stats.total_cost) }}</s>
      </dd>
    </div>
    <div>
      <dt>{{ t('admin.dashboard.performance') }}</dt>
      <dd>{{ formatTokens(stats.rpm) }} RPM</dd>
      <dd>{{ formatTokens(stats.tpm) }} TPM</dd>
    </div>
    <div>
      <dt>{{ t('admin.dashboard.avgResponse') }}</dt>
      <dd>{{ formatDuration(stats.average_duration_ms) }}</dd>
      <dd>{{ formatNumber(stats.active_users) }} {{ t('admin.dashboard.activeUsers') }}</dd>
    </div>
  </dl>
</template>

<script lang="ts">
// Keep the same numeric precision in the dashboard's cards, rankings and chart ticks.
export function toFiniteNumber(value: unknown): number {
  const n = typeof value === 'string' ? Number(value) : value
  return typeof n === 'number' && Number.isFinite(n) ? n : 0
}

export function formatTokens(value: number): string {
  const n = toFiniteNumber(value)
  if (n >= 1e9) return (n / 1e9).toFixed(2) + 'B'
  if (n >= 1e6) return (n / 1e6).toFixed(2) + 'M'
  if (n >= 1e3) return (n / 1e3).toFixed(2) + 'K'
  return n.toLocaleString()
}

export function formatCost(value: number | undefined): string {
  const n = toFiniteNumber(value)
  if (n >= 1000) return (n / 1000).toFixed(2) + 'K'
  if (n >= 1) return n.toFixed(2)
  return n.toFixed(n >= 0.01 ? 3 : 4)
}
</script>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import type { DashboardStats } from '@/types'

defineProps<{ stats: DashboardStats }>()
const { t } = useI18n()

function formatNumber(value: number): string {
  return toFiniteNumber(value).toLocaleString()
}

function formatDuration(ms: number): string {
  if (!Number.isFinite(ms)) return '—'
  return ms < 1000 ? Math.round(ms) + 'ms' : (ms / 1000).toFixed(2) + 's'
}
</script>

<style scoped>
.signal-admin-metrics > div {
  @apply min-w-0 rounded-2xl border border-[var(--ui-border)] bg-[var(--ui-bg)] p-4 sm:p-5;
  overflow-wrap: anywhere;
}
dt, dd:last-child { @apply text-xs text-[var(--ui-text-muted)]; }
dt { font-weight: 500; }
dd:first-of-type { @apply my-1 text-lg font-bold tracking-tight text-[var(--ui-text-highlighted)] sm:text-xl; }
</style>
