<template>
  <div class="public-home min-h-screen bg-[var(--app-page-bg)] text-[var(--ui-text)]">
    <header class="home-header sticky top-0 z-30 border-b border-transparent px-4 sm:px-6" :class="{ 'is-scrolled': scrolled }">
      <nav class="mx-auto flex h-16 max-w-6xl items-center justify-between gap-4">
        <RouterLink to="/home" class="flex min-w-0 items-center gap-3" :aria-label="siteName"><img :src="logo" alt="" class="h-9 w-9 rounded-lg object-contain" /><span class="truncate text-sm font-semibold text-[var(--ui-text-highlighted)]">{{ siteName }}</span></RouterLink>
        <div class="flex items-center gap-2">
          <RouterLink v-if="plazaEnabled" to="/model-plaza" class="home-link">{{ t('publicUi.home.models') }}</RouterLink>
          <a v-if="docUrl" :href="docUrl" target="_blank" rel="noopener noreferrer" class="home-link">{{ t('publicUi.home.docs') }}</a>
          <LocaleSwitcher />
          <button class="home-link" type="button" :aria-label="isDark ? t('home.switchToLight') : t('home.switchToDark')" @click="$emit('toggle-theme')"><Icon :name="isDark ? 'sun' : 'moon'" size="sm" /></button>
          <RouterLink :to="authenticated ? dashboardPath : '/login'" class="home-cta">{{ authenticated ? t('home.dashboard') : t('home.login') }}</RouterLink>
        </div>
      </nav>
    </header>
    <main class="mx-auto w-full max-w-6xl px-4 pb-16 sm:px-6">
      <section class="home-hero py-16 text-center sm:py-20">
        <p class="mb-5 text-xs font-semibold uppercase tracking-[.18em] text-[var(--ui-text-muted)]">{{ t('publicUi.home.eyebrow') }}</p>
        <h1 class="mx-auto max-w-4xl text-4xl font-semibold leading-[1.08] tracking-[-.045em] text-[var(--ui-text-highlighted)] sm:text-5xl lg:text-[60px]">{{ siteName }}</h1>
        <p class="mx-auto mt-5 max-w-2xl text-base leading-7 text-[var(--ui-text-muted)] sm:text-lg">{{ subtitle }}</p>
        <div class="mt-8 flex flex-wrap items-center justify-center gap-3"><RouterLink :to="authenticated ? dashboardPath : '/register'" class="home-primary">{{ authenticated ? t('home.goToDashboard') : t('home.getStarted') }}<Icon name="arrowRight" size="sm" /></RouterLink><RouterLink to="/model-plaza" class="home-secondary">{{ t('publicUi.home.exploreModels') }}<Icon name="arrowRight" size="sm" /></RouterLink></div>
      </section>
      <section class="home-clients" aria-label="Supported clients">
        <p>{{ t('publicUi.home.clientIntro') }}</p>
        <div v-for="(row, rowIndex) in clientRows" :key="rowIndex" class="home-marquee-mask">
          <div class="home-marquee-track" :class="{ reverse: rowIndex === 1 }">
            <span v-for="(client, index) in [...row, ...row]" :key="`${client.id}-${index}`" class="home-client" :aria-hidden="index >= row.length || undefined">
              <ClientBrandIcon :client="client.id" size="sm" />{{ client.name }}
            </span>
          </div>
        </div>
        <div class="home-imports">
          <RouterLink to="/docs?page=agent-setup&amp;device=desktop#site-ccswitch-workflow" class="inline-flex items-center gap-1.5">
            <ClientBrandIcon client="cc-switch" size="sm" />CC Switch
          </RouterLink>
          <RouterLink to="/docs?page=agent-setup" class="inline-flex items-center gap-1.5">
            <ClientBrandIcon client="magpie" size="sm" />magpie
          </RouterLink>
        </div>
      </section>
      <section class="home-stats" aria-label="Platform status"><article><span>{{ t('publicUi.home.availableModels') }}</span><strong>{{ modelCount ?? '—' }}</strong><small>{{ t('publicUi.home.modelCatalog') }}</small></article><article><span>{{ t('publicUi.home.connectedPlatforms') }}</span><strong>{{ platformCount ?? '—' }}</strong><small>{{ t('publicUi.home.connectedProviders') }}</small></article><article><span>{{ t('publicUi.home.todaySuccess') }}</span><strong>{{ successRate }}</strong><small>{{ statusUpdated ? t('publicUi.home.liveStatus') : t('publicUi.home.statusUnavailable') }}</small></article></section>
      <section v-if="prices.length" class="home-prices"><div class="section-heading"><div><p class="section-kicker">{{ t('publicUi.home.pricingEyebrow') }}</p><h2>{{ t('publicUi.home.pricingTitle') }}</h2><p>{{ t('publicUi.home.pricingDescription') }}</p></div><RouterLink to="/model-plaza" class="home-more">{{ t('publicUi.home.allModels') }}<Icon name="arrowRight" size="xs" /></RouterLink></div><div class="home-table-wrap"><table><thead><tr><th>{{ t('publicUi.home.model') }}</th><th>{{ t('publicUi.home.inputPerMillion') }}</th><th>{{ t('publicUi.home.cachePerMillion') }}</th><th>{{ t('publicUi.home.outputPerMillion') }}</th></tr></thead><tbody><tr v-for="row in prices.slice(0, 8)" :key="`${row.platform}-${row.name}`"><td><ModelIcon :model="row.name" :platform="row.platform" size="18px" />{{ row.name }}</td><td>{{ usd(row.input) }}</td><td>{{ row.cache == null ? '—' : usd(row.cache) }}</td><td>{{ usd(row.output) }}</td></tr></tbody></table></div><p class="home-price-note">{{ t('publicUi.home.priceNote') }}</p></section>
      <section class="home-quickstart"><div class="section-heading"><div><p class="section-kicker">{{ t('publicUi.home.quickstartEyebrow') }}</p><h2>{{ t('publicUi.home.quickstartTitle') }}</h2><p>{{ t('publicUi.home.quickstartDescription') }}</p></div></div><div class="home-steps"><article v-for="(step, index) in steps" :key="step.title"><span>0{{ index + 1 }}</span><h3>{{ step.title }}</h3><p>{{ step.description }}</p></article></div><div class="home-example"><div class="home-example-controls"><div class="home-tabs" role="tablist" :aria-label="t('publicUi.home.protocol')"><button v-for="item in protocols" :key="item" type="button" role="tab" :aria-selected="protocol === item" @click="protocol = item">{{ item }}</button></div><div class="home-tabs home-languages" role="tablist" :aria-label="t('publicUi.home.language')"><button v-for="item in languages" :key="item" type="button" role="tab" :aria-selected="language === item" @click="language = item">{{ item }}</button></div></div><div class="home-example-meta"><span>POST {{ example.path }}</span><button type="button" @click="copyExample">{{ copied ? t('common.copied') : t('common.copy') }}</button></div><pre aria-live="polite"><code>{{ example.code }}</code></pre></div></section>
      <section class="home-agents"><div class="section-heading"><div><p class="section-kicker">{{ t('publicUi.home.agentEyebrow') }}</p><h2>{{ t('publicUi.home.agentTitle') }}</h2><p>{{ t('publicUi.home.agentDescription') }}</p></div></div><div class="home-agent-grid"><RouterLink v-for="agent in agents" :key="agent.id" :to="agent.id === 'cc-switch' ? '/docs?page=agent-setup&device=desktop#site-ccswitch-workflow' : `/docs?page=agent-setup&agent=${agent.id}`" class="home-agent-card"><span class="home-agent-mark"><ClientBrandIcon :client="agent.id" size="md" /></span><span class="home-agent-copy"><strong>{{ agent.name }}</strong><small>{{ agent.description }}</small></span><Icon name="arrowRight" size="sm" class="home-agent-arrow" /></RouterLink></div></section>
    </main>
    <footer class="home-footer"><div class="mx-auto flex max-w-6xl flex-wrap items-center justify-between gap-4 px-4 sm:px-6"><span>© {{ year }} {{ siteName }}. {{ t('home.footer.allRightsReserved') }}</span><div class="flex gap-5"><RouterLink to="/legal/privacy">{{ t('publicUi.home.privacy') }}</RouterLink><RouterLink to="/legal/terms">{{ t('publicUi.home.terms') }}</RouterLink><a v-if="docUrl" :href="docUrl" target="_blank" rel="noopener noreferrer">{{ t('publicUi.home.docs') }}</a></div></div></footer>
  </div>
</template>
<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { RouterLink } from 'vue-router'
import ClientBrandIcon from '@/components/common/ClientBrandIcon.vue'
import ModelIcon from '@/components/common/ModelIcon.vue'
import LocaleSwitcher from '@/components/common/LocaleSwitcher.vue'
import Icon from '@/components/icons/Icon.vue'
import { getModelPlaza, type HomeModelPrice, type ModelPlazaResponse } from '@/api/modelPlaza'
import { apiClient } from '@/api/client'
const props = defineProps<{ siteName: string; logo: string; subtitle: string; docUrl: string; authenticated: boolean; dashboardPath: string; isDark: boolean; plazaEnabled: boolean }>()
defineEmits<{ 'toggle-theme': [] }>()
const { t, locale } = useI18n()
const currentLocale = computed(() => locale?.value ?? 'en')
const siteName = computed(() => props.siteName)
const logo = computed(() => props.logo)
const subtitle = computed(() => props.subtitle)
const docUrl = computed(() => props.docUrl)
const authenticated = computed(() => props.authenticated)
const dashboardPath = computed(() => props.dashboardPath)
const isDark = computed(() => props.isDark)
const plazaEnabled = computed(() => props.plazaEnabled)
const scrolled = ref(false), plazaData = ref<ModelPlazaResponse | null>(null), homepageStatus = ref<{ success_rate_today?: number | null; updated_at?: string } | null>(null)
const protocols = ['OpenAI', 'Anthropic', 'Gemini'] as const, languages = ['cURL', 'Python', 'JavaScript'] as const
const protocol = ref<(typeof protocols)[number]>('OpenAI'), language = ref<(typeof languages)[number]>('cURL'), copied = ref(false)
const clientRows: { id: string; name: string }[][] = [
  [
    { id: 'claude-code', name: 'Claude Code' },
    { id: 'codex', name: 'Codex' },
    { id: 'gemini-cli', name: 'Gemini CLI' },
    { id: 'opencode', name: 'OpenCode' },
    { id: 'deepseek-harness', name: 'DeepSeek Harness' },
    { id: 'pi', name: 'pi' },
    { id: 'claude-desktop', name: 'Claude Desktop' }
  ],
  [
    { id: 'cursor', name: 'Cursor' },
    { id: 'vscode', name: 'VS Code' },
    { id: 'openclaw', name: 'OpenClaw' },
    { id: 'chatbox', name: 'Chatbox' },
    { id: 'kelivo', name: 'Kelivo' },
    { id: 'rikkahub', name: 'RikkaHub' },
    { id: 'cherry-studio', name: 'Cherry Studio' }
  ]
]
const agents = computed(() => currentLocale.value.startsWith('zh') ? [
  { id: 'claude-code', name: 'Claude Code', description: '接入 Anthropic 兼容接口' }, { id: 'codex', name: 'Codex', description: '配置 OpenAI 兼容 API' }, { id: 'gemini-cli', name: 'Gemini CLI', description: '连接 Gemini 协议端点' }, { id: 'cursor', name: 'Cursor', description: '在编辑器中使用模型' }, { id: 'opencode', name: 'OpenCode', description: '配置终端 AI 助手' }, { id: 'cc-switch', name: 'CC Switch', description: '快速切换 AI 客户端' },
] : [
  { id: 'claude-code', name: 'Claude Code', description: 'Connect an Anthropic-compatible endpoint' }, { id: 'codex', name: 'Codex', description: 'Configure an OpenAI-compatible API' }, { id: 'gemini-cli', name: 'Gemini CLI', description: 'Connect a Gemini protocol endpoint' }, { id: 'cursor', name: 'Cursor', description: 'Use models inside the editor' }, { id: 'opencode', name: 'OpenCode', description: 'Configure your terminal AI assistant' }, { id: 'cc-switch', name: 'CC Switch', description: 'Switch between AI clients quickly' },
])
const steps = computed(() => [1, 2, 3].map((n) => ({ title: t(`publicUi.home.step${n}Title`), description: t(`publicUi.home.step${n}Description`) })))
const prices = computed<HomeModelPrice[]>(() => plazaData.value?.home_prices ?? [])
const modelCount = computed(() => { const models = (plazaData.value?.groups ?? []).flatMap(g => g.models ?? []); return models.length ? new Set(models.map(m => `${m.platform}:${m.name}`)).size : null })
const platformCount = computed(() => { const list = (plazaData.value?.groups ?? []).map(g => g.platform).filter(Boolean); return list.length ? new Set(list).size : null })
const statusUpdated = computed(() => Boolean(homepageStatus.value?.updated_at))
const successRate = computed(() => { const value = homepageStatus.value?.success_rate_today; return typeof value === 'number' && Number.isFinite(value) ? `${(value * 100).toFixed(1)}%` : '—' })
const year = new Date().getFullYear()
const apiRoot = computed(() => { try { const url = new URL(window.location.origin); return ['http:', 'https:'].includes(url.protocol) ? url.origin : 'http://localhost' } catch { return 'http://localhost' } })
const modelId = computed(() => { const models = (plazaData.value?.groups ?? []).flatMap(g => (g.models ?? []).filter(m => (m.platform || g.platform) === protocol.value.toLowerCase()).map(m => m.name)); return models.find(name => !/embedding|rerank|audio|tts|image|video/i.test(name)) || 'YOUR_MODEL_ID' })
const example = computed(() => {
  const anthropic = protocol.value === 'Anthropic', gemini = protocol.value === 'Gemini'
  const path = gemini ? `/v1beta/models/${encodeURIComponent(modelId.value)}:generateContent` : anthropic ? '/v1/messages' : '/v1/chat/completions'
  const headers = gemini ? ['x-goog-api-key: $API_KEY'] : anthropic ? ['x-api-key: $API_KEY', 'anthropic-version: 2023-06-01'] : ['Authorization: Bearer $API_KEY']
  const payload = gemini ? { contents: [{ parts: [{ text: 'Hello!' }] }] } : anthropic ? { model: modelId.value, max_tokens: 1024, messages: [{ role: 'user', content: 'Hello!' }] } : { model: modelId.value, messages: [{ role: 'user', content: 'Hello!' }] }
  if (language.value === 'cURL') return { path, code: [`curl '${apiRoot.value}${path}'`, ...headers.map(h => `  -H '${h}'`), "  -H 'Content-Type: application/json'", `  -d '${JSON.stringify(payload)}'`].join(' \\\n') }
  if (language.value === 'Python') {
    const code = gemini ? `from google import genai\nclient = genai.Client(api_key=os.environ["API_KEY"], http_options={"base_url": "${apiRoot.value}"})\nresponse = client.models.generate_content(model="${modelId.value}", contents="Hello!")\nprint(response.text)` : anthropic ? `import anthropic\nclient = anthropic.Anthropic(base_url="${apiRoot.value}", api_key=os.environ["API_KEY"])\nresponse = client.messages.create(model="${modelId.value}", max_tokens=1024, messages=[{"role":"user","content":"Hello!"}])\nprint(response.content[0].text)` : `from openai import OpenAI\nclient = OpenAI(base_url="${apiRoot.value}/v1", api_key=os.environ["API_KEY"])\nresponse = client.chat.completions.create(model="${modelId.value}", messages=[{"role":"user","content":"Hello!"}])\nprint(response.choices[0].message.content)`
    return { path, code: `import os\n${code}` }
  }
  const code = gemini ? `import { GoogleGenAI } from "@google/genai";\nconst client = new GoogleGenAI({apiKey:process.env.API_KEY,httpOptions:{baseUrl:"${apiRoot.value}"}});\nconst response = await client.models.generateContent({model:"${modelId.value}",contents:"Hello!"});\nconsole.log(response.text);` : anthropic ? `import Anthropic from "@anthropic-ai/sdk";\nconst client = new Anthropic({apiKey:process.env.API_KEY,baseURL:"${apiRoot.value}"});\nconst response = await client.messages.create(${JSON.stringify(payload)});\nconsole.log(response.content[0].text);` : `import OpenAI from "openai";\nconst client = new OpenAI({apiKey:process.env.API_KEY,baseURL:"${apiRoot.value}/v1"});\nconst response = await client.chat.completions.create(${JSON.stringify(payload)});\nconsole.log(response.choices[0].message.content);`
  return { path, code }
})
function usd(value: number) { return Number.isFinite(value) ? `$${value.toFixed(value < .01 ? 4 : 2)}` : '—' }
function onScroll() { scrolled.value = window.scrollY > 12 }
async function copyExample() { try { await navigator.clipboard.writeText(example.value.code); copied.value = true; window.setTimeout(() => copied.value = false, 1400) } catch { copied.value = false } }
onMounted(() => { window.addEventListener('scroll', onScroll, { passive: true }); if (props.plazaEnabled) void getModelPlaza().then(v => plazaData.value = v).catch(() => plazaData.value = null); void apiClient.get('/status/homepage').then(({ data }) => homepageStatus.value = data).catch(() => homepageStatus.value = null) })
onUnmounted(() => window.removeEventListener('scroll', onScroll))
</script>
<style scoped>
.home-header{transition:background-color .2s,border-color .2s,backdrop-filter .2s}.home-header.is-scrolled{background:color-mix(in oklab,var(--ui-bg) 84%,transparent);border-color:var(--ui-border);backdrop-filter:blur(14px) saturate(1.3)}
.home-link,.home-cta,.home-primary,.home-secondary,.home-more{display:inline-flex;align-items:center;justify-content:center;gap:7px;min-height:36px;border-radius:9999px;padding:0 13px;font-size:13px;transition:background-color .14s,color .14s,transform .14s cubic-bezier(.23,1,.32,1)}.home-link{color:var(--ui-text-muted)}.home-link:hover,.home-more:hover{background:var(--ui-bg-muted);color:var(--ui-text-highlighted)}.home-cta,.home-primary{background:var(--ui-primary);color:var(--ui-text-inverted)}.home-cta:hover,.home-primary:hover{background:var(--signal-command-hover,var(--ui-primary))}.home-primary,.home-secondary{min-height:42px;padding:0 19px}.home-secondary,.home-more{border:1px solid var(--ui-border);background:var(--ui-bg);color:var(--ui-text-highlighted)}.home-primary:active,.home-secondary:active{transform:scale(.97)}
.home-clients{display:grid;justify-items:center;gap:12px;border-top:1px solid var(--ui-border);padding:24px 0 18px}.home-clients>p{color:var(--ui-text-muted);font-size:13px;text-align:center}.home-marquee-mask{width:100%;overflow:hidden;mask-image:linear-gradient(90deg,transparent,#000 10%,#000 90%,transparent)}.home-marquee-track{display:flex;width:max-content;gap:10px;padding:2px 10px 2px 0;animation:home-marquee 42s linear infinite}.home-marquee-track.reverse{animation-duration:48s;animation-direction:reverse}.home-clients:hover .home-marquee-track{animation-play-state:paused}.home-client{display:inline-flex;align-items:center;gap:8px;border:1px solid var(--ui-border);border-radius:9999px;background:var(--ui-bg);padding:7px 13px;color:var(--ui-text-muted);font-size:13px;white-space:nowrap}.home-agent-mark{display:inline-grid;place-items:center;flex-shrink:0;width:34px;height:34px;border-radius:10px;background:var(--ui-bg-muted);border:1px solid var(--ui-border)}.home-imports{display:flex;gap:8px;margin-top:4px}.home-imports a{border:1px solid var(--ui-border);border-radius:9999px;background:var(--ui-bg-muted);padding:7px 13px;color:var(--ui-text-highlighted);font-size:12px}
.home-stats{display:grid;grid-template-columns:repeat(3,minmax(0,1fr));margin:32px 0 64px;border:1px solid var(--ui-border);border-radius:14px;background:var(--ui-bg)}.home-stats article{display:grid;gap:6px;padding:20px 22px}.home-stats article+article{border-left:1px solid var(--ui-border)}.home-stats span,.home-stats small{color:var(--ui-text-muted);font-size:12px}.home-stats strong{color:var(--ui-text-highlighted);font-size:30px;line-height:1.2;letter-spacing:-.04em;font-variant-numeric:tabular-nums}.section-heading{display:flex;align-items:end;justify-content:space-between;gap:20px;margin-bottom:20px}.section-heading h2{margin-top:7px;color:var(--ui-text-highlighted);font-size:clamp(24px,3vw,32px);font-weight:600;line-height:1.15;letter-spacing:-.035em}.section-heading p:not(.section-kicker){margin-top:8px;max-width:620px;color:var(--ui-text-muted);font-size:14px;line-height:1.7}.section-kicker{color:var(--ui-text-muted);font-size:11px;font-weight:650;letter-spacing:.12em;text-transform:uppercase}.home-prices,.home-quickstart,.home-agents{border-top:1px solid var(--ui-border);padding:48px 0}.home-table-wrap{overflow-x:auto;border:1px solid var(--ui-border);border-radius:14px;background:var(--ui-bg)}.home-table-wrap table{width:100%;border-collapse:collapse;font-size:13px}.home-table-wrap th,.home-table-wrap td{padding:13px 16px;border-bottom:1px solid var(--ui-border);text-align:right;white-space:nowrap}.home-table-wrap th{color:var(--ui-text-muted);font-size:11px;font-weight:550}.home-table-wrap th:first-child,.home-table-wrap td:first-child{text-align:left}.home-table-wrap tbody tr:last-child td{border-bottom:0}.home-table-wrap tbody tr:hover{background:var(--ui-bg-muted)}.home-table-wrap td:not(:first-child){font-variant-numeric:tabular-nums}.home-table-wrap td:first-child{display:flex;align-items:center;gap:9px;color:var(--ui-text-highlighted);font-weight:550}.home-price-note{margin-top:10px;color:var(--ui-text-muted);font-size:11px}
.home-steps{display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:12px;margin:24px 0}.home-steps article{min-height:138px;border:1px solid var(--ui-border);border-radius:12px;background:var(--ui-bg);padding:18px}.home-steps article>span{color:var(--ui-text-muted);font:11px ui-monospace,monospace}.home-steps h3{margin-top:14px;color:var(--ui-text-highlighted);font-size:14px;font-weight:600}.home-steps p{margin-top:5px;color:var(--ui-text-muted);font-size:12px;line-height:1.6}.home-example{overflow:hidden;border:1px solid var(--ui-border);border-radius:14px;background:var(--ui-bg)}.home-example-controls,.home-example-meta{display:flex;align-items:center;justify-content:space-between;gap:10px;border-bottom:1px solid var(--ui-border);padding:10px 13px}.home-tabs{display:flex;gap:3px;overflow-x:auto}.home-tabs button{min-height:30px;border-radius:9999px;padding:0 11px;color:var(--ui-text-muted);font-size:11px;white-space:nowrap}.home-tabs button[aria-selected=true]{background:var(--ui-bg-elevated);color:var(--ui-text-highlighted)}.home-example-meta{padding-block:8px;color:var(--ui-text-muted);font:11px ui-monospace,monospace}.home-example-meta button{color:var(--ui-text-highlighted)}.home-example pre{max-height:320px;overflow:auto;padding:18px;color:var(--ui-text-highlighted);font:12px/1.75 ui-monospace,SFMono-Regular,Consolas,monospace;white-space:pre}.home-footer{border-top:1px solid var(--ui-border);padding:22px 0;color:var(--ui-text-muted);font-size:12px}.home-footer a:hover{color:var(--ui-text-highlighted)}
@keyframes home-marquee{to{transform:translate3d(-50%,0,0)}}@media(max-width:700px){.home-stats article{padding:15px 12px}.home-stats strong{font-size:24px}}@media(max-width:560px){.home-link{display:none}.home-hero{padding-block:52px}.home-stats{margin:24px 0 44px}.home-stats article{padding:13px 9px}.home-stats span,.home-stats small{font-size:10px}.home-stats strong{font-size:21px}.home-steps{grid-template-columns:1fr;gap:8px}.home-steps article{min-height:0;padding:14px}.home-steps h3{margin-top:8px}.section-heading{align-items:start;flex-direction:column}.home-example-controls{align-items:flex-start;flex-direction:column}.home-languages{width:100%;border-top:1px solid var(--ui-border);padding-top:8px}}
@media(prefers-reduced-motion:reduce){.home-marquee-track,.home-header,.home-primary,.home-secondary{animation:none;transition:none}}
</style>
