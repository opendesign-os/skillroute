import { SkillsSearch } from '@skillroute/models'
import { createFileRoute, stripSearchParams } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/skills/')({
  validateSearch: SkillsSearch,
  search: { middlewares: [stripSearchParams(SkillsSearch.parse({}))] },
  staticData: { area: 'library', page: 'skills' },
})
