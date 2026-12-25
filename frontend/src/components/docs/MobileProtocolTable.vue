<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import { mobileApps, mobileEndpoint, guideLink, protocols } from '@/features/docs/agents'
import { useClipboard } from '@/composables/useClipboard'

defineProps<{ origin: string }>()
const { t } = useI18n()
const { copyToClipboard } = useClipboard()
</script>

<template>
  <section id="mobile-protocols">
    <h2>{{ t('docsAgent.matrix') }}</h2>
    <p>{{ t('docsAgent.geminiHint') }}</p>
    <table :aria-label="t('docsAgent.matrix')" data-testid="mobile-base-url-matrix">
      <thead><tr><th scope="col">{{ t('docsAgent.client') }}</th><th v-for="id in protocols" :key="id" scope="col">{{ t(`docsAgent.${id}`) }}</th></tr></thead>
      <tbody>
        <tr v-for="app in mobileApps" :key="app.id">
          <th scope="row"><RouterLink :to="guideLink('mobile', app.id)">{{ app.name }}</RouterLink><small>{{ app.os }}</small></th>
          <td v-for="id in protocols" :key="id">
            <small>{{ t(`docsAgent.${id}`) }}</small>
            <div>
              <code>{{ mobileEndpoint(origin, app.id, id) }}</code>
              <button type="button" :aria-label="`${t('docsAgent.copy')} ${app.name} ${t(`docsAgent.${id}`)}`" @click="copyToClipboard(mobileEndpoint(origin, app.id, id))">
                <Icon name="copy" size="sm" />
              </button>
            </div>
          </td>
        </tr>
      </tbody>
    </table>
    <p>{{ t('docsAgent.warning') }}</p>
  </section>
</template>

<style scoped>
p { line-height: 1.7; color: var(--ui-text-muted); }
table { margin-block: 18px; width: 100%; border: 1px solid var(--ui-border); border-radius: var(--radius-card); border-spacing: 0; border-collapse: separate; overflow: hidden; table-layout: fixed; font-size: 14px; }
td, th { padding: 16px; text-align: left; overflow-wrap: anywhere; }
thead { background: var(--ui-bg-muted); }
th { font-weight: 550; color: var(--ui-text-highlighted); }
th a:hover { text-decoration: underline; }
tbody tr > * { border-top: 1px solid var(--ui-border); }
td div { display: flex; gap: 4px; align-items: center; justify-content: space-between; }
small { color: var(--ui-text-muted); font-weight: 400; display: block; margin-top: 5px; font-size: 12px; }
td small { display: none; }
code { font-size: 13px; min-width: 0; }
button { flex: none; display: grid; place-items: center; width: 32px; height: 32px; border-radius: var(--radius-chip); }
button:hover { background: var(--ui-bg-elevated); }
@media (max-width: 767px) {
  table, tbody, tr, th, td, td small { display: block; }
  thead { display: none; }
  tbody tr { padding: 16px; }
  tbody tr + tr { border-top: 1px solid var(--ui-border); }
  tbody tr > * { border: none; }
  th { padding: 0 0 4px; font-size: 16px; }
  td { padding: 8px 8px 8px 14px; background: var(--ui-bg-muted); border-radius: var(--radius-control); margin-top: 10px; }
  button { width: 40px; height: 40px; }
}
</style>
