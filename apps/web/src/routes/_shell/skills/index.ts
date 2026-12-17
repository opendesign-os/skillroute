import * as models from '@skillroute/models'
import { createFileRoute, stripSearchParams } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/skills/')({
  validateSearch: models.SkillsSearch,
  search: { middlewares: [stripSearchParams(models.SkillsSearch.parse({}))] },
  staticData: { area: 'library', page: 'skills' },
})
