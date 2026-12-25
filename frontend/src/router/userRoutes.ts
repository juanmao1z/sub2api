import type { RouteRecordRaw } from 'vue-router'
import { useAppStore } from '@/stores/app'

async function teamsEnabled() {
  const app = useAppStore()
  if (!app.publicSettingsLoaded) await app.fetchPublicSettings()
  return app.cachedPublicSettings?.teams_enabled === false ? '/dashboard' : true
}

export const userRoutes: RouteRecordRaw[] = [
  {
    path: '/tickets/:id(\\d+)?',
    name: 'Tickets',
    component: () => import('@/views/user/TicketsView.vue'),
    meta: { requiresAuth: true, titleKey: 'shell.tickets' },
  },
  {
    path: '/security',
    name: 'Security',
    component: () => import('@/views/user/SecurityView.vue'),
    meta: { requiresAuth: true, titleKey: 'shell.security' },
  },
  { path: '/mcp', redirect: '/settings/mcp' },
  {
    path: '/teams',
    name: 'Teams',
    component: () => import('@/views/user/TeamsView.vue'),
    beforeEnter: teamsEnabled,
    meta: { requiresAuth: true, titleKey: 'shell.teams' },
  },
  {
    path: '/teams/:id(\\d+)',
    name: 'TeamDetail',
    component: () => import('@/views/user/TeamDetailView.vue'),
    beforeEnter: teamsEnabled,
    meta: { requiresAuth: true, titleKey: 'userConsole.teamDetail' },
  },
  {
    path: '/teams/invite/:token',
    name: 'TeamInvite',
    component: () => import('@/views/user/TeamInviteView.vue'),
    beforeEnter: teamsEnabled,
    meta: { requiresAuth: false, titleKey: 'userConsole.teamInvite' },
  },
]

export default userRoutes
