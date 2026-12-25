<template>
  <div class="plaza-filter-bar space-y-3">
    <div class="plaza-mobile-filter-summary">
      <button type="button" class="plaza-mobile-filter-trigger" @click="openSheet('platform')">{{ t('modelPlaza.filters.platformLabel') }}<strong>{{ platform === 'all' ? t('modelPlaza.filters.all') : platform }}</strong><span>{{ platforms.length }}</span></button>
      <button type="button" class="plaza-mobile-filter-trigger" @click="openSheet('group')">{{ t('modelPlaza.filters.groupLabel') }}<strong>{{ activeGroupLabel }}</strong><span>{{ groups.length }}</span></button>
      <button type="button" class="plaza-mobile-filter-trigger" @click="openSheet('rate')">{{ t('modelPlaza.filters.rateLabel') }}<strong>{{ rate === 'all' ? t('modelPlaza.filters.all') : `${rate}x` }}</strong><span>{{ rates.length }}</span></button>
    </div>
    <div v-if="sheetType" class="plaza-sheet-backdrop" @click.self="closeSheet">
      <section class="plaza-filter-sheet" role="dialog" aria-modal="true" :aria-label="sheetTitle">
        <div class="plaza-filter-sheet-head"><strong>{{ sheetTitle }}</strong><button type="button" aria-label="Close" @click="closeSheet">×</button></div>
        <div class="plaza-filter-sheet-search"><input v-model="sheetSearch" type="search" :placeholder="t('modelPlaza.filters.searchPlaceholder')" aria-label="Search options" /></div>
        <div class="plaza-filter-sheet-options" role="listbox">
          <button v-if="sheetType === 'platform'" type="button" role="option" :aria-selected="platform === 'all'" @click="selectPlatform('all')">{{ t('modelPlaza.filters.all') }}</button>
          <button v-for="item in sheetOptions" :key="String(item.value)" type="button" role="option" :aria-selected="item.selected" :disabled="item.disabled" @click="selectSheetOption(item.value)">{{ item.label }}</button>
          <button v-if="sheetType === 'rate'" type="button" role="option" :aria-selected="rate === 'all'" @click="selectRate('all')">{{ t('modelPlaza.filters.all') }}</button>
          <button v-if="sheetType === 'group'" type="button" role="option" :aria-selected="groupId === 'all'" @click="selectGroup('all')">{{ t('modelPlaza.filters.all') }}</button>
        </div>
      </section>
    </div>
    <!-- 一级:平台 -->
    <div class="flex items-start gap-2">
      <span class="w-10 shrink-0 pt-2 text-xs font-semibold uppercase tracking-wider text-gray-400 dark:text-dark-500">
        {{ t('modelPlaza.filters.platformLabel') }}
      </span>
      <div class="flex flex-wrap items-center gap-2">
        <button
          v-for="p in ['all', ...platforms]"
          :key="`platform-${p}`"
          type="button"
          class="inline-flex items-center gap-1.5 rounded-lg px-3 py-1.5 text-sm font-medium transition disabled:cursor-not-allowed disabled:opacity-40 disabled:grayscale"
          :class="chipClass(platform === p)"
          :disabled="p !== 'all' && !platformEnabled(p)"
          @click="$emit('update:platform', p)"
        >
          <PlatformIcon v-if="p !== 'all'" :platform="p as GroupPlatform" size="xs" />
          {{ p === 'all' ? t('modelPlaza.filters.all') : p }}
        </button>
      </div>
    </div>

    <!-- 二级:分组(按所属平台着色,当前组合下无结果的置灰) -->
    <div class="flex items-start gap-2">
      <span class="w-10 shrink-0 pt-2 text-xs font-semibold uppercase tracking-wider text-gray-400 dark:text-dark-500">
        {{ t('modelPlaza.filters.groupLabel') }}
      </span>
      <div class="flex flex-wrap items-center gap-2">
        <button
          type="button"
          class="rounded-lg px-3 py-1.5 text-sm font-medium transition"
          :class="chipClass(groupId === 'all')"
          @click="$emit('update:groupId', 'all')"
        >
          {{ t('modelPlaza.filters.all') }}
        </button>
        <button
          v-for="g in groups"
          :key="`group-${g.id}`"
          type="button"
          class="rounded-lg px-3 py-1.5 text-sm font-medium transition disabled:cursor-not-allowed disabled:opacity-40 disabled:grayscale"
          :class="chipClass(groupId === g.id)"
          :disabled="!groupEnabled(g)"
          @click="$emit('update:groupId', g.id)"
        >
          {{ g.name }}
        </button>
      </div>
    </div>

    <!-- 三级:倍率(当前组合下不存在的置灰) -->
    <div class="flex items-start gap-2">
      <span class="w-10 shrink-0 pt-2 text-xs font-semibold uppercase tracking-wider text-gray-400 dark:text-dark-500">
        {{ t('modelPlaza.filters.rateLabel') }}
      </span>
      <div class="flex flex-wrap items-center gap-2">
        <button
          type="button"
          class="rounded-lg px-3 py-1.5 text-sm font-medium transition"
          :class="chipClass(rate === 'all')"
          @click="$emit('update:rate', 'all')"
        >
          {{ t('modelPlaza.filters.all') }}
        </button>
        <button
          v-for="r in rates"
          :key="`rate-${r}`"
          type="button"
          class="rounded-lg px-3 py-1.5 font-mono text-sm font-medium transition disabled:cursor-not-allowed disabled:opacity-40 disabled:grayscale"
          :class="chipClass(rate === r)"
          :disabled="!rateEnabled(r)"
          @click="$emit('update:rate', r)"
        >
          {{ r }}x
        </button>
      </div>
    </div>

    <!-- 四级:模型名搜索(纯前端过滤) -->
    <div class="flex flex-wrap items-start gap-2">
      <span class="w-10 shrink-0 pt-2 text-xs font-semibold uppercase tracking-wider text-gray-400 dark:text-dark-500">
        {{ t('modelPlaza.filters.modelLabel') }}
      </span>
      <div class="relative w-full sm:w-72">
        <Icon
          name="search"
          size="sm"
          class="absolute left-3 top-1/2 -translate-y-1/2 text-gray-400 dark:text-dark-500"
        />
        <input
          :value="search"
          type="text"
          :placeholder="t('modelPlaza.filters.searchPlaceholder')"
          class="input rounded-lg py-1.5 pl-9 pr-9"
          @input="$emit('update:search', ($event.target as HTMLInputElement).value)"
        />
        <button
          v-if="search"
          type="button"
          class="absolute right-2.5 top-1/2 -translate-y-1/2 text-gray-400 transition-colors hover:text-gray-600 dark:text-dark-500 dark:hover:text-gray-300"
          @click="$emit('update:search', '')"
        >
          <Icon name="x" size="xs" class="h-3.5 w-3.5" />
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import PlatformIcon from '@/components/common/PlatformIcon.vue'
import type { GroupPlatform } from '@/types'

const props = defineProps<{
  /** 数据中出现的平台(去重排序后)。 */
  platforms: string[]
  /** 全量分组(含平台与生效倍率),三个维度的置灰联动由此推导。 */
  groups: Array<{ id: number; name: string; platform: string; rate: number }>
  /** 全量生效倍率去重升序。 */
  rates: number[]
  platform: string
  groupId: number | 'all'
  rate: number | 'all'
  /** 模型名搜索词(纯前端过滤)。 */
  search: string
}>()

const { t } = useI18n()
const emit = defineEmits<{
  'update:platform': [value: string]
  'update:groupId': [value: number | 'all']
  'update:rate': [value: number | 'all']
  'update:search': [value: string]
}>()
type SheetType = 'platform' | 'group' | 'rate'
const sheetType = ref<SheetType | null>(null)
const sheetSearch = ref('')
const activeGroupLabel = computed(() => props.groupId === 'all' ? t('modelPlaza.filters.all') : props.groups.find(g => g.id === props.groupId)?.name ?? t('modelPlaza.filters.all'))
const sheetTitle = computed(() => sheetType.value === 'platform' ? t('modelPlaza.filters.platformLabel') : sheetType.value === 'group' ? t('modelPlaza.filters.groupLabel') : t('modelPlaza.filters.rateLabel'))
const sheetOptions = computed(() => {
  const query = sheetSearch.value.trim().toLowerCase()
  if (sheetType.value === 'platform') return props.platforms.filter(p => p.toLowerCase().includes(query)).map(value => ({ value, label: value, selected: props.platform === value, disabled: !platformEnabled(value) }))
  if (sheetType.value === 'group') return props.groups.filter(g => g.name.toLowerCase().includes(query)).map(g => ({ value: g.id, label: g.name, selected: props.groupId === g.id, disabled: !groupEnabled(g) }))
  return props.rates.filter(r => String(r).includes(query)).map(value => ({ value, label: `${value}x`, selected: props.rate === value, disabled: !rateEnabled(value) }))
})
function openSheet(type: SheetType) { sheetType.value = type; sheetSearch.value = '' }
function closeSheet() { sheetType.value = null; sheetSearch.value = '' }
function selectPlatform(value: string) { emit('update:platform', value); closeSheet() }
function selectGroup(value: number | 'all') { emit('update:groupId', value); closeSheet() }
function selectRate(value: number | 'all') { emit('update:rate', value); closeSheet() }
function selectSheetOption(value: string | number) {
  if (sheetType.value === 'platform' && typeof value === 'string') selectPlatform(value)
  else if (sheetType.value === 'group' && typeof value === 'number') selectGroup(value)
  else if (sheetType.value === 'rate' && typeof value === 'number') selectRate(value)
}

/**
 * 三个维度互为约束(faceted):某选项可点 ⟺ 在「其他两维」当前选择下仍有分组命中。
 * 「全部」永远可点,作为解除本维约束的出口;可点项组合恒有结果,无需选择修正。
 */
function platformEnabled(p: string): boolean {
  return props.groups.some(
    (g) =>
      g.platform === p &&
      (props.groupId === 'all' || g.id === props.groupId) &&
      (props.rate === 'all' || g.rate === props.rate)
  )
}

function groupEnabled(g: { platform: string; rate: number }): boolean {
  return (
    (props.platform === 'all' || g.platform === props.platform) &&
    (props.rate === 'all' || g.rate === props.rate)
  )
}

function rateEnabled(r: number): boolean {
  return props.groups.some(
    (g) =>
      g.rate === r &&
      (props.platform === 'all' || g.platform === props.platform) &&
      (props.groupId === 'all' || g.id === props.groupId)
  )
}

function chipClass(active: boolean): string {
  return active
    ? 'bg-[var(--ui-primary)] text-[var(--ui-text-inverted)] shadow-none'
    : 'bg-[var(--ui-bg)] text-[var(--ui-text-muted)] ring-1 ring-inset ring-[var(--ui-border)] enabled:hover:bg-[var(--ui-bg-muted)] enabled:hover:text-[var(--ui-text-highlighted)] enabled:hover:ring-[var(--ui-border-accented)]'
}
</script>

<style scoped>
/* 平台与分组筛选 chip 使用共享中性色 token,状态通过填充与边框区分。 */
.plaza-mobile-filter-summary { display:none; }
.plaza-sheet-backdrop { position:fixed; inset:0; z-index:80; display:flex; align-items:flex-end; background:rgb(0 0 0 / 42%); }
.plaza-filter-sheet { width:100%; max-height:82dvh; overflow:hidden; border:1px solid var(--ui-border); border-radius:16px 16px 0 0; background:var(--ui-bg); color:var(--ui-text); padding:16px 16px max(16px,env(safe-area-inset-bottom)); animation:plaza-sheet-in .5s cubic-bezier(.32,.72,0,1); }
.plaza-filter-sheet-head { display:flex; justify-content:space-between; align-items:center; color:var(--ui-text-highlighted); }
.plaza-filter-sheet-head button { width:36px; height:36px; border-radius:9999px; background:var(--ui-bg-muted); }
.plaza-filter-sheet-search { padding:10px 0; }
.plaza-filter-sheet-search input { width:100%; min-height:44px; border:1px solid var(--ui-border-accented); border-radius:12px; background:var(--ui-bg); padding:0 12px; color:var(--ui-text-highlighted); font-size:16px; }
.plaza-filter-sheet-options { max-height:58dvh; overflow:auto; display:grid; gap:5px; }
.plaza-filter-sheet-options button { min-height:44px; border-radius:10px; padding:8px 12px; text-align:left; color:var(--ui-text); }
.plaza-filter-sheet-options button[aria-selected=true] { background:var(--ui-bg-elevated); color:var(--ui-text-highlighted); font-weight:600; }
.plaza-filter-sheet-options button:disabled { opacity:.4; }
@keyframes plaza-sheet-in { from { transform:translateY(100%); opacity:.6; } to { transform:translateY(0); opacity:1; } }
@media (max-width:639px) {
  .plaza-mobile-filter-summary { display:grid; grid-template-columns:repeat(3,minmax(0,1fr)); gap:6px; }
  .plaza-mobile-filter-trigger { display:grid; gap:3px; min-width:0; border:1px solid var(--ui-border); border-radius:10px; background:var(--ui-bg); padding:8px; text-align:left; color:var(--ui-text-muted); font-size:10px; }
  .plaza-mobile-filter-trigger strong { overflow:hidden; color:var(--ui-text-highlighted); font-size:11px; text-overflow:ellipsis; white-space:nowrap; }
  .plaza-mobile-filter-trigger span { color:var(--ui-text-dimmed); }
  .plaza-filter-bar > div:not(.plaza-mobile-filter-summary):not(.plaza-sheet-backdrop) { display:none; }
}
@media (prefers-reduced-motion:reduce) { .plaza-filter-sheet { animation-duration:1ms; } }

</style>
