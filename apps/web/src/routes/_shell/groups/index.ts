import * as models from '@skillroute/models'
import { createFileRoute, stripSearchParams } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/groups/')({
  validateSearch: models.GroupsSearch,
  search: { middlewares: [stripSearchParams(models.GroupsSearch.parse({}))] },
  staticData: { page: 'groups' },
})
