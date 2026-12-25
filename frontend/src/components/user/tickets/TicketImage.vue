<script setup lang="ts">
import { onBeforeUnmount, ref } from 'vue'
import { ticketsAPI } from '@/api/tickets'
import type { TicketAttachment } from '@/types/tickets'
import { useTicketText } from '@/features/user/tickets/text'
import BaseDialog from '@/components/common/BaseDialog.vue'

const props = defineProps<{ ticketId: number; file: TicketAttachment }>()
const { text, errorText } = useTicketText()
const loading = ref(false)
const url = ref('')
const error = ref('')
let disposed = false
function close() {
  if (url.value) URL.revokeObjectURL(url.value)
  url.value = ''
}
onBeforeUnmount(() => { disposed = true; close() })
async function open() {
  if (loading.value) return
  loading.value = true
  error.value = ''
  try {
    const blob = await ticketsAPI.getAttachment(props.ticketId, props.file.id)
    if (!disposed) url.value = URL.createObjectURL(blob)
  } catch (e) { error.value = errorText(e) } finally { loading.value = false }
}
</script>

<template>
  <div class="mt-2 min-w-0">
    <button class="btn btn-secondary btn-sm max-w-full" :disabled="loading" @click="open">
      <span class="truncate">{{ loading ? text('加载中…', 'Loading…') : file.file_name }}</span>
      <span class="shrink-0 text-xs">{{ Math.ceil(file.size_bytes / 1024) }} KiB</span>
    </button>
    <p v-if="error" role="alert">{{ error }}</p>
    <BaseDialog :show="!!url" :title="file.file_name" width="wide" @close="close">
      <img v-if="url" :src="url" :alt="file.file_name" class="mx-auto max-h-[70dvh] max-w-full object-contain" />
    </BaseDialog>
  </div>
</template>
