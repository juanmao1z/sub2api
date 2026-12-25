<template>
  <ChannelStatusV1View v-if="isV1" />
  <ChannelStatusV2View v-else-if="isV2" />
  <AppLayout v-else>
    <p class="card p-6 text-center text-sm text-[var(--ui-text-muted)]">{{ $t('channelMonitorV2.title') }} · {{ $t('common.disabled') }}</p>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { isChannelMonitorV1Mode, isChannelMonitorV2Mode } from '@/utils/featureFlags'
import AppLayout from '@/components/layout/AppLayout.vue'
import ChannelStatusV1View from './ChannelStatusV1View.vue'
import ChannelStatusV2View from './ChannelStatusV2View.vue'

const isV1 = computed(isChannelMonitorV1Mode)
const isV2 = computed(isChannelMonitorV2Mode)
</script>
