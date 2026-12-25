<template>
  <strong :title="formatted" :class="{ 'long-value': formatted.length > 11 }">{{ formatted }}</strong>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'

const props = defineProps<{ value?: number; format: (value: number) => string }>()
const shown = ref(props.value)
const formatted = computed(() => shown.value == null ? '—' : props.format(shown.value))

watch(() => props.value, (next, _, onCleanup) => {
  // Interrupt at the visible number rather than jumping to the previous target.
  const from = shown.value
  if (from == null || next == null || from === next || window.matchMedia('(prefers-reduced-motion: reduce)').matches) {
    shown.value = next
    return
  }
  const start = performance.now()
  let frame: number
  const tick = (now: number) => {
    const elapsed = Math.max(0, now - start)
    if (elapsed >= 360) {
      shown.value = next
      return
    }
    shown.value = from + (next - from) * (1 - (1 - elapsed / 360) ** 3)
    frame = requestAnimationFrame(tick)
  }
  frame = requestAnimationFrame(tick)
  onCleanup(() => cancelAnimationFrame(frame))
})
</script>
