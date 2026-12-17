import * as models from '@skillroute/models'
import { createFileRoute, stripSearchParams } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/skills/$skill/')({
  validateSearch: models.SkillSearch,
  search: { middlewares: [stripSearchParams(models.SkillSearch.parse({}))] },
  staticData: { area: 'library', page: 'skill' },
})
