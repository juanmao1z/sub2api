<template>
  <div>
    <TeamPanel :loading="loading" :error="error" :count="result?.items?.length" :result="result" @retry="refresh" @update:page="page = $event">
      <template #tools>
        <h3 class="team-title">{{ text('keys') }} · {{ team.api_key_count }} / {{ team.max_api_keys }}</h3>
        <form class="team-row" @submit.prevent="filter">
          <input v-model.trim="search" class="input sm:w-48" type="search" :placeholder="text('search')" :aria-label="text('search')" />
          <button class="btn btn-secondary btn-sm">{{ text('search') }}</button>
          <button v-if="canCreate" class="btn btn-primary btn-sm" type="button" @click="open('newKey')"><Icon name="plus" size="sm" />{{ text('newKey') }}</button>
        </form>
      </template>
      <table>
        <thead><tr><th>{{ text('keys') }}</th><th>{{ text('member') }}</th><th>{{ text('group') }}</th><th>{{ text('status') }}</th><th>{{ text('quota') }}</th><th>{{ text('expires') }}</th><th>{{ text('actions') }}</th></tr></thead>
        <tbody>
          <tr v-for="key in result?.items" :key="key.id">
            <td><span class="wrap-anywhere">{{ key.name }}<br /><code class="team-muted">{{ key.key_masked }}</code></span></td>
            <td><span class="wrap-anywhere">{{ key.user?.username || key.user?.email || `#${key.user_id}` }}</span></td>
            <td><span class="wrap-anywhere">{{ key.group?.name || text('noGroup') }}</span></td>
            <td><span class="team-pill">{{ key.status === 'active' || key.status === 'inactive' ? text(key.status) : key.status }}</span></td>
            <td>{{ usd(key.quota_used) }} / {{ key.quota ? usd(key.quota) : text('noLimit') }}</td>
            <td>{{ key.expires_at ? date(key.expires_at) : '—' }}</td>
            <td>
              <template v-if="team.my_status === 'active'">
                <button @click="open('edit', key)">{{ text('edit') }}</button>
                <button @click="open('rotate', key)">{{ text('rotate') }}</button>
                <button class="team-danger" @click="open('delete', key)">{{ text('delete') }}</button>
              </template>
            </td>
          </tr>
        </tbody>
      </table>
    </TeamPanel>
    <TeamDialog v-if="action" :title="text(action)" :busy="busy" :verify="action === 'newKey' || action === 'rotate'" :destructive="action === 'delete' || action === 'rotate'" @close="action = undefined" @confirm="save">
      <template v-if="editing">
        <label>{{ text('name') }}<input v-model.trim="name" maxlength="100" class="input" required /></label>
        <label>{{ text('group') }}
          <select v-model="group" class="input" :disabled="!!groupError || loadingGroups">
            <option v-if="!current?.group_id" :value="null">{{ text('noGroup') }}</option>
            <option v-if="current?.group_id && !groups?.some(item => item.id === current?.group_id)" :value="current.group_id">{{ current.group?.name || `#${current.group_id}` }}</option>
            <option v-for="item in groups" :key="item.id" :value="item.id">{{ item.name }}</option>
          </select>
        </label>
        <p v-if="groupError" class="team-danger" role="alert">{{ groupError }}</p>
        <label>{{ text('quota') }}<input v-model.number="quota" type="number" min="0" step="any" required class="input" /></label>
        <p class="team-muted text-xs">{{ text('quotaHelp') }}</p>
        <label v-if="action === 'newKey'">{{ text('days') }}<input v-model.number="days" type="number" min="1" :placeholder="text('noLimit')" class="input" /></label>
        <label v-else-if="!current?.risk_disabled && (current?.status === 'active' || current?.status === 'inactive')">{{ text('status') }}<select v-model="status" class="input"><option value="active">{{ text('active') }}</option><option value="inactive">{{ text('inactive') }}</option></select></label>
      </template>
      <strong v-else>{{ current?.name }} · {{ current?.key_masked }}</strong>
    </TeamDialog>
    <TeamCopyDialog v-if="secret" :title="text('keys')" :value="secret" @close="secret = ''" />
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { teamsAPI } from '@/api/teams'
import { userGroupsAPI } from '@/api/groups'
import type { TeamSummary, TeamConfirmation, TeamAPIKey } from '@/types/teams'
import { useTeamText } from '@/features/user/teams/text'
import { useTeamAction, useTeamData, usd } from '@/features/user/teams/workspace'
import { formatDateTimeToMinute as date } from '@/utils/format'
import Icon from '@/components/icons/Icon.vue'
import TeamPanel from './TeamPanel.vue'
import TeamDialog from './TeamDialog.vue'
import TeamCopyDialog from './TeamCopyDialog.vue'

const props = defineProps<{ team: TeamSummary }>()
const emit = defineEmits<{ changed: [] }>()
const text = useTeamText()
const { busy, submit } = useTeamAction()
const canCreate = computed(() => props.team.status === 'active' && props.team.my_status === 'active' && (props.team.allow_member_key_creation || props.team.my_role !== 'member'))
const page = ref(1)
const search = ref('')
const query = ref('')
const params = computed(() => ({ search: query.value || undefined, page: page.value, page_size: 20 }))
const { data: result, error, loading, refresh } = useTeamData(params, () => teamsAPI.listApiKeys(props.team.id, params.value))
type Action = 'newKey' | 'edit' | 'rotate' | 'delete'
const action = ref<Action>()
const editing = computed(() => action.value === 'newKey' || action.value === 'edit')
const { data: groups, loading: loadingGroups, error: groupError } = useTeamData(() => 'groups', userGroupsAPI.getAvailable, editing)
const current = ref<TeamAPIKey>()
const name = ref('')
const quota = ref(0)
const group = ref<number | null>(null)
const status = ref<'active' | 'inactive'>('active')
const days = ref<number | ''>('')
const secret = ref('')
function filter() {
  query.value = search.value
  page.value = 1
  refresh()
}
function open(kind: Action, key?: TeamAPIKey) {
  action.value = kind
  current.value = key
  name.value = key?.name || ''
  quota.value = key?.quota || 0
  group.value = key?.group_id ?? null
  status.value = key?.status === 'inactive' ? 'inactive' : 'active'
  days.value = ''
}
function save({ verification }: TeamConfirmation) {
  const id = props.team.id
  const key = current.value
  const kind = action.value
  const body = { name: name.value, quota: quota.value }
  submit(async () => {
    if (kind === 'newKey') return teamsAPI.createApiKey(id, { ...body, group_id: group.value, expires_in_days: days.value || undefined, verification })
    if (!key) throw new Error(text('error'))
    if (kind === 'rotate') return teamsAPI.updateApiKey(id, key.id, { regenerate_key: true, verification })
    if (kind === 'delete') {
      await teamsAPI.deleteApiKey(id, key.id)
      return
    }
    return teamsAPI.updateApiKey(id, key.id, {
      ...body, group_id: group.value === key.group_id ? undefined : group.value,
      status: !key.risk_disabled && ['active', 'inactive'].includes(key.status) && key.status !== status.value ? status.value : undefined
    })
  }, response => {
    if (kind === 'newKey' || kind === 'rotate') secret.value = response?.key || ''
    if (kind === 'delete' && page.value > 1 && result.value?.items?.length === 1) page.value--
    action.value = undefined
    refresh()
    emit('changed')
  })
}

</script>
