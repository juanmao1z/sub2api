<template>
  <section class="usage-distribution flex min-w-0 flex-col overflow-hidden rounded-2xl border border-[var(--ui-border)] bg-[var(--ui-bg)]">
    <div class="flex flex-wrap items-center justify-between gap-x-2 border-b border-[var(--ui-border)] px-4">
      <h3 class="py-4 text-sm font-semibold text-[var(--ui-text-highlighted)]">{{ title }}</h3>
      <div role="tablist" :aria-label="title" class="distribution-tabs relative grid grid-cols-2 self-stretch" :class="{ 'by-cost': metric === 'actual_cost' }">
        <button
          v-for="tab in tabs" :id="`${id}-${tab}`" :key="tab" type="button" role="tab"
          :aria-controls="id" :aria-selected="metric === tab" :tabindex="metric === tab ? 0 : -1"
          class="whitespace-nowrap px-1 py-3 text-xs font-medium text-[var(--ui-text-muted)] transition-colors hover:text-[var(--ui-text-highlighted)] aria-selected:text-[var(--ui-text-highlighted)]"
          @click="metric = tab"
          @keydown.left.prevent="focusMetric(tab === 'tokens' ? 'actual_cost' : 'tokens')"
          @keydown.right.prevent="focusMetric(tab === 'tokens' ? 'actual_cost' : 'tokens')"
          @keydown.home.prevent="focusMetric('tokens')" @keydown.end.prevent="focusMetric('actual_cost')"
        >
          {{ t(tab === 'tokens' ? 'admin.dashboard.metricTokens' : 'admin.dashboard.metricActualCost') }}
        </button>
      </div>
    </div>
    <div :id="id" role="tabpanel" :aria-labelledby="`${id}-${metric}`" :aria-busy="loading" tabindex="0" class="h-52 flex-auto overflow-auto">
      <div v-if="loading || !rows.length" role="status" class="flex h-full items-center justify-center text-sm text-[var(--ui-text-muted)]">
        <LoadingSpinner v-if="loading" />
        <span v-else>{{ t('dashboard.noDataAvailable') }}</span>
      </div>
      <table v-else class="w-full whitespace-nowrap text-right text-xs tabular-nums">
        <thead class="sticky top-0 z-10 bg-[var(--ui-bg-muted)] text-[var(--ui-text-muted)]">
          <tr>
            <th scope="col" class="text-left">{{ t('common.name') }}</th>
            <th scope="col">{{ t('dashboard.requests') }}</th>
            <th scope="col" :aria-sort="metric === 'tokens' ? 'descending' : undefined">{{ t('dashboard.tokens') }}</th>
            <th scope="col" :aria-sort="metric === 'actual_cost' ? 'descending' : undefined">{{ t('usage.actualCost') }}</th>
            <th scope="col">{{ t('usage.standardCost') }}</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="row in sortedRows" :key="row.filter ?? row.name"
            class="border-t border-[var(--ui-border)] transition-colors hover:bg-[var(--ui-bg-muted)]"
            :class="{ 'cursor-pointer': row.filter != null }"
            @click="row.filter != null && emit('select', row.filter)">
            <th scope="row" class="text-left text-[var(--ui-text-highlighted)]">
              <button v-if="row.filter != null" type="button" :title="row.name" class="block max-w-40 truncate hover:underline">{{ row.name }}</button>
              <span v-else class="block max-w-40 truncate" :title="row.name">{{ row.name }}</span>
            </th>
            <td>{{ row.requests.toLocaleString() }}</td>
            <td :title="row.total_tokens.toLocaleString()">{{ formatCompactNumber(row.total_tokens) }}</td>
            <td class="font-medium text-emerald-600 dark:text-emerald-400">${{ row.actual_cost.toFixed(4) }}</td>
            <td class="text-[var(--ui-text-muted)]">${{ row.cost.toFixed(4) }}</td>
          </tr>
        </tbody>
      </table>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, ref, useId } from 'vue'
import { useI18n } from 'vue-i18n'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import { formatCompactNumber } from '@/utils/format'
import type { EndpointStat, GroupStat, ModelStat } from '@/types'

const props = defineProps<{
  title: string
  rows: (ModelStat | GroupStat | EndpointStat)[]
  loading: boolean
}>()
const emit = defineEmits<{ select: [value: string | number] }>()
const { t } = useI18n()
const id = useId()
const tabs = ['tokens', 'actual_cost'] as const
type Metric = typeof tabs[number]
const metric = ref<Metric>('tokens')

function focusMetric(tab: Metric) {
  metric.value = tab
  document.getElementById(`${id}-${tab}`)?.focus()
}

const sortedRows = computed(() => {
  const key = metric.value === 'tokens' ? 'total_tokens' : 'actual_cost'
  return props.rows.map(row => {
    if ('model' in row) return { ...row, name: row.model || '—', filter: row.model || null }
    if ('group_id' in row) return { ...row, name: row.group_name || t('dashboard.noGroup'), filter: row.group_id || null }
    return { ...row, name: row.endpoint || '—', filter: null }
  }).sort((a, b) => b[key] - a[key])
})
</script>

<style scoped>
.distribution-tabs::after {
  content: '';
  position: absolute;
  inset: auto 0 -1px;
  height: 2px;
  width: 50%;
  border-radius: var(--radius-pill);
  background: var(--ui-primary);
  transition: transform var(--motion-dur-base) var(--motion-ease-out);
}
.distribution-tabs.by-cost::after { transform: translateX(100%); }
th, td { padding: 0.625rem 0.5rem; }
th { font-weight: 500; }
th:first-child { padding-left: 1rem; }
:is(th, td):last-child { padding-right: 1rem; }
@media (prefers-reduced-motion: reduce) {
  .distribution-tabs::after { transition: none; }
}
</style>
