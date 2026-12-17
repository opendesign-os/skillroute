import { createFileRoute } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/groups/')({
  staticData: { area: 'admin', page: 'groups' },
})
