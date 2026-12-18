import * as models from '@skillroute/models'
import { createFileRoute, stripSearchParams } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/calls/')({
  validateSearch: models.CallsSearch,
  search: { middlewares: [stripSearchParams(models.CallsSearch.parse({}))] },
  staticData: { page: 'calls' },
})
