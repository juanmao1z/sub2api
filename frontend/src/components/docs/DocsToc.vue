<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { onClickOutside, useWindowScroll } from '@vueuse/core'
import Icon from '@/components/icons/Icon.vue'

const props = defineProps<{ sections: { id: string; title: string }[]; inline: boolean }>()
const { t } = useI18n()
const router = useRouter()
const open = ref(false)
const toc = ref<HTMLElement>()
const { y } = useWindowScroll()
const current = computed(() => {
  if (!y.value) return props.sections[0]?.id
  return [...props.sections].reverse().find(item => {
    const section = document.getElementById(item.id)
    return section && section.getBoundingClientRect().top <= 155
  })?.id || props.sections[0]?.id
})
onClickOutside(toc, () => { open.value = false })
watch(() => props.sections, () => { open.value = false })
function jump(id: string) {
  open.value = false
  const route = router.currentRoute.value
  if (route.hash === `#${id}`) document.getElementById(id)?.scrollIntoView?.()
  else void router.push({ path: '/docs', query: route.query, hash: `#${id}` })
}
</script>

<template>
  <nav v-if="sections.length" ref="toc" class="docs-toc" :class="{ inline }" :aria-label="t('docsAgent.contents')" data-testid="docs-mobile-toc" @keydown.esc="open = false">
    <strong>{{ t('docsAgent.contents') }}</strong>
    <button type="button" data-testid="docs-mobile-toc-toggle" aria-controls="docs-contents" :aria-expanded="open" @click="open = !open">
      <Icon name="document" size="sm" />{{ t('docsAgent.contents') }}<Icon name="chevronDown" size="xs" />
    </button>
    <div id="docs-contents" :class="{ open }">
      <a v-for="item in sections" :key="item.id" :href="`#${item.id}`" :aria-current="current === item.id ? 'location' : undefined" @click.prevent="jump(item.id)">{{ item.title }}</a>
    </div>
  </nav>
</template>

<style scoped>
.docs-toc { width: fit-content; position: relative; z-index: 10; margin-bottom: 18px; font-size: 13px; line-height: 1.55; color: var(--ui-text-muted); }
.docs-toc strong { display: none; }
.docs-toc button { display: flex; align-items: center; gap: 6px; padding: 7px 11px; border: 1px solid var(--ui-border); border-radius: var(--radius-chip); }
.docs-toc button svg:last-child { transition: transform 200ms var(--motion-ease-out); }
.docs-toc button[aria-expanded=true] svg:last-child { transform: rotate(180deg); }
#docs-contents { display: none; position: absolute; top: calc(100% + 6px); width: min(310px, 88vw); max-height: 55dvh; overflow: auto; padding: 8px; background: var(--ui-bg); border: 1px solid var(--ui-border); border-radius: var(--radius-control); box-shadow: var(--app-shadow-popover); }
#docs-contents.open { display: block; }
.docs-toc a { display: block; padding: 8px 12px; border-radius: 6px; }
.docs-toc a:hover, .docs-toc [aria-current] { color: var(--ui-text-highlighted); background: var(--ui-bg-muted); }
@media (min-width: 1280px) {
  .docs-toc:not(.inline) { width: auto; grid-row: 1; grid-column: 2; position: sticky; top: calc(var(--docs-top) + 36px); }
  .docs-toc:not(.inline) button { display: none; }
  .docs-toc:not(.inline) strong { display: block; margin-bottom: 12px; font-weight: 550; color: var(--ui-text-highlighted); }
  .docs-toc:not(.inline) #docs-contents { display: block; position: static; width: auto; padding: 0; border: none; border-left: 1px solid var(--ui-border); border-radius: 0; box-shadow: none; }
  .docs-toc:not(.inline) a { padding: 6px 16px; border-radius: 0; }
  .docs-toc:not(.inline) [aria-current] { background: none; box-shadow: inset 2px 0 var(--ui-primary); }
}
</style>
