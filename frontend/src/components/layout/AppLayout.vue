<template>
  <div
    class="console-signal console-frame min-h-screen"
    :class="{ 'signal-admin': authStore.isAdmin, 'center-user': !authStore.isAdmin, 'signal-nav-collapsed': appStore.sidebarCollapsed }"
    :data-center-page="authStore.isAdmin ? undefined : route.path.split('/')[1]"
  >
    <AppSidebar ref="sidebar" />
    <div class="console-body min-h-screen" :inert="appStore.mobileOpen">
      <AppHeader @search="sidebar?.openSearch()">
        <template #badges><slot name="badges" /></template>
        <template #actions><slot name="actions" /></template>
        <template #group-watch><slot name="group-watch" /></template>
        <template v-if="$slots.notifications" #notifications><slot name="notifications" /></template>
      </AppHeader>
      <Transition name="console-content" appear>
        <main :key="route.path" class="min-w-0 p-4 md:p-6 lg:p-8">
          <slot />
        </main>
      </Transition>
    </div>
  </div>
</template>

<script setup lang="ts">
import '@/styles/onboarding.css'
import { onBeforeUnmount, onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { useAppStore } from '@/stores'
import { useAuthStore } from '@/stores/auth'
import { useOnboardingTour } from '@/composables/useOnboardingTour'
import { useOnboardingStore } from '@/stores/onboarding'
import AppSidebar from './AppSidebar.vue'
import AppHeader from './AppHeader.vue'

const appStore = useAppStore()
const authStore = useAuthStore()
const route = useRoute()
const sidebar = ref<InstanceType<typeof AppSidebar> | null>(null)
const desktop = window.matchMedia('(min-width: 1024px)')
const { replayTour } = useOnboardingTour({
  storageKey: authStore.isAdmin ? 'admin_guide' : 'user_guide',
  autoStart: true
})
const onboardingStore = useOnboardingStore()

function closeDrawer() {
  appStore.setMobileOpen(false)
}

function shortcut(event: KeyboardEvent) {
  if (event.defaultPrevented || event.isComposing || event.repeat || event.altKey || event.shiftKey) return
  if (!event.ctrlKey && !event.metaKey) return
  if (document.querySelector('[aria-modal="true"]:not(#console-sidebar)')) return
  if (event.key.toLowerCase() === 'k') {
    event.preventDefault()
    sidebar.value?.openSearch()
  } else if (event.key === '\\') {
    event.preventDefault()
    if (desktop.matches) appStore.toggleSidebar()
    else appStore.toggleMobileSidebar()
  }
}

onMounted(() => {
  onboardingStore.setReplayCallback(replayTour)
  window.addEventListener('keydown', shortcut)
  desktop.addEventListener('change', closeDrawer)
})

onBeforeUnmount(() => {
  window.removeEventListener('keydown', shortcut)
  desktop.removeEventListener('change', closeDrawer)
  closeDrawer()
})

defineExpose({ replayTour })
</script>

<style scoped>
.console-frame {
  background: var(--app-page-bg);
  color: var(--ui-text);
}
@media (min-width: 1024px) {
  .console-body {
    margin-left: 256px;
    transition: margin-left var(--motion-dur-base) var(--motion-ease-out);
  }
  .signal-nav-collapsed .console-body { margin-left: 64px; }
}
.console-content-enter-active { transition: opacity 95ms var(--motion-ease-out); }
.console-content-leave-active { position: absolute; pointer-events: none; transition: opacity 60ms; }
.console-content-enter-from, .console-content-leave-to { opacity: 0; }
</style>
