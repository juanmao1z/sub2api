<template>
  <AppLayout>
    <section class="admin-workspace">
      <div class="admin-toolbar">
        <input v-model.trim="query" class="input max-w-xs" :placeholder="t('adminConsole.search')" />
        <button class="btn btn-secondary" :disabled="busy" @click="load">{{ t('adminConsole.refresh') }}</button>
        <RouterLink v-if="!quality" to="/admin/channels/pricing" class="btn btn-secondary ml-auto">{{ t('nav.channelPricing') }}</RouterLink>
      </div>
      <p v-if="failed" role="alert" class="admin-warning">{{ t('adminConsole.failed') }}</p>
      <p v-if="busy" role="status">{{ t('adminConsole.loading') }}</p>
      <div v-else-if="quality" class="card divide-y divide-[var(--ui-border)]">
        <article v-for="group in filtered" :key="group.id" class="admin-toolbar p-4">
          <span class="admin-muted">#{{ group.id }}</span><strong>{{ group.name }}</strong><span>{{ group.platform }}</span>
          <span class="ml-auto admin-muted">{{ t(!states.has(group.id) ? 'adminConsole.inherit' : states.get(group.id) ? 'adminConsole.enabled' : 'adminConsole.disabled') }}</span>
          <button class="btn btn-secondary" :disabled="saving !== undefined" @click="toggle(group.id)">{{ t(states.get(group.id) ? 'adminConsole.disabled' : 'adminConsole.enabled') }}</button>
        </article>
      </div>
      <div v-else-if="rows.length" class="table-container overflow-x-auto">
        <table class="admin-grid">
          <thead><tr><th v-for="key in columns" :key="key">{{ t(`adminConsole.${key}`) }}</th></tr></thead>
          <tbody><tr v-for="(model, index) in rows" :key="index">
            <td>{{ model.name }}</td><td>{{ model.channel }}</td><td>{{ model.platform }}</td>
            <td>{{ price(model.pricing?.input_price) }}</td><td>{{ price(model.pricing?.output_price) }}</td><td>{{ price(model.pricing?.cache_read_price) }}</td>
            <td>{{ model.pricing?.fast_multiplier ?? '—' }}</td><td>{{ model.pricing?.ultrafast_multiplier ?? '—' }}</td>
          </tr></tbody>
        </table>
      </div>
      <p v-if="!busy && !failed && !(quality ? filtered.length : rows.length)" class="admin-muted">{{ t('adminConsole.empty') }}</p>
    </section>
  </AppLayout>
</template>
<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { consoleAPI, type ModelChannel } from '@/api/admin/console'
import { getAllIncludingInactive } from '@/api/admin/groups'
import AppLayout from '@/components/layout/AppLayout.vue'
const { t, locale } = useI18n()
const route = useRoute()
const quality = computed(() => route.path === '/admin/quality-check/groups')
const groups = ref<Awaited<ReturnType<typeof getAllIncludingInactive>>>([])
const channels = ref<ModelChannel[]>([])
const states = ref(new Map<number, boolean>())
const query = ref('')
const busy = ref(false)
const failed = ref(false)
const saving = ref<number>()
const columns = ['model', 'channel', 'platform', 'input', 'output', 'cache', 'fast', 'ultrafast']
const matches = (text: string) => text.toLowerCase().includes(query.value.toLowerCase())
const filtered = computed(() => groups.value.filter(g => matches(`${g.id} ${g.name} ${g.platform}`)))
const rows = computed(() => {
  const items = channels.value.flatMap(ch => ch.models.map(m => ({ ...m, channel: ch.name })))
    .filter(m => matches(`${m.name} ${m.channel} ${m.platform}`))
  if (route.path === '/admin/model-comparison') items.sort((a, b) => a.name.localeCompare(b.name) || (a.pricing?.input_price ?? Infinity) - (b.pricing?.input_price ?? Infinity))
  return items
})
const price = (value?: number | null) => value == null ? '—' : (value * 1e6).toLocaleString(locale.value, { maximumFractionDigits: 8 })
let version = 0
async function load() {
  const request = ++version
  busy.value = true
  failed.value = false
  groups.value = []
  channels.value = []
  try {
    if (quality.value) {
      const [all, overrides] = await Promise.all([getAllIncludingInactive(), consoleAPI.quality()])
      if (request !== version) return
      groups.value = all
      states.value = new Map(overrides.map(item => [item.id, item.enabled]))
    } else channels.value = await consoleAPI.plaza()
  } catch { if (version === request) failed.value = true }
  finally { if (version === request) busy.value = false }
}
async function toggle(id: number) {
  const enabled = !states.value.get(id)
  saving.value = id
  failed.value = false
  try { await consoleAPI.updateQuality(id, enabled); states.value.set(id, enabled) }
  catch { failed.value = true } finally { saving.value = undefined }
}
watch(quality, load, { immediate: true })
</script>
