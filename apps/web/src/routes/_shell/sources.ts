import * as models from '@skillroute/models'
import { createFileRoute, stripSearchParams } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/sources')({
  validateSearch: models.SourcesSearch,
  search: { middlewares: [stripSearchParams(models.SourcesSearch.parse({}))] },
  staticData: { area: 'library', page: 'sources' },
})
