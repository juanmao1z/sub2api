<template>
  <Transition name="drawer-veil">
    <div v-if="mobileOpen" class="fixed inset-0 z-40 bg-black/40 lg:hidden" aria-hidden="true" @click="closeMobile" />
  </Transition>
  <aside
    id="console-sidebar" ref="drawer" tabindex="-1" class="signal-sidebar fixed inset-y-0 left-0 z-40 flex flex-col"
    :class="{ rail: sidebarCollapsed, open: mobileOpen }"
    :role="mobileOpen ? 'dialog' : undefined" :aria-modal="mobileOpen || undefined"
    :aria-label="t('shell.navigation')" @keydown.esc="closeMobile" @keydown.tab="trapFocus"
  >
    <div class="brand-line flex h-16 shrink-0 items-center gap-2.5 px-4">
      <router-link :to="homePath" class="shrink-0" :aria-label="appStore.siteName" @click="closeMobile">
        <img :src="siteLogo" alt="" class="h-8 w-8 rounded-lg object-contain" />
      </router-link>
      <div v-if="!sidebarCollapsed" class="sidebar-brand">
        <router-link :to="homePath" class="truncate text-base font-semibold" @click="closeMobile">{{ appStore.siteName }}</router-link>
        <VersionBadge v-if="isAdmin" :version="appStore.siteVersion" />
      </div>
      <button type="button" class="grid h-11 w-11 shrink-0 place-items-center lg:hidden" :aria-label="t('common.close')" @click="closeMobile">
        <Icon name="x" />
      </button>
    </div>
    <button
      type="button" class="search-trigger mx-3 mb-3 flex h-9 shrink-0 items-center gap-2 rounded-xl px-3 text-sm"
      aria-keyshortcuts="Control+k Meta+k" :aria-label="t('common.search')" :title="t('common.search') + ' (Ctrl+K)'"
      @click="openSearch"
    >
      <Icon name="search" size="sm" />
      <template v-if="!sidebarCollapsed">
        {{ t('common.search') }}<kbd class="ml-auto rounded border px-1.5 py-0.5 font-sans text-xs">Ctrl K</kbd>
      </template>
    </button>
    <nav ref="sidebarNavRef" class="signal-sidebar-nav min-h-0 flex-1 overflow-y-auto overscroll-contain px-3 pb-4" :aria-label="t('shell.navigation')">
      <SidebarBilling v-if="showBilling" :purchase-label="billingAction" @navigate="closeMobile" />
      <section v-for="section in sections" :key="section.key" class="nav-section" :aria-label="section.label">
        <template v-if="!sidebarCollapsed">
          <button
            v-if="section.collapsible" type="button" class="section-toggle" :data-section="section.key"
            :aria-expanded="isSectionExpanded(section)" @click="toggleSection(section)"
          >
            <span class="truncate">{{ section.label }}</span>
            <span v-if="!isSectionExpanded(section) && isSectionActive(section)" class="section-dot" aria-hidden="true" />
            <Icon name="chevronRight" size="xs" class="nav-chevron ml-auto" :class="{ 'rotate-90': isSectionExpanded(section) }" aria-hidden="true" />
          </button>
          <h2 v-else-if="section.label" class="mb-1 px-2 text-xs font-medium">{{ section.label }}</h2>
        </template>
        <button
          v-if="sidebarCollapsed && section.collapsible && section.defaultExpanded === false"
          type="button" class="nav-link" :aria-label="section.label" :title="section.label"
          :class="{ current: isSectionActive(section) }" @click="toggleSection(section)"
        >
          <component :is="section.railIcon" class="nav-icon" />
        </button>
        <div
          v-else
          :class="{
            'accordion section-accordion': section.collapsible && !sidebarCollapsed,
            expanded: section.collapsible && !sidebarCollapsed && isSectionExpanded(section)
          }"
          :inert="sidebarCollapsed || isSectionExpanded(section) ? undefined : true"
        >
          <div :class="{ 'min-h-0 overflow-hidden': section.collapsible && !sidebarCollapsed }">
            <template v-for="item in section.items" :key="item.path">
              <template v-if="item.children">
                <button
                  type="button" class="nav-link" :aria-label="item.label" :title="sidebarCollapsed ? item.label : undefined"
                  :aria-expanded="!sidebarCollapsed && isGroupExpanded(item)" :class="{ current: isGroupActive(item) && (sidebarCollapsed || !isGroupExpanded(item)) }"
                  :data-group="item.path" @click="toggleGroup(item, section)"
                >
                  <component :is="item.icon" class="nav-icon" />
                  <template v-if="!sidebarCollapsed">
                    <span class="truncate">{{ item.label }}</span>
                    <Icon name="chevronRight" size="sm" class="nav-chevron ml-auto" aria-hidden="true" :class="{ 'rotate-90': isGroupExpanded(item) }" />
                  </template>
                </button>
                <div
                  v-if="!sidebarCollapsed" class="accordion" :class="{ expanded: isGroupExpanded(item) }"
                  :inert="isGroupExpanded(item) ? undefined : true"
                >
                  <div class="min-h-0 overflow-hidden">
                    <div class="nav-group-children">
                      <router-link
                        v-for="child in item.children" :key="child.path" :to="child.path"
                        :id="tourIds[child.path]" :aria-label="child.label"
                        :data-tour="child.path === '/keys' ? 'sidebar-my-keys' : undefined"
                        class="nav-link nested" :class="{ current: isActive(child.path) }" @click="handleMenuItemClick(child.path)"
                      >
                        <span v-if="child.iconSvg" class="sidebar-svg-icon nav-icon" v-html="sanitizeSvg(child.iconSvg)"></span>
                        <component :is="child.icon" v-else class="nav-icon" />
                        <span class="truncate">{{ child.label }}</span>
                      </router-link>
                    </div>
                  </div>
                </div>
              </template>
              <a
                v-else-if="item.native" href="/canvas/" class="nav-link" :title="item.label" :aria-label="item.label" @click="closeMobile"
              >
                <component :is="item.icon" class="nav-icon" />
                <span v-if="!sidebarCollapsed">{{ item.label }}</span>
              </a>
              <router-link
                v-else :id="tourIds[item.path]" :to="item.path" class="nav-link" :class="{ current: isActive(item.path) }"
                :title="sidebarCollapsed ? item.label : undefined" :aria-label="item.label"
                :data-tour="item.path === '/keys' ? 'sidebar-my-keys' : undefined" @click="handleMenuItemClick(item.path)"
              >
                <span v-if="item.iconSvg" class="sidebar-svg-icon nav-icon" v-html="sanitizeSvg(item.iconSvg)"></span>
                <component :is="item.icon" v-else class="nav-icon" />
                <span v-if="!sidebarCollapsed" class="truncate">{{ item.label }}</span>
              </router-link>
            </template>
          </div>
        </div>
      </section>
    </nav>
    <footer class="shrink-0 border-t px-2.5 pb-2 pt-1.5">
      <div class="flex" :class="{ 'flex-col': sidebarCollapsed }">
        <router-link
          v-for="item in footerLinks" :key="item.path" :to="item.path" class="nav-link footer-link"
          :title="item.label" :aria-label="item.label" :target="item.path === '/docs' ? '_blank' : undefined"
          rel="noopener noreferrer" @click="closeMobile"
        >
          <component :is="item.icon" class="nav-icon" />
          <template v-if="!sidebarCollapsed">
            <span class="truncate">{{ item.label }}</span>
            <Icon v-if="item.path === '/docs'" name="externalLink" size="xs" />
          </template>
        </router-link>
      </div>
      <UserMenu v-if="authStore.user" :collapsed="sidebarCollapsed" />
    </footer>
  </aside>
  <ConsoleNavigationSearch :show="searchOpen" :links="searchLinks" :actions="quickActions" @close="searchOpen = false" />
</template>

<script setup lang="ts">
import {
  computed, defineAsyncComponent, h, nextTick, onBeforeMount, onBeforeUnmount,
  onMounted, ref, watch, watchPostEffect, type Component
} from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useAdminSettingsStore, useAppStore, useAuthStore, useOnboardingStore } from '@/stores'
import VersionBadge from '@/components/common/VersionBadge.vue'
import Icon from '@/components/icons/Icon.vue'
import { sanitizeSvg } from '@/utils/sanitize'
import { sanitizeUrl } from '@/utils/url'
import { FeatureFlags, makeSidebarFlag } from '@/utils/featureFlags'
import { resolveSiteBillingMode } from '@/utils/siteBillingMode'
import { useBatchImageAccess } from '@/composables/useBatchImageAccess'
import { adminRoutes } from '@/router/adminRoutes'
import { resolveSiteLogo } from '@/utils/branding'
import type { ConsoleLink } from './consoleNavigation'
import ConsoleNavigationSearch from './ConsoleNavigationSearch.vue'
import UserMenu from './UserMenu.vue'

interface NavItem extends ConsoleLink {
  iconSvg?: string
  hideInSimpleMode?: boolean
  children?: NavItem[]
  /**
   * When true, the parent item only toggles the expand/collapse state and
   * does NOT navigate to its `path`. The `path` is purely a stable key.
   */
  expandOnly?: boolean
  /**
   * 可选的功能开关 getter。返回 false 时菜单项被隐藏；返回 undefined/true 时显示。
   * 宽容策略（undefined → 显示）避免 public settings 未加载完成时菜单闪烁消失。
   * Getter 里访问的 reactive 来源（store / composable）会被 computed 自动追踪，
   * 开关切换时菜单自动更新。
   */
  featureFlag?: () => boolean | undefined
}

// applyFeatureFlags 递归过滤掉 featureFlag() === false 的节点（含子节点）。
// 使用 `!== false` 宽容语义：undefined（设置未加载）或 true 都视为显示。
function applyFeatureFlags(items: NavItem[]): NavItem[] {
  const out: NavItem[] = []
  for (const item of items) {
    if (item.featureFlag && item.featureFlag() === false) continue
    if (item.children) {
      const children = applyFeatureFlags(item.children)
      if (children.length) out.push({ ...item, children })
    } else {
      out.push(item)
    }
  }
  return out
}

const SidebarBilling = defineAsyncComponent(() => import('./SidebarBilling.vue').then(module => module.default))
const { t } = useI18n()
const route = useRoute()
const appStore = useAppStore()
const authStore = useAuthStore()
const onboardingStore = useOnboardingStore()
const adminSettingsStore = useAdminSettingsStore()
const { canUseBatchImage, refreshBatchImageAccess } = useBatchImageAccess()

const sidebarCollapsed = computed(() => appStore.sidebarCollapsed && !appStore.mobileOpen)
const mobileOpen = computed(() => appStore.mobileOpen)
const isAdmin = computed(() => authStore.isAdmin)
const sidebarNavRef = ref<HTMLElement | null>(null)
const homePath = computed(() => (isAdmin.value ? '/admin/dashboard' : '/dashboard'))

// Only manual choices are persisted. Untouched groups follow the active route.
const groupStorageKey = 'sub2api:sidebar:groups'
const sectionStorageKey = 'sub2api:sidebar:sections'
const groupExpandOverrides = ref<Map<string, boolean>>(new Map())
const sectionExpandOverrides = ref<Map<string, boolean>>(new Map())

function loadExpandMap(key: string): Map<string, boolean> {
  const overrides = new Map<string, boolean>()
  try {
    const entries: unknown = JSON.parse(sessionStorage.getItem(key) ?? '[]')
    if (Array.isArray(entries)) {
      for (const entry of entries) {
        if (Array.isArray(entry) && typeof entry[0] === 'string' && typeof entry[1] === 'boolean') {
          overrides.set(entry[0], entry[1])
        }
      }
    }
  } catch { /* Storage can be blocked or contain invalid JSON. */ }
  return overrides
}

function saveExpandMap(key: string, overrides: Map<string, boolean>) {
  try {
    sessionStorage.setItem(key, JSON.stringify([...overrides]))
  } catch { /* Keep in-memory overrides when storage is unavailable. */ }
}

onBeforeMount(() => {
  groupExpandOverrides.value = loadExpandMap(groupStorageKey)
  sectionExpandOverrides.value = loadExpandMap(sectionStorageKey)
})

const siteLogo = computed(() => resolveSiteLogo(sanitizeUrl(appStore.siteLogo || '', { allowRelative: true, allowDataUrl: true })))
const drawer = ref<HTMLElement | null>(null)
const searchOpen = ref(false)
function makeIcon(name: InstanceType<typeof Icon>['$props']['name']): Component {
  return { render: () => h(Icon, { name }) }
}
const GuideIcon = makeIcon('book')
const ConnectionIcon = makeIcon('terminal')
const CanvasIcon = makeIcon('sparkles')
const PlazaIcon = makeIcon('grid')
const SupportIcon = makeIcon('chatBubble')

const DashboardIcon = {
  render: () =>
    h(
      'svg',
      { fill: 'none', viewBox: '0 0 24 24', stroke: 'currentColor', 'stroke-width': '1.5' },
      [
        h('path', {
          'stroke-linecap': 'round',
          'stroke-linejoin': 'round',
          d: 'M3.75 6A2.25 2.25 0 016 3.75h2.25A2.25 2.25 0 0110.5 6v2.25a2.25 2.25 0 01-2.25 2.25H6a2.25 2.25 0 01-2.25-2.25V6zM3.75 15.75A2.25 2.25 0 016 13.5h2.25a2.25 2.25 0 012.25 2.25V18a2.25 2.25 0 01-2.25 2.25H6A2.25 2.25 0 013.75 18v-2.25zM13.5 6a2.25 2.25 0 012.25-2.25H18A2.25 2.25 0 0120.25 6v2.25A2.25 2.25 0 0118 10.5h-2.25a2.25 2.25 0 01-2.25-2.25V6zM13.5 15.75a2.25 2.25 0 012.25-2.25H18a2.25 2.25 0 012.25 2.25V18A2.25 2.25 0 0118 20.25h-2.25A2.25 2.25 0 0113.5 18v-2.25z'
        })
      ]
    )
}

const KeyIcon = {
  render: () =>
    h(
      'svg',
      { fill: 'none', viewBox: '0 0 24 24', stroke: 'currentColor', 'stroke-width': '1.5' },
      [
        h('path', {
          'stroke-linecap': 'round',
          'stroke-linejoin': 'round',
          d: 'M15.75 5.25a3 3 0 013 3m3 0a6 6 0 01-7.029 5.912c-.563-.097-1.159.026-1.563.43L10.5 17.25H8.25v2.25H6v2.25H2.25v-2.818c0-.597.237-1.17.659-1.591l6.499-6.499c.404-.404.527-1 .43-1.563A6 6 0 1121.75 8.25z'
        })
      ]
    )
}

const BatchImageIcon = {
  render: () =>
    h(
      'svg',
      { fill: 'none', viewBox: '0 0 24 24', stroke: 'currentColor', 'stroke-width': '1.5' },
      [
        h('path', {
          'stroke-linecap': 'round',
          'stroke-linejoin': 'round',
          d: 'M6.827 6.175A2.31 2.31 0 015.186 7.23c-.38.054-.757.112-1.134.175C2.999 7.58 2.25 8.507 2.25 9.574V18a2.25 2.25 0 002.25 2.25h15A2.25 2.25 0 0021.75 18V9.574c0-1.067-.75-1.994-1.802-2.169a47.865 47.865 0 00-1.134-.175 2.31 2.31 0 01-1.64-1.055l-.822-1.316a2.25 2.25 0 00-1.906-1.059H9.554a2.25 2.25 0 00-1.906 1.059l-.821 1.316z'
        }),
        h('path', {
          'stroke-linecap': 'round',
          'stroke-linejoin': 'round',
          d: 'M16.5 12.75a4.5 4.5 0 11-9 0 4.5 4.5 0 019 0zM18.75 10.5h.008v.008h-.008V10.5z'
        })
      ]
    )
}

const ChartIcon = {
  render: () =>
    h(
      'svg',
      { fill: 'none', viewBox: '0 0 24 24', stroke: 'currentColor', 'stroke-width': '1.5' },
      [
        h('path', {
          'stroke-linecap': 'round',
          'stroke-linejoin': 'round',
          d: 'M3 13.125C3 12.504 3.504 12 4.125 12h2.25c.621 0 1.125.504 1.125 1.125v6.75C7.5 20.496 6.996 21 6.375 21h-2.25A1.125 1.125 0 013 19.875v-6.75zM9.75 8.625c0-.621.504-1.125 1.125-1.125h2.25c.621 0 1.125.504 1.125 1.125v11.25c0 .621-.504 1.125-1.125 1.125h-2.25a1.125 1.125 0 01-1.125-1.125V8.625zM16.5 4.125c0-.621.504-1.125 1.125-1.125h2.25C20.496 3 21 3.504 21 4.125v15.75c0 .621-.504 1.125-1.125 1.125h-2.25a1.125 1.125 0 01-1.125-1.125V4.125z'
        })
      ]
    )
}

const GiftIcon = {
  render: () =>
    h(
      'svg',
      { fill: 'none', viewBox: '0 0 24 24', stroke: 'currentColor', 'stroke-width': '1.5' },
      [
        h('path', {
          'stroke-linecap': 'round',
          'stroke-linejoin': 'round',
          d: 'M21 11.25v8.25a1.5 1.5 0 01-1.5 1.5H5.25a1.5 1.5 0 01-1.5-1.5v-8.25M12 4.875A2.625 2.625 0 109.375 7.5H12m0-2.625V7.5m0-2.625A2.625 2.625 0 1114.625 7.5H12m0 0V21m-8.625-9.75h18c.621 0 1.125-.504 1.125-1.125v-1.5c0-.621-.504-1.125-1.125-1.125h-18c-.621 0-1.125.504-1.125 1.125v1.5c0 .621.504 1.125 1.125 1.125z'
        })
      ]
    )
}

const UserIcon = {
  render: () =>
    h(
      'svg',
      { fill: 'none', viewBox: '0 0 24 24', stroke: 'currentColor', 'stroke-width': '1.5' },
      [
        h('path', {
          'stroke-linecap': 'round',
          'stroke-linejoin': 'round',
          d: 'M15.75 6a3.75 3.75 0 11-7.5 0 3.75 3.75 0 017.5 0zM4.501 20.118a7.5 7.5 0 0114.998 0A17.933 17.933 0 0112 21.75c-2.676 0-5.216-.584-7.499-1.632z'
        })
      ]
    )
}

const UsersIcon = {
  render: () =>
    h(
      'svg',
      { fill: 'none', viewBox: '0 0 24 24', stroke: 'currentColor', 'stroke-width': '1.5' },
      [
        h('path', {
          'stroke-linecap': 'round',
          'stroke-linejoin': 'round',
          d: 'M15 19.128a9.38 9.38 0 002.625.372 9.337 9.337 0 004.121-.952 4.125 4.125 0 00-7.533-2.493M15 19.128v-.003c0-1.113-.285-2.16-.786-3.07M15 19.128v.106A12.318 12.318 0 018.624 21c-2.331 0-4.512-.645-6.374-1.766l-.001-.109a6.375 6.375 0 0111.964-3.07M12 6.375a3.375 3.375 0 11-6.75 0 3.375 3.375 0 016.75 0zm8.25 2.25a2.625 2.625 0 11-5.25 0 2.625 2.625 0 015.25 0z'
        })
      ]
    )
}

const FolderIcon = {
  render: () =>
    h(
      'svg',
      { fill: 'none', viewBox: '0 0 24 24', stroke: 'currentColor', 'stroke-width': '1.5' },
      [
        h('path', {
          'stroke-linecap': 'round',
          'stroke-linejoin': 'round',
          d: 'M2.25 12.75V12A2.25 2.25 0 014.5 9.75h15A2.25 2.25 0 0121.75 12v.75m-8.69-6.44l-2.12-2.12a1.5 1.5 0 00-1.061-.44H4.5A2.25 2.25 0 002.25 6v12a2.25 2.25 0 002.25 2.25h15A2.25 2.25 0 0021.75 18V9a2.25 2.25 0 00-2.25-2.25h-5.379a1.5 1.5 0 01-1.06-.44z'
        })
      ]
    )
}

const ChannelIcon = {
  render: () =>
    h(
      'svg',
      { fill: 'none', viewBox: '0 0 24 24', stroke: 'currentColor', 'stroke-width': '1.5' },
      [
        h('path', {
          'stroke-linecap': 'round',
          'stroke-linejoin': 'round',
          d: 'M6.429 9.75L2.25 12l4.179 2.25m0-4.5l5.571 3 5.571-3m-11.142 0L2.25 7.5 12 2.25l9.75 5.25-4.179 2.25m0 0l4.179 2.25L12 17.25 2.25 12m15.321-2.25l4.179 2.25L12 17.25l-9.75-5.25'
        })
      ]
    )
}

const CreditCardIcon = {
  render: () =>
    h(
      'svg',
      { fill: 'none', viewBox: '0 0 24 24', stroke: 'currentColor', 'stroke-width': '1.5' },
      [
        h('path', {
          'stroke-linecap': 'round',
          'stroke-linejoin': 'round',
          d: 'M2.25 8.25h19.5M2.25 9h19.5m-16.5 5.25h6m-6 2.25h3m-3.75 3h15a2.25 2.25 0 002.25-2.25V6.75A2.25 2.25 0 0019.5 4.5h-15a2.25 2.25 0 00-2.25 2.25v10.5A2.25 2.25 0 004.5 19.5z'
        })
      ]
    )
}

const RechargeSubscriptionIcon = {
  render: () =>
    h(
      'svg',
      { fill: 'currentColor', viewBox: '0 0 1024 1024' },
      [
        h('path', {
          d: 'M512 992C247.3 992 32 776.7 32 512S247.3 32 512 32s480 215.3 480 480c0 84.4-22.2 167.4-64.2 240-8.9 15.3-28.4 20.6-43.7 11.7-15.3-8.8-20.5-28.4-11.7-43.7 36.4-62.9 55.6-134.8 55.6-208 0-229.4-186.6-416-416-416S96 282.6 96 512s186.6 416 416 416c17.7 0 32 14.3 32 32s-14.3 32-32 32z'
        }),
        h('path', {
          d: 'M640 512H384c-17.7 0-32-14.3-32-32s14.3-32 32-32h256c17.7 0 32 14.3 32 32s-14.3 32-32 32zM640 640H384c-17.7 0-32-14.3-32-32s14.3-32 32-32h256c17.7 0 32 14.3 32 32s-14.3 32-32 32z'
        }),
        h('path', {
          d: 'M512 480c-8.2 0-16.4-3.1-22.6-9.4l-128-128c-12.5-12.5-12.5-32.8 0-45.3s32.8-12.5 45.3 0l128 128c12.5 12.5 12.5 32.8 0 45.3-6.3 6.3-14.5 9.4-22.7 9.4z'
        }),
        h('path', {
          d: 'M512 480c-8.2 0-16.4-3.1-22.6-9.4-12.5-12.5-12.5-32.8 0-45.3l128-128c12.5-12.5 32.8-12.5 45.3 0s12.5 32.8 0 45.3l-128 128c-6.3 6.3-14.5 9.4-22.7 9.4z'
        }),
        h('path', {
          d: 'M512 736c-17.7 0-32-14.3-32-32V448c0-17.7 14.3-32 32-32s32 14.3 32 32v256c0 17.7-14.3 32-32 32zM896 992H512c-17.7 0-32-14.3-32-32s14.3-32 32-32h306.8l-73.4-73.4c-12.5-12.5-12.5-32.8 0-45.3s32.8-12.5 45.3 0l128 128c9.2 9.2 11.9 22.9 6.9 34.9S908.9 992 896 992z'
        })
      ]
    )
}

const GlobeIcon = {
  render: () =>
    h(
      'svg',
      { fill: 'none', viewBox: '0 0 24 24', stroke: 'currentColor', 'stroke-width': '1.5' },
      [
        h('path', {
          'stroke-linecap': 'round',
          'stroke-linejoin': 'round',
          d: 'M12 21a9.004 9.004 0 008.716-6.747M12 21a9.004 9.004 0 01-8.716-6.747M12 21c2.485 0 4.5-4.03 4.5-9S14.485 3 12 3m0 18c-2.485 0-4.5-4.03-4.5-9S9.515 3 12 3m0 0a8.997 8.997 0 017.843 4.582M12 3a8.997 8.997 0 00-7.843 4.582m15.686 0A11.953 11.953 0 0112 10.5c-2.998 0-5.74-1.1-7.843-2.918m15.686 0A8.959 8.959 0 0121 12c0 .778-.099 1.533-.284 2.253m0 0A17.919 17.919 0 0112 16.5c-3.162 0-6.133-.815-8.716-2.247m0 0A9.015 9.015 0 013 12c0-1.605.42-3.113 1.157-4.418'
        })
      ]
    )
}

const ServerIcon = {
  render: () =>
    h(
      'svg',
      { fill: 'none', viewBox: '0 0 24 24', stroke: 'currentColor', 'stroke-width': '1.5' },
      [
        h('path', {
          'stroke-linecap': 'round',
          'stroke-linejoin': 'round',
          d: 'M5.25 14.25h13.5m-13.5 0a3 3 0 01-3-3m3 3a3 3 0 100 6h13.5a3 3 0 100-6m-16.5-3a3 3 0 013-3h13.5a3 3 0 013 3m-19.5 0a4.5 4.5 0 01.9-2.7L5.737 5.1a3.375 3.375 0 012.7-1.35h7.126c1.062 0 2.062.5 2.7 1.35l2.587 3.45a4.5 4.5 0 01.9 2.7m0 0a3 3 0 01-3 3m0 3h.008v.008h-.008v-.008zm0-6h.008v.008h-.008v-.008zm-3 6h.008v.008h-.008v-.008zm0-6h.008v.008h-.008v-.008z'
        })
      ]
    )
}

const PluginIcon = {
  render: () => h(Icon, { name: 'cube' })
}

const MCPIcon = {
  render: () => h(Icon, { name: 'mcp' })
}

const BellIcon = {
  render: () =>
    h(
      'svg',
      { fill: 'none', viewBox: '0 0 24 24', stroke: 'currentColor', 'stroke-width': '1.5' },
      [
        h('path', {
          'stroke-linecap': 'round',
          'stroke-linejoin': 'round',
          d: 'M14.857 17.082a23.848 23.848 0 005.454-1.31A8.967 8.967 0 0118 9.75V9a6 6 0 10-12 0v.75a8.967 8.967 0 01-2.312 6.022c1.733.64 3.56 1.085 5.455 1.31m5.714 0a24.255 24.255 0 01-5.714 0m5.714 0a3 3 0 11-5.714 0'
        })
      ]
    )
}

const TicketIcon = {
  render: () =>
    h(
      'svg',
      { fill: 'none', viewBox: '0 0 24 24', stroke: 'currentColor', 'stroke-width': '1.5' },
      [
        h('path', {
          'stroke-linecap': 'round',
          'stroke-linejoin': 'round',
          d: 'M16.5 6v.75m0 3v.75m0 3v.75m0 3V18m-9-5.25h5.25M7.5 15h3M3.375 5.25c-.621 0-1.125.504-1.125 1.125v3.026a2.999 2.999 0 010 5.198v3.026c0 .621.504 1.125 1.125 1.125h17.25c.621 0 1.125-.504 1.125-1.125v-3.026a2.999 2.999 0 010-5.198V6.375c0-.621-.504-1.125-1.125-1.125H3.375z'
        })
      ]
    )
}

const CogIcon = {
  render: () =>
    h(
      'svg',
      { fill: 'none', viewBox: '0 0 24 24', stroke: 'currentColor', 'stroke-width': '1.5' },
      [
        h('path', {
          'stroke-linecap': 'round',
          'stroke-linejoin': 'round',
          d: 'M9.594 3.94c.09-.542.56-.94 1.11-.94h2.593c.55 0 1.02.398 1.11.94l.213 1.281c.063.374.313.686.645.87.074.04.147.083.22.127.324.196.72.257 1.075.124l1.217-.456a1.125 1.125 0 011.37.49l1.296 2.247a1.125 1.125 0 01-.26 1.431l-1.003.827c-.293.24-.438.613-.431.992a6.759 6.759 0 010 .255c-.007.378.138.75.43.99l1.005.828c.424.35.534.954.26 1.43l-1.298 2.247a1.125 1.125 0 01-1.369.491l-1.217-.456c-.355-.133-.75-.072-1.076.124a6.57 6.57 0 01-.22.128c-.331.183-.581.495-.644.869l-.213 1.28c-.09.543-.56.941-1.11.941h-2.594c-.55 0-1.02-.398-1.11-.94l-.213-1.281c-.062-.374-.312-.686-.644-.87a6.52 6.52 0 01-.22-.127c-.325-.196-.72-.257-1.076-.124l-1.217.456a1.125 1.125 0 01-1.369-.49l-1.297-2.247a1.125 1.125 0 01.26-1.431l1.004-.827c.292-.24.437-.613.43-.992a6.932 6.932 0 010-.255c.007-.378-.138-.75-.43-.99l-1.004-.828a1.125 1.125 0 01-.26-1.43l1.297-2.247a1.125 1.125 0 011.37-.491l1.216.456c.356.133.751.072 1.076-.124.072-.044.146-.087.22-.128.332-.183.582-.495.644-.869l.214-1.281z'
        }),
        h('path', {
          'stroke-linecap': 'round',
          'stroke-linejoin': 'round',
          d: 'M15 12a3 3 0 11-6 0 3 3 0 016 0z'
        })
      ]
    )
}

const OrderIcon = {
  render: () =>
    h(
      'svg',
      { fill: 'none', viewBox: '0 0 24 24', stroke: 'currentColor', 'stroke-width': '1.5' },
      [
        h('path', {
          'stroke-linecap': 'round',
          'stroke-linejoin': 'round',
          d: 'M9 12h3.75M9 15h3.75M9 18h3.75m3 .75H18a2.25 2.25 0 002.25-2.25V6.108c0-1.135-.845-2.098-1.976-2.192a48.424 48.424 0 00-1.123-.08m-5.801 0c-.065.21-.1.433-.1.664 0 .414.336.75.75.75h4.5a.75.75 0 00.75-.75 2.25 2.25 0 00-.1-.664m-5.8 0A2.251 2.251 0 0113.5 2.25H15a2.25 2.25 0 012.15 1.586m-5.8 0c-.376.023-.75.05-1.124.08C9.095 4.01 8.25 4.973 8.25 6.108V8.25m0 0H4.875c-.621 0-1.125.504-1.125 1.125v11.25c0 .621.504 1.125 1.125 1.125h9.75c.621 0 1.125-.504 1.125-1.125V9.375c0-.621-.504-1.125-1.125-1.125H8.25zM6.75 12h.008v.008H6.75V12zm0 3h.008v.008H6.75V15zm0 3h.008v.008H6.75V18z'
        })
      ]
    )
}

const OrderListIcon = {
  render: () =>
    h(
      'svg',
      { fill: 'none', viewBox: '0 0 24 24', stroke: 'currentColor', 'stroke-width': '1.5' },
      [
        h('path', {
          'stroke-linecap': 'round',
          'stroke-linejoin': 'round',
          d: 'M19.5 14.25v-2.625a3.375 3.375 0 00-3.375-3.375h-1.5A1.125 1.125 0 0113.5 7.125v-1.5a3.375 3.375 0 00-3.375-3.375H8.25m0 12.75h7.5m-7.5 3H12M10.5 2.25H5.625c-.621 0-1.125.504-1.125 1.125v17.25c0 .621.504 1.125 1.125 1.125h12.75c.621 0 1.125-.504 1.125-1.125V11.25a9 9 0 00-9-9z'
        })
      ]
    )
}

const SignalIcon = {
  render: () =>
    h(
      'svg',
      { fill: 'none', viewBox: '0 0 24 24', stroke: 'currentColor', 'stroke-width': '1.5' },
      [
        h('path', {
          'stroke-linecap': 'round',
          'stroke-linejoin': 'round',
          d: 'M9.348 14.651a3.75 3.75 0 010-5.303m5.304 0a3.75 3.75 0 010 5.303m-7.425 2.122a6.75 6.75 0 010-9.546m9.546 0a6.75 6.75 0 010 9.546M5.106 18.894c-3.808-3.807-3.808-9.98 0-13.788m13.788 0c3.808 3.807 3.808 9.98 0 13.788M12 12h.008v.008H12V12zm.375 0a.375.375 0 11-.75 0 .375.375 0 01.75 0z'
        })
      ]
    )
}

const ShieldIcon = {
  render: () =>
    h(
      'svg',
      { fill: 'none', viewBox: '0 0 24 24', stroke: 'currentColor', 'stroke-width': '1.5' },
      [
        h('path', {
          'stroke-linecap': 'round',
          'stroke-linejoin': 'round',
          d: 'M9 12.75L11.25 15 15 9.75m-3-7.036A11.959 11.959 0 013.598 6 11.99 11.99 0 003 9.749c0 5.592 3.824 10.29 9 11.623 5.176-1.332 9-6.03 9-11.622 0-1.31-.21-2.571-.598-3.751h-.152c-3.196 0-6.1-1.248-8.25-3.285z'
        })
      ]
    )
}

const PriceTagIcon = {
  render: () =>
    h(
      'svg',
      { fill: 'none', viewBox: '0 0 24 24', stroke: 'currentColor', 'stroke-width': '1.5' },
      [
        h('path', {
          'stroke-linecap': 'round',
          'stroke-linejoin': 'round',
          d: 'M9.568 3H5.25A2.25 2.25 0 003 5.25v4.318c0 .597.237 1.17.659 1.591l9.581 9.581c.699.699 1.78.872 2.607.33a18.095 18.095 0 005.223-5.223c.542-.827.369-1.908-.33-2.607L11.16 3.66A2.25 2.25 0 009.568 3z'
        }),
        h('path', {
          'stroke-linecap': 'round',
          'stroke-linejoin': 'round',
          d: 'M6 6h.008v.008H6V6z'
        })
      ]
    )
}

// Public-settings flags go through the registry in utils/featureFlags.ts,
// which handles the opt-in vs opt-out fallback when settings haven't loaded
// yet. Admin-only flags (not in public settings) stay inline below.
const flagChannelMonitor = makeSidebarFlag(FeatureFlags.channelMonitor)
const flagPayment = () => appStore.publicSettingsLoaded && appStore.cachedPublicSettings?.payment_enabled === true
const flagTeams = () => appStore.cachedPublicSettings?.teams_enabled !== false
const flagModelPlaza = makeSidebarFlag(FeatureFlags.modelPlaza)
const flagAvailableChannels = makeSidebarFlag(FeatureFlags.availableChannels)
const flagSubscription = makeSidebarFlag(FeatureFlags.subscription)

const billingMode = computed(() => resolveSiteBillingMode(appStore.cachedPublicSettings))
const purchaseNavLabel = computed(() => {
  if (!isAdmin.value && billingMode.value !== 'subscription_only') return t('shell.onlineRecharge')
  switch (billingMode.value) {
    case 'recharge_only':
      return t('nav.recharge')
    case 'subscription_only':
      return t('nav.subscribe')
    default:
      return t('nav.buySubscription')
  }
})
const flagAffiliate = makeSidebarFlag(FeatureFlags.affiliate)
const flagRiskControl = makeSidebarFlag(FeatureFlags.riskControl)
const flagPluginManagement = makeSidebarFlag(FeatureFlags.pluginManagement)
const flagMCP = makeSidebarFlag(FeatureFlags.mcp)
const flagOpsMonitoring = () => adminSettingsStore.opsMonitoringEnabled
const flagAdminPayment = () => adminSettingsStore.paymentEnabled
const flagBatchImageAccess = () => canUseBatchImage.value

const showBilling = computed(() => authStore.isAuthenticated && !authStore.isSimpleMode && !sidebarCollapsed.value
  && !appStore.backendModeEnabled && route.path !== '/admin' && !route.path.startsWith('/admin/'))
const billingAction = computed(() => {
  if (!flagPayment()) return undefined
  return billingMode.value === 'subscription_only' ? t('nav.subscribe') : t('nav.recharge')
})

// 简易模式不显示管理员的个人区，两种布局仍使用相同的渠道入口和开关。
function channelNavItems(): NavItem[] {
  return [
    { path: '/available-channels', label: t('nav.availableChannels'), icon: ChannelIcon, featureFlag: flagAvailableChannels },
    { path: '/monitor', label: t('nav.channelStatus'), icon: SignalIcon, featureFlag: flagChannelMonitor },
  ]
}

interface Section {
  key: string
  label: string
  items: NavItem[]
  collapsible?: boolean
  defaultExpanded?: boolean
  railIcon?: Component
}

const personalSections = computed((): Section[] => {
  const [available, monitor] = channelNavItems()
  const work: NavItem[] = [
    { path: '/keys', label: t('nav.apiKeys'), icon: KeyIcon },
    monitor,
    { path: '/usage', label: t('nav.usage'), icon: ChartIcon, hideInSimpleMode: true },
    available,
  ]
  if (!isAdmin.value) work.unshift({ path: '/dashboard', label: t('nav.dashboard'), icon: DashboardIcon })
  const billing: NavItem[] = [
    { path: '/purchase', label: purchaseNavLabel.value, icon: RechargeSubscriptionIcon, hideInSimpleMode: true, featureFlag: flagPayment },
    { path: '/orders', label: t('nav.myOrders'), icon: OrderListIcon, hideInSimpleMode: true, featureFlag: flagPayment },
    { path: '/subscriptions', label: t('nav.mySubscriptions'), icon: CreditCardIcon, hideInSimpleMode: true, featureFlag: flagSubscription },
    { path: '/redeem', label: t('nav.redeem'), icon: GiftIcon, hideInSimpleMode: true },
  ]
  const tools: NavItem[] = [
    { path: '/canvas/', label: t('shell.canvas'), icon: CanvasIcon, native: true },
    { path: '/batch-image', label: t('nav.batchImage'), icon: BatchImageIcon, hideInSimpleMode: true, featureFlag: flagBatchImageAccess },
    { path: '/settings/mcp', label: t('mcp.title'), icon: MCPIcon, featureFlag: flagMCP },
    {
      path: 'guide', label: t('shell.guides'), icon: GuideIcon, expandOnly: true,
      children: [{ path: '/docs?page=agent-setup', label: t('shell.connection'), icon: ConnectionIcon, keywords: 'magpie agent setup' }]
    }
  ]
  const account: NavItem[] = [
    { path: '/teams', label: t('shell.teams'), icon: UsersIcon, hideInSimpleMode: true, featureFlag: flagTeams },
    { path: '/tickets', label: t('shell.tickets'), icon: SupportIcon },
    { path: '/affiliate', label: t('nav.affiliate'), icon: UsersIcon, hideInSimpleMode: true, featureFlag: flagAffiliate },
    { path: '/profile', label: t('nav.profile'), icon: UserIcon },
    { path: '/security', label: t('shell.security'), icon: ShieldIcon },
    ...customMenuItemsForUser.value.map(item => ({
      path: `/custom/${encodeURIComponent(item.id)}`, label: item.label, icon: GuideIcon, iconSvg: item.icon_svg
    }))
  ]
  return Object.entries({ work, billing, tools, account }).map(([key, items]) => ({
    key,
    label: t(key === 'work' ? 'shell.workspace' : `shell.${key}`),
    items: applyFeatureFlags(items).filter(item => !(authStore.isSimpleMode && item.hideInSimpleMode))
  })).filter(section => section.items.length)
})

function isCurrentCustomItem(id: string) {
  return id && !['cc-switch-guide', 'cc-switch-codex'].includes(id)
}

// Custom menu items filtered by visibility
const customMenuItemsForUser = computed(() => {
  const items = appStore.cachedPublicSettings?.custom_menu_items ?? []
  return items
    .filter((item) => isCurrentCustomItem(item.id) && (!item.visibility || item.visibility === 'user'))
    .sort((a, b) => (a.sort_order ?? 0) - (b.sort_order ?? 0))
})

const customMenuItemsForAdmin = computed(() => {
  return adminSettingsStore.customMenuItems
    .filter((item) => isCurrentCustomItem(item.id) && item.visibility === 'admin')
    .sort((a, b) => (a.sort_order ?? 0) - (b.sort_order ?? 0))
})

function adminSections(): Section[] {
  const dashboard = { path: '/admin/dashboard', label: t('nav.dashboard'), icon: DashboardIcon }
  const ops = { path: '/admin/ops', label: t('nav.ops'), icon: ChartIcon, featureFlag: flagOpsMonitoring }
  const usage = { path: '/admin/usage', label: t('nav.usage'), icon: ChartIcon }
  const accounts = { path: '/admin/accounts', label: t('nav.accounts'), icon: GlobeIcon }
  const groups = { path: '/admin/groups', label: t('nav.groups'), icon: FolderIcon }
  const monitor = { path: '/admin/channels/monitor', label: t('nav.channelMonitor'), icon: SignalIcon, featureFlag: flagChannelMonitor }
  const proxies = { path: '/admin/proxies', label: t('nav.proxies'), icon: ServerIcon }
  const plugins = { path: '/admin/plugins', label: t('nav.plugins'), icon: PluginIcon, featureFlag: flagPluginManagement }
  const announcements = { path: '/admin/announcements', label: t('nav.announcements'), icon: BellIcon }
  const settings = { path: '/admin/settings', label: t('nav.settings'), icon: CogIcon }
  const security = {
    path: '/admin/security-audit', label: t('nav.securityAudit'), icon: ShieldIcon, expandOnly: true,
    children: [
      { path: '/admin/risk-control', label: t('nav.contentModeration'), icon: ShieldIcon, featureFlag: flagRiskControl },
      { path: '/admin/prompt-audit', label: t('nav.promptAudit'), icon: ShieldIcon, featureFlag: flagRiskControl },
    ]
  }
  const custom = customMenuItemsForAdmin.value.map(item => ({
    path: `/custom/${encodeURIComponent(item.id)}`, label: item.label, icon: GuideIcon, iconSvg: item.icon_svg
  }))

  // 简易模式保留监控配置，不展开渠道定价、订阅等完整管理菜单。
  if (authStore.isSimpleMode) {
    const filtered = applyFeatureFlags([dashboard, ops, groups, accounts, plugins, announcements, proxies, security, usage])
    if (flagChannelMonitor()) filtered.push(monitor)
    filtered.push({ path: '/keys', label: t('nav.apiKeys'), icon: KeyIcon })
    filtered.push(...applyFeatureFlags(channelNavItems()))
    if (flagMCP()) filtered.push({ path: '/settings/mcp', label: t('mcp.title'), icon: MCPIcon })
    filtered.push(settings, ...custom)
    return [{ key: 'admin', label: t('shell.admin'), items: filtered }]
  }

  const configuration: NavItem[] = [
    { path: '/admin/settings/theme', label: t('adminConsole.theme'), icon: CanvasIcon },
    { path: '/admin/settings/gateway-ip-notice', label: t('adminConsole.gateway'), icon: GlobeIcon },
    { path: '/admin/settings/key-rotation-risk-ack', label: t('adminConsole.rotation'), icon: KeyIcon },
    { path: '/admin/settings/admin-auth-probe', label: t('adminConsole.probe'), icon: ShieldIcon },
  ]
  const result: Section[] = [
    {
      key: 'admin-overview', label: t('shell.adminOverview'), collapsible: true, defaultExpanded: true,
      items: [
        dashboard,
        { path: '/admin/ops-center', label: t('adminConsole.opsCenter'), icon: makeIcon('bolt') },
        ops,
        {
          path: 'admin-telemetry', label: t('shell.adminTelemetry'), icon: makeIcon('chartBar'), expandOnly: true,
          children: [
            usage,
            { path: '/admin/traffic', label: t('adminConsole.traffic'), icon: makeIcon('trendingUp') },
            { path: '/admin/connections', label: t('adminConsole.connections'), icon: makeIcon('link') },
            { path: '/admin/audit-logs', label: t('nav.auditLogs'), icon: makeIcon('document'), hideInSimpleMode: true },
          ]
        }
      ]
    },
    {
      key: 'admin-resources', label: t('shell.adminResources'), collapsible: true, defaultExpanded: true,
      items: [
        accounts,
        groups,
        {
          path: '/admin/channels', label: t('nav.channelManagement'), icon: ChannelIcon, expandOnly: true,
          children: [
            { path: '/admin/channels/pricing', label: t('nav.channelPricing'), icon: PriceTagIcon },
            monitor,
            { path: '/admin/channels/operations', label: t('adminConsole.channels'), icon: ChannelIcon },
            { path: '/admin/model-plaza', label: t('adminConsole.plaza'), icon: PlazaIcon },
            { path: '/admin/model-comparison', label: t('adminConsole.compare'), icon: makeIcon('calculator') },
            { path: '/admin/quality-check/groups', label: t('adminConsole.quality'), icon: makeIcon('beaker') },
          ]
        },
        proxies,
        {
          path: 'admin-account-ops', label: t('shell.adminAccountOps'), icon: makeIcon('cpu'), expandOnly: true,
          children: [
            { path: '/admin/account-ops', label: t('adminConsole.accounts'), icon: GlobeIcon },
            { path: '/admin/account-ops/channels', label: t('adminConsole.accountChannels'), icon: ChannelIcon },
            { path: '/admin/account-ops/records', label: t('adminConsole.accountRecords'), icon: makeIcon('document') },
            { path: '/admin/account-ops/rules', label: t('adminConsole.accountRules'), icon: makeIcon('filter') },
            { path: '/admin/ops-automation', label: t('adminConsole.automation'), icon: makeIcon('bolt') },
            { path: '/admin/excel-grants', label: t('adminConsole.grants'), icon: makeIcon('clipboard') },
            { path: '/admin/serverless', label: t('adminConsole.serverless'), icon: makeIcon('cloud') },
          ]
        },
        {
          path: 'admin-network-tools', label: t('shell.adminNetworkTools'), icon: ConnectionIcon, expandOnly: true,
          children: [
            { path: '/admin/upstream-monitor', label: t('adminConsole.upstream'), icon: SignalIcon },
            { path: '/admin/request-captures', label: t('adminConsole.captures'), icon: makeIcon('eye') },
            { path: '/admin/request-captures/settings', label: t('adminConsole.captureSettings'), icon: CogIcon },
            { path: '/admin/request-captures/small', label: t('adminConsole.smallCaptures'), icon: makeIcon('inbox') },
            { path: '/admin/mihomo', label: t('adminConsole.mihomo'), icon: ServerIcon },
            { path: '/admin/mihomo/dynamic', label: t('adminConsole.dynamic'), icon: makeIcon('sync') },
            { path: '/admin/mihomo/kernel', label: t('adminConsole.kernel'), icon: makeIcon('cpu') },
            { path: '/admin/mihomo/nodes', label: t('adminConsole.nodes'), icon: GlobeIcon },
          ]
        },
      ]
    },
    {
      key: 'admin-commerce', label: t('shell.adminCommerce'), collapsible: true, defaultExpanded: true,
      items: [
        { path: '/admin/users', label: t('nav.users'), icon: UsersIcon },
        { path: '/admin/teams', label: t('adminConsole.teams'), icon: UsersIcon, featureFlag: flagTeams },
        { path: '/admin/tickets', label: t('adminConsole.tickets'), icon: SupportIcon },
        // 「仅充值」站点连管理端的「订阅管理」入口也一并收起（路由本身不拦截）。
        { path: '/admin/subscriptions', label: t('nav.subscriptions'), icon: CreditCardIcon, featureFlag: flagSubscription },
        {
          path: '/admin/orders', label: t('nav.orderManagement'), icon: OrderIcon, expandOnly: true, featureFlag: flagAdminPayment,
          children: [
            { path: '/admin/orders/dashboard', label: t('nav.paymentDashboard'), icon: ChartIcon },
            { path: '/admin/orders', label: t('nav.orderManagement'), icon: OrderIcon },
            { path: '/admin/orders/plans', label: t('nav.paymentPlans'), icon: CreditCardIcon },
          ]
        },
        {
          path: 'admin-promotions', label: t('shell.adminPromotions'), icon: TicketIcon, expandOnly: true,
          children: [
            { path: '/admin/redeem', label: t('nav.redeemCodes'), icon: TicketIcon },
            { path: '/admin/promo-codes', label: t('nav.promoCodes'), icon: GiftIcon },
          ]
        },
        {
          path: '/admin/affiliates', label: t('nav.affiliateManagement'), icon: UsersIcon, expandOnly: true, featureFlag: flagAffiliate,
          children: [
            { path: '/admin/affiliates/invites', label: t('nav.affiliateInviteRecords'), icon: UsersIcon },
            { path: '/admin/affiliates/rebates', label: t('nav.affiliateRebateRecords'), icon: OrderIcon },
            { path: '/admin/affiliates/transfers', label: t('nav.affiliateTransferRecords'), icon: CreditCardIcon },
          ]
        },
      ]
    },
    {
      key: 'admin-system', label: t('shell.adminSystem'), collapsible: true, defaultExpanded: true,
      items: [
        {
          ...security, label: t('adminConsole.risk'),
          children: [
            ...security.children,
            { path: '/admin/risk-control/records', label: t('adminConsole.records'), icon: makeIcon('document'), featureFlag: flagRiskControl },
            { path: '/admin/risk-control/keys', label: t('adminConsole.riskKeys'), icon: KeyIcon, featureFlag: flagRiskControl },
            { path: '/admin/risk-control/settings', label: t('adminConsole.riskSettings'), icon: CogIcon, featureFlag: flagRiskControl },
            { path: '/admin/credential-guard', label: t('adminConsole.guard'), icon: makeIcon('lock') },
            { path: '/admin/ip-risk', label: t('adminConsole.ipRisk'), icon: makeIcon('exclamationTriangle') },
            { path: '/admin/ip-audit', label: t('adminConsole.audit'), icon: makeIcon('eye') },
            { path: '/admin/security-penalties', label: t('adminConsole.penalties'), icon: makeIcon('ban') },
          ]
        },
        announcements,
        plugins,
        settings,
        { path: 'admin-config', label: t('adminConsole.configuration'), icon: makeIcon('cog'), expandOnly: true, children: configuration },
        ...custom,
      ]
    },
  ]

  // Reserve even disabled items so the fallback cannot bypass their feature flags.
  const placed = new Set<string>()
  for (const section of result) {
    for (const item of section.items) {
      placed.add(item.path)
      item.children?.forEach(child => placed.add(child.path))
    }
  }
  // An optional numeric ID shares the list route. Required detail parameters are not menu links.
  for (const { path: routePath, redirect, meta } of adminRoutes) {
    const path = routePath.replace(/\/:id\(\\d\+\)\?$/, '')
    if (redirect || !path.startsWith('/admin/') || path.includes(':') || !meta?.requiresAdmin || meta.hideInMenu || placed.has(path)) continue
    if (meta.requiresRiskControl && !flagRiskControl()) continue
    if (meta.requiresSubscription && !flagSubscription()) continue
    if (meta.requiresPayment && !flagAdminPayment()) continue
    if (path === '/admin/teams' && !flagTeams()) continue
    const label = meta.titleKey ? t(meta.titleKey) : meta.title || path
    configuration.push({ path, label, icon: CogIcon })
    placed.add(path)
  }

  result.push({
    key: 'personal', label: t('nav.myAccount'), collapsible: true, defaultExpanded: false, railIcon: UserIcon,
    items: personalSections.value.flatMap(section => section.items)
  })
  return result.map(section => ({ ...section, items: applyFeatureFlags(section.items) }))
    .filter(section => section.items.length)
}

const canNavigate = computed(() => isAdmin.value || !appStore.backendModeEnabled)
const sections = computed((): Section[] => {
  if (!canNavigate.value) return []
  return isAdmin.value ? adminSections() : personalSections.value
})
const footerLinks = computed(() => canNavigate.value ? applyFeatureFlags([
  { path: '/model-plaza?embedded=1', label: t('nav.modelPlaza'), icon: PlazaIcon, featureFlag: flagModelPlaza },
  { path: '/docs', label: t('nav.docs'), icon: GuideIcon }
]) : [])

// Flatten only the already-filtered sections. The palette must never restore hidden children.
const permittedLinks = computed(() => [
  ...sections.value.flatMap(section => section.items.flatMap(item => item.children ?? [item])),
  ...footerLinks.value
])
const quickActions = computed((): ConsoleLink[] => {
  if (isAdmin.value || appStore.backendModeEnabled) return []
  const actions: ConsoleLink[] = []
  for (const item of permittedLinks.value) {
    if (item.path === '/keys') actions.push({ path: '/keys?create=1', label: t('dashboard.createApiKey'), icon: KeyIcon, keywords: 'api key' })
    if (item.path === '/docs?page=agent-setup') actions.push(item)
  }
  return actions
})
const searchLinks = computed(() => permittedLinks.value.filter(item => !quickActions.value.some(action => action.path === item.path)))

function closeMobile() {
  if (mobileOpen.value) appStore.setMobileOpen(false)
}
async function openSearch() {
  if (mobileOpen.value) {
    closeMobile()
    // Let the drawer restore its opener before BaseDialog records a return target.
    await nextTick()
  }
  searchOpen.value = true
}
defineExpose({ openSearch })

const keysTourSelector = '[data-tour="sidebar-my-keys"]'
const keysTourActive = ref(false)
// Driver.js highlights the mounted link outside Vue, even if the route is unchanged.
watchPostEffect(onCleanup => {
  if (!isAdmin.value || authStore.isSimpleMode || sidebarCollapsed.value) return
  const link = sidebarNavRef.value?.querySelector(keysTourSelector)
  if (!link) return
  const sync = () => { keysTourActive.value = onboardingStore.isCurrentStep?.(keysTourSelector) ?? false }
  sync()
  const observer = new MutationObserver(sync)
  observer.observe(link, { attributeFilter: ['class'] })
  onCleanup(() => observer.disconnect())
})

const tourIds: Record<string, string> = {
  '/admin/accounts': 'sidebar-channel-manage',
  '/admin/groups': 'sidebar-group-manage',
  '/admin/redeem': 'sidebar-wallet'
}
function handleMenuItemClick(itemPath: string) {
  closeMobile()
  // Map paths to tour selectors
  const pathToSelector: Record<string, string> = {
    '/admin/groups': '#sidebar-group-manage',
    '/admin/accounts': '#sidebar-channel-manage',
    '/keys': keysTourSelector
  }

  const selector = pathToSelector[itemPath]
  if (selector && onboardingStore.isCurrentStep(selector)) {
    onboardingStore.nextStep(500)
  }
}

function isActive(path: string): boolean {
  if (path.includes('?')) return route.fullPath === path
  if (route.path === path) return true
  return route.path.startsWith(`${path}/`) && !permittedLinks.value.some(item => item.path === route.path)
}
function isGroupActive(item: NavItem): boolean {
  return item.children?.some(child => isActive(child.path)) ?? false
}
function isGroupExpanded(item: NavItem) {
  return groupExpandOverrides.value.get(item.path) ?? isGroupActive(item)
}
function toggleGroup(item: NavItem, section: Section) {
  const collapsed = sidebarCollapsed.value
  if (collapsed) {
    if (section.collapsible && !isSectionExpanded(section)) toggleSection(section)
    else appStore.setSidebarCollapsed(false)
  }
  groupExpandOverrides.value.set(item.path, collapsed || !isGroupExpanded(item))
  saveExpandMap(groupStorageKey, groupExpandOverrides.value)
}
function isSectionActive(section: Section): boolean {
  return section.items.some(item => isActive(item.path) || isGroupActive(item))
}
function isSectionExpanded(section: Section): boolean {
  if (!section.collapsible) return true
  if (section.key === 'personal' && keysTourActive.value) return true
  return sectionExpandOverrides.value.get(section.key) ?? (isSectionActive(section) || (section.defaultExpanded ?? true))
}
function toggleSection(section: Section) {
  const collapsed = sidebarCollapsed.value
  if (collapsed) appStore.setSidebarCollapsed(false)
  sectionExpandOverrides.value.set(section.key, collapsed || !isSectionExpanded(section))
  saveExpandMap(sectionStorageKey, sectionExpandOverrides.value)
}

function trapFocus(event: KeyboardEvent) {
  if (!mobileOpen.value || !drawer.value) return
  const focusable = Array.from(drawer.value.querySelectorAll<HTMLElement>('a[href],button:not(:disabled)'))
    .filter(node => node.offsetWidth > 0 && !node.closest('[inert]'))
  const first = focusable[0]
  const last = focusable[focusable.length - 1]
  if (event.shiftKey && (document.activeElement === first || document.activeElement === drawer.value)) {
    event.preventDefault()
    last?.focus()
  } else if (!event.shiftKey && document.activeElement === last) {
    event.preventDefault()
    first?.focus()
  }
}
watch(mobileOpen, (open, _, cleanup) => {
  if (!open) return
  const previous = document.activeElement
  const overflow = document.body.style.overflow
  document.body.style.overflow = 'hidden'
  void nextTick(() => drawer.value?.focus())
  cleanup(() => {
    document.body.style.overflow = overflow
    if (previous instanceof HTMLElement) void nextTick(() => previous.focus())
  })
})
watch(() => route.path, closeMobile)
watch(isAdmin, (admin) => {
  if (admin) void adminSettingsStore.fetch()
}, { immediate: true })

onMounted(() => {
  if (!authStore.isSimpleMode && canNavigate.value) void refreshBatchImageAccess()
  // Restore sidebar scroll position after route change re-mounts the component
  if (appStore.sidebarScrollTop > 0 && sidebarNavRef.value) {
    void nextTick(() => {
      if (sidebarNavRef.value) {
        sidebarNavRef.value.scrollTop = appStore.sidebarScrollTop
      }
    })
  }
})

onBeforeUnmount(() => {
  if (sidebarNavRef.value) {
    appStore.sidebarScrollTop = sidebarNavRef.value.scrollTop
  }
})
</script>

<style scoped>
.signal-sidebar {
  width: min(256px, 100vw);
  background: var(--app-sidebar-bg);
  border-right: 1px solid var(--ui-border);
  color: var(--ui-text);
  transition: width var(--motion-dur-base) var(--motion-ease-out);
}
.signal-sidebar.rail { width: 64px; }
.brand-line, .current { color: var(--ui-text-highlighted); }
.sidebar-brand {
  display: flex;
  flex: 1;
  min-width: 0;
  align-items: center;
  gap: 8px;
}
.search-trigger {
  background: var(--ui-bg);
  border: 1px solid var(--ui-border);
}
.search-trigger, h2, footer { color: var(--ui-text-muted); }
kbd, footer { border-color: var(--ui-border); }
.nav-section + .nav-section { margin-top: 18px; }
.section-toggle {
  display: flex;
  align-items: center;
  width: 100%;
  min-height: 28px;
  padding: 4px 9px;
  margin-bottom: 4px;
  gap: 6px;
  border-radius: 6px;
  color: var(--ui-text-muted);
  font-size: 12px;
  font-weight: 600;
  transition: color var(--motion-dur-fast), background-color var(--motion-dur-fast);
}
.section-dot {
  flex: none;
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: var(--ui-text-highlighted);
}
.nav-chevron { flex-shrink: 0; transition: transform .2s var(--motion-ease-out); }
@media (hover: hover) {
  .section-toggle:hover { color: var(--ui-text-highlighted); background: var(--ui-bg-accented); }
}
.nav-link {
  display: flex;
  align-items: center;
  width: 100%;
  min-height: 36px;
  padding: 6px 9px;
  gap: 10px;
  border-radius: 6px;
  white-space: nowrap;
  font-size: 14px;
  transition: color var(--motion-dur-fast), background-color var(--motion-dur-fast);
}
.nav-icon { width: 18px; height: 18px; flex-shrink: 0; }
.nav-link:hover, .search-trigger:hover {
  background: var(--ui-bg-accented);
  color: var(--ui-text-highlighted);
}
.nav-link.current { background: var(--ui-bg); font-weight: 600; }
.nav-group-children {
  margin-left: 16px;
  padding-left: 10px;
  border-left: 1px solid var(--ui-border);
  margin-top: 2px;
  margin-bottom: 4px;
}
.nav-link.nested { padding: 5px 8px; min-height: 32px; font-size: 13px; }
.nav-link.footer-link { min-width: 0; gap: 6px; font-size: 13px; }
.rail .nav-link, .rail .search-trigger { justify-content: center; padding-inline: 0; }
.rail .nav-section + .nav-section { border-top: 1px solid var(--ui-border); margin-top: 6px; padding-top: 6px; }
.accordion { display: grid; grid-template-rows: 0fr; transition: grid-template-rows .2s var(--motion-ease-out); }
.accordion.expanded { grid-template-rows: 1fr; }
@media (max-width: 1023px) {
  .signal-sidebar {
    transform: translateX(-100%);
    visibility: hidden;
    transition: transform .3s var(--motion-ease-drawer), visibility 0s .3s;
  }
  .signal-sidebar.open {
    transform: translateX(0);
    visibility: visible;
    transition-delay: 0s;
    box-shadow: var(--app-shadow-dialog);
  }
}
.drawer-veil-enter-active, .drawer-veil-leave-active { transition: opacity .2s; }
.drawer-veil-enter-from, .drawer-veil-leave-to { opacity: 0; }
@media (pointer: coarse) {
  .nav-link, .nav-link.nested, .section-toggle { min-height: 44px; }
}
@media (prefers-reduced-motion: reduce) {
  .signal-sidebar, .nav-link, .nav-chevron, .section-toggle, .accordion,
  .drawer-veil-enter-active, .drawer-veil-leave-active { transition: none; }
}
/* Custom SVG icon in sidebar: constrain size without overriding uploaded SVG colors */
.sidebar-svg-icon {
  color: currentColor;
}

.sidebar-svg-icon :deep(svg) {
  display: block;
  width: 1.25rem;
  height: 1.25rem;
}
</style>
