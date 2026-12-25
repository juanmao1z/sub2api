<template>
  <section class="admin-spending-ranking flex min-w-0 flex-col overflow-hidden rounded-2xl border border-[var(--ui-border)] bg-[var(--ui-bg)]">
    <div class="flex flex-wrap items-center justify-between gap-x-2 border-b border-[var(--ui-border)] px-4">
      <h3 class="py-4 text-sm font-semibold text-[var(--ui-text-highlighted)]">{{ t('admin.dashboard.spendingRankingTitle') }}</h3>
      <span v-if="!loading && !error && rankingItems.length" class="text-xs font-medium tabular-nums text-[var(--ui-text-muted)]" :title="t('admin.dashboard.totalCost')">
        ${{ formatCost(rankingTotalActualCost) }}
      </span>
    </div>
    <div :aria-busy="loading" tabindex="0" class="h-52 flex-auto overflow-auto">
      <div v-if="loading || error || !rankingItems.length" role="status" class="flex h-full items-center justify-center text-sm text-[var(--ui-text-muted)]">
        <LoadingSpinner v-if="loading" />
        <span v-else>{{ t(error ? 'admin.dashboard.failedToLoad' : 'admin.dashboard.noDataAvailable') }}</span>
      </div>
      <table v-else class="w-full whitespace-nowrap text-right text-xs tabular-nums">
        <thead class="sticky top-0 z-10 bg-[var(--ui-bg-muted)] text-[var(--ui-text-muted)]">
          <tr>
            <th scope="col" class="text-left">{{ t('admin.dashboard.spendingRankingUser') }}</th>
            <th scope="col">{{ t('admin.dashboard.spendingRankingRequests') }}</th>
            <th scope="col">{{ t('admin.dashboard.spendingRankingTokens') }}</th>
            <th scope="col">{{ t('admin.dashboard.spendingRankingSpend') }}</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="(item, index) in displayItems" :key="item.isOther ? 'others' : item.user_id"
            class="border-t border-[var(--ui-border)] transition-colors"
            :class="item.isOther ? 'bg-[var(--ui-bg-muted)]' : 'cursor-pointer hover:bg-[var(--ui-bg-muted)]'"
            @click="!item.isOther && emit('ranking-click', item)">
            <th scope="row" class="text-left text-[var(--ui-text-highlighted)]">
              <div class="flex items-center gap-2">
                <span class="w-6 shrink-0 text-[11px] text-[var(--ui-text-muted)]">{{ item.isOther ? 'Σ' : `#${index + 1}` }}</span>
                <span v-if="item.isOther">{{ t('admin.dashboard.spendingRankingOther') }}</span>
                <button v-else type="button" class="block max-w-40 truncate hover:underline" :title="userLabel(item)">{{ userLabel(item) }}</button>
              </div>
            </th>
            <td>{{ toFiniteNumber(item.requests).toLocaleString() }}</td>
            <td :title="toFiniteNumber(item.tokens).toLocaleString()">{{ formatTokens(item.tokens) }}</td>
            <td class="font-medium text-emerald-600 dark:text-emerald-400">${{ formatCost(item.actual_cost) }}</td>
          </tr>
        </tbody>
      </table>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import type { UserSpendingRankingItem } from '@/types'
import { formatCost, formatTokens, toFiniteNumber } from './AdminDashboardMetricsStrip.vue'

const props = defineProps<{
  rankingItems: UserSpendingRankingItem[]
  rankingTotalActualCost: number
  rankingTotalRequests: number
  rankingTotalTokens: number
  loading: boolean
  error: boolean
}>()
const emit = defineEmits<{ 'ranking-click': [item: UserSpendingRankingItem] }>()
const { t } = useI18n()

function userLabel(item: UserSpendingRankingItem) {
  const username = typeof item.username === 'string' && item.username.trim()
  const email = typeof item.email === 'string' && item.email.trim()
  return username || email || `${t('admin.dashboard.spendingRankingUser')} #${item.user_id}`
}

type RankingDisplayItem = UserSpendingRankingItem & { isOther?: boolean }
const displayItems = computed<RankingDisplayItem[]>(() => {
  const items = props.rankingItems
  if (!items.length) return []

  const remainder = (total: number, key: 'actual_cost' | 'requests' | 'tokens') => {
    const ranked = items.reduce((sum, item) => sum + toFiniteNumber(item[key]), 0)
    return Math.max(toFiniteNumber(total) - ranked, 0)
  }
  const actual_cost = remainder(props.rankingTotalActualCost, 'actual_cost')
  const requests = remainder(props.rankingTotalRequests, 'requests')
  const tokens = remainder(props.rankingTotalTokens, 'tokens')
  if (actual_cost <= 0.000001 && !requests && !tokens) return items
  return [...items, { user_id: 0, username: '', email: '', actual_cost, requests, tokens, isOther: true }]
})
</script>

<style scoped>
th, td { padding: 0.625rem 0.5rem; }
th { font-weight: 500; }
th:first-child { padding-left: 1rem; }
:is(th, td):last-child { padding-right: 1rem; }
</style>
