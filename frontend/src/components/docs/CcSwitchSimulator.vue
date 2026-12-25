<script setup lang="ts">
import { computed, reactive, ref, useId } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import PlatformIcon from '@/components/common/PlatformIcon.vue'

const { locale } = useI18n()
const copy = computed(() => locale.value.startsWith('zh') ? {
  demo: '本地模拟', note: '仅在此页面演示，不会修改客户端配置或产生费用。',
  provider: '供应商切换', proxy: '路由与聚合', stats: '用量统计',
  collapse: '收起侧栏', expand: '展开侧栏', apps: '切换应用', modes: '连接模式',
  direct: '直连', route: '路由', stack: '聚合',
  help: {
    direct: '选择一家供应商，客户端会直接向它发送请求。',
    route: '由 CC Switch 转发请求。切换目标后，下一次请求就会走新的路由。',
    stack: '把多家供应商的模型放在同一列表里。选择模型，查看请求会发往哪家供应商。'
  },
  providers: '供应商', models: '聚合模型', gateway: '示例网关',
  selected: '使用中', switch: '切换', path: '请求路径', run: '模拟一次请求',
  requests: '模拟请求', clear: '清空统计', breakdown: '按供应商统计',
  scope: '只统计你在当前页面为此应用模拟的请求。'
} : {
  demo: 'Local simulation', note: 'This demo runs on this page only. It won’t change your client or incur charges.',
  provider: 'Switch providers', proxy: 'Routing & aggregation', stats: 'Usage',
  collapse: 'Collapse sidebar', expand: 'Expand sidebar', apps: 'Switch app', modes: 'Connection mode',
  direct: 'Direct', route: 'Route', stack: 'Aggregate',
  help: {
    direct: 'Choose a provider. The client sends requests directly to it.',
    route: 'CC Switch forwards requests. Switch the destination to route the next request to a different provider.',
    stack: 'Browse models from multiple providers in one list. Pick a model to see which provider handles the request.'
  },
  providers: 'Providers', models: 'Aggregated models', gateway: 'Example gateway',
  selected: 'In use', switch: 'Switch', path: 'Request path', run: 'Simulate request',
  requests: 'Simulated requests', clear: 'Clear usage', breakdown: 'Requests by provider',
  scope: 'Only requests you simulate for this app on this page are counted.'
})

const tabs = [
  { id: 'provider', icon: 'shield' },
  { id: 'proxy', icon: 'cube' },
  { id: 'stats', icon: 'chartBar' }
] as const
const apps = {
  claude: { label: 'Claude Code', platform: 'anthropic', provider: 'Anthropic', model: 'Claude' },
  codex: { label: 'Codex', platform: 'openai', provider: 'OpenAI', model: 'GPT' },
  gemini: { label: 'Gemini CLI', platform: 'gemini', provider: 'Google', model: 'Gemini' }
} as const

type Scene = typeof tabs[number]['id']
type Mode = 'direct' | 'route' | 'stack'
type Provider = 'native' | 'a' | 'b'

function emptyUsage() {
  return {
    direct: { native: 0, a: 0, b: 0 },
    route: { native: 0, a: 0, b: 0 },
    stack: { native: 0, a: 0, b: 0 }
  }
}

function newAppState() {
  return {
    direct: true,
    proxy: 'route' as Exclude<Mode, 'direct'>,
    target: { direct: 'native', route: 'a', stack: 'native' } as Record<Mode, Provider>,
    usage: emptyUsage()
  }
}

const id = useId()
const collapsed = ref(false)
const showUsage = ref(false)
const appId = ref<keyof typeof apps>('claude')
const states = reactive({ claude: newAppState(), codex: newAppState(), gemini: newAppState() })
const app = computed(() => apps[appId.value])
const state = computed(() => states[appId.value])
const modes = computed<Mode[]>(() => appId.value === 'gemini' ? ['direct', 'route'] : ['direct', 'route', 'stack'])
const mode = computed<Mode>(() => state.value.direct ? 'direct' : state.value.proxy)
const scene = computed<Scene>(() => showUsage.value ? 'stats' : state.value.direct ? 'provider' : 'proxy')
const providers = computed(() => ({
  native: { label: app.value.provider, model: app.value.model },
  a: { label: `${copy.value.gateway} A`, model: 'demo-a' },
  b: { label: `${copy.value.gateway} B`, model: 'demo-b' }
}))
const target = computed(() => state.value.target[mode.value])
const selected = computed(() => providers.value[target.value])

function selectTab(tab: Scene) {
  showUsage.value = tab === 'stats'
  if (!showUsage.value) state.value.direct = tab === 'provider'
}

function selectMode(next: Mode) {
  state.value.direct = next === 'direct'
  if (next !== 'direct') state.value.proxy = next
}

function navigateTabs(event: KeyboardEvent, index: number) {
  const positions: Record<string, number> = {
    ArrowLeft: (index + tabs.length - 1) % tabs.length,
    ArrowRight: (index + 1) % tabs.length,
    Home: 0,
    End: tabs.length - 1
  }
  const next = positions[event.key]
  if (typeof next !== 'number') return
  event.preventDefault()
  selectTab(tabs[next].id)
  const button = event.currentTarget as HTMLButtonElement
  button.parentElement?.querySelectorAll('button')[next].focus()
}

// The counters are the complete usage history for this component instance.
function modeCount(key: Mode) {
  const { native, a, b } = state.value.usage[key]
  return native + a + b
}

function providerCount(key: Provider) {
  const { direct, route, stack } = state.value.usage
  return direct[key] + route[key] + stack[key]
}

const total = computed(() => modes.value.reduce((sum, key) => sum + modeCount(key), 0))
</script>

<template>
  <section class="simulator" data-testid="ccswitch-interactive-demo" :aria-label="`CC Switch · ${copy.demo}`">
    <div class="toolbar">
      <div class="tabs" role="tablist" aria-label="CC Switch">
        <button
          v-for="(tab, index) in tabs" :id="`${id}-${tab.id}`" :key="tab.id" type="button" role="tab"
          :data-testid="`demo-scene-tab-${tab.id}`" :aria-selected="scene === tab.id"
          :aria-controls="`${id}-panel`" :tabindex="scene === tab.id ? 0 : -1"
          @click="selectTab(tab.id)" @keydown="navigateTabs($event, index)"
        >
          <Icon :name="tab.icon" size="sm" aria-hidden="true" />{{ copy[tab.id] }}
        </button>
      </div>
      <span class="demo"><Icon name="beaker" size="sm" aria-hidden="true" />{{ copy.demo }}</span>
    </div>

    <div class="window" data-testid="ccs-demo-app-window">
      <div class="ccs-sim-sidebar" :class="{ collapsed }">
        <div class="lights" aria-hidden="true"><i></i><i></i><i></i></div>
        <div class="brand">
          <Icon name="swap" aria-hidden="true" />
          <strong>CC Switch</strong>
          <button
            type="button" :aria-expanded="!collapsed" :aria-controls="`${id}-apps`"
            :aria-label="collapsed ? copy.expand : copy.collapse" :title="collapsed ? copy.expand : copy.collapse"
            @click="collapsed = !collapsed"
          >
            <Icon :name="collapsed ? 'chevronRight' : 'chevronLeft'" size="sm" aria-hidden="true" />
          </button>
        </div>
        <div :id="`${id}-apps`" role="group" :aria-label="copy.apps" class="apps">
          <button
            v-for="(item, key) in apps" :key="key" type="button" :data-testid="`demo-sidebar-app-${key}`"
            :aria-pressed="appId === key" :aria-label="item.label" :title="item.label" @click="appId = key"
          >
            <PlatformIcon :platform="item.platform" size="md" aria-hidden="true" />
            <span>{{ item.label }}</span>
          </button>
        </div>
        <button
          type="button" class="usage-link" data-testid="demo-sidebar-usage" :aria-label="copy.stats"
          :title="copy.stats" :aria-pressed="showUsage" @click="selectTab('stats')"
        >
          <Icon name="chartBar" size="sm" aria-hidden="true" /><span>{{ copy.stats }}</span>
        </button>
      </div>

      <div :id="`${id}-panel`" role="tabpanel" :aria-labelledby="`${id}-${scene}`" class="panel" tabindex="0">
        <div class="heading">
          <strong><PlatformIcon :platform="app.platform" size="lg" aria-hidden="true" />{{ app.label }}</strong>
          <button v-if="showUsage" type="button" :disabled="!total" @click="state.usage = emptyUsage()">
            <Icon name="refresh" size="sm" aria-hidden="true" />{{ copy.clear }}
          </button>
          <div v-else role="group" class="modes" :aria-label="copy.modes">
            <button
              v-for="item in modes" :key="item" type="button" :aria-pressed="item === mode"
              :data-testid="`demo-mode-tab-${item}`" @click="selectMode(item)"
            >{{ copy[item] }}</button>
          </div>
        </div>

        <div v-if="showUsage" class="content">
          <p>{{ copy.scope }}</p>
          <div class="totals">
            <div v-for="item in modes" :key="item">
              {{ copy[item] }}<strong :data-testid="`demo-count-${item}`">{{ modeCount(item) }}</strong>
            </div>
          </div>
          <strong>{{ copy.breakdown }}</strong>
          <div v-for="(provider, key) in providers" :key="key" class="metric">
            <span>{{ provider.label }}</span><b>{{ providerCount(key) }}</b>
            <progress :aria-label="provider.label" :max="total || 1" :value="providerCount(key)" />
          </div>
        </div>
        <div v-else class="content" data-testid="ccs-demo-provider-pane">
          <p>{{ copy.help[mode] }}</p>
          <strong>{{ mode === 'stack' ? copy.models : copy.providers }}</strong>
          <button
            v-for="(provider, key) in providers" :key="key" class="provider" type="button"
            :data-testid="`demo-provider-${key}`" :aria-pressed="target === key" @click="state.target[mode] = key"
          >
            <span class="mark">
              <PlatformIcon v-if="key === 'native'" :platform="app.platform" size="lg" aria-hidden="true" />
              <Icon v-else :name="key === 'a' ? 'server' : 'cloud'" aria-hidden="true" />
            </span>
            <span class="identity">
              <strong>{{ mode === 'stack' ? provider.model : provider.label }}</strong>
              <span>{{ mode === 'stack' ? provider.label : provider.model }}</span>
            </span>
            <span class="action">
              <Icon v-if="target === key" name="check" size="xs" aria-hidden="true" />
              {{ target === key ? copy.selected : copy.switch }}
            </span>
          </button>
        </div>

        <div class="preview">
          <span>{{ copy.path }} · {{ copy[mode] }}</span>
          <div class="flow" data-testid="demo-path">
            {{ app.label }}
            <template v-if="mode !== 'direct'">
              <Icon name="arrowRight" size="sm" aria-hidden="true" />CC Switch
            </template>
            <Icon name="arrowRight" size="sm" aria-hidden="true" />{{ selected.label }}
            <span v-if="mode === 'stack'">/ {{ selected.model }}</span>
          </div>
          <div class="run">
            <span role="status">{{ copy.requests }} · <b>{{ total }}</b></span>
            <button type="button" data-testid="demo-simulate" @click="state.usage[mode][target]++">
              <Icon name="play" size="sm" aria-hidden="true" />{{ copy.run }}
            </button>
          </div>
        </div>
      </div>
    </div>
    <p class="notice">{{ copy.note }}</p>
  </section>
</template>

<style scoped>
.simulator {
  container: ccs / inline-size;
  width: 100%;
  min-width: 0;
  color: var(--ui-text);
  font-size: 13px;
  line-height: 1.5;
  font-variant-numeric: tabular-nums;
}
.simulator strong, .simulator b { color: var(--ui-text-highlighted); font-weight: 600; }
.simulator p { margin: 0; color: var(--ui-text-muted); }
:where(.simulator) button, .demo, .action, .heading strong, .flow, .brand, .lights, .tabs, .modes {
  display: flex;
  align-items: center;
  gap: 6px;
}
:where(.simulator) button {
  min-height: 32px;
  justify-content: center;
  padding: 5px 10px;
  border-radius: var(--radius-chip);
  font-weight: 500;
  line-height: 1.4;
  transition: background-color var(--motion-dur-fast), border-color var(--motion-dur-fast);
}
:where(.simulator) button:hover:not(:disabled) { background: var(--ui-bg-elevated); }
.simulator button:disabled { opacity: .55; cursor: default; }
.simulator :focus-visible { outline: 2px solid var(--ui-primary); outline-offset: -2px; }
.toolbar, .heading, .run {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 10px;
}
.toolbar { margin-bottom: 12px; }
.tabs, .modes {
  max-width: 100%;
  padding: 4px;
  gap: 4px;
  border: 1px solid var(--ui-border);
  border-radius: var(--radius-control);
  background: var(--ui-bg);
}
.tabs button { padding-inline: 14px; }
.tabs button[aria-selected="true"], .run button { color: var(--signal-on-accent); background: var(--signal-command); }
.tabs button[aria-selected="true"]:hover:not(:disabled), .run button:hover:not(:disabled) { background: var(--signal-command-hover); }
.tabs button[aria-selected="true"]:focus-visible, .run button:focus-visible { outline-color: var(--signal-on-accent); outline-offset: -4px; }
.demo, .action {
  padding: 4px 9px;
  border: 1px solid var(--ui-border);
  border-radius: var(--radius-pill);
  background: var(--ui-bg-muted);
  font-size: 12px;
}
.window {
  display: flex;
  min-height: 650px;
  overflow: hidden;
  border: 1px solid var(--ui-border-accented);
  border-radius: var(--radius-dialog);
  background: var(--ui-bg);
  box-shadow: var(--app-shadow-card);
}
.ccs-sim-sidebar {
  flex: none;
  display: flex;
  flex-direction: column;
  width: 176px;
  padding: 0 8px 10px;
  background: var(--app-sidebar-bg);
  border-inline-end: 1px solid var(--ui-border);
  transition: width var(--motion-dur-base) var(--motion-ease-out);
}
.lights { height: 32px; padding-inline: 4px; }
.lights i { width: 10px; height: 10px; border-radius: var(--radius-pill); background: var(--ui-error); }
.lights i:nth-child(2) { background: var(--ui-warning); }
.lights i:last-child { background: var(--ui-success); }
.brand { height: 36px; padding-inline-start: 4px; font-size: 15px; white-space: nowrap; }
.brand button { margin-inline-start: auto; padding: 6px; }
.apps { display: grid; gap: 2px; margin-block: 12px; }
.apps button, .usage-link { justify-content: flex-start; gap: 8px; white-space: nowrap; }
.usage-link { margin-top: auto; }
.ccs-sim-sidebar button[aria-pressed="true"] { background: var(--ui-bg-accented); color: var(--ui-text-highlighted); font-weight: 600; }
.collapsed { width: 56px; }
.collapsed .brand > svg, .collapsed strong, .collapsed span { display: none; }
.collapsed button, .collapsed .lights, .collapsed .brand { justify-content: center; margin-inline: 0; padding-inline: 0; }
.panel {
  flex: 1;
  display: flex;
  flex-direction: column;
  min-width: 0;
  padding: 0 clamp(12px, 3cqi, 24px) 20px;
  overflow-wrap: anywhere;
}
.heading { min-height: 68px; padding-block: 12px; border-bottom: 1px solid var(--ui-border); }
.heading strong { gap: 9px; font-size: 16px; }
.modes { padding: 3px; border: none; background: var(--ui-bg-muted); font-size: 12px; }
.modes button[aria-pressed="true"] { background: var(--ui-bg); color: var(--ui-text-highlighted); box-shadow: var(--app-shadow-card); }
.content { display: grid; gap: 10px; margin-block: 18px 24px; }
.content p { margin-bottom: 6px; }
.provider {
  width: 100%;
  padding: 14px 16px;
  gap: 12px;
  border: 1px solid var(--ui-border);
  border-radius: var(--radius-control);
  text-align: start;
}
.provider[aria-pressed="true"] { border-color: var(--ui-primary); background: var(--ui-bg-muted); }
.mark { padding: 8px; background: var(--ui-bg-elevated); border-radius: var(--radius-chip); }
.identity { display: grid; gap: 3px; margin-inline-end: auto; color: var(--ui-text-muted); font-size: 12px; }
.identity strong { font-size: 14px; }
.action { flex-shrink: 0; background: var(--ui-bg); }
.provider[aria-pressed="true"] .action { color: var(--ui-success); }
.preview, .totals { border-radius: var(--radius-control); border: 1px solid var(--ui-border); }
.preview { margin-top: auto; padding: 14px 16px; background: var(--ui-bg-muted); color: var(--ui-text-muted); font-size: 12px; }
.flow { flex-wrap: wrap; margin-block: 6px 14px; color: var(--ui-text-highlighted); font-size: 13px; font-weight: 500; }
.run { padding-top: 12px; border-top: 1px solid var(--ui-border); }
.run button { padding-inline: 12px; }
.totals { display: flex; margin-bottom: 8px; font-size: 12px; }
.totals div { flex: 1; padding: 12px; }
.totals div + div { border-inline-start: 1px solid var(--ui-border); }
.totals strong { display: block; font-size: 22px; }
.metric { display: grid; grid-template-columns: 1fr auto; gap: 6px; }
.metric progress {
  grid-column: 1 / -1;
  width: 100%;
  height: 8px;
  border-radius: var(--radius-pill);
  overflow: hidden;
  accent-color: var(--ui-primary);
}
.metric progress::-webkit-progress-bar { background: var(--ui-bg-elevated); }
.metric progress::-webkit-progress-value { background: var(--ui-primary); }
.simulator .notice { margin-top: 10px; font-size: 12px; }
@container ccs (max-width: 767px) {
  .window { min-height: 640px; }
  .tabs button { padding-inline: 8px; }
}
@container ccs (max-width: 639px) {
  .window { flex-direction: column; min-height: 600px; border-radius: var(--radius-control); }
  .ccs-sim-sidebar {
    width: 100%;
    display: grid;
    align-items: center;
    grid-template-columns: auto 1fr auto;
    padding: 6px 8px 8px;
    border-inline-end: none;
    border-bottom: 1px solid var(--ui-border);
  }
  .lights { margin-inline-end: 8px; }
  .brand { font-size: 13px; }
  .collapsed .brand { justify-content: flex-start; }
  .brand button { margin-inline-start: 0; transform: rotate(90deg); }
  .usage-link { margin-top: 0; padding-inline: 8px; }
  .usage-link span { display: none; }
  .apps { grid-area: 2 / 1 / 3 / -1; grid-template-columns: repeat(3, minmax(0, 1fr)); margin: 4px 0 0; }
  .apps button { padding: 5px 2px; gap: 4px; justify-content: center; white-space: normal; font-size: 12px; }
  .toolbar { gap: 6px; }
  .tabs { width: 100%; justify-content: space-between; font-size: 12px; }
  .tabs button { flex: 1 1 auto; min-width: 0; padding: 5px 4px; }
  .tabs svg { display: none; }
  .demo { padding: 2px 4px; background: transparent; border: none; }
  .content { margin-block: 12px; }
  .provider { padding: 12px 10px; gap: 8px; }
  .preview, .totals div { padding: 10px; }
}
@container ccs (max-width: 440px) {
  .apps button { flex-direction: column; }
  .heading { gap: 8px; }
  .modes { width: 100%; }
  .modes button { flex: 1; padding-inline: 4px; }
  .run button { flex-grow: 1; }
}
@media (prefers-reduced-motion: reduce) {
  .simulator button, .ccs-sim-sidebar { transition: none; }
}
</style>
