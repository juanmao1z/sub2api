<script setup lang="ts">
import { useCollaboration } from './copy'

defineProps<{ page: number; size: number; total: number }>()
const emit = defineEmits<{ change: [page: number] }>()
const { labelFor } = useCollaboration()
</script>

<template>
  <div v-if="total > size || page > 1" class="toolbar justify-between p-3">
    <button class="btn" :disabled="page <= 1" @click="emit('change', page - 1)">{{ labelFor('previous') }}</button>
    <span class="muted">{{ page }} / {{ Math.ceil(total / size) }}</span>
    <button class="btn" :disabled="page * size >= total" @click="emit('change', page + 1)">{{ labelFor('next') }}</button>
  </div>
</template>
