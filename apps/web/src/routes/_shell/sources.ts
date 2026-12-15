import { SourcesSearch } from '@skillroute/models'
import { createFileRoute, stripSearchParams } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/sources')({
  validateSearch: SourcesSearch,
  search: { middlewares: [stripSearchParams(SourcesSearch.parse({}))] },
  staticData: { area: 'library', page: 'sources', role: 'write' },
})
