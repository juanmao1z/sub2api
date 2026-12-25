<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import ClientBrandIcon from '@/components/common/ClientBrandIcon.vue'
import Icon from '@/components/icons/Icon.vue'
import { useClipboard } from '@/composables/useClipboard'
import { useAppStore } from '@/stores/app'
import { agentsFor, ccSwitchLink, magpieLink, manualConfig, type Agent } from '@/features/docs/agents'

const props = defineProps<{ origin: string; siteName: string; agent?: Agent }>()
const { t } = useI18n()
const { copyToClipboard } = useClipboard()
const supported = agentsFor('ccswitch')
const selected = ref(supported[0].id)
const target = computed(() => props.agent || supported.find(agent => agent.id === selected.value)!)
const websocket = ref(false)
const mode = ref('manual')
const app = useAppStore()
const canImport = computed(() => !!target.value.ccs && !app.cachedPublicSettings?.hide_ccs_import_button)
const modes = computed(() => [
  { id: 'manual', name: t('docsAgent.manual') },
  ...(canImport.value ? [{ id: 'ccswitch', name: 'CC Switch' }] : []),
  { id: 'magpie', name: 'magpie' }
])
watch([() => props.agent, canImport], () => { mode.value = 'manual' })
const config = computed(() => manualConfig(target.value, props.origin))
const baseUrl = computed(() => target.value.root ? props.origin : `${props.origin}/v1`)
const ccLink = computed(() => canImport.value ? ccSwitchLink(props.origin, props.siteName, target.value, websocket.value) : undefined)
</script>

<template>
  <div class="imports">
    <div v-if="agent" class="methods" role="group" :aria-label="t('docsAgent.mode')">
      <button v-for="item in modes" :key="item.id" type="button" :data-testid="`setup-mode-${item.id}`" :aria-pressed="mode === item.id" @click="mode = item.id">
        <ClientBrandIcon v-if="item.id === 'ccswitch'" client="cc-switch" size="sm" />
        <ClientBrandIcon v-else-if="item.id === 'magpie'" client="magpie" size="sm" />
        <Icon v-else name="terminal" size="sm" />
        {{ item.name }}
      </button>
    </div>
    <div v-if="agent && mode === 'manual'" class="import-box" data-testid="agent-manual-panel">
      <h3>{{ target.protocol }}</h3>
      <p>{{ t(`docsAgent.clients.${agent.id}`) }}</p>
      <button type="button" class="ag-button" data-testid="agent-copy-baseurl" @click="copyToClipboard(baseUrl)"><code>{{ baseUrl }}</code><Icon name="copy" size="sm" /></button>
      <div v-if="config" class="code-panel">
        <button type="button" class="ag-button" @click="copyToClipboard(config)"><Icon name="copy" size="sm" />{{ t('docsAgent.copy') }}</button>
        <pre><code>{{ config }}</code></pre>
      </div>
    </div>
    <div v-if="ccLink && (!agent || mode === 'ccswitch')" class="import-box" data-testid="agent-ccswitch-panel">
      <div>
        <h3>CC Switch</h3>
        <p>{{ t('docsAgent.endpointHint') }} {{ t('docsAgent.downloadHint') }}</p>
      </div>
      <div class="actions">
        <select v-if="!agent" v-model="selected" :aria-label="t('docsAgent.selectApp')">
          <option v-for="item in supported" :key="item.id" :value="item.id">{{ item.name }}</option>
        </select>
        <label v-if="target.id === 'codex'"><input v-model="websocket" type="checkbox" />WebSocket</label>
        <a class="ag-button primary" rel="noreferrer" :href="ccLink" :data-testid="agent ? 'agent-direct-ccs-import' : 'docs-apikey-import-ccs-btn'">{{ t('docsAgent.ccsAction') }}<Icon name="externalLink" size="xs" /></a>
      </div>
    </div>
    <div v-if="!agent || mode === 'magpie'" class="import-box">
      <div><h3>{{ t('docsAgent.magpie') }}</h3><p>{{ t('docsAgent.magpieHint') }}</p></div>
      <a class="ag-button" rel="noreferrer" :href="magpieLink(origin, siteName)">{{ t('docsAgent.magpieAction') }}<Icon name="externalLink" size="xs" /></a>
    </div>
  </div>
</template>

<style scoped>
.imports { display: grid; gap: 14px; min-width: 0; margin-bottom: 28px; }
.methods, .actions, .methods button, label { display: flex; gap: 8px; flex-wrap: wrap; align-items: center; }
.methods { border: 1px solid var(--ui-border); width: fit-content; background: var(--ui-bg-muted); border-radius: var(--radius-control); padding: 4px; gap: 4px; }
.methods button { font-weight: 500; font-size: 13px; padding: 8px 13px; border-radius: var(--radius-chip); color: var(--ui-text-muted); }
.methods button[aria-pressed=true] { background: var(--ui-bg); color: var(--ui-text-highlighted); box-shadow: var(--app-shadow-card); }
.import-box { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 16px; padding: 20px; min-width: 0; background: var(--ui-bg); border: 1px solid var(--ui-border); border-radius: var(--radius-card); }
.import-box > div:first-child { flex: 1 1 340px; }
h3 { font-size: 16px; font-weight: 600; color: var(--ui-text-highlighted); }
p { margin-top: 5px; line-height: 1.75; max-width: 68ch; }
select { background: var(--ui-bg-muted); color: var(--ui-text-highlighted); padding: 8px 12px; border-radius: var(--radius-control); min-height: 40px; border: 1px solid var(--ui-border); }
input { accent-color: var(--ui-primary); }
.code-panel { width: 100%; padding: 14px; background: var(--ui-bg-muted); border-radius: var(--radius-control); }
.code-panel button { margin-left: auto; margin-bottom: 8px; }
pre { overflow: auto; font-size: 13px; line-height: 1.7; }
@media (max-width: 640px) {
  .import-box { padding: 16px; }
  .methods button { padding-inline: 9px; }
  .methods svg { display: none; }
}
</style>
