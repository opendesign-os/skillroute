import { createFileRoute } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/skills/$skill/versions/$version')({
  staticData: { area: 'library', page: 'version' },
})
