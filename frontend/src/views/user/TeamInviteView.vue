<template>
  <component :is="auth.isAuthenticated ? AppLayout : AuthLayout">
    <section class="teams-page mx-auto max-w-xl">
      <div class="surface-card space-y-4 p-5">
        <p v-if="!enabled" class="team-muted">{{ text(app.publicSettingsLoaded ? 'unavailable' : 'loading') }}</p>
        <p v-else-if="loading" role="status">{{ text('loading') }}</p>
        <div v-else-if="error" class="space-y-3" role="alert">
          <p>{{ error }}</p><button class="btn btn-secondary" @click="refresh">{{ text('refresh') }}</button>
        </div>
        <template v-else-if="invite">
          <div class="team-row"><span class="team-icon"><Icon name="users" /></span><p>{{ invite.inviter_name }} {{ text('invited') }}</p></div>
          <div data-testid="invite-preview-card" class="space-y-2 rounded-xl bg-[var(--ui-bg-muted)] p-4">
            <h2 class="team-title">{{ invite.team_name }}</h2>
            <p v-if="invite.team_description">{{ invite.team_description }}</p>
            <p class="team-muted text-xs">{{ text(invite.role) }} · {{ text('expires') }} {{ date(invite.expires_at) }}</p>
          </div>
          <RouterLink v-if="auth.isAuthenticated && invite.already_member" class="btn btn-primary w-full" :to="`/teams/${invite.team_id}`">{{ text('open') }}</RouterLink>
          <p v-else-if="!invite.valid" class="team-muted">{{ text('invalid') }}</p>
          <RouterLink v-else-if="!auth.isAuthenticated" class="btn btn-primary w-full" :to="{ path: '/login', query: { redirect: route.path } }">{{ text('login') }}</RouterLink>
          <button v-else class="btn btn-primary w-full" :disabled="busy" @click="accept">{{ text('join') }}</button>
        </template>
      </div>
    </section>
  </component>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { teamsAPI } from '@/api/teams'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'
import { useTeamText } from '@/features/user/teams/text'
import { useTeamAction, useTeamData, useTeamGate } from '@/features/user/teams/workspace'
import { formatDateTimeToMinute as date } from '@/utils/format'
import Icon from '@/components/icons/Icon.vue'
import AppLayout from '@/components/layout/AppLayout.vue'
import AuthLayout from '@/components/layout/AuthLayout.vue'

const app = useAppStore()
const auth = useAuthStore()
const text = useTeamText()
const enabled = useTeamGate()
const router = useRouter()
const route = useRoute()
const token = computed(() => String(route.params.token))
const { busy, submit } = useTeamAction()
const { data: invite, error, loading, refresh } = useTeamData(token, () => teamsAPI.previewInvitation(token.value), enabled)
function accept() {
  if (!auth.isAuthenticated || !invite.value?.valid) return
  const current = token.value
  submit(() => teamsAPI.acceptInvitationByToken(current), result => {
    if (current === token.value) router.replace(`/teams/${result.team_id}`)
  })
}
</script>
