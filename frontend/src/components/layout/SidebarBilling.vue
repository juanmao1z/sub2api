<template>
  <section class="billing" :aria-label="t('shell.billing')">
    <dl class="space-y-1.5" aria-live="polite" :aria-busy="dashboard.loading">
      <div class="flex items-center justify-between gap-2">
        <dt>{{ t('common.balance') }}</dt>
        <dd class="text-base font-semibold">{{ money(auth.user?.balance) }}</dd>
      </div>
      <div class="flex items-center justify-between gap-2">
        <dt>{{ t('shell.spent') }}</dt>
        <dd class="flex items-center gap-1">
          {{ money(dashboard.stats?.today_actual_cost) }}
          <button v-if="dashboard.error" type="button" :aria-label="t('shell.retry')" @click="dashboard.refresh()">
            <Icon name="refresh" size="sm" />
          </button>
        </dd>
      </div>
    </dl>
    <div class="mt-3 flex gap-2">
      <router-link v-if="purchaseLabel" class="primary" to="/purchase" @click="emit('navigate')">
        {{ purchaseLabel }}
      </router-link>
      <router-link to="/usage" @click="emit('navigate')">{{ t('shell.usage') }}</router-link>
    </div>
  </section>
</template>

<script setup lang="ts">
import { watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '@/stores/auth'
import { useDashboardStatsStore } from '@/stores/dashboardStats'
import Icon from '@/components/icons/Icon.vue'

defineProps<{ purchaseLabel?: string }>()
const emit = defineEmits<{ navigate: [] }>()
const { t } = useI18n()
const auth = useAuthStore()
const dashboard = useDashboardStatsStore()
watch(() => auth.user?.id, () => void dashboard.fetchStats(), { immediate: true })

function money(value?: number) {
  return value != null && Number.isFinite(value) ? `$${value.toFixed(4)}` : '—'
}
</script>

<style scoped>
.billing {
  margin-bottom: 1rem;
  padding: 12px;
  background: var(--ui-bg);
  border: 1px solid var(--ui-border);
  border-radius: var(--radius-card);
  font-size: 0.8125rem;
  color: var(--ui-text-muted);
}
dd {
  color: var(--ui-text-highlighted);
  font-variant-numeric: tabular-nums;
  overflow-wrap: anywhere;
}
a {
  flex: 1;
  display: grid;
  place-items: center;
  min-height: 32px;
  color: var(--ui-text-highlighted);
  font-weight: 500;
  border: 1px solid var(--ui-border-accented);
  border-radius: var(--radius-chip);
  transition: background-color var(--motion-dur-fast);
}
a:hover { background: var(--ui-bg-muted); }
a.primary {
  color: var(--signal-on-accent);
  background: var(--signal-command);
  border-color: transparent;
}
a.primary:hover { background: var(--signal-command-hover); }
@media (pointer: coarse) {
  a, button { min-height: 44px; }
}
</style>
