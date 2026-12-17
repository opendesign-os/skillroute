import { createFileRoute } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/checks/')({
  staticData: { area: 'admin', page: 'checks' },
})
