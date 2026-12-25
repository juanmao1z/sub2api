<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref } from 'vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Icon from '@/components/icons/Icon.vue'
import { adminTicketsAPI } from '@/api/tickets'
import type { AdminUpdateTicketRequest, TicketAttachment, TicketDetail, TicketMessage } from '@/types/tickets'
import { money, useCollaboration } from './copy'
import { categories, priorities, statuses } from './ticketOptions'
import { useResource } from './useResource'
import TicketComposer from './TicketComposer.vue'

const props = defineProps<{ id: number }>()
const emit = defineEmits<{ changed: [] }>()
const { date, labelFor, report, app } = useCollaboration()
const { data, error, loading, load } = useResource(() => adminTicketsAPI.getById(props.id))
const ticket = computed(() => data.value?.ticket)
const requester = computed(() => data.value?.requester)
const log = ref<HTMLElement>()
const editing = ref(false)
const draft = ref<AdminUpdateTicketRequest>({})
const agent = ref<number | ''>('')
const saving = ref(false)
const replying = ref(false)
const busy = computed(() => loading.value || saving.value || replying.value)
const preview = ref('')
const filename = ref('')
let previewIndex = 0
function closeImage() {
  previewIndex++
  if (preview.value) URL.revokeObjectURL(preview.value)
  preview.value = ''
}
onBeforeUnmount(closeImage)
async function showImage(image: TicketAttachment) {
  closeImage()
  const index = previewIndex
  try {
    const blob = await adminTicketsAPI.getAttachment(props.id, image.id)
    if (index !== previewIndex) return
    filename.value = image.file_name
    preview.value = URL.createObjectURL(blob)
  } catch (cause) { report(cause) }
}

async function show(detail: TicketDetail, changed = true) {
  data.value = detail
  const { id, last_message_id, unread_count } = detail.ticket
  await nextTick()
  if (log.value) log.value.scrollTop = log.value.scrollHeight
  if (unread_count && last_message_id) {
    try {
      await adminTicketsAPI.markRead(id, last_message_id)
      changed = true
    } catch (cause) { report(cause) }
  }
  if (changed) emit('changed')
}
async function refresh() {
  const detail = await load()
  if (detail) await show(detail, false)
}
async function older() {
  const current = data.value
  if (!current?.messages?.length || busy.value) return
  saving.value = true
  try {
    const earlier = await adminTicketsAPI.getById(props.id, current.messages[0].id)
    const height = log.value?.scrollHeight ?? 0
    data.value = { ...current, messages: [...earlier.messages, ...current.messages], has_more: earlier.has_more }
    await nextTick()
    if (log.value) log.value.scrollTop += log.value.scrollHeight - height
  } catch (cause) { report(cause) } finally { saving.value = false }
}
function edit() {
  if (!ticket.value) return
  const { category, priority, status, assigned_to } = ticket.value
  draft.value = { category, priority, status }
  agent.value = assigned_to ?? ''
  editing.value = true
}
async function patch(body: AdminUpdateTicketRequest) {
  if (busy.value) return
  saving.value = true
  try {
    await show(await adminTicketsAPI.update(props.id, body))
    editing.value = false
    app.showSuccess(labelFor('saved'))
  } catch (cause) { report(cause) } finally { saving.value = false }
}
function save() {
  const row = ticket.value
  if (!row) return
  const changes: AdminUpdateTicketRequest = {}
  if (draft.value.category !== row.category) changes.category = draft.value.category
  if (draft.value.priority !== row.priority) changes.priority = draft.value.priority
  if (draft.value.status !== row.status) changes.status = draft.value.status
  if (agent.value === '' && row.assigned_to) changes.clear_owner = true
  if (agent.value && agent.value !== row.assigned_to) changes.assigned_to = agent.value
  if (Object.keys(changes).length) void patch(changes)
  else editing.value = false
}
function describe(message: TicketMessage) {
  const field = message.event_type?.split('_')[0]
  if (field !== 'category' && field !== 'priority' && field !== 'status' && field !== 'assignment') return message.content
  const format = (value: unknown) => field === 'assignment'
    ? value ? `#${value}` : labelFor('unassigned')
    : labelFor(value as Parameters<typeof labelFor>[0])
  return `${labelFor(field === 'assignment' ? 'assigned' : field)}: ${format(message.event_data?.from)} → ${format(message.event_data?.to)}`
}
void refresh()
</script>

<template>
  <p v-if="error" class="empty" role="alert">{{ error }} <button class="btn" @click="refresh">{{ labelFor('retry') }}</button></p>
  <p v-else-if="!ticket" class="empty" role="status">{{ labelFor('loading') }}</p>
  <div v-else class="thread">
    <header class="space-y-2 p-4">
      <div class="toolbar">
        <h2 class="flex-1 text-base"><span class="muted">#{{ id }}</span> {{ ticket.subject }}</h2>
        <button class="btn" :disabled="busy" :aria-label="labelFor('refresh')" @click="refresh"><Icon name="refresh" size="sm" /></button>
        <button class="btn" :disabled="busy" @click="edit">{{ labelFor('manage') }}</button>
      </div>
      <div class="toolbar">
        <span class="chip" :data-state="ticket.status">{{ labelFor(ticket.status) }}</span>
        <span class="muted">{{ labelFor(ticket.category) }} · {{ labelFor(ticket.priority) }} · {{ ticket.assigned_to ? `${labelFor('assigned')} #${ticket.assigned_to}` : labelFor('unassigned') }}</span>
      </div>
      <details class="muted">
        <summary>{{ labelFor('requester') }} · #{{ ticket.user_id }} {{ requester?.email || ticket.user_email }}</summary>
        <div class="toolbar pt-2">
          <span v-if="ticket.contact">{{ labelFor('contact') }}: {{ ticket.contact }}</span>
          <span v-if="ticket.order_id">{{ labelFor('order') }} #{{ ticket.order_id }}</span>
          <template v-if="requester">
            <span>{{ requester.username }}</span>
            <span>{{ labelFor('balance') }} {{ money(requester.balance) }}</span>
            <span v-if="requester.usage_stats_available">{{ labelFor('todayCost') }} {{ money(requester.today_cost) }}</span>
            <span v-if="requester.recharge_stats_available">{{ labelFor('recharge') }} {{ money(requester.recharged_14d) }}</span>
          </template>
        </div>
      </details>
    </header>
    <div ref="log" role="log" class="conversation space-y-4 overflow-y-auto p-4">
      <button v-if="data?.has_more" class="btn mx-auto" :disabled="busy" @click="older">{{ labelFor('older') }}</button>
      <article v-for="message in data?.messages" :key="message.id" :class="{ 'text-right': message.author_role === 'admin' }">
        <p v-if="message.kind === 'event'" class="muted text-center">{{ describe(message) }} · {{ date(message.created_at) }}</p>
        <template v-else>
          <p class="muted mb-1">{{ message.author_name || labelFor(message.author_role) }} · {{ date(message.created_at) }}</p>
          <div class="bubble" :class="{ mine: message.author_role === 'admin' }">
            <p v-if="message.content" class="whitespace-pre-wrap">{{ message.content }}</p>
            <button v-for="image in message.attachments" :key="image.id" class="block text-left underline" @click="showImage(image)">{{ image.file_name }} · {{ image.width }} × {{ image.height }}</button>
          </div>
        </template>
      </article>
    </div>
    <footer class="p-4">
      <button v-if="ticket.status === 'closed'" class="btn" :disabled="busy" @click="patch({ status: 'open' })">{{ labelFor('reopen') }}</button>
      <TicketComposer v-else :ticket-id="id" :disabled="saving || loading" @busy="replying = $event" @sent="show" />
    </footer>
    <BaseDialog :show="!!preview" :title="filename" width="wide" @close="closeImage">
      <img v-if="preview" :src="preview" :alt="filename" class="mx-auto max-h-[70dvh] object-contain" />
    </BaseDialog>
    <BaseDialog :show="editing" :title="`${labelFor('manage')} #${id}`" :close-on-escape="!saving" :show-close-button="!saving" @close="editing = false">
      <form class="collab grid gap-3" @submit.prevent="save">
        <label class="field">{{ labelFor('status') }}<select v-model="draft.status" class="input"><option v-for="key in statuses" :key="key" :value="key">{{ labelFor(key) }}</option></select></label>
        <label class="field">{{ labelFor('category') }}<select v-model="draft.category" class="input"><option v-for="key in categories" :key="key" :value="key">{{ labelFor(key) }}</option></select></label>
        <label class="field">{{ labelFor('priority') }}<select v-model="draft.priority" class="input"><option v-for="key in priorities" :key="key" :value="key">{{ labelFor(key) }}</option></select></label>
        <label class="field">{{ labelFor('agentID') }}<input v-model.number="agent" class="input" type="number" min="1" max="9007199254740991" :placeholder="labelFor('unassigned')" /></label>
        <div class="toolbar justify-between">
          <button type="button" class="btn" :disabled="saving" @click="agent = ''">{{ labelFor('unassigned') }}</button>
          <button class="btn btn-primary" :disabled="saving">{{ labelFor('save') }}</button>
        </div>
      </form>
    </BaseDialog>
  </div>
</template>

<style scoped>
.thread { display: flex; flex-direction: column; min-height: 100%; }
.conversation { flex: 1 0 32dvh; max-height: 53dvh; border-block: 1px solid var(--ui-border); background: var(--ui-bg-muted); overflow-anchor: none; }
.bubble { display: inline-block; text-align: left; max-width: 90%; padding: .625rem .875rem; border: 1px solid var(--ui-border); border-radius: var(--radius-card); background: var(--ui-bg); }
.bubble.mine { color: var(--signal-on-accent); background: var(--signal-command); }
</style>
