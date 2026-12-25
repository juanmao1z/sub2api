<template>
  <div ref="container" class="relative" @keydown.esc.stop="dismiss" @focusout="leave">
    <button
      ref="trigger" type="button" class="user-trigger flex items-center gap-2.5 text-left"
      :class="mobile ? 'avatar-pill rounded-full' : 'w-full rounded-lg px-1.5 py-2'"
      :aria-expanded="open" :aria-label="t('nav.myAccount')" :title="compact ? displayName : undefined"
      @click="open = !open"
    >
      <img v-if="avatar && !failed" :src="avatar" class="avatar object-cover" alt="" referrerpolicy="no-referrer" @error="failed = true" />
      <span v-else class="avatar grid place-items-center text-xs font-semibold">{{ displayName.slice(0, 2).toUpperCase() }}</span>
      <template v-if="!compact">
        <span class="min-w-0 flex-1">
          <span class="block truncate text-sm font-medium">{{ displayName }}</span>
          <span class="muted block truncate text-xs">{{ auth.user?.email }}</span>
        </span>
        <Icon name="arrowsUpDown" size="sm" />
      </template>
    </button>
    <Transition name="user-popover">
      <div v-if="open" class="user-panel absolute z-50 p-1.5 text-sm" :class="mobile ? 'right-0 top-full mt-2' : 'bottom-full left-0 mb-2'">
        <div class="section mb-1 space-y-1 border-b px-2.5 py-2">
          <div class="flex items-center justify-between gap-2">
            <span class="truncate font-medium">{{ displayName }}</span>
            <LocaleSwitcher />
          </div>
          <p class="muted truncate text-xs" :title="auth.user?.email">{{ auth.user?.email }}</p>
          <dl v-if="!auth.isSimpleMode" class="muted space-y-1 pt-1 text-xs tabular-nums">
            <div class="flex justify-between"><dt>{{ t('common.availableBalance') }}</dt><dd>{{ money(balance) }}</dd></div>
            <template v-if="frozen > 0">
              <div class="flex justify-between"><dt>{{ t('common.frozenBalance') }}</dt><dd>{{ money(frozen) }}</dd></div>
              <div class="flex justify-between"><dt>{{ t('common.totalBalance') }}</dt><dd>{{ money(balance + frozen) }}</dd></div>
            </template>
          </dl>
        </div>
        <router-link to="/profile" class="entry" @click="navigate"><Icon name="user" size="sm" />{{ t('nav.profile') }}</router-link>
        <router-link to="/security" class="entry" @click="navigate"><Icon name="shield" size="sm" />{{ t('shell.security') }}</router-link>
        <router-link to="/keys" class="entry" @click="navigate"><Icon name="key" size="sm" />{{ t('nav.apiKeys') }}</router-link>
        <button v-if="auth.isAdmin && !auth.isSimpleMode" type="button" class="entry" @click="navigate(); onboarding.replay()">
          <Icon name="lightbulb" size="sm" />{{ t('onboarding.restartTour') }}
        </button>
        <p v-if="app.contactInfo" class="muted break-words p-2.5 text-xs">{{ t('common.contactSupport') }}: {{ app.contactInfo }}</p>
        <div class="section mt-1 border-t pt-1">
          <button type="button" class="entry" @click="logout"><Icon name="login" size="sm" class="rotate-180" />{{ t('nav.logout') }}</button>
        </div>
      </div>
    </Transition>
  </div>
</template>

<script setup lang="ts">
import { computed, defineAsyncComponent, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useAppStore, useAuthStore, useOnboardingStore } from '@/stores'
import Icon from '@/components/icons/Icon.vue'
import { sanitizeUrl } from '@/utils/url'

const LocaleSwitcher = defineAsyncComponent(() => import('@/components/common/LocaleSwitcher.vue'))
const props = defineProps<{ collapsed?: boolean; mobile?: boolean }>()
const app = useAppStore()
const auth = useAuthStore()
const onboarding = useOnboardingStore()
const router = useRouter()
const { t } = useI18n()
const trigger = ref<HTMLButtonElement | null>(null)
const container = ref<HTMLElement | null>(null)
const open = ref(false)
const failed = ref(false)
const compact = computed(() => props.collapsed || props.mobile)
const displayName = computed(() => auth.user?.username || auth.user?.email?.split('@')[0] || t('nav.myAccount'))
const avatar = computed(() => sanitizeUrl(auth.user?.avatar_url || '', { allowRelative: true, allowDataUrl: true }))
const balance = computed(() => Number(auth.user?.balance || 0))
const frozen = computed(() => Number(auth.user?.frozen_balance || 0))
const money = (amount: number) => `$${amount.toFixed(4)}`
watch(avatar, () => { failed.value = false })
watch(() => app.mobileOpen, () => { open.value = false })

function navigate() {
  open.value = false
  if (app.mobileOpen) app.setMobileOpen(false)
}
function dismiss(event: KeyboardEvent) {
  if (!open.value) {
    if (app.mobileOpen) app.setMobileOpen(false)
    return
  }
  event.preventDefault()
  open.value = false
  trigger.value?.focus()
}
function leave(event: FocusEvent) {
  if (event.relatedTarget && !container.value?.contains(event.relatedTarget as Node)) open.value = false
}
function outside(event: Event) {
  if (!container.value?.contains(event.target as Node)) open.value = false
}
async function logout() {
  navigate()
  try {
    await auth.logout()
  } finally {
    await router.push('/login')
  }
}
onMounted(() => document.addEventListener('pointerdown', outside))
onBeforeUnmount(() => document.removeEventListener('pointerdown', outside))
</script>

<style scoped>
.user-trigger, .user-panel { color: var(--ui-text-highlighted); }
.avatar-pill { padding: 4px; border: 1px solid var(--ui-border); }
.avatar {
  width: 32px;
  height: 32px;
  flex-shrink: 0;
  border-radius: 50%;
  background: var(--ui-bg-accented);
}
.user-panel {
  width: min(240px, calc(100vw - 24px));
  max-height: calc(100dvh - 88px);
  overflow-y: auto;
  background: var(--ui-bg);
  border: 1px solid var(--ui-border);
  box-shadow: var(--app-shadow-popover);
  border-radius: var(--radius-card);
}
.section { border-color: var(--ui-border); }
.muted { color: var(--ui-text-muted); }
.entry {
  display: flex;
  align-items: center;
  width: 100%;
  min-height: 36px;
  gap: 10px;
  padding: 6px 10px;
  border-radius: 6px;
}
.entry:hover, .user-trigger:hover { background: var(--ui-bg-accented); }
.user-popover-enter-active, .user-popover-leave-active {
  transition: opacity var(--motion-dur-fast), transform var(--motion-dur-fast) var(--motion-ease-out);
}
.user-popover-enter-from, .user-popover-leave-to { opacity: 0; transform: translateY(4px); }
@media (pointer: coarse) {
  .entry, .user-trigger { min-height: 44px; }
}
</style>
