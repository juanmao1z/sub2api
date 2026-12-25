<template>
  <div class="space-y-4">
    <section v-if="team.my_role !== 'member' && team.my_status === 'active'" class="surface-card max-w-2xl p-5">
      <h3 class="team-title mb-4">{{ text('settings') }}</h3>
      <TeamForm :key="team.updated_at" :team="team" @saved="emit('changed')" />
    </section>
    <div class="surface-card team-row justify-between p-5" data-testid="team-danger-zone">
      <span>{{ team.name }}</span>
      <button class="btn btn-secondary team-danger" @click="show = true">{{ text(action) }}</button>
    </div>
    <TeamDialog v-if="show" :title="text(action)" :busy="busy" :verify="action === 'dissolve'" destructive @close="show = false" @confirm="confirm">
      <strong>{{ team.name }}</strong>
    </TeamDialog>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRouter } from 'vue-router'
import { teamsAPI } from '@/api/teams'
import { useAuthStore } from '@/stores/auth'
import type { TeamSummary, TeamConfirmation } from '@/types/teams'
import { useTeamText } from '@/features/user/teams/text'
import { useTeamAction } from '@/features/user/teams/workspace'
import TeamForm from './TeamForm.vue'
import TeamDialog from './TeamDialog.vue'

const props = defineProps<{ team: TeamSummary }>()
const emit = defineEmits<{ changed: [] }>()
const auth = useAuthStore()
const router = useRouter()
const text = useTeamText()
const { busy, submit } = useTeamAction()
const show = ref(false)
const action = computed(() => props.team.my_role === 'owner' ? 'dissolve' : 'leave')
function confirm(body: TeamConfirmation) {
  submit<unknown>(() => action.value === 'dissolve' ? teamsAPI.dissolve(props.team.id, body) : teamsAPI.leave(props.team.id), () => {
    show.value = false
    if (action.value === 'dissolve') void auth.refreshUser().catch(() => undefined)
    router.replace('/teams')
  })
}
</script>
