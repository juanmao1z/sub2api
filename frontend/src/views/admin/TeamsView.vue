<script setup lang="ts">
import { ref } from 'vue'
import AppLayout from '@/components/layout/AppLayout.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Icon from '@/components/icons/Icon.vue'
import { adminTeamsAPI } from '@/api/teams'
import type { AdminTeamListParams, TeamStatus } from '@/types/teams'
import CompactPager from '@/features/admin/collaboration/CompactPager.vue'
import TeamDetail from '@/features/admin/collaboration/TeamDetail.vue'
import { money, useCollaboration } from '@/features/admin/collaboration/copy'
import { useResource } from '@/features/admin/collaboration/useResource'

const { labelFor } = useCollaboration()
const statuses: TeamStatus[] = ['active', 'disabled', 'suspended', 'dissolved']
const size = 20
const page = ref(1)
const draft = ref<AdminTeamListParams>({})
const filters = ref<AdminTeamListParams>({})
const selected = ref<number>()
const lookup = ref(false)
const userID = ref<number | ''>('')
const { data, error, loading, load } = useResource(() => adminTeamsAPI.list({ ...filters.value, page: page.value, page_size: size }))
const { data: memberships, error: lookupError, loading: looking, load: find } = useResource(() => adminTeamsAPI.listUserTeams(Number(userID.value)))

async function refresh(next = page.value) {
  page.value = next
  const result = await load()
  if (result && next > 1 && !result.items?.length) void refresh(Math.max(1, Math.ceil(result.total / size)))
}
function apply() {
  filters.value = { ...draft.value, include_deleted: draft.value.status === 'dissolved' || !!draft.value.include_deleted }
  void refresh(1)
}
function manage(id: number) {
  lookup.value = false
  selected.value = id
}
void refresh()
</script>

<template>
  <AppLayout>
    <section class="collab panel" :aria-label="labelFor('teams')">
      <form class="toolbar p-4" @submit.prevent="apply">
        <input v-model.trim="draft.search" class="input flex-1 basis-56" type="search" :aria-label="labelFor('findTeam')" :placeholder="labelFor('findTeam')" />
        <select v-model="draft.status" class="input !w-auto" :aria-label="labelFor('status')">
          <option :value="undefined">{{ labelFor('all') }}</option>
          <option v-for="key in statuses" :key="key" :value="key">{{ labelFor(key) }}</option>
        </select>
        <label v-if="!draft.status" class="muted inline-flex items-center gap-2"><input v-model="draft.include_deleted" type="checkbox" />{{ labelFor('includeDeleted') }}</label>
        <button class="btn btn-primary"><Icon name="search" size="sm" />{{ labelFor('search') }}</button>
        <button type="button" class="btn" @click="lookup = true"><Icon name="users" size="sm" />{{ labelFor('memberships') }}</button>
        <button type="button" class="btn" :aria-label="labelFor('refresh')" @click="refresh()"><Icon name="refresh" size="sm" /></button>
      </form>
      <p v-if="error" role="alert" class="empty">{{ error }} <button class="btn" @click="refresh()">{{ labelFor('retry') }}</button></p>
      <p v-else-if="loading || !data?.items?.length" class="empty" role="status">{{ labelFor(loading ? 'loading' : 'empty') }}</p>
      <template v-else>
        <div class="overflow-x-auto">
          <table class="rows">
            <thead><tr><th v-for="label in (['team','owner','status','members','keys','balance','daily','monthly','manage'] as const)" :key="label">{{ labelFor(label) }}</th></tr></thead>
            <tbody>
              <tr v-for="row in data.items" :key="row.id">
                <td :data-label="labelFor('team')"><strong>{{ row.name }} <span class="muted">#{{ row.id }}</span></strong></td>
                <td :data-label="labelFor('owner')"><div>{{ row.owner_username || `#${row.owner_user_id}` }}<div class="muted">{{ row.owner_email }}</div></div></td>
                <td :data-label="labelFor('status')"><span class="chip" :data-state="row.status">{{ labelFor(row.status) }}</span></td>
                <td :data-label="labelFor('members')">{{ row.member_count }} / {{ row.max_members }}</td>
                <td :data-label="labelFor('keys')">{{ row.api_key_count }} / {{ row.max_api_keys }}</td>
                <td :data-label="labelFor('balance')"><strong>{{ money(row.balance) }}</strong></td>
                <td :data-label="labelFor('daily')">{{ money(row.daily_usage_usd) }}</td>
                <td :data-label="labelFor('monthly')">{{ money(row.monthly_usage_usd) }}</td>
                <td><button class="btn" @click="manage(row.id)">{{ labelFor('manage') }}</button></td>
              </tr>
            </tbody>
          </table>
        </div>
        <CompactPager :page="page" :size="size" :total="data.total" @change="refresh" />
      </template>
    </section>
    <BaseDialog :show="lookup" :title="labelFor('memberships')" @close="lookup = false">
      <section class="collab space-y-3">
        <form class="toolbar" @submit.prevent="find()">
          <input v-model.number="userID" type="number" class="input flex-1" min="1" max="9007199254740991" required :aria-label="labelFor('userID')" :placeholder="labelFor('userID')" @input="memberships = undefined" />
          <button class="btn btn-primary" :disabled="looking">{{ labelFor('search') }}</button>
        </form>
        <p v-if="lookupError" role="alert" class="danger">{{ lookupError }}</p>
        <p v-else-if="looking || (memberships !== undefined && !memberships?.length)" class="empty">{{ labelFor(looking ? 'loading' : 'empty') }}</p>
        <div v-for="item in memberships" v-else :key="item.team_id" class="toolbar justify-between">
          <div>{{ item.team_name }} · {{ labelFor(item.role) }}<div class="muted">#{{ item.team_id }} · {{ labelFor(item.team_status) }} · {{ money(item.balance) }}</div></div>
          <button class="btn" @click="manage(item.team_id)">{{ labelFor('manage') }}</button>
        </div>
      </section>
    </BaseDialog>
    <TeamDetail v-if="selected" :key="selected" :id="selected" @close="selected = undefined" @changed="refresh()" />
  </AppLayout>
</template>
