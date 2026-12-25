<template>
  <button
    type="button" class="group-watch-bell" :class="motion"
    :aria-label="label" :title="label" :aria-pressed="subscribed" :disabled="disabled"
    @click="emit('toggle')" @animationend.self="motion = ''"
  >
    <span class="ripple" aria-hidden="true" />
    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
      <path class="waves" d="M3 10a9 9 0 0 1 3-6m12 0a9 9 0 0 1 3 6" />
      <path class="body" d="M6 10a6 6 0 0 1 12 0c0 4 1 5 2 7H4c1-2 2-3 2-7Zm6-6V2" />
      <path class="clapper" d="M10 20q2 2 4 0" />
    </svg>
  </button>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'

const props = defineProps<{ subscribed: boolean; disabled: boolean; name: string }>()
const emit = defineEmits<{ toggle: [] }>()
const { locale } = useI18n()
const label = computed(() => {
  const action = locale.value.startsWith('zh')
    ? (props.subscribed ? '取消订阅' : '订阅分组')
    : (props.subscribed ? 'Unsubscribe from' : 'Subscribe to')
  return `${action} ${props.name}`
})
const motion = ref('')
watch(() => props.subscribed, value => { motion.value = value ? 'ringing' : 'muting' })
</script>

<style scoped>
.group-watch-bell { display: grid; place-items: center; position: relative; flex: none; width: 36px; height: 36px; border-radius: var(--radius-chip); color: var(--ui-text-muted); border: 1px solid var(--ui-border); }
.group-watch-bell:hover { background: var(--ui-bg-muted); color: var(--ui-primary); }
.group-watch-bell[aria-pressed=true] { color: var(--ui-warning); background: color-mix(in oklab, currentColor 9%, transparent); border-color: transparent; }
.group-watch-bell:disabled { opacity: .55; }
svg { width: 20px; height: 20px; }
.body, .clapper { transform-origin: 50% 20%; }
.ripple { position: absolute; inset: 2px; border-radius: 50%; border: 1px solid currentColor; opacity: 0; }
.waves { opacity: 0; }
[aria-pressed=true] .waves { opacity: 1; }
@media (prefers-reduced-motion: no-preference) {
  .ringing { animation: watch-bell-pop 560ms var(--motion-ease-out); }
  .ringing .body { animation: watch-bell-swing 500ms ease-in-out; }
  .ringing .clapper { animation: watch-bell-clapper 500ms ease-in-out; }
  .ringing .waves { animation: watch-bell-waves 500ms ease-out; }
  .ringing .ripple { animation: watch-bell-ripple 540ms ease-out; }
  .muting { animation: watch-bell-mute 200ms var(--motion-ease-out); }
}
@keyframes watch-bell-pop { 0% { transform: scale(.84); } 35% { transform: scale(1.1); } 100% { transform: scale(1); } }
@keyframes watch-bell-swing { 20% { transform: rotate(-21deg); } 45% { transform: rotate(18deg); } 75% { transform: rotate(-9deg); } }
@keyframes watch-bell-clapper { 25% { transform: rotate(15deg); } 50% { transform: rotate(-12deg); } 80% { transform: rotate(7deg); } }
@keyframes watch-bell-waves { 0%, 60% { opacity: 0; } 30%, 100% { opacity: 1; } }
@keyframes watch-bell-ripple { from { transform: scale(.75); opacity: .55; } to { transform: scale(1.48); opacity: 0; } }
@keyframes watch-bell-mute { 50% { transform: scale(.84); opacity: .6; } }
</style>
