<template>
  <nav class="recharge-method-nav" :aria-label="t('shell.billing')">
    <router-link to="/purchase" class="mode" :aria-current="current === 'online' ? 'page' : undefined">
      <span class="mode-icon"><Icon name="creditCard" size="md" /></span>
      <span>{{ zh ? '在线充值' : 'Online payment' }}</span>
      <Icon v-if="current === 'online'" name="checkCircle" size="sm" class="ms-auto" />
    </router-link>
    <router-link to="/redeem" class="mode" :aria-current="current === 'redeem' ? 'page' : undefined">
      <span class="mode-icon"><Icon name="gift" size="md" /></span>
      <span>{{ t('nav.redeem') }}</span>
      <Icon v-if="current === 'redeem'" name="checkCircle" size="sm" class="ms-auto" />
    </router-link>
  </nav>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'

defineProps<{ current: 'online' | 'redeem' }>()
const { t, locale } = useI18n()
const zh = computed(() => locale?.value?.startsWith('zh'))
</script>

<style scoped>
.recharge-method-nav {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
}
.mode {
  display: flex;
  align-items: center;
  gap: 12px;
  min-height: 64px;
  padding: 12px 16px;
  border: 1px solid var(--ui-border);
  border-radius: var(--radius-card);
  background: var(--ui-bg);
  color: var(--ui-text-muted);
  font-weight: 600;
  font-size: .875rem;
  transition: border-color var(--motion-dur-fast), color var(--motion-dur-fast);
}
.mode-icon {
  display: grid;
  place-items: center;
  flex-shrink: 0;
  width: 32px;
  height: 32px;
  border-radius: var(--radius-chip);
  background: var(--ui-bg-elevated);
}
.mode:hover { color: var(--ui-text-highlighted); border-color: var(--ui-border-accented); }
.mode[aria-current] { color: var(--ui-primary); border-color: currentColor; }
.mode[aria-current] .mode-icon { background: var(--signal-command); color: var(--signal-on-accent); }
@media (max-width: 540px) {
  .recharge-method-nav { gap: 8px; }
  .mode { gap: 6px; padding: 10px; min-height: 54px; font-size: .8125rem; }
  .mode-icon { width: 26px; height: 26px; }
}
</style>
