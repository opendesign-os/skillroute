import { createFileRoute } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/roles/')({
  staticData: { area: 'admin', page: 'roles' },
})
