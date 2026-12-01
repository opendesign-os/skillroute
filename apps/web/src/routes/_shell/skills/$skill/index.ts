import { SkillSearch } from '@skillroute/models'
import { createFileRoute, stripSearchParams } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/skills/$skill/')({
  validateSearch: SkillSearch,
  search: { middlewares: [stripSearchParams(SkillSearch.parse({}))] },
  staticData: { area: 'library', page: 'skill' },
})
