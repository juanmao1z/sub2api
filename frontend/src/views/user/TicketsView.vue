<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ticketsAPI } from '@/api/tickets'
import type { TicketDetail, TicketPage, TicketStats } from '@/types/tickets'
import { formatDateTimeToMinute as date } from '@/utils/format'
import { useTicketText } from '@/features/user/tickets/text'
import AppLayout from '@/components/layout/AppLayout.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Icon from '@/components/icons/Icon.vue'
import TicketComposer from '@/components/user/tickets/TicketComposer.vue'
import TicketImage from '@/components/user/tickets/TicketImage.vue'

const { text, label, errorText } = useTicketText()
const route = useRoute()
const router = useRouter()
const activeId = computed(() => Number(route.params.id) || 0)
const stats = ref<TicketStats>()
const inbox = ref<TicketPage>()
const detail = ref<TicketDetail>()
const search = ref('')
const query = ref('')
const page = ref(1)
const filter = ref<'all' | 'active' | 'closed' | 'unread'>('all')
const tabs = computed(() => [
  { id: 'all', title: text('全部工单', 'All tickets'), count: stats.value?.total },
  { id: 'unread', title: text('未读', 'Unread'), count: stats.value?.unread },
  { id: 'active', title: text('未关闭', 'Not closed'), count: stats.value && stats.value.total - stats.value.closed },
  { id: 'closed', title: text('已关闭', 'Closed'), count: stats.value?.closed }
] as const)
const creating = ref(false)
const createBusy = ref(false)
const replyBusy = ref(false)
const pending = ref(false)
const loading = ref(false)
const listError = ref('')
const detailError = ref('')
const thread = ref<HTMLElement>()
let listVersion = 0
let conversationVersion = 0
onBeforeUnmount(() => { listVersion++; conversationVersion++ })

async function loadInbox() {
  const version = ++listVersion
  loading.value = true
  listError.value = ''
  try {
    const [result, counts] = await Promise.all([
      ticketsAPI.list({ status: filter.value === 'all' ? undefined : filter.value, page: page.value, page_size: 20, search: query.value || undefined }),
      ticketsAPI.stats()
    ])
    if (version !== listVersion) return
    if (page.value > Math.max(1, result.pages)) {
      page.value = Math.max(1, result.pages)
      return
    }
    inbox.value = result
    stats.value = counts
  } catch (e) {
    if (version === listVersion) listError.value = errorText(e)
  } finally { if (version === listVersion) loading.value = false }
}
watch([filter, page, query], loadInbox, { immediate: true })
function applySearch() {
  page.value = 1
  query.value = search.value.trim()
}
function scrollToEnd() {
  if (thread.value) thread.value.scrollTop = thread.value.scrollHeight
}

async function loadConversation(action: 'open' | 'history' | 'status' = 'open') {
  const id = activeId.value
  const version = ++conversationVersion
  const current = detail.value
  pending.value = !!id
  detailError.value = ''
  if (current?.ticket.id !== id) {
    detail.value = undefined
    replyBusy.value = false
  }
  if (!id) return
  try {
    const result = action === 'status'
      ? await ticketsAPI.update(id, { status: current?.ticket.status === 'closed' ? 'open' : 'closed' })
      : await ticketsAPI.getById(id, action === 'history' ? current?.messages[0]?.id : undefined)
    if (conversationVersion !== version) return
    if (action === 'history' && current) {
      const height = thread.value?.scrollHeight ?? 0
      current.messages.unshift(...result.messages)
      current.has_more = result.has_more
      await nextTick()
      if (thread.value && version === conversationVersion) thread.value.scrollTop += thread.value.scrollHeight - height
      return
    }
    detail.value = result
    await nextTick()
    if (conversationVersion !== version) return
    scrollToEnd()
    if (result.ticket.unread_count && result.ticket.last_message_id) {
      await ticketsAPI.markRead(id, result.ticket.last_message_id)
      if (version === conversationVersion) void loadInbox()
    } else if (action === 'status') void loadInbox()
  } catch (e) {
    if (version === conversationVersion) detailError.value = errorText(e)
  } finally { if (version === conversationVersion) pending.value = false }
}
watch(activeId, () => loadConversation(), { immediate: true })
function created(result: TicketDetail) {
  creating.value = false
  createBusy.value = false
  const unchanged = page.value === 1 && filter.value === 'all' && !query.value
  page.value = 1
  filter.value = 'all'
  search.value = query.value = ''
  void router.push(`/tickets/${result.ticket.id}`)
  if (unchanged) void loadInbox()
}
function replied(result: TicketDetail) {
  if (result.ticket.id !== activeId.value) return
  conversationVersion++
  pending.value = false
  detailError.value = ''
  detail.value = result
  void nextTick(scrollToEnd)
  void loadInbox()
}
</script>

<template>
  <AppLayout>
    <div class="tickets-page" :class="{ selected: activeId }">
      <header class="tickets-heading flex flex-wrap items-center justify-between gap-3 pb-4">
        <div>
          <h2 class="text-lg font-semibold">{{ text('支持中心', 'Support inbox') }}</h2>
          <p v-if="stats" class="muted text-xs tabular-nums">
            {{ text('近 24 小时已提交', 'Submitted in the last 24 hours') }} {{ stats.daily_used }} / {{ stats.daily_limit }}
            <span v-if="stats.balance_insufficient"> · {{ text('余额不足', 'Insufficient balance') }}</span>
            <span v-if="stats.next_create_at"> · {{ text('下次可提交', 'Available again') }} {{ date(stats.next_create_at) }}</span>
          </p>
        </div>
        <div class="flex gap-2">
          <button class="btn btn-secondary btn-icon" :aria-label="text('刷新', 'Refresh')" :disabled="loading || pending || replyBusy" @click="loadInbox(); loadConversation()"><Icon name="refresh" size="sm" /></button>
          <button class="btn btn-primary" :disabled="!stats?.can_create || replyBusy" @click="creating = true"><Icon name="plus" size="sm" />{{ text('新建工单', 'New ticket') }}</button>
        </div>
      </header>
      <nav class="ticket-tabs" :aria-label="text('筛选工单', 'Filter tickets')">
        <button v-for="tab in tabs" :key="tab.id" :aria-pressed="filter === tab.id" @click="filter = tab.id; page = 1">
          {{ tab.title }} <span>{{ tab.count ?? '–' }}</span>
        </button>
      </nav>
      <div class="tickets-workspace">
        <aside class="tickets-inbox" :aria-busy="loading">
          <form class="tickets-list-tools" role="search" @submit.prevent="applySearch">
            <input v-model="search" type="search" class="input" :placeholder="text('搜索工单', 'Search tickets')" :aria-label="text('搜索工单', 'Search tickets')" @search="applySearch" />
            <button class="btn btn-ghost btn-icon" :aria-label="text('搜索', 'Search')"><Icon name="search" size="sm" /></button>
          </form>
          <div class="tickets-list">
            <p v-if="listError" class="notice" role="alert">{{ listError }} <button class="underline" @click="loadInbox">{{ text('重试', 'Retry') }}</button></p>
            <p v-else-if="loading" class="notice">{{ text('加载中…', 'Loading…') }}</p>
            <p v-else-if="!inbox?.items?.length" class="notice">{{ text('暂无工单', 'No tickets found') }}</p>
            <RouterLink v-for="item in inbox?.items" v-else :key="item.id" class="ticket-row" :to="`/tickets/${item.id}`" :aria-current="item.id === activeId ? 'page' : undefined">
              <div class="flex items-center gap-2"><strong class="truncate">{{ item.subject }}</strong><span v-if="item.unread_count" class="unread">{{ item.unread_count }}</span></div>
              <p class="muted my-1 truncate">{{ item.last_message_preview || item.description }}</p>
              <div class="muted flex flex-wrap justify-between gap-1 text-xs"><span>#{{ item.id }} · {{ label(item.status) }}</span><time>{{ date(item.last_message_at) }}</time></div>
            </RouterLink>
          </div>
          <footer v-if="inbox && inbox.pages > 1" class="flex items-center justify-between p-2">
            <button class="btn btn-ghost btn-sm" :disabled="page <= 1 || loading" @click="page--">{{ text('上一页', 'Previous') }}</button>
            {{ page }} / {{ inbox.pages }}
            <button class="btn btn-ghost btn-sm" :disabled="page >= inbox.pages || loading" @click="page++">{{ text('下一页', 'Next') }}</button>
          </footer>
        </aside>
        <section class="tickets-detail" :aria-busy="pending">
          <RouterLink class="back btn btn-ghost self-start" to="/tickets"><Icon name="chevronLeft" size="sm" />{{ text('返回列表', 'Back to inbox') }}</RouterLink>
          <p v-if="detailError" role="alert" class="notice">{{ detailError }} <button class="underline" @click="loadConversation()">{{ text('重试', 'Retry') }}</button></p>
          <template v-if="detail">
            <header class="flex flex-wrap items-center justify-between gap-2 p-4">
              <div class="min-w-0 flex-1">
                <h3 class="font-semibold">{{ detail.ticket.subject }}</h3>
                <span class="muted text-xs">#{{ detail.ticket.id }} · {{ label(detail.ticket.category) }} · {{ label(detail.ticket.priority) }} · {{ label(detail.ticket.status) }}</span>
              </div>
              <button class="btn btn-secondary btn-sm" :disabled="pending || replyBusy" @click="loadConversation('status')">
                {{ detail.ticket.status === 'closed' ? text('重新打开', 'Reopen') : text('关闭工单', 'Close ticket') }}
              </button>
            </header>
            <div ref="thread" class="thread" role="log" :aria-label="text('会话记录', 'Conversation')">
              <button v-if="detail.has_more" class="btn btn-ghost btn-sm mx-auto flex" :disabled="pending || replyBusy" @click="loadConversation('history')">{{ text('加载更早消息', 'Load earlier messages') }}</button>
              <article v-for="message in detail.messages" :key="message.id" :class="{ mine: message.author_role === 'user', event: message.kind === 'event' }">
                <p class="muted mb-1 text-xs">{{ message.author_role === 'user' ? text('我', 'You') : message.author_name || (message.author_role === 'system' ? text('系统', 'System') : text('客服', 'Support')) }} · {{ date(message.created_at) }}</p>
                <div class="bubble">
                  <p v-if="message.content || message.event_type" class="whitespace-pre-wrap">{{ message.content || message.event_type }}</p>
                  <TicketImage v-for="file in message.attachments" :key="file.id" :ticket-id="detail.ticket.id" :file="file" />
                </div>
              </article>
            </div>
            <TicketComposer v-if="detail.ticket.status !== 'closed'" :key="detail.ticket.id" :ticket-id="detail.ticket.id" class="p-4" :inert="pending" @busy="replyBusy = $event" @sent="replied" />
          </template>
          <p v-else-if="!detailError" class="notice m-auto">{{ pending ? text('加载中…', 'Loading…') : text('选择工单，查看会话记录', 'Select a ticket to view the conversation') }}</p>
        </section>
      </div>
      <BaseDialog :show="creating" :title="text('新建工单', 'New ticket')" :show-close-button="!createBusy" :close-on-escape="!createBusy" :close-on-click-outside="false" @close="creating = false">
        <TicketComposer v-if="creating" @sent="created" @busy="createBusy = $event" />
      </BaseDialog>
    </div>
  </AppLayout>
</template>

<style scoped>
.tickets-page { font-size: .875rem; color: var(--ui-text); overflow-wrap: anywhere; }
.muted, .notice { color: var(--ui-text-muted); }
.notice { padding: 2rem 1rem; text-align: center; }
[role=alert] { color: var(--ui-error); }
.ticket-tabs { display: flex; gap: clamp(12px, 2vw, 28px); overflow-x: auto; border-bottom: 1px solid var(--ui-border); margin-bottom: 16px; }
.ticket-tabs button { padding: 10px 0; white-space: nowrap; color: var(--ui-text-muted); border-bottom: 2px solid transparent; }
.ticket-tabs button[aria-pressed=true] { color: var(--ui-text-highlighted); border-color: currentColor; font-weight: 600; }
.ticket-tabs span, .unread { display: inline-block; padding: 1px 7px; background: var(--ui-bg-elevated); font-size: 12px; border-radius: 9999px; font-variant-numeric: tabular-nums; }
.ticket-tabs button[aria-pressed=true] span, .unread { background: var(--ui-primary); color: var(--ui-text-inverted); }
.tickets-workspace { display: grid; grid-template-columns: clamp(280px, 31%, 420px) minmax(0, 1fr); height: calc(100dvh - 264px); min-height: 380px; background: var(--ui-bg); border: 1px solid var(--ui-border); border-radius: 14px; overflow: hidden; }
.tickets-inbox, .tickets-detail { min-width: 0; min-height: 0; display: flex; flex-direction: column; }
.tickets-inbox { border-right: 1px solid var(--ui-border); }
.tickets-list-tools { padding: 12px 14px; display: flex; gap: 4px; align-items: center; }
.tickets-list, .thread { flex: 1; min-height: 0; overflow-y: auto; overscroll-behavior: contain; scroll-padding-block: 8px; }
.ticket-row { display: block; border-top: 1px solid var(--ui-border); border-left: 3px solid transparent; padding: 14px; }
.ticket-row:hover, .ticket-row[aria-current=page] { background: var(--ui-bg-muted); }
.ticket-row[aria-current=page] { border-left-color: var(--ui-primary); }
.tickets-page :focus-visible { outline-offset: -2px; }
.thread { border-block: 1px solid var(--ui-border); padding: 0 18px; }
.thread article { margin: 16px 0; }
.bubble { padding: 10px 14px; width: fit-content; max-width: 88%; background: var(--ui-bg-muted); border-radius: 12px; line-height: 1.65; }
.mine > p { text-align: right; }
.mine .bubble { margin-left: auto; background: color-mix(in oklab, var(--ui-info) 10%, var(--ui-bg)); }
.event, .event .bubble { text-align: center; margin-inline: auto; background: transparent; color: var(--ui-text-muted); font-size: 12px; padding: 0; }
.back { display: none; }
@media (max-width: 899.98px) {
  .tickets-workspace { grid-template-columns: minmax(0, 1fr); height: max(520px, calc(100dvh - 232px)); }
  .tickets-inbox { border: none; }
  .selected .tickets-inbox, .tickets-page:not(.selected) .tickets-detail, .selected .ticket-tabs { display: none; }
  .back { display: inline-flex; }
  .ticket-tabs button, .tickets-heading button { min-height: 44px; }
  .tickets-heading { align-items: start; }
  .thread { padding-inline: 12px; }
}
</style>
