<template>
  <BaseDialog :show="true" :title="title" width="narrow" @close="!busy && emit('close')">
    <form class="team-form space-y-4" @submit.prevent="confirm">
      <slot />
      <p v-if="destructive" class="team-danger">{{ text('destructive') }}</p>
      <template v-if="verify">
        <label>{{ text('verify') }}
          <select v-model="method" class="input" @change="value = ''">
            <option value="password">{{ text('password') }}</option><option value="totp">{{ text('totp') }}</option>
          </select>
        </label>
        <label>{{ text(method) }}
          <input v-if="method === 'password'" v-model="value" type="password" class="input" autocomplete="current-password" required />
          <input v-else v-model="value" inputmode="numeric" pattern="[0-9]{6}" maxlength="6" class="input" autocomplete="one-time-code" required />
        </label>
      </template>
      <div class="team-row justify-end">
        <button class="btn btn-secondary" type="button" :disabled="busy" @click="emit('close')">{{ text('cancel') }}</button>
        <button class="btn" :class="destructive ? 'btn-danger' : 'btn-primary'" :disabled="busy">{{ text('confirm') }}</button>
      </div>
    </form>
  </BaseDialog>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import type { TeamConfirmation } from '@/types/teams'
import { useTeamText } from '@/features/user/teams/text'

const props = defineProps<{ title: string; busy: boolean; verify?: boolean; destructive?: boolean }>()
const emit = defineEmits<{ close: []; confirm: [body: TeamConfirmation] }>()
const text = useTeamText()
const method = ref<'password' | 'totp'>('password')
const value = ref('')
function confirm() {
  if (props.busy) return
  if (!props.verify) emit('confirm', {})
  else if (value.value) {
    emit('confirm', { verification: method.value === 'password'
      ? { method: 'password', password: value.value }
      : { method: 'totp', totp_code: value.value } })
    value.value = ''
  }
}
</script>
