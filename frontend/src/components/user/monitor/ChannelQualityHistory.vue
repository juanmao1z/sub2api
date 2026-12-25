<template>
  <details class="channel-signal-quality-history" :open="expanded" @toggle="expanded = ($event.target as HTMLDetailsElement).open">
    <summary>{{ title }} <span v-if="events.length">({{ events.length }})</span></summary>
    <div v-if="loading">{{ t('common.loading') }}</div>
    <button v-else-if="failed" type="button" class="underline" @click="load">{{ t('common.refresh') }}</button>
    <div v-else-if="events.length" class="flex flex-wrap gap-1.5">
      <button v-for="entry in events" :key="entry.id" class="quality-history-chip" type="button"
        :data-status="entry.status" :title="`${entry.status} · #${entry.id}`" @click="inspect(entry)">
        <span aria-hidden="true">●</span> {{ new Date(entry.created_at).toLocaleTimeString(locale, { hour: '2-digit', minute: '2-digit' }) }}
        <span class="sr-only">{{ entry.status }}</span>
      </button>
    </div>
    <p v-else>{{ zh ? '暂无质量事件' : 'No quality events' }}</p>
  </details>
  <BaseDialog :show="!!selected" :title="`${title} #${selected?.id}`" @close="close">
    <div v-if="selected" class="space-y-2 break-words text-sm">
      <strong>{{ selected.status }} · {{ new Date(selected.created_at).toLocaleString(locale) }}</strong>
      <p>{{ selected.model_id }} {{ selected.quality_provider }}</p>
      <p v-if="selected.error_message">{{ selected.error_message }}</p>
      <p v-if="artworkLoading">{{ t('common.loading') }}</p>
      <p v-else-if="artworkFailed">{{ t('channelMonitorV2.detailLoadFailed') }}</p>
      <pre v-else-if="artwork" class="whitespace-pre-wrap break-all text-xs">{{ artwork }}</pre>
    </div>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import BaseDialog from '@/components/common/BaseDialog.vue'
import { getQualityEventArtwork, getQualityEvents, type QualityEvent } from '@/api/channelMonitorV2'

const props = defineProps<{ groupId: number; enabled?: boolean; revision: string }>()
const { locale, t } = useI18n()
const zh = computed(() => locale.value.startsWith('zh'))
const title = computed(() => zh.value ? '质量检查' : 'Quality checks')
const expanded = ref(props.enabled === true)
const events = ref<QualityEvent[]>([])
const selected = ref<QualityEvent | null>(null)
const loading = ref(false)
const failed = ref(false)
const artwork = ref('')
const artworkLoading = ref(false)
const artworkFailed = ref(false)
let historyRequest: AbortController | undefined
let detailRequest: AbortController | undefined
async function load() {
  historyRequest?.abort()
  if (!expanded.value) return
  const controller = new AbortController()
  historyRequest = controller
  loading.value = true
  failed.value = false
  try {
    const data = await getQualityEvents(props.groupId, controller.signal)
    if (!controller.signal.aborted) events.value = data.slice().sort((a, b) => Date.parse(a.created_at) - Date.parse(b.created_at))
  } catch {
    if (!controller.signal.aborted) failed.value = true
  } finally {
    if (!controller.signal.aborted) loading.value = false
  }
}
function close() {
  detailRequest?.abort()
  selected.value = null
  artwork.value = ''
  artworkFailed.value = artworkLoading.value = false
}
async function inspect(entry: QualityEvent) {
  close()
  selected.value = entry
  if (entry.quality_provider === 'chanshui') return
  const controller = new AbortController()
  detailRequest = controller
  artworkLoading.value = true
  try {
    const text = await getQualityEventArtwork(props.groupId, entry.id, controller.signal)
    if (!controller.signal.aborted) artwork.value = text
  } catch {
    if (!controller.signal.aborted) artworkFailed.value = true
  } finally {
    if (!controller.signal.aborted) artworkLoading.value = false
  }
}
watch([expanded, () => props.revision], load, { immediate: true })
onBeforeUnmount(() => { historyRequest?.abort(); detailRequest?.abort() })
</script>

<style scoped>
.channel-signal-quality-history { color: var(--ui-text-muted); font-size: 11px; border-top: 1px solid var(--ui-border); margin-top: 12px; padding-top: 10px; }
summary { cursor: pointer; }
details[open] summary { margin-bottom: 8px; }
.quality-history-chip { padding: 4px 8px; background: var(--ui-bg-muted); border-radius: var(--radius-chip); color: var(--ui-text); font-variant-numeric: tabular-nums; }
.quality-history-chip[data-status=degraded] span { color: var(--ui-error); }
.quality-history-chip:is([data-status=pass], [data-status=passed], [data-status=healthy]) span { color: var(--ui-success); }
</style>
