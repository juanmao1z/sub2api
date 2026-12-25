<template>
  <header class="console-header sticky top-0 z-30 flex min-h-16 flex-wrap items-center gap-x-1 border-b px-2 sm:h-16 sm:flex-nowrap md:gap-2 md:px-6">
    <button
      type="button" class="header-button hidden lg:flex" aria-controls="console-sidebar"
      :aria-expanded="!appStore.sidebarCollapsed" :title="`${sidebarAction} (Ctrl+\\)`" :aria-label="sidebarAction"
      @click="appStore.toggleSidebar()"
    >
      <svg aria-hidden="true" width="19" height="19" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7">
        <rect x="3" y="4" width="18" height="16" rx="3" /><path d="M9 4v16" />
      </svg>
    </button>
    <button
      type="button" class="header-button flex lg:hidden" aria-controls="console-sidebar"
      :aria-expanded="appStore.mobileOpen" :aria-label="t('common.toggleMenu')" @click="appStore.toggleMobileSidebar()"
    >
      <Icon name="menu" />
    </button>
    <h1 class="flex-1 truncate text-base font-semibold leading-[4rem] sm:flex-initial sm:leading-7 md:text-lg" :title="pageTitle">{{ pageTitle }}</h1>
    <div class="header-context order-last flex w-full min-w-0 items-center gap-2 px-1 pb-3 sm:order-none sm:w-auto sm:flex-1 sm:p-0">
      <slot name="badges" />
      <span
        v-if="authStore.user && !authStore.isAdmin && !authStore.isSimpleMode"
        class="header-balance ml-auto inline-flex shrink-0 items-center gap-1.5 whitespace-nowrap rounded-lg px-2.5 py-1.5 text-xs ring-1 ring-inset ring-[var(--ui-border)]"
        :title="`${t('userConsole.currentBalance')}: ${balance}`"
      >
        <svg aria-hidden="true" class="h-3.5 w-3.5 shrink-0 text-[var(--ui-primary)]" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
          <path d="M20 8V6a2 2 0 0 0-2-2H5a2 2 0 0 0 0 4h14a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V6" />
          <path d="M21 12h-4a2 2 0 0 0 0 4h4" />
        </svg>
        <span class="balance-label text-[var(--ui-text-muted)]">{{ t('userConsole.currentBalance') }}</span>
        <span class="balance-short text-[var(--ui-text-muted)]">{{ t('common.balance') }}</span>
        <span class="shrink-0 font-semibold tabular-nums text-[var(--ui-text-highlighted)]">{{ balance }}</span>
      </span>
    </div>
    <slot name="actions" />
    <button type="button" class="header-button flex lg:hidden" :aria-label="t('common.search')" @click="emit('search')">
      <Icon name="search" />
    </button>
    <a
      v-if="docUrl" class="header-button hidden lg:flex" :href="docUrl" target="_blank" rel="noopener noreferrer"
      :title="t('shell.externalDocs')" :aria-label="t('shell.externalDocs')"
    >
      <Icon name="book" size="sm" />
    </a>
    <SubscriptionProgressMini v-if="subscriptionFeatureEnabled" class="hidden lg:block" />
    <slot name="group-watch" />
    <slot name="notifications"><AnnouncementBell v-if="authStore.user" /></slot>
    <ThemeToggle />
    <UserMenu v-if="authStore.user" mobile class="lg:hidden" />
  </header>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useAppStore, useAuthStore, useAdminSettingsStore } from '@/stores'
import SubscriptionProgressMini from '@/components/common/SubscriptionProgressMini.vue'
import AnnouncementBell from '@/components/common/AnnouncementBell.vue'
import ThemeToggle from '@/components/common/ThemeToggle.vue'
import Icon from '@/components/icons/Icon.vue'
import { sanitizeUrl } from '@/utils/url'
import { FeatureFlags, isFeatureFlagEnabled } from '@/utils/featureFlags'
import { resolveRouteMetaKeys } from '@/router/title'
import { resolveSiteBillingMode } from '@/utils/siteBillingMode'
import UserMenu from './UserMenu.vue'

const emit = defineEmits<{ search: [] }>()
const route = useRoute()
const { t } = useI18n()
const appStore = useAppStore()
const authStore = useAuthStore()
const adminSettingsStore = useAdminSettingsStore()
const balance = computed(() => {
  const amount = authStore.user?.balance
  return amount != null && Number.isFinite(amount) ? `$${amount.toFixed(4)}` : '—'
})
const docUrl = computed(() => sanitizeUrl(appStore.docUrl))
const sidebarAction = computed(() => t(appStore.sidebarCollapsed ? 'nav.expand' : 'nav.collapse'))
// Do not mount subscription progress (and trigger its data request) when disabled.
const subscriptionFeatureEnabled = computed(() => authStore.user && !authStore.isSimpleMode && isFeatureFlagEnabled(FeatureFlags.subscription))

const pageTitle = computed(() => {
  if (route.name === 'CustomPage') {
    const id = route.params.id
    const item = appStore.cachedPublicSettings?.custom_menu_items?.find(item => item.id === id)
      ?? (authStore.isAdmin ? adminSettingsStore.customMenuItems.find(item => item.id === id) : undefined)
    if (item?.label) return item.label
  }
  // Keep purchase titles consistent with the billing mode and document title.
  const { titleKey } = resolveRouteMetaKeys(route, { billingMode: resolveSiteBillingMode(appStore.cachedPublicSettings) })
  return titleKey ? t(titleKey) : route.meta.title || ''
})
</script>

<style scoped>
.console-header {
  color: var(--ui-text-highlighted);
  background: var(--app-page-bg);
  background: color-mix(in srgb, var(--app-page-bg) 98%, transparent);
  border-color: var(--ui-border);
}
.header-balance { background: color-mix(in srgb, var(--ui-bg-elevated) 80%, transparent); }
/* Let the title truncate before the date and wallet can overlap header actions. */
.balance-short { display: none; }
@media (min-width: 640px) {
  .header-context { min-width: min-content; }
}
@media (max-width: 639px) {
  .header-context:empty { display: none; }
}
@media (max-width: 900px) {
  .header-balance:lang(en) .balance-label { display: none; }
  .header-balance:lang(en) .balance-short { display: inline; }
}
@media (max-width: 374px), (min-width: 640px) and (max-width: 767px) {
  .header-context .header-balance .balance-label,
  .header-context .header-balance .balance-short { display: none; }
  .header-balance { padding-inline: .375rem; }
}
@media (min-width: 640px) and (max-width: 800px) {
  .console-header { gap: .25rem; padding-inline: .5rem; }
  .header-context { gap: .25rem; }
  .console-header h1 { font-size: 1rem; }
}
.header-button {
  flex-shrink: 0;
  width: 36px;
  height: 36px;
  justify-content: center;
  align-items: center;
  color: var(--ui-text);
  border-radius: var(--radius-chip);
  transition: background-color var(--motion-dur-fast);
}
.header-button:hover { background: var(--ui-bg-accented); }
@media (pointer: coarse) {
  .header-button { width: 44px; height: 44px; }
}
</style>
