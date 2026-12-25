<template>
  <dl class="signal-usage-metrics grid grid-cols-2 gap-3 tabular-nums sm:gap-4 lg:grid-cols-4">
    <div>
      <dt>{{ t('usage.totalRequests') }}</dt>
      <dd>{{ stats.total_requests?.toLocaleString() ?? '—' }}</dd>
      <dd>{{ t('usage.inSelectedRange') }}</dd>
    </div>
    <div>
      <dt>{{ t('usage.totalTokens') }}</dt>
      <dd :title="stats.total_tokens?.toLocaleString()">{{ formatCompactNumber(stats.total_tokens) }}</dd>
      <dd class="flex flex-wrap items-center gap-x-1">
        <span>{{ t('usage.in') }} {{ formatCompactNumber(stats.total_input_tokens) }}</span>
        <span>/</span>
        <span>{{ t('usage.out') }} {{ formatCompactNumber(stats.total_output_tokens) }}</span>
        <span>/</span>
        <span>{{ t('usage.cacheTotal') }} {{ formatCompactNumber(stats.total_cache_tokens) }}</span>
        <HelpTooltip width-class="w-56" trigger="click">
          <template #trigger>
            <button type="button" class="inline-flex items-center hover:text-[var(--ui-text-highlighted)]" :aria-label="t('usage.cacheBreakdown')">
              <Icon name="infoCircle" size="sm" />
            </button>
          </template>
          <span class="mb-2 block font-medium">{{ t('usage.cacheBreakdown') }}</span>
          <span class="flex justify-between gap-3">
            <span>{{ t('usage.cacheCreationTokensLabel') }}</span>
            <span>{{ (stats.total_cache_creation_tokens ?? 0).toLocaleString() }}</span>
          </span>
          <span class="mt-1 flex justify-between gap-3">
            <span>{{ t('usage.cacheReadTokensLabel') }}</span>
            <span>{{ (stats.total_cache_read_tokens ?? 0).toLocaleString() }}</span>
          </span>
        </HelpTooltip>
      </dd>
    </div>
    <div>
      <dt>{{ t('usage.totalCost') }}</dt>
      <dd>${{ stats.total_actual_cost.toFixed(4) }}</dd>
      <dd>{{ t('usage.standardCost') }} <s>${{ (stats.total_cost ?? 0).toFixed(4) }}</s></dd>
    </div>
    <div>
      <dt>{{ t('usage.avgDuration') }}</dt>
      <dd>{{ duration }}</dd>
      <dd>{{ t('usage.perRequest') }}</dd>
    </div>
  </dl>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import HelpTooltip from '@/components/common/HelpTooltip.vue'
import Icon from '@/components/icons/Icon.vue'
import type { UsageStatsResponse } from '@/types'
import { formatCompactNumber } from '@/utils/format'

const props = defineProps<{ stats: UsageStatsResponse }>()
const { t } = useI18n()
const duration = computed(() => {
  const ms = props.stats.average_duration_ms
  if (ms == null) return '—'
  return ms < 1000 ? `${ms.toFixed(0)}ms` : `${(ms / 1000).toFixed(2)}s`
})
</script>

<style scoped>
.signal-usage-metrics > div {
  @apply min-w-0 rounded-2xl border border-[var(--ui-border)] bg-[var(--ui-bg)] p-4 sm:p-5;
  overflow-wrap: anywhere;
}
dt, dd:last-child { @apply text-xs text-[var(--ui-text-muted)]; }
dt { font-weight: 500; }
dd:first-of-type { @apply my-1 text-lg font-bold tracking-tight text-[var(--ui-text-highlighted)] sm:text-xl; }
</style>
