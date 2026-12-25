<script setup lang="ts">
import { computed, onBeforeUnmount, ref } from 'vue'
import { ticketsAPI, MAX_TICKET_ATTACHMENT_BYTES, MAX_TICKET_ATTACHMENTS } from '@/api/tickets'
import type { TicketAttachment, TicketCategory, TicketDetail, TicketPriority } from '@/types/tickets'
import { categories, priorities, useTicketText } from '@/features/user/tickets/text'
import Icon from '@/components/icons/Icon.vue'

const props = defineProps<{ ticketId?: number }>()
const emit = defineEmits<{ sent: [detail: TicketDetail]; busy: [value: boolean] }>()
const { text, label, errorText } = useTicketText()
const subject = ref('')
const content = ref('')
const category = ref<TicketCategory>('other')
const priority = ref<TicketPriority>('normal')
const contact = ref('')
const order = ref('')
const files = ref<TicketAttachment[]>([])
const fileInput = ref<HTMLInputElement>()
const busy = ref(false)
const error = ref('')
const canSend = computed(() => !busy.value && (props.ticketId || subject.value.trim()) && (content.value.trim() || files.value.length))
const formats = ['image/png', 'image/jpeg', 'image/gif', 'image/webp']
let disposed = false
let previousBody = ''
let clientId = ''

// Cleanup is deferred while a message is being committed. Never delete a submitted attachment.
function disposePending() {
  for (const file of files.value.splice(0)) void ticketsAPI.deletePendingAttachment(file.id).catch(() => undefined)
}
onBeforeUnmount(() => {
  disposed = true
  if (!busy.value) disposePending()
})

async function run(action: () => Promise<void>) {
  if (busy.value) return
  busy.value = true
  emit('busy', true)
  error.value = ''
  try { await action() } catch (e) { error.value = errorText(e) } finally {
    busy.value = false
    if (disposed) disposePending()
    else emit('busy', false)
  }
}

function upload(event: Event) {
  const input = event.target as HTMLInputElement
  const selected = Array.from(input.files ?? [])
  input.value = ''
  if (files.value.length + selected.length > MAX_TICKET_ATTACHMENTS || selected.some(file =>
    !formats.includes(file.type) || !file.size || file.size > MAX_TICKET_ATTACHMENT_BYTES
  )) {
    error.value = text('最多 4 张 PNG、JPEG、GIF 或 WebP 图片，每张不超过 5 MiB。', 'Up to 4 PNG, JPEG, GIF or WebP images, 5 MiB each.')
    return
  }
  void run(async () => {
    for (const file of selected) {
      if (disposed) break
      files.value.push(await ticketsAPI.uploadAttachment(file))
    }
  })
}

function remove(file: TicketAttachment) {
  void run(async () => {
    await ticketsAPI.deletePendingAttachment(file.id)
    files.value = files.value.filter(item => item.id !== file.id)
  })
}

function send() {
  if (!canSend.value) return
  void run(async () => {
    const body = {
      content: content.value.trim(), attachment_ids: files.value.map(file => file.id),
      ...(!props.ticketId && {
        subject: subject.value.trim(), category: category.value, priority: priority.value,
        contact: contact.value.trim() || undefined, order_id: order.value ? Number(order.value) : undefined
      })
    }
    // An unchanged retry after a lost response must use the same client id.
    const fingerprint = JSON.stringify(body)
    if (fingerprint !== previousBody) {
      clientId = crypto.randomUUID?.() ?? Array.from(crypto.getRandomValues(new Uint32Array(4))).join('-')
      previousBody = fingerprint
    }
    const message = { ...body, client_id: clientId }
    const detail = props.ticketId
      ? await ticketsAPI.reply(props.ticketId, message)
      : await ticketsAPI.create({ ...message, subject: subject.value.trim() })
    files.value = []
    content.value = ''
    previousBody = ''
    if (!disposed) emit('sent', detail)
  })
}
</script>

<template>
  <form class="ticket-composer space-y-3 text-sm" :aria-busy="busy" @submit.prevent="send">
    <fieldset v-if="!ticketId" class="grid gap-3 sm:grid-cols-2" :disabled="busy">
      <label class="sm:col-span-2">{{ text('主题', 'Subject') }}
        <input v-model="subject" class="input mt-1" required maxlength="160" name="subject" :placeholder="text('简要描述问题', 'Brief summary of your issue')" />
      </label>
      <label>{{ text('分类', 'Category') }}
        <select v-model="category" class="input mt-1"><option v-for="item in categories" :key="item" :value="item">{{ label(item) }}</option></select>
      </label>
      <label>{{ text('优先级', 'Priority') }}
        <select v-model="priority" class="input mt-1"><option v-for="item in priorities" :key="item" :value="item">{{ label(item) }}</option></select>
      </label>
      <label>{{ text('联系方式（选填）', 'Contact (optional)') }}<input v-model="contact" class="input mt-1" maxlength="200" /></label>
      <label>{{ text('订单号（选填）', 'Order ID (optional)') }}<input v-model="order" class="input mt-1" inputmode="numeric" pattern="[1-9][0-9]*" maxlength="15" /></label>
    </fieldset>
    <textarea v-model="content" class="input max-h-48 resize-y" :rows="ticketId ? 2 : 5" maxlength="10000" :disabled="busy"
      :aria-label="text('消息内容', 'Message')" :placeholder="ticketId ? text('输入回复…', 'Write a reply…') : text('描述遇到的问题，请勿包含密码或密钥。', 'Describe the problem. Omit passwords and API keys.')" />
    <div v-if="files.length" class="flex flex-wrap gap-2">
      <button v-for="file in files" :key="file.id" type="button" class="btn btn-secondary btn-sm max-w-full" :disabled="busy"
        :aria-label="text('移除 ', 'Remove ') + file.file_name" @click="remove(file)"><span class="truncate">{{ file.file_name }}</span><Icon name="x" size="xs" /></button>
    </div>
    <p v-if="error" role="alert" class="text-[var(--ui-error)]">{{ error }}</p>
    <div class="flex flex-wrap items-center justify-between gap-2">
      <input ref="fileInput" type="file" class="hidden" multiple :accept="formats.join(',')" :disabled="busy" @change="upload" />
      <button type="button" class="btn btn-ghost btn-sm" :disabled="busy || files.length >= MAX_TICKET_ATTACHMENTS" @click="fileInput?.click()">
        <Icon name="plus" size="sm" />{{ text('添加图片', 'Add images') }} <span class="text-xs opacity-70">{{ files.length }}/4 · 5 MiB</span>
      </button>
      <button type="submit" class="btn btn-primary" :disabled="!canSend">{{ busy ? text('处理中…', 'Working…') : ticketId ? text('发送回复', 'Send reply') : text('提交工单', 'Submit ticket') }}</button>
    </div>
  </form>
</template>
