import { useGetCaller, useListNamespaces } from '@skillroute/queries/ingest'
import { useRouter } from '@tanstack/vue-router'
import { computed } from 'vue'
import { account } from '../utils'

export type Area = 'library' | 'review' | 'governance' | 'admin'

export type Screen = 'overview' | 'skills' | 'atlas' | 'skill' | 'version' | 'sources' | 'upload' | 'reviews' | 'health' | 'debug' | 'evals' | 'namespaces' | 'namespace' | 'ops'

export type Role = 'write' | 'reviewer' | 'admin' | 'platform'

export function useViewer() {
  const router = useRouter()
  const caller = useGetCaller({ query: { staleTime: 5 * 60_000 } })
  const namespaces = useListNamespaces({ query: { staleTime: 60_000 } })
  const owned = computed(() => namespaces.data.value?.namespaces ?? [])
  const platform = computed(() => caller.data.value?.admins.includes('*') ?? false)
  const reviewer = computed(() => caller.data.value?.reviewer ?? false)
  const ready = computed(() => caller.isSuccess.value && namespaces.isSuccess.value)
  const roles = computed<Record<Role, boolean>>(() => {
    const administrator = platform.value || owned.value.some((item) => item.role === 'admin')
    return { write: platform.value || owned.value.length > 0, reviewer: administrator || reviewer.value, admin: administrator, platform: platform.value }
  })
  const profile = computed(() => {
    const claims = account.value?.profile
    const user = caller.data.value?.user ?? claims?.preferred_username ?? ''
    return { user, name: claims?.name ?? user, email: claims?.email ?? '' }
  })
  const permits = (role: Role | undefined) => !role || roles.value[role]
  const allowed = (to: string) => permits(router.getMatchedRoutes(to)[0].map((route) => route.options.staticData?.role).filter(Boolean).at(-1))
  return { caller, owned, platform, reviewer, ready, profile, permits, allowed }
}
