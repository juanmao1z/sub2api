<template>
  <section class="admin-model-distribution flex min-w-0 flex-col overflow-hidden rounded-2xl border border-[var(--ui-border)] bg-[var(--ui-bg)]">
    <div class="flex flex-wrap items-center justify-between gap-x-2 border-b border-[var(--ui-border)] px-4">
      <h3 class="py-4 text-sm font-semibold text-[var(--ui-text-highlighted)]">{{ t('admin.dashboard.modelDistribution') }}</h3>
      <div role="tablist" :aria-label="t('admin.dashboard.modelDistribution')" class="distribution-tabs relative grid grid-cols-2 self-stretch" :class="{ 'by-cost': metric === 'actual_cost' }">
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
      <div v-if="loading || !sortedRows.length" role="status" class="flex h-full items-center justify-center text-sm text-[var(--ui-text-muted)]">
        <LoadingSpinner v-if="loading" />
        <span v-else>{{ t('admin.dashboard.noDataAvailable') }}</span>
      </div>
      <table v-else class="w-full whitespace-nowrap text-right text-xs tabular-nums">
        <thead class="sticky top-0 z-10 bg-[var(--ui-bg-muted)] text-[var(--ui-text-muted)]">
          <tr>
            <th scope="col" class="text-left">{{ t('admin.dashboard.model') }}</th>
            <th scope="col">{{ t('admin.dashboard.requests') }}</th>
            <th scope="col" :aria-sort="metric === 'tokens' ? 'descending' : undefined">{{ t('admin.dashboard.tokens') }}</th>
            <th scope="col" :aria-sort="metric === 'actual_cost' ? 'descending' : undefined">{{ t('admin.dashboard.actual') }}</th>
            <th v-if="showAccountCost" scope="col">{{ t('admin.dashboard.accountCost') }}</th>
            <th scope="col">{{ t('admin.dashboard.standard') }}</th>
          </tr>
        </thead>
        <tbody>
          <template v-for="row in sortedRows" :key="row.model">
            <tr class="cursor-pointer border-t border-[var(--ui-border)] transition-colors hover:bg-[var(--ui-bg-muted)]"
              @click="toggleBreakdown(row.model)">
              <th scope="row" class="text-left text-[var(--ui-text-highlighted)]">
                <button type="button" :title="row.model" :aria-expanded="expandedModel === row.model"
                  class="flex max-w-40 items-center gap-1 hover:underline">
                  <Icon name="chevronRight" size="sm" aria-hidden="true" class="shrink-0 text-[var(--ui-text-muted)]" :class="{ 'rotate-90': expandedModel === row.model }" />
                  <span class="truncate">{{ row.model || '—' }}</span>
                </button>
              </th>
              <td>{{ row.requests.toLocaleString() }}</td>
              <td :title="row.total_tokens.toLocaleString()">{{ formatCompactNumber(row.total_tokens) }}</td>
              <td class="font-medium text-emerald-600 dark:text-emerald-400">${{ row.actual_cost.toFixed(4) }}</td>
              <td v-if="showAccountCost">${{ row.account_cost.toFixed(4) }}</td>
              <td class="text-[var(--ui-text-muted)]">${{ row.cost.toFixed(4) }}</td>
            </tr>
            <tr v-if="expandedModel === row.model" class="border-t border-[var(--ui-border)]">
              <td class="breakdown text-left" :colspan="showAccountCost ? 6 : 5">
                <p v-if="breakdownError" role="status" class="py-3 text-center text-[var(--ui-text-muted)]">{{ t('admin.dashboard.failedToLoad') }}</p>
                <UserBreakdownSubTable v-else :items="breakdownItems" :loading="breakdownLoading" :show-account-cost="showAccountCost" />
              </td>
            </tr>
          </template>
        </tbody>
      </table>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, ref, useId, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { getUserBreakdown } from '@/api/admin/dashboard'
import UserBreakdownSubTable from '@/components/charts/UserBreakdownSubTable.vue'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import Icon from '@/components/icons/Icon.vue'
import type { ModelStat, UserBreakdownItem } from '@/types'
import { formatCompactNumber } from '@/utils/format'
import { toFiniteNumber } from './AdminDashboardMetricsStrip.vue'

const props = withDefaults(defineProps<{
  modelStats: ModelStat[]
  startDate: string
  endDate: string
  loading?: boolean
  showAccountCost?: boolean
}>(), { loading: false, showAccountCost: true })

const { t } = useI18n()
const id = useId()
const tabs = ['tokens', 'actual_cost'] as const
type Metric = typeof tabs[number]
const metric = ref<Metric>('tokens')

function focusMetric(tab: Metric) {
  metric.value = tab
  document.getElementById(`${id}-${tab}`)?.focus()
}

function normalizeUsage<T extends ModelStat | UserBreakdownItem>(row: T) {
  return {
    ...row,
    requests: toFiniteNumber(row.requests),
    total_tokens: toFiniteNumber(row.total_tokens),
    actual_cost: toFiniteNumber(row.actual_cost),
    account_cost: toFiniteNumber(row.account_cost),
    cost: toFiniteNumber(row.cost)
  }
}

const sortedRows = computed(() => {
  const key = metric.value === 'tokens' ? 'total_tokens' : 'actual_cost'
  return props.modelStats.map(normalizeUsage).sort((a, b) => b[key] - a[key])
})

const expandedModel = ref<string | null>(null)
const breakdownItems = ref<UserBreakdownItem[]>([])
const breakdownLoading = ref(false)
const breakdownError = ref(false)
let breakdownSeq = 0

function closeBreakdown() {
  ++breakdownSeq
  expandedModel.value = null
  breakdownItems.value = []
  breakdownLoading.value = false
  breakdownError.value = false
}

watch(() => [props.startDate, props.endDate, props.loading, props.modelStats], closeBreakdown)

async function toggleBreakdown(model: string) {
  const wasOpen = expandedModel.value === model
  closeBreakdown()
  if (wasOpen) return

  const seq = breakdownSeq
  expandedModel.value = model
  breakdownLoading.value = true
  try {
    const response = await getUserBreakdown({
      start_date: props.startDate,
      end_date: props.endDate,
      model,
      model_source: 'requested'
    })
    if (seq !== breakdownSeq) return
    if (Array.isArray(response?.users)) {
      breakdownItems.value = response.users.filter(user => Number.isSafeInteger(user?.user_id)).map(normalizeUsage)
    }
  } catch {
    if (seq === breakdownSeq) breakdownError.value = true
  } finally {
    if (seq === breakdownSeq) breakdownLoading.value = false
  }
}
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
td.breakdown { padding: 0; }
.breakdown :deep(td + td) { padding-inline: 0.5rem; }
.breakdown :deep(td:last-child) { padding-right: 1rem; }
@media (prefers-reduced-motion: reduce) {
  .distribution-tabs::after { transition: none; }
}
</style>
