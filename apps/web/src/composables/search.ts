import type { RegisteredRouter, RouteIds } from '@tanstack/vue-router'
import { getRouteApi } from '@tanstack/vue-router'

export function useSearchParams<const Id extends RouteIds<RegisteredRouter['routeTree']>>(id: Id) {
  const route = getRouteApi<Id>(id)
  const search = route.useSearch()
  const navigate = route.useNavigate()
  const update = (patch: Partial<typeof search.value>) => navigate({ search: (previous: object) => ({ ...previous, ...patch }), replace: true } as Parameters<typeof navigate>[0])
  return { search, update }
}
