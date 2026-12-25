<template>
  <details class="card tabular-nums">
    <summary class="cursor-pointer px-4 py-3 text-sm font-semibold">{{ t('dashboard.recentUsage') }}</summary>
    <div class="p-4 pt-0">
      <div v-if="loading" class="flex items-center justify-center py-12"><LoadingSpinner /></div>
      <EmptyState v-else-if="!data.length" :title="t('dashboard.noUsageRecords')" :description="t('dashboard.startUsingApi')" />
      <template v-else>
        <div class="divide-y divide-[var(--ui-border)]">
          <div v-for="log in data" :key="log.id" class="flex flex-wrap items-center justify-between gap-2 py-3">
            <div class="min-w-0 [overflow-wrap:anywhere]">
              <p class="text-sm font-medium">{{ log.model }}</p>
              <p class="text-xs text-[var(--ui-text-muted)]">{{ formatDateTime(log.created_at) }}</p>
            </div>
            <div class="text-right text-xs text-[var(--ui-text-muted)]">
              <p class="text-sm">
                <span class="font-semibold text-[var(--ui-success)]" :title="t('dashboard.actual')">${{ formatCostFixed(log.actual_cost) }}</span>
                <span :title="t('dashboard.standard')"> / ${{ formatCostFixed(log.total_cost) }}</span>
              </p>
              {{ (log.input_tokens + log.output_tokens).toLocaleString() }} {{ t('dashboard.tokens') }}
            </div>
          </div>
        </div>
        <RouterLink to="/usage" class="flex items-center justify-center gap-2 pt-3 text-sm font-medium">
          {{ t('dashboard.viewAllUsage') }}<Icon name="arrowRight" size="sm" />
        </RouterLink>
      </template>
    </div>
  </details>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import Icon from '@/components/icons/Icon.vue'
import { formatDateTime, formatCostFixed } from '@/utils/format'
import type { UsageLog } from '@/types'

defineProps<{ data: UsageLog[]; loading: boolean }>()
const { t } = useI18n()
</script>
