import { HealthSearch } from '@skillroute/models'
import { createFileRoute, stripSearchParams } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/health')({
  validateSearch: HealthSearch,
  search: { middlewares: [stripSearchParams(HealthSearch.parse({}))] },
  staticData: { area: 'governance', page: 'health', role: 'write' },
})
