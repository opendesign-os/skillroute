import { AtlasSearch } from '@skillroute/models'
import { createFileRoute, stripSearchParams } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/atlas')({
  validateSearch: AtlasSearch,
  search: { middlewares: [stripSearchParams(AtlasSearch.parse({}))] },
  staticData: { area: 'library', page: 'atlas' },
})
