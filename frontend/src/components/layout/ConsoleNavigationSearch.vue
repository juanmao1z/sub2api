<template>
  <BaseDialog
    :show="show" :title="t('common.search')" headerless width="wide" close-on-click-outside
    @close="emit('close')"
  >
    <div class="center-palette flex flex-col overflow-hidden rounded-2xl">
      <div class="search-line flex h-14 shrink-0 items-center gap-3 border-b px-4">
        <Icon name="search" />
        <input
          v-model="query" autofocus role="combobox" type="text" autocomplete="off" spellcheck="false"
          aria-autocomplete="list" aria-expanded="true" aria-controls="console-results"
          :aria-activedescendant="results[active] ? `result-${active}` : undefined"
          :aria-label="t('common.search')" :placeholder="t('shell.search')"
          class="h-full min-w-0 flex-1 bg-transparent text-base outline-none"
          @keydown="onKeydown"
        />
        <button type="button" class="grid h-11 w-11 place-items-center" :aria-label="t('common.close')" @click="emit('close')">
          <Icon name="x" size="sm" />
        </button>
      </div>
      <div id="console-results" role="listbox" :aria-label="t('shell.navigation')" class="min-h-0 flex-1 overflow-y-auto overscroll-contain p-2">
        <template v-for="(item, index) in results" :key="item.path">
          <div v-if="!index || item.group !== results[index - 1].group" class="px-3 pb-1.5 pt-3 text-xs font-medium" role="presentation">
            {{ item.group }}
          </div>
          <div
            :id="`result-${index}`" role="option" :aria-selected="index === active"
            class="result flex cursor-pointer items-center gap-3 rounded-md px-3 text-sm"
            @mousemove="active = index" @mousedown.prevent @click="choose(item)"
          >
            <component :is="item.icon" class="h-5 w-5 shrink-0" />
            <span class="min-w-0 flex-1 truncate">{{ item.label }}</span>
            <Icon v-if="index === active" name="arrowRight" size="sm" />
          </div>
        </template>
        <div v-if="!results.length" role="status" class="grid h-full place-items-center text-sm">{{ t('shell.empty') }}</div>
      </div>
      <div class="search-line hidden shrink-0 items-center justify-end gap-4 border-t px-4 py-3 text-xs sm:flex">
        <span>↑ ↓ &nbsp;{{ t('shell.select') }}</span>
        <span>↵ &nbsp;{{ t('shell.open') }}</span>
        <span>Esc &nbsp;{{ t('common.close') }}</span>
      </div>
    </div>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Icon from '@/components/icons/Icon.vue'
import type { ConsoleLink } from './consoleNavigation'

const props = defineProps<{ show: boolean; links: ConsoleLink[]; actions: ConsoleLink[] }>()
const emit = defineEmits<{ close: [] }>()
const router = useRouter()
const { t } = useI18n()
const query = ref('')
const active = ref(0)
const results = computed(() => {
  const terms = query.value.trim().toLocaleLowerCase().split(/\s+/)
  return [
    ...props.actions.map(item => ({ ...item, group: t('shell.actions') })),
    ...props.links.map(item => ({ ...item, group: t('shell.navigation') }))
  ].filter(item => {
    const text = `${item.label} ${item.path} ${item.keywords || ''}`.toLocaleLowerCase()
    return terms.every(term => text.includes(term))
  })
})
watch(() => props.show, () => {
  query.value = ''
  active.value = 0
})
watch(results, () => {
  active.value = 0
  document.getElementById('console-results')?.scrollTo?.(0, 0)
})

function onKeydown(event: KeyboardEvent) {
  if (event.isComposing || !results.value.length) return
  if (event.key === 'Enter') {
    event.preventDefault()
    choose(results.value[active.value])
    return
  }
  if (event.key !== 'ArrowDown' && event.key !== 'ArrowUp') return
  event.preventDefault()
  const step = event.key === 'ArrowDown' ? 1 : -1
  const count = results.value.length
  active.value = (active.value + step + count) % count
  void nextTick(() => document.getElementById(`result-${active.value}`)?.scrollIntoView?.({ block: 'nearest' }))
}

function choose(item: ConsoleLink) {
  emit('close')
  if (item.native) window.location.assign(item.path)
  else void router.push(item.path)
}
</script>

<style scoped>
.center-palette {
  height: min(512px, calc(100dvh - 3rem));
  background: var(--ui-bg);
  color: var(--ui-text-muted);
}
.search-line { border-color: var(--ui-border); }
input { color: var(--ui-text-highlighted); }
.result { min-height: 40px; color: var(--ui-text); }
.result[aria-selected='true'] {
  background: var(--ui-bg-accented);
  color: var(--ui-text-highlighted);
}
@media (pointer: coarse) {
  .result { min-height: 44px; }
}
</style>
