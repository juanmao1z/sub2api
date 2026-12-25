<script setup lang="ts">
import { ref } from 'vue'
import { adminTeamsAPI } from '@/api/teams'
import type { TeamDateRange } from '@/types/teams'
import { useCollaboration, money } from './copy'
import { useResource } from './useResource'
import CompactPager from './CompactPager.vue'

const props = defineProps<{ id: number; kind: 'usage' | 'ledger' }>()
const { labelFor, date } = useCollaboration()
const size = 10
const page = ref(1)
const draft = ref<TeamDateRange>({})
const range = ref<TeamDateRange>({})
const { data, error, loading, load } = useResource(async () => {
  const params = { page: page.value, page_size: size }
  if (props.kind === 'ledger') return { ledger: await adminTeamsAPI.listLedger(props.id, params) }
  const [summary, usage] = await Promise.all([
    adminTeamsAPI.getUsageSummary(props.id, range.value),
    adminTeamsAPI.listUsage(props.id, { ...params, ...range.value })
  ])
  return { summary, usage }
})
function refresh(next: number) {
  page.value = next
  void load()
}
function filter() {
  range.value = { ...draft.value }
  refresh(1)
}
refresh(1)
</script>

<template>
  <div class="space-y-4">
    <form v-if="kind === 'usage'" class="toolbar" @submit.prevent="filter">
      <label class="field flex-1">{{ labelFor('start') }}<input v-model="draft.start_date" type="date" class="input" :max="draft.end_date" /></label>
      <label class="field flex-1">{{ labelFor('end') }}<input v-model="draft.end_date" type="date" class="input" :min="draft.start_date" /></label>
      <button class="btn self-end">{{ labelFor('filter') }}</button>
    </form>
    <p v-if="error" role="alert" class="empty">{{ error }} <button class="btn" @click="load()">{{ labelFor('retry') }}</button></p>
    <p v-else-if="loading || !data" class="empty" role="status">{{ labelFor('loading') }}</p>
    <template v-else>
      <div v-if="data.summary" class="panel">
        <div class="metrics">
          <div>{{ labelFor('requests') }}<strong>{{ data.summary.requests }}</strong></div>
          <div>{{ labelFor('tokens') }}<strong>{{ data.summary.input_tokens }} / {{ data.summary.output_tokens }}</strong></div>
          <div>{{ labelFor('cache') }}<strong>{{ data.summary.cache_tokens }}</strong></div>
          <div>{{ labelFor('cost') }}<strong>{{ money(data.summary.actual_cost) }}</strong></div>
        </div>
        <details v-if="data.summary.members?.length" class="p-3">
          <summary>{{ labelFor('members') }} · {{ data.summary.members.length }}</summary>
          <div v-for="item in data.summary.members" :key="item.user_id" class="toolbar justify-between pt-2">
            <span>{{ item.username || item.email }} #{{ item.user_id }}</span>
            <span>{{ item.requests }} {{ labelFor('requests') }} · {{ money(item.actual_cost) }}</span>
          </div>
        </details>
      </div>
      <div class="overflow-x-auto">
        <table v-if="data.usage?.items?.length" class="rows">
          <thead><tr><th>{{ labelFor('time') }}</th><th>{{ labelFor('user') }}</th><th>{{ labelFor('model') }}</th><th>{{ labelFor('tokens') }}</th><th>{{ labelFor('cost') }}</th></tr></thead>
          <tbody>
            <tr v-for="row in data.usage.items" :key="row.id">
              <td :data-label="labelFor('time')">{{ date(row.created_at) }}</td>
              <td :data-label="labelFor('user')">{{ row.user?.username || row.user?.email }} #{{ row.user_id }}</td>
              <td :data-label="labelFor('model')">{{ row.model }}</td>
              <td :data-label="labelFor('tokens')">{{ row.input_tokens }} / {{ row.output_tokens }}</td>
              <td :data-label="labelFor('cost')">{{ money(row.actual_cost) }}</td>
            </tr>
          </tbody>
        </table>
        <table v-else-if="data.ledger?.items?.length" class="rows">
          <thead><tr><th>{{ labelFor('time') }}</th><th>{{ labelFor('actor') }}</th><th>{{ labelFor('action') }}</th><th>{{ labelFor('change') }}</th><th>{{ labelFor('after') }}</th><th>{{ labelFor('note') }}</th></tr></thead>
          <tbody>
            <tr v-for="row in data.ledger.items" :key="row.id">
              <td :data-label="labelFor('time')">{{ date(row.created_at) }}</td>
              <td :data-label="labelFor('actor')">{{ row.actor_username || row.actor_email }} #{{ row.actor_user_id }}</td>
              <td :data-label="labelFor('action')">{{ labelFor(row.action || row.entry_type) }}</td>
              <td :data-label="labelFor('change')">{{ money(row.amount) }}</td>
              <td :data-label="labelFor('after')">{{ money(row.team_balance_after) }}</td>
              <td :data-label="labelFor('note')">{{ row.note || '—' }}</td>
            </tr>
          </tbody>
        </table>
        <p v-else class="empty">{{ labelFor('empty') }}</p>
      </div>
      <CompactPager :page="page" :size="size" :total="data.usage?.total ?? data.ledger?.total ?? 0" @change="refresh" />
    </template>
  </div>
</template>
