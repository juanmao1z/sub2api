<template>
  <div class="channel-signal-card__timeline">
    <div class="channel-signal-timeline__legend">
      <span>{{ t('channelMonitorV2.matrix.title') }}</span>
      <span>{{ t(`channelMonitorV2.healthMode.${mode}`) }}</span>
    </div>
    <div v-if="buckets.length" class="v3-timeline-bars" :class="{ inspecting: active != null }" role="group"
      :aria-label="t('channelMonitorV2.matrix.title')" @mouseleave="active = null" @keydown.esc="active = null">
      <button v-for="(bucket, index) in buckets" :key="bucket.bucket_start" type="button"
        class="v3-bar-slot" :class="{ selected: index === active }" :data-state="state(bucket.health)"
        :aria-label="describe(bucket)" :tabindex="index === cursor ? 0 : -1"
        @mouseenter="active = index" @focus="focus(index)" @blur="active = null" @click="focus(index)"
        @keydown.left.prevent="previous($event)" @keydown.right.prevent="next($event)">
        <span class="v3-bar-visual" />
      </button>
      <Transition name="v3-timeline-tooltip">
        <div v-if="current" role="tooltip" class="v3-tooltip" :style="{ left: position }">
          <strong>{{ time(current.bucket_start) }} · {{ label(state(current.health)) }}</strong>
          <div>{{ t('channelMonitorV2.metrics.successRate') }} <b>{{ success(current) }}</b></div>
          <div>{{ t('channelMonitorV2.metrics.ttftP50') }} <b>{{ formatMonitorMs(current.metrics.ttft.p50_ms) }}</b></div>
          <div>{{ t('channelMonitorV2.metrics.cacheRate') }} <b>{{ formatMonitorPercent(current.metrics.cache_rate) }}</b></div>
          <div v-if="showThroughput">RPM <b>{{ formatMonitorThroughput(current.metrics.rpm) }}</b></div>
        </div>
      </Transition>
    </div>
    <div v-else>{{ t('channelMonitorV2.matrix.emptyTitle') }}</div>
    <div v-if="buckets.length" class="channel-signal-timeline__axis">
      <span>{{ time(buckets[0].bucket_start) }}</span>
      <span>{{ time(end) }}</span>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import type { HealthState, MonitorHealth, MonitorMatrixBucket } from '@/api/channelMonitorV2'
import { formatMonitorMs, formatMonitorPercent, formatMonitorThroughput, type HealthDisplayMode } from '@/features/channel-monitor-v2/monitorFormat'

const props = defineProps<{ buckets: MonitorMatrixBucket[]; mode: HealthDisplayMode; end: string; showThroughput: boolean }>()
const { locale, t } = useI18n()
const active = ref<number | null>(null)
const cursor = ref(0)
const current = computed(() => active.value === null ? null : props.buckets[active.value])
const position = computed(() => `clamp(100px, ${((active.value ?? 0) + .5) * 100 / props.buckets.length}%, 100% - 100px)`)
const clock = computed(() => new Intl.DateTimeFormat(locale.value, { month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit' }))
function time(value: string) { return clock.value.format(new Date(value)) }
function state(health: MonitorHealth): HealthState {
  return health[props.mode === 'success' ? 'error_rate' : props.mode] ?? 'unknown'
}
function label(value: HealthState) {
  const labels = locale.value.startsWith('zh')
    ? { healthy: '健康', warning: '需关注', critical: '异常', unknown: '样本不足' }
    : { healthy: 'Healthy', warning: 'Warning', critical: 'Critical', unknown: 'Insufficient data' }
  return labels[value]
}
function success(bucket: MonitorMatrixBucket) {
  return bucket.health.error_rate === 'unknown' ? '—' : formatMonitorPercent(1 - bucket.metrics.error_rate)
}
function describe(bucket: MonitorMatrixBucket) {
  return `${time(bucket.bucket_start)} · ${label(state(bucket.health))} · ${t('channelMonitorV2.metrics.successRateValue', { value: success(bucket) })}`
}
function focus(index: number) { active.value = cursor.value = index }
function previous(event: KeyboardEvent) { ((event.currentTarget as HTMLElement).previousElementSibling as HTMLElement | null)?.focus() }
function next(event: KeyboardEvent) { ((event.currentTarget as HTMLElement).nextElementSibling as HTMLElement | null)?.focus() }
watch(() => props.buckets.length, () => { cursor.value = 0; active.value = null })
</script>

<style scoped>
.channel-signal-card__timeline { margin-top: 16px; color: var(--ui-text-muted); font-size: 11px; font-variant-numeric: tabular-nums; }
.channel-signal-timeline__legend, .channel-signal-timeline__axis { display: flex; align-items: center; justify-content: space-between; }
.channel-signal-timeline__legend { min-height: 22px; margin-bottom: 6px; }
.channel-signal-timeline__axis { margin-top: 6px; font-size: 10px; }
.v3-timeline-bars { display: flex; position: relative; height: 18px; }
.v3-bar-slot { display: flex; align-items: flex-end; flex: 1; min-width: 0; height: 18px; padding-inline: 1px; }
.v3-bar-visual { width: 100%; border-radius: 4px; height: 15%; background: #6b7280; }
[data-state=healthy] .v3-bar-visual { height: 100%; background: #22c55e; }
[data-state=warning] .v3-bar-visual { height: 65%; background: #eab308; }
[data-state=critical] .v3-bar-visual { height: 35%; background: #ef4444; }
.inspecting .v3-bar-slot:not(.selected) { opacity: .7; }
.selected .v3-bar-visual { filter: saturate(1.4); box-shadow: inset 0 0 0 1px #fff; }
.v3-tooltip { position: absolute; z-index: 5; bottom: calc(100% + 8px); transform: translateX(-50%); width: min(200px, 100%); color: white; background: #0f172a; padding: 10px 12px; border-radius: var(--radius-chip); box-shadow: var(--app-shadow-popover); pointer-events: none; font-size: 11px; }
.v3-tooltip div { display: flex; justify-content: space-between; margin-top: 4px; color: #cbd5e1; }
@media (prefers-reduced-motion: no-preference) {
  .v3-bar-slot, .v3-bar-visual { transition: opacity 110ms, filter 110ms; }
  .v3-timeline-tooltip-enter-active, .v3-timeline-tooltip-leave-active { transition: opacity 110ms, transform 120ms var(--motion-ease-out); }
  .v3-timeline-tooltip-enter-from, .v3-timeline-tooltip-leave-to { opacity: 0; transform: translate(-50%, 3px); }
}
</style>
