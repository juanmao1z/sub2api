<template>
  <BaseDialog :show="true" :title="labels.rotation" :show-close-button="!busy" @close="close">
    <div class="space-y-4 text-sm">
      <template v-if="!result">
        <p>{{ labels.rotateHint }}</p>
        <ul class="max-h-60 space-y-1 overflow-auto">
          <li v-for="row in rows" :key="row.id" class="break-all">#{{ row.id }} · {{ row.name }}</li>
        </ul>
        <p v-if="rows.length > 100" role="alert">{{ labels.limit }}</p>
      </template>
      <template v-else>
        <p role="status">{{ labels.success }} {{ result.succeeded_count }} · {{ labels.failure }} {{ result.failed_count }}</p>
        <div v-for="item in result.results" :key="item.id" class="flex flex-wrap items-center justify-between gap-2">
          <span class="max-w-full break-all">#{{ item.id }} · {{ names.get(item.id) }}</span>
          <button v-if="item.status === 'ok' && item.key" class="btn btn-secondary btn-sm" @click="copyToClipboard(item.key, t('keys.copied'))">
            <code>{{ maskApiKey(item.key) }}</code> · {{ labels.copy }}
          </button>
          <span v-else class="text-[var(--ui-error)]">{{ item.error_code || labels.failure }}</span>
        </div>
      </template>
      <p v-if="failed" role="alert" class="text-[var(--ui-error)]">{{ labels.operationError }}</p>
    </div>
    <template #footer>
      <button class="btn btn-secondary" :disabled="busy" @click="close">{{ t(result ? 'common.close' : 'common.cancel') }}</button>
      <button v-if="!result" class="btn btn-primary" :disabled="busy || !rows.length || rows.length > 100" @click="rotate">{{ labels.rotation }}</button>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { keysAPI } from '@/api'
import type { KeyRotationResult } from '@/api/keys'
import type { ApiKey } from '@/types'
import BaseDialog from '@/components/common/BaseDialog.vue'
import { useClipboard } from '@/composables/useClipboard'
import { maskApiKey } from '@/utils/maskApiKey'
import { useKeyLabels } from '@/features/user/keys/labels'

const props = defineProps<{ rows: Pick<ApiKey, 'name' | 'id'>[] }>()
const emit = defineEmits<{ close: []; rotated: [ids: number[]] }>()
const { t } = useI18n()
const labels = useKeyLabels()
const { copyToClipboard } = useClipboard()
const names = new Map(props.rows.map(row => [row.id, row.name]))
const result = ref<KeyRotationResult>()
const busy = ref(false)
const failed = ref(false)

async function rotate() {
  if (busy.value || result.value || names.size === 0 || names.size > 100) return
  busy.value = true
  failed.value = false
  try {
    result.value = await keysAPI.batchRotate([...names.keys()])
    emit('rotated', result.value.results.filter(row => row.status === 'ok').map(row => row.id))
  } catch {
    failed.value = true
  } finally {
    busy.value = false
  }
}

function close() {
  if (!busy.value) emit('close')
}
</script>
