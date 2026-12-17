import * as models from '@skillroute/models'
import { createFileRoute, stripSearchParams } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/evals')({
  validateSearch: models.EvalsSearch,
  search: { middlewares: [stripSearchParams(models.EvalsSearch.parse({}))] },
  staticData: { area: 'governance', page: 'evals' },
})
