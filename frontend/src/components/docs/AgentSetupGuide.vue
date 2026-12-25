<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { useAppStore } from '@/stores/app'
import { useClipboard } from '@/composables/useClipboard'
import { guideLink, mobileEndpoint, protocols, type Protocol, type Device, type resolveGuide } from '@/features/docs/agents'
import Icon from '@/components/icons/Icon.vue'
import ClientGrid from './ClientGrid.vue'
import CcSwitchSimulator from './CcSwitchSimulator.vue'
import DesktopImport from './DesktopImport.vue'
import DocsKeyBar from './DocsKeyBar.vue'
import MobileProtocolTable from './MobileProtocolTable.vue'

const props = defineProps<{ guide: ReturnType<typeof resolveGuide>; origin: string; siteName: string }>()
const emit = defineEmits<{ toc: [sections: Array<{ id: string; title: string }>] }>()
const { t, locale } = useI18n()
const auth = useAuthStore()
const appStore = useAppStore()
const router = useRouter()
const { copyToClipboard } = useClipboard()
const devices: Device[] = ['desktop', 'mobile']
const device = computed(() => props.guide.mobile ? 'mobile' : 'desktop')
const current = computed(() => props.guide.app || props.guide.agent)
const step = ref(0)
const protocol = ref<Protocol>('chat')
const steps = computed(() => props.guide.mobile ? ['key', 'app', 'chat'] : ['install', 'key', 'import', 'activate'])
const topics = computed(() => props.guide.mobile ? ['ios', 'network', 'gemini', 'path', 'key', 'safety'] : ['install', 'link', 'key', 'models', 'shell', 'safety'])
const login = computed(() => ({ path: '/login', query: { redirect: router.resolve(guideLink(device.value, current.value?.id)).fullPath } }))
const download = computed(() => `https://ccswitch.io/${locale.value === 'zh' ? 'zh' : 'en'}/`)
const baseUrl = computed(() => mobileEndpoint(props.origin, props.guide.app?.id || '', protocol.value))
const verifyCommand = computed(() => {
  const gemini = props.guide.app ? protocol.value === 'gemini' : props.guide.agent?.id === 'gemini-cli'
  return gemini ? `curl "${props.origin}/v1beta/models" -H "x-goog-api-key: $API_KEY"` : `curl "${props.origin}/v1/models" -H "Authorization: Bearer $API_KEY"`
})
const contents = computed(() => {
  const mobile = props.guide.mobile
  const faq = current.value ? 'agent-faq' : mobile ? 'mobile-faq' : 'troubleshooting'
  const entries = current.value
    ? [['quick-start', 'setup'], ['verify-connection', 'verify'], [faq, 'faq'], ['other-agents', mobile ? 'otherMobile' : 'other']]
    : mobile
      ? [['mobile-quickstart', 'mobileSteps'], ['mobile-apps', 'pickMobile'], ['mobile-protocols', 'matrix'], [faq, 'faq']]
      : [['site-ccswitch-workflow', 'workflow'], ['pick-your-agent', 'pick'], [faq, 'faq']]
  return entries.map(([id, label]) => ({ id, title: t(`docsAgent.${label}`) }))
})
watch(contents, value => emit('toc', value), { immediate: true })
watch([current, device], () => { protocol.value = 'chat'; step.value = 0 })
function switchDevice(next: Device) {
  if (device.value !== next) void router.replace(guideLink(next))
}
</script>

<template>
  <div class="agent-setup" data-testid="agent-setup-guide">
    <header :data-testid="current ? 'agent-detail-header' : undefined">
      <div class="devices">
        <button v-for="choice in devices" :key="choice" type="button" :aria-pressed="device === choice" @click="switchDevice(choice)">
          <svg width="16" height="16" viewBox="0 0 16 16" fill="none" stroke="currentColor" aria-hidden="true">
            <template v-if="choice === 'desktop'"><rect x="1" y="2" width="14" height="10" rx="1.5" /><path d="M8 12v2M5 14h6" /></template>
            <template v-else><rect x="4" y="1" width="8" height="14" rx="2" /><path d="M7 13h2" /></template>
          </svg>
          {{ t(`docsAgent.${choice}`) }}
        </button>
      </div>
      <RouterLink v-if="current" :to="guideLink(device)" class="text-link back" data-testid="agent-back-all"><Icon name="arrowLeft" size="sm" />{{ t(guide.mobile ? 'docsAgent.allMobile' : 'docsAgent.allAgents') }}</RouterLink>
      <h1>{{ current ? `${current.name} + ${siteName}` : t(`docsAgent.${device}Title`) }}</h1>
      <p>{{ current ? t(`docsAgent.clients.${current.id}`) : t(`docsAgent.${device}Intro`) }}</p>
      <div class="actions" data-testid="agent-quick-actions">
        <RouterLink :to="auth.isAuthenticated ? '/keys?create=1' : login" class="ag-button primary" :data-testid="current ? 'agent-detail-keys-cta' : 'agent-overview-keys-cta'">
          <Icon name="key" size="sm" />{{ t(auth.isAuthenticated ? 'docsAgent.create' : 'docsAgent.authKey') }}<Icon name="arrowRight" size="sm" />
        </RouterLink>
        <template v-if="!guide.mobile">
          <a v-if="!current || guide.agent?.ccs" class="ag-button" :href="download" target="_blank" rel="noopener noreferrer"><Icon name="download" size="sm" />{{ t('docsAgent.download', { app: 'CC Switch' }) }}<Icon name="externalLink" size="xs" /></a>
          <a class="ag-button" href="https://usemagpie.ai/#get" target="_blank" rel="noopener noreferrer"><Icon name="bolt" size="sm" />{{ t('docsAgent.download', { app: 'magpie' }) }}<Icon name="externalLink" size="xs" /></a>
        </template>
        <a v-else-if="guide.app" class="ag-button" :href="guide.app.url" target="_blank" rel="noopener noreferrer">{{ t('docsAgent.download', { app: guide.app.name }) }}<Icon name="externalLink" size="xs" /></a>
        <RouterLink v-else :to="guideLink('mobile', 'chatbox')" class="ag-button"><Icon name="chatBubble" size="sm" />Chatbox<Icon name="arrowRight" size="sm" /></RouterLink>
      </div>
      <div class="actions secondary">
        <RouterLink v-if="appStore.cachedPublicSettings?.model_plaza_enabled !== false" to="/model-plaza" class="text-link" data-testid="agent-quick-plaza">{{ t('docsAgent.plaza') }}<Icon name="arrowRight" size="xs" /></RouterLink>
        <RouterLink to="/usage" class="text-link" data-testid="agent-quick-usage">{{ t('docsAgent.usage') }}<Icon name="arrowRight" size="xs" /></RouterLink>
        <button type="button" class="text-link" data-testid="agent-copy-gateway" :aria-label="t('docsAgent.copyAddress')" @click="copyToClipboard(origin)"><code>{{ origin }}</code><Icon name="copy" size="sm" /></button>
      </div>
    </header>

    <section :id="contents[0].id" :data-testid="contents[0].id" class="guide-section">
      <h2>{{ contents[0].title }}</h2>
      <template v-if="!current">
        <div class="steps" :class="{ 'mobile-steps': guide.mobile }">
          <button v-for="(name, index) in steps" :key="name" type="button" :data-testid="`workflow-step-${index + 1}`" :aria-pressed="step === index" @click="step = index">
            <span>0{{ index + 1 }}</span>{{ t(`docsAgent.steps.${name}`) }}
          </button>
        </div>
        <p class="explanation" aria-live="polite">{{ t(`docsAgent.steps.${steps[step]}Text`) }}</p>
      </template>
      <DocsKeyBar />
      <template v-if="!guide.mobile">
        <DesktopImport :origin="origin" :site-name="siteName" :agent="guide.agent" />
        <CcSwitchSimulator v-if="!current" />
      </template>
      <template v-else-if="guide.app">
        <p>{{ guide.app.os }} · {{ t(`docsAgent.paths.${guide.app.id}`) }}</p>
        <div class="actions protocols" role="group" :aria-label="t('docsAgent.protocol')">
          <button v-for="id in protocols" :key="id" type="button" class="ag-button" :aria-pressed="protocol === id" @click="protocol = id">{{ t(`docsAgent.${id}`) }}</button>
        </div>
        <div class="copy-row"><code>Base URL: {{ baseUrl }}</code><button type="button" class="ag-button" data-testid="agent-copy-baseurl" @click="copyToClipboard(baseUrl)"><Icon name="copy" size="xs" />{{ t('docsAgent.copy') }}</button></div>
        <p v-if="protocol === 'gemini'">{{ t('docsAgent.geminiHint') }}</p>
        <p>{{ t('docsAgent.chooseModel') }}</p>
      </template>
      <p v-if="guide.mobile" class="hint">{{ t('docsAgent.warning') }}</p>
    </section>
    <section v-if="current" id="verify-connection" class="guide-section">
      <h2>{{ t('docsAgent.verify') }}</h2>
      <p>{{ t('docsAgent.check') }}</p>
      <div class="copy-row"><code>{{ verifyCommand }}</code><button type="button" class="ag-button" data-testid="agent-copy-verify" @click="copyToClipboard(verifyCommand)"><Icon name="copy" size="sm" />{{ t('docsAgent.copy') }}</button></div>
    </section>
    <ClientGrid v-if="!current" :mobile="guide.mobile" />
    <MobileProtocolTable v-if="guide.mobile && !current" :origin="origin" />
    <section :id="current ? 'agent-faq' : guide.mobile ? 'mobile-faq' : 'troubleshooting'" :key="device" class="guide-section faq">
      <h2>{{ t('docsAgent.faq') }}</h2>
      <details v-for="topic in topics" :key="topic">
        <summary>{{ t(`docsAgent.help.${topic}`) }}<Icon name="chevronDown" size="sm" /></summary>
        <p>{{ t(topic === 'gemini' ? 'docsAgent.geminiHint' : `docsAgent.help.${topic}Text`) }}</p>
      </details>
    </section>
    <ClientGrid v-if="current" :mobile="guide.mobile" :current="current.id" />
  </div>
</template>

<style scoped>
.agent-setup { overflow-wrap: anywhere; color: var(--ui-text); }
header { padding-bottom: 34px; border-bottom: 1px solid var(--ui-border); }
header h1 { font-size: clamp(32px, 3.8vw, 42px); font-weight: 600; letter-spacing: -.03em; line-height: 1.17; color: var(--ui-text-highlighted); }
header p, .guide-section > p { font-size: 16px; line-height: 1.75; margin-top: 14px; max-width: 68ch; }
header p { font-size: 17px; }
.devices { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); width: fit-content; min-width: min(396px, 100%); max-width: 100%; gap: 4px; padding: 4px; border-radius: var(--radius-control); background: var(--ui-bg-muted); border: 1px solid var(--ui-border); margin-bottom: 25px; }
.devices button, .agent-setup :deep(.ag-button), .text-link, .actions, .copy-row { display: flex; align-items: center; gap: 8px; }
.devices button { justify-content: center; min-height: 40px; padding: 8px 18px; border-radius: var(--radius-chip); font-weight: 500; font-size: 13.5px; line-height: 1.375; color: var(--ui-text-muted); transition: background-color .15s, color .15s, box-shadow .16s; }
.devices button[aria-pressed=true] { color: var(--ui-text-highlighted); background: var(--ui-bg); box-shadow: var(--app-shadow-card); }
.devices svg, .text-link svg, .agent-setup :deep(.ag-button svg) { flex: none; }
.actions { flex-wrap: wrap; gap: 12px; margin-top: 26px; }
.agent-setup :deep(.ag-button) { justify-content: center; width: fit-content; max-width: 100%; min-height: 40px; padding: 6px 16px; border: 1px solid var(--ui-border); border-radius: var(--radius-pill); background: var(--ui-bg); color: var(--ui-text); font-size: 13px; font-weight: 500; transition: background-color .15s, border-color .15s; }
.actions :deep(.ag-button) { font-size: 14px; min-height: 44px; padding: 8px 19px; }
.agent-setup :deep(.ag-button:hover) { background: var(--ui-bg-muted); border-color: var(--ui-border-accented); }
.agent-setup :deep(.ag-button.primary), .agent-setup :deep(.ag-button[aria-pressed=true]) { border-color: transparent; background: var(--signal-command); color: var(--signal-on-accent); }
.agent-setup :deep(.ag-button.primary:hover) { background: var(--signal-command-hover); }
.secondary { color: var(--ui-text-muted); margin-top: 18px; gap: 12px 22px; font-size: 13px; }
.text-link { gap: 5px; min-width: 0; }
.text-link:hover { color: var(--ui-text-highlighted); }
.text-link code { min-width: 0; }
.back { width: fit-content; color: var(--ui-text-muted); margin-bottom: 16px; }
.agent-setup > section { margin-top: 56px; }
.agent-setup :deep(section[id] > h2) { margin-bottom: 22px; font-size: clamp(24px, 2.6vw, 32px); line-height: 1.18; font-weight: 600; color: var(--ui-text-highlighted); letter-spacing: -.025em; }
.steps { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: 14px; }
.mobile-steps { grid-template-columns: repeat(3, minmax(0, 1fr)); }
.steps button { display: flex; align-items: flex-start; flex-direction: column; gap: 17px; text-align: left; border-radius: var(--radius-card); padding: 18px; background: var(--ui-bg); border: 1px solid var(--ui-border); font-size: 15px; font-weight: 550; color: var(--ui-text-highlighted); transition: background .15s, border-color .15s; }
.steps span { display: grid; place-items: center; height: 30px; width: 34px; flex: none; background: var(--ui-bg-muted); font: 13px ui-monospace, monospace; color: var(--ui-text); border-radius: var(--radius-chip); }
.steps button:hover { border-color: var(--ui-border-accented); }
.steps button[aria-pressed=true] { border-color: color-mix(in oklab, var(--ui-primary) 60%, transparent); background: color-mix(in oklab, var(--ui-primary) 7%, var(--ui-bg)); }
.steps button[aria-pressed=true] span { color: var(--signal-on-accent); background: var(--ui-primary); }
.guide-section .explanation, .guide-section .hint { color: var(--ui-text-muted); font-size: 14px; max-width: none; }
.copy-row { padding: 15px; margin-block: 16px; background: var(--ui-bg-muted); justify-content: space-between; border-radius: var(--radius-control); }
.copy-row code { min-width: 0; line-height: 1.65; }
.copy-row button { flex-shrink: 0; }
details { border-radius: var(--radius-card); border: 1px solid var(--ui-border); margin-top: 12px; overflow: hidden; }
summary { list-style: none; display: flex; align-items: center; justify-content: space-between; gap: 16px; cursor: pointer; padding: 18px 22px; color: var(--ui-text-highlighted); font-size: 15px; font-weight: 500; }
summary::-webkit-details-marker { display: none; }
summary:hover { background: var(--ui-bg-muted); }
summary svg { flex: none; transition: transform .2s var(--motion-ease-out); }
details[open] svg { transform: rotate(180deg); }
details p { border-top: 1px solid var(--ui-border); padding: 16px 22px; line-height: 1.8; font-size: 15px; }
@media (max-width: 900px) {
  .steps { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  .mobile-steps { grid-template-columns: minmax(0, 1fr); }
  .mobile-steps button { flex-direction: row; align-items: center; }
}
@media (max-width: 640px) {
  .devices { width: 100%; }
  .devices button { min-height: 44px; padding-inline: 4px; gap: 5px; font-size: 12.5px; }
  .agent-setup > section { margin-top: 40px; }
  header p { font-size: 16px; }
  .steps { gap: 10px; }
  .steps button { padding: 13px; font-size: 14px; gap: 11px; }
  .protocols { gap: 6px; }
  .protocols :deep(.ag-button) { font-size: 12px; padding: 6px 9px; }
  summary, details p { padding: 16px; }
}
</style>
