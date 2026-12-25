<template>
  <AppLayout>
    <section class="admin-workspace">
      <div class="admin-toolbar">
        <select v-if="traffic" v-model="period" class="input max-w-48" :aria-label="t('adminConsole.summary')" :disabled="busy" @change="load">
          <option v-for="(days, key) in periods" :key="key" :value="key">{{ t('adminConsole.days', { count: days }) }}</option>
        </select>
        <button class="btn btn-secondary" :disabled="busy" @click="load">{{ t('adminConsole.refresh') }}</button>
      </div>
      <div class="card space-y-3 p-5">
        <p v-if="busy" role="status">{{ t('adminConsole.loading') }}</p>
        <p v-else-if="failed" role="alert" class="admin-warning">{{ t('adminConsole.failed') }}</p>
        <template v-else>
          <p class="admin-muted">{{ t('adminConsole.compat') }}</p>
          <template v-if="range">
            <h2 class="font-medium">{{ t('adminConsole.summary') }}</h2>
            <p class="tabular-nums">{{ format(range.start) }} — {{ format(range.end) }}</p>
            <p class="admin-muted">{{ t('adminConsole.checked') }} · {{ format(range.checked) }}</p>
          </template>
          <p v-else>{{ t('adminConsole.connections') }} · {{ count || '—' }}</p>
        </template>
      </div>
      <div v-if="traffic" class="card p-5">
        <form class="admin-toolbar" @submit.prevent="search">
          <input v-model.trim="query" class="input max-w-xs" :placeholder="t('adminConsole.keySearch')" />
          <input v-model.number="user" type="number" min="1" class="input max-w-40" :placeholder="t('adminConsole.userId')" />
          <button class="btn btn-primary" :disabled="searching || (!query && !user)">{{ t('adminConsole.search') }}</button>
        </form>
        <p v-if="searchFailed" role="alert" class="admin-warning">{{ t('adminConsole.failed') }}</p>
        <p v-else-if="keys?.length === 0" class="admin-muted mt-4">{{ t('adminConsole.empty') }}</p>
        <ul class="divide-y divide-[var(--ui-border)]">
          <li v-for="key in keys" :key="key.id" class="admin-toolbar py-3"><span class="admin-muted">#{{ key.id }}</span>{{ key.name }}<span class="ml-auto">{{ t('adminConsole.userId') }} · {{ key.user_id }}</span></li>
        </ul>
      </div>
    </section>
  </AppLayout>
</template>
<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { consoleAPI, type KeyResult } from '@/api/admin/console'
import AppLayout from '@/components/layout/AppLayout.vue'
const { t, locale } = useI18n()
const route = useRoute()
const traffic = computed(() => route.path === '/admin/traffic')
const periods = { day: 1, week: 7, month: 30, year: 365 }
const period = ref('month')
const busy = ref(false)
const failed = ref(false)
const range = ref<Awaited<ReturnType<typeof consoleAPI.traffic>>>()
const count = ref(0)
const query = ref('')
const user = ref<number | ''>('')
const keys = ref<KeyResult[]>()
const searching = ref(false)
const searchFailed = ref(false)
const format = (value: string) => new Date(value).toLocaleString(locale.value)
let version = 0
async function load() {
  const request = ++version
  busy.value = true
  failed.value = false
  range.value = undefined
  try {
    if (traffic.value) {
      const data = await consoleAPI.traffic(period.value)
      if (version === request) range.value = data
    } else count.value = (await consoleAPI.connections()).length
  } catch { if (version === request) failed.value = true }
  finally { if (version === request) busy.value = false }
}
async function search() {
  if (searching.value || (!query.value && !user.value)) return
  searching.value = true
  searchFailed.value = false
  keys.value = undefined
  try { keys.value = await consoleAPI.keys(query.value, user.value || undefined) }
  catch { searchFailed.value = true } finally { searching.value = false }
}
watch(traffic, load, { immediate: true })
</script>
