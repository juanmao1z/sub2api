<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute } from 'vue-router'
import { useEventListener, useScrollLock, useWindowScroll, useWindowSize } from '@vueuse/core'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'
import { resolveSiteLogo } from '@/utils/branding'
import { useClipboard } from '@/composables/useClipboard'
import { gatewayOrigin, resolveGuide } from '@/features/docs/agents'
import { buildArticles } from '@/features/docs/articles'
import Icon from '@/components/icons/Icon.vue'
import LocaleSwitcher from '@/components/common/LocaleSwitcher.vue'
import ThemeToggle from '@/components/common/ThemeToggle.vue'
import DocsSearch from '@/components/docs/DocsSearch.vue'
import DocsArticle from '@/components/docs/DocsArticle.vue'
import AgentSetupGuide from '@/components/docs/AgentSetupGuide.vue'
import DocsToc from '@/components/docs/DocsToc.vue'

const app = useAppStore()
const auth = useAuthStore()
const route = useRoute()
const { t, locale } = useI18n()
const { copyToClipboard } = useClipboard()
const { width } = useWindowSize()
const { y } = useWindowScroll()
const siteName = computed(() => app.cachedPublicSettings?.site_name?.trim() || window.location.hostname)
const logo = computed(() => resolveSiteLogo(app.siteLogo))
const origin = computed(() => gatewayOrigin(app.apiBaseUrl))
const pages = computed(() => buildArticles(origin.value, locale.value === 'zh'))
const pageIndex = computed(() => Math.max(0, pages.value.findIndex(item => item.id === route.query.page)))
const page = computed(() => pages.value[pageIndex.value])
const isGuide = computed(() => page.value.id === 'agent-setup')
const guide = computed(() => resolveGuide(route.query.device, route.query.agent, width.value < 768))
const guideSections = ref<Array<{ id: string; title: string }>>([])
const sections = computed(() => isGuide.value ? guideSections.value : page.value.sections)
const categories = computed(() => ['start', 'guides', 'media', 'integrations', 'account', 'reference'].map(id => ({
  id, title: t(`docsAgent.categories.${id}`), pages: pages.value.filter(item => item.category === id)
})).filter(category => category.pages.length))
const currentGroup = computed(() => categories.value.find(group => group.id === page.value.category)!)
const adjacent = computed(() => [
  { label: t('docsAgent.previous'), page: pages.value[pageIndex.value - 1] },
  { label: t('docsAgent.next'), page: pages.value[pageIndex.value + 1] }
].filter(direction => direction.page))
function pageLink(id: string) { return { path: '/docs', query: { page: id } } }
function copyPrompt() {
  const prompt = t('docsAgent.prompt', { name: siteName.value, docs: `${window.location.origin}/docs?page=agent-setup`, origin: origin.value })
  void copyToClipboard(prompt, t('docsAgent.promptCopied'))
}

const search = ref(false)
const collapsed = ref(false)
const drawer = ref(false)
const compact = computed(() => width.value < 1024)
const sidebarVisible = computed(() => compact.value ? drawer.value : !collapsed.value)
const menuButton = ref<HTMLButtonElement>()
const drawerClose = ref<HTMLButtonElement>()
const locked = useScrollLock(document.body)
const openGroups = ref(new Set([page.value.category]))
function toggleGroup(id: string) {
  if (openGroups.value.has(id)) openGroups.value.delete(id)
  else openGroups.value.add(id)
}
function toggleMenu() {
  if (compact.value) drawer.value = !drawer.value
  else collapsed.value = !collapsed.value
}
function openSearch() {
  drawer.value = false
  search.value = true
}
watch(compact, () => { drawer.value = false })
watch(drawer, async open => {
  locked.value = open
  await nextTick()
  if (open) drawerClose.value?.focus()
  else if (!search.value) menuButton.value?.focus({ preventScroll: true })
})
watch(() => route.fullPath, async () => {
  openGroups.value.add(page.value.category)
  drawer.value = false
  search.value = false
  if (route.hash) {
    await nextTick()
    const target = route.hash.slice(1)
    requestAnimationFrame(() => {
      if (sections.value.some(section => section.id === target)) document.getElementById(target)?.scrollIntoView?.()
    })
  }
}, { immediate: true })
useEventListener(window, 'keydown', event => {
  if (event.isComposing || event.defaultPrevented) return
  if ((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === 'k') {
    event.preventDefault()
    openSearch()
  } else if (event.key === 'Escape') drawer.value = false
})
</script>

<template>
  <div class="api-docs" :class="{ 'has-sidebar': sidebarVisible, 'is-guide': isGuide }">
    <a class="skip" href="#docs-content" :inert="drawer">{{ t('docsAgent.skip') }}</a>
    <header class="docs-header" :inert="drawer">
      <div class="header-line">
        <RouterLink class="brand" to="/home"><img :src="logo" alt="" /><span>{{ siteName }}</span></RouterLink>
        <button type="button" data-testid="docs-search-trigger" class="search-trigger" @click="openSearch">
          <Icon name="search" size="sm" />{{ t('docsAgent.search') }}<kbd>Ctrl K</kbd>
        </button>
        <nav class="links" :aria-label="t('docsAgent.title')">
          <button type="button" class="mobile-search" data-testid="docs-search-trigger-mobile" :aria-label="t('docsAgent.search')" @click="openSearch"><Icon name="search" /></button>
          <RouterLink to="/home">{{ t('docsAgent.home') }}</RouterLink>
          <RouterLink v-if="app.cachedPublicSettings?.model_plaza_enabled !== false" to="/model-plaza">{{ t('docsAgent.plaza') }}</RouterLink>
          <RouterLink :to="auth.isAuthenticated ? '/dashboard' : '/login'">{{ auth.isAuthenticated ? t('docsAgent.console') : t('docsAgent.login') }}</RouterLink>
          <span aria-current="page">{{ t('docsAgent.title') }}</span>
          <LocaleSwitcher /><ThemeToggle />
        </nav>
      </div>
      <div class="category-line">
        <button ref="menuButton" type="button" class="menu" :aria-expanded="sidebarVisible" aria-controls="docs-sidebar" :aria-label="t('docsAgent.menu')" @click="toggleMenu">
          <Icon :name="compact ? 'menu' : 'book'" size="sm" />{{ t('docsAgent.title') }}
        </button>
        <nav class="categories" :aria-label="t('docsAgent.menu')">
          <RouterLink v-for="group in categories" :key="group.id" :to="pageLink(group.pages[0].id)" :aria-current="page.category === group.id ? 'page' : undefined">{{ group.title }}</RouterLink>
        </nav>
      </div>
    </header>
    <button v-if="drawer" class="veil" type="button" tabindex="-1" :aria-label="t('docsAgent.close')" @click="drawer = false" />
    <aside id="docs-sidebar" :inert="!sidebarVisible" :role="drawer ? 'dialog' : undefined" :aria-modal="drawer || undefined" :aria-label="t('docsAgent.menu')">
      <div v-if="drawer" class="drawer-top">
        <strong>{{ t('docsAgent.menu') }}</strong>
        <button ref="drawerClose" type="button" :aria-label="t('docsAgent.close')" @click="drawer = false"><Icon name="x" /></button>
      </div>
      <button type="button" data-testid="docs-search" class="side-search" @click="openSearch"><Icon name="search" size="sm" />{{ t('docsAgent.search') }}</button>
      <div v-for="group in categories" :key="group.id" class="docs-group" :data-testid="`docs-group-${group.id}`">
        <button type="button" :aria-expanded="openGroups.has(group.id)" :aria-controls="`group-${group.id}`" :data-testid="`docs-group-toggle-${group.id}`" @click="toggleGroup(group.id)">
          {{ group.title }}<span v-if="page.category === group.id" class="dot" />
          <small>{{ group.pages.length }}</small><Icon name="chevronRight" size="xs" />
        </button>
        <div :id="`group-${group.id}`" class="group-wrap" :inert="!openGroups.has(group.id)" :data-testid="`docs-group-list-${group.id}`">
          <div><ul>
            <li v-for="item in group.pages" :key="item.id">
              <RouterLink :to="pageLink(item.id)" :aria-current="item.id === page.id ? 'page' : undefined" @click="drawer = false">{{ item.title }}</RouterLink>
            </li>
          </ul></div>
        </div>
      </div>
    </aside>
    <main id="docs-content" :inert="drawer" tabindex="-1">
      <div class="docs-body">
        <DocsToc :sections="sections" :inline="isGuide" />
        <article :key="page.id" class="docs-article" data-testid="docs-article">
          <AgentSetupGuide v-if="isGuide" :guide="guide" :origin="origin" :site-name="siteName" @toc="guideSections = $event" />
          <template v-else>
            <nav data-testid="docs-breadcrumbs" class="breadcrumb" :aria-label="t('docsAgent.title')">
              <RouterLink to="/docs">{{ t('docsAgent.title') }}</RouterLink><Icon name="chevronRight" size="xs" />
              <RouterLink data-testid="docs-breadcrumb-category" :to="pageLink(currentGroup.pages[0].id)">{{ currentGroup.title }}</RouterLink>
              <Icon name="chevronRight" size="xs" /><span>{{ page.title }}</span>
            </nav>
            <DocsArticle :article="page" :origin="origin">
              <template #actions>
                <div class="article-actions" data-testid="docs-quick-actions">
                  <button type="button" class="copy-prompt" @click="copyPrompt"><Icon name="sparkles" size="sm" />{{ t('docsAgent.promptAction') }}<Icon name="copy" size="sm" /></button>
                  <RouterLink v-if="page.category === 'start' || page.category === 'account'" to="/keys?create=1"><Icon name="key" size="sm" />{{ t('docsAgent.create') }}</RouterLink>
                  <RouterLink v-if="page.id === 'image-generation'" to="/docs/batch-image">{{ t('docsAgent.batch') }}<Icon name="arrowRight" size="sm" /></RouterLink>
                  <RouterLink v-else :to="{ path: '/docs', query: { page: 'agent-setup', ...(page.category === 'integrations' && {agent: page.id}) } }">{{ t('docsAgent.guide') }}<Icon name="arrowRight" size="sm" /></RouterLink>
                </div>
              </template>
            </DocsArticle>
          </template>
          <nav class="pagination" :aria-label="t('docsAgent.menu')">
            <RouterLink v-for="item in adjacent" :key="item.label" :to="pageLink(item.page.id)">
              <small>{{ item.label }}</small>{{ item.page.title }}
            </RouterLink>
          </nav>
        </article>
      </div>
      <a v-if="y > 460" href="#docs-content" data-testid="docs-back-to-top" class="back-top" :aria-label="t('docsAgent.top')"><Icon name="arrowUp" /></a>
    </main>
    <DocsSearch :show="search" :pages="pages" @close="search = false" />
  </div>
</template>

<style scoped>
.api-docs { --docs-top: 105px; --docs-side: 272px; --docs-pad: 28px; min-height: 100dvh; background: var(--ui-bg); color: var(--ui-text); font-size: 14px; }
.skip { position: fixed; left: 8px; top: 8px; z-index: 61; padding: 10px; background: var(--ui-primary); color: var(--signal-on-accent); transform: translateY(-150%); }
.skip:focus { transform: none; }
.docs-header { position: sticky; top: 0; z-index: 40; background: color-mix(in oklab, var(--ui-bg) 92%, transparent); backdrop-filter: blur(12px) saturate(1.5); border-bottom: 1px solid var(--ui-border); }
.header-line, .category-line, .brand, .links, .menu, .search-trigger, .categories, .side-search, .copy-prompt, .drawer-top, .docs-group button, .breadcrumb { display: flex; align-items: center; gap: 8px; }
.header-line, .category-line { padding: 0 var(--docs-pad); gap: 18px; }
.header-line { height: 56px; }
.category-line { height: 48px; border-top: 1px solid var(--ui-border-muted); gap: 24px; }
.brand { min-width: 0; font-weight: 650; font-size: 17px; color: var(--ui-text-highlighted); letter-spacing: -.025em; }
.brand img { height: 28px; width: 28px; object-fit: contain; }
.brand span { overflow: hidden; white-space: nowrap; text-overflow: ellipsis; }
.links { flex-shrink: 0; margin-left: auto; gap: 18px; color: var(--ui-text-muted); }
.links :deep(.theme-toggle), .mobile-search, .drawer-top button { width: 36px; height: 36px; justify-content: center; align-items: center; border-radius: var(--radius-pill); font-size: 20px; }
.links :deep(.theme-toggle:hover), .mobile-search:hover, .drawer-top button:hover { background: var(--ui-bg-elevated); }
.mobile-search { display: none; }
.menu { flex-shrink: 0; color: var(--ui-text-highlighted); font-weight: 600; }
.categories { height: 100%; gap: 24px; overflow-x: auto; scrollbar-width: none; color: var(--ui-text-muted); }
.categories a { height: 100%; display: grid; place-items: center; white-space: nowrap; border-bottom: 2px solid transparent; }
.categories a[aria-current] { border-color: var(--ui-primary); }
.links a:hover, .categories a:hover, [aria-current=page] { color: var(--ui-text-highlighted); font-weight: 500; }
.search-trigger, .side-search { padding: 0 12px; height: 36px; border: 1px solid var(--ui-border); border-radius: var(--radius-control); color: var(--ui-text-muted); background: var(--ui-bg-muted); font-size: 13px; }
.search-trigger { min-width: 200px; }
kbd { margin-left: auto; background: var(--ui-bg); border-radius: 6px; padding: 1px 6px; border: 1px solid var(--ui-border); font-size: 11px; }
.search-trigger:hover, .side-search:hover { border-color: var(--ui-border-accented); color: var(--ui-text-highlighted); }
.side-search { width: 100%; margin-bottom: 14px; }
#docs-sidebar { position: fixed; inset: var(--docs-top) auto 0 0; z-index: 30; width: var(--docs-side); overflow-y: auto; overscroll-behavior: contain; border-right: 1px solid var(--ui-border); background: var(--ui-bg); padding: 22px 18px 44px; transform: translateX(-100%); transition: transform .2s var(--motion-ease-drawer); }
.has-sidebar #docs-sidebar { transform: none; }
.drawer-top { justify-content: space-between; margin-bottom: 16px; }
.drawer-top button { display: inline-flex; }
.veil { position: fixed; inset: 0; z-index: 45; background: rgb(0 0 0 / 40%); }
.docs-group button { width: 100%; min-height: 39px; font-weight: 550; padding: 6px 10px; border-radius: var(--radius-chip); color: var(--ui-text-highlighted); }
.docs-group button:hover, .docs-group a:hover, .docs-group a[aria-current] { background: var(--ui-bg-elevated); color: var(--ui-text-highlighted); }
.docs-group button svg { color: var(--ui-text-muted); transition: transform 200ms var(--motion-ease-out); }
.docs-group button[aria-expanded=true] svg { transform: rotate(90deg); }
.dot { background: var(--ui-primary); width: 6px; height: 6px; border-radius: 50%; }
.docs-group small { margin-left: auto; color: var(--ui-text-muted); font-size: 11px; font-variant-numeric: tabular-nums; font-weight: 400; }
.group-wrap { display: grid; grid-template-rows: 0fr; transition: grid-template-rows .2s var(--motion-ease-out); }
button[aria-expanded=true] + .group-wrap { grid-template-rows: 1fr; }
.group-wrap > div { overflow: hidden; }
.docs-group ul { margin: 4px 0 8px 12px; padding-left: 10px; border-left: 1px solid var(--ui-border); }
.docs-group a { display: block; border-radius: 6px; padding: 7px 10px; color: var(--ui-text-muted); font-size: 13.5px; }
main { scroll-margin-top: var(--docs-top); outline: none; }
.has-sidebar main { padding-left: var(--docs-side); }
.docs-body { max-width: 1420px; margin: auto; padding: 36px clamp(24px, 3.25vw, 60px) 80px; }
.is-guide .docs-body { max-width: 1480px; }
.docs-article { animation: docs-glide .16s var(--motion-ease-out); min-width: 0; }
@keyframes docs-glide { from { opacity: 0; transform: translateY(5px); } to { opacity: 1; transform: translateY(0); } }
.docs-article :deep(section[id]) { scroll-margin-top: calc(var(--docs-top) + 26px); }
.breadcrumb { font-size: 13px; margin-bottom: 22px; color: var(--ui-text-muted); flex-wrap: wrap; }
.breadcrumb span, .breadcrumb a:hover { color: var(--ui-text-highlighted); }
.copy-prompt { background: var(--signal-command); color: var(--signal-on-accent); padding: 10px 16px; width: fit-content; border-radius: var(--radius-pill); font-weight: 500; }
.copy-prompt:hover { background: var(--signal-command-hover); }
.article-actions, .article-actions a { display: flex; gap: 10px; align-items: center; flex-wrap: wrap; }
.article-actions a { gap: 6px; min-height: 40px; border-radius: var(--radius-pill); border: 1px solid var(--ui-border); padding: 8px 14px; }
.article-actions a:hover { background: var(--ui-bg-muted); }
.pagination { display: flex; gap: 14px; border-top: 1px solid var(--ui-border); margin-top: 54px; padding-top: 26px; }
.pagination a { flex: 1; border: 1px solid var(--ui-border); border-radius: var(--radius-card); padding: 15px 18px; }
.pagination a:hover { background: var(--ui-bg-muted); }
.pagination a:last-child { text-align: right; }
.pagination small { display: block; color: var(--ui-text-muted); padding-bottom: 5px; }
.back-top { display: grid; place-items: center; position: fixed; right: 20px; bottom: 24px; width: 40px; height: 40px; border: 1px solid var(--ui-border); background: var(--ui-bg); border-radius: var(--radius-pill); box-shadow: var(--app-shadow-popover); }
@media (min-width: 1280px) {
  .api-docs:not(.is-guide) .docs-body { display: grid; grid-template-columns: minmax(0, 1040px) 216px; gap: 48px; align-items: start; justify-content: center; }
}
@media (max-width: 1023px) {
  #docs-sidebar { top: 0; z-index: 50; width: min(320px, 88vw); padding-top: 12px; }
  .has-sidebar main { padding-left: 0; }
  .docs-group a { padding-block: 10px; }
  .links { gap: 10px; }
}
@media (max-width: 767px) {
  .api-docs { --docs-pad: 16px; }
  .links > a, .links > span, .search-trigger { display: none; }
  .mobile-search { display: inline-flex; }
  .links { gap: 4px; }
  .header-line, .category-line { gap: 14px; }
  .category-line { padding-right: 0; }
  .categories { gap: 20px; padding-right: 16px; }
  .docs-body { padding: 22px 16px 52px; }
}
</style>
