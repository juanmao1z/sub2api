<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { adminTicketsAPI, MAX_TICKET_ATTACHMENTS, MAX_TICKET_ATTACHMENT_BYTES } from '@/api/tickets'
import type { TicketAttachment, TicketDetail } from '@/types/tickets'
import { requestID, useCollaboration } from './copy'

const props = defineProps<{ ticketId?: number; disabled?: boolean }>()
const emit = defineEmits<{ sent: [detail: TicketDetail]; busy: [value: boolean] }>()
const { labelFor, report, app } = useCollaboration()
const user = ref<number | ''>('')
const subject = ref('')
const content = ref('')
const images = ref<TicketAttachment[]>([])
const allowed = ['image/png', 'image/jpeg', 'image/gif', 'image/webp']
const picker = ref<HTMLInputElement>()
const busy = ref(false)
const valid = computed(() => (props.ticketId || Number.isSafeInteger(user.value) && Number(user.value) > 0) && (content.value.trim() || images.value.length))
let disposed = false
let submitting = false
let clientID = ''
watch([content, images], () => { clientID = '' }, { deep: true })
watch(busy, value => emit('busy', value), { flush: 'sync' })

function discardPending() {
  for (const image of images.value.splice(0)) {
    void adminTicketsAPI.deletePendingAttachment(image.id).catch(report)
  }
}
onBeforeUnmount(() => {
  disposed = true
  if (!submitting) discardPending()
})

async function attach(event: Event) {
  const input = event.target as HTMLInputElement
  const files = Array.from(input.files ?? [])
  input.value = ''
  if (busy.value || !files.length) return
  if (images.value.length + files.length > MAX_TICKET_ATTACHMENTS ||
      files.some(file => file.size > MAX_TICKET_ATTACHMENT_BYTES || !allowed.includes(file.type))) {
    app.showError(labelFor('imageHint'))
    return
  }
  busy.value = true
  try {
    for (const file of files) {
      const image = await adminTicketsAPI.uploadAttachment(file)
      if (disposed) {
        await adminTicketsAPI.deletePendingAttachment(image.id)
        break
      }
      images.value.push(image)
    }
  } catch (cause) { report(cause) } finally { busy.value = false }
}
async function remove(id: number) {
  busy.value = true
  try {
    await adminTicketsAPI.deletePendingAttachment(id)
    images.value = images.value.filter(image => image.id !== id)
  } catch (cause) { report(cause) } finally { busy.value = false }
}
async function submit() {
  if (busy.value || props.disabled || !valid.value) return
  busy.value = submitting = true
  const body = { content: content.value.trim(), attachment_ids: images.value.map(image => image.id) }
  try {
    const detail = props.ticketId
      ? await adminTicketsAPI.reply(props.ticketId, { ...body, client_id: clientID ||= requestID() })
      : await adminTicketsAPI.create({ ...body, user_id: Number(user.value), subject: subject.value.trim() || undefined })
    images.value = []
    content.value = ''
    app.showSuccess(labelFor('sent'))
    if (!disposed) emit('sent', detail)
  } catch (cause) {
    report(cause)
    if (disposed) discardPending()
  } finally { busy.value = submitting = false }
}
</script>

<template>
  <form class="collab" @submit.prevent="submit">
    <fieldset :disabled="busy || disabled" class="min-w-0 space-y-3">
      <template v-if="!ticketId">
        <label class="field">{{ labelFor('userID') }}<input v-model.number="user" type="number" min="1" max="9007199254740991" required class="input" /></label>
        <label class="field">{{ labelFor('subject') }}<input v-model="subject" maxlength="160" class="input" /></label>
      </template>
      <textarea v-model="content" class="input" :aria-label="labelFor('message')" :placeholder="labelFor(ticketId ? 'reply' : 'message')" maxlength="10000" :rows="ticketId ? 2 : 5" />
      <div v-if="images.length" class="toolbar">
        <button v-for="image in images" :key="image.id" type="button" class="btn max-w-full" :aria-label="`${labelFor('remove')} ${image.file_name}`" @click="remove(image.id)">
          <span class="truncate">{{ image.file_name }}</span> ×
        </button>
      </div>
      <div class="toolbar">
        <input ref="picker" class="hidden" type="file" multiple :accept="allowed.join(',')" @change="attach" />
        <button type="button" class="btn" :disabled="images.length >= MAX_TICKET_ATTACHMENTS" @click="picker?.click()">{{ labelFor('addImage') }}</button>
        <span class="muted flex-1 basis-32">{{ labelFor('imageHint') }}</span>
        <button class="btn btn-primary" :disabled="!valid || busy">{{ labelFor(busy ? 'loading' : 'send') }}</button>
      </div>
    </fieldset>
  </form>
</template>
