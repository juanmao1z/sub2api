<template>
  <BaseDialog :show="true" :title="`${labels.security} · ${row.name}`" :show-close-button="!busy" @close="close">
    <div class="space-y-4 text-sm">
      <div class="flex items-center justify-between gap-2">
        <code>{{ maskApiKey(row.key) }}</code>
        <button class="btn btn-secondary btn-sm" :disabled="busy" @click="emit('rotate')">{{ labels.rotation }}</button>
      </div>
      <section class="metrics">
        <h4>{{ labels.week }}</h4>
        <p v-if="!usage" class="text-[var(--ui-text-muted)]">{{ usageFailed ? labels.unavailable : '…' }}</p>
        <dl v-else class="grid grid-cols-3 gap-2 tabular-nums">
          <div><dt>{{ labels.requests }}</dt><dd>{{ usage.range.requests.toLocaleString() }}</dd></div>
          <div><dt>Token</dt><dd>{{ usage.range.total_tokens.toLocaleString() }}</dd></div>
          <div><dt>{{ labels.actual }}</dt><dd>${{ usage.range.actual_cost.toFixed(4) }}</dd></div>
        </dl>
      </section>
      <div class="flex flex-wrap gap-2">
        <button v-for="action in actions" :key="action" class="btn btn-secondary btn-sm" :aria-pressed="mode === action"
          :disabled="busy" @click="select(action)">{{ labels[action] }}</button>
      </div>
      <form v-if="mode" class="space-y-3" @submit.prevent="submit">
        <p>{{ labels[`${mode}Hint`] }}</p>
        <label v-if="requiresPassword" class="block">
          {{ labels.password }}
          <input v-model="password" required type="password" autocomplete="current-password" class="input mt-1" :disabled="busy" />
        </label>
        <button class="btn btn-primary" :disabled="busy || (requiresPassword && !password)">{{ labels[mode] }}</button>
      </form>
      <p v-if="error" role="alert" class="text-[var(--ui-error)]">{{ error }}</p>
      <div v-if="secret" class="flex items-center gap-2">
        <code class="break-all">{{ secret }}</code>
        <button class="btn btn-secondary btn-sm" @click="copyToClipboard(secret, t('keys.copied'))">{{ labels.copy }}</button>
      </div>
    </div>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { keysAPI } from '@/api'
import type { KeyUsage } from '@/api/keys'
import type { ApiKey } from '@/types'
import BaseDialog from '@/components/common/BaseDialog.vue'
import { useClipboard } from '@/composables/useClipboard'
import { useAppStore } from '@/stores/app'
import { useKeyLabels } from '@/features/user/keys/labels'
import { openKey, sealKey } from '@/features/user/keys/seal'
import { maskApiKey } from '@/utils/maskApiKey'

const props = defineProps<{ row: ApiKey }>()
const emit = defineEmits<{ close: []; rotate: [] }>()
const { t } = useI18n()
const labels = useKeyLabels()
const app = useAppStore()
const { copyToClipboard } = useClipboard()
const usage = ref<KeyUsage>()
const usageFailed = ref(false)
const actions = ['backup', 'unlock', 'remove', 'block'] as const
type Action = typeof actions[number]
const mode = ref<Action>()
const password = ref('')
const busy = ref(false)
const error = ref('')
const secret = ref('')
const requiresPassword = computed(() => mode.value === 'backup' || mode.value === 'unlock')

onMounted(async () => {
  try { usage.value = await keysAPI.usage(props.row.id) } catch { usageFailed.value = true }
})

function select(action?: Action) {
  password.value = ''
  secret.value = ''
  error.value = ''
  mode.value = action
}

async function submit() {
  const action = mode.value
  if (busy.value || !action || (requiresPassword.value && !password.value)) return
  const { id, key } = props.row
  error.value = ''
  busy.value = true
  try {
    if (action === 'block') {
      await keysAPI.blockDatacenterIPs(id)
      app.showSuccess(labels.value.blocked)
    } else if (action === 'remove') {
      await keysAPI.deleteSecretSeal(id)
      app.showSuccess(labels.value.deleted)
    } else {
      if (!globalThis.crypto?.subtle) {
        error.value = labels.value.unsupported
        return
      }
      const grant = await keysAPI.authorizeReveal(id, password.value)
      if (action === 'backup') {
        await keysAPI.putSecretSeal(id, await sealKey(key, password.value))
        app.showSuccess(labels.value.saved)
      } else {
        const value = await openKey(await keysAPI.getSecretSeal(id, grant), password.value)
        if (value !== key) {
          error.value = labels.value.stale
          return
        }
        secret.value = value
      }
    }
    mode.value = undefined
  } catch (reason) {
    const status = (reason as { status?: number })?.status
    error.value = status === 404 && action === 'unlock' ? labels.value.notFound
      : status === 401 || reason instanceof DOMException ? labels.value.invalid : labels.value.operationError
  } finally {
    busy.value = false
    password.value = ''
  }
}

function close() {
  if (busy.value) return
  select()
  emit('close')
}
</script>

<style scoped>
.metrics { background: var(--ui-bg-muted); border: 1px solid var(--ui-border); padding: 12px; border-radius: var(--radius-control); overflow-wrap: anywhere; }
.metrics h4 { font-weight: 600; margin-bottom: .5rem; }
dt { font-size: 12px; color: var(--ui-text-muted); }
button[aria-pressed="true"] { border-color: var(--ui-primary); background: var(--ui-bg-elevated); }
</style>
