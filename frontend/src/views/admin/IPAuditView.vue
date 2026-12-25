<template>
  <AppLayout>
    <div class="admin-workspace">
      <form class="admin-toolbar" @submit.prevent="load">
        <input v-model.trim="filters.ip" class="input max-w-xs" placeholder="IP" aria-label="IP" />
        <select v-model="filters.source" class="input max-w-48" :aria-label="t('adminConsole.source')">
          <option value="">{{ t('adminConsole.source') }}</option>
          <option v-for="source in sources" :key="source.id">{{ source.id }}</option>
        </select>
        <input v-model.trim="filters.state" class="input max-w-40" :placeholder="t('adminConsole.status')" />
        <button class="btn btn-secondary" :disabled="busy">{{ t('adminConsole.search') }}</button>
      </form>
      <p v-if="failed" class="admin-warning" role="alert">{{ t('adminConsole.failed') }}</p>
      <section class="card divide-y divide-[var(--ui-border)]">
        <article v-for="item in rows" :key="item.id" class="admin-toolbar p-4">
          <strong>{{ item.network || item.check_ip }}</strong><span>{{ item.source }}</span><span>{{ item.state }}</span><span class="admin-muted">{{ item.reason }}</span>
          <button v-if="item.can_release && item.id" class="btn btn-secondary ml-auto" :disabled="busy" @click="release(item)">{{ t('adminConsole.release') }}</button>
        </article>
        <p v-if="!rows.length && !failed" role="status" class="p-6 admin-muted">{{ t(busy ? 'adminConsole.loading' : 'adminConsole.empty') }}</p>
      </section>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import { consoleAPI, type AuditItem } from '@/api/admin/console'
const { t } = useI18n()
const filters = reactive({ ip: '', state: '', source: '' })
const rows = ref<AuditItem[]>([])
const sources = ref<{ id: string }[]>([])
const busy = ref(false)
const failed = ref(false)
async function load() {
  if (busy.value) return
  busy.value = true
  failed.value = false
  rows.value = []
  try {
    const data = await consoleAPI.audit({ ...filters })
    rows.value = data.items
    sources.value = data.sources
  } catch { failed.value = true } finally { busy.value = false }
}
async function release(item: AuditItem) {
  const reason = window.prompt(`${t('adminConsole.reason')} · ${item.network || item.id}`)?.trim()
  if (!reason || busy.value || !window.confirm(t('adminConsole.confirm'))) return
  busy.value = true
  try { await consoleAPI.release(item, reason) }
  catch { failed.value = true; return }
  finally { busy.value = false }
  await load()
}
onMounted(load)
</script>
