<template>
  <BaseDialog :show="true" :title="title" @close="emit('close')">
    <div class="team-form space-y-4">
      <p class="team-muted">{{ text('keyWarning') }}</p>
      <input :aria-label="title" class="input font-mono" readonly :value="value" @focus="($event.target as HTMLInputElement).select()" />
      <div class="team-row justify-end">
        <button class="btn btn-secondary" @click="emit('close')">{{ text('close') }}</button>
        <button class="btn btn-primary" @click="copyToClipboard(value)">{{ text('copy') }}</button>
      </div>
    </div>
  </BaseDialog>
</template>

<script setup lang="ts">
import BaseDialog from '@/components/common/BaseDialog.vue'
import { useClipboard } from '@/composables/useClipboard'
import { useTeamText } from '@/features/user/teams/text'

defineProps<{ title: string; value: string }>()
const emit = defineEmits<{ close: [] }>()
const text = useTeamText()
const { copyToClipboard } = useClipboard()
</script>
