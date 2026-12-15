import { createFileRoute } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/ops')({
  staticData: { area: 'admin', page: 'ops', role: 'platform' },
})
