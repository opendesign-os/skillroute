import * as models from '@skillroute/models'
import { createFileRoute, stripSearchParams } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/roles/')({
  validateSearch: models.RolesSearch,
  search: { middlewares: [stripSearchParams(models.RolesSearch.parse({}))] },
  staticData: { page: 'roles' },
})
