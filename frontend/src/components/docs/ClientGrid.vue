<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import PlatformIcon from '@/components/common/PlatformIcon.vue'
import { agentFilters, agentsFor, guideLink, mobileApps, type AgentFilter } from '@/features/docs/agents'

const props = defineProps<{ mobile: boolean; current?: string }>()
const { t } = useI18n()
const filter = ref<AgentFilter>('all')
watch(() => [props.mobile, props.current], () => { filter.value = 'all' })
const cards = computed(() => {
  const apps = props.mobile ? mobileApps : agentsFor(filter.value)
  return apps.filter(item => item.id !== props.current)
})
</script>

<template>
  <section :id="current ? 'other-agents' : mobile ? 'mobile-apps' : 'pick-your-agent'" class="client-picker">
    <h2>{{ t(current ? (mobile ? 'docsAgent.otherMobile' : 'docsAgent.other') : mobile ? 'docsAgent.pickMobile' : 'docsAgent.pick') }}</h2>
    <div v-if="!mobile && !current" class="filters">
      <button v-for="id in agentFilters" :key="id" type="button" :data-testid="`agent-filter-${id}`" :aria-pressed="filter === id" @click="filter = id">
        {{ t(`docsAgent.filters.${id}`) }}<small>{{ agentsFor(id).length }}</small>
      </button>
    </div>
    <div class="client-grid" :class="{ phone: mobile }" data-testid="agent-card-grid">
      <RouterLink
        v-for="item in cards" :key="item.id" :to="guideLink(mobile ? 'mobile' : 'desktop', item.id)" :data-testid="`agent-card-${item.id}`"
        class="agent-card-interactive signal-tactile"
      >
        <div class="card-heading">
          <span class="mark"><PlatformIcon v-if="'ccs' in item && item.ccs" :platform="item.ccs.platform" size="lg" /><template v-else>{{ item.name[0] }}</template></span>
          <div><h3>{{ item.name }}</h3><small>{{ 'os' in item ? item.os : item.vendor }}</small></div>
          <span v-if="item.id === 'chatbox' || item.id === 'claude-code'" class="recommend">{{ t('docsAgent.recommended') }}</span>
        </div>
        <p>{{ t(`docsAgent.clients.${item.id}`) }}</p>
        <small>{{ 'os' in item ? t(`docsAgent.paths.${item.id}`) : item.protocol }}</small>
        <span class="open">{{ t('docsAgent.details') }}<Icon class="signal-arrow" name="arrowRight" size="sm" /></span>
      </RouterLink>
    </div>
  </section>
</template>

<style scoped>
.filters, .filters button, .card-heading, .open { display: flex; align-items: center; gap: 8px; }
.filters { gap: 6px; flex-wrap: wrap; margin-bottom: 20px; }
.filters button { padding: 7px 12px; border-radius: var(--radius-pill); border: 1px solid var(--ui-border); font-size: 13px; }
.filters button:hover { background: var(--ui-bg-muted); }
.filters button[aria-pressed=true] { color: var(--signal-on-accent); background: var(--ui-primary); border-color: var(--ui-primary); }
.filters small { font-size: 11px; font-variant-numeric: tabular-nums; opacity: .76; }
.client-grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(min(100%, 300px), 1fr)); gap: 16px; }
.client-grid.phone { grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 20px; }
.agent-card-interactive { display: flex; flex-direction: column; gap: 14px; min-width: 0; padding: 22px; background: var(--ui-bg); border-radius: var(--radius-card); border: 1px solid var(--ui-border); transition: transform .16s var(--motion-ease-out), border-color .15s, box-shadow .16s; }
.agent-card-interactive:hover { border-color: var(--ui-border-accented); box-shadow: var(--app-shadow-card); }
.phone .agent-card-interactive { min-height: 256px; }
.card-heading { gap: 12px; }
.mark { display: grid; place-items: center; flex-shrink: 0; height: 44px; width: 44px; border-radius: var(--radius-control); color: var(--ui-text-highlighted); font-weight: 600; font-size: 19px; background: var(--ui-bg-muted); }
h3 { color: var(--ui-text-highlighted); font-size: 17px; font-weight: 600; letter-spacing: -.015em; }
.recommend { margin-left: auto; padding: 4px 8px; border-radius: var(--radius-pill); background: var(--ui-bg-muted); color: var(--ui-text); font-size: 11px; white-space: nowrap; }
.agent-card-interactive small { font-size: 13px; line-height: 1.65; color: var(--ui-text-muted); }
p { font-size: 14px; line-height: 1.8; }
.open { font-weight: 500; margin-top: auto; }
@media (max-width: 767px) {
  .client-grid.phone { grid-template-columns: minmax(0, 1fr); gap: 16px; }
  .agent-card-interactive { padding: 18px; }
}
@media (prefers-reduced-motion: reduce) { .signal-tactile:hover .signal-arrow { transform: none; } }
</style>
