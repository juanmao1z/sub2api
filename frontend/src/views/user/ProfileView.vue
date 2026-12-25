<template>
  <AppLayout>
    <div
      data-testid="profile-shell"
      class="signal-account-page mx-auto max-w-[950px] space-y-4"
    >
      <div class="profile-tabs-toolbar" role="tablist" :aria-label="t('profile.basicsTitle')">
        <button
          v-for="(label, key) in tabs" :id="`tab-${key}`" :key="key" type="button" role="tab"
          :aria-controls="`panel-${key}`" :aria-selected="active === key" :tabindex="active === key ? 0 : -1"
          @click="select(key)" @keydown="moveTab($event, key)"
        >{{ label }}</button>
      </div>
      <section v-for="key in infoTabs" :hidden="active !== key" :id="`panel-${key}`" :key="key"
        role="tabpanel" :aria-labelledby="`tab-${key}`" class="space-y-4">
      <ProfileInfoCard
        v-if="active === key"
        :section="key"
        :user="user"
        :linuxdo-enabled="linuxdoOAuthEnabled"
        :dingtalk-enabled="dingtalkOAuthEnabled"
        :oidc-enabled="oidcOAuthEnabled"
        :oidc-provider-name="oidcOAuthProviderName"
        :wechat-enabled="wechatOAuthEnabled"
        :wechat-open-enabled="wechatOAuthOpenEnabled"
        :wechat-mp-enabled="wechatOAuthMPEnabled"
      />

      <div
        v-if="key === 'basic' && contactInfo"
        class="card break-words p-4 sm:p-6"
      >
        <div class="flex items-center gap-4">
          <div class="rounded-xl bg-primary-100 p-3 text-primary-600">
            <Icon name="chat" size="lg" />
          </div>
          <div>
            <h3 class="font-semibold text-primary-800 dark:text-primary-200">
              {{ t('common.contactSupport') }}
            </h3>
            <p class="text-sm font-medium">{{ contactInfo }}</p>
          </div>
        </div>
      </div>

      </section>
      <section :hidden="active !== 'security'" id="panel-security" role="tabpanel" aria-labelledby="tab-security"
        data-testid="profile-tab-panel-security" class="space-y-4">
        <ProfilePasswordForm />
        <ProfileTotpCard />
        <ProfilePasskeyCard :enabled="passkeyEnabled" />
        <RouterLink to="/security" class="btn btn-secondary">{{ zh ? '查看安全记录' : 'View security history' }}</RouterLink>
      </section>
      <section :hidden="active !== 'notifications'" id="panel-notifications" role="tabpanel" aria-labelledby="tab-notifications">

      <ProfileBalanceNotifyCard
        v-if="user && balanceLowNotifyEnabled"
        :enabled="user.balance_notify_enabled ?? true"
        :threshold="user.balance_notify_threshold"
        :extra-emails="user.balance_notify_extra_emails ?? []"
        :system-default-threshold="systemDefaultThreshold"
        :user-email="user.email"
      />

      <p v-else class="card p-6 text-sm text-[var(--ui-text-muted)]">
        {{ zh ? '暂无可配置的通知。' : 'No notification preferences are available.' }}
      </p>
      </section>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch, nextTick } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { Icon } from '@/components/icons'
import AppLayout from '@/components/layout/AppLayout.vue'
import ProfileBalanceNotifyCard from '@/components/user/profile/ProfileBalanceNotifyCard.vue'
import ProfileInfoCard from '@/components/user/profile/ProfileInfoCard.vue'
import ProfilePasswordForm from '@/components/user/profile/ProfilePasswordForm.vue'
import ProfileTotpCard from '@/components/user/profile/ProfileTotpCard.vue'
import ProfilePasskeyCard from '@/components/user/profile/ProfilePasskeyCard.vue'
import { isWeChatWebOAuthEnabled } from '@/api/auth'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'

const { t, locale } = useI18n()
const zh = computed(() => locale?.value.startsWith('zh'))
const route = useRoute()
const router = useRouter()
const infoTabs = ['basic', 'login'] as const
const tabs = computed(() => zh.value
  ? { basic: '基本资料', login: '登录方式', security: '账号安全', notifications: '消息通知' }
  : { basic: 'Profile', login: 'Sign-in methods', security: 'Security', notifications: 'Notifications' })
type Tab = keyof typeof tabs.value
const active = ref<Tab>('basic')
watch(() => route?.query.tab, value => {
  active.value = value === 'login' || value === 'security' || value === 'notifications' ? value : 'basic'
}, { immediate: true })
function select(tab: Tab) {
  active.value = tab
  if (router) void router.replace({ query: { ...route.query, tab }, hash: route.hash })
}
function moveTab(event: KeyboardEvent, current: Tab) {
  const keys = Object.keys(tabs.value) as Tab[]
  const index = keys.indexOf(current)
  const destination = { ArrowRight: index + 1, ArrowLeft: index - 1, Home: 0, End: keys.length - 1 }[event.key]
  if (destination === undefined) return
  event.preventDefault()
  const key = keys[(destination + keys.length) % keys.length]
  select(key)
  void nextTick(() => document.getElementById(`tab-${key}`)?.focus())
}
const appStore = useAppStore()
const authStore = useAuthStore()
const user = computed(() => authStore.user)

const contactInfo = ref('')
const balanceLowNotifyEnabled = ref(false)
const systemDefaultThreshold = ref(0)
const linuxdoOAuthEnabled = ref(false)
const dingtalkOAuthEnabled = ref(false)
const wechatOAuthEnabled = ref(false)
const wechatOAuthOpenEnabled = ref<boolean | undefined>(undefined)
const wechatOAuthMPEnabled = ref<boolean | undefined>(undefined)
const oidcOAuthEnabled = ref(false)
const oidcOAuthProviderName = ref('OIDC')
const passkeyEnabled = ref(false)

onMounted(async () => {
  const profileRefresh = authStore.refreshUser().catch((error) => {
    console.error('Failed to refresh profile:', error)
  })

  const settingsLoad = appStore.fetchPublicSettings()
    .then((settings) => {
      if (!settings) {
        return
      }
      contactInfo.value = settings.contact_info || ''
      balanceLowNotifyEnabled.value = settings.balance_low_notify_enabled ?? false
      systemDefaultThreshold.value = settings.balance_low_notify_threshold ?? 0
      linuxdoOAuthEnabled.value = settings.linuxdo_oauth_enabled ?? false
      dingtalkOAuthEnabled.value = settings.dingtalk_oauth_enabled ?? false
      wechatOAuthEnabled.value = isWeChatWebOAuthEnabled(settings)
      wechatOAuthOpenEnabled.value = typeof settings.wechat_oauth_open_enabled === 'boolean'
        ? settings.wechat_oauth_open_enabled
        : undefined
      wechatOAuthMPEnabled.value = typeof settings.wechat_oauth_mp_enabled === 'boolean'
        ? settings.wechat_oauth_mp_enabled
        : undefined
      oidcOAuthEnabled.value = settings.oidc_oauth_enabled ?? false
      oidcOAuthProviderName.value = settings.oidc_oauth_provider_name || 'OIDC'
      passkeyEnabled.value = settings.passkey_enabled === true
    })
    .catch((error) => {
      console.error('Failed to load settings:', error)
    })

  await Promise.all([profileRefresh, settingsLoad])
})
</script>

<style scoped>
.signal-account-page :deep(.card) {
  border: 1px solid var(--ui-border);
  border-radius: 14px;
  background: var(--ui-bg);
  box-shadow: none;
}
.profile-tabs-toolbar {
  display: flex;
  gap: clamp(.75rem, 3vw, 2rem);
  overflow-x: auto;
  border-bottom: 1px solid var(--ui-border);
}
.profile-tabs-toolbar button {
  min-height: 44px;
  flex: none;
  font-size: .875rem;
  font-weight: 500;
  color: var(--ui-text-muted);
  border-bottom: 2px solid transparent;
  transition: color .14s, border-color .14s;
}
.profile-tabs-toolbar button:is(:hover, [aria-selected=true]) { color: var(--ui-primary); }
.profile-tabs-toolbar [aria-selected=true] { border-color: currentColor; }
.profile-tabs-toolbar button:focus-visible { outline-offset: -3px; }
@media (max-width: 640px) {
  .signal-account-page :deep(.btn) { min-height: 44px; }
}
</style>
