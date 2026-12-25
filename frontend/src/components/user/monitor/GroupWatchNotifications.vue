<template>
  <button type="button" class="group-watch-notifications" :aria-label="title" :title="title" @click="open = true">
    <Icon name="chart" size="md" />
    <span v-if="unread" class="badge badge-warning">{{ unread }}</span>
  </button>
  <BaseDialog :show="open" :title="title" @close="open = false">
    <div v-if="failed" class="text-center"><button class="btn btn-secondary" @click="refresh()">{{ t('common.refresh') }}</button></div>
    <p v-else-if="loading" class="text-center text-sm">{{ t('common.loading') }}</p>
    <ul v-else-if="items.length" class="divide-y divide-[var(--ui-border)]">
      <li v-for="item in items" :key="item.id">
        <button type="button" class="w-full py-3 text-left" :disabled="!!item.read_at || saving" @click="markRead(item.id)">
          <strong class="block text-sm" :class="{ 'text-[var(--ui-info)]': !item.read_at }">{{ item.title }}</strong>
          <time class="text-xs text-[var(--ui-text-muted)]">{{ new Date(item.created_at).toLocaleString(locale) }}</time>
          <p class="mt-1 whitespace-pre-wrap break-words text-sm">{{ item.content }}</p>
        </button>
      </li>
    </ul>
    <p v-else class="py-6 text-center text-sm text-[var(--ui-text-muted)]">{{ zh ? '暂无分组通知' : 'No group updates yet' }}</p>
    <template v-if="unread" #footer>
      <button type="button" class="btn btn-secondary" :disabled="saving" @click="markRead()">{{ zh ? '全部已读' : 'Mark all as read' }}</button>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { groupWatchAPI, type WatchNotification } from '@/api/groupWatch'
import Icon from '@/components/icons/Icon.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import { useAppStore } from '@/stores/app'
import { extractApiErrorMessage } from '@/utils/apiError'

const props = defineProps<{ revision?: string }>()
const { t, locale } = useI18n()
const app = useAppStore()
const zh = computed(() => locale.value.startsWith('zh'))
const title = computed(() => zh.value ? '分组订阅通知' : 'Group watch notifications')
const open = ref(false)
const loading = ref(false)
const failed = ref(false)
const saving = ref(false)
const unread = ref(0)
const items = ref<WatchNotification[]>([])
let request: AbortController | undefined

async function refresh() {
  request?.abort()
  const controller = new AbortController()
  request = controller
  loading.value = true
  failed.value = false
  try {
    const [summary, notifications] = await Promise.all([
      groupWatchAPI.summary(controller.signal),
      open.value ? groupWatchAPI.notifications(controller.signal) : [],
    ])
    if (controller.signal.aborted) return
    unread.value = summary.unread
    items.value = notifications
  } catch {
    if (!controller.signal.aborted) failed.value = true
  } finally {
    if (!controller.signal.aborted) loading.value = false
  }
}
async function markRead(id?: number) {
  saving.value = true
  try {
    if (id == null) await groupWatchAPI.markAllRead()
    else await groupWatchAPI.markRead(id)
    if (open.value) await refresh()
  } catch (err) {
    app.showError(extractApiErrorMessage(err, t('channelMonitorV2.detailLoadFailed')))
  } finally {
    saving.value = false
  }
}
watch(() => props.revision, refresh, { immediate: true })
watch(open, value => { if (value) void refresh() })
onBeforeUnmount(() => request?.abort())
</script>

<style scoped>
.group-watch-notifications { display: inline-grid; place-items: center; position: relative; width: 36px; height: 36px; color: var(--ui-text-muted); border-radius: var(--radius-chip); }
.group-watch-notifications:hover { color: var(--ui-text-highlighted); background: var(--ui-bg-elevated); }
.badge { position: absolute; top: -4px; right: -6px; padding: 1px 4px; }
</style>
