import { computed, onScopeDispose, ref, shallowRef, watch, type WatchSource } from 'vue'
import { useAppStore } from '@/stores/app'
import { extractApiErrorMessage } from '@/utils/apiError'
import { useTeamText } from './text'
import './teams.css'

export function useTeamGate() {
  const app = useAppStore()
  if (!app.publicSettingsLoaded) void app.fetchPublicSettings()
  return computed(() => app.publicSettingsLoaded && !!app.cachedPublicSettings && app.cachedPublicSettings.teams_enabled !== false)
}

// A route switch or filter change supersedes any response already in flight.
export function useTeamData<T>(source: WatchSource, read: () => Promise<T>, enabled: WatchSource<boolean> = () => true) {
  const text = useTeamText()
  const data = shallowRef<T>()
  const loading = ref(false)
  const error = ref('')
  const revision = ref(0)
  const refresh = () => { revision.value++ }
  watch([source, enabled, revision] as const, async ([key, allowed], previous, cleanup) => {
    let stale = false
    cleanup(() => { stale = true })
    if (!allowed || previous?.[0] !== key) data.value = undefined
    error.value = ''
    loading.value = allowed
    if (!allowed) return
    try {
      const next = await read()
      if (!stale) data.value = next
    } catch (err) {
      if (!stale) error.value = extractApiErrorMessage(err, text('error'))
    } finally {
      if (!stale) loading.value = false
    }
  }, { immediate: true })
  return { data, loading, error, refresh }
}

export function useTeamAction() {
  const text = useTeamText()
  const app = useAppStore()
  const busy = ref(false)
  let disposed = false
  onScopeDispose(() => { disposed = true })
  async function submit<T>(action: () => Promise<T>, success: (result: T) => void) {
    if (busy.value || !app.publicSettingsLoaded || !app.cachedPublicSettings || app.cachedPublicSettings.teams_enabled === false) return
    busy.value = true
    try {
      const result = await action()
      if (!disposed) {
        success(result)
        app.showSuccess(text('done'))
      }
    } catch (err) {
      if (!disposed) app.showError(extractApiErrorMessage(err, text('error')))
    } finally {
      busy.value = false
    }
  }
  return { busy, submit }
}

export function usd(value?: number | null) {
  return value == null ? '—' : `$${value.toFixed(4)}`
}
