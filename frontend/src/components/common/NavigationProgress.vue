<script setup lang="ts">
/**
 * 导航进度条组件
 * 在页面顶部显示加载进度，提供导航反馈
 */
import { useNavigationLoadingState } from '@/composables/useNavigationLoading'

const { isLoading } = useNavigationLoadingState()
</script>

<template>
  <Transition name="progress-fade">
    <div
      v-show="isLoading"
      class="navigation-progress"
      role="progressbar"
      aria-label="Loading"
      aria-valuemin="0"
      aria-valuemax="100"
    >
      <div class="navigation-progress-bar" />
    </div>
  </Transition>
</template>

<style scoped>
.navigation-progress {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  height: 2px;
  z-index: 9999;
  overflow: hidden;
  pointer-events: none;
}
.navigation-progress-bar {
  height: 100%;
  background: linear-gradient(90deg, transparent, var(--ui-primary) 35% 65%, transparent);
  animation: progress-slide 1.5s ease-in-out infinite;
}

/* 淡入淡出过渡 */
.progress-fade-enter-active, .progress-fade-leave-active {
  transition: opacity 140ms var(--motion-ease-out);
}
.progress-fade-enter-from, .progress-fade-leave-to { opacity: 0; }

/* 减少动画模式 */
@media (prefers-reduced-motion: reduce) {
  .navigation-progress { transition: none; }
  .navigation-progress-bar {
    background: var(--ui-primary);
    /* Override the global motion reset with an opacity-only indicator. */
    animation: progress-pulse 2s ease-in-out infinite !important;
  }
  @keyframes progress-pulse {
    0%, 100% { opacity: .4; }
    50% { opacity: 1; }
  }
}
</style>
