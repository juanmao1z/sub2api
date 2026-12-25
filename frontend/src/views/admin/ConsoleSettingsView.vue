<template>
  <AppLayout>
    <section class="admin-workspace">
      <nav class="admin-toolbar">
        <RouterLink v-for="(label, path) in tabs" :key="path" class="btn btn-secondary" :to="`/admin/settings/${path}`" :aria-current="section === path ? 'page' : undefined">{{ t(`adminConsole.${label}`) }}</RouterLink>
        <RouterLink class="btn btn-secondary" to="/admin/ip-audit">{{ t('adminConsole.audit') }}</RouterLink>
      </nav>
      <p v-if="failed" role="alert" class="admin-warning">{{ t('adminConsole.failed') }} <button class="btn" @click="load">{{ t('adminConsole.refresh') }}</button></p>
      <p v-if="loading" role="status">{{ t('adminConsole.loading') }}</p>
      <form v-else-if="values" class="card max-w-3xl p-5" @submit.prevent="save">
        <fieldset :disabled="saving" class="space-y-5">
          <legend class="font-semibold">{{ t(`adminConsole.${tabs[section]}`) }}</legend>
          <p v-if="section === 'theme'" class="admin-muted">{{ t('adminConsole.settingsHint') }}</p>
          <label v-for="key in fields[section]" :key="key" class="flex flex-wrap items-center justify-between gap-2">
            {{ t(`adminConsole.${key}`) }}
            <textarea v-if="key === 'ips'" v-model="ips" class="input" rows="5" />
            <textarea v-else-if="key === 'message'" :value="String(values[key] ?? '')" @input="values[key] = ($event.target as HTMLTextAreaElement).value" class="input" rows="3" />
            <input v-else-if="typeof values[key] === 'boolean'" v-model="values[key]" type="checkbox" class="size-4" />
            <input v-else-if="typeof values[key] === 'number'" v-model.number="values[key]" required type="number" :min="limits[key]?.[0] ?? 1" :max="limits[key]?.[1]" :step="key === 'theme_radius' ? 0.01 : 1" class="input max-w-48" />
            <input v-else v-model.trim="values[key]" required class="input max-w-xs" />
          </label>
          <button class="btn btn-primary" type="submit">{{ t('adminConsole.save') }}</button>
        </fieldset>
      </form>
    </section>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute } from 'vue-router'
import AppLayout from '@/components/layout/AppLayout.vue'
import { consoleAPI, type Policy, type PolicyValues } from '@/api/admin/console'
import { useAppStore } from '@/stores/app'

const { t } = useI18n()
const route = useRoute()
const app = useAppStore()
const tabs = { theme: 'theme', 'gateway-ip-notice': 'gateway', 'key-rotation-risk-ack': 'rotation', 'admin-auth-probe': 'probe' }
const fields: Record<Policy, string[]> = {
  theme: ['theme_primary', 'theme_neutral', 'theme_radius', 'theme_font', 'theme_default_mode'],
  'gateway-ip-notice': ['enabled', 'ips', 'message', 'rpm', 'auto_add_enabled', 'sharing_window_minutes', 'sharing_threshold', 'key_disable_enabled'],
  'key-rotation-risk-ack': ['enabled', 'hours'],
  'admin-auth-probe': ['enabled', 'threshold', 'distinct_paths', 'window_minutes', 'cooldown_minutes']
}
const limits: Record<string, number[]> = { theme_radius: [0, 2], rpm: [1, 100000], sharing_window_minutes: [1, 1440], sharing_threshold: [2, 100], hours: [1, 720] }
const section = computed<Policy>(() => route.path === '/admin/ip-risk' ? 'gateway-ip-notice' : route.path.split('/').pop() as Policy)
const values = ref<PolicyValues>()
const ips = ref('')
const loading = ref(false)
const saving = ref(false)
const failed = ref(false)
let version = 0
function apply(data: PolicyValues) {
  values.value = data
  ips.value = Array.isArray(data.ips) ? data.ips.join('\n') : ''
}
async function load() {
  const request = ++version
  loading.value = true
  failed.value = false
  values.value = undefined
  try {
    const data = await consoleAPI.policy(section.value)
    if (version === request) apply(data)
  } catch {
    if (version === request) failed.value = true
  } finally {
    if (version === request) loading.value = false
  }
}
async function save() {
  if (!values.value || saving.value) return
  const request = version
  const payload = { ...values.value }
  if (section.value === 'gateway-ip-notice') payload.ips = ips.value.split(/\r?\n/).map(ip => ip.trim()).filter(Boolean)
  saving.value = true
  failed.value = false
  try {
    const data = await consoleAPI.savePolicy(section.value, payload)
    if (version === request) {
      apply(data)
      app.showSuccess(t('adminConsole.saved'))
    }
  } catch {
    if (version === request) failed.value = true
  } finally { saving.value = false }
}
watch(section, load, { immediate: true })
</script>

