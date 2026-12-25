<template>
  <section class="surface-card" :aria-busy="loading">
    <div v-if="$slots.tools" class="team-row justify-between p-4"><slot name="tools" /></div>
    <p v-if="error" class="team-state" role="alert">{{ error }} <button class="btn btn-secondary btn-sm ml-2" @click="emit('retry')">{{ text('refresh') }}</button></p>
    <p v-else-if="!count" class="team-state" role="status">{{ text(loading ? 'loading' : 'empty') }}</p>
    <div v-else class="team-scroll"><slot /></div>
    <Pagination v-if="result && result.total > result.page_size" :page="result.page" :page-size="result.page_size" :total="result.total" :show-page-size-selector="false" @update:page="emit('update:page', $event)" />
  </section>
</template>

<script setup lang="ts">
import Pagination from '@/components/common/Pagination.vue'
import { useTeamText } from '@/features/user/teams/text'
import type { PaginatedResponse } from '@/types'

defineProps<{ loading: boolean; error: string; count?: number; result?: PaginatedResponse<unknown> }>()
const emit = defineEmits<{ retry: []; 'update:page': [number] }>()
const text = useTeamText()
</script>
