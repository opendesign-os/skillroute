import { encoder, ingest } from '@skillroute/queries'
import { computed } from 'vue'

export type State = 'ok' | 'down' | 'pending'

export function useServices(enabled: () => boolean = () => true) {
  const store = ingest.useHealth({ query: { staleTime: 10_000, retry: false, enabled } })
  const index = encoder.useHealth({ query: { staleTime: 10_000, retry: false, enabled } })
  const states = computed<State[]>(() => [
    store.isError.value || (store.data.value && store.data.value.database !== 'ok') ? 'down' : store.data.value ? 'ok' : 'pending',
    index.isError.value ? 'down' : index.data.value ? 'ok' : 'pending',
  ])
  return { store, index, states }
}
