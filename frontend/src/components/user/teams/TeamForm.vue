<template>
  <form class="team-form space-y-4" @submit.prevent="save">
    <label>{{ text('name') }}<input v-model.trim="name" class="input" maxlength="100" required /></label>
    <label>{{ text('description') }}<textarea v-model.trim="description" class="input" maxlength="1000" rows="3" /></label>
    <div class="team-fields">
      <label>{{ text('maxMembers') }}<input v-model.number="members" class="input" type="number" min="1" max="10000" required /></label>
      <label>{{ text('maxKeys') }}<input v-model.number="keys" class="input" type="number" min="1" max="10000" required /></label>
      <label>{{ text('dailyLimit') }}<input v-model.number="daily" class="input" type="number" min="0" step="any" :placeholder="text('noLimit')" /></label>
      <label>{{ text('monthlyLimit') }}<input v-model.number="monthly" class="input" type="number" min="0" step="any" :placeholder="text('noLimit')" /></label>
    </div>
    <label class="team-row"><input v-model="allowKeys" type="checkbox" />{{ text('allowKeys') }}</label>
    <button class="btn btn-primary w-full" :disabled="busy || !name">{{ text(team ? 'save' : 'create') }}</button>
  </form>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { teamsAPI } from '@/api/teams'
import type { TeamSummary } from '@/types/teams'
import { useTeamAction } from '@/features/user/teams/workspace'
import { useTeamText } from '@/features/user/teams/text'

const props = defineProps<{ team?: TeamSummary }>()
const emit = defineEmits<{ saved: [team: TeamSummary] }>()
const text = useTeamText()
const { busy, submit } = useTeamAction()
const name = ref(props.team?.name ?? '')
const description = ref(props.team?.description ?? '')
const members = ref(props.team?.max_members ?? 20)
const keys = ref(props.team?.max_api_keys ?? 50)
const daily = ref<number | ''>(props.team?.daily_limit_usd ?? '')
const monthly = ref<number | ''>(props.team?.monthly_limit_usd ?? '')
const allowKeys = ref(props.team?.allow_member_key_creation ?? true)

function save() {
  if (!name.value) return
  const body = {
    name: name.value, description: description.value, max_members: members.value, max_api_keys: keys.value,
    daily_limit_usd: daily.value === '' ? undefined : daily.value,
    monthly_limit_usd: monthly.value === '' ? undefined : monthly.value,
    allow_member_key_creation: allowKeys.value
  }
  submit(() => props.team ? teamsAPI.update(props.team.id, {
    ...body, clear_daily_limit: daily.value === '', clear_monthly_limit: monthly.value === ''
  }) : teamsAPI.create(body), (team) => emit('saved', team))
}
</script>
