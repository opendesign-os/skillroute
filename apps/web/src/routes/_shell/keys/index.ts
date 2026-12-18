import * as models from '@skillroute/models'
import { createFileRoute, stripSearchParams } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/keys/')({
  validateSearch: models.KeysSearch,
  search: { middlewares: [stripSearchParams(models.KeysSearch.parse({}))] },
  staticData: { page: 'keys' },
})
