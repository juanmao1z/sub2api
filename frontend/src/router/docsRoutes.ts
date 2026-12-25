import type { RouteRecordRaw } from 'vue-router'

export const docsRoutes: RouteRecordRaw[] = [
  {
    path: '/docs',
    name: 'Docs',
    component: () => import('@/views/DocsView.vue'),
    meta: { requiresAuth: false, title: 'Documentation', titleKey: 'docsAgent.title' }
  }
]

export default docsRoutes
