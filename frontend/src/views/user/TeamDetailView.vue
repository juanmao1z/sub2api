<template>
  <AppLayout>
    <template #badges><span v-if="team" data-testid="workspace-role-badge" class="badge badge-gray">{{ text(team.my_role) }}</span></template>
    <div class="teams-page team-workspace space-y-4">
      <div class="team-row">
        <RouterLink data-testid="workspace-back-btn" class="btn btn-secondary btn-sm" to="/teams"><Icon name="arrowLeft" size="sm" />{{ text('teams') }}</RouterLink>
        <select v-if="teams?.length" class="input max-w-xs flex-1" data-testid="workspace-team-switcher" :aria-label="text('team')" :value="id" @change="router.push(`/teams/${($event.target as HTMLSelectElement).value}`)">
          <option v-for="item in teams" :key="item.id" :value="item.id">{{ item.name }}</option>
        </select>
        <button class="btn btn-secondary btn-icon ml-auto" data-testid="workspace-refresh-btn" :disabled="loading || !enabled" :aria-label="text('refresh')" @click="reload"><Icon name="refresh" /></button>
      </div>
      <p v-if="!enabled" class="surface-card team-state">{{ text(app.publicSettingsLoaded ? 'unavailable' : 'loading') }}</p>
      <p v-else-if="error" class="surface-card team-state" role="alert" data-testid="team-workspace-error">{{ error }}</p>
      <template v-else-if="team">
        <section class="surface-card space-y-4 p-5">
          <div class="team-row">
            <span class="team-icon"><Icon name="users" /></span>
            <div class="min-w-0 flex-1"><h2 class="team-title">{{ team.name }}</h2><p class="team-muted text-xs">{{ team.description }}</p></div>
            <span class="team-pill">{{ text(team.status) }} · {{ text(team.my_role) }}</span>
          </div>
          <dl class="team-metrics signal-balance-strip">
            <div v-if="team.balance != null"><dt>{{ text('balance') }}</dt><dd>{{ usd(team.balance) }}</dd></div>
            <div><dt>{{ text('myQuota') }}</dt><dd>{{ usd(team.my_quota_used) }} / {{ team.my_quota_limit ? usd(team.my_quota_limit) : text('noLimit') }}</dd></div>
            <div><dt>{{ text('daily') }}</dt><dd>{{ usd(team.daily_usage_usd) }} <small v-if="team.daily_limit_usd != null">/ {{ usd(team.daily_limit_usd) }}</small></dd></div>
            <div><dt>{{ text('monthly') }}</dt><dd>{{ usd(team.monthly_usage_usd) }} <small v-if="team.monthly_limit_usd != null">/ {{ usd(team.monthly_limit_usd) }}</small></dd></div>
          </dl>
        </section>
        <nav class="workspace-tabs" data-testid="workspace-tabs-bar" :aria-label="team.name">
          <button v-for="name in tabs" :key="name" :aria-pressed="panel === name" @click="selectTab(name)">{{ text(name) }}</button>
        </nav>
        <component :is="panels[panel]" :key="`${team.id}:${panel}:${revision}`" :team="team" :data-testid="`team-panel-${panel}`" @changed="refreshSummary" />
      </template>
      <div v-else class="surface-card team-state" role="status">{{ text('loading') }}</div>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { teamsAPI } from '@/api/teams'
import { useAppStore } from '@/stores/app'
import { useTeamText } from '@/features/user/teams/text'
import { useTeamData, useTeamGate, usd } from '@/features/user/teams/workspace'
import AppLayout from '@/components/layout/AppLayout.vue'
import Icon from '@/components/icons/Icon.vue'
import TeamMembers from '@/components/user/teams/TeamMembers.vue'
import TeamInvitations from '@/components/user/teams/TeamInvitations.vue'
import TeamKeys from '@/components/user/teams/TeamKeys.vue'
import TeamWallet from '@/components/user/teams/TeamWallet.vue'
import TeamUsage from '@/components/user/teams/TeamUsage.vue'
import TeamSettings from '@/components/user/teams/TeamSettings.vue'

const panels = { members: TeamMembers, invitations: TeamInvitations, keys: TeamKeys, wallet: TeamWallet, usage: TeamUsage, settings: TeamSettings }
type Panel = keyof typeof panels
const app = useAppStore()
const text = useTeamText()
const route = useRoute()
const router = useRouter()
const enabled = useTeamGate()
const id = computed(() => Number(route.params.id))
const selected = ref<Panel>('members')
const revision = ref(0)
watch([id, () => route.query?.tab], ([, tab]) => {
  selected.value = typeof tab === 'string' && Object.prototype.hasOwnProperty.call(panels, tab) ? tab as Panel : 'members'
}, { immediate: true })
function selectTab(tab: Panel) {
  selected.value = tab
  router.replace({ query: { ...route.query, tab } })
}
const { data: team, loading, error, refresh } = useTeamData(id, () => teamsAPI.getById(id.value), enabled)
const { data: teams, refresh: refreshList } = useTeamData(() => 'switcher', teamsAPI.list, enabled)
const tabs = computed<Panel[]>(() => team.value?.my_role === 'member' || team.value?.my_status !== 'active'
  ? ['members', 'keys', 'usage', 'settings'] : ['members', 'invitations', 'keys', 'wallet', 'usage', 'settings'])
const panel = computed<Panel>(() => tabs.value.includes(selected.value) ? selected.value : 'members')
function refreshSummary() {
  refresh()
  refreshList()
}
function reload() {
  revision.value++
  refreshSummary()
}
</script>

<style scoped>
.workspace-tabs { display: flex; gap: .25rem; padding: .25rem; border: 1px solid var(--ui-border); background: var(--ui-bg-muted); border-radius: var(--radius-card); }
.workspace-tabs button { flex: 1; color: var(--ui-text-muted); font-weight: 500; padding: .625rem .25rem; border-radius: var(--radius-control); transition: background var(--motion-dur-fast); }
.workspace-tabs button:hover { color: var(--ui-text-highlighted); }
.workspace-tabs button[aria-pressed=true] { color: var(--ui-text-highlighted); background: var(--ui-bg); box-shadow: 0 0 0 1px var(--ui-border); }
@media(max-width:639px) { .workspace-tabs { display: grid; grid-template-columns: repeat(3, minmax(0,1fr)); } .workspace-tabs button { min-height: 44px; } }
</style>
