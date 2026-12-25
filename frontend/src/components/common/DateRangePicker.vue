<template>
  <div ref="containerRef" class="relative">
    <button
      ref="triggerRef"
      type="button"
      aria-haspopup="dialog"
      :aria-expanded="isOpen"
      :class="['date-picker-trigger', { 'date-picker-trigger-open': isOpen, 'date-picker-pill': centerRange }]"
      @click="toggle"
    >
      <Icon name="calendar" size="sm" aria-hidden="true" />
      <span class="date-picker-value">{{ displayValue }}</span>
      <Icon name="chevronDown" size="sm" class="date-picker-chevron" aria-hidden="true" />
    </button>

    <DefineRange>
      <div class="date-picker-content">
        <!-- Quick presets -->
        <div class="date-picker-presets">
          <button
            v-for="preset in presets"
            :key="preset.value"
            type="button"
            :aria-pressed="draft.preset === preset.value"
            :class="['date-picker-preset', { 'date-picker-preset-active': draft.preset === preset.value }]"
            @click="selectPreset(preset)"
          >
            {{ presetLabel(preset) }}
          </button>
        </div>
        <!-- Custom date range inputs -->
        <div class="date-picker-custom">
          <label class="date-picker-field">
            <span class="date-picker-label">{{ t('dates.startDate') }}</span>
            <input
              v-model="draft.startDate"
              type="date"
              :max="draft.endDate || tomorrow()"
              class="date-picker-input"
              @input="onDateChange"
            />
          </label>
          <Icon name="arrowRight" size="sm" class="date-picker-separator" aria-hidden="true" />
          <label class="date-picker-field">
            <span class="date-picker-label">{{ t('dates.endDate') }}</span>
            <input
              v-model="draft.endDate"
              type="date"
              :min="draft.startDate"
              :max="tomorrow()"
              class="date-picker-input"
              @input="onDateChange"
            />
          </label>
        </div>
        <!-- Apply button -->
        <div class="date-picker-actions">
          <button type="button" class="date-picker-cancel" @click="dismiss">{{ t('common.cancel') }}</button>
          <button type="button" class="date-picker-apply" :disabled="!valid" @click="apply">
            {{ t('dates.apply') }}
          </button>
        </div>
      </div>
    </DefineRange>

    <Transition v-if="desktop" name="date-picker-dropdown">
      <div
        v-if="isOpen"
        ref="popoverRef"
        class="date-picker-dropdown"
        role="dialog"
        :aria-label="t('dates.selectDateRange')"
      >
        <RangeContent />
      </div>
    </Transition>
    <BaseDialog
      v-else
      :show="isOpen"
      :title="t('dates.selectDateRange')"
      close-on-click-outside
      :z-index="100"
      @close="dismiss"
    >
      <RangeContent />
    </BaseDialog>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import { createReusableTemplate, useMediaQuery } from '@vueuse/core'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import BaseDialog from './BaseDialog.vue'

interface Range {
  startDate: string
  endDate: string
  preset: string | null
}
interface DatePreset {
  value: string
  labelKey: string
  getRange: () => Pick<Range, 'startDate' | 'endDate'>
}
interface Props {
  startDate: string
  endDate: string
  preset?: string | null
  centerRange?: boolean
  calendarDays?: boolean
}
const props = defineProps<Props>()
const emit = defineEmits<{
  'update:startDate': [value: string]
  'update:endDate': [value: string]
  change: [range: Range]
}>()
const { t, locale } = useI18n()
const [DefineRange, RangeContent] = createReusableTemplate()
const desktop = useMediaQuery('(min-width: 640px)')
const isOpen = ref(false)
const containerRef = ref<HTMLElement | null>(null)
const triggerRef = ref<HTMLButtonElement | null>(null)
const popoverRef = ref<HTMLElement | null>(null)

// Helper function to format date to YYYY-MM-DD using local timezone
function dateString(date: Date) {
  const year = date.getFullYear()
  const month = String(date.getMonth() + 1).padStart(2, '0')
  const day = String(date.getDate()).padStart(2, '0')
  return `${year}-${month}-${day}`
}
function offsetDay(offset: number) {
  const date = new Date()
  date.setDate(date.getDate() + offset)
  return dateString(date)
}
// Tomorrow's date - used for max date to handle timezone differences
// When user is in a timezone behind the server, "today" on server might be "tomorrow" locally
const tomorrow = () => offsetDay(1)
const days = (count: number) => ({ startDate: offsetDay(1 - count), endDate: offsetDay(0) })
const rollingDay = () => {
  const now = new Date()
  return { startDate: dateString(new Date(now.getTime() - 86400000)), endDate: dateString(now) }
}

// Calendar reports count local days, even across DST changes. A rolling window
// has separate identity: its date bounds alone never imply elapsed hours.
const presets = computed<DatePreset[]>(() => [
  { value: 'today', labelKey: 'dates.today', getRange: () => days(1) },
  { value: 'yesterday', labelKey: 'dates.yesterday', getRange: () => ({ startDate: offsetDay(-1), endDate: offsetDay(-1) }) },
  props.calendarDays
    ? { value: '2days', labelKey: '', getRange: () => days(2) }
    : { value: 'last24Hours', labelKey: 'dates.last24Hours', getRange: rollingDay },
  ...[7, 14, 30].map(count => ({
    value: `${count}days`, labelKey: `dates.last${count}Days`, getRange: () => days(count)
  })),
  {
    value: 'thisMonth', labelKey: 'dates.thisMonth',
    getRange: () => {
      const now = new Date()
      return { startDate: dateString(new Date(now.getFullYear(), now.getMonth(), 1)), endDate: dateString(now) }
    }
  },
  {
    value: 'lastMonth', labelKey: 'dates.lastMonth',
    getRange: () => {
      const now = new Date()
      return {
        startDate: dateString(new Date(now.getFullYear(), now.getMonth() - 1, 1)),
        endDate: dateString(new Date(now.getFullYear(), now.getMonth(), 0))
      }
    }
  }
])

function formatRange({ startDate, endDate }: Pick<Range, 'startDate' | 'endDate'>) {
  if (!startDate || !endDate) return t('dates.selectDateRange')
  const dateLocale = locale.value === 'zh' ? 'zh-CN' : 'en-US'
  const format = (date: string) => new Date(`${date}T00:00:00`).toLocaleDateString(dateLocale, {
    month: 'short', day: 'numeric', year: startDate.slice(0, 4) !== endDate.slice(0, 4) ? 'numeric' : undefined
  })
  return startDate === endDate ? format(startDate) : `${format(startDate)} – ${format(endDate)}`
}
function presetLabel(preset: DatePreset) {
  return preset.labelKey ? t(preset.labelKey) : formatRange(preset.getRange())
}
function calendarPreset(startDate: string, endDate: string) {
  return presets.value.find(preset => {
    if (preset.value === 'last24Hours') return false
    const bounds = preset.getRange()
    return bounds.startDate === startDate && bounds.endDate === endDate
  })?.value ?? null
}

// Retain the chosen identity through the two parent v-model updates. Other
// external date changes replace it with a non-rolling range.
const committed = ref<Range>({ startDate: '', endDate: '', preset: null })
const draft = ref<Range>({ ...committed.value })
function resetDraft() {
  draft.value = committed.value.preset === 'last24Hours'
    ? { ...rollingDay(), preset: 'last24Hours' }
    : { ...committed.value }
}
watch(() => [props.startDate, props.endDate, props.preset, props.calendarDays] as const,
  ([startDate, endDate, preset, calendarDays], previous) => {
    const same = startDate === committed.value.startDate && endDate === committed.value.endDate
    const keep = same && previous && previous[3] === calendarDays && previous[2] === preset
    const selected = keep ? committed.value.preset : preset
    committed.value = {
      startDate, endDate,
      preset: presets.value.some(p => p.value === selected) ? selected ?? null : calendarPreset(startDate, endDate)
    }
    resetDraft()
  }, { immediate: true })

const displayValue = computed(() => {
  const preset = presets.value.find(p => p.value === committed.value.preset)
  return preset?.labelKey ? t(preset.labelKey) : formatRange(committed.value)
})
const valid = computed(() => {
  const { startDate, endDate } = draft.value
  return !!startDate && !!endDate && startDate <= endDate && endDate <= tomorrow()
})
function selectPreset(preset: DatePreset) {
  draft.value = { ...preset.getRange(), preset: preset.value }
}
function onDateChange() {
  draft.value.preset = calendarPreset(draft.value.startDate, draft.value.endDate)
}
function toggle() {
  if (isOpen.value) return dismiss()
  resetDraft()
  isOpen.value = true
}
function dismiss() {
  isOpen.value = false
  resetDraft()
  triggerRef.value?.focus({ preventScroll: true })
}
function apply() {
  if (!valid.value) return
  committed.value = { ...draft.value }
  const { startDate, endDate, preset } = committed.value
  emit('update:startDate', startDate)
  emit('update:endDate', endDate)
  emit('change', { startDate, endDate, preset: preset === '2days' ? null : preset })
  dismiss()
}

// Mobile dismissal, scroll lock and focus are owned by BaseDialog.
watch([isOpen, desktop], ([open, wide], _, onCleanup) => {
  if (!open || !wide) return
  const outside = (event: MouseEvent) => {
    if (!containerRef.value?.contains(event.target as Node)) {
      isOpen.value = false
      resetDraft()
    }
  }
  const escape = (event: KeyboardEvent) => {
    if (event.key !== 'Escape' || event.isComposing || event.defaultPrevented) return
    event.preventDefault()
    event.stopPropagation()
    dismiss()
  }
  document.addEventListener('click', outside)
  document.addEventListener('keydown', escape, true)
  onCleanup(() => {
    document.removeEventListener('click', outside)
    document.removeEventListener('keydown', escape, true)
  })
  nextTick(() => {
    const panel = popoverRef.value
    if (!panel) return
    const rect = panel.getBoundingClientRect()
    if (rect.right > window.innerWidth - 8) panel.style.left = `${window.innerWidth - rect.right - 8}px`
    if (rect.bottom > window.innerHeight && rect.top > rect.height + 48) panel.style.bottom = 'calc(100% + 8px)'
    const initial = panel.querySelector<HTMLElement>('[aria-pressed="true"]') ?? panel.querySelector('button')
    initial?.focus({ preventScroll: true })
  })
})
</script>

<style scoped>
.date-picker-trigger, .date-picker-dropdown, .date-picker-input {
  background: var(--ui-bg);
  color: var(--ui-text);
  border: 1px solid var(--ui-border);
  border-radius: var(--radius-control);
}
.date-picker-trigger {
  @apply inline-flex items-center gap-2 whitespace-nowrap px-3 py-2 text-sm font-medium;
  transition: border-color 140ms var(--motion-ease-out);
}
.date-picker-trigger svg, .date-picker-separator, .date-picker-label { color: var(--ui-text-muted); }
.date-picker-pill { border-radius: var(--radius-pill); }
.date-picker-trigger:hover, .date-picker-trigger-open { border-color: var(--ui-border-accented); }
.date-picker-chevron { transition: transform 200ms var(--motion-ease-out); }
.date-picker-trigger-open .date-picker-chevron { transform: rotate(180deg); }
.date-picker-dropdown {
  @apply absolute left-0 z-[100] mt-2 overflow-y-auto;
  width: 23rem;
  max-height: calc(100dvh - 4rem);
  box-shadow: var(--app-shadow-popover);
  padding: .75rem;
}
.date-picker-content { color: var(--ui-text); }
.date-picker-presets { @apply grid grid-cols-2 gap-1 pb-3; }
.date-picker-preset, .date-picker-actions button {
  @apply px-3 py-2 text-sm font-medium;
  border-radius: var(--radius-chip);
}
.date-picker-preset:hover, .date-picker-cancel:hover { background: var(--ui-bg-muted); }
.date-picker-preset-active, .date-picker-preset-active:hover {
  background: var(--ui-bg-elevated);
  color: var(--ui-text-highlighted);
  box-shadow: inset 0 0 0 1px var(--ui-border-accented);
}
.date-picker-custom {
  @apply flex items-end gap-2 py-3;
  border-top: 1px solid var(--ui-border);
}
.date-picker-field { @apply min-w-0 flex-1; }
.date-picker-label { @apply mb-1 block text-xs font-medium; }
.date-picker-input {
  @apply w-full min-w-0 px-2 py-1.5 text-sm;
  border-radius: var(--radius-chip);
}
.date-picker-separator { margin-bottom: .625rem; }
.date-picker-actions { @apply flex justify-end gap-2; }
.date-picker-apply { color: var(--signal-on-accent); background: var(--ui-primary); }
.date-picker-apply:hover { background: var(--signal-command-hover); }
.date-picker-apply:disabled { opacity: .5; cursor: not-allowed; }
.date-picker-trigger:focus-visible, .date-picker-content :focus-visible {
  outline: 2px solid var(--ui-primary);
  outline-offset: 1px;
}
.date-picker-dropdown-enter-active, .date-picker-dropdown-leave-active {
  transition: opacity 140ms var(--motion-ease-out), transform 140ms var(--motion-ease-out);
}
.date-picker-dropdown-enter-from, .date-picker-dropdown-leave-to { opacity: 0; transform: translateY(-4px); }
@media (pointer: coarse), (width < 640px) {
  .date-picker-trigger, .date-picker-input, .date-picker-content button { min-height: 44px; }
  .date-picker-input { font-size: 16px; }
}
@media (width < 390px) {
  .date-picker-custom { display: grid; grid-template-columns: minmax(0, 1fr); }
  .date-picker-separator { display: none; }
}
@media (prefers-reduced-motion: reduce) {
  .date-picker-trigger, .date-picker-chevron, .date-picker-dropdown { transition: none; }
}
</style>
