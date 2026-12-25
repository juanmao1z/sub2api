<template>
  <div class="space-y-4">
    <section class="surface-card space-y-4 p-5">
      <div class="team-row justify-between">
        <h3 class="team-title">{{ text('usage') }}</h3>
        <DateRangePicker :start-date="range.start_date" :end-date="range.end_date" calendar-days center-range @change="changeRange" />
      </div>
      <p v-if="summaryError" role="alert" class="team-danger">{{ summaryError }}</p>
      <dl v-else-if="summary" class="team-metrics">
        <div><dt>{{ text('requests') }}</dt><dd>{{ summary.requests.toLocaleString() }}</dd></div>
        <div><dt>Tokens</dt><dd>{{ (summary.input_tokens + summary.output_tokens + summary.cache_tokens).toLocaleString() }}</dd></div>
        <div><dt>{{ text('cost') }}</dt><dd>{{ usd(summary.actual_cost) }}</dd></div>
        <div><dt>{{ text('standard') }}</dt><dd>{{ usd(summary.total_cost) }}</dd></div>
      </dl>
    </section>
    <TeamPanel :loading="loadingSummary" :count="summary?.members?.length" :error="summaryError" @retry="refreshSummary">
      <template #tools><h3 class="team-title">{{ text('usageByMember') }}</h3></template>
      <table>
        <thead><tr><th>{{ text('member') }}</th><th>{{ text('requests') }}</th><th>{{ text('input') }}</th><th>{{ text('output') }}</th><th>{{ text('cache') }}</th><th>{{ text('cost') }}</th><th>{{ text('standard') }}</th></tr></thead>
        <tbody>
          <tr v-for="member in summary?.members" :key="member.user_id">
            <td><button class="wrap-anywhere text-left" @click="filterMember(member.user_id)">{{ member.username || member.email }}</button></td>
            <td>{{ member.requests.toLocaleString() }}</td><td>{{ member.input_tokens.toLocaleString() }}</td><td>{{ member.output_tokens.toLocaleString() }}</td><td>{{ member.cache_tokens.toLocaleString() }}</td>
            <td>{{ usd(member.actual_cost) }}</td><td>{{ usd(member.total_cost) }}</td>
          </tr>
        </tbody>
      </table>
    </TeamPanel>
    <TeamPanel :loading="loading" :count="result?.items?.length" :error="error" :result="result" @retry="refresh" @update:page="page = $event">
      <template #tools>
        <h3 class="team-title">{{ text('usageLogs') }}</h3>
        <form class="team-row" @submit.prevent="filterModel">
          <select class="input sm:w-40" :value="userId || ''" :aria-label="text('member')" @change="filterMember(Number(($event.target as HTMLSelectElement).value) || undefined)">
            <option value="">{{ text('all') }}</option>
            <option v-for="member in summary?.members" :key="member.user_id" :value="member.user_id">{{ member.username || member.email }}</option>
          </select>
          <input v-model.trim="search" class="input sm:w-40" type="search" :placeholder="text('model')" :aria-label="text('model')" />
          <button class="btn btn-secondary btn-sm">{{ text('search') }}</button>
        </form>
      </template>
      <table>
        <thead><tr><th>{{ text('time') }}</th><th>{{ text('member') }}</th><th>{{ text('keys') }}</th><th>{{ text('model') }}</th><th>{{ text('input') }}</th><th>{{ text('output') }}</th><th>{{ text('cache') }}</th><th>{{ text('cost') }}</th></tr></thead>
        <tbody>
          <tr v-for="row in result?.items" :key="row.id">
            <td>{{ date(row.created_at) }}</td><td><span class="wrap-anywhere">{{ row.user?.username || row.user?.email || `#${row.user_id}` }}</span></td>
            <td><span class="wrap-anywhere">{{ row.api_key?.name || `#${row.api_key_id}` }}</span></td><td>{{ row.model }}</td>
            <td>{{ row.input_tokens.toLocaleString() }}</td><td>{{ row.output_tokens.toLocaleString() }}</td><td>{{ (row.cache_creation_tokens + row.cache_read_tokens).toLocaleString() }}</td><td>{{ usd(row.actual_cost) }}</td>
          </tr>
        </tbody>
      </table>
    </TeamPanel>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { teamsAPI } from '@/api/teams'
import type { TeamSummary } from '@/types/teams'
import { useTeamText } from '@/features/user/teams/text'
import { useTeamData, usd } from '@/features/user/teams/workspace'
import { formatDateLocalInput, formatDateTimeToMinute as date } from '@/utils/format'
import DateRangePicker from '@/components/common/DateRangePicker.vue'
import TeamPanel from './TeamPanel.vue'

const props = defineProps<{ team: TeamSummary }>()
const text = useTeamText()
const start = new Date()
start.setDate(start.getDate() - 6)
const range = ref({ start_date: formatDateLocalInput(start), end_date: formatDateLocalInput(new Date()) })
const page = ref(1)
const search = ref('')
const model = ref('')
const userId = ref<number>()
const { data: summary, loading: loadingSummary, error: summaryError, refresh: refreshSummary } = useTeamData(range, () => teamsAPI.getUsageSummary(props.team.id, range.value))
const params = computed(() => ({ ...range.value, user_id: userId.value, model: model.value || undefined, page: page.value, page_size: 20 }))
const { data: result, loading, error, refresh } = useTeamData(params, () => teamsAPI.listUsage(props.team.id, params.value))
function changeRange({ startDate, endDate }: { startDate: string; endDate: string }) {
  range.value = { start_date: startDate, end_date: endDate }
  userId.value = undefined
  page.value = 1
}
function filterMember(id?: number) {
  userId.value = id
  page.value = 1
}
function filterModel() {
  model.value = search.value
  page.value = 1
  refresh()
}
</script>
