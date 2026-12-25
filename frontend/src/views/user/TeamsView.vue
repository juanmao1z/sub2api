<template>
  <AppLayout>
    <div class="teams-page space-y-5">
      <p v-if="!enabled" class="surface-card team-state">{{ text(app.publicSettingsLoaded ? 'unavailable' : 'loading') }}</p>
      <template v-else>
        <div class="team-row justify-between">
          <p class="team-muted">{{ text('intro') }}</p>
          <div class="team-row">
            <button :aria-label="text('refresh')" class="btn btn-secondary btn-icon" :disabled="loading" @click="refresh"><Icon name="refresh" /></button>
            <button class="btn btn-primary" @click="creating = true"><Icon name="plus" size="sm" />{{ text('create') }}</button>
          </div>
        </div>
        <p v-if="error" class="surface-card team-state" role="alert">{{ error }}</p>
        <p v-else-if="loading && !data" class="surface-card team-state" role="status">{{ text('loading') }}</p>
        <section v-if="data?.invitations?.length" class="surface-card p-5">
          <h2 class="team-title mb-3">{{ text('invitations') }} · {{ data.invitations.length }}</h2>
          <div v-for="item in data.invitations" :key="item.id" class="team-row py-2">
            <span class="team-icon"><Icon name="mail" /></span>
            <div class="min-w-0 flex-1">
              <strong>{{ item.team_name || `#${item.team_id}` }}</strong> · {{ text(item.role) }}
              <p class="team-muted text-xs">{{ item.inviter_name }} · {{ text('expires') }} {{ date(item.expires_at) }}</p>
            </div>
            <button class="btn btn-secondary btn-sm" :disabled="busy" @click="submit(() => teamsAPI.declineInvitation(item.id), refresh)">{{ text('decline') }}</button>
            <button class="btn btn-primary btn-sm" :disabled="busy" @click="submit(() => teamsAPI.acceptInvitationById(item.id), result => open(result.team_id))">{{ text('join') }}</button>
          </div>
        </section>
        <div v-if="data?.teams?.length" class="grid gap-4 md:grid-cols-2 2xl:grid-cols-3">
          <RouterLink v-for="team in data.teams" :key="team.id" class="surface-card team-tile flex flex-col gap-4 p-5" :to="`/teams/${team.id}`">
            <div class="team-row">
              <span class="team-icon"><Icon name="users" /></span>
              <h2 class="team-title min-w-0 flex-1">{{ team.name }}</h2>
              <span class="team-pill">{{ text(team.my_role) }}</span>
            </div>
            <p v-if="team.description" class="team-muted line-clamp-2">{{ team.description }}</p>
            <dl class="team-metrics mt-auto">
              <div><dt>{{ text('members') }}</dt><dd>{{ team.member_count }} / {{ team.max_members }}</dd></div>
              <div><dt>{{ text('keys') }}</dt><dd>{{ team.api_key_count }} / {{ team.max_api_keys }}</dd></div>
            </dl>
            <div class="team-row justify-between text-xs">
              <span>{{ text(team.status) }} · {{ team.balance == null ? text('myQuota') : text('balance') }} {{ usd(team.balance ?? team.my_quota_used) }}</span>
              <Icon name="arrowRight" size="sm" />
            </div>
          </RouterLink>
        </div>
        <div v-else-if="data" class="surface-card team-state space-y-4">
          <span class="team-icon"><Icon name="users" /></span>
          <h2 class="team-title">{{ text('none') }}</h2>
          <button class="btn btn-secondary" @click="creating = true">{{ text('create') }}</button>
        </div>
        <BaseDialog :show="creating" :title="text('create')" @close="creating = false">
          <TeamForm v-if="creating" @saved="open($event.id)" />
        </BaseDialog>
      </template>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { teamsAPI } from '@/api/teams'
import { useAppStore } from '@/stores/app'
import { formatDateTimeToMinute as date } from '@/utils/format'
import { useTeamText } from '@/features/user/teams/text'
import { useTeamAction, useTeamData, useTeamGate, usd } from '@/features/user/teams/workspace'
import AppLayout from '@/components/layout/AppLayout.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Icon from '@/components/icons/Icon.vue'
import TeamForm from '@/components/user/teams/TeamForm.vue'

const app = useAppStore()
const router = useRouter()
const text = useTeamText()
const enabled = useTeamGate()
const creating = ref(false)
const { busy, submit } = useTeamAction()
const { data, error, loading, refresh } = useTeamData(() => 'teams', async () => {
  const [teams, invitations] = await Promise.all([teamsAPI.list(), teamsAPI.listMyInvitations()])
  return { teams, invitations }
}, enabled)
function open(id: number) {
  creating.value = false
  router.push(`/teams/${id}`)
}
</script>

<style scoped>
.team-tile { transition: border-color var(--motion-dur-fast); }
.team-tile:hover { border-color: var(--ui-border-accented); }
</style>
