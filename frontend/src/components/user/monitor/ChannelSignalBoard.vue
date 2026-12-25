<template>
  <div class="channel-status-board">
    <p v-if="!rows.length" class="card p-8 text-center text-sm text-[var(--ui-text-muted)]">{{ t('channelMonitorV2.matrix.emptyTitle') }}</p>
    <button v-if="watchFailed" class="btn btn-secondary" @click="loadSubscriptions">{{ zh ? '重试加载订阅' : 'Retry loading subscriptions' }}</button>
    <div class="signal-channel-card-grid grid grid-cols-1 gap-5 md:grid-cols-2 xl:grid-cols-3">
      <article v-for="row in rows" :key="JSON.stringify([row.platform, row.group_id, row.model])" class="card channel-signal-card">
        <header class="channel-signal-card__header">
          <span class="channel-signal-card__provider"><ProviderIcon :provider="row.platform" :size="22" /></span>
          <div class="min-w-0 flex-1">
            <h3 class="channel-signal-card__name">{{ row.group_name || row.model || row.platform }}</h3>
            <div class="channel-signal-card__meta">
              <span>{{ row.platform }}</span>
              <span v-if="row.group_name && row.model">{{ row.model }}</span>
              <span :data-health="row.health.overall">{{ labels[row.health.overall] }}</span>
            </div>
          </div>
          <GroupWatchBell v-if="watchEnabled && subscriptions && row.group_id && row.group_id > 0"
            :name="row.group_name || `#${row.group_id}`" :subscribed="subscriptions.includes(row.group_id)"
            :disabled="saving" @toggle="toggle(row.group_id)" />
        </header>
        <dl class="channel-signal-card__metrics">
          <div class="channel-signal-card__metric">
            <dt>{{ t('channelMonitorV2.metrics.cacheRate') }}</dt>
            <dd :data-health="row.health.cache">{{ row.health.cache === 'unknown' ? '—' : formatMonitorPercent(row.metrics.cache_rate) }}</dd>
          </div>
          <div class="channel-signal-card__metric">
            <dt>{{ t('channelMonitorV2.metrics.successRate') }}</dt>
            <dd :data-health="row.health.error_rate">{{ row.health.error_rate === 'unknown' ? '—' : formatMonitorPercent(1 - row.metrics.error_rate) }}</dd>
          </div>
          <div class="channel-signal-card__metric">
            <dt>{{ t('channelMonitorV2.metrics.ttft') }}</dt>
            <dd :data-health="row.health.ttft">{{ formatMonitorMs(row.metrics.ttft.p50_ms) }}</dd>
          </div>
        </dl>
        <ChannelSignalTimeline :buckets="row.buckets || []" :mode="healthMode" :show-throughput="showThroughput" :end="coverage.requested_end || coverage.data_through" />
        <ChannelQualityHistory v-if="watchEnabled && row.group_id && row.group_id > 0 && row.quality_enabled !== false"
          :group-id="row.group_id" :enabled="row.quality_enabled" :revision="coverage.computed_at" />
      </article>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { groupWatchAPI } from '@/api/groupWatch'
import type { MonitorMatrixRow, MonitorCoverage } from '@/api/channelMonitorV2'
import { formatMonitorMs, formatMonitorPercent, type HealthDisplayMode } from '@/features/channel-monitor-v2/monitorFormat'
import { useAppStore } from '@/stores/app'
import { extractApiErrorMessage } from '@/utils/apiError'
import ProviderIcon from './ProviderIcon.vue'
import ChannelSignalTimeline from './ChannelSignalTimeline.vue'
import ChannelQualityHistory from './ChannelQualityHistory.vue'
import GroupWatchBell from './GroupWatchBell.vue'

const props = defineProps<{
  rows: MonitorMatrixRow[]
  coverage: MonitorCoverage
  healthMode: HealthDisplayMode
  showThroughput: boolean
  watchEnabled: boolean
}>()
const { t, locale } = useI18n()
const app = useAppStore()
const zh = computed(() => locale.value.startsWith('zh'))
const labels = computed(() => zh.value
  ? { healthy: '健康', warning: '需关注', critical: '异常', unknown: '样本不足' }
  : { healthy: 'Healthy', warning: 'Warning', critical: 'Critical', unknown: 'Insufficient data' })
const subscriptions = ref<number[] | null>(null)
const saving = ref(false)
const watchFailed = ref(false)
let request: AbortController | undefined
async function loadSubscriptions() {
  request?.abort()
  watchFailed.value = false
  subscriptions.value = null
  if (!props.watchEnabled) return
  const controller = new AbortController()
  request = controller
  try {
    const ids = await groupWatchAPI.subscriptions(controller.signal)
    if (!controller.signal.aborted) subscriptions.value = ids
  } catch {
    if (!controller.signal.aborted) watchFailed.value = true
  }
}
async function toggle(id: number) {
  if (saving.value || !props.watchEnabled || !subscriptions.value) return
  // Mutations replace the entire saved ID list. Serialize writes across all groups.
  saving.value = true
  try {
    subscriptions.value = await groupWatchAPI.setSubscribed(id, !subscriptions.value.includes(id))
  } catch (error) {
    app.showError(extractApiErrorMessage(error, t('channelMonitorV2.detailLoadFailed')))
  } finally {
    saving.value = false
  }
}
watch(() => props.watchEnabled, loadSubscriptions, { immediate: true })
onBeforeUnmount(() => request?.abort())
</script>

<style scoped>
.signal-channel-card-grid { align-items: start; }
.channel-signal-card { min-width: 0; padding: 16px; color: var(--ui-text-highlighted); background: var(--ui-bg); }
.channel-signal-card:hover, .channel-signal-card:focus-within { border-color: var(--ui-border-accented); }
.channel-signal-card__header { display: flex; align-items: center; gap: 12px; }
.channel-signal-card__provider { width: 40px; height: 40px; border-radius: var(--radius-pill); flex: none; display: grid; place-items: center; background: var(--ui-bg-muted); }
.channel-signal-card__name { font-size: 15px; font-weight: 600; overflow-wrap: anywhere; }
.channel-signal-card__meta { display: flex; flex-wrap: wrap; gap: 6px; margin-top: 6px; font-size: 10px; font-weight: 500; color: var(--ui-text-muted); }
.channel-signal-card__meta span { padding: 2px 6px; border-radius: var(--radius-pill); background: var(--ui-bg-muted); overflow-wrap: anywhere; }
.channel-signal-card__meta [data-health] { background: color-mix(in oklab, currentColor 10%, transparent); }
.channel-signal-card__metrics { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 10px; margin-top: 16px; }
.channel-signal-card__metric { min-width: 0; border: 1px solid var(--ui-border); border-radius: var(--radius-control); background: var(--ui-bg-muted); padding: 10px clamp(4px, .7vw, 12px); }
dt { color: var(--ui-text-muted); font-size: 10px; font-weight: 500; }
dd { margin-top: 4px; font-variant-numeric: tabular-nums; font-size: clamp(13px, 1.15vw, 16px); font-weight: 600; line-height: 22px; }
[data-health=healthy] { color: var(--ui-success); }
[data-health=warning] { color: var(--ui-warning); }
[data-health=critical] { color: var(--ui-error); }
[data-health=unknown] { color: var(--ui-text-muted); }
@media (max-width: 639px) { .channel-signal-card__metrics { gap: 8px; } .channel-signal-card__metric { padding: 8px; } }
@media (max-width: 379px) { .channel-signal-card__metric { padding-inline: 4px; text-align: center; } }
</style>
