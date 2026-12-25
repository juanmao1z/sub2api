import { onScopeDispose, ref, shallowRef } from 'vue'
import { useCollaboration } from './copy'

// Filter changes can finish out of order. Only the current request may replace the view.
export function useResource<T>(fetch: () => Promise<T>) {
  const data = shallowRef<T>()
  const loading = ref(false)
  const error = ref('')
  const { errorText } = useCollaboration()
  let sequence = 0
  onScopeDispose(() => { sequence++ })

  async function load() {
    const index = ++sequence
    loading.value = true
    error.value = ''
    try {
      const result = await fetch()
      if (sequence === index) {
        data.value = result
        return result
      }
    } catch (cause) {
      if (sequence === index) error.value = errorText(cause)
    } finally {
      if (sequence === index) loading.value = false
    }
  }
  return { data, loading, error, load }
}
