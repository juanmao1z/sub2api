<script setup lang="ts">
import { ref } from 'vue'
import { adminTeamsAPI } from '@/api/teams'
import type { Team, UpdateTeamRequest } from '@/types/teams'
import { useCollaboration } from './copy'

const props = defineProps<{ team: Team; readonly: boolean }>()
const emit = defineEmits<{ busy: [value: boolean]; saved: [] }>()
const { labelFor, app, report } = useCollaboration()
const saving = ref(false)
const draft = ref({ ...props.team })
const daily = ref<number | ''>(props.team.daily_limit_usd ?? '')
const monthly = ref<number | ''>(props.team.monthly_limit_usd ?? '')
async function save() {
  if (saving.value || props.readonly || !draft.value.name.trim()) return
  const { name, description, max_members, max_api_keys, allow_member_key_creation } = draft.value
  const body: UpdateTeamRequest = {
    name: name.trim(), description: description.trim(), max_members, max_api_keys, allow_member_key_creation
  }
  if (daily.value === '') body.clear_daily_limit = true
  else body.daily_limit_usd = daily.value
  if (monthly.value === '') body.clear_monthly_limit = true
  else body.monthly_limit_usd = monthly.value
  saving.value = true
  emit('busy', true)
  try {
    await adminTeamsAPI.update(props.team.id, body)
    app.showSuccess(labelFor('saved'))
    emit('saved')
  } catch (cause) { report(cause) } finally {
    saving.value = false
    emit('busy', false)
  }
}
</script>

<template>
  <form @submit.prevent="save">
    <fieldset class="grid min-w-0 gap-4 sm:grid-cols-2" :disabled="saving || readonly">
      <label class="field sm:col-span-2">{{ labelFor('team') }}<input v-model="draft.name" required maxlength="100" class="input" /></label>
      <label class="field sm:col-span-2">{{ labelFor('description') }}<textarea v-model="draft.description" maxlength="1000" class="input" /></label>
      <label class="field">{{ labelFor('maxMembers') }}<input v-model.number="draft.max_members" class="input" type="number" min="1" max="10000" required /></label>
      <label class="field">{{ labelFor('maxKeys') }}<input v-model.number="draft.max_api_keys" class="input" type="number" min="1" max="10000" required /></label>
      <label class="field">{{ labelFor('dailyLimit') }}<input v-model.number="daily" class="input" type="number" step="any" min="0" :placeholder="labelFor('unlimited')" /></label>
      <label class="field">{{ labelFor('monthlyLimit') }}<input v-model.number="monthly" class="input" type="number" step="any" min="0" :placeholder="labelFor('unlimited')" /></label>
      <label class="toolbar"><input v-model="draft.allow_member_key_creation" type="checkbox" />{{ labelFor('allowKeys') }}</label>
      <button v-if="!readonly" class="btn btn-primary justify-self-end" :disabled="!draft.name.trim()">{{ labelFor('save') }}</button>
    </fieldset>
  </form>
</template>
