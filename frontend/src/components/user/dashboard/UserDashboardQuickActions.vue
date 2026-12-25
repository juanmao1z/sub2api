<template>
  <nav class="quick-actions" :aria-label="t('dashboard.quickActions')">
    <RouterLink to="/keys?create=1"><Icon name="key" />{{ t('dashboard.createApiKey') }}</RouterLink>
    <RouterLink to="/usage"><Icon name="chart" />{{ t('dashboard.viewUsage') }}</RouterLink>
    <RouterLink class="connection" to="/docs?page=agent-setup"><Icon name="link" />{{ t('shell.connection') }}</RouterLink>
    <a href="/canvas/"><Icon name="grid" />{{ t('shell.canvas') }}</a>
    <RouterLink v-if="!auth.isSimpleMode" to="/redeem"><Icon name="gift" />{{ t('dashboard.redeemCode') }}</RouterLink>
    <RouterLink v-if="!auth.isSimpleMode && canUseBatchImage" to="/batch-image">
      <Icon name="sparkles" />{{ t('dashboard.batchImageAgent') }}
    </RouterLink>
  </nav>
</template>

<script setup lang="ts">
import { onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import { useBatchImageAccess } from '@/composables/useBatchImageAccess'
import { useAuthStore } from '@/stores/auth'

const auth = useAuthStore()
const { t } = useI18n()
const { canUseBatchImage, refreshBatchImageAccess } = useBatchImageAccess()
onMounted(() => { if (!auth.isSimpleMode) void refreshBatchImageAccess() })
</script>

<style scoped>
.quick-actions { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 12px; }
a {
  display: flex; align-items: center; gap: 10px; padding: 12px;
  color: var(--ui-text-highlighted); background: var(--ui-bg); border: 1px solid var(--ui-border);
  border-radius: var(--radius-card); font-size: 14px; font-weight: 500; overflow-wrap: anywhere;
  transition: background-color var(--motion-dur-fast), border-color var(--motion-dur-fast);
}
a :deep(svg) { width: 32px; height: 32px; padding: 8px; flex: none; border-radius: var(--radius-pill); background: var(--ui-bg-elevated); }
a.connection { background: color-mix(in oklab, var(--ui-primary) 6%, var(--ui-bg)); border-color: color-mix(in oklab, var(--ui-primary) 35%, transparent); }
a:hover { background: var(--ui-bg-elevated); border-color: var(--ui-border-accented); }
a:focus-visible { outline: 2px solid var(--ui-primary); outline-offset: 2px; }
@media (min-width: 1024px) { .quick-actions { grid-template-columns: none; grid-auto-flow: column; grid-auto-columns: minmax(0, 1fr); } }
</style>
