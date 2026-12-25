import { beforeEach, describe, expect, it, vi } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import { reactive } from 'vue'
import { useDashboardStatsStore } from '@/stores/dashboardStats'

const auth = reactive({ user: { id: 7 }, isAuthenticated: true })
const load = vi.fn()
vi.mock('@/stores/auth', () => ({ useAuthStore: () => auth }))
vi.mock('@/api/usage', () => ({ getDashboardStats: () => load() }))

function pendingResponse() {
  let resolve!: (value: unknown) => void
  const pending = new Promise(done => { resolve = done })
  load.mockReturnValueOnce(pending)
  return resolve
}

describe('shared dashboard statistics', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    load.mockReset()
    auth.user.id = 7
    auth.isAuthenticated = true
  })

  it('shares the request between the sidebar and dashboard, caches, refreshes and retries after errors', async () => {
    const store = useDashboardStatsStore()
    const first = { today_actual_cost: 2.75 }
    load.mockResolvedValueOnce(first)
    await Promise.all([store.fetchStats(), store.fetchStats(), store.refresh()])
    expect(await store.fetchStats()).toEqual(first)
    expect(load).toHaveBeenCalledTimes(1)
    load.mockRejectedValueOnce(new Error('offline'))
    expect(await store.refresh()).toBeNull()
    expect(store.error?.message).toBe('offline')
    expect(store.stats).toBeNull()
    load.mockResolvedValueOnce({ today_actual_cost: 3 })
    await store.fetchStats()
    expect(store.stats?.today_actual_cost).toBe(3)
    expect(store.error).toBeNull()
  })

  it('discards old-user requests without interrupting a pending new-user request', async () => {
    const store = useDashboardStatsStore()
    const oldResult = pendingResponse()
    const old = store.fetchStats()
    auth.user.id = 8
    const newResult = pendingResponse()
    const current = store.fetchStats()
    oldResult({ today_actual_cost: 999 })
    expect(await old).toBeNull()
    expect(store.stats).toBeNull()
    expect(store.loading).toBe(true)
    newResult({ today_actual_cost: 4.2 })
    await current
    expect(store.stats?.today_actual_cost).toBe(4.2)
    auth.isAuthenticated = false
    expect(store.stats).toBeNull()
    expect(await store.fetchStats()).toBeNull()
    expect(load).toHaveBeenCalledTimes(2)
  })

  it('expires stale data even for the same user', async () => {
    const now = vi.spyOn(Date, 'now').mockReturnValue(100)
    try {
      const store = useDashboardStatsStore()
      load.mockResolvedValue({ today_actual_cost: 0 })
      await store.fetchStats()
      now.mockReturnValue(61_000)
      await store.fetchStats()
      expect(load).toHaveBeenCalledTimes(2)
    } finally {
      now.mockRestore()
    }
  })
})
