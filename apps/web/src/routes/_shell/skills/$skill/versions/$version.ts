import * as models from '@skillroute/models'
import { createFileRoute, stripSearchParams } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/skills/$skill/versions/$version')({
  validateSearch: models.VersionSearch,
  search: { middlewares: [stripSearchParams(models.VersionSearch.parse({}))] },
  staticData: { page: 'version' },
})
