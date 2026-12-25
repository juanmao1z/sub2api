<template>
  <div class="space-y-4">
    <section class="surface-card space-y-4 p-5">
      <dl class="team-metrics">
        <div><dt>{{ text('personal') }}</dt><dd>{{ usd(auth.user?.balance) }}</dd></div>
        <div><dt>{{ text('balance') }}</dt><dd>{{ usd(team.balance) }}</dd></div>
        <div><dt>{{ text('frozen') }}</dt><dd>{{ usd(team.frozen_balance) }}</dd></div>
      </dl>
      <div class="team-row">
        <button class="btn btn-primary" :disabled="team.status !== 'active'" @click="open('deposit')">{{ text('deposit') }}</button>
        <button class="btn btn-secondary" @click="open('withdraw')">{{ text('withdraw') }}</button>
      </div>
    </section>
    <TeamPanel :loading="loading" :count="result?.items?.length" :error="error" :result="result" @retry="refresh" @update:page="page = $event">
      <template #tools><h3 class="team-title">{{ text('ledger') }}</h3></template>
      <table>
        <thead><tr><th>{{ text('time') }}</th><th>{{ text('actions') }}</th><th>{{ text('member') }}</th><th>{{ text('amount') }}</th><th>{{ text('balance') }}</th><th>{{ text('note') }}</th></tr></thead>
        <tbody>
          <tr v-for="item in result?.items" :key="item.id">
            <td>{{ date(item.created_at) }}</td><td>{{ text(item.action) }}</td>
            <td><span class="wrap-anywhere">{{ item.actor_username || item.actor_email || '—' }}</span></td>
            <td :class="item.amount > 0 ? 'text-[var(--ui-success)]' : ''">{{ usd(item.amount) }}</td>
            <td>{{ usd(item.team_balance_after) }}</td><td><span class="wrap-anywhere">{{ item.note }}</span></td>
          </tr>
        </tbody>
      </table>
    </TeamPanel>
    <TeamDialog v-if="action" :title="text(action)" :busy="busy" :verify="action === 'withdraw'" @close="action = undefined" @confirm="pay">
      <p class="team-muted">{{ action === 'deposit' ? `${text('personal')} → ${team.name}` : `${team.name} → ${text('personal')}` }}</p>
      <label>{{ text('amount') }}<input v-model.number="amount" type="number" min="0.0001" step="0.0001" class="input" required /></label>
      <label>{{ text('note') }}<input v-model.trim="note" class="input" maxlength="200" /></label>
    </TeamDialog>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { teamsAPI } from '@/api/teams'
import type { TeamSummary, TeamConfirmation } from '@/types/teams'
import { useTeamText } from '@/features/user/teams/text'
import { useTeamAction, useTeamData, usd } from '@/features/user/teams/workspace'
import { useAuthStore } from '@/stores/auth'
import { formatDateTimeToMinute as date } from '@/utils/format'
import TeamPanel from './TeamPanel.vue'
import TeamDialog from './TeamDialog.vue'

const props = defineProps<{ team: TeamSummary }>()
const emit = defineEmits<{ changed: [] }>()
const auth = useAuthStore()
const text = useTeamText()
const { busy, submit } = useTeamAction()
const page = ref(1)
const { data: result, error, loading, refresh } = useTeamData(page, () => teamsAPI.listLedger(props.team.id, { page: page.value, page_size: 20 }))
const action = ref<'deposit' | 'withdraw'>()
const amount = ref<number>()
const note = ref('')
let reference = ''
function open(kind: 'deposit' | 'withdraw') {
  // Keep the same ledger reference if a network failure requires a retry.
  reference = Array.from(crypto.getRandomValues(new Uint32Array(4))).join('-')
  action.value = kind
  amount.value = undefined
  note.value = ''
}
function pay(confirmation: TeamConfirmation) {
  if (!action.value || !amount.value || amount.value <= 0) return
  const body = { amount: amount.value, note: note.value, ref_id: reference }
  submit(() => action.value === 'deposit' ? teamsAPI.deposit(props.team.id, body) : teamsAPI.withdraw(props.team.id, { ...body, ...confirmation }), () => {
    action.value = undefined
    page.value = 1
    refresh()
    emit('changed')
    void auth.refreshUser().catch(() => undefined)
  })
}
</script>
