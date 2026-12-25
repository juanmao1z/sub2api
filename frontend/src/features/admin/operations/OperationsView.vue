<script setup lang="ts">
import { computed, onBeforeUnmount, ref, shallowRef, watch } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import { accountPage } from './accounts'
import { automationPage } from './automation'
import { mihomoPage, serverlessPage, upstreamPage } from './network'
import { capturePage, grantsPage, guardPage, penaltyPage } from './policies'
import { parse, remove, separator, type Action, type Cell, type Page, type Text, type Values } from './forms'
import OperationsTable from './OperationsTable.vue'

const { locale } = useI18n()
const route = useRoute()
const tr = (zh: string, en: string) => locale.value.startsWith('zh') ? zh : en
const label = (text: Text) => tr(...text)
const path = computed(() => route.path.replace(/^\/admin\//, '').replace(/\/$/, ''))
const tabs: Record<string, Record<string, Text>> = {
  'account-ops': { '': ['概览', 'Overview'], channels: ['通知渠道', 'Channels'], records: ['告警记录', 'Records'], rules: ['阈值规则', 'Rules'] },
  'request-captures': { '': ['任务记录', 'Tasks'], settings: ['存储设置', 'Settings'], small: ['小请求', 'Small requests'] },
  mihomo: { '': ['概览', 'Overview'], dynamic: ['动态代理', 'Dynamic proxies'], kernel: ['内核设置', 'Kernel'], nodes: ['节点', 'Nodes'] }
}
const links = computed(() => {
  const root = path.value.split('/')[0]
  return Object.entries(tabs[root] ?? {}).map(([suffix, title]) => ({ title, to: `/admin/${root}${suffix ? '/' + suffix : ''}` }))
})
const page = shallowRef<Page>()
const loading = ref(false)
const failed = ref(false)
const saving = ref(false)
const current = shallowRef<Action>()
const draft = ref<Record<string, string | number | boolean>>({})
const error = ref('')
let controller: AbortController | undefined

function fetchPage(signal: AbortSignal) {
  switch (path.value.split('/')[0]) {
    case 'account-ops': return accountPage(path.value, signal)
    case 'ops-automation': return automationPage(signal)
    case 'credential-guard': return guardPage(signal)
    case 'excel-grants': return grantsPage(signal)
    case 'serverless': return serverlessPage(signal)
    case 'security-penalties': return penaltyPage(signal)
    case 'request-captures': return capturePage(path.value, signal)
    case 'upstream-monitor': return upstreamPage(signal)
    case 'mihomo': return mihomoPage(path.value, signal)
    default: throw new Error('Unknown operations view')
  }
}
function close() {
  current.value = undefined
  draft.value = {}
  error.value = ''
}
async function load() {
  controller?.abort()
  controller = new AbortController()
  const { signal } = controller
  close()
  saving.value = false
  loading.value = true
  failed.value = false
  page.value = undefined
  try {
    const data = await fetchPage(signal)
    if (!signal.aborted) page.value = data
  } catch {
    if (!signal.aborted) failed.value = true
  } finally {
    if (!signal.aborted) loading.value = false
  }
}
watch([path, locale], load, { immediate: true })
onBeforeUnmount(() => controller?.abort())
function open(action: Action) {
  if (saving.value) return
  current.value = action
  draft.value = Object.fromEntries(action.fields.map(f => [f.key, typeof f.initial === 'string' && masked(f.initial) ? '' : f.initial]))
  error.value = ''
}
async function save() {
  const action = current.value
  const signal = controller?.signal
  if (!action || saving.value || signal?.aborted) return
  const values: Values = {}
  for (const f of action.fields) {
    try {
      values[f.key] = parse(f, draft.value[f.key])
    } catch {
      error.value = `${tr('请检查', 'Check')}: ${label(f.label)}`
      return
    }
  }
  saving.value = true
  error.value = ''
  try {
    await action.submit(values)
    if (!signal?.aborted) await load()
  } catch {
    if (!signal?.aborted) {
      for (const f of action.fields) {
        if (f.type === 'secret') draft.value[f.key] = ''
      }
      error.value = tr('未能保存。请检查输入并重试。敏感字段需重新填写。', 'Unable to save. Check the values and re-enter any sensitive fields before retrying.')
    }
  } finally {
    if (!signal?.aborted) saving.value = false
  }
}
function masked(value: string) {
  return /\w+:\/\/|\bBearer\s|\bsk-[\w-]{8,}|(?:token|password|secret|api[_-]?key)\s*[:=]/i.test(value)
}
function display(value: Cell) {
  if (typeof value === 'boolean') return value ? tr('是', 'Yes') : tr('否', 'No')
  if (typeof value === 'number') return String(value)
  if (typeof value !== 'string' || !value.trim()) return '—'
  if (masked(value)) return '••••'
  return value
}
</script>

<template>
  <AppLayout>
    <div class="ops-space" :aria-busy="loading">
      <header class="ops-toolbar">
        <nav v-if="links.length" :aria-label="tr('页面导航', 'Section navigation')">
          <RouterLink v-for="link in links" :key="link.to" :to="link.to">{{ label(link.title) }}</RouterLink>
        </nav>
        <RouterLink v-else class="ops-home" to="/admin/ops-center">← {{ tr('运维中心', 'Operations center') }}</RouterLink>
        <button type="button" :disabled="loading || saving" @click="load">{{ tr('刷新', 'Refresh') }}</button>
      </header>
      <div v-if="failed" class="ops-panel ops-error" role="alert">{{ tr('无法加载数据，请刷新重试。', 'Could not load data. Refresh to retry.') }}</div>
      <div v-else-if="loading" class="ops-panel" role="status">{{ tr('正在加载…', 'Loading…') }}</div>
      <template v-else-if="page">
        <p class="ops-note">{{ label(page.note) }}</p>
        <OperationsTable v-for="s in page.sections" :key="s.title[1]" :section="s" :display="display" :tr="tr" @open="open" />
      </template>
    </div>
    <BaseDialog :show="!!current" :title="current ? label(current.title) : ''" :show-close-button="!saving" :close-on-escape="!saving" @close="close">
      <form v-if="current" id="operations-form" class="ops-space" autocomplete="off" @submit.prevent="save">
        <p v-if="current.warning" class="ops-note">{{ display(label(current.warning)) }}</p>
        <label v-for="field in current.fields" :key="field.key" :class="{ 'ops-check': field.type === 'switch' }">
          <span>{{ label(field.label) }}</span>
          <input v-if="field.type === 'switch'" v-model="draft[field.key]" :name="field.key" type="checkbox" />
          <select v-else-if="field.type === 'select'" v-model="draft[field.key]" :name="field.key" required>
            <option v-for="o in field.options" :key="o" :value="masked(o) ? '' : o">{{ display(o) }}</option>
          </select>
          <input v-else v-model="draft[field.key]" :name="field.key" :required="field.required"
            :autocomplete="field.type === 'secret' ? 'new-password' : 'off'"
            :type="field.type === 'secret' ? 'password' : field.type === 'decimal' || field.type === 'number' ? 'number' : field.type === 'email' ? 'email' : 'text'"
            :step="field.type === 'decimal' ? 'any' : undefined" :min="field.min" :max="field.max" />
          <small v-if="field.type === 'list' || field.type === 'ids'">{{ label(separator) }}</small>
        </label>
        <p v-if="error" class="ops-error" role="alert">{{ error }}</p>
      </form>
      <template #footer>
        <div class="ops-space ops-buttons">
          <button type="button" :disabled="saving" @click="close">{{ tr('取消', 'Cancel') }}</button>
          <button type="submit" form="operations-form" :class="current?.title === remove ? 'ops-error' : 'ops-command'" :disabled="saving">
            {{ saving ? tr('提交中…', 'Submitting…') : current?.title === remove ? label(remove) : tr('保存', 'Save') }}
          </button>
        </div>
      </template>
    </BaseDialog>
  </AppLayout>
</template>

<style src="./operations.css"></style>
