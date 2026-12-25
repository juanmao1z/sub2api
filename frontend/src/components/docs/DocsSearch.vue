<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Icon from '@/components/icons/Icon.vue'
import { agents, guideLink, mobileApps } from '@/features/docs/agents'
import type { DocsArticleData } from '@/features/docs/articles'

const props = defineProps<{ show: boolean; pages: DocsArticleData[] }>()
const emit = defineEmits<{ close: [] }>()
const router = useRouter()
const { t } = useI18n()
const query = ref('')
const cursor = ref(0)
const list = ref<HTMLElement>()
const entries = computed(() => [
  ...props.pages.map(page => ({
    title: page.title, group: t(`docsAgent.categories.${page.category}`),
    keywords: [page.id, page.description, ...page.sections.flatMap(section => [
      section.title, ...section.paragraphs || [], ...section.bullets || [],
      ...(section.code || []).map(sample => sample.code), ...(section.table?.rows || []).flat()
    ])].join(' '),
    to: { path: '/docs', query: { page: page.id } }
  })),
  ...agents.map(agent => ({
    title: agent.name, group: t('docsAgent.desktop'), keywords: `${agent.id} ${agent.protocol} ${agent.vendor} ${t(`docsAgent.clients.${agent.id}`)}`,
    to: guideLink('desktop', agent.id)
  })),
  ...mobileApps.map(app => ({
    title: app.name, group: t('docsAgent.mobile'), keywords: `${app.id} ${app.os} ${t(`docsAgent.clients.${app.id}`)}`,
    to: guideLink('mobile', app.id)
  }))
])
const results = computed(() => {
  const terms = query.value.trim().toLowerCase().split(/\s+/)
  return entries.value.filter(entry => {
    const text = `${entry.title} ${entry.group} ${entry.keywords}`.toLowerCase()
    return terms.every(term => text.includes(term))
  })
})
watch(() => props.show, open => {
  if (open) { query.value = ''; cursor.value = 0 }
})
watch(query, () => { cursor.value = 0; if (list.value) list.value.scrollTop = 0 })
function move(delta: number) {
  const count = results.value.length
  if (!count) return
  cursor.value = (cursor.value + delta + count) % count
  list.value?.children[cursor.value]?.scrollIntoView?.({ block: 'nearest' })
}
function openSelected(event: KeyboardEvent) {
  const entry = results.value[cursor.value]
  if (event.isComposing || !entry) return
  emit('close')
  void router.push(entry.to)
}
</script>

<template>
  <BaseDialog :show="show" :title="t('docsAgent.search')" headerless close-on-click-outside @close="emit('close')">
    <div class="docs-search" data-testid="docs-search-modal">
      <div class="input-row">
        <Icon name="search" />
        <input
          v-model="query" type="search" autofocus autocomplete="off" data-testid="docs-search-modal-input"
          :aria-label="t('docsAgent.search')" :placeholder="t('docsAgent.search')"
          role="combobox" aria-expanded="true" aria-controls="docs-results" :aria-activedescendant="results.length ? `docs-result-${cursor}` : undefined"
          @keydown.down.prevent="move(1)" @keydown.up.prevent="move(-1)" @keydown.enter="openSelected"
        />
        <button type="button" data-testid="docs-search-modal-close" :aria-label="t('docsAgent.close')" @click="emit('close')">Esc</button>
      </div>
      <div id="docs-results" ref="list" role="listbox" :aria-label="t('docsAgent.search')" class="results">
        <RouterLink
          v-for="(entry, index) in results" :id="`docs-result-${index}`" :key="entry.group + entry.title"
          :to="entry.to" :data-testid="`docs-search-result-${index}`" role="option" :aria-selected="cursor === index"
          @mousemove="cursor = index" @click="emit('close')"
        >
          <Icon name="document" size="sm" />
          <span>{{ entry.title }}<small>{{ entry.group }}</small></span>
          <Icon v-if="cursor === index" name="arrowRight" size="sm" />
        </RouterLink>
      </div>
      <p v-if="!results.length" role="status">{{ t('docsAgent.empty') }}</p>
      <footer>{{ t('docsAgent.searchHint') }}</footer>
    </div>
  </BaseDialog>
</template>

<style scoped>
.docs-search { display: flex; flex-direction: column; height: min(512px, 74dvh); color: var(--ui-text); animation: docs-search-fade .13s var(--motion-ease-out); }
@keyframes docs-search-fade { from { opacity: 0; } to { opacity: 1; } }
.input-row, .results a { display: flex; align-items: center; gap: 12px; padding-inline: 16px; }
.input-row { min-height: 56px; border-bottom: 1px solid var(--ui-border); }
.input-row input { min-width: 0; flex: 1; height: 48px; background: none; border: none; outline: none; font-size: 16px; }
.input-row button { padding: 3px 8px; border-radius: var(--radius-chip); border: 1px solid var(--ui-border); font-size: 12px; }
.results { padding: 8px; overflow: auto; overscroll-behavior: contain; }
.results a { padding-block: 9px; border-radius: var(--radius-chip); font-size: 14px; }
.results a[aria-selected=true] { background: var(--ui-bg-elevated); color: var(--ui-text-highlighted); }
.results span { flex: 1; }
.results small, footer, p { display: block; font-size: 12px; color: var(--ui-text-muted); }
footer { border-top: 1px solid var(--ui-border); padding: 10px 18px; margin-top: auto; }
p { text-align: center; padding-top: 32px; font-size: 14px; }
</style>
