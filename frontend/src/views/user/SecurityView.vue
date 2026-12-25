<template>
  <AppLayout>
    <div class="account-security mx-auto max-w-5xl space-y-4 text-sm" :aria-busy="loading">
      <div class="flex flex-wrap items-center justify-between gap-3">
        <p class="max-w-xl text-[var(--ui-text-muted)]">{{ zh ? '查看 API 限制、原因及解除时间。网站登录不受影响。' : 'Review your API restrictions, reasons and expiry. These restrictions do not affect website sign-in.' }}</p>
        <button type="button" class="btn btn-secondary" :disabled="loading || saving" @click="load(page)">{{ t('common.refresh') }}</button>
      </div>
      <p v-if="error" role="alert" class="card text-[var(--ui-error)]">{{ error }}</p>
      <p v-else-if="loading && !summary" role="status" class="card">{{ t('common.loading') }}</p>
      <section v-if="summary" class="card space-y-3">
        <h2 class="flex items-center gap-2 text-base font-semibold">
          <span class="size-2 rounded-full" :class="summary.restricted ? 'bg-[var(--ui-error)]' : 'bg-[var(--ui-success)]'"></span>
          {{ summary.restricted ? (zh ? '当前存在 API 限制' : 'API access is restricted') : (zh ? '当前没有生效的 API 限制' : 'No active API restrictions') }}
        </h2>
        <p v-if="summary.observe_only">{{ zh ? '当前处于观察模式，仅记录事件。' : 'Observation mode: events are logged only.' }}</p>
        <dl v-for="state in summary.states" :key="`${state.scope}:${state.subject_key}`" class="grid gap-3 border-t border-[var(--ui-border)] pt-3 sm:grid-cols-3">
          <div><dt>{{ columns[2] }}</dt><dd>{{ state.scope }} · {{ state.action }}</dd></div>
          <div><dt>{{ columns[1] }}</dt><dd>{{ state.reason }}</dd></div>
          <div><dt>{{ zh ? '解除时间' : 'Expires' }}</dt><dd>{{ displayDate(state.blocked_until || state.route_until) }}</dd></div>
        </dl>
      </section>
      <section v-if="factors" class="card flex flex-wrap items-center justify-between gap-4">
        <div>
          <h2 class="text-base font-semibold">{{ zh ? '验证方式' : 'Verification methods' }}</h2>
          <p class="mt-1 text-[var(--ui-text-muted)]">{{ methods || (zh ? '暂无可用验证方式' : 'No available methods') }}</p>
        </div>
        <label v-if="factors.create_verification_configurable" class="flex flex-wrap items-center gap-2">
          {{ zh ? '创建密钥时验证' : 'Verify when creating keys' }}
          <select class="input w-auto" :disabled="saving || loading" :value="mode" @change="updateMode">
            <option value="auto">{{ zh ? '默认' : 'Default' }}</option>
            <option value="on">{{ zh ? '开启' : 'On' }}</option>
            <option value="off">{{ zh ? '关闭' : 'Off' }}</option>
          </select>
        </label>
        <RouterLink to="/profile?tab=security" class="btn btn-secondary">{{ zh ? '账号安全' : 'Account security' }}</RouterLink>
      </section>
      <section v-if="summary" class="card">
        <h2 class="mb-4 text-base font-semibold">{{ zh ? '历史记录' : 'History' }}</h2>
        <table class="w-full table-fixed text-left tabular-nums">
          <thead><tr><th v-for="label in columns" :key="label" scope="col">{{ label }}</th></tr></thead>
          <tbody>
            <tr v-for="item in events" :key="item.id">
              <td v-for="(value, index) in [displayDate(item.created_at), item.reason, item.scope, item.count, item.request_id]" :key="index">
                <span class="security-field" aria-hidden="true">{{ columns[index] }}</span>
                <code v-if="index === 4">{{ value || '—' }}</code><span v-else>{{ value ?? '—' }}</span>
              </td>
            </tr>
          </tbody>
        </table>
        <p v-if="!events.length" class="py-8 text-center text-[var(--ui-text-muted)]">{{ zh ? '暂无安全记录' : 'No security records' }}</p>
        <div v-if="total > size" class="mt-4 flex items-center justify-end gap-3">
          <button class="btn btn-secondary" :disabled="page === 1 || loading || saving" @click="load(page - 1)">{{ zh ? '上一页' : 'Previous' }}</button>
          <span>{{ page }} / {{ Math.ceil(total / size) }}</span>
          <button class="btn btn-secondary" :disabled="page * size >= total || loading || saving" @click="load(page + 1)">{{ zh ? '下一页' : 'Next' }}</button>
        </div>
      </section>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import userAPI, { type SecuritySummary, type SecurityEvent, type SecurityVerificationFactors } from '@/api/user'
import { formatDateTime } from '@/utils/format'
import { extractApiErrorMessage } from '@/utils/apiError'

const { t, locale } = useI18n()
const zh = computed(() => locale.value.startsWith('zh'))
const columns = computed(() => zh.value ? ['时间', '原因', '范围', '累计', '请求'] : ['Time', 'Reason', 'Scope', 'Strikes', 'Request'])
const summary = ref<SecuritySummary>()
const factors = ref<SecurityVerificationFactors>()
const events = ref<SecurityEvent[]>([])
const methods = computed(() => factors.value?.available_methods.map(method => {
  if (method === 'password') return zh.value ? '密码' : 'Password'
  if (method === 'totp') return zh.value ? '动态验证码' : 'Authenticator app'
  return method
}).join(' · '))
const loading = ref(false)
const saving = ref(false)
const error = ref('')
const mode = ref<'auto' | 'on' | 'off'>('auto')
const size = 20
const page = ref(1)
const total = ref(0)
function displayDate(value?: string) { return value ? formatDateTime(value) : '—' }
async function load(target: number) {
  if (loading.value || saving.value) return
  loading.value = true
  error.value = ''
  try {
    const [status, history, verification] = await Promise.all([
      userAPI.getSecuritySummary(), userAPI.getSecurityEvents(target, size), userAPI.getSecurityVerificationFactors(),
    ])
    summary.value = status
    events.value = history.items
    total.value = history.total
    page.value = target
    factors.value = verification
    mode.value = verification.create_verification_required === verification.create_verification_default_required
      ? 'auto' : verification.create_verification_required ? 'on' : 'off'
  } catch (cause) {
    error.value = extractApiErrorMessage(cause, zh.value ? '加载失败' : 'Could not load records')
  } finally { loading.value = false }
}
async function updateMode(event: Event) {
  if (saving.value || !factors.value?.create_verification_configurable) return
  const input = event.target as HTMLSelectElement
  const value = input.value
  if (value !== 'on' && value !== 'off' && value !== 'auto') return
  saving.value = true
  error.value = ''
  try {
    factors.value = await userAPI.updateAPIKeyCreateVerification(value)
    mode.value = value
  } catch (cause) {
    input.value = mode.value
    error.value = extractApiErrorMessage(cause, zh.value ? '保存失败' : 'Could not save setting')
  } finally { saving.value = false }
}
onMounted(() => load(1))
</script>

<style scoped>
.card { border: 1px solid var(--ui-border); border-radius: 14px; padding: clamp(1rem, 3vw, 1.5rem); background: var(--ui-bg); box-shadow: none; }
th, td { padding: .75rem .5rem; border-bottom: 1px solid var(--ui-border); overflow-wrap: anywhere; }
th, dt, .security-field { color: var(--ui-text-muted); font-weight: 500; }
.security-field { display: none; }
@media (max-width: 680px) {
  thead { position: absolute; width: 1px; height: 1px; clip-path: inset(50%); overflow: hidden; }
  table, tbody, tr, .security-field { display: block; }
  tr { border-top: 1px solid var(--ui-border); padding: .5rem 0; }
  td { display: grid; grid-template-columns: 5rem 1fr; border: 0; padding: .25rem 0; }
  .btn { min-height: 44px; }
}
</style>
