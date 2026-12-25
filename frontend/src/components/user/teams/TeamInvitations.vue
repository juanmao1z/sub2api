<template>
  <div>
    <TeamPanel :loading="loading" :count="result?.items?.length" :error="error" :result="result" @retry="refresh" @update:page="page = $event">
      <template #tools>
        <h3 class="team-title">{{ text('invitations') }}</h3>
        <button class="btn btn-primary btn-sm" :disabled="team.status !== 'active'" @click="start"><Icon name="plus" size="sm" />{{ text('invite') }}</button>
      </template>
      <table>
        <thead><tr><th>{{ text('invite') }}</th><th>{{ text('role') }}</th><th>{{ text('uses') }}</th><th>{{ text('expires') }}</th><th>{{ text('status') }}</th><th>{{ text('actions') }}</th></tr></thead>
        <tbody>
          <tr v-for="item in result?.items" :key="item.id">
            <td><span class="wrap-anywhere">{{ item.invitee_email || `${text('link')} · ${item.token_prefix}…` }}</span></td>
            <td>{{ text(item.role) }}</td><td>{{ item.used_count }} / {{ item.max_uses }}</td><td>{{ date(item.expires_at) }}</td>
            <td><span class="team-pill">{{ text(item.status) }}</span></td>
            <td><button v-if="item.status === 'pending'" class="team-danger" @click="revoke = item">{{ text('revoke') }}</button></td>
          </tr>
        </tbody>
      </table>
    </TeamPanel>
    <TeamDialog v-if="creating" :title="text('invite')" :busy="busy" @close="creating = false" @confirm="invite">
      <label>{{ text('invite') }}<select v-model="kind" class="input"><option value="direct">{{ text('direct') }}</option><option value="link">{{ text('link') }}</option></select></label>
      <label v-if="kind === 'direct'">{{ text('email') }}<input v-model.trim="email" type="email" class="input" required /></label>
      <label v-else>{{ text('uses') }}<input v-model.number="uses" class="input" type="number" min="1" max="1000" required /></label>
      <label>{{ text('role') }}<select v-model="role" class="input"><option value="member">{{ text('member') }}</option><option value="admin">{{ text('admin') }}</option></select></label>
      <label>{{ text('hours') }}<input v-model.number="hours" type="number" class="input" min="1" max="720" required /></label>
      <label>{{ text('quota') }}<input v-model.number="quota" class="input" type="number" min="0" step="any" required /></label>
      <p class="team-muted text-xs">{{ text('quotaHelp') }}</p>
    </TeamDialog>
    <TeamDialog v-if="revoke" :title="text('revoke')" destructive :busy="busy" @close="revoke = undefined" @confirm="cancelInvite(revoke.id)">
      {{ revoke.invitee_email || `${revoke.token_prefix}…` }}
    </TeamDialog>
    <TeamCopyDialog v-if="link" :title="text('link')" :value="link" @close="link = ''" />
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { teamsAPI } from '@/api/teams'
import type { TeamSummary, TeamInvitation } from '@/types/teams'
import { useTeamText } from '@/features/user/teams/text'
import { useTeamAction, useTeamData } from '@/features/user/teams/workspace'
import { formatDateTimeToMinute as date } from '@/utils/format'
import Icon from '@/components/icons/Icon.vue'
import TeamPanel from './TeamPanel.vue'
import TeamDialog from './TeamDialog.vue'
import TeamCopyDialog from './TeamCopyDialog.vue'

const props = defineProps<{ team: TeamSummary }>()
const text = useTeamText()
const { busy, submit } = useTeamAction()
const page = ref(1)
const { data: result, error, loading, refresh } = useTeamData(page, () => teamsAPI.listInvitations(props.team.id, { page: page.value, page_size: 20 }))
const creating = ref(false)
const link = ref('')
const revoke = ref<TeamInvitation>()
const role = ref<'admin' | 'member'>('member')
const kind = ref<'direct' | 'link'>('direct')
const email = ref('')
const uses = ref(1)
const hours = ref(168)
const quota = ref(0)
function start() {
  kind.value = 'direct'
  role.value = 'member'
  email.value = ''
  uses.value = 1
  hours.value = 168
  quota.value = 0
  creating.value = true
}
function invite() {
  submit(() => teamsAPI.createInvitation(props.team.id, {
    invite_type: kind.value, role: role.value, expires_in_hours: hours.value, quota_limit: quota.value,
    ...(kind.value === 'link' ? { max_uses: uses.value } : { invitee_email: email.value })
  }), result => {
    creating.value = false
    if (result.invite_type === 'link' && result.token) link.value = `${window.location.origin}/teams/invite/${encodeURIComponent(result.token)}`
    page.value = 1
    refresh()
  })
}
function cancelInvite(id: number) {
  submit(() => teamsAPI.revokeInvitation(props.team.id, id), () => {
    revoke.value = undefined
    refresh()
  })
}
</script>
