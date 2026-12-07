import { useGetCaller, useListNamespaces } from '@skillroute/queries/ingest'
import { computed } from 'vue'
import { account } from '../utils'

export type Area = 'library' | 'review' | 'governance' | 'admin'

export type Screen = 'overview' | 'skills' | 'atlas' | 'skill' | 'version' | 'sources' | 'upload' | 'reviews' | 'health' | 'debug' | 'evals' | 'namespaces' | 'namespace' | 'ops'

const browse: Screen[] = ['overview', 'skills', 'atlas', 'skill', 'version', 'debug']

export function useViewer() {
  const caller = useGetCaller({ query: { staleTime: 5 * 60_000 } })
  const namespaces = useListNamespaces({ query: { staleTime: 60_000 } })
  const owned = computed(() => namespaces.data.value?.namespaces ?? [])
  const platform = computed(() => caller.data.value?.admins.includes('*') ?? false)
  const reviewer = computed(() => caller.data.value?.reviewer ?? false)
  const writer = computed(() => platform.value || owned.value.length > 0)
  const administrator = computed(() => platform.value || owned.value.some((item) => item.role === 'admin'))
  const ready = computed(() => caller.isSuccess.value && namespaces.isSuccess.value)
  const screens = computed<Screen[]>(() => [
    ...browse,
    ...(writer.value ? (['sources', 'upload', 'health'] as const) : []),
    ...(administrator.value || reviewer.value ? (['reviews'] as const) : []),
    ...(administrator.value ? (['namespaces', 'namespace'] as const) : []),
    ...(platform.value ? (['evals', 'ops'] as const) : []),
  ])
  const profile = computed(() => {
    const claims = account.value?.profile
    const user = caller.data.value?.user ?? claims?.preferred_username ?? ''
    return { user, name: claims?.name ?? user, email: claims?.email ?? '' }
  })
  return { caller, owned, platform, reviewer, ready, profile, allowed: (screen: Screen) => screens.value.includes(screen) }
}
