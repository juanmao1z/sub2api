<template>
  <div class="auth-paper relative flex min-h-screen items-center justify-center overflow-hidden bg-[var(--app-page-bg)] p-4 text-[var(--ui-text)]">
    <div class="auth-grid pointer-events-none absolute inset-0" aria-hidden="true"></div>
    <div class="relative z-10 w-full max-w-md">
      <div class="mb-7 text-center">
        <template v-if="settingsLoaded">
          <div class="auth-brand-mark mx-auto mb-4 flex h-14 w-14 items-center justify-center overflow-hidden rounded-xl border border-[var(--ui-border)] bg-[var(--ui-bg)]">
            <img :src="siteLogo" alt="" class="h-full w-full object-contain" />
          </div>
          <h1 class="mb-1 text-2xl font-semibold tracking-tight text-[var(--ui-text-highlighted)]">{{ siteName }}</h1>
          <p class="text-sm text-[var(--ui-text-muted)]">{{ siteSubtitle }}</p>
        </template>
      </div>
      <div class="auth-card rounded-2xl border border-[var(--ui-border)] bg-[var(--ui-bg)] p-6 sm:p-8"><slot /></div>
      <div class="mt-6 text-center text-sm"><slot name="footer" /></div>
      <div class="mt-7 text-center text-xs text-[var(--ui-text-dimmed)]">&copy; {{ currentYear }} {{ siteName }}. All rights reserved.</div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { useAppStore } from '@/stores'
import { sanitizeUrl } from '@/utils/url'
import { resolveSiteLogo } from '@/utils/branding'

const appStore = useAppStore()

const siteName = computed(() => appStore.siteName || 'zhouz.online')
const siteLogo = computed(() => resolveSiteLogo(sanitizeUrl(appStore.siteLogo || '', { allowRelative: true, allowDataUrl: true })))
const siteSubtitle = computed(() => appStore.cachedPublicSettings?.site_subtitle || 'Subscription to API Conversion Platform')
const settingsLoaded = computed(() => appStore.publicSettingsLoaded)

const currentYear = computed(() => new Date().getFullYear())

onMounted(() => {
  appStore.fetchPublicSettings()
})
</script>

<style scoped>
.auth-paper { --auth-grid: color-mix(in srgb, var(--ui-border-accented) 58%, transparent); }
.auth-grid { opacity:.72; background-image:linear-gradient(to right,var(--auth-grid) 1px,transparent 1px),linear-gradient(to bottom,var(--auth-grid) 1px,transparent 1px); background-size:48px 48px; animation:auth-grid-drift 28s linear infinite; mask-image:radial-gradient(ellipse at center,#000 28%,transparent 78%); }
.auth-brand-mark { box-shadow:inset 0 1px 0 color-mix(in srgb,var(--ui-bg) 78%,white); }
.auth-card { box-shadow:var(--app-shadow-card); }
.auth-card :deep(button.btn-primary) { border-radius:9999px; background:var(--ui-primary); color:var(--ui-text-inverted); transition:background-color .14s,transform .14s; }
.auth-card :deep(button.btn-primary:hover:not(:disabled)) { background:var(--signal-command-hover,var(--ui-primary)); }
.auth-card :deep(button.btn-primary:active:not(:disabled)) { transform:scale(.97); }
.auth-card :deep(input.input) { min-height:40px; border-radius:12px; background:var(--ui-bg); color:var(--ui-text-highlighted); }
@media (max-width:639px),(pointer:coarse) { .auth-card :deep(input.input) { min-height:44px; font-size:16px; } }
@keyframes auth-grid-drift { to { background-position:48px 48px; } }
.text-gradient { color:var(--ui-text-highlighted); }
@media (pointer:coarse),(prefers-reduced-motion:reduce) { .auth-grid { animation:none; } }
@media (max-width:639px) { .auth-card { padding:24px 20px; } }
</style>
