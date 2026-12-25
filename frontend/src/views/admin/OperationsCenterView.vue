<template>
  <AppLayout>
    <div class="admin-workspace">
      <section v-for="(items, section) in groups" :key="section" class="space-y-3">
        <h2 class="text-sm font-semibold">{{ t(`adminConsole.${section}`) }}</h2>
        <div class="card grid overflow-hidden sm:grid-cols-2 xl:grid-cols-3">
          <RouterLink v-for="[label, path] in items" :key="path" :to="`/admin/${path}`" class="admin-link">
            {{ t(`adminConsole.${label}`) }} <span aria-hidden="true">→</span>
          </RouterLink>
        </div>
      </section>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import AppLayout from '@/components/layout/AppLayout.vue'

const { t } = useI18n()
const app = useAppStore()
const groups = computed(() => ({
  service: [
    ['tickets', 'tickets'], ...(app.cachedPublicSettings?.teams_enabled === false ? [] : [['teams', 'teams']]),
    ['channels', 'channels/operations'], ['plaza', 'model-plaza'], ['compare', 'model-comparison'],
    ['quality', 'quality-check/groups'], ['accounts', 'account-ops'], ['accountChannels', 'account-ops/channels'],
    ['accountRecords', 'account-ops/records'], ['accountRules', 'account-ops/rules'], ['automation', 'ops-automation'],
    ['grants', 'excel-grants'], ['serverless', 'serverless'], ['upstream', 'upstream-monitor']
  ],
  risk: [
    ['guard', 'credential-guard'], ['ipRisk', 'ip-risk'], ['audit', 'ip-audit'], ['penalties', 'security-penalties'],
    ...(app.cachedPublicSettings?.risk_control_enabled === false ? [] : [
      ['records', 'risk-control/records'], ['riskKeys', 'risk-control/keys'], ['riskSettings', 'risk-control/settings']
    ])
  ],
  network: [
    ['traffic', 'traffic'], ['connections', 'connections'], ['captures', 'request-captures'],
    ['captureSettings', 'request-captures/settings'], ['smallCaptures', 'request-captures/small'],
    ['mihomo', 'mihomo'], ['dynamic', 'mihomo/dynamic'], ['kernel', 'mihomo/kernel'], ['nodes', 'mihomo/nodes']
  ],
  configuration: [
    ['theme', 'settings/theme'], ['gateway', 'settings/gateway-ip-notice'],
    ['rotation', 'settings/key-rotation-risk-ack'], ['probe', 'settings/admin-auth-probe']
  ]
}))
</script>
