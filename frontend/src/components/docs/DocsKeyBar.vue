<script setup lang="ts">
import { ref } from 'vue'
import { useEventListener } from '@vueuse/core'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import Icon from '@/components/icons/Icon.vue'

// Keep the credential in this input alone; imports, code samples and the simulator never receive it.
const { t } = useI18n()
const app = useAppStore()
const field = ref<HTMLInputElement>()
const filled = ref(false)
const masked = ref(true)
function update() { filled.value = !!field.value?.value.trim() }
function clear() {
  if (field.value) field.value.value = ''
  masked.value = true
  update()
}
useEventListener(window, 'pagehide', clear)
async function autofill() {
  try {
    const text = (await navigator.clipboard.readText()).trim()
    if (!text || /\s/.test(text)) throw new Error()
    if (field.value) {
      masked.value = true
      field.value.value = text
      update()
    }
  } catch {
    app.showError(t('docsAgent.pasteError'))
    field.value?.focus()
  }
}
async function copy() {
  const value = field.value?.value.trim()
  if (!value) return
  try {
    await navigator.clipboard.writeText(value)
    app.showSuccess(t('common.copiedToClipboard'))
  } catch {
    field.value?.select()
    app.showError(t('common.copyFailed'))
  }
}
</script>

<template>
  <div class="key-bar" data-testid="docs-apikey-bar">
    <label for="docs-apikey"><Icon name="key" size="sm" />{{ t('docsAgent.key') }}</label>
    <p>{{ t('docsAgent.keyHint') }}</p>
    <div class="key-fields">
      <div class="key-input">
        <input
          id="docs-apikey" ref="field" :type="masked ? 'password' : 'text'" autocomplete="off" spellcheck="false" autocapitalize="none"
          :placeholder="t('docsAgent.keyPlaceholder')" data-testid="docs-apikey-paste-input" @input="update"
        />
        <button type="button" data-testid="docs-apikey-toggle-mask" :aria-label="t(masked ? 'docsAgent.show' : 'docsAgent.hide')" :aria-pressed="!masked" @click="masked = !masked"><Icon :name="masked ? 'eye' : 'eyeOff'" size="sm" /></button>
        <button v-if="filled" type="button" data-testid="docs-apikey-clear" :aria-label="t('docsAgent.clear')" @click="clear"><Icon name="x" size="sm" /></button>
      </div>
      <button v-if="!filled" class="ag-button" type="button" data-testid="docs-apikey-apply-btn" @click="autofill"><Icon name="clipboard" size="sm" />{{ t('docsAgent.autofill') }}</button>
      <button v-else type="button" class="ag-button primary" data-testid="docs-apikey-copy-btn" @click="copy"><Icon name="copy" size="sm" />{{ t('docsAgent.copyKey') }}</button>
      <RouterLink to="/keys" class="ag-button" data-testid="docs-apikey-manage-link">{{ t('docsAgent.keys') }}<Icon name="arrowRight" size="xs" /></RouterLink>
    </div>
  </div>
</template>

<style scoped>
.key-bar { padding: 20px; border: 1px solid var(--ui-border); border-radius: var(--radius-card); background: var(--ui-bg); margin-block: 20px; }
label, .key-fields, .key-input { display: flex; align-items: center; gap: 9px; }
label { font-weight: 600; font-size: 16px; color: var(--ui-text-highlighted); }
p { color: var(--ui-text-muted); margin-top: 5px; line-height: 1.6; }
.key-fields { flex-wrap: wrap; margin-top: 14px; }
.key-input { min-width: 0; flex: 1 1 245px; border-radius: var(--radius-control); border: 1px solid var(--ui-border); background: var(--ui-bg-muted); padding-inline: 12px 6px; gap: 0; }
.key-input:focus-within { border-color: var(--ui-text-muted); background: var(--ui-bg); }
.key-input input { background: transparent; color: var(--ui-text-highlighted); flex: 1; min-width: 0; height: 40px; outline: none; font: 14px ui-monospace, monospace; }
.key-input button { display: grid; place-items: center; width: 36px; height: 36px; border-radius: var(--radius-chip); color: var(--ui-text-muted); }
.key-input button:hover { color: var(--ui-text-highlighted); }
@media (max-width: 640px) {
  .key-bar { padding: 16px; }
  .key-input { flex-basis: 100%; }
  .key-input input { font-size: 16px; }
}
</style>
