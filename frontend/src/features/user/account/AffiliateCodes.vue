<template>
  <section class="card space-y-3 p-4 sm:p-6" aria-labelledby="codes-title">
    <h3 id="codes-title" class="font-semibold">{{ zh ? '自定义邀请码' : 'Custom invite codes' }}</h3>
    <p id="codes-hint" class="text-sm text-[var(--ui-text-muted)]">
      {{ zh ? '新建后将更新当前邀请码。此处只列出本标签页创建的记录，删除记录不会重置当前邀请码。' : 'A new code replaces your current invite code. Only records created in this tab appear here. Deleting a record does not reset your current code.' }}
    </p>
    <form class="flex flex-col gap-2 sm:flex-row" @submit.prevent="create">
      <input v-model.trim="draft" class="input min-w-0 flex-1" :disabled="busy" maxlength="32" required
        autocomplete="off" spellcheck="false" aria-describedby="codes-hint" :aria-label="zh ? '邀请码' : 'Invite code'"
        :placeholder="zh ? '4–32 位字母、数字、下划线或连字符' : '4–32 letters, digits, underscores or hyphens'" />
      <button type="submit" class="btn btn-secondary" :disabled="busy || !valid">{{ zh ? '创建邀请码' : 'Create code' }}</button>
    </form>
    <ul v-if="records.length" class="divide-y divide-[var(--ui-border)]">
      <li v-for="item in records" :key="item.id" class="flex flex-wrap items-center gap-2 py-2 text-sm">
        <span class="break-all font-mono">{{ item.code }}</span>
        <span v-if="item.code === activeCode" class="badge badge-success">{{ zh ? '当前' : 'Current' }}</span>
        <div class="ms-auto flex items-center gap-2">
          <button v-if="confirming === item.id" class="btn btn-secondary btn-sm" :disabled="busy" @click="confirming = null">{{ t('common.cancel') }}</button>
          <button class="btn btn-ghost btn-sm text-[var(--ui-error)]" :disabled="busy" @click="remove(item.id)">
            {{ confirming === item.id ? (zh ? '确认删除' : 'Confirm deletion') : (zh ? '删除记录' : 'Delete record') }}
          </button>
        </div>
      </li>
    </ul>
  </section>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import userAPI, { type AffiliateCode } from '@/api/user'
import { useAppStore } from '@/stores/app'
import { extractApiErrorMessage } from '@/utils/apiError'

const props = defineProps<{ userId: number; activeCode: string }>()
const emit = defineEmits<{ changed: [] }>()
const { t, locale } = useI18n()
const zh = computed(() => locale?.value.startsWith('zh'))
const app = useAppStore()
const draft = ref('')
const valid = computed(() => /^[a-zA-Z0-9_-]{4,32}$/.test(draft.value))
const busy = ref(false)
const confirming = ref<number | null>(null)
type RecordItem = Pick<AffiliateCode, 'id' | 'code'>
const records = ref<RecordItem[]>([])
// The server exposes create/delete, but GET /user/aff returns only the current code.
const recordKey = computed(() => `affiliate-records:${props.userId}`)
watch(recordKey, key => {
  confirming.value = null
  records.value = []
  try {
    const saved = JSON.parse(sessionStorage.getItem(key) || '[]')
    if (Array.isArray(saved)) records.value = saved.filter(item => Number.isSafeInteger(item?.id) && typeof item.code === 'string')
  } catch { /* Storage can be unavailable in private mode. */ }
}, { immediate: true })

function commit(next: RecordItem[]) {
  records.value = next
  try { sessionStorage.setItem(recordKey.value, JSON.stringify(next)) } catch { /* Keep in memory. */ }
  emit('changed')
}
async function create() {
  if (busy.value || !valid.value) return
  busy.value = true
  const key = recordKey.value
  try {
    const { id, code } = await userAPI.createAffiliateCode(draft.value.toUpperCase())
    if (key !== recordKey.value) return
    draft.value = ''
    confirming.value = null
    commit([{ id, code }, ...records.value.filter(item => item.id !== id)])
  } catch (error) {
    app.showError(extractApiErrorMessage(error, zh.value ? '邀请码创建失败' : 'Could not create code'))
  } finally { busy.value = false }
}
async function remove(id: number) {
  if (busy.value) return
  if (confirming.value !== id) { confirming.value = id; return }
  busy.value = true
  const key = recordKey.value
  try {
    const result = await userAPI.deleteAffiliateCode(id)
    if (key === recordKey.value && result.deleted) commit(records.value.filter(item => item.id !== id))
  } catch (error) {
    app.showError(extractApiErrorMessage(error, zh.value ? '删除失败' : 'Could not delete record'))
  } finally {
    confirming.value = null
    busy.value = false
  }
}
</script>
