import { createFileRoute } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/keys/')({
  staticData: { area: 'admin', page: 'keys' },
})
