import { EvalsSearch } from '@skillroute/models'
import { createFileRoute, stripSearchParams } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/evals')({
  validateSearch: EvalsSearch,
  search: { middlewares: [stripSearchParams(EvalsSearch.parse({}))] },
  staticData: { area: 'governance', page: 'evals', role: 'platform' },
})
