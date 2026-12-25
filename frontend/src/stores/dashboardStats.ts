import { defineStore } from 'pinia'
import { computed, ref, shallowRef, watch } from 'vue'
import { getDashboardStats, type UserDashboardStats } from '@/api/usage'
import { useAuthStore } from './auth'

const CACHE_MS = 60_000

/** Shared by the sidebar and dashboard. Never persist spending or reuse it across sessions. */
export const useDashboardStatsStore = defineStore('dashboardStats', () => {
  const auth = useAuthStore()
  const userId = computed(() => auth.isAuthenticated ? auth.user?.id : undefined)
  const stats = shallowRef<UserDashboardStats | null>(null)
  const loading = ref(false)
  const error = shallowRef<Error | null>(null)
  let expiresAt = 0
  let pending: Promise<UserDashboardStats | null> | null = null

  watch(userId, () => {
    pending = null
    expiresAt = 0
    stats.value = null
    error.value = null
    loading.value = false
  }, { flush: 'sync' })

  function load(force: boolean): Promise<UserDashboardStats | null> {
    if (userId.value == null) return Promise.resolve(null)
    if (pending) return pending
    if (!force && stats.value && Date.now() < expiresAt) return Promise.resolve(stats.value)

    loading.value = true
    error.value = null
    // Check request identity even if a user logs out and signs back in with the same ID.
    const request: Promise<UserDashboardStats | null> = getDashboardStats()
      .then((result) => {
        if (request !== pending) return null
        stats.value = result
        expiresAt = Date.now() + CACHE_MS
        return result
      })
      .catch((cause: unknown) => {
        if (request === pending) {
          stats.value = null
          expiresAt = 0
          error.value = cause instanceof Error ? cause : new Error(String(cause))
        }
        return null
      })
      .finally(() => {
        if (request === pending) {
          pending = null
          loading.value = false
        }
      })
    pending = request
    return request
  }

  const fetchStats = () => load(false)
  const refresh = () => load(true)
  return { stats, loading, error, fetchStats, refresh }
})
