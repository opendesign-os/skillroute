import * as models from '@skillroute/models'
import { createFileRoute, stripSearchParams } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/tenants/')({
  validateSearch: models.TenantsSearch,
  search: { middlewares: [stripSearchParams(models.TenantsSearch.parse({}))] },
  staticData: { page: 'tenants' },
})
