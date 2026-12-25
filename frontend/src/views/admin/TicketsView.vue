<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import AppLayout from '@/components/layout/AppLayout.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Icon from '@/components/icons/Icon.vue'
import { adminTicketsAPI } from '@/api/tickets'
import type { AdminTicketListParams, TicketDetail } from '@/types/tickets'
import CompactPager from '@/features/admin/collaboration/CompactPager.vue'
import TicketComposer from '@/features/admin/collaboration/TicketComposer.vue'
import TicketThread from '@/features/admin/collaboration/TicketThread.vue'
import { useCollaboration } from '@/features/admin/collaboration/copy'
import { categories, priorities, statuses } from '@/features/admin/collaboration/ticketOptions'
import { useResource } from '@/features/admin/collaboration/useResource'

const route = useRoute()
const router = useRouter()
const selected = computed(() => Number(route.params.id) || 0)
const { labelFor, date } = useCollaboration()
const tabs = ['all', 'ongoing', 'unread', 'closed'] as const
const tab = ref<typeof tabs[number]>('all')
const create = ref(false)
const sending = ref(false)
const size = 15
const page = ref(1)
const draft = ref<AdminTicketListParams>({})
const filters = ref<AdminTicketListParams>({})
const ownerMode = ref<'all' | 'unassigned' | 'id'>('all')
const owner = ref<number | ''>('')
const { data: stats, load: count, error: statsError } = useResource(adminTicketsAPI.stats)
const counts = computed(() => stats.value && ({
  all: stats.value.total, ongoing: stats.value.total - stats.value.closed,
  unread: stats.value.unread, closed: stats.value.closed
}))
const { data, loading, error, load } = useResource(() => adminTicketsAPI.list({
  ...filters.value, page: page.value, page_size: size,
  status: tab.value === 'all' ? filters.value.status : tab.value === 'ongoing' ? 'active' : tab.value
}))
async function refresh(next = page.value) {
  page.value = next
  void count()
  const result = await load()
  if (result && next > Math.max(1, result.pages)) void refresh(Math.max(1, result.pages))
}
function apply() {
  filters.value = { ...draft.value, assigned_to: ownerMode.value === 'id' ? Number(owner.value) : ownerMode.value }
  void refresh(1)
}
function choose(key: typeof tabs[number]) {
  tab.value = key
  draft.value.status = undefined
  filters.value.status = undefined
  void refresh(1)
}
function created(detail: TicketDetail) {
  create.value = false
  draft.value = {}
  filters.value = {}
  ownerMode.value = 'all'
  choose('all')
  void router.push(`/admin/tickets/${detail.ticket.id}`)
}
watch(statsError, value => { if (value) stats.value = undefined })
void refresh()
</script>

<template>
  <AppLayout>
    <section class="collab space-y-4" :aria-label="labelFor('tickets')">
      <div class="toolbar justify-between" :class="{ 'max-md:!hidden': selected }">
        <div class="tabs">
          <button v-for="key in tabs" :key="key" :aria-pressed="key === tab" @click="choose(key)">
            {{ labelFor(key) }} <span class="chip">{{ counts?.[key] ?? '—' }}</span>
          </button>
        </div>
        <div class="toolbar">
          <button class="btn" :aria-label="labelFor('refresh')" @click="refresh()"><Icon name="refresh" size="sm" /></button>
          <button class="btn btn-primary" @click="create = true"><Icon name="plus" size="sm" />{{ labelFor('newTicket') }}</button>
        </div>
      </div>
      <p v-if="statsError" class="danger" role="alert">{{ statsError }}</p>
      <div class="panel grid md:grid-cols-[minmax(17.5rem,32%)_minmax(0,1fr)]">
        <aside class="min-w-0 md:border-r md:border-[var(--ui-border)]" :class="{ 'max-md:hidden': selected }">
          <form class="space-y-2 p-3" @submit.prevent="apply">
            <div class="flex gap-2">
              <input v-model.trim="draft.search" type="search" class="input" :placeholder="labelFor('findTicket')" :aria-label="labelFor('findTicket')" />
              <button class="btn" :aria-label="labelFor('search')"><Icon name="search" size="sm" /></button>
            </div>
            <details>
              <summary class="text-xs">{{ labelFor('filter') }}</summary>
              <div class="mt-2 grid grid-cols-2 gap-2">
                <select v-model="draft.category" class="input" :aria-label="labelFor('category')">
                  <option :value="undefined">{{ labelFor('category') }}</option>
                  <option v-for="key in categories" :key="key" :value="key">{{ labelFor(key) }}</option>
                </select>
                <select v-model="draft.priority" class="input" :aria-label="labelFor('priority')">
                  <option :value="undefined">{{ labelFor('priority') }}</option>
                  <option v-for="key in priorities" :key="key" :value="key">{{ labelFor(key) }}</option>
                </select>
                <select v-if="tab === 'all'" v-model="draft.status" class="input" :aria-label="labelFor('status')">
                  <option :value="undefined">{{ labelFor('status') }}</option>
                  <option v-for="key in statuses" :key="key" :value="key">{{ labelFor(key) }}</option>
                </select>
                <select v-model="ownerMode" class="input" :aria-label="labelFor('assigned')">
                  <option value="all">{{ labelFor('assigned') }}</option>
                  <option value="unassigned">{{ labelFor('unassigned') }}</option>
                  <option value="id">{{ labelFor('agentID') }}</option>
                </select>
                <input v-if="ownerMode === 'id'" v-model.number="owner" type="number" min="1" max="9007199254740991" required class="input" :aria-label="labelFor('agentID')" :placeholder="labelFor('agentID')" />
                <button class="btn">{{ labelFor('filter') }}</button>
              </div>
            </details>
          </form>
          <p v-if="error" class="empty" role="alert">{{ error }} <button class="btn" @click="refresh()">{{ labelFor('retry') }}</button></p>
          <p v-else-if="loading || !data?.items?.length" class="empty" role="status">{{ labelFor(loading ? 'loading' : 'empty') }}</p>
          <div v-else class="overflow-y-auto md:max-h-[60dvh]">
            <button v-for="row in data.items" :key="row.id" class="ticket-row" :aria-current="selected === row.id" @click="router.push(`/admin/tickets/${row.id}`)">
              <span class="flex items-center justify-between gap-2">
                <strong class="truncate">{{ row.subject }}</strong>
                <span v-if="row.unread_count" class="unread">{{ row.unread_count }}</span>
              </span>
              <span class="muted block truncate">{{ row.user_name || row.user_email || `#${row.user_id}` }} · {{ row.last_message_preview }}</span>
              <span class="flex items-center justify-between gap-2">
                <span class="chip" :data-state="row.status">{{ labelFor(row.status) }}</span>
                <span v-if="row.priority === 'urgent'" class="danger text-xs">{{ labelFor(row.priority) }}</span>
                <time class="muted">{{ date(row.last_message_at) }}</time>
              </span>
            </button>
          </div>
          <CompactPager v-if="data && !loading && !error" :page="page" :size="size" :total="data.total" @change="refresh" />
        </aside>
        <div v-if="selected" class="min-w-0">
          <button class="btn m-3 md:!hidden" @click="router.push('/admin/tickets')"><Icon name="arrowLeft" size="sm" />{{ labelFor('back') }}</button>
          <TicketThread :key="selected" :id="selected" @changed="refresh()" />
        </div>
        <div v-else class="empty hidden min-h-[55dvh] flex-col items-center justify-center gap-3 md:flex">
          <Icon name="inbox" size="xl" />{{ labelFor('pickTicket') }}
        </div>
      </div>
    </section>
    <BaseDialog :show="create" :title="labelFor('newTicket')" :show-close-button="!sending" :close-on-escape="!sending" @close="create = false">
      <TicketComposer v-if="create" @sent="created" @busy="sending = $event" />
    </BaseDialog>
  </AppLayout>
</template>

<style scoped>
.ticket-row { display: grid; gap: .375rem; text-align: left; width: 100%; padding: .875rem 1rem; border-top: 1px solid var(--ui-border); }
.ticket-row:hover { background: var(--ui-bg-muted); }
.ticket-row[aria-current='true'] { background: var(--ui-bg-elevated); box-shadow: inset 3px 0 var(--ui-primary); }
.unread { border-radius: var(--radius-pill); color: var(--ui-text-inverted); background: var(--ui-primary); font-size: .75rem; padding: 0 .4rem; }
</style>
