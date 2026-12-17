import * as models from '@skillroute/models'
import { createFileRoute, stripSearchParams } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/atlas')({
  validateSearch: models.AtlasSearch,
  search: { middlewares: [stripSearchParams(models.AtlasSearch.parse({}))] },
  staticData: { area: 'library', page: 'atlas' },
})
