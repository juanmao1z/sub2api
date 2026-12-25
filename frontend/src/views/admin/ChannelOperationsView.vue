<template>
  <AppLayout>
    <section class="admin-workspace">
      <div class="admin-toolbar">
        <select v-model="channel" :disabled="busy" class="input max-w-xs" :aria-label="t('adminConsole.channel')" @change="load">
          <option v-for="item in items" :key="item.id" :value="item.id">{{ item.name }}</option>
        </select>
        <button class="btn btn-secondary" :disabled="busy" @click="init">{{ t('adminConsole.refresh') }}</button>
      </div>
      <p v-if="failed" role="alert" class="admin-warning">{{ t('adminConsole.failed') }}</p>
      <p v-else-if="!busy && !items.length" class="admin-muted">{{ t('adminConsole.empty') }}</p>
      <template v-if="state">
        <div class="card space-y-2 p-5 admin-muted">
          <p>{{ t('adminConsole.compat') }}</p>
          <p v-if="windowRange" class="tabular-nums">{{ windowRange.from }} — {{ windowRange.until }}</p>
        </div>
        <section class="card space-y-4 p-5">
          <h2 class="font-semibold">{{ t('adminConsole.upstreams') }}</h2>
          <p class="admin-muted">{{ t('adminConsole.stored') }}</p>
          <form class="admin-toolbar" @submit.prevent="change({ action: 'create_upstream', name: draft })">
            <input v-model.trim="draft" class="input max-w-xs" required :placeholder="t('adminConsole.name')" :disabled="busy" />
            <button class="btn btn-primary" :disabled="busy || !draft">{{ t('adminConsole.add') }}</button>
          </form>
          <form v-for="row in state.upstreams" :key="row.id" class="admin-toolbar" @submit.prevent="change({ action: 'update_upstream', upstream_id: row.id, name: names[row.id] })">
            <input v-model.trim="names[row.id]" class="input max-w-xs" required :disabled="busy" :aria-label="row.name" />
            <button class="btn btn-secondary" :disabled="busy || !names[row.id] || row.name === names[row.id]">{{ t('adminConsole.save') }}</button>
            <button class="btn btn-ghost" type="button" :disabled="busy" @click="change({ action: 'delete_upstream', upstream_id: row.id })">{{ t('adminConsole.remove') }}</button>
          </form>
        </section>
      </template>
    </section>
  </AppLayout>
</template>
<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { list, type Channel } from '@/api/admin/channels'
import { consoleAPI, type ChannelState, type UpstreamChange } from '@/api/admin/console'
import AppLayout from '@/components/layout/AppLayout.vue'
const { t } = useI18n()
const channel = ref<number>()
const items = ref<Channel[]>([])
const state = ref<ChannelState>()
const windowRange = ref<{ from: string; until: string }>()
const draft = ref('')
const names = ref<Record<number, string>>({})
const failed = ref(false)
const busy = ref(false)
async function init() {
  busy.value = true
  failed.value = false
  state.value = undefined
  try {
    items.value = (await list(1, 100)).items
    if (!items.value.some(item => item.id === channel.value)) channel.value = items.value[0]?.id
    if (channel.value) await load()
  } catch { failed.value = true } finally { busy.value = false }
}
async function load() {
  if (!channel.value) return
  busy.value = true
  failed.value = false
  state.value = undefined
  draft.value = ''
  try {
    const [data, snapshot] = await Promise.all([consoleAPI.channel(channel.value), consoleAPI.snapshot(channel.value)])
    state.value = data
    names.value = Object.fromEntries(data.upstreams.map(item => [item.id, item.name]))
    windowRange.value = snapshot
  } catch { failed.value = true } finally { busy.value = false }
}
async function change(action: UpstreamChange) {
  if (busy.value || !state.value || !channel.value) return
  if (action.action === 'delete_upstream' && !window.confirm(t('adminConsole.confirm'))) return
  busy.value = true
  failed.value = false
  try {
    const data = await consoleAPI.changeChannel(channel.value, state.value.revision, action)
    state.value = data
    for (const row of data.upstreams) names.value[row.id] ??= row.name
    if (action.action === 'create_upstream') draft.value = ''
  } catch { failed.value = true } finally { busy.value = false }
}
onMounted(init)
</script>
