<script setup lang="ts">
import { computed, ref } from 'vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import { adminTeamsAPI } from '@/api/teams'
import type { TeamMember, TeamMutableStatus } from '@/types/teams'
import { money, requestID, useCollaboration } from './copy'
import TeamRecords from './TeamRecords.vue'
import TeamSettings from './TeamSettings.vue'
import { useResource } from './useResource'

const props = defineProps<{ id: number }>()
const emit = defineEmits<{ close: []; changed: [] }>()
const { labelFor, date, app, report } = useCollaboration()
const tabs = ['members', 'usage', 'ledger', 'settings'] as const
const tab = ref<typeof tabs[number]>('members')
const { data, loading, error, load } = useResource(() => adminTeamsAPI.getById(props.id))
const team = computed(() => data.value?.team)
const readOnly = computed(() => !!team.value?.deleted_at || team.value?.status === 'dissolved')
const action = ref<'adjust' | 'remove' | 'changeStatus' | 'dissolve'>()
const pending = ref(false)
const target = ref<TeamMember>()
const status = ref<TeamMutableStatus>('active')
const amount = ref<number | ''>('')
const note = ref('')
const confirmation = ref('')
let reference = ''
const amountValid = computed(() => typeof amount.value === 'number' && Number.isFinite(amount.value) && amount.value !== 0 && (team.value?.balance ?? 0) + amount.value >= 0)
const canConfirm = computed(() => {
  switch (action.value) {
    case 'dissolve': return confirmation.value === team.value?.name
    case 'adjust': return amountValid.value
    case 'remove': return target.value && target.value.role !== 'owner'
    case 'changeStatus': return status.value !== team.value?.status
    default: return false
  }
})
function open(kind: NonNullable<typeof action.value>, member?: TeamMember) {
  if (!team.value || readOnly.value || pending.value) return
  target.value = member
  if (team.value.status !== 'dissolved') status.value = team.value.status
  confirmation.value = ''
  amount.value = ''
  note.value = ''
  reference = requestID()
  action.value = kind
}
async function changed() {
  emit('changed')
  await load()
}
async function confirm() {
  if (pending.value || readOnly.value || !canConfirm.value) return
  pending.value = true
  try {
    const id = props.id
    switch (action.value) {
      case 'adjust': {
        const entry = await adminTeamsAPI.adjustBalance(id, { amount: Number(amount.value), note: note.value.trim(), ref_id: reference })
        app.showSuccess(`${labelFor('after')}: ${money(entry.team_balance_after)}`)
        tab.value = 'ledger'
        break
      }
      case 'remove':
        if (!target.value) return
        await adminTeamsAPI.removeMember(id, target.value.user_id)
        app.showSuccess(labelFor('saved'))
        break
      case 'changeStatus':
        await adminTeamsAPI.setStatus(id, status.value)
        app.showSuccess(labelFor('saved'))
        break
      case 'dissolve': {
        const result = await adminTeamsAPI.dissolve(id)
        app.showSuccess(`${labelFor('dissolve_refund')}: ${money(result.refunded_amount)}`)
        emit('changed')
        emit('close')
        return
      }
    }
    action.value = undefined
    await changed()
  } catch (cause) { report(cause) } finally { pending.value = false }
}
void load()
</script>

<template>
  <BaseDialog :show="true" width="wide" :title="`${team?.name || labelFor('team')} #${id}`" :close-on-escape="!pending" :show-close-button="!pending" @close="emit('close')">
    <div class="collab">
      <p v-if="error" role="alert" class="empty">{{ error }} <button class="btn" @click="load()">{{ labelFor('retry') }}</button></p>
      <p v-else-if="!data || !team || loading" role="status" class="empty">{{ labelFor('loading') }}</p>
      <template v-else>
        <div class="toolbar mb-4">
          <span class="chip" :data-state="team.status">{{ labelFor(team.status) }}</span>
          <div class="flex-1 basis-44">
            {{ data.owner_username || data.owner_email }} · #{{ team.owner_user_id }}
            <div class="muted">{{ labelFor('created') }} {{ date(team.created_at) }}</div>
          </div>
          <template v-if="!readOnly">
            <button class="btn" :disabled="pending" @click="open('changeStatus')">{{ labelFor('changeStatus') }}</button>
            <button class="btn btn-primary" :disabled="pending" @click="open('adjust')">{{ labelFor('adjust') }}</button>
          </template>
        </div>
        <div class="panel">
          <div class="metrics">
            <div>{{ labelFor('balance') }}<strong>{{ money(team.balance) }}</strong></div>
            <div>{{ labelFor('frozen') }}<strong>{{ money(team.frozen_balance) }}</strong></div>
            <div>{{ labelFor('members') }}<strong>{{ data.member_count }} / {{ team.max_members }}</strong></div>
            <div>{{ labelFor('keys') }}<strong>{{ data.api_key_count }} / {{ team.max_api_keys }}</strong></div>
          </div>
        </div>
        <nav class="tabs mb-4 mt-2">
          <button v-for="key in tabs" :key="key" :disabled="pending" :aria-pressed="tab === key" @click="tab = key">{{ labelFor(key) }}</button>
        </nav>
        <template v-if="tab === 'members'">
          <p v-if="!data.members?.length" class="empty">{{ labelFor('empty') }}</p>
          <div v-else class="overflow-x-auto">
            <table class="rows">
              <thead><tr><th>{{ labelFor('user') }}</th><th>{{ labelFor('role') }}</th><th>{{ labelFor('status') }}</th><th>{{ labelFor('quota') }}</th><th>{{ labelFor('joined') }}</th><th v-if="!readOnly" /></tr></thead>
              <tbody>
                <tr v-for="member in data.members" :key="member.id">
                  <td :data-label="labelFor('user')"><div>{{ member.username }} #{{ member.user_id }}<div class="muted">{{ member.email }}</div></div></td>
                  <td :data-label="labelFor('role')">{{ labelFor(member.role) }}</td>
                  <td :data-label="labelFor('status')">{{ labelFor(member.status) }}</td>
                  <td :data-label="labelFor('quota')">{{ money(member.quota_used) }} / {{ member.quota_limit ? money(member.quota_limit) : labelFor('unlimited') }}</td>
                  <td :data-label="labelFor('joined')">{{ date(member.joined_at) }}</td>
                  <td v-if="!readOnly"><button v-if="member.role !== 'owner'" class="btn danger" @click="open('remove', member)">{{ labelFor('remove') }}</button></td>
                </tr>
              </tbody>
            </table>
          </div>
        </template>
        <template v-else-if="tab === 'settings'">
          <TeamSettings :team="team" :readonly="readOnly" @busy="pending = $event" @saved="changed" />
          <button v-if="!readOnly" class="btn danger mt-6" :disabled="pending" @click="open('dissolve')">{{ labelFor('dissolve') }}</button>
        </template>
        <TeamRecords v-else :key="tab" :id="id" :kind="tab" />
      </template>
    </div>
  </BaseDialog>
  <BaseDialog :show="!!action" :title="action ? labelFor(action) : ''" width="narrow" :close-on-escape="!pending" :show-close-button="!pending" @close="action = undefined">
    <form v-if="action && team" class="collab space-y-4" @submit.prevent="confirm">
      <strong>{{ team.name }} · #{{ id }}</strong>
      <template v-if="action === 'adjust'">
        <label class="field">{{ labelFor('amount') }}<input v-model.number="amount" type="number" step="any" :min="-team.balance" required class="input" :disabled="pending" /></label>
        <p class="muted">{{ money(team.balance) }} → {{ amountValid ? money(team.balance + Number(amount)) : '—' }}</p>
        <label class="field">{{ labelFor('note') }}<input v-model="note" class="input" maxlength="500" :disabled="pending" /></label>
      </template>
      <label v-else-if="action === 'changeStatus'" class="field">{{ labelFor('status') }}
        <select v-model="status" class="input" :disabled="pending">
          <option v-for="key in (['active', 'disabled', 'suspended'] as const)" :key="key" :value="key">{{ labelFor(key) }}</option>
        </select>
      </label>
      <p v-else-if="action === 'remove'">{{ labelFor('confirmRemove') }} {{ target?.email }} · #{{ target?.user_id }}</p>
      <label v-else class="field">{{ labelFor('confirmName') }}<input v-model="confirmation" class="input" required :disabled="pending" /></label>
      <div class="toolbar justify-end">
        <button type="button" class="btn" :disabled="pending" @click="action = undefined">{{ labelFor('cancel') }}</button>
        <button class="btn" :class="action === 'remove' || action === 'dissolve' ? 'danger' : 'btn-primary'" :disabled="pending || !canConfirm">{{ labelFor(action) }}</button>
      </div>
    </form>
  </BaseDialog>
</template>
