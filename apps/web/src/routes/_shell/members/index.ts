import * as models from '@skillroute/models'
import { createFileRoute, stripSearchParams } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/members/')({
  validateSearch: models.MembersSearch,
  search: { middlewares: [stripSearchParams(models.MembersSearch.parse({}))] },
  staticData: { page: 'members' },
})
