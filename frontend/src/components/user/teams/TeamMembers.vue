<template>
  <TeamPanel :loading="loading" :count="data?.length" :error="error" @retry="refresh">
    <template #tools><h3 class="team-title">{{ text('members') }} · {{ team.member_count }} / {{ team.max_members }}</h3></template>
    <table>
      <thead><tr><th>{{ text('member') }}</th><th>{{ text('role') }}</th><th>{{ text('status') }}</th><th>{{ text('quota') }}</th><th v-if="canManage">{{ text('actions') }}</th></tr></thead>
      <tbody>
        <tr v-for="member in data" :key="member.user_id">
          <td><span class="wrap-anywhere">{{ member.username }}<br /><small class="team-muted">{{ member.email }}</small></span></td>
          <td>{{ text(member.role) }}</td><td><span class="team-pill">{{ text(member.status) }}</span></td>
          <td>{{ usd(member.quota_used) }} / {{ member.quota_limit ? usd(member.quota_limit) : text('noLimit') }}</td>
          <td v-if="canManage">
            <template v-if="member.role !== 'owner' && (team.my_role === 'owner' || member.role === 'member')">
              <button @click="open(member, 'edit')">{{ text('edit') }}</button>
              <button @click="open(member, 'reset')">{{ text('reset') }}</button>
              <button v-if="team.my_role === 'owner' && member.status === 'active'" @click="open(member, 'transfer')">{{ text('transfer') }}</button>
              <button class="team-danger" @click="open(member, 'remove')">{{ text('remove') }}</button>
            </template>
          </td>
        </tr>
      </tbody>
    </table>
    <TeamDialog v-if="target" :title="text(action)" :busy="busy" :verify="action === 'transfer'" :destructive="action !== 'edit'" @close="target = undefined" @confirm="save">
      <strong>{{ target.username || target.email }}</strong>
      <template v-if="action === 'edit'">
        <label>{{ text('role') }}<select v-model="role" class="input"><option value="member">{{ text('member') }}</option><option value="admin">{{ text('admin') }}</option></select></label>
        <label>{{ text('status') }}<select v-model="status" class="input"><option value="active">{{ text('active') }}</option><option value="suspended">{{ text('suspended') }}</option></select></label>
        <label>{{ text('quota') }}<input v-model.number="quota" class="input" required type="number" min="0" step="any" /></label>
        <p class="team-muted text-xs">{{ text('quotaHelp') }}</p>
      </template>
    </TeamDialog>
  </TeamPanel>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { teamsAPI } from '@/api/teams'
import type { TeamSummary, TeamMember, TeamConfirmation } from '@/types/teams'
import { useTeamText } from '@/features/user/teams/text'
import { useTeamAction, useTeamData, usd } from '@/features/user/teams/workspace'
import TeamPanel from './TeamPanel.vue'
import TeamDialog from './TeamDialog.vue'

const props = defineProps<{ team: TeamSummary }>()
const emit = defineEmits<{ changed: [] }>()
const text = useTeamText()
const canManage = computed(() => props.team.my_role !== 'member' && props.team.my_status === 'active')
const { data, loading, error, refresh } = useTeamData(() => props.team.id, () => teamsAPI.listMembers(props.team.id))
const { busy, submit } = useTeamAction()
type Action = 'edit' | 'remove' | 'reset' | 'transfer'
const action = ref<Action>('edit')
const target = ref<TeamMember>()
const role = ref<'admin' | 'member'>('member')
const status = ref<TeamMember['status']>('active')
const quota = ref(0)
function open(member: TeamMember, kind: Action) {
  action.value = kind
  target.value = member
  role.value = member.role === 'admin' ? 'admin' : 'member'
  status.value = member.status
  quota.value = member.quota_limit
}
function save(body: TeamConfirmation) {
  if (!target.value || !canManage.value) return
  const id = props.team.id
  const uid = target.value.user_id
  submit<unknown>(() => {
    switch (action.value) {
      case 'edit': return teamsAPI.updateMember(id, uid, { role: role.value, status: status.value, quota_limit: quota.value })
      case 'reset': return teamsAPI.resetMemberQuota(id, uid)
      case 'remove': return teamsAPI.removeMember(id, uid)
      case 'transfer': return teamsAPI.transferOwnership(id, { target_user_id: uid, ...body })
    }
  }, () => {
    target.value = undefined
    refresh()
    emit('changed')
  })
}
</script>
