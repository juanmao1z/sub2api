import type { RouteRecordRaw } from 'vue-router'
import type labels from '@/i18n/locales/en/adminConsole'
import '@/features/admin/console.css'

const center = () => import('@/views/admin/OperationsCenterView.vue')
const operations = () => import('@/features/admin/operations/OperationsView.vue')
const diagnostics = () => import('@/views/admin/DiagnosticsView.vue')
const settings = () => import('@/views/admin/ConsoleSettingsView.vue')
const inventory = () => import('@/views/admin/ChannelInventoryView.vue')
const risk = () => import('@/views/admin/RiskControlView.vue')

type Page = [string, keyof typeof labels, NonNullable<RouteRecordRaw['component']>]
const pages: Page[] = [
  ['/admin/tickets/:id(\\d+)?', 'tickets', () => import('@/views/admin/TicketsView.vue')],
  ['/admin/teams', 'teams', () => import('@/views/admin/TeamsView.vue')],
  ['/admin/ops-center', 'opsCenter', center],
  ['/admin/traffic', 'traffic', diagnostics],
  ['/admin/connections', 'connections', diagnostics],
  ['/admin/channels/operations', 'channels', () => import('@/views/admin/ChannelOperationsView.vue')],
  ['/admin/model-plaza', 'plaza', inventory],
  ['/admin/model-comparison', 'compare', inventory],
  ['/admin/quality-check/groups', 'quality', inventory],
  ['/admin/settings/theme', 'theme', settings],
  ['/admin/settings/gateway-ip-notice', 'gateway', settings],
  ['/admin/settings/key-rotation-risk-ack', 'rotation', settings],
  ['/admin/settings/admin-auth-probe', 'probe', settings],
  ['/admin/ip-audit', 'audit', () => import('@/views/admin/IPAuditView.vue')],
  ['/admin/ip-risk', 'ipRisk', settings],
  ['/admin/risk-control/records', 'records', risk],
  ['/admin/risk-control/keys', 'riskKeys', risk],
  ['/admin/risk-control/settings', 'riskSettings', risk],
  ['/admin/account-ops', 'accounts', operations],
  ['/admin/account-ops/channels', 'accountChannels', operations],
  ['/admin/account-ops/records', 'accountRecords', operations],
  ['/admin/account-ops/rules', 'accountRules', operations],
  ['/admin/ops-automation', 'automation', operations],
  ['/admin/credential-guard', 'guard', operations],
  ['/admin/excel-grants', 'grants', operations],
  ['/admin/serverless', 'serverless', operations],
  ['/admin/security-penalties', 'penalties', operations],
  ['/admin/request-captures', 'captures', operations],
  ['/admin/request-captures/settings', 'captureSettings', operations],
  ['/admin/request-captures/small', 'smallCaptures', operations],
  ['/admin/upstream-monitor', 'upstream', operations],
  ['/admin/mihomo', 'mihomo', operations],
  ['/admin/mihomo/dynamic', 'dynamic', operations],
  ['/admin/mihomo/kernel', 'kernel', operations],
  ['/admin/mihomo/nodes', 'nodes', operations],
]

export const adminRoutes: RouteRecordRaw[] = [
  ...pages.map(([path, key, component]) => ({
    path, component, ...(component === risk ? { props: { section: key } } : {}), name: `AdminConsole-${key}`,
    meta: {
      requiresAuth: true, requiresAdmin: true, titleKey: `adminConsole.${key}`,
      ...(component === risk ? { requiresRiskControl: true } : {})
    }
  })),
  { path: '/admin/channel-operations', redirect: '/admin/channels/operations' },
  { path: '/admin/accounts/upstream-ops', redirect: '/admin/account-ops/channels' },
  { path: '/admin/group-cache-tests', redirect: '/admin/quality-check/groups' },
  { path: '/admin/settings/ip-audit', redirect: '/admin/ip-audit' },
]
export default adminRoutes
