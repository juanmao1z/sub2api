<script setup lang="ts">
import { computed } from 'vue'
import ModelIcon from './ModelIcon.vue'

const props = withDefaults(defineProps<{
  client: string
  size?: 'xs' | 'sm' | 'md' | 'lg'
}>(), { size: 'md' })

const sizes = { xs: 14, sm: 16, md: 20, lg: 24 }
const pixels = computed(() => sizes[props.size])
const key = computed(() => props.client.trim().toLowerCase())
const platforms = new Map([
  ['claude-code', 'anthropic'],
  ['claude-desktop', 'anthropic'],
  ['codex', 'openai'],
  ['gemini-cli', 'gemini'],
  ['grok-build', 'grok'],
  ['deepseek-harness', 'deepseek']
])
const platform = computed(() => platforms.get(key.value))
</script>

<template>
  <ModelIcon
    v-if="platform"
    model=""
    :platform="platform"
    :size="pixels + 'px'"
    class="shrink-0 text-[var(--ui-text-highlighted)]"
    aria-hidden="true"
  />
  <svg
    v-else
    :width="pixels + 'px'"
    :height="pixels + 'px'"
    viewBox="0 0 24 24"
    fill="currentColor"
    class="shrink-0 text-[var(--ui-text-highlighted)]"
    aria-hidden="true"
  >
    <g v-if="key === 'opencode'" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
      <rect x="2" y="3" width="20" height="18" rx="3" />
      <path d="m7 9 3 3-3 3m6 0h4" />
    </g>
    <g v-else-if="key === 'cursor'">
      <path d="M12 1 22 6.5 12 12 2 6.5Z" opacity=".55" />
      <path d="m2 6.5 10 5.5v11L2 17.5Z" opacity=".8" />
      <path d="M22 6.5v11L12 23V12L2 6.5Z" />
    </g>
    <path v-else-if="key === 'vscode'" class="text-sky-600 dark:text-sky-400" fill-rule="evenodd"
      d="m17 1 5 2q1 .4 1 1.5v15q0 1.1-1 1.5l-5 2q-1 .4-2-.6l-8-7.3-4 3-2-1V15l3.5-3L1 9V7l2-1 4 3 8-7.4q1-1 2-.6Zm-1 6-6 5 6 5Z" />
    <g v-else-if="key === 'openclaw'" class="text-rose-600 dark:text-rose-400">
      <path d="M5 3C0 3-1 12 5 12l2 3 1.5-2L6 10c2-2 2-4 1-5L5 8Zm14 0c5 0 6 9 0 9l-2 3-1.5-2L18 10c-2-2-2-4-1-5l2 3Z" />
      <path fill-rule="evenodd" d="M12 6c6 0 6 9 2 12l2 3-4-1-4 1 2-3C6 15 6 6 12 6Zm-2 3a1 1 0 1 0 0 2 1 1 0 0 0 0-2Zm4 0a1 1 0 1 0 0 2 1 1 0 0 0 0-2Z" />
      <path d="m11 7-2-4m4 4 2-4" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" />
    </g>
    <path v-else-if="key === 'chatbox'" class="text-blue-600 dark:text-blue-400" fill-rule="evenodd"
      d="M7 3h10a6 6 0 0 1 6 6v4a6 6 0 0 1-6 6h-7l-6 4v-4.8A6 6 0 0 1 1 13V9a6 6 0 0 1 6-6Zm0 6.5a1.5 1.5 0 1 0 0 3 1.5 1.5 0 0 0 0-3Zm5 0a1.5 1.5 0 1 0 0 3 1.5 1.5 0 0 0 0-3Zm5 0a1.5 1.5 0 1 0 0 3 1.5 1.5 0 0 0 0-3Z" />
    <path v-else-if="key === 'kelivo'" class="text-violet-600 dark:text-violet-400" fill-rule="evenodd"
      d="M7 1h10a6 6 0 0 1 6 6v10a6 6 0 0 1-6 6H7a6 6 0 0 1-6-6V7a6 6 0 0 1 6-6Zm0 5v12h3v-4l1-1 4 5h4l-6-7 5-5h-4l-4 4V6Z" />
    <g v-else-if="key === 'rikkahub'" class="text-emerald-600 dark:text-emerald-400">
      <path d="m12 1 5 5-5 5-5-5Zm0 12 5 5-5 5-5-5Z" />
      <path d="m6 7 5 5-5 5-5-5Zm12 0 5 5-5 5-5-5Z" opacity=".7" />
    </g>
    <g v-else-if="key === 'cherry-studio' || key === 'cherry-studio-mobile'" class="text-pink-600 dark:text-pink-400">
      <path d="M6 16Q12 10 13 3q1 7 5 12" fill="none" stroke="currentColor" stroke-width="2" />
      <path d="M13 3q6-3 9 3-6 2-9-3Z" />
      <circle cx="6" cy="17" r="5" /><circle cx="17.5" cy="16" r="5" />
    </g>
    <g v-else-if="key === 'pi'" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round">
      <rect x="2" y="2" width="20" height="20" rx="5" />
      <path d="M6 10q0-2 2-2h10m-8 0q0 7-2 9m7-9v7q0 2 2 2" />
    </g>
    <g v-else-if="key === 'cc-switch' || key === 'ccswitch'" class="text-indigo-600 dark:text-indigo-400">
      <path fill-rule="evenodd" d="M6 2h12a4.5 4.5 0 0 1 0 9H6a4.5 4.5 0 0 1 0-9Zm12 2a2.5 2.5 0 1 0 0 5 2.5 2.5 0 0 0 0-5Z" />
      <rect x="2.5" y="14" width="19" height="7" rx="3.5" fill="none" stroke="currentColor" stroke-width="2" />
      <circle cx="6.5" cy="17.5" r="2" />
    </g>
    <path v-else-if="key === 'magpie'" d="M1 4q8 1 13 6 3-7 8-3l2 2-3 1q-2 9-11 8l-9 5 5-7 8-3Q6 14 1 4Z" />
    <g v-else-if="key === 'ccswitch-ecosystem'" class="text-slate-700 dark:text-slate-200" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
      <path d="M6 16H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h12a2 2 0 0 1 2 2v2" />
      <rect x="6" y="7" width="16" height="14" rx="2" />
      <path d="m10 11 3 3-3 3m5 0h3" />
    </g>
    <g v-else fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
      <rect x="2" y="3" width="20" height="18" rx="3" />
      <path d="M2 8h20M7 12l2.5 2.5L7 17m6 0h4" />
    </g>
  </svg>
</template>
