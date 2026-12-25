<template>
  <button
    type="button"
    class="theme-toggle"
    :aria-label="label"
    :aria-pressed="isDark"
    :title="label"
    @click="toggle"
  >
    <Icon :name="isDark ? 'moon' : 'sun'" size="md" aria-hidden="true" />
  </button>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import Icon from '@/components/icons/Icon.vue'

const isDark = ref(false)
const label = computed(() => isDark.value ? 'Switch to light theme' : 'Switch to dark theme')

function applyTheme(dark: boolean): void {
  isDark.value = dark
  document.documentElement.classList.toggle('dark', dark)
  document.documentElement.dataset.theme = dark ? 'dark' : 'light'
  document.documentElement.style.colorScheme = dark ? 'dark' : 'light'
}

function toggle(): void {
  const next = !isDark.value
  applyTheme(next)
  try { localStorage.setItem('theme', next ? 'dark' : 'light') } catch { /* Keep the in-memory theme. */ }
}

onMounted(() => {
  let dark = document.documentElement.classList.contains('dark')
  try { dark = localStorage.getItem('theme') === 'dark' || dark } catch { /* Use the document theme. */ }
  applyTheme(dark)
})
</script>

<style scoped>
.theme-toggle {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
  width: 36px;
  height: 36px;
  background: transparent;
  border: 0;
  color: var(--ui-text);
  border-radius: var(--radius-chip);
  transition: background-color var(--motion-dur-fast), color var(--motion-dur-fast);
}
@media (hover: hover) {
  .theme-toggle:hover {
    background: var(--ui-bg-accented);
    color: var(--ui-text-highlighted);
  }
}
@media (pointer: coarse) {
  .theme-toggle { width: 44px; height: 44px; }
}
</style>
