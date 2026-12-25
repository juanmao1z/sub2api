<template>
  <Teleport to="body">
    <div class="toast-stack pointer-events-none fixed right-4 top-4 z-[9999] space-y-2" aria-live="polite">
      <TransitionGroup name="toast">
        <div v-for="toast in appStore.toasts" :key="toast.id" class="toast pointer-events-auto overflow-hidden">
          <div class="flex items-start gap-3 p-4">
            <!-- Icon -->
            <Icon
              :name="icons[toast.type]"
              class="toast-icon mt-0.5 flex-shrink-0"
              :style="{ color: `var(--ui-${toast.type})` }"
              aria-hidden="true"
            />
            <!-- Content -->
            <div class="min-w-0 flex-1 break-words text-sm leading-relaxed">
              <p v-if="toast.title" class="toast-title mb-1 font-semibold">{{ toast.title }}</p>
              <p>{{ toast.message }}</p>
            </div>
            <!-- Close button -->
            <button
              type="button"
              class="toast-close -m-1 inline-flex flex-shrink-0 items-center justify-center p-1"
              :aria-label="t('common.close')"
              @click="appStore.hideToast(toast.id)"
            >
              <Icon name="x" size="sm" />
            </button>
          </div>
          <!-- Progress bar -->
          <div v-if="toast.duration" class="toast-progress" :style="{ animationDuration: `${toast.duration}ms` }" />
        </div>
      </TransitionGroup>
    </div>
  </Teleport>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import { useAppStore } from '@/stores/app'

const appStore = useAppStore()
const { t } = useI18n()
const icons = {
  success: 'checkCircle',
  error: 'xCircle',
  warning: 'exclamationTriangle',
  info: 'infoCircle'
} as const
</script>

<style scoped>
.toast-stack { width: min(24rem, 100vw - 2rem); }
.toast {
  background: var(--ui-bg);
  color: var(--ui-text);
  border: 1px solid var(--ui-border);
  border-radius: var(--radius-control);
}
.toast-title { color: var(--ui-text-highlighted); }
.toast-close { border-radius: var(--radius-chip); color: var(--ui-text-muted); }
.toast-close:hover { color: var(--ui-text-highlighted); background: var(--ui-bg-elevated); }
.toast-close:focus-visible { outline: 2px solid var(--ui-primary); }
.toast-progress {
  height: 2px;
  background: var(--ui-primary);
  transform-origin: left;
  animation: toast-progress-shrink linear forwards;
}
.toast-enter-active { animation: toast-slide-in 200ms var(--motion-ease-out); }
.toast-leave-active { transition: opacity 140ms var(--motion-ease-out); }
.toast-leave-to { opacity: 0; }
.toast-icon { animation: toast-pulse 420ms var(--motion-ease-out); }
@keyframes toast-pulse { 0% { transform: scale(.8); } 45% { transform: scale(1.15); } }
@keyframes toast-progress-shrink { to { transform: scaleX(0); } }
@media (pointer: coarse) {
  .toast-close { min-width: 44px; min-height: 44px; margin: -10px; }
}
@media (prefers-reduced-motion: reduce) {
  .toast, .toast-icon { animation: none; transition: none; }
  .toast-progress { display: none; animation: none; }
}
</style>
