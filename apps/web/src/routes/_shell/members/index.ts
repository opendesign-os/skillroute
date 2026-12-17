import { createFileRoute } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/members/')({
  staticData: { area: 'admin', page: 'members' },
})
