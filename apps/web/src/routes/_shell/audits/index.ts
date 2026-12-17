import { createFileRoute } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/audits/')({
  staticData: { area: 'admin', page: 'audits' },
})
