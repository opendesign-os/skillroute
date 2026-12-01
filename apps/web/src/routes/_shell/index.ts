import { createFileRoute } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/')({
  staticData: { area: 'library', page: 'overview' },
})
